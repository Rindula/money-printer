package ytclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

// Authenticate performs the OAuth2 authentication flow.
// If a valid token exists and is not expired, it is reused.
// Otherwise, the selected AuthMode flow is executed.
func (c *Client) Authenticate(ctx context.Context) error {
	// Check if we already have a valid token
	if c.IsAuthenticated() {
		return nil
	}

	// Try refreshing if we have an expired token with a refresh token
	c.mu.RLock()
	token := c.token
	c.mu.RUnlock()

	if token != nil && token.RefreshToken != "" {
		if err := c.refreshToken(ctx); err == nil {
			return nil
		}
		// Refresh failed, proceed with full auth flow
	}

	switch c.config.AuthMode {
	case "device":
		return c.authenticateDeviceCode(ctx)
	case "server":
		return c.authenticateServer(ctx)
	default:
		return fmt.Errorf("unknown auth mode: %s (supported: server, device)", c.config.AuthMode)
	}
}

// authenticateServer performs the OAuth2 authorization code flow with a local server.
// It opens the browser for the user to authorize, then receives the callback.
func (c *Client) authenticateServer(ctx context.Context) error {
	// Generate a random state token for CSRF protection
	state := generateState()

	// Set up a channel to receive the authorization code
	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	// Parse the redirect URI to find the port
	redirectURL, err := url.Parse(c.config.RedirectURI)
	if err != nil {
		return fmt.Errorf("parsing redirect URI: %w", err)
	}

	// Create a local HTTP server to receive the callback
	mux := http.NewServeMux()
	mux.HandleFunc(redirectURL.Path, func(w http.ResponseWriter, r *http.Request) {
		// Verify state parameter
		if r.URL.Query().Get("state") != state {
			errCh <- fmt.Errorf("state mismatch: possible CSRF attack")
			http.Error(w, "state mismatch", http.StatusBadRequest)
			return
		}

		code := r.URL.Query().Get("code")
		if code == "" {
			errCh <- fmt.Errorf("no authorization code in callback")
			http.Error(w, "no code", http.StatusBadRequest)
			return
		}

		// Send success page
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusOK)
		io.WriteString(w, `<!DOCTYPE html>
<html><head><title>money-printer</title></head>
<body style="font-family:sans-serif;text-align:center;padding:40px">
<h1>✓ Authentication Successful</h1>
<p>You can close this window and return to the terminal.</p>
</body></html>`)

		codeCh <- code
	})

	server := &http.Server{Handler: mux}
	listener, err := net.Listen("tcp", redirectURL.Host)
	if err != nil {
		return fmt.Errorf("starting local server on %s: %w", redirectURL.Host, err)
	}

	go server.Serve(listener)
	defer server.Shutdown(context.Background())

	// Build the authorization URL
	authURL := c.oauthCfg.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce)

	// Open the browser
	fmt.Fprintf(os.Stderr, "\nOpening browser for OAuth2 authorization...\n")
	fmt.Fprintf(os.Stderr, "If the browser doesn't open, visit this URL:\n  %s\n\n", authURL)
	openBrowser(authURL)

	// Wait for the callback or context cancellation
	select {
	case code := <-codeCh:
		// Exchange the code for a token
		token, err := c.oauthCfg.Exchange(ctx, code)
		if err != nil {
			return fmt.Errorf("exchanging code for token: %w", err)
		}

		c.mu.Lock()
		c.token = token
		c.mu.Unlock()

		if err := c.saveToken(); err != nil {
			return fmt.Errorf("saving token: %w", err)
		}

		fmt.Fprintf(os.Stderr, "✓ Authentication successful. Token saved to %s\n", c.config.TokenFile)
		return nil

	case err := <-errCh:
		return fmt.Errorf("authorization failed: %w", err)

	case <-ctx.Done():
		return fmt.Errorf("authorization cancelled: %w", ctx.Err())
	}
}

