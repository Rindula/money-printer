package models

import "time"

// Metric represents a YouTube Analytics API metric name.
// Reference: https://developers.google.com/youtube/analytics/metrics
type Metric string

// Revenue Metrics (require yt-analytics-monetary.readonly scope).
const (
	MetricEstimatedRevenue          Metric = "estimatedRevenue"
	MetricEstimatedAdRevenue        Metric = "estimatedAdRevenue"
	MetricEstimatedRedPartnerRevenue Metric = "estimatedRedPartnerRevenue"
	MetricGrossRevenue              Metric = "grossRevenue"
	MetricCPM                       Metric = "cpm"
	MetricPlaybackBasedCPM          Metric = "playbackBasedCpm"
	MetricAdImpressions             Metric = "adImpressions"
	MetricMonetizedPlaybacks        Metric = "monetizedPlaybacks"
)

// Non-Revenue Metrics (available with yt-analytics.readonly scope).
const (
	MetricViews                     Metric = "views"
	MetricEstimatedMinutesWatched   Metric = "estimatedMinutesWatched"
	MetricAverageViewDuration       Metric = "averageViewDuration"
	MetricAverageViewPercentage     Metric = "averageViewPercentage"
	MetricSubscribersGained         Metric = "subscribersGained"
	MetricSubscribersLost           Metric = "subscribersLost"
	MetricLikes                     Metric = "likes"
	MetricDislikes                  Metric = "dislikes"
	MetricComments                  Metric = "comments"
	MetricShares                    Metric = "shares"
	MetricEngagedViews              Metric = "engagedViews"
	MetricRedViews                  Metric = "redViews"
	MetricEstimatedRedMinutesWatched Metric = "estimatedRedMinutesWatched"
	MetricVideosAddedToPlaylists    Metric = "videosAddedToPlaylists"
	MetricVideosRemovedFromPlaylists Metric = "videosRemovedFromPlaylists"
)

// RevenueMetrics returns all revenue-related metrics.
func RevenueMetrics() []Metric {
	return []Metric{
		MetricEstimatedRevenue,
		MetricEstimatedAdRevenue,
		MetricEstimatedRedPartnerRevenue,
		MetricGrossRevenue,
		MetricCPM,
		MetricPlaybackBasedCPM,
		MetricAdImpressions,
		MetricMonetizedPlaybacks,
	}
}

// StandardMetrics returns commonly used non-revenue metrics.
func StandardMetrics() []Metric {
	return []Metric{
		MetricViews,
		MetricEstimatedMinutesWatched,
		MetricAverageViewDuration,
		MetricSubscribersGained,
		MetricSubscribersLost,
		MetricLikes,
		MetricComments,
		MetricShares,
	}
}

// AllMetrics returns every metric (both revenue and non-revenue).
func AllMetrics() []Metric {
	return append(StandardMetrics(), RevenueMetrics()...)
}

// String returns the string representation of the metric.
func (m Metric) String() string {
	return string(m)
}

// Dimension represents a YouTube Analytics API dimension.
// Reference: https://developers.google.com/youtube/analytics/dimensions
type Dimension string

const (
	DimensionDay       Dimension = "day"
	DimensionMonth     Dimension = "month"
	DimensionCountry   Dimension = "country"
	DimensionVideo     Dimension = "video"
	DimensionChannel   Dimension = "channel"
	DimensionPlaylist  Dimension = "playlist"
	DimensionAdType    Dimension = "adType"
	DimensionAsset     Dimension = "asset"
)

// String returns the string representation of the dimension.
func (d Dimension) String() string {
	return string(d)
}

// RevenueMetricsFor returns the list of revenue metric names needed for a report.
// This is a convenience function for API query building.
func RevenueMetricsFor(metrics []Metric) string {
	s := ""
	for i, m := range metrics {
		if i > 0 {
			s += ","
		}
		s += m.String()
	}
	return s
}

// DailyRevenueDateRange returns start/end date strings for daily reports.
// Returns trailing N days ending yesterday.
func DailyRevenueDateRange(n int) (start, end string) {
	now := time.Now().UTC()
	endDate := now.AddDate(0, 0, -1)
	startDate := endDate.AddDate(0, 0, -(n - 1))
	return startDate.Format("2006-01-02"), endDate.Format("2006-01-02")
}

// MonthlyRevenueDateRange returns start/end date strings for monthly reports.
// Returns all months in the given year.
func MonthlyRevenueDateRange(year int) (start, end string) {
	return time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02"),
		time.Date(year, 12, 31, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
}
