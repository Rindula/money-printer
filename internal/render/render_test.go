package render

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"money-printer/models"
)

func TestCurrency(t *testing.T) {
	tests := []struct {
		name   string
		amount float64
		wantContains string
	}{
		{"positive", 100.50, "$100.50"},
		{"zero", 0, "$0.00"},
		{"negative", -50.25, "50.25"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Currency(tt.amount)
			if !strings.Contains(got, tt.wantContains) {
				t.Errorf("Currency(%f) = %q, want containing %q", tt.amount, got, tt.wantContains)
			}
		})
	}
}

func TestGreen(t *testing.T) {
	s := Green("test")
	if s == "" {
		t.Error("Green() returned empty string")
	}
}

func TestRed(t *testing.T) {
	s := Red("test")
	if s == "" {
		t.Error("Red() returned empty string")
	}
}

func TestYellow(t *testing.T) {
	s := Yellow("test")
	if s == "" {
		t.Error("Yellow() returned empty string")
	}
}

func TestDim(t *testing.T) {
	s := Dim("test")
	if s == "" {
		t.Error("Dim() returned empty string")
	}
}

func TestFormatNumber(t *testing.T) {
	tests := []struct {
		n    int64
		want string
	}{
		{0, "0"},
		{100, "100"},
		{999, "999"},
		{1000, "1.0K"},
		{1500, "1.5K"},
		{999999, "1000.0K"},
		{1000000, "1.0M"},
		{1500000, "1.5M"},
		{1000000000, "1.0B"},
		{2500000000, "2.5B"},
	}
	for _, tt := range tests {
		if got := FormatNumber(tt.n); got != tt.want {
			t.Errorf("FormatNumber(%d) = %q, want %q", tt.n, got, tt.want)
		}
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		s      string
		maxLen int
		want   string
	}{
		{"short", 10, "short"},
		{"exactly10!", 10, "exactly10!"},
		{"this is a very long string", 10, "this is..."},
		{"abc", 3, "abc"},
		{"abcd", 3, "..."},
	}
	for _, tt := range tests {
		if got := truncate(tt.s, tt.maxLen); got != tt.want {
			t.Errorf("truncate(%q, %d) = %q, want %q", tt.s, tt.maxLen, got, tt.want)
		}
	}
}

func TestRevenueTable(t *testing.T) {
	var buf bytes.Buffer
	day := time.Date(2025, 7, 15, 0, 0, 0, 0, time.UTC)
	rows := []models.RevenueReport{
		{
			Day:                &day,
			EstimatedRevenue:   100.50,
			CPM:                5.0,
			AdImpressions:      5000,
			Views:              10000,
			EstimatedMinutesWatched: 500,
		},
	}
	// Should not panic
	RevenueTable(&buf, rows)
}

func TestRevenueTableEmpty(t *testing.T) {
	var buf bytes.Buffer
	RevenueTable(&buf, nil)
	if buf.Len() == 0 {
		t.Error("expected output for empty table")
	}
}

func TestMonthlyTable(t *testing.T) {
	var buf bytes.Buffer
	month := "2025-07"
	rows := []models.RevenueReport{
		{Month: &month, EstimatedRevenue: 1000, CPM: 5.0, AdImpressions: 10000, Views: 50000},
	}
	MonthlyTable(&buf, rows)
}

func TestMonthlyTableEmpty(t *testing.T) {
	var buf bytes.Buffer
	MonthlyTable(&buf, nil)
	if buf.Len() == 0 {
		t.Error("expected output for empty table")
	}
}

func TestVideoTable(t *testing.T) {
	var buf bytes.Buffer
	rows := []models.RevenueReport{
		{VideoID: "vid1", EstimatedRevenue: 100, CPM: 5.0, AdImpressions: 5000, Views: 10000},
	}
	titles := map[string]string{"vid1": "My Video Title"}
	VideoTable(&buf, rows, titles)
}

func TestVideoTableEmpty(t *testing.T) {
	var buf bytes.Buffer
	VideoTable(&buf, nil, nil)
	if buf.Len() == 0 {
		t.Error("expected output for empty table")
	}
}