// authenticateDeviceCode performs the OAuth2 device code flow.
// The user enters a code at a URL in their browser.
func (c *Client) authenticateDeviceCode(ctx context.Context) error {
	// Request device code
	deviceCode, err := c.requestDeviceCode(ctx)
	if err != nil {
		return fmt.Errorf("requesting device code: %w", err)
	}

	fmt.Fprintf(os.Stderr, "\nTo authorize money-printer, visit:\n  %s\nAnd enter this code: %s\n\n",
		deviceCode.VerificationURL, deviceCode.UserCode)

	// Poll for the token
	interval := time.Duration(deviceCode.Interval) * time.Second
	if interval == 0 {
		interval = 5 * time.Second
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	timeout := time.After(time.Duration(deviceCode.ExpiresIn) * time.Second)

	for {
		select {
		case <-timeout:
			return fmt.Errorf("device code expired")

		case <-ctx.Done():
			return fmt.Errorf("authorization cancelled: %w", ctx.Err())

		case <-ticker.C:
			token, err := c.pollDeviceToken(ctx, deviceCode.DeviceCode)
			if err == nil {
				c.mu.Lock()
				c.token = token
				c.mu.Unlock()

				if err := c.saveToken(); err != nil {
					return fmt.Errorf("saving token: %w", err)
				}

				fmt.Fprintf(os.Stderr, "✓ Authentication successful. Token saved to %s\n", c.config.TokenFile)
				return nil
			}

			// Check if the error is "authorization_pending" — keep polling
			if strings.Contains(err.Error(), "authorization_pending") ||
				strings.Contains(err.Error(), "slow_down") {
				continue
			}

			return fmt.Errorf("device code polling failed: %w", err)
		}
	}
}

// DeviceCodeResponse holds the response from the device code endpoint.
type DeviceCodeResponse struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURL string `json:"verification_url"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
}

// requestDeviceCode initiates the device code flow.
func (c *Client) requestDeviceCode(ctx context.Context) (*DeviceCodeResponse, error) {
	data := url.Values{}
	data.Set("client_id", c.config.ClientID)
	data.Set("scope", strings.Join(c.oauthCfg.Scopes, " "))

	req, err := http.NewRequestWithContext(ctx, "POST",
		"https://oauth2.googleapis.com/device/code",
		strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("device code request failed (HTTP %d): %s", resp.StatusCode, body)
	}

	var dc DeviceCodeResponse
	if err := json.NewDecoder(resp.Body).Decode(&dc); err != nil {
		return nil, fmt.Errorf("decoding device code response: %w", err)
	}

	return &dc, nil
}

// pollDeviceToken polls the token endpoint for device code completion.
func (c *Client) pollDeviceToken(ctx context.Context, deviceCode string) (*oauth2.Token, error) {
	data := url.Values{}
	data.Set("client_id", c.config.ClientID)
	data.Set("client_secret", c.config.ClientSecret)
	data.Set("device_code", deviceCode)
	data.Set("grant_type", "urn:ietf:params:oauth:grant-type:device_code")

	req, err := http.NewRequestWithContext(ctx, "POST",
		"https://oauth2.googleapis.com/token",
		strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token polling failed (HTTP %d): %s", resp.StatusCode, body)
	}

	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		TokenType    string `json:"token_type"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
	}

	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("decoding token response: %w", err)
	}

	return &oauth2.Token{
		AccessToken:  tokenResp.AccessToken,
		TokenType:    tokenResp.TokenType,
		RefreshToken: tokenResp.RefreshToken,
		Expiry:       time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second),
	}, nil
}

// generateState creates a random state string for CSRF protection.
func generateState() string {
	b := make([]byte, 16)
	for i := range b {
		b[i] = byte(65 + (time.Now().UnixNano()+int64(i))%26)
	}
	return string(b) + fmt.Sprintf("%d", time.Now().Unix())
}

// openBrowser opens the default browser to the given URL.
func openBrowser(url string) {
	// Use xdg-open on Linux, open on macOS, or sensible-browser as fallback
	openers := []string{"xdg-open", "sensible-browser", "x-www-browser"}
	for _, opener := range openers {
		if _, err := exec.LookPath(opener); err == nil {
			exec.Command(opener, url).Start()
			return
		}
	}
	fmt.Fprintf(os.Stderr, "Could not open browser automatically. Please visit the URL manually.\n")
}
