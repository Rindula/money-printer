package models

import "time"

// Video represents a YouTube video with its metadata and statistics.
type Video struct {
	ID           string    `json:"id"            db:"id"`
	ChannelID    string    `json:"channel_id"    db:"channel_id"`
	Title        string    `json:"title"         db:"title"`
	Description  string    `json:"description"   db:"description"`
	PublishedAt  time.Time `json:"published_at"  db:"published_at"`
	ThumbnailURL string    `json:"thumbnail_url" db:"thumbnail_url"`
	Language     string    `json:"language"      db:"language"`
	DurationISO  string    `json:"duration_iso"  db:"duration_iso"`  // ISO 8601 duration
	LiveBroadcast string   `json:"live_broadcast" db:"live_broadcast"` // "live", "upcoming", "none"

	// License
	License     string `json:"license"      db:"license"`      // "youtube" or "creativeCommon"
	CCLicense   string `json:"cc_license"   db:"cc_license"`    // e.g. "cc-by", empty if standard

	// Statistics (from YouTube Data API)
	ViewCount    int64 `json:"view_count"    db:"view_count"`
	LikeCount    int64 `json:"like_count"    db:"like_count"`
	CommentCount int64 `json:"comment_count" db:"comment_count"`

	// Analytics (populated by Analytics API queries for this video)
	EstimatedRevenue      float64 `json:"estimated_revenue"       db:"estimated_revenue"`
	EstimatedAdRevenue    float64 `json:"estimated_ad_revenue"    db:"estimated_ad_revenue"`
	CPM                   float64 `json:"cpm"                     db:"cpm"`
	PlaybackBasedCPM      float64 `json:"playback_based_cpm"      db:"playback_based_cpm"`
	AdImpressions         int64   `json:"ad_impressions"          db:"ad_impressions"`
	MonetizedPlaybacks    int64   `json:"monetized_playbacks"     db:"monetized_playbacks"`
	AvgViewDurationSecs   float64 `json:"avg_view_duration_secs"  db:"avg_view_duration_secs"`
	AvgViewPercentage     float64 `json:"avg_view_percentage"     db:"avg_view_percentage"`

	// Metadata
	FetchedAt time.Time `json:"fetched_at" db:"fetched_at"`
}

// VideoSortField controls how videos are ordered in list queries.
type VideoSortField string

const (
	SortByViews      VideoSortField = "views"
	SortByRevenue    VideoSortField = "revenue"
	SortByLikes      VideoSortField = "likes"
	SortByPublished  VideoSortField = "published"
	SortByCPM        VideoSortField = "cpm"
)

// IsCC returns true if the video is Creative Commons licensed.
func (v *Video) IsCC() bool {
	return v.License == "creativeCommon" || v.CCLicense != ""
}
