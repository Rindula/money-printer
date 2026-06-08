package models

import (
	"testing"
	"time"
)

func TestMetricString(t *testing.T) {
	tests := []struct {
		m    Metric
		want string
	}{
		{MetricEstimatedRevenue, "estimatedRevenue"},
		{MetricViews, "views"},
		{MetricCPM, "cpm"},
		{MetricSubscribersGained, "subscribersGained"},
		{Metric("custom"), "custom"},
	}
	for _, tt := range tests {
		if got := tt.m.String(); got != tt.want {
			t.Errorf("Metric.String() = %q, want %q", got, tt.want)
		}
	}
}

func TestRevenueMetrics(t *testing.T) {
	m := RevenueMetrics()
	if len(m) == 0 {
		t.Fatal("RevenueMetrics() returned empty slice")
	}
	// Should contain estimatedRevenue
	found := false
	for _, metric := range m {
		if metric == MetricEstimatedRevenue {
			found = true
			break
		}
	}
	if !found {
		t.Error("RevenueMetrics() missing MetricEstimatedRevenue")
	}
}

func TestStandardMetrics(t *testing.T) {
	m := StandardMetrics()
	if len(m) == 0 {
		t.Fatal("StandardMetrics() returned empty slice")
	}
	// Should contain views
	found := false
	for _, metric := range m {
		if metric == MetricViews {
			found = true
			break
		}
	}
	if !found {
		t.Error("StandardMetrics() missing MetricViews")
	}
}

func TestAllMetrics(t *testing.T) {
	all := AllMetrics()
	revenue := RevenueMetrics()
	standard := StandardMetrics()
	expectedLen := len(revenue) + len(standard)
	if len(all) != expectedLen {
		t.Errorf("AllMetrics() length = %d, want %d", len(all), expectedLen)
	}
}

