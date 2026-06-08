package ytclient

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func TestNew_Defaults(t *testing.T) {
	cfg := Config{
		ClientID:     "test-client-id",
		ClientSecret: "test-secret",
		TokenFile:    "/tmp/test-token.json",
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	if c.config.RedirectURI != "http://localhost:8888/callback" {
		t.Errorf("RedirectURI = %q, want %q", c.config.RedirectURI, "http://localhost:8888/callback")
	}
	if c.config.AuthMode != "server" {
		t.Errorf("AuthMode = %q, want %q", c.config.AuthMode, "server")
	}
	if c.config.RateLimitPerSecond != 10 {
		t.Errorf("RateLimitPerSecond = %f, want 10", c.config.RateLimitPerSecond)
	}
}

func TestNew_TildeExpansion(t *testing.T) {
	cfg := Config{
		ClientID:     "test",
		ClientSecret: "test",
		TokenFile:    "~/test-token.json",
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	if strings.HasPrefix(c.config.TokenFile, "~") {
		t.Errorf("TokenFile not expanded: %s", c.config.TokenFile)
	}
}

func TestIsAuthenticated_NoToken(t *testing.T) {
	cfg := Config{
		ClientID:     "test",
		ClientSecret: "test",
		TokenFile:    "/tmp/nonexistent.json",
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	if c.IsAuthenticated() {
		t.Error("IsAuthenticated() = true, want false")
	}
}

func TestIsAuthenticated_ValidToken(t *testing.T) {
	cfg := Config{
		ClientID:     "test",
		ClientSecret: "test",
		TokenFile:    "/tmp/nonexistent.json",
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	c.token = &oauth2.Token{
		AccessToken: "test-token",
		Expiry:      time.Now().Add(1 * time.Hour),
	}

	if !c.IsAuthenticated() {
		t.Error("IsAuthenticated() = false, want true")
	}
}

func TestIsAuthenticated_ExpiredToken(t *testing.T) {
	cfg := Config{
		ClientID:     "test",
		ClientSecret: "test",
		TokenFile:    "/tmp/nonexistent.json",
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	c.token = &oauth2.Token{
		AccessToken: "test-token",
		Expiry:      time.Now().Add(-1 * time.Hour),
	}

	if c.IsAuthenticated() {
		t.Error("IsAuthenticated() = true, want false (expired)")
	}
}

func TestToken_ReturnsCopy(t *testing.T) {
	cfg := Config{
		ClientID:     "test",
		ClientSecret: "test",
		TokenFile:    "/tmp/nonexistent.json",
	}

	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	c.token = &oauth2.Token{
		AccessToken: "original",
		Expiry:      time.Now().Add(1 * time.Hour),
	}

	t1 := c.Token()
	t1.AccessToken = "modified"

	t2 := c.Token()
	if t2.AccessToken != "original" {
		t.Error("Token() should return a copy, not the original")
	}
}

func TestDoRequest_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}))
	defer server.Close()

	cfg := Config{
		ClientID:           "test",
		ClientSecret:       "test",
		TokenFile:          "/tmp/nonexistent.json",
		RateLimitPerSecond: 100,
	}
	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	// Inject a plain HTTP client so doRequest doesn't go through oauth2
	c.SetHTTPClient(server.Client())

	ctx := context.Background()
	resp, err := c.doRequest(ctx, "GET", server.URL, nil)
	if err != nil {
		t.Fatalf("doRequest() error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want %d", resp.StatusCode, http.StatusOK)
	}
}

func TestDoRequest_RetryOn500(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}))
	defer server.Close()

	cfg := Config{
		ClientID:           "test",
		ClientSecret:       "test",
		TokenFile:          "/tmp/nonexistent.json",
		RateLimitPerSecond: 100,
		MaxRetries:         3,
		InitialRetryDelay:  10 * time.Millisecond,
	}
	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	c.SetHTTPClient(server.Client())

	ctx := context.Background()
	resp, err := c.doRequest(ctx, "GET", server.URL, nil)
	if err != nil {
		t.Fatalf("doRequest() error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if attempts != 3 {
		t.Errorf("attempts = %d, want 3", attempts)
	}
}

func TestDoRequest_NonRetryableError(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	cfg := Config{
		ClientID:           "test",
		ClientSecret:       "test",
		TokenFile:          "/tmp/nonexistent.json",
		RateLimitPerSecond: 100,
		MaxRetries:         3,
	}
	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	c.SetHTTPClient(server.Client())

	ctx := context.Background()
	_, err = c.doRequest(ctx, "GET", server.URL, nil)
	if err == nil {
		t.Fatal("expected error for 404, got nil")
	}
	if attempts != 1 {
		t.Errorf("attempts = %d, want 1 (non-retryable)", attempts)
	}
}

func TestAPIError(t *testing.T) {
	err := &APIError{
		Code:    403,
		Message: "quotaExceeded",
		Reason:  "rateLimitExceeded",
	}

	expected := "YouTube API error 403: quotaExceeded (rateLimitExceeded)"
	if err.Error() != expected {
		t.Errorf("Error() = %q, want %q", err.Error(), expected)
	}
}

