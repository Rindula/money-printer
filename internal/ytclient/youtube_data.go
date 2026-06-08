package ytclient

import (
	"context"
	"fmt"
	"time"

	"money-printer/models"

	youtube "google.golang.org/api/youtube/v3"
)

// GetChannel fetches channel information from the YouTube Data API v3.
// Use "mine" as the channel ID to fetch the authenticated user's channel.
func (c *Client) GetChannel(ctx context.Context, channelID string) (*models.Channel, error) {
	svc, err := c.YouTubeService(ctx)
	if err != nil {
		return nil, err
	}

	call := svc.Channels.List([]string{"snippet", "statistics", "contentDetails"})
	if channelID == "mine" {
		call = call.Mine(true)
	} else {
		call = call.Id(channelID)
	}

	resp, err := c.doYouTubeChannelCall(ctx, func() (*youtube.ChannelListResponse, error) {
		return call.Do()
	})
	if err != nil {
		return nil, fmt.Errorf("fetching channel: %w", err)
	}

	if len(resp.Items) == 0 {
		return nil, fmt.Errorf("channel not found: %s", channelID)
	}

	return mapChannel(resp.Items[0]), nil
}

// GetMyChannel is a convenience method that fetches the authenticated user's channel.
func (c *Client) GetMyChannel(ctx context.Context) (*models.Channel, error) {
	return c.GetChannel(ctx, "mine")
}

// GetPlaylistVideos fetches videos from a playlist (e.g., uploads playlist).
func (c *Client) GetPlaylistVideos(ctx context.Context, playlistID string, maxResults int64) ([]*models.Video, error) {
	svc, err := c.YouTubeService(ctx)
	if err != nil {
		return nil, err
	}

	var videos []*models.Video
	var nextPageToken string

	for {
		call := svc.PlaylistItems.List([]string{"snippet", "contentDetails"}).
			PlaylistId(playlistID).
			MaxResults(50)
		if nextPageToken != "" {
			call = call.PageToken(nextPageToken)
		}

		resp, err := c.doYouTubePlaylistCall(ctx, func() (*youtube.PlaylistItemListResponse, error) {
			return call.Do()
		})
		if err != nil {
			return nil, fmt.Errorf("fetching playlist items: %w", err)
		}

		// Collect video IDs for batch statistics fetch
		var videoIDs []string
		for _, item := range resp.Items {
			if item.ContentDetails != nil {
				videoIDs = append(videoIDs, item.ContentDetails.VideoId)
			}
		}

		// Fetch video details in batch
		if len(videoIDs) > 0 {
			videoDetails, err := c.GetVideos(ctx, videoIDs)
			if err != nil {
				return nil, fmt.Errorf("fetching video details: %w", err)
			}
			videos = append(videos, videoDetails...)
		}

		if maxResults > 0 && int64(len(videos)) >= maxResults {
			videos = videos[:maxResults]
			break
		}

		nextPageToken = resp.NextPageToken
		if nextPageToken == "" {
			break
		}
	}

	return videos, nil
}

// GetVideos fetches video details by ID.
func (c *Client) GetVideos(ctx context.Context, videoIDs []string) ([]*models.Video, error) {
	svc, err := c.YouTubeService(ctx)
	if err != nil {
		return nil, err
	}

	var videos []*models.Video
	batchSize := 50
	for i := 0; i < len(videoIDs); i += batchSize {
		end := i + batchSize
		if end > len(videoIDs) {
			end = len(videoIDs)
		}
		batch := videoIDs[i:end]

		resp, err := c.doYouTubeVideoCall(ctx, func() (*youtube.VideoListResponse, error) {
			return svc.Videos.List([]string{"snippet", "statistics", "contentDetails"}).Id(batch...).Do()
		})
		if err != nil {
			return nil, fmt.Errorf("fetching videos batch: %w", err)
		}

		for _, item := range resp.Items {
			videos = append(videos, mapVideo(item))
		}
	}

	return videos, nil
}

// GetUploadsPlaylistID returns the uploads playlist ID for a channel.
func (c *Client) GetUploadsPlaylistID(ctx context.Context, channelID string) (string, error) {
	svc, err := c.YouTubeService(ctx)
	if err != nil {
		return "", err
	}

	call := svc.Channels.List([]string{"contentDetails"})
	if channelID == "mine" {
		call = call.Mine(true)
	} else {
		call = call.Id(channelID)
	}

	resp, err := c.doYouTubeChannelCall(ctx, func() (*youtube.ChannelListResponse, error) {
		return call.Do()
	})
	if err != nil {
		return "", fmt.Errorf("fetching channel: %w", err)
	}

	if len(resp.Items) == 0 {
		return "", fmt.Errorf("channel not found: %s", channelID)
	}

	return resp.Items[0].ContentDetails.RelatedPlaylists.Uploads, nil
}

// ---- YouTube API call wrappers with rate limiting and retry ----

