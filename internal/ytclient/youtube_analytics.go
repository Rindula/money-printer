package ytclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"money-printer/models"
)

const analyticsAPIBase = "https://youtubeanalytics.googleapis.com/v2/reports"

// RevenueReport fetches revenue data from the YouTube Analytics API
// for the given date range, broken down by day.
// Returns a slice of RevenueReport rows (one per day).
func (c *Client) RevenueReport(ctx context.Context, startDate, endDate string, metrics []models.Metric) ([]models.RevenueReport, error) {
	params := url.Values{}
	params.Set("ids", "channel==MINE")
	params.Set("startDate", startDate)
	params.Set("endDate", endDate)
	params.Set("metrics", joinMetrics(metrics))
	params.Set("dimensions", "day")
	params.Set("sort", "day")

	resp, err := c.doRequest(ctx, "GET", analyticsAPIBase, params)
	if err != nil {
		return nil, fmt.Errorf("fetching revenue report: %w", err)
	}
	defer resp.Body.Close()
	return parseDailyRevenue(resp, startDate, endDate)
}

// RevenueByCountry fetches revenue grouped by country.
func (c *Client) RevenueByCountry(ctx context.Context, startDate, endDate string, metrics []models.Metric) ([]models.RevenueReport, error) {
	params := url.Values{}
	params.Set("ids", "channel==MINE")
	params.Set("startDate", startDate)
	params.Set("endDate", endDate)
	params.Set("metrics", joinMetrics(metrics))
	params.Set("dimensions", "country")
	params.Set("sort", "-estimatedRevenue")

	resp, err := c.doRequest(ctx, "GET", analyticsAPIBase, params)
	if err != nil {
		return nil, fmt.Errorf("fetching revenue by country: %w", err)
	}
	defer resp.Body.Close()
	return parseCountryRevenue(resp)
}

// RevenueByVideo fetches revenue grouped by video.
func (c *Client) RevenueByVideo(ctx context.Context, startDate, endDate string, metrics []models.Metric, maxResults int) ([]models.RevenueReport, error) {
	params := url.Values{}
	params.Set("ids", "channel==MINE")
	params.Set("startDate", startDate)
	params.Set("endDate", endDate)
	params.Set("metrics", joinMetrics(metrics))
	params.Set("dimensions", "video")
	params.Set("sort", "-estimatedRevenue")
	if maxResults > 0 {
		params.Set("maxResults", strconv.Itoa(maxResults))
	}

	resp, err := c.doRequest(ctx, "GET", analyticsAPIBase, params)
	if err != nil {
		return nil, fmt.Errorf("fetching revenue by video: %w", err)
	}
	defer resp.Body.Close()
	return parseVideoRevenue(resp)
}

// MonthlyRevenue fetches monthly revenue for a given year.
func (c *Client) MonthlyRevenue(ctx context.Context, year int, metrics []models.Metric) ([]models.RevenueReport, error) {
	start, end := models.MonthlyRevenueDateRange(year)

	params := url.Values{}
	params.Set("ids", "channel==MINE")
	params.Set("startDate", start)
	params.Set("endDate", end)
	params.Set("metrics", joinMetrics(metrics))
	params.Set("dimensions", "month")
	params.Set("sort", "month")

	resp, err := c.doRequest(ctx, "GET", analyticsAPIBase, params)
	if err != nil {
		return nil, fmt.Errorf("fetching monthly revenue: %w", err)
	}
	defer resp.Body.Close()
	return parseMonthlyRevenue(resp)
}

// ChannelAnalytics fetches non-revenue analytics (views, watch time, subscribers).
func (c *Client) ChannelAnalytics(ctx context.Context, startDate, endDate string, metrics []models.Metric) ([]models.RevenueReport, error) {
	params := url.Values{}
	params.Set("ids", "channel==MINE")
	params.Set("startDate", startDate)
	params.Set("endDate", endDate)
	params.Set("metrics", joinMetrics(metrics))
	params.Set("dimensions", "day")
	params.Set("sort", "day")

	resp, err := c.doRequest(ctx, "GET", analyticsAPIBase, params)
	if err != nil {
		return nil, fmt.Errorf("fetching channel analytics: %w", err)
	}
	defer resp.Body.Close()
	return parseDailyRevenue(resp, startDate, endDate)
}

