package render

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
	"money-printer/models"
)

var (
	headerColor = color.New(color.FgCyan, color.Bold)
	greenColor  = color.New(color.FgGreen)
	redColor    = color.New(color.FgRed)
	yellowColor = color.New(color.FgYellow)
	dimColor    = color.New(color.Faint)
)

// Title prints a section header.
func Title(w io.Writer, title string) {
	fmt.Fprintln(w, "")
	headerColor.Fprintf(w, "══ %s ══", title)
	fmt.Fprintln(w, "")
}

// Currency formats a float as USD currency.
func Currency(amount float64) string {
	if amount < 0 {
		return redColor.Sprintf("$%.2f", amount)
	}
	return fmt.Sprintf("$%.2f", amount)
}

// Green formats a string in green.
func Green(s string) string {
	return greenColor.Sprint(s)
}

// Red formats a string in red.
func Red(s string) string {
	return redColor.Sprint(s)
}

// Yellow formats a string in yellow.
func Yellow(s string) string {
	return yellowColor.Sprint(s)
}

// Dim formats a string as dimmed.
func Dim(s string) string {
	return dimColor.Sprint(s)
}

// RevenueTable renders revenue reports as a terminal table.
func RevenueTable(w io.Writer, rows []models.RevenueReport) {
	if len(rows) == 0 {
		fmt.Fprintln(w, Dim("  No data available."))
		return
	}

	table := tablewriter.NewWriter(w)
	table.SetHeader([]string{"Day", "Revenue", "CPM", "Impressions", "Views", "Watch Time"})
	table.SetAutoWrapText(false)
	table.SetAutoFormatHeaders(true)
	table.SetBorder(false)
	table.SetCenterSeparator("")
	table.SetColumnSeparator(" ")
	table.SetRowSeparator("")
	table.SetHeaderLine(false)
	table.SetTablePadding("  ")

	for _, r := range rows {
		watchHrs := r.EstimatedMinutesWatched / 60
		table.Append([]string{
			formatDay(r.Day),
			Currency(r.EstimatedRevenue),
			fmt.Sprintf("$%.2f", r.CPM),
			fmt.Sprintf("%d", r.AdImpressions),
			FormatNumber(r.Views),
			fmt.Sprintf("%.1fh", watchHrs),
		})
	}

	table.Render()
}

// MonthlyTable renders monthly revenue as a terminal table.
func MonthlyTable(w io.Writer, rows []models.RevenueReport) {
	if len(rows) == 0 {
		fmt.Fprintln(w, Dim("  No data available."))
		return
	}

	table := tablewriter.NewWriter(w)
	table.SetHeader([]string{"Month", "Revenue", "CPM", "Impressions", "Views"})
	table.SetAutoWrapText(false)
	table.SetBorder(false)
	table.SetCenterSeparator("")
	table.SetColumnSeparator(" ")
	table.SetRowSeparator("")
	table.SetHeaderLine(false)
	table.SetTablePadding("  ")

	for _, r := range rows {
		month := ""
		if r.Month != nil {
			month = *r.Month
		}
		table.Append([]string{
			month,
			Currency(r.EstimatedRevenue),
			fmt.Sprintf("$%.2f", r.CPM),
			fmt.Sprintf("%d", r.AdImpressions),
			FormatNumber(r.Views),
		})
	}

	table.Render()
}

// VideoTable renders video revenue as a terminal table.
func VideoTable(w io.Writer, rows []models.RevenueReport, videoTitles map[string]string) {
	if len(rows) == 0 {
		fmt.Fprintln(w, Dim("  No data available."))
		return
	}

	table := tablewriter.NewWriter(w)
	table.SetHeader([]string{"Video", "Revenue", "CPM", "Impressions", "Views"})
	table.SetAutoWrapText(false)
	table.SetBorder(false)
	table.SetCenterSeparator("")
	table.SetColumnSeparator(" ")
	table.SetRowSeparator("")
	table.SetHeaderLine(false)
	table.SetTablePadding("  ")

	for _, r := range rows {
		title := r.VideoID
		if t, ok := videoTitles[r.VideoID]; ok && t != "" {
			title = truncate(t, 40)
		}
		table.Append([]string{
			title,
			Currency(r.EstimatedRevenue),
			fmt.Sprintf("$%.2f", r.CPM),
			fmt.Sprintf("%d", r.AdImpressions),
			FormatNumber(r.Views),
		})
	}

	table.Render()
}

// CountryTable renders country revenue as a terminal table.
func CountryTable(w io.Writer, rows []models.RevenueReport) {
	if len(rows) == 0 {
		fmt.Fprintln(w, Dim("  No data available."))
		return
	}

	table := tablewriter.NewWriter(w)
	table.SetHeader([]string{"Country", "Revenue", "CPM", "Impressions"})
	table.SetAutoWrapText(false)
	table.SetBorder(false)
	table.SetCenterSeparator("")
	table.SetColumnSeparator(" ")
	table.SetRowSeparator("")
	table.SetHeaderLine(false)
	table.SetTablePadding("  ")

	for _, r := range rows {
		table.Append([]string{
			r.Country,
			Currency(r.EstimatedRevenue),
			fmt.Sprintf("$%.2f", r.CPM),
			fmt.Sprintf("%d", r.AdImpressions),
		})
	}

	table.Render()
}

