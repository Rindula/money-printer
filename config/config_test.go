package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefault(t *testing.T) {
	cfg := Default()
	if cfg.DBPath != "moneyprinter.db" {
		t.Errorf("DBPath = %q, want %q", cfg.DBPath, "moneyprinter.db")
	}
	if cfg.OAuth.RedirectURI != "http://localhost:8888/callback" {
		t.Errorf("RedirectURI = %q", cfg.OAuth.RedirectURI)
	}
	if cfg.Quota.MaxDailyUnits != 10000 {
		t.Errorf("MaxDailyUnits = %d, want 10000", cfg.Quota.MaxDailyUnits)
	}
	if cfg.Quota.SafetyMargin != 0.8 {
		t.Errorf("SafetyMargin = %f, want 0.8", cfg.Quota.SafetyMargin)
	}
	if cfg.Poll.Interval != "6h" {
		t.Errorf("Poll.Interval = %q, want %q", cfg.Poll.Interval, "6h")
	}
	if cfg.LogLevel != "info" {
		t.Errorf("LogLevel = %q, want %q", cfg.LogLevel, "info")
	}
	if cfg.JSONMode != false {
		t.Error("JSONMode should default to false")
	}
}

func TestLoadWithOverrides(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	overrides := map[string]string{
		"db":        dbPath,
		"log_level": "debug",
	}

	cfg, err := Load("", overrides)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if cfg.LogLevel != "debug" {
		t.Errorf("LogLevel = %q, want %q", cfg.LogLevel, "debug")
	}
}

func TestLoadEnvVars(t *testing.T) {
	t.Setenv("MP_LOG_LEVEL", "warn")
	t.Setenv("MP_DB", "/tmp/env_test.db")

	cfg, err := Load("", nil)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if cfg.LogLevel != "warn" {
		t.Errorf("LogLevel = %q from env, want %q (may be overridden by overrides)", cfg.LogLevel, "warn")
	}
}

func TestLoadConfigFile(t *testing.T) {
	tmpDir := t.TempDir()
	configContent := `
db: test.db
log_level: error
oauth:
  client_id: test-client-id
  client_secret: test-secret
quota:
  max_daily_units: 5000
  safety_margin: 0.9
poll:
  interval: 12h
json: true
`
	configPath := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("writing config: %v", err)
	}

	cfg, err := Load(configPath, nil)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if cfg.LogLevel != "error" {
		t.Errorf("LogLevel = %q, want %q", cfg.LogLevel, "error")
	}
	if cfg.Quota.MaxDailyUnits != 5000 {
		t.Errorf("MaxDailyUnits = %d, want 5000", cfg.Quota.MaxDailyUnits)
	}
	if cfg.Quota.SafetyMargin != 0.9 {
		t.Errorf("SafetyMargin = %f, want 0.9", cfg.Quota.SafetyMargin)
	}
	if cfg.Poll.Interval != "12h" {
		t.Errorf("Poll.Interval = %q, want %q", cfg.Poll.Interval, "12h")
	}
	if !cfg.JSONMode {
		t.Error("JSONMode should be true")
	}
	if cfg.OAuth.ClientID != "test-client-id" {
		t.Errorf("OAuth.ClientID = %q, want %q", cfg.OAuth.ClientID, "test-client-id")
	}
}

func TestLoadConfigFileNotFound(t *testing.T) {
	_, err := Load("/nonexistent/config.yaml", nil)
	if err == nil {
		t.Error("expected error for nonexistent config file, got nil")
	}
}

func TestLoadInvalidConfigFile(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "bad.yaml")
	if err := os.WriteFile(configPath, []byte("invalid: yaml: content: ["), 0644); err != nil {
		t.Fatalf("writing config: %v", err)
	}

	_, err := Load(configPath, nil)
	if err == nil {
		t.Error("expected error for invalid config file, got nil")
	}
}

func TestPollDuration(t *testing.T) {
	cfg := Default()
	d, err := cfg.PollDuration()
	if err != nil {
		t.Fatalf("PollDuration() error: %v", err)
	}
	if d != 6*60*60*1000000000 { // 6h in nanoseconds
		t.Errorf("PollDuration = %v, want 6h", d)
	}
}

func TestPollDurationInvalid(t *testing.T) {
	cfg := Default()
	cfg.Poll.Interval = "invalid"
	_, err := cfg.PollDuration()
	if err == nil {
		t.Error("expected error for invalid poll interval")
	}
}

func TestEnsureDirectories(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := Default()
	cfg.OAuth.TokenFile = filepath.Join(tmpDir, "subdir", "token.json")
	cfg.DBPath = filepath.Join(tmpDir, "dbdir", "test.db")

	if err := cfg.EnsureDirectories(); err != nil {
		t.Fatalf("EnsureDirectories() error: %v", err)
	}

	// Check directories were created
	if _, err := os.Stat(filepath.Dir(cfg.OAuth.TokenFile)); os.IsNotExist(err) {
		t.Error("token directory not created")
	}
	if _, err := os.Stat(filepath.Dir(cfg.DBPath)); os.IsNotExist(err) {
		t.Error("db directory not created")
	}
}

func TestExpandHome(t *testing.T) {
	home := "/home/user"
	tests := []struct {
		path string
		want string
	}{
		{"~/test.db", "/home/user/test.db"},
		{"/var/lib/test.db", "/var/lib/test.db"},
		{"relative.db", "relative.db"},
	}
	for _, tt := range tests {
		if got := expandHome(tt.path, home); got != tt.want {
			t.Errorf("expandHome(%q) = %q, want %q", tt.path, got, tt.want)
		}
	}
}

