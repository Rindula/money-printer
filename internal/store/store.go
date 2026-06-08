package store

import (
	"database/sql"
	"fmt"
	"time"

	"money-printer/models"
)

// UpsertRevenueReport inserts or updates a revenue report row.
func (db *DB) UpsertRevenueReport(r *models.RevenueReport) error {
	dayStr := ""
	if r.Day != nil {
		dayStr = r.Day.Format("2006-01-02")
	}
	monthStr := ""
	if r.Month != nil {
		monthStr = *r.Month
	}

	_, err := db.Exec(`
		INSERT INTO revenue_reports (
			source, day, month, country, video_id, channel_id, ad_type,
			estimated_revenue, estimated_ad_revenue, estimated_red_partner_revenue,
			gross_revenue, cpm, playback_based_cpm, ad_impressions, monetized_playbacks,
			views, estimated_minutes_watched, average_view_duration,
			subscribers_gained, subscribers_lost, likes, comments, shares,
			fetched_at, finalized
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(channel_id, day, month, country, video_id, ad_type) DO UPDATE SET
			estimated_revenue = excluded.estimated_revenue,
			estimated_ad_revenue = excluded.estimated_ad_revenue,
			estimated_red_partner_revenue = excluded.estimated_red_partner_revenue,
			gross_revenue = excluded.gross_revenue,
			cpm = excluded.cpm,
			playback_based_cpm = excluded.playback_based_cpm,
			ad_impressions = excluded.ad_impressions,
			monetized_playbacks = excluded.monetized_playbacks,
			views = excluded.views,
			estimated_minutes_watched = excluded.estimated_minutes_watched,
			average_view_duration = excluded.average_view_duration,
			subscribers_gained = excluded.subscribers_gained,
			subscribers_lost = excluded.subscribers_lost,
			likes = excluded.likes,
			comments = excluded.comments,
			shares = excluded.shares,
			fetched_at = excluded.fetched_at,
			finalized = excluded.finalized
	`,
		r.Source, dayStr, monthStr, r.Country, r.VideoID, r.ChannelID, r.AdType,
		r.EstimatedRevenue, r.EstimatedAdRevenue, r.EstimatedRedPartnerRevenue,
		r.GrossRevenue, r.CPM, r.PlaybackBasedCPM, r.AdImpressions, r.MonetizedPlaybacks,
		r.Views, r.EstimatedMinutesWatched, r.AverageViewDuration,
		r.SubscribersGained, r.SubscribersLost, r.Likes, r.Comments, r.Shares,
		r.FetchedAt.Format(time.RFC3339), r.Finalized,
	)
	if err != nil {
		return fmt.Errorf("upserting revenue report: %w", err)
	}
	return nil
}

// UpsertRevenueReports batch-upserts multiple report rows.
func (db *DB) UpsertRevenueReports(rows []models.RevenueReport) error {
	for i := range rows {
		if err := db.UpsertRevenueReport(&rows[i]); err != nil {
			return fmt.Errorf("upserting row %d: %w", i, err)
		}
	}
	return nil
}

// GetDailyRevenue returns revenue reports for a date range, ordered by day.
func (db *DB) GetDailyRevenue(channelID, from, to string) ([]models.RevenueReport, error) {
	rows, err := db.Query(`
		SELECT id, source, day, month, country, video_id, channel_id, ad_type,
			estimated_revenue, estimated_ad_revenue, estimated_red_partner_revenue,
			gross_revenue, cpm, playback_based_cpm, ad_impressions, monetized_playbacks,
			views, estimated_minutes_watched, average_view_duration,
			subscribers_gained, subscribers_lost, likes, comments, shares,
			fetched_at, finalized
		FROM revenue_reports
		WHERE channel_id = ? AND day >= ? AND day <= ?
		ORDER BY day ASC
	`, channelID, from, to)
	if err != nil {
		return nil, fmt.Errorf("querying daily revenue: %w", err)
	}
	defer rows.Close()
	return scanRevenueReports(rows)
}

