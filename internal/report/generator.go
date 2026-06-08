package report

import (
	"context"
	"fmt"
	"time"

	"money-printer/internal/store"
	"money-printer/internal/ytclient"
	"money-printer/models"
)

// Generator produces revenue reports by combining API fetches with local storage.
type Generator struct {
	db     *store.DB
	client *ytclient.Client
}

// NewGenerator creates a new report generator.
func NewGenerator(db *store.DB, client *ytclient.Client) *Generator {
	return &Generator{db: db, client: client}
}

// MonthlyReport generates a monthly revenue report, fetching from API if needed.
func (g *Generator) MonthlyReport(ctx context.Context, year int, month int) (*models.AnalyticsSummary, error) {
	monthStr := fmt.Sprintf("%d-%02d", year, month)
	channelID := "MINE"

	// Try cache first
	cached, err := g.db.GetMonthlyRevenue(channelID, year)
	if err != nil {
		return nil, fmt.Errorf("checking cache: %w", err)
	}

	// Filter to requested month
	var cachedMonth []models.RevenueReport
	for _, r := range cached {
		if r.Month != nil && *r.Month == monthStr {
			cachedMonth = append(cachedMonth, r)
		}
	}

	if len(cachedMonth) > 0 {
		summary := models.Aggregate(cachedMonth)
		return &summary, nil
	}

	// Fetch from API
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	endDate := startDate.AddDate(0, 1, -1)

	rows, err := g.client.RevenueReport(ctx, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"), models.RevenueMetrics())
	if err != nil {
		return nil, fmt.Errorf("fetching revenue: %w", err)
	}

	// Store results
	if err := g.db.UpsertRevenueReports(rows); err != nil {
		return nil, fmt.Errorf("caching results: %w", err)
	}

	summary := models.Aggregate(rows)
	return &summary, nil
}

// MonthlySummary returns the aggregated summary for an entire month.
func (g *Generator) MonthlySummary(ctx context.Context, year int, month int) (*models.AnalyticsSummary, error) {
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	endDate := startDate.AddDate(0, 1, -1)
	channelID := "MINE"

	// Try cache
	cached, err := g.db.GetDailyRevenue(channelID, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"))
	if err != nil {
		return nil, fmt.Errorf("checking cache: %w", err)
	}

	// Use cache if we have data for the full month or at least some data less than 1hr old
	if len(cached) > 0 {
		newest := cached[len(cached)-1].FetchedAt
		if time.Since(newest) < time.Hour || len(cached) >= 28 {
			summary := models.Aggregate(cached)
			return &summary, nil
		}
	}

	// Fetch from API
	rows, err := g.client.RevenueReport(ctx,
		startDate.Format("2006-01-02"),
		endDate.Format("2006-01-02"),
		append(models.RevenueMetrics(), models.StandardMetrics()...),
	)
	if err != nil {
		return nil, fmt.Errorf("fetching monthly summary: %w", err)
	}

	// Add monthly dimension
	for i := range rows {
		ms := monthStr(year, month)
		rows[i].Month = &ms
	}

	if err := g.db.UpsertRevenueReports(rows); err != nil {
		return nil, fmt.Errorf("caching results: %w", err)
	}

	summary := models.Aggregate(rows)
	return &summary, nil
}

// TopVideos fetches and caches top videos by revenue for a date range.
func (g *Generator) TopVideos(ctx context.Context, from, to string, limit int) ([]models.RevenueReport, error) {
	rows, err := g.client.RevenueByVideo(ctx, from, to, models.RevenueMetrics(), limit)
	if err != nil {
		return nil, fmt.Errorf("fetching top videos: %w", err)
	}

	// Also store individual rows
	if err := g.db.UpsertRevenueReports(rows); err != nil {
		return nil, fmt.Errorf("caching results: %w", err)
	}

	return rows, nil
}

// CountryRevenue fetches revenue grouped by country.
func (g *Generator) CountryRevenue(ctx context.Context, from, to string) ([]models.RevenueReport, error) {
	return g.client.RevenueByCountry(ctx, from, to, models.RevenueMetrics())
}

// RevenueTrend fetches daily revenue for sparkline/trend display.
func (g *Generator) RevenueTrend(ctx context.Context, days int) ([]float64, []string, error) {
	endDate := time.Now().UTC().AddDate(0, 0, -1)
	startDate := endDate.AddDate(0, 0, -(days - 1))

	channelID := "MINE"

	// Try cache
	cached, err := g.db.GetDailyRevenue(channelID, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"))
	if err != nil {
		return nil, nil, fmt.Errorf("checking cache: %w", err)
	}

	var rows []models.RevenueReport
	if len(cached) > 0 {
		newest := cached[len(cached)-1].FetchedAt
		if time.Since(newest) < time.Hour {
			rows = cached
		}
	}

	if rows == nil {
		rows, err = g.client.RevenueReport(ctx,
			startDate.Format("2006-01-02"),
			endDate.Format("2006-01-02"),
			[]models.Metric{models.MetricEstimatedRevenue},
		)
		if err != nil {
			return nil, nil, fmt.Errorf("fetching trend: %w", err)
		}
		if err := g.db.UpsertRevenueReports(rows); err != nil {
			return nil, nil, fmt.Errorf("caching trend: %w", err)
		}
	}

	var values []float64
	var labels []string
	for _, r := range rows {
		values = append(values, r.EstimatedRevenue)
		label := ""
		if r.Day != nil {
			label = r.Day.Format("01/02")
		}
		labels = append(labels, label)
	}

	return values, labels, nil
}

// FetchAndStoreChannel fetches channel metadata and stores it.
func (g *Generator) FetchAndStoreChannel(ctx context.Context) (*models.Channel, error) {
	channel, err := g.client.GetChannel(ctx, "mine")
	if err != nil {
		return nil, fmt.Errorf("fetching channel: %w", err)
	}

	channel.FetchedAt = time.Now().UTC()
	if err := g.db.SaveChannel(channel); err != nil {
		return nil, fmt.Errorf("storing channel: %w", err)
	}

	return channel, nil
}

// FetchAndStoreVideos fetches recent videos via the uploads playlist and stores them.
func (g *Generator) FetchAndStoreVideos(ctx context.Context, maxResults int) error {
	// Get the uploads playlist ID
	uploadsID, err := g.client.GetUploadsPlaylistID(ctx, "mine")
	if err != nil {
		return fmt.Errorf("getting uploads playlist: %w", err)
	}

	// Fetch videos from the uploads playlist
	videos, err := g.client.GetPlaylistVideos(ctx, uploadsID, int64(maxResults))
	if err != nil {
		return fmt.Errorf("fetching videos: %w", err)
	}

	for _, v := range videos {
		v.FetchedAt = time.Now().UTC()
		if err := g.db.SaveVideo(v); err != nil {
			return fmt.Errorf("storing video %s: %w", v.ID, err)
		}
	}

	return nil
}

func monthStr(year, month int) string {
	return fmt.Sprintf("%d-%02d", year, month)
}