func TestRevenueMetricsFor(t *testing.T) {
	tests := []struct {
		name    string
		metrics []Metric
		want    string
	}{
		{"single", []Metric{MetricViews}, "views"},
		{"multiple", []Metric{MetricViews, MetricEstimatedRevenue}, "views,estimatedRevenue"},
		{"empty", []Metric{}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RevenueMetricsFor(tt.metrics); got != tt.want {
				t.Errorf("RevenueMetricsFor() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDailyRevenueDateRange(t *testing.T) {
	start, end := DailyRevenueDateRange(30)
	startTime, err := time.Parse("2006-01-02", start)
	if err != nil {
		t.Fatalf("DailyRevenueDateRange() start not valid: %v", err)
	}
	endTime, err := time.Parse("2006-01-02", end)
	if err != nil {
		t.Fatalf("DailyRevenueDateRange() end not valid: %v", err)
	}
	// End should be yesterday
	expectedEnd := time.Now().UTC().AddDate(0, 0, -1)
	if !endTime.Truncate(24 * time.Hour).Equal(expectedEnd.Truncate(24 * time.Hour)) {
		t.Errorf("end = %s, want yesterday", end)
	}
	// Start should be 29 days before end
	diff := endTime.Sub(startTime)
	if diff != 29*24*time.Hour {
		t.Errorf("date range = %v, want 29 days", diff)
	}
}

func TestMonthlyRevenueDateRange(t *testing.T) {
	start, end := MonthlyRevenueDateRange(2025)
	if start != "2025-01-01" {
		t.Errorf("start = %q, want %q", start, "2025-01-01")
	}
	if end != "2025-12-31" {
		t.Errorf("end = %q, want %q", end, "2025-12-31")
	}
}

func TestDimensionString(t *testing.T) {
	tests := []struct {
		d    Dimension
		want string
	}{
		{DimensionDay, "day"},
		{DimensionMonth, "month"},
		{DimensionCountry, "country"},
		{DimensionVideo, "video"},
	}
	for _, tt := range tests {
		if got := tt.d.String(); got != tt.want {
			t.Errorf("Dimension.String() = %q, want %q", got, tt.want)
		}
	}
}

func TestYPPThresholdsCurrent(t *testing.T) {
	th := Current()
	if th.MinSubscribers != 1000 {
		t.Errorf("MinSubscribers = %d, want 1000", th.MinSubscribers)
	}
	if th.MinWatchHours12Months != 4000 {
		t.Errorf("MinWatchHours12Months = %f, want 4000", th.MinWatchHours12Months)
	}
	if th.MinShortsViews90Days != 10_000_000 {
		t.Errorf("MinShortsViews90Days = %d, want 10000000", th.MinShortsViews90Days)
	}
}

func TestChannelYPPStatusLongformEligible(t *testing.T) {
	th := Current()
	ch := &Channel{
		SubscriberCount:   2000,
		WatchHours12Months: 5000,
	}
	result := ch.YPPStatus(th, "longform")
	if !result.Eligible {
		t.Error("expected eligible for longform YPP")
	}
	if !result.SubscribersMet {
		t.Error("expected subscribers met")
	}
	if !result.WatchHoursMet {
		t.Error("expected watch hours met")
	}
	if result.SubscriberProgress != 1.0 {
		t.Errorf("subscriber progress = %f, want 1.0", result.SubscriberProgress)
	}
}

func TestChannelYPPStatusLongformNotEligible(t *testing.T) {
	th := Current()
	ch := &Channel{
		SubscriberCount:   500,
		WatchHours12Months: 2000,
	}
	result := ch.YPPStatus(th, "longform")
	if result.Eligible {
		t.Error("expected not eligible for longform YPP")
	}
	if result.SubscribersMet {
		t.Error("expected subscribers not met")
	}
	if result.WatchHoursMet {
		t.Error("expected watch hours not met")
	}
	if result.SubscriberProgress != 0.5 {
		t.Errorf("subscriber progress = %f, want 0.5", result.SubscriberProgress)
	}
	if result.WatchHourProgress != 0.5 {
		t.Errorf("watch hour progress = %f, want 0.5", result.WatchHourProgress)
	}
}

func TestChannelYPPStatusShortsEligible(t *testing.T) {
	th := Current()
	ch := &Channel{
		SubscriberCount:  2000,
		ShortsViews90Days: 15_000_000,
	}
	result := ch.YPPStatus(th, "shorts")
	if !result.Eligible {
		t.Error("expected eligible for shorts YPP")
	}
	if !result.ShortsViewsMet {
		t.Error("expected shorts views met")
	}
}

func TestChannelYPPStatusShortsNotEligible(t *testing.T) {
	th := Current()
	ch := &Channel{
		SubscriberCount:  2000,
		ShortsViews90Days: 5_000_000,
	}
	result := ch.YPPStatus(th, "shorts")
	if result.Eligible {
		t.Error("expected not eligible for shorts YPP")
	}
	if result.ShortsViewsMet {
		t.Error("expected shorts views not met")
	}
	if result.ShortsViewsProgress != 0.5 {
		t.Errorf("shorts views progress = %f, want 0.5", result.ShortsViewsProgress)
	}
}

func TestChannelYPPStatusProgressCapped(t *testing.T) {
	th := Current()
	ch := &Channel{
		SubscriberCount:   5000,
		WatchHours12Months: 10000,
	}
	result := ch.YPPStatus(th, "longform")
	if result.SubscriberProgress != 1.0 {
		t.Errorf("subscriber progress should be capped at 1.0, got %f", result.SubscriberProgress)
	}
	if result.WatchHourProgress != 1.0 {
		t.Errorf("watch hour progress should be capped at 1.0, got %f", result.WatchHourProgress)
	}
}

func TestChannelYPPStatusProgressZeroTarget(t *testing.T) {
	th := YPPThresholds{
		MinSubscribers:        0,
		MinWatchHours12Months: 0,
	}
	ch := &Channel{
		SubscriberCount:   100,
		WatchHours12Months: 50,
	}
	result := ch.YPPStatus(th, "longform")
	if result.SubscriberProgress != 1.0 {
		t.Errorf("subscriber progress with zero target = %f, want 1.0", result.SubscriberProgress)
	}
}

func TestRevenueReportKey(t *testing.T) {
	day := time.Date(2025, 7, 15, 0, 0, 0, 0, time.UTC)
	month := "2025-07"
	r := &RevenueReport{
		ChannelID: "UC123",
		Day:       &day,
		Month:     &month,
		Country:   "US",
		VideoID:   "abc123",
		AdType:    "display",
	}
	key := r.RevenueReportKey()
	expected := "UC123|2025-07-15|2025-07|US|abc123|display"
	if key != expected {
		t.Errorf("RevenueReportKey() = %q, want %q", key, expected)
	}
}

func TestRevenueReportKeyNilFields(t *testing.T) {
	r := &RevenueReport{
		ChannelID: "UC123",
	}
	key := r.RevenueReportKey()
	expected := "UC123|||||"
	if key != expected {
		t.Errorf("RevenueReportKey() = %q, want %q", key, expected)
	}
}

func TestAggregateEmpty(t *testing.T) {
	summary := Aggregate(nil)
	if len(summary.Rows) != 0 {
		t.Errorf("rows = %d, want 0", len(summary.Rows))
	}
	if summary.TotalEstimatedRevenue != 0 {
		t.Error("expected zero revenue for empty rows")
	}
}

func TestAggregateSingleRow(t *testing.T) {
	day := time.Date(2025, 7, 15, 0, 0, 0, 0, time.UTC)
	rows := []RevenueReport{
		{
			Day:                &day,
			EstimatedRevenue:   100.50,
			AdImpressions:      5000,
			Views:              10000,
			EstimatedMinutesWatched: 500,
			SubscribersGained:  10,
			SubscribersLost:    2,
			Likes:              100,
			Comments:           20,
			Shares:             5,
			CPM:                5.0,
		},
	}
	summary := Aggregate(rows)
	if summary.TotalEstimatedRevenue != 100.50 {
		t.Errorf("TotalEstimatedRevenue = %f, want 100.50", summary.TotalEstimatedRevenue)
	}
	if summary.TotalViews != 10000 {
		t.Errorf("TotalViews = %d, want 10000", summary.TotalViews)
	}
	if summary.NetSubscribers != 8 {
		t.Errorf("NetSubscribers = %d, want 8", summary.NetSubscribers)
	}
	if summary.TotalLikes != 100 {
		t.Errorf("TotalLikes = %d, want 100", summary.TotalLikes)
	}
}

func TestAggregateMultipleRows(t *testing.T) {
	day1 := time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC)
	day2 := time.Date(2025, 7, 2, 0, 0, 0, 0, time.UTC)
	rows := []RevenueReport{
		{Day: &day1, EstimatedRevenue: 50, Views: 5000, AdImpressions: 2000, CPM: 4.0},
		{Day: &day2, EstimatedRevenue: 75, Views: 8000, AdImpressions: 3000, CPM: 5.0},
	}
	summary := Aggregate(rows)
	if summary.TotalEstimatedRevenue != 125 {
		t.Errorf("TotalEstimatedRevenue = %f, want 125", summary.TotalEstimatedRevenue)
	}
	if summary.TotalViews != 13000 {
		t.Errorf("TotalViews = %d, want 13000", summary.TotalViews)
	}
}

func TestAggregateAvgCPM(t *testing.T) {
	day := time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC)
	rows := []RevenueReport{
		{Day: &day, CPM: 10.0, AdImpressions: 1000},
	}
	summary := Aggregate(rows)
	// CPM = (revenue / impressions) * 1000 = ((10.0 * 1000 / 1000) / 1000) * 1000 = 10.0
	if summary.AvgCPM != 10.0 {
		t.Errorf("AvgCPM = %f, want 10.0", summary.AvgCPM)
	}
}

func TestAggregateAvgViewDuration(t *testing.T) {
	day := time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC)
	rows := []RevenueReport{
		{Day: &day, EstimatedMinutesWatched: 600, Views: 100},
	}
	summary := Aggregate(rows)
	// avg = (600 / 100) * 60 = 360 seconds
	if summary.OverallAvgViewDuration != 360 {
		t.Errorf("OverallAvgViewDuration = %f, want 360", summary.OverallAvgViewDuration)
	}
}

func TestVideoIsCC(t *testing.T) {
	tests := []struct {
		name    string
		video   Video
		wantCC  bool
	}{
		{"standard", Video{License: "youtube"}, false},
		{"creativeCommon", Video{License: "creativeCommon"}, true},
		{"ccLicense", Video{CCLicense: "cc-by"}, true},
		{"both", Video{License: "creativeCommon", CCLicense: "cc-by-sa"}, true},
		{"empty", Video{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.video.IsCC(); got != tt.wantCC {
				t.Errorf("IsCC() = %v, want %v", got, tt.wantCC)
			}
		})
	}
}

func TestOAuthConfigScopes(t *testing.T) {
	o := &OAuthConfig{}
	scopes := o.Scopes()
	if len(scopes) != 2 {
		t.Fatalf("Scopes() returned %d scopes, want 2", len(scopes))
	}
	expected := []string{
		"https://www.googleapis.com/auth/youtube.readonly",
		"https://www.googleapis.com/auth/yt-analytics-monetary.readonly",
	}
	for i, s := range scopes {
		if s != expected[i] {
			t.Errorf("scope[%d] = %q, want %q", i, s, expected[i])
		}
	}
}

func TestTokenIsValid(t *testing.T) {
	tests := []struct {
		name  string
		token Token
		want  bool
	}{
		{"valid", Token{AccessToken: "abc", Expiry: time.Now().Add(time.Hour)}, true},
		{"expired", Token{AccessToken: "abc", Expiry: time.Now().Add(-time.Hour)}, false},
		{"no token", Token{AccessToken: "", Expiry: time.Now().Add(time.Hour)}, false},
		{"both empty", Token{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.token.IsValid(); got != tt.want {
				t.Errorf("IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}