func TestCountryTable(t *testing.T) {
	var buf bytes.Buffer
	rows := []models.RevenueReport{
		{Country: "US", EstimatedRevenue: 100, CPM: 5.0, AdImpressions: 5000},
		{Country: "DE", EstimatedRevenue: 50, CPM: 4.0, AdImpressions: 3000},
	}
	CountryTable(&buf, rows)
}

func TestCountryTableEmpty(t *testing.T) {
	var buf bytes.Buffer
	CountryTable(&buf, nil)
	if buf.Len() == 0 {
		t.Error("expected output for empty table")
	}
}

func TestSummary(t *testing.T) {
	var buf bytes.Buffer
	summary := models.AnalyticsSummary{
		TotalEstimatedRevenue:   1000.50,
		TotalViews:              50000,
		TotalAdImpressions:      10000,
		AvgCPM:                  5.0,
		TotalMinutesWatched:     5000,
		NetSubscribers:          100,
		TotalLikes:              500,
		TotalComments:           50,
		TotalShares:             25,
		OverallAvgViewDuration:  120,
	}
	Summary(&buf, summary)
}

func TestSummaryZeroDuration(t *testing.T) {
	var buf bytes.Buffer
	summary := models.AnalyticsSummary{
		TotalEstimatedRevenue: 100,
		OverallAvgViewDuration: 0,
	}
	Summary(&buf, summary)
}

func TestYPPStatus(t *testing.T) {
	var buf bytes.Buffer
	th := models.Current()
	ch := &models.Channel{
		SubscriberCount:   2000,
		WatchHours12Months: 5000,
	}
	result := ch.YPPStatus(th, "longform")
	YPPStatus(&buf, result)
}

func TestYPPStatusNotEligible(t *testing.T) {
	var buf bytes.Buffer
	th := models.Current()
	ch := &models.Channel{
		SubscriberCount:   500,
		WatchHours12Months: 2000,
	}
	result := ch.YPPStatus(th, "longform")
	YPPStatus(&buf, result)
}

func TestProgressBar(t *testing.T) {
	var buf bytes.Buffer
	ProgressBar(&buf, "Test", 50, 100, 20)
	output := buf.String()
	if !strings.Contains(output, "Test") {
		t.Error("progress bar missing label")
	}
}

func TestProgressBarFull(t *testing.T) {
	var buf bytes.Buffer
	ProgressBar(&buf, "Full", 100, 100, 20)
}

func TestProgressBarOver(t *testing.T) {
	var buf bytes.Buffer
	ProgressBar(&buf, "Over", 200, 100, 20)
}

func TestProgressBarBig(t *testing.T) {
	var buf bytes.Buffer
	ProgressBarBig(&buf, "Test", 0.75, 20)
	output := buf.String()
	if !strings.Contains(output, "75.0%") {
		t.Errorf("progress bar big missing percentage, got: %s", output)
	}
}

func TestSparkline(t *testing.T) {
	var buf bytes.Buffer
	values := []float64{1, 2, 3, 4, 5, 4, 3, 2, 1}
	Sparkline(&buf, values, "Revenue")
	output := buf.String()
	if !strings.Contains(output, "Revenue") {
		t.Error("sparkline missing label")
	}
}

func TestSparklineEmpty(t *testing.T) {
	var buf bytes.Buffer
	Sparkline(&buf, nil, "Empty")
	if buf.Len() != 0 {
		t.Error("sparkline should produce no output for empty values")
	}
}

func TestSparklineSingle(t *testing.T) {
	var buf bytes.Buffer
	Sparkline(&buf, []float64{42}, "Single")
}

func TestSparklineZeros(t *testing.T) {
	var buf bytes.Buffer
	Sparkline(&buf, []float64{0, 0, 0}, "Zeros")
}

func TestTitle(t *testing.T) {
	var buf bytes.Buffer
	Title(&buf, "Test Title")
	output := buf.String()
	if !strings.Contains(output, "Test Title") {
		t.Error("Title() missing title text")
	}
}