// GetMonthlyRevenue returns revenue reports for a year, ordered by month.
func (db *DB) GetMonthlyRevenue(channelID string, year int) ([]models.RevenueReport, error) {
	monthPrefix := fmt.Sprintf("%d-", year)
	rows, err := db.Query(`
		SELECT id, source, day, month, country, video_id, channel_id, ad_type,
			estimated_revenue, estimated_ad_revenue, estimated_red_partner_revenue,
			gross_revenue, cpm, playback_based_cpm, ad_impressions, monetized_playbacks,
			views, estimated_minutes_watched, average_view_duration,
			subscribers_gained, subscribers_lost, likes, comments, shares,
			fetched_at, finalized
		FROM revenue_reports
		WHERE channel_id = ? AND month LIKE ?
		ORDER BY month ASC
	`, channelID, monthPrefix+"%")
	if err != nil {
		return nil, fmt.Errorf("querying monthly revenue: %w", err)
	}
	defer rows.Close()
	return scanRevenueReports(rows)
}

// GetRevenueByVideo returns revenue reports grouped by video for a date range.
func (db *DB) GetRevenueByVideo(channelID, from, to string, limit int) ([]models.RevenueReport, error) {
	rows, err := db.Query(`
		SELECT id, source, day, month, country, video_id, channel_id, ad_type,
			SUM(estimated_revenue) as estimated_revenue,
			SUM(estimated_ad_revenue) as estimated_ad_revenue,
			SUM(estimated_red_partner_revenue) as estimated_red_partner_revenue,
			SUM(gross_revenue) as gross_revenue,
			AVG(cpm) as cpm,
			AVG(playback_based_cpm) as playback_based_cpm,
			SUM(ad_impressions) as ad_impressions,
			SUM(monetized_playbacks) as monetized_playbacks,
			SUM(views) as views,
			SUM(estimated_minutes_watched) as estimated_minutes_watched,
			AVG(average_view_duration) as average_view_duration,
			SUM(subscribers_gained) as subscribers_gained,
			SUM(subscribers_lost) as subscribers_lost,
			SUM(likes) as likes,
			SUM(comments) as comments,
			SUM(shares) as shares,
			MAX(fetched_at) as fetched_at,
			MAX(finalized) as finalized
		FROM revenue_reports
		WHERE channel_id = ? AND day >= ? AND day <= ? AND video_id != ''
		GROUP BY video_id
		ORDER BY estimated_revenue DESC
		LIMIT ?
	`, channelID, from, to, limit)
	if err != nil {
		return nil, fmt.Errorf("querying revenue by video: %w", err)
	}
	defer rows.Close()
	return scanRevenueReports(rows)
}

// GetLatestRevenueDate returns the most recent day for which we have revenue data.
func (db *DB) GetLatestRevenueDate(channelID string) (string, error) {
	var day string
	err := db.QueryRow(`
		SELECT day FROM revenue_reports
		WHERE channel_id = ? AND day IS NOT NULL AND day != ''
		ORDER BY day DESC LIMIT 1
	`, channelID).Scan(&day)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("querying latest revenue date: %w", err)
	}
	return day, nil
}

// SaveChannel upserts a channel record.
func (db *DB) SaveChannel(ch *models.Channel) error {
	_, err := db.Exec(`
		INSERT INTO channels (
			id, title, description, custom_url, published_at, thumbnail_url,
			country, default_language, view_count, subscriber_count, video_count,
			hidden_subscriber_count, watch_hours_12m, shorts_views_90d,
			eligible_for_ypp, ypp_check_date, fetched_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			title = excluded.title,
			description = excluded.description,
			custom_url = excluded.custom_url,
			thumbnail_url = excluded.thumbnail_url,
			country = excluded.country,
			view_count = excluded.view_count,
			subscriber_count = excluded.subscriber_count,
			video_count = excluded.video_count,
			watch_hours_12m = excluded.watch_hours_12m,
			shorts_views_90d = excluded.shorts_views_90d,
			eligible_for_ypp = excluded.eligible_for_ypp,
			ypp_check_date = excluded.ypp_check_date,
			fetched_at = excluded.fetched_at
	`,
		ch.ID, ch.Title, ch.Description, ch.CustomURL, ch.PublishedAt.Format(time.RFC3339),
		ch.ThumbnailURL, ch.Country, ch.DefaultLanguage, ch.ViewCount, ch.SubscriberCount,
		ch.VideoCount, ch.HiddenSubscriberCount, ch.WatchHours12Months, ch.ShortsViews90Days,
		ch.EligibleForYPP, ch.YPPCheckDate.Format(time.RFC3339), ch.FetchedAt.Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("saving channel: %w", err)
	}
	return nil
}