func (c *Client) doYouTubeChannelCall(ctx context.Context, fn func() (*youtube.ChannelListResponse, error)) (*youtube.ChannelListResponse, error) {
	var lastErr error
	for attempt := 0; attempt <= c.retryConfig.MaxRetries; attempt++ {
		if attempt > 0 {
			delay := c.retryConfig.InitialDelay * time.Duration(1<<uint(attempt-1))
			if delay > c.retryConfig.MaxDelay {
				delay = c.retryConfig.MaxDelay
			}
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		if err := c.rateLimiter.Wait(ctx); err != nil {
			return nil, err
		}

		resp, err := fn()
		if err != nil {
			if isYouTubeRateLimited(err) {
				lastErr = err
				continue
			}
			return nil, err
		}
		return resp, nil
	}
	return nil, fmt.Errorf("max retries exceeded: %w", lastErr)
}

func (c *Client) doYouTubeVideoCall(ctx context.Context, fn func() (*youtube.VideoListResponse, error)) (*youtube.VideoListResponse, error) {
	var lastErr error
	for attempt := 0; attempt <= c.retryConfig.MaxRetries; attempt++ {
		if attempt > 0 {
			delay := c.retryConfig.InitialDelay * time.Duration(1<<uint(attempt-1))
			if delay > c.retryConfig.MaxDelay {
				delay = c.retryConfig.MaxDelay
			}
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		if err := c.rateLimiter.Wait(ctx); err != nil {
			return nil, err
		}

		resp, err := fn()
		if err != nil {
			if isYouTubeRateLimited(err) {
				lastErr = err
				continue
			}
			return nil, err
		}
		return resp, nil
	}
	return nil, fmt.Errorf("max retries exceeded: %w", lastErr)
}

func (c *Client) doYouTubePlaylistCall(ctx context.Context, fn func() (*youtube.PlaylistItemListResponse, error)) (*youtube.PlaylistItemListResponse, error) {
	var lastErr error
	for attempt := 0; attempt <= c.retryConfig.MaxRetries; attempt++ {
		if attempt > 0 {
			delay := c.retryConfig.InitialDelay * time.Duration(1<<uint(attempt-1))
			if delay > c.retryConfig.MaxDelay {
				delay = c.retryConfig.MaxDelay
			}
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		if err := c.rateLimiter.Wait(ctx); err != nil {
			return nil, err
		}

		resp, err := fn()
		if err != nil {
			if isYouTubeRateLimited(err) {
				lastErr = err
				continue
			}
			return nil, err
		}
		return resp, nil
	}
	return nil, fmt.Errorf("max retries exceeded: %w", lastErr)
}

// isYouTubeRateLimited checks if an error is a YouTube API rate limit error.
func isYouTubeRateLimited(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return strContains(s, "rateLimitExceeded") ||
		strContains(s, "userRateLimitExceeded") ||
		strContains(s, "quotaExceeded")
}

func strContains(s, substr string) bool {
	return len(s) >= len(substr) && strScan(s, substr)
}

func strScan(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// ---- Model mapping ----

func mapChannel(ch *youtube.Channel) *models.Channel {
	stats := ch.Statistics
	var viewCount, subscriberCount, videoCount uint64
	var hidden bool

	if stats != nil {
		viewCount = stats.ViewCount
		subscriberCount = stats.SubscriberCount
		videoCount = stats.VideoCount
		hidden = stats.HiddenSubscriberCount
	}

	publishedAt, _ := time.Parse(time.RFC3339, ch.Snippet.PublishedAt)

	return &models.Channel{
		ID:                    ch.Id,
		Title:                 ch.Snippet.Title,
		Description:           ch.Snippet.Description,
		CustomURL:             ch.Snippet.CustomUrl,
		PublishedAt:           publishedAt,
		ThumbnailURL:          getThumbnailURL(ch.Snippet.Thumbnails),
		Country:               ch.Snippet.Country,
		DefaultLanguage:       ch.Snippet.DefaultLanguage,
		ViewCount:             int64(viewCount),
		SubscriberCount:       int64(subscriberCount),
		VideoCount:            int64(videoCount),
		HiddenSubscriberCount: hidden,
		FetchedAt:             time.Now().UTC(),
	}
}

func mapVideo(v *youtube.Video) *models.Video {
	stats := v.Statistics
	var viewCount, likeCount, commentCount uint64

	if stats != nil {
		viewCount = stats.ViewCount
		likeCount = stats.LikeCount
		commentCount = stats.CommentCount
	}

	publishedAt, _ := time.Parse(time.RFC3339, v.Snippet.PublishedAt)

	return &models.Video{
		ID:           v.Id,
		Title:        v.Snippet.Title,
		Description:  v.Snippet.Description,
		PublishedAt:  publishedAt,
		ThumbnailURL: getThumbnailURL(v.Snippet.Thumbnails),
		ViewCount:    int64(viewCount),
		LikeCount:    int64(likeCount),
		CommentCount: int64(commentCount),
		DurationISO:  v.ContentDetails.Duration,
	}
}

func getThumbnailURL(thumbnails *youtube.ThumbnailDetails) string {
	if thumbnails == nil {
		return ""
	}
	if thumbnails.High != nil {
		return thumbnails.High.Url
	}
	if thumbnails.Medium != nil {
		return thumbnails.Medium.Url
	}
	if thumbnails.Default != nil {
		return thumbnails.Default.Url
	}
	return ""
}