// YPPMetrics fetches the metrics needed for YPP eligibility checking.
func (c *Client) YPPMetrics(ctx context.Context) ([]models.RevenueReport, error) {
	endDate := time.Now().UTC().AddDate(0, 0, -1)
	startDate := endDate.AddDate(-1, 0, 0)

	metrics := []models.Metric{
		models.MetricSubscribersGained,
		models.MetricSubscribersLost,
		models.MetricEstimatedMinutesWatched,
		models.MetricViews,
	}

	return c.ChannelAnalytics(ctx, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"), metrics)
}

// ---- Parsing ----

// analyticsResponse represents the YouTube Analytics API JSON structure.
type analyticsResponse struct {
	ColumnHeaders []struct {
		Name       string `json:"name"`
		ColumnType string `json:"columnType"`
		DataType   string `json:"dataType"`
	} `json:"columnHeaders"`
	Rows [][]interface{} `json:"rows"`
}

// parseDailyRevenue parses daily-dimensioned API response into RevenueReport rows.
func parseDailyRevenue(resp *http.Response, startDate, endDate string) ([]models.RevenueReport, error) {
	var apiResp analyticsResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}

	colIndex := buildColIndex(apiResp.ColumnHeaders)
	now := time.Now().UTC()

	var rows []models.RevenueReport
	for _, row := range apiResp.Rows {
		r := models.RevenueReport{
			Source:    "revenue",
			ChannelID: "MINE",
			FetchedAt: now,
		}

		// Parse date dimension
		if idx, ok := colIndex["day"]; ok && idx < len(row) {
			r.Day = parseDate(fmt.Sprintf("%v", row[idx]))
		}

		// Parse metrics
		r.EstimatedRevenue = getFloat(row, colIndex, "estimatedRevenue")
		r.EstimatedAdRevenue = getFloat(row, colIndex, "estimatedAdRevenue")
		r.EstimatedRedPartnerRevenue = getFloat(row, colIndex, "estimatedRedPartnerRevenue")
		r.GrossRevenue = getFloat(row, colIndex, "grossRevenue")
		r.CPM = getFloat(row, colIndex, "cpm")
		r.PlaybackBasedCPM = getFloat(row, colIndex, "playbackBasedCpm")
		r.AdImpressions = getInt(row, colIndex, "adImpressions")
		r.MonetizedPlaybacks = getInt(row, colIndex, "monetizedPlaybacks")
		r.Views = getInt(row, colIndex, "views")
		r.EstimatedMinutesWatched = getFloat(row, colIndex, "estimatedMinutesWatched")
		r.AverageViewDuration = getFloat(row, colIndex, "averageViewDuration")
		r.SubscribersGained = getInt(row, colIndex, "subscribersGained")
		r.SubscribersLost = getInt(row, colIndex, "subscribersLost")
		r.Likes = getInt(row, colIndex, "likes")
		r.Comments = getInt(row, colIndex, "comments")
		r.Shares = getInt(row, colIndex, "shares")

		rows = append(rows, r)
	}

	return rows, nil
}

// parseCountryRevenue parses country-dimensioned API response.
func parseCountryRevenue(resp *http.Response) ([]models.RevenueReport, error) {
	var apiResp analyticsResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}

	colIndex := buildColIndex(apiResp.ColumnHeaders)
	now := time.Now().UTC()

	var rows []models.RevenueReport
	for _, row := range apiResp.Rows {
		r := models.RevenueReport{
			Source:    "revenue",
			ChannelID: "MINE",
			FetchedAt: now,
		}

		if idx, ok := colIndex["country"]; ok && idx < len(row) {
			r.Country = fmt.Sprintf("%v", row[idx])
		}

		r.EstimatedRevenue = getFloat(row, colIndex, "estimatedRevenue")
		r.EstimatedAdRevenue = getFloat(row, colIndex, "estimatedAdRevenue")
		r.EstimatedRedPartnerRevenue = getFloat(row, colIndex, "estimatedRedPartnerRevenue")
		r.GrossRevenue = getFloat(row, colIndex, "grossRevenue")
		r.CPM = getFloat(row, colIndex, "cpm")
		r.PlaybackBasedCPM = getFloat(row, colIndex, "playbackBasedCpm")
		r.AdImpressions = getInt(row, colIndex, "adImpressions")
		r.MonetizedPlaybacks = getInt(row, colIndex, "monetizedPlaybacks")

		rows = append(rows, r)
	}

	return rows, nil
}