// GetChannel retrieves a channel by ID.
func (db *DB) GetChannel(id string) (*models.Channel, error) {
	row := db.QueryRow(`
		SELECT id, title, description, custom_url, published_at, thumbnail_url,
			country, default_language, view_count, subscriber_count, video_count,
			hidden_subscriber_count, watch_hours_12m, shorts_views_90d,
			eligible_for_ypp, ypp_check_date, fetched_at
		FROM channels WHERE id = ?
	`, id)

	var ch models.Channel
	var publishedAt, yppCheckDate, fetchedAt string
	err := row.Scan(
		&ch.ID, &ch.Title, &ch.Description, &ch.CustomURL, &publishedAt, &ch.ThumbnailURL,
		&ch.Country, &ch.DefaultLanguage, &ch.ViewCount, &ch.SubscriberCount, &ch.VideoCount,
		&ch.HiddenSubscriberCount, &ch.WatchHours12Months, &ch.ShortsViews90Days,
		&ch.EligibleForYPP, &yppCheckDate, &fetchedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("getting channel: %w", err)
	}
	ch.PublishedAt, _ = time.Parse(time.RFC3339, publishedAt)
	ch.YPPCheckDate, _ = time.Parse(time.RFC3339, yppCheckDate)
	ch.FetchedAt, _ = time.Parse(time.RFC3339, fetchedAt)
	return &ch, nil
}

// SaveVideo upserts a video record.
func (db *DB) SaveVideo(v *models.Video) error {
	_, err := db.Exec(`
		INSERT INTO videos (
			id, channel_id, title, description, published_at, thumbnail_url,
			language, duration_iso, live_broadcast, license, cc_license,
			view_count, like_count, comment_count,
			estimated_revenue, estimated_ad_revenue, cpm, playback_based_cpm,
			ad_impressions, monetized_playbacks, avg_view_duration_secs,
			avg_view_percentage, fetched_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			title = excluded.title,
			view_count = excluded.view_count,
			like_count = excluded.like_count,
			comment_count = excluded.comment_count,
			estimated_revenue = excluded.estimated_revenue,
			cpm = excluded.cpm,
			fetched_at = excluded.fetched_at
	`,
		v.ID, v.ChannelID, v.Title, v.Description, v.PublishedAt.Format(time.RFC3339),
		v.ThumbnailURL, v.Language, v.DurationISO, v.LiveBroadcast, v.License, v.CCLicense,
		v.ViewCount, v.LikeCount, v.CommentCount,
		v.EstimatedRevenue, v.EstimatedAdRevenue, v.CPM, v.PlaybackBasedCPM,
		v.AdImpressions, v.MonetizedPlaybacks, v.AvgViewDurationSecs,
		v.AvgViewPercentage, v.FetchedAt.Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("saving video: %w", err)
	}
	return nil
}