// Summary renders an analytics summary box.
func Summary(w io.Writer, s models.AnalyticsSummary) {
	fmt.Fprintln(w, "")
	fmt.Fprintf(w, "  %-25s %s\n", "Estimated Revenue:", Green(Currency(s.TotalEstimatedRevenue)))
	fmt.Fprintf(w, "  %-25s %s\n", "Total Views:", FormatNumber(s.TotalViews))

	watchHrs := s.TotalMinutesWatched / 60
	fmt.Fprintf(w, "  %-25s %.1f hours\n", "Watch Time:", watchHrs)

	fmt.Fprintf(w, "  %-25s %s\n", "Ad Impressions:", FormatNumber(s.TotalAdImpressions))
	fmt.Fprintf(w, "  %-25s %s\n", "Avg CPM:", Currency(s.AvgCPM))

	if s.OverallAvgViewDuration > 0 {
		mins := int(s.OverallAvgViewDuration) / 60
		secs := int(s.OverallAvgViewDuration) % 60
		fmt.Fprintf(w, "  %-25s %dm %ds\n", "Avg View Duration:", mins, secs)
	}

	fmt.Fprintf(w, "  %-25s %s\n", "Subscribers Gained:", Green(FormatNumber(s.TotalSubscribersGained)))
	fmt.Fprintf(w, "  %-25s %s\n", "Subscribers Lost:", Red(FormatNumber(s.TotalSubscribersLost)))
	fmt.Fprintf(w, "  %-25s %s\n", "Likes:", FormatNumber(s.TotalLikes))
	fmt.Fprintf(w, "  %-25s %s\n", "Comments:", FormatNumber(s.TotalComments))
	fmt.Fprintf(w, "  %-25s %s\n", "Shares:", FormatNumber(s.TotalShares))
	fmt.Fprintln(w, "")
}

// YPPStatus renders YPP eligibility status.
func YPPStatus(w io.Writer, result models.YPPResult) {
	thresholds := result.Thresholds

	fmt.Fprintln(w, "")
	headerColor.Fprintf(w, "══ YouTube Partner Program Eligibility ══")
	fmt.Fprintln(w, "")

	// Subscribers
	subBar := progressBar(result.SubscriberProgress, 20)
	subStatus := Green("✓")
	if !result.SubscribersMet {
		subStatus = Red("✗")
	}
	fmt.Fprintf(w, "  %s Subscribers:  %s / %s  %s\n",
		subStatus,
		FormatNumber(thresholds.MinSubscribers),
		FormatNumber(thresholds.MinSubscribers),
		subBar)

	if result.Path == "longform" {
		watchBar := progressBar(result.WatchHourProgress, 20)
		watchStatus := Green("✓")
		if !result.WatchHoursMet {
			watchStatus = Red("✗")
		}
		fmt.Fprintf(w, "  %s Watch Hours:  %.0f / %.0f hrs  %s\n",
			watchStatus,
			result.WatchHourProgress*float64(thresholds.MinWatchHours12Months),
			thresholds.MinWatchHours12Months,
			watchBar)
	} else {
		shortsBar := progressBar(result.ShortsViewsProgress, 20)
		shortsStatus := Green("✓")
		if !result.ShortsViewsMet {
			shortsStatus = Red("✗")
		}
		fmt.Fprintf(w, "  %s Shorts Views: %s / %s  %s\n",
			shortsStatus,
			FormatNumber(int64(result.ShortsViewsProgress*float64(thresholds.MinShortsViews90Days))),
			FormatNumber(thresholds.MinShortsViews90Days),
			shortsBar)
	}

	fmt.Fprintln(w, "")
	if result.Eligible {
		fmt.Fprintln(w, Green("  ✓ You are eligible for YPP!"))
	} else {
		fmt.Fprintln(w, Yellow("  ✗ Not yet eligible. Keep going!"))
	}
	fmt.Fprintln(w, "")
}

// ProgressBar renders a single progress bar to the writer.
func ProgressBar(w io.Writer, label string, current, target int64, width int) {
	p := float64(0)
	if target > 0 {
		p = float64(current) / float64(target)
		if p > 1 {
			p = 1
		}
	}
	bar := progressBar(p, width)
	fmt.Fprintf(w, "  %s: %s / %s  %s\n", label, FormatNumber(current), FormatNumber(target), bar)
}

// Sparkline renders a simple ASCII sparkline from float64 values.
func Sparkline(w io.Writer, values []float64, label string) {
	if len(values) == 0 {
		return
	}

	blocks := []string{"▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}
	maxVal := values[0]
	for _, v := range values {
		if v > maxVal {
			maxVal = v
		}
	}

	fmt.Fprintf(w, "  %s: ", label)
	for _, v := range values {
		idx := 0
		if maxVal > 0 {
			idx = int((v / maxVal) * float64(len(blocks)-1))
			if idx < 0 {
				idx = 0
			}
			if idx >= len(blocks) {
				idx = len(blocks) - 1
			}
		}
		fmt.Fprint(w, blocks[idx])
	}
	fmt.Fprintln(w, "")
}

// ProgressBarBig renders a large progress bar with percentage.
func ProgressBarBig(w io.Writer, label string, pct float64, width int) {
	filled := int(pct * float64(width))
	if filled > width {
		filled = width
	}
	bar := greenColor.Sprint(strings.Repeat("█", filled)) + dimColor.Sprint(strings.Repeat("░", width-filled))
	fmt.Fprintf(w, "  %s: %s %.1f%%\n", label, bar, pct*100)
}

func progressBar(pct float64, width int) string {
	if pct > 1 {
		pct = 1
	}
	if pct < 0 {
		pct = 0
	}
	filled := int(pct * float64(width))
	if pct >= 1 {
		return greenColor.Sprint(strings.Repeat("█", filled))
	}
	return greenColor.Sprint(strings.Repeat("█", filled)) + dimColor.Sprint(strings.Repeat("░", width-filled))
}

func formatDay(d *time.Time) string {
	if d == nil {
		return ""
	}
	return d.Format("2006-01-02")
}

func FormatNumber(n int64) string {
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

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
