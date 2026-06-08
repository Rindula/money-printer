// Package ytclient provides a Go client for the YouTube Data API v3 and
// YouTube Analytics API. It handles OAuth2 authentication (device code and
// local server redirect flows), automatic token refresh, rate-limit handling,
// and retry logic with exponential backoff.
//
// Basic usage:
//
//	cfg := ytclient.Config{
//	    ClientID:     os.Getenv("MP_OAUTH_CLIENT_ID"),
//	    ClientSecret: os.Getenv("MP_OAUTH_CLIENT_SECRET"),
//	    TokenFile:    "~/.moneyprinter/token.json",
//	}
//	client, err := ytclient.New(cfg)
//	if err != nil { log.Fatal(err) }
//
//	// Authenticate (opens browser or prints device code)
//	if err := client.Authenticate(context.Background()); err != nil {
//	    log.Fatal(err)
//	}
//
//	// Fetch channel info
//	channel, err := client.GetChannel(ctx, "mine")
package ytclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
	youtube "google.golang.org/api/youtube/v3"
)

// Config holds the configuration needed to create a YouTube API client.
type Config struct {
	// ClientID is the OAuth2 client ID from Google Cloud Console.
	ClientID string

	// ClientSecret is the OAuth2 client secret from Google Cloud Console.
	ClientSecret string

	// RedirectURI is the OAuth2 redirect URI. Default: "http://localhost:8888/callback".
	RedirectURI string

	// TokenFile is the path where the OAuth2 token is persisted.
	// Supports ~ expansion.
	TokenFile string

	// AuthMode selects the OAuth2 flow: "server" (local redirect) or "device" (device code).
	// Default: "server".
	AuthMode string

	// RateLimitPerSecond controls the maximum API calls per second.
	// Default: 10.
	RateLimitPerSecond float64

	// MaxRetries is the maximum number of retries for failed requests.
	// Default: 3.
	MaxRetries int

	// InitialRetryDelay is the base delay for exponential backoff.
	// Default: 1 second.
	InitialRetryDelay time.Duration
}

// Client is the main YouTube API client wrapping both Data API v3 and Analytics API.
type Client struct {
	config   Config
	oauthCfg *oauth2.Config

	mu         sync.RWMutex
	token      *oauth2.Token
	httpClient *http.Client

	// Rate limiter
	rateLimiter *rateLimiter

	// Retry config
	retryConfig RetryConfig

	// Google API services (lazy-initialized)
	ytService *youtube.Service
}

// RetryConfig controls retry behavior for API calls.
type RetryConfig struct {
	MaxRetries      int
	InitialDelay    time.Duration
	MaxDelay        time.Duration
	RetryableStatus map[int]bool
}

// DefaultRetryConfig returns sensible retry defaults.
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:   3,
		InitialDelay: 1 * time.Second,
		MaxDelay:     60 * time.Second,
		RetryableStatus: map[int]bool{
			429: true, // Too Many Requests
			500: true, // Internal Server Error
			502: true, // Bad Gateway
			503: true, // Service Unavailable
			504: true, // Gateway Timeout
		},
	}
}

// New creates a new YouTube API client with the given configuration.
// It loads any existing token from TokenFile but does not authenticate.
// Call Authenticate() to perform the OAuth2 flow if no valid token exists.
func New(cfg Config) (*Client, error) {
	// Apply defaults
	if cfg.RedirectURI == "" {
		cfg.RedirectURI = "http://localhost:8888/callback"
	}
	if cfg.AuthMode == "" {
		cfg.AuthMode = "server"
	}
	if cfg.RateLimitPerSecond == 0 {
		cfg.RateLimitPerSecond = 10
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 3
	}
	if cfg.InitialRetryDelay == 0 {
		cfg.InitialRetryDelay = 1 * time.Second
	}

	// Expand ~ in token file path
	home, _ := os.UserHomeDir()
	if strings.HasPrefix(cfg.TokenFile, "~/") {
		cfg.TokenFile = filepath.Join(home, cfg.TokenFile[2:])
	}

	// Build OAuth2 config
	oauthCfg := &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  cfg.RedirectURI,
		Scopes: []string{
			youtube.YoutubeReadonlyScope,
			"https://www.googleapis.com/auth/yt-analytics-monetary.readonly",
		},
		Endpoint: google.Endpoint,
	}

	retryCfg := DefaultRetryConfig()
	retryCfg.MaxRetries = cfg.MaxRetries
	retryCfg.InitialDelay = cfg.InitialRetryDelay

	c := &Client{
		config:      cfg,
		oauthCfg:    oauthCfg,
		rateLimiter: newRateLimiter(cfg.RateLimitPerSecond),
		retryConfig: retryCfg,
	}

	// Try to load existing token
	if err := c.loadToken(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("loading token: %w", err)
	}

	return c, nil
}

// loadToken reads the persisted token from disk.
func (c *Client) loadToken() error {
	data, err := os.ReadFile(c.config.TokenFile)
	if err != nil {
		return err
	}

	var token oauth2.Token
	if err := json.Unmarshal(data, &token); err != nil {
		return fmt.Errorf("parsing token file: %w", err)
	}

	c.token = &token
	return nil
}

// saveToken writes the current token to disk with restricted permissions.
func (c *Client) saveToken() error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.token == nil {
		return fmt.Errorf("no token to save")
	}

	dir := filepath.Dir(c.config.TokenFile)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("creating token directory: %w", err)
	}

	data, err := json.MarshalIndent(c.token, "", "  ")
	if err != nil {
		return fmt.Errorf("serializing token: %w", err)
	}

	// Write with restricted permissions (owner read/write only)
	if err := os.WriteFile(c.config.TokenFile, data, 0600); err != nil {
		return fmt.Errorf("writing token file: %w", err)
	}

	return nil
}

// Token returns a copy of the current OAuth2 token.
func (c *Client) Token() *oauth2.Token {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.token == nil {
		return nil
	}
	t := *c.token
	return &t
}

// IsAuthenticated returns true if the client has a valid, non-expired token.
func (c *Client) IsAuthenticated() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.token != nil && c.token.Valid()
}

// SetHTTPClient allows injecting a custom HTTP client (useful for testing).
func (c *Client) SetHTTPClient(httpClient *http.Client) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.httpClient = httpClient
}

// getHTTPClient returns the HTTP client, creating one from the token if needed.
func (c *Client) getHTTPClient(ctx context.Context) *http.Client {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.httpClient != nil {
		return c.httpClient
	}
	if c.token != nil {
		return c.oauthCfg.Client(ctx, c.token)
	}
	return c.oauthCfg.Client(ctx, nil)
}

// YouTubeService lazily initializes and returns the YouTube Data API service.
func (c *Client) YouTubeService(ctx context.Context) (*youtube.Service, error) {
	c.mu.RLock()
	svc := c.ytService
	c.mu.RUnlock()
	if svc != nil {
		return svc, nil
	}

	httpClient := c.getHTTPClient(ctx)
	newSvc, err := youtube.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("creating YouTube service: %w", err)
	}

	c.mu.Lock()
	c.ytService = newSvc
	c.mu.Unlock()
	return newSvc, nil
}
