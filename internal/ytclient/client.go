package ytclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// doRequest performs an HTTP request with rate limiting and retry logic.
// It handles token refresh on 401 responses and retries on transient errors.
func (c *Client) doRequest(ctx context.Context, method, url string, params url.Values) (*http.Response, error) {
	var lastErr error

	for attempt := 0; attempt <= c.retryConfig.MaxRetries; attempt++ {
		if attempt > 0 {
			delay := c.retryConfig.InitialDelay * time.Duration(1<<uint(attempt-1))
			if delay > c.retryConfig.MaxDelay {
				delay = c.retryConfig.MaxDelay
			}
			// Add jitter: +/- 25%
			jitter := time.Duration(float64(delay) * 0.25 * (float64(time.Now().UnixNano()%100) / 100.0))
			delay = delay - delay/4 + jitter

			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		// Wait for rate limiter
		if err := c.rateLimiter.Wait(ctx); err != nil {
			return nil, err
		}

		// Build request
		reqURL := url
		if params != nil {
			reqURL = url + "?" + params.Encode()
		}

		req, err := http.NewRequestWithContext(ctx, method, reqURL, nil)
		if err != nil {
			return nil, fmt.Errorf("creating request: %w", err)
		}

		httpClient := c.getHTTPClient(ctx)
		resp, err := httpClient.Do(req)
		if err != nil {
			lastErr = err
			// Retry on network errors
			continue
		}

		// Handle 401 Unauthorized — try token refresh
		if resp.StatusCode == 401 {
			resp.Body.Close()
			if err := c.refreshToken(ctx); err != nil {
				return nil, fmt.Errorf("token refresh failed: %w", err)
			}
			lastErr = fmt.Errorf("401 unauthorized, token refreshed, retrying")
			continue
		}

		// Check if status is retryable
		if c.retryConfig.RetryableStatus[resp.StatusCode] {
			resp.Body.Close()
			lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
			continue
		}

		// Success or non-retryable error
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return resp, nil
		}

		// Non-retryable error — read body for error message
		var apiErr struct {
			Error struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
				Errors  []struct {
					Domain  string `json:"domain"`
					Reason  string `json:"reason"`
					Message string `json:"message"`
				} `json:"errors"`
			} `json:"error"`
		}
		json.NewDecoder(resp.Body).Decode(&apiErr)
		resp.Body.Close()

		return nil, &APIError{
			Code:    apiErr.Error.Code,
			Message: apiErr.Error.Message,
			Reason:  firstErrorReason(apiErr.Error.Errors),
		}
	}

	return nil, fmt.Errorf("max retries exceeded: %w", lastErr)
}

// refreshToken attempts to refresh the OAuth2 token using the refresh token.
func (c *Client) refreshToken(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.token == nil || c.token.RefreshToken == "" {
		return fmt.Errorf("no refresh token available")
	}

	tokenSource := c.oauthCfg.TokenSource(ctx, c.token)
	newToken, err := tokenSource.Token()
	if err != nil {
		return fmt.Errorf("refreshing token: %w", err)
	}

	c.token = newToken
	return c.saveToken()
}

// APIError represents a YouTube API error response.
type APIError struct {
	Code    int
	Message string
	Reason  string
}

func (e *APIError) Error() string {
	if e.Reason != "" {
		return fmt.Sprintf("YouTube API error %d: %s (%s)", e.Code, e.Message, e.Reason)
	}
	return fmt.Sprintf("YouTube API error %d: %s", e.Code, e.Message)
}

func firstErrorReason(errors []struct {
	Domain  string `json:"domain"`
	Reason  string `json:"reason"`
	Message string `json:"message"`
}) string {
	if len(errors) > 0 {
		return errors[0].Reason
	}
	return ""
}
