// Package models defines the core domain types for money-printer.
// These structs represent YouTube API resources, analytics reports,
// and local configuration data.
package models

import "time"

// ---------------------------------------------------------------------
// Channel — YouTube channel metadata + YPP progress
// ---------------------------------------------------------------------

// Channel represents a YouTube channel with its statistics and metadata.
type Channel struct {
	ID              string    `json:"id"              db:"id"`
	Title           string    `json:"title"           db:"title"`
	Description     string    `json:"description"     db:"description"`
	CustomURL       string    `json:"custom_url"      db:"custom_url"`
	PublishedAt     time.Time `json:"published_at"    db:"published_at"`
	ThumbnailURL    string    `json:"thumbnail_url"   db:"thumbnail_url"`
	Country         string    `json:"country"         db:"country"`
	DefaultLanguage string    `json:"default_language" db:"default_language"`

	// Statistics
	ViewCount       int64 `json:"view_count"       db:"view_count"`
	SubscriberCount int64 `json:"subscriber_count" db:"subscriber_count"`
	VideoCount      int64 `json:"video_count"      db:"video_count"`
	HiddenSubscriberCount bool `json:"hidden_subscriber_count" db:"hidden_subscriber_count"`

	// YPP / Analytics snapshot (populated by Analytics API, stored locally)
	WatchHours12Months     float64   `json:"watch_hours_12m"     db:"watch_hours_12m"`
	ShortsViews90Days      int64     `json:"shorts_views_90d"     db:"shorts_views_90d"`
	EligibleForYPP         bool      `json:"eligible_for_ypp"     db:"eligible_for_ypp"`
	YPPCheckDate           time.Time `json:"ypp_check_date"      db:"ypp_check_date"`

	// Metadata
	FetchedAt time.Time `json:"fetched_at" db:"fetched_at"`
}

// YPPThresholds holds the current YPP eligibility thresholds.
type YPPThresholds struct {
	MinSubscribers        int64
	MinWatchHours12Months float64
	MinShortsViews90Days  int64
}

// Current returns the YPP thresholds as of 2025–2026.
// Reference: https://support.google.com/youtube/answer/72851
func Current() YPPThresholds {
	return YPPThresholds{
		MinSubscribers:        1000,
		MinWatchHours12Months: 4000,
		MinShortsViews90Days:  10_000_000,
	}
}

// YPPStatus computes YPP eligibility based on current thresholds.
// path is "longform" or "shorts".
func (ch *Channel) YPPStatus(thresholds YPPThresholds, path string) YPPResult {
	result := YPPResult{
		Thresholds: thresholds,
		Path:       path,
		SubscribersMet: ch.SubscriberCount >= thresholds.MinSubscribers,
		SubscriberProgress: progress(ch.SubscriberCount, thresholds.MinSubscribers),
	}

	switch path {
	case "longform":
		result.WatchHoursMet = ch.WatchHours12Months >= thresholds.MinWatchHours12Months
		result.WatchHourProgress = progressFloat(ch.WatchHours12Months, thresholds.MinWatchHours12Months)
	case "shorts":
		result.ShortsViewsMet = ch.ShortsViews90Days >= thresholds.MinShortsViews90Days
		result.ShortsViewsProgress = progress(ch.ShortsViews90Days, thresholds.MinShortsViews90Days)
	}

	result.Eligible = result.SubscribersMet &&
		(result.WatchHoursMet || result.ShortsViewsMet)
	return result
}

func progress(current, target int64) float64 {
	if target == 0 {
		return 1.0
	}
	p := float64(current) / float64(target)
	if p > 1.0 {
		return 1.0
	}
	return p
}

func progressFloat(current, target float64) float64 {
	if target == 0 {
		return 1.0
	}
	p := current / target
	if p > 1.0 {
		return 1.0
	}
	return p
}

// YPPResult holds the outcome of a YPP eligibility check.
type YPPResult struct {
	Path              string
	Thresholds        YPPThresholds
	Eligible          bool
	SubscribersMet    bool
	SubscriberProgress float64
	WatchHoursMet     bool
	WatchHourProgress float64
	ShortsViewsMet    bool
	ShortsViewsProgress float64
}