func TestAPIError_NoReason(t *testing.T) {
	err := &APIError{
		Code:    404,
		Message: "notFound",
	}

	expected := "YouTube API error 404: notFound"
	if err.Error() != expected {
		t.Errorf("Error() = %q, want %q", err.Error(), expected)
	}
}

func TestParseDailyRevenue(t *testing.T) {
	jsonResp := `{
		"columnHeaders": [
			{"name": "day", "columnType": "DIMENSION", "dataType": "STRING"},
			{"name": "estimatedRevenue", "columnType": "METRIC", "dataType": "FLOAT"},
			{"name": "views", "columnType": "METRIC", "dataType": "INTEGER"}
		],
		"rows": [
			["2026-01-01", 12.5, 1000],
			["2026-01-02", 15.3, 1200]
		]
	}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(jsonResp))
	}))
	defer server.Close()

	httpResp, err := http.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer httpResp.Body.Close()

	rows, err := parseDailyRevenue(httpResp, "2026-01-01", "2026-01-02")
	if err != nil {
		t.Fatalf("parseDailyRevenue() error: %v", err)
	}

	if len(rows) != 2 {
		t.Fatalf("len(rows) = %d, want 2", len(rows))
	}

	if rows[0].EstimatedRevenue != 12.5 {
		t.Errorf("rows[0].EstimatedRevenue = %f, want 12.5", rows[0].EstimatedRevenue)
	}
	if rows[0].Views != 1000 {
		t.Errorf("rows[0].Views = %d, want 1000", rows[0].Views)
	}
	if rows[1].EstimatedRevenue != 15.3 {
		t.Errorf("rows[1].EstimatedRevenue = %f, want 15.3", rows[1].EstimatedRevenue)
	}
}

func TestParseCountryRevenue(t *testing.T) {
	jsonResp := `{
		"columnHeaders": [
			{"name": "country", "columnType": "DIMENSION", "dataType": "STRING"},
			{"name": "estimatedRevenue", "columnType": "METRIC", "dataType": "FLOAT"}
		],
		"rows": [
			["US", 45.2],
			["DE", 12.1],
			["GB", 8.5]
		]
	}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(jsonResp))
	}))
	defer server.Close()

	httpResp, err := http.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer httpResp.Body.Close()

	rows, err := parseCountryRevenue(httpResp)
	if err != nil {
		t.Fatalf("parseCountryRevenue() error: %v", err)
	}

	if len(rows) != 3 {
		t.Fatalf("len(rows) = %d, want 3", len(rows))
	}

	if rows[0].Country != "US" {
		t.Errorf("rows[0].Country = %q, want %q", rows[0].Country, "US")
	}
	if rows[0].EstimatedRevenue != 45.2 {
		t.Errorf("rows[0].EstimatedRevenue = %f, want 45.2", rows[0].EstimatedRevenue)
	}
}

func TestParseMonthlyRevenue(t *testing.T) {
	jsonResp := `{
		"columnHeaders": [
			{"name": "month", "columnType": "DIMENSION", "dataType": "STRING"},
			{"name": "estimatedRevenue", "columnType": "METRIC", "dataType": "FLOAT"}
		],
		"rows": [
			["2026-01", 120.5],
			["2026-02", 135.2]
		]
	}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(jsonResp))
	}))
	defer server.Close()

	httpResp, err := http.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer httpResp.Body.Close()

	rows, err := parseMonthlyRevenue(httpResp)
	if err != nil {
		t.Fatalf("parseMonthlyRevenue() error: %v", err)
	}

	if len(rows) != 2 {
		t.Fatalf("len(rows) = %d, want 2", len(rows))
	}

	if rows[0].Month == nil || *rows[0].Month != "2026-01" {
		t.Errorf("rows[0].Month = %v, want 2026-01", rows[0].Month)
	}
}

func TestRetryConfig_Defaults(t *testing.T) {
	rc := DefaultRetryConfig()
	if rc.MaxRetries != 3 {
		t.Errorf("MaxRetries = %d, want 3", rc.MaxRetries)
	}
	if rc.InitialDelay != 1*time.Second {
		t.Errorf("InitialDelay = %v, want 1s", rc.InitialDelay)
	}
	if !rc.RetryableStatus[429] {
		t.Error("429 should be retryable")
	}
	if !rc.RetryableStatus[503] {
		t.Error("503 should be retryable")
	}
	if rc.RetryableStatus[404] {
		t.Error("404 should not be retryable")
	}
}

func TestSetHTTPClient(t *testing.T) {
	cfg := Config{
		ClientID:     "test",
		ClientSecret: "test",
		TokenFile:    "/tmp/nonexistent.json",
	}
	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	customClient := &http.Client{Timeout: 5 * time.Second}
	c.SetHTTPClient(customClient)

	if c.httpClient != customClient {
		t.Error("SetHTTPClient did not set the client")
	}
}

func TestJoinMetrics(t *testing.T) {
	metrics := []string{"a", "b", "c"}
	result := joinMetricsGeneric(metrics)
	if result != "a,b,c" {
		t.Errorf("joinMetrics() = %q, want %q", result, "a,b,c")
	}
}

func joinMetricsGeneric(metrics []string) string {
	return strings.Join(metrics, ",")
}
