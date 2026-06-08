package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config holds the full application configuration.
// Fields are loaded from config.yaml, environment variables (MP_*), and CLI flags.
type Config struct {
	// Config file paths
	ConfigPath string `mapstructure:"-" yaml:"-"`
	DBPath     string `mapstructure:"db"      yaml:"db"`

	// OAuth
	OAuth OAuthSettings `mapstructure:"oauth" yaml:"oauth"`

	// API Quota
	Quota QuotaSettings `mapstructure:"quota" yaml:"quota"`

	// Polling / daemon
	Poll PollSettings `mapstructure:"poll" yaml:"poll"`

	// Logging
	LogLevel string `mapstructure:"log_level" yaml:"log_level"`
	JSONMode bool   `mapstructure:"json"      yaml:"json"`
}

// OAuthSettings configures the OAuth2 flow.
type OAuthSettings struct {
	ClientID     string `mapstructure:"client_id"     yaml:"client_id"`
	ClientSecret string `mapstructure:"client_secret" yaml:"client_secret"`
	RedirectURI  string `mapstructure:"redirect_uri"  yaml:"redirect_uri"`
	TokenFile    string `mapstructure:"token_file"    yaml:"token_file"`
}

// QuotaSettings configures API quota budgeting.
type QuotaSettings struct {
	MaxDailyUnits int     `mapstructure:"max_daily_units" yaml:"max_daily_units"`
	SafetyMargin  float64 `mapstructure:"safety_margin"   yaml:"safety_margin"`
}

// PollSettings configures daemon mode polling.
type PollSettings struct {
	Interval string `mapstructure:"interval" yaml:"interval"`
}

// Default returns a Config with sensible defaults.
func Default() *Config {
	home, _ := os.UserHomeDir()
	return &Config{
		ConfigPath: "config.yaml",
		DBPath:     "moneyprinter.db",
		OAuth: OAuthSettings{
			RedirectURI: "http://localhost:8888/callback",
			TokenFile:   filepath.Join(home, ".moneyprinter", "token.json"),
		},
		Quota: QuotaSettings{
			MaxDailyUnits: 10000,
			SafetyMargin:  0.8,
		},
		Poll: PollSettings{
			Interval: "6h",
		},
		LogLevel: "info",
		JSONMode: false,
	}
}

// Load reads configuration from the given path, environment, and overrides.
// path may be empty to use defaults + env vars only.
func Load(path string, overrides map[string]string) (*Config, error) {
	cfg := Default()

	v := viper.New()
	v.SetConfigType("yaml")
	v.SetEnvPrefix("MP")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Set defaults in viper
	v.SetDefault("db", cfg.DBPath)
	v.SetDefault("quota.max_daily_units", cfg.Quota.MaxDailyUnits)
	v.SetDefault("quota.safety_margin", cfg.Quota.SafetyMargin)
	v.SetDefault("poll.interval", cfg.Poll.Interval)
	v.SetDefault("log_level", cfg.LogLevel)
	v.SetDefault("json", cfg.JSONMode)

	if path != "" {
		v.SetConfigFile(path)
		if err := v.ReadInConfig(); err != nil {
			// Config file not found is fine if we have env vars
			if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
				return nil, fmt.Errorf("reading config file: %w", err)
			}
		}
	}

	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	// Apply CLI flag overrides (highest priority)
	for key, val := range overrides {
		v.Set(key, val)
	}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("applying overrides: %w", err)
	}

	cfg.ConfigPath = path

	// Resolve ~ in paths
	home, _ := os.UserHomeDir()
	cfg.OAuth.TokenFile = expandHome(cfg.OAuth.TokenFile, home)
	cfg.DBPath = expandHome(cfg.DBPath, home)

	return cfg, nil
}

// PollDuration returns the parsed poll interval duration.
func (c *Config) PollDuration() (time.Duration, error) {
	return time.ParseDuration(c.Poll.Interval)
}

// EnsureDirectories creates any needed directories for token file, db, etc.
func (c *Config) EnsureDirectories() error {
	paths := []string{
		filepath.Dir(c.OAuth.TokenFile),
		filepath.Dir(c.DBPath),
	}
	for _, p := range paths {
		if p != "." && p != "" {
			if err := os.MkdirAll(p, 0755); err != nil {
				return fmt.Errorf("creating directory %s: %w", p, err)
			}
		}
	}
	return nil
}

func expandHome(path, home string) string {
	if strings.HasPrefix(path, "~/") {
		return filepath.Join(home, path[2:])
	}
	return path
}
