package report

import (
	"encoding/csv"
	"fmt"
	"html"
	"os"
	"time"

	"money-printer/models"
)

// ExportCSV writes revenue reports to a CSV file.
func ExportCSV(filename string, rows []models.RevenueReport) error {
	f, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("creating CSV file: %w", err)
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	// Header
	header := []string{"Day", "Month", "Country", "Video ID", "Channel ID",
		"Estimated Revenue", "Ad Revenue", "CPM", "Ad Impressions", "Views",
		"Watch Time (min)", "Avg View Duration", "Subscribers Gained",
		"Subscribers Lost", "Likes", "Comments", "Shares", "Finalized"}
	if err := w.Write(header); err != nil {
		return err
	}

	for _, r := range rows {
		day := ""
		if r.Day != nil {
			day = r.Day.Format("2006-01-02")
		}
		month := ""
		if r.Month != nil {
			month = *r.Month
		}
		finalized := "no"
		if r.Finalized {
			finalized = "yes"
		}
		record := []string{
			day, month, r.Country, r.VideoID, r.ChannelID,
			fmt.Sprintf("%.2f", r.EstimatedRevenue),
			fmt.Sprintf("%.2f", r.EstimatedAdRevenue),
			fmt.Sprintf("%.2f", r.CPM),
			fmt.Sprintf("%d", r.AdImpressions),
			fmt.Sprintf("%d", r.Views),
			fmt.Sprintf("%.1f", r.EstimatedMinutesWatched),
			fmt.Sprintf("%.1f", r.AverageViewDuration),
			fmt.Sprintf("%d", r.SubscribersGained),
			fmt.Sprintf("%d", r.SubscribersLost),
			fmt.Sprintf("%d", r.Likes),
			fmt.Sprintf("%d", r.Comments),
			fmt.Sprintf("%d", r.Shares),
			finalized,
		}
		if err := w.Write(record); err != nil {
			return err
		}
	}

	return nil
}

// ExportHTML generates an HTML revenue report.
func ExportHTML(filename string, summary *models.AnalyticsSummary, title string) error {
	f, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("creating HTML file: %w", err)
	}
	defer f.Close()

	now := time.Now().UTC().Format("2006-01-02 15:04 UTC")

	fmt.Fprintf(f, `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>%s</title>
<style>
body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif; max-width: 900px; margin: 2em auto; padding: 0 1em; color: #333; }
h1 { color: #1a1a2e; border-bottom: 2px solid #e94560; padding-bottom: 0.3em; }
h2 { color: #16213e; margin-top: 1.5em; }
.summary { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 1em; margin: 1em 0; }
.card { background: #f8f9fa; border-radius: 8px; padding: 1em; border-left: 4px solid #e94560; }
.card .label { font-size: 0.85em; color: #666; text-transform: uppercase; letter-spacing: 0.05em; }
.card .value { font-size: 1.5em; font-weight: bold; color: #1a1a2e; margin-top: 0.2em; }
table { width: 100%%; border-collapse: collapse; margin-top: 1em; }
th { background: #16213e; color: white; text-align: left; padding: 0.75em; }
td { padding: 0.75em; border-bottom: 1px solid #eee; }
tr:hover td { background: #f8f9fa; }
.revenue { color: #2e7d32; font-weight: bold; }
.footer { margin-top: 2em; padding-top: 1em; border-top: 1px solid #eee; color: #999; font-size: 0.85em; }
</style>
</head>
<body>
<h1>%s</h1>
<p>Generated: %s</p>

<h2>Summary</h2>
<div class="summary">
<div class="card"><div class="label">Estimated Revenue</div><div class="value">$%.2f</div></div>
<div class="card"><div class="label">Total Views</div><div class="value">%s</div></div>
<div class="card"><div class="label">Ad Impressions</div><div class="value">%s</div></div>
<div class="card"><div class="label">Avg CPM</div><div class="value">$%.2f</div></div>
<div class="card"><div class="label">Watch Time</div><div class="value">%.1f hrs</div></div>
<div class="card"><div class="label">Net Subscribers</div><div class="value">%s</div></div>
<div class="card"><div class="label">Likes</div><div class="value">%s</div></div>
<div class="card"><div class="label">Comments</div><div class="value">%s</div></div>
</div>

<h2>Daily Breakdown</h2>
<table>
<tr><th>Day</th><th>Revenue</th><th>CPM</th><th>Impressions</th><th>Views</th><th>Watch (hrs)</th></tr>`,
		html.EscapeString(title),
		html.EscapeString(title),
		now,
		summary.TotalEstimatedRevenue,
		formatNum(int64(summary.TotalViews)),
		formatNum(int64(summary.TotalAdImpressions)),
		summary.AvgCPM,
		summary.TotalMinutesWatched/60,
		formatNum(summary.NetSubscribers),
		formatNum(int64(summary.TotalLikes)),
		formatNum(int64(summary.TotalComments)),
	)

	for _, r := range summary.Rows {
		day := ""
		if r.Day != nil {
			day = r.Day.Format("2006-01-02")
		}
		fmt.Fprintf(f, `<tr>
<td>%s</td><td class="revenue">$%.2f</td><td>$%.2f</td><td>%s</td><td>%s</td><td>%.1f</td></tr>`,
			day, r.EstimatedRevenue, r.CPM,
			formatNum(int64(r.AdImpressions)),
			formatNum(int64(r.Views)),
			r.EstimatedMinutesWatched/60,
		)
	}

	fmt.Fprintf(f, `</table>
<div class="footer">money-printer revenue report — generated %s</div>
</body></html>`, now)

	return nil
}

func formatNum(n int64) string {
	if n >= 1_000_000_000 {
		return fmt.Sprintf("%.1fB", float64(n)/1_000_000_000)
	}
	if n >= 1_000_000 {
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	}
	if n >= 1_000 {
		return fmt.Sprintf("%.1fK", float64(n)/1_000)
	}
	return fmt.Sprintf("%d", n)
}