// GetTopVideos returns top videos by the given sort field.
func (db *DB) GetTopVideos(channelID string, sortBy models.VideoSortField, limit int) ([]models.Video, error) {
	orderBy := "view_count"
	switch sortBy {
	case models.SortByRevenue:
		orderBy = "estimated_revenue"
	case models.SortByLikes:
		orderBy = "like_count"
	case models.SortByPublished:
		orderBy = "published_at"
	case models.SortByCPM:
		orderBy = "cpm"
	}

	rows, err := db.Query(fmt.Sprintf(`
		SELECT id, channel_id, title, description, published_at, thumbnail_url,
			language, duration_iso, live_broadcast, license, cc_license,
			view_count, like_count, comment_count,
			estimated_revenue, estimated_ad_revenue, cpm, playback_based_cpm,
			ad_impressions, monetized_playbacks, avg_view_duration_secs,
			avg_view_percentage, fetched_at
		FROM videos
		WHERE channel_id = ?
		ORDER BY %s DESC
		LIMIT ?
	`, orderBy), channelID, limit)
	if err != nil {
		return nil, fmt.Errorf("querying top videos: %w", err)
	}
	defer rows.Close()

	var videos []models.Video
	for rows.Next() {
		var v models.Video
		var publishedAt, fetchedAt string
		err := rows.Scan(
			&v.ID, &v.ChannelID, &v.Title, &v.Description, &publishedAt, &v.ThumbnailURL,
			&v.Language, &v.DurationISO, &v.LiveBroadcast, &v.License, &v.CCLicense,
			&v.ViewCount, &v.LikeCount, &v.CommentCount,
			&v.EstimatedRevenue, &v.EstimatedAdRevenue, &v.CPM, &v.PlaybackBasedCPM,
			&v.AdImpressions, &v.MonetizedPlaybacks, &v.AvgViewDurationSecs,
			&v.AvgViewPercentage, &fetchedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning video: %w", err)
		}
		v.PublishedAt, _ = time.Parse(time.RFC3339, publishedAt)
		v.FetchedAt, _ = time.Parse(time.RFC3339, fetchedAt)
		videos = append(videos, v)
	}
	return videos, nil
}

// IncrementQuotaUsage adds units to today's quota usage.
func (db *DB) IncrementQuotaUsage(units int) error {
	today := time.Now().UTC().Format("2006-01-02")
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.Exec(`
		INSERT INTO quota_usage (date, units_used, updated_at)
		VALUES (?, ?, ?)
		ON CONFLICT(date) DO UPDATE SET
			units_used = units_used + excluded.units_used,
			updated_at = ?
	`, today, units, now, now)
	return err
}

// GetQuotaUsage returns today's quota usage.
func (db *DB) GetQuotaUsage() (int, error) {
	today := time.Now().UTC().Format("2006-01-02")
	var units int
	err := db.QueryRow("SELECT COALESCE(units_used, 0) FROM quota_usage WHERE date = ?", today).Scan(&units)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return units, err
}

func scanRevenueReports(rows *sql.Rows) ([]models.RevenueReport, error) {
	var reports []models.RevenueReport
	for rows.Next() {
		var r models.RevenueReport
		var dayStr, monthStr, fetchedAt string
		var finalized int
		err := rows.Scan(
			&r.ID, &r.Source, &dayStr, &monthStr, &r.Country, &r.VideoID, &r.ChannelID, &r.AdType,
			&r.EstimatedRevenue, &r.EstimatedAdRevenue, &r.EstimatedRedPartnerRevenue,
			&r.GrossRevenue, &r.CPM, &r.PlaybackBasedCPM, &r.AdImpressions, &r.MonetizedPlaybacks,
			&r.Views, &r.EstimatedMinutesWatched, &r.AverageViewDuration,
			&r.SubscribersGained, &r.SubscribersLost, &r.Likes, &r.Comments, &r.Shares,
			&fetchedAt, &finalized,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning revenue report: %w", err)
		}
		if dayStr != "" {
			t, _ := time.Parse("2006-01-02", dayStr)
			r.Day = &t
		}
		if monthStr != "" {
			r.Month = &monthStr
		}
		r.FetchedAt, _ = time.Parse(time.RFC3339, fetchedAt)
		r.Finalized = finalized != 0
		reports = append(reports, r)
	}
	return reports, nil
}