// parseVideoRevenue parses video-dimensioned API response.
func parseVideoRevenue(resp *http.Response) ([]models.RevenueReport, error) {
	var apiResp analyticsResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}

	colIndex := buildColIndex(apiResp.ColumnHeaders)
	now := time.Now().UTC()

	var rows []models.RevenueReport
	for _, row := range apiResp.Rows {
		r := models.RevenueReport{
			Source:    "revenue",
			ChannelID: "MINE",
			FetchedAt: now,
		}

		if idx, ok := colIndex["video"]; ok && idx < len(row) {
			r.VideoID = fmt.Sprintf("%v", row[idx])
		}

		r.EstimatedRevenue = getFloat(row, colIndex, "estimatedRevenue")
		r.EstimatedAdRevenue = getFloat(row, colIndex, "estimatedAdRevenue")
		r.EstimatedRedPartnerRevenue = getFloat(row, colIndex, "estimatedRedPartnerRevenue")
		r.GrossRevenue = getFloat(row, colIndex, "grossRevenue")
		r.CPM = getFloat(row, colIndex, "cpm")
		r.PlaybackBasedCPM = getFloat(row, colIndex, "playbackBasedCpm")
		r.AdImpressions = getInt(row, colIndex, "adImpressions")
		r.MonetizedPlaybacks = getInt(row, colIndex, "monetizedPlaybacks")
		r.Views = getInt(row, colIndex, "views")
		r.EstimatedMinutesWatched = getFloat(row, colIndex, "estimatedMinutesWatched")
		r.AverageViewDuration = getFloat(row, colIndex, "averageViewDuration")

		rows = append(rows, r)
	}

	return rows, nil
}

// parseMonthlyRevenue parses month-dimensioned API response.
func parseMonthlyRevenue(resp *http.Response) ([]models.RevenueReport, error) {
	var apiResp analyticsResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}

	colIndex := buildColIndex(apiResp.ColumnHeaders)
	now := time.Now().UTC()

	var rows []models.RevenueReport
	for _, row := range apiResp.Rows {
		r := models.RevenueReport{
			Source:    "revenue",
			ChannelID: "MINE",
			FetchedAt: now,
		}

		if idx, ok := colIndex["month"]; ok && idx < len(row) {
			r.Month = strPtr(fmt.Sprintf("%v", row[idx]))
		}

		r.EstimatedRevenue = getFloat(row, colIndex, "estimatedRevenue")
		r.EstimatedAdRevenue = getFloat(row, colIndex, "estimatedAdRevenue")
		r.EstimatedRedPartnerRevenue = getFloat(row, colIndex, "estimatedRedPartnerRevenue")
		r.GrossRevenue = getFloat(row, colIndex, "grossRevenue")
		r.CPM = getFloat(row, colIndex, "cpm")
		r.PlaybackBasedCPM = getFloat(row, colIndex, "playbackBasedCpm")
		r.AdImpressions = getInt(row, colIndex, "adImpressions")
		r.MonetizedPlaybacks = getInt(row, colIndex, "monetizedPlaybacks")

		rows = append(rows, r)
	}

	return rows, nil
}

// ---- Helpers ----

func buildColIndex(headers []struct {
	Name       string `json:"name"`
	ColumnType string `json:"columnType"`
	DataType   string `json:"dataType"`
}) map[string]int {
	idx := make(map[string]int)
	for i, h := range headers {
		idx[h.Name] = i
	}
	return idx
}

func getFloat(row []interface{}, colIndex map[string]int, name string) float64 {
	idx, ok := colIndex[name]
	if !ok || idx >= len(row) {
		return 0
	}
	return toFloat64(row[idx])
}

func getInt(row []interface{}, colIndex map[string]int, name string) int64 {
	idx, ok := colIndex[name]
	if !ok || idx >= len(row) {
		return 0
	}
	return toInt64(row[idx])
}

func toFloat64(v interface{}) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case float32:
		return float64(val)
	case int:
		return float64(val)
	case int64:
		return float64(val)
	case string:
		f, _ := strconv.ParseFloat(val, 64)
		return f
	default:
		return 0
	}
}

func toInt64(v interface{}) int64 {
	switch val := v.(type) {
	case float64:
		return int64(val)
	case float32:
		return int64(val)
	case int:
		return int64(val)
	case int64:
		return val
	case string:
		i, _ := strconv.ParseInt(val, 10, 64)
		return i
	default:
		return 0
	}
}

func parseDate(s string) *time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil
	}
	return &t
}

func strPtr(s string) *string {
	return &s
}

func joinMetrics(metrics []models.Metric) string {
	parts := make([]string, len(metrics))
	for i, m := range metrics {
		parts[i] = m.String()
	}
	return strings.Join(parts, ",")
}
