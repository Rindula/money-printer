package ytclient

import (
	"os"
	"testing"
)

// Integration tests are skipped by default. Run with:
//   MP_INTEGRATION=1 go test ./internal/ytclient/ -v -run Integration
//
// Prerequisites:
//   - MP_OAUTH_CLIENT_ID and MP_OAUTH_CLIENT_SECRET env vars set
//   - A valid token file at the path specified in TokenFile
//   - Network access to YouTube API endpoints

func skipIfNoIntegration(t *testing.T) {
	t.Helper()
	if os.Getenv("MP_INTEGRATION") == "" {
		t.Skip("skipping integration test (set MP_INTEGRATION=1 to run)")
	}
}

func TestIntegrationNewClient(t *testing.T) {
	skipIfNoIntegration(t)

	clientID := os.Getenv("MP_OAUTH_CLIENT_ID")
	clientSecret := os.Getenv("MP_OAUTH_CLIENT_SECRET")
	if clientID == "" || clientSecret == "" {
		t.Skip("MP_OAUTH_CLIENT_ID and MP_OAUTH_CLIENT_SECRET required")
	}

	cfg := Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		TokenFile:    "/tmp/monetool-integration-token.json",
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	if c == nil {
		t.Fatal("New() returned nil client")
	}
}

func TestIntegrationIsAuthenticated(t *testing.T) {
	skipIfNoIntegration(t)

	clientID := os.Getenv("MP_OAUTH_CLIENT_ID")
	clientSecret := os.Getenv("MP_OAUTH_CLIENT_SECRET")
	if clientID == "" || clientSecret == "" {
		t.Skip("MP_OAUTH_CLIENT_ID and MP_OAUTH_CLIENT_SECRET required")
	}

	cfg := Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		TokenFile:    "/tmp/monetool-integration-token.json",
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	// Should not panic regardless of auth state
	_ = c.IsAuthenticated()
}

func TestIntegrationTokenCopy(t *testing.T) {
	skipIfNoIntegration(t)

	cfg := Config{
		ClientID:     "test",
		ClientSecret: "test",
		TokenFile:    "/tmp/nonexistent.json",
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	// Token should be nil when no token file exists
	tok := c.Token()
	if tok != nil {
		t.Error("expected nil token when no token file exists")
	}
}
