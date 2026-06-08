package models

import "time"

// RevenueReport holds a single-row revenue report from the YouTube Analytics API.
// Each row represents one combination of dimensions (e.g. day + country + video).
type RevenueReport struct {
	ID     int64  `json:"-"      db:"id"`
	Source string `json:"source" db:"source"` // "revenue" or "analytics"

	// Dimensions
	Day       *time.Time `json:"day"        db:"day"`        // nullable — only set for daily reports
	Month     *string    `json:"month"      db:"month"`      // nullable — "YYYY-MM", set for monthly
	Country   string     `json:"country"    db:"country"`    // ISO 3166-1 alpha-2, empty if not dimensioned
	VideoID   string     `json:"video_id"   db:"video_id"`   // empty if not dimensioned
	ChannelID string     `json:"channel_id" db:"channel_id"`
	AdType    string     `json:"ad_type"    db:"ad_type"`    // empty if not dimensioned

	// Revenue Metrics
	EstimatedRevenue          float64 `json:"estimated_revenue"           db:"estimated_revenue"`
	EstimatedAdRevenue        float64 `json:"estimated_ad_revenue"        db:"estimated_ad_revenue"`
	EstimatedRedPartnerRevenue float64 `json:"estimated_red_partner_revenue" db:"estimated_red_partner_revenue"`
	GrossRevenue              float64 `json:"gross_revenue"               db:"gross_revenue"`
	CPM                       float64 `json:"cpm"                         db:"cpm"`
	PlaybackBasedCPM          float64 `json:"playback_based_cpm"          db:"playback_based_cpm"`
	AdImpressions             int64   `json:"ad_impressions"              db:"ad_impressions"`
	MonetizedPlaybacks        int64   `json:"monetized_playbacks"         db:"monetized_playbacks"`

	// Performance Metrics (non-monetary, available from same API call)
	Views                  int64   `json:"views"                    db:"views"`
	EstimatedMinutesWatched float64 `json:"estimated_minutes_watched" db:"estimated_minutes_watched"`
	AverageViewDuration    float64 `json:"average_view_duration"     db:"average_view_duration"`
	SubscribersGained      int64   `json:"subscribers_gained"        db:"subscribers_gained"`
	SubscribersLost        int64   `json:"subscribers_lost"          db:"subscribers_lost"`
	Likes                  int64   `json:"likes"                     db:"likes"`
	Comments               int64   `json:"comments"                  db:"comments"`
	Shares                 int64   `json:"shares"                    db:"shares"`

	// Cache metadata
	FetchedAt  time.Time `json:"fetched_at"  db:"fetched_at"`
	Finalized  bool      `json:"finalized"   db:"finalized"`   // true if >30 days old (month-end adjusted)
}

// RevenueReportRequest describes a query to the YouTube Analytics API.
type RevenueReportRequest struct {
	ChannelID string
	StartDate string // "YYYY-MM-DD"
	EndDate   string // "YYYY-MM-DD"
	Metrics   []Metric
	Dimensions []Dimension
	Sort      string // comma-separated metric/dim names; prefix "-" for descending
	Currency  string // "USD" or empty for channel default
	Filters   string // API filter string, e.g. "video==abc123"
	Limit     int64  // max rows to fetch; 0 = API max (200)
}

// RevenueReportKey returns a cache key for a report row.
// Useful for upsert deduplication.
func (r *RevenueReport) RevenueReportKey() string {
	day := ""
	if r.Day != nil {
		day = r.Day.Format("2006-01-02")
	}
	month := ""
	if r.Month != nil {
		month = *r.Month
	}
	return r.ChannelID + "|" + day + "|" + month + "|" + r.Country + "|" + r.VideoID + "|" + r.AdType
}

// AnalyticsSummary aggregates a collection of RevenueReport rows.
type AnalyticsSummary struct {
	Rows []RevenueReport

	// Aggregated totals
	TotalEstimatedRevenue   float64
	TotalAdImpressions      int64
	TotalViews              int64
	TotalMinutesWatched     float64
	TotalSubscribersGained  int64
	TotalSubscribersLost    int64
	TotalLikes              int64
	TotalComments           int64
	TotalShares             int64
	NetSubscribers          int64

	// Derived metrics
	AvgCPM                  float64
	OverallAvgViewDuration  float64
}

// Aggregate computes totals and derived metrics from the provided rows.
func Aggregate(rows []RevenueReport) AnalyticsSummary {
	var s AnalyticsSummary
	s.Rows = rows
	if len(rows) == 0 {
		return s
	}

	var totalRevenue float64
	var totalImpressions int64
	var revenueCount int

	for _, r := range rows {
		s.TotalEstimatedRevenue += r.EstimatedRevenue
		s.TotalAdImpressions += r.AdImpressions
		s.TotalViews += r.Views
		s.TotalMinutesWatched += r.EstimatedMinutesWatched
		s.TotalSubscribersGained += r.SubscribersGained
		s.TotalSubscribersLost += r.SubscribersLost
		s.TotalLikes += r.Likes
		s.TotalComments += r.Comments
		s.TotalShares += r.Shares

		if r.CPM > 0 {
			totalRevenue += r.CPM * float64(r.AdImpressions) / 1000
			totalImpressions += r.AdImpressions
			revenueCount++
		}
	}

	s.NetSubscribers = s.TotalSubscribersGained - s.TotalSubscribersLost

	if totalImpressions > 0 {
		s.AvgCPM = (totalRevenue / float64(totalImpressions)) * 1000
	}

	if s.TotalViews > 0 {
		s.OverallAvgViewDuration = s.TotalMinutesWatched / float64(s.TotalViews) * 60 // seconds
	}

	return s
}
