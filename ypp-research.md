# YouTube Partner Program (YPP) & API Capabilities

> Research compiled: 2026-06-08
> Sources: Google Developers docs, YouTube Help Center, vidIQ, benly.ai

---

## 1. YouTube Partner Program (YPP) Eligibility

### Current Thresholds (2025-2026)

A channel must meet **one** of the following to qualify for YPP:

| Path | Subscribers | Watch Time |
|---|---|---|
| Long-form videos | 1,000 | 4,000 valid public watch hours in the last 12 months |
| Shorts-focused | 1,000 | 10 million valid public Shorts views in the last 90 days |

### Additional Requirements

- Have an **active Google AdSense account** linked to the channel
- Be in a **country/region where YPP is available**
- Follow all **YouTube monetization policies** (Community Guidelines, Terms of Service, copyright)
- Have **no active Community Guidelines strikes**
- Enable **2-Step Verification** on the associated Google Account
- Channel must be in good standing (no reused content, no misleading metadata)

### Monetization Features Unlocked by YPP

- Ad revenue sharing (AdSense)
- Channel Memberships
- Super Chat / Super Stickers / Super Thanks
- YouTube Premium revenue share
- Shopping features
- YouTube Partner Manager access (for larger creators)

---

## 2. YouTube Data API v3 — Relevant Endpoints

The YouTube Data API v3 provides access to channel and video metadata but **does NOT provide revenue data**. Revenue data comes exclusively from the YouTube Analytics API.

### Key Endpoints for Channel/Video Data

| Endpoint | Purpose | Quota Cost |
|---|---|---|
| `channels.list` | Get channel metadata, statistics (viewCount, subscriberCount, videoCount) | 1 unit |
| `videos.list` | Get video metadata, statistics (viewCount, likeCount, commentCount) | 1 unit |
| `search.list` | Search for videos, channels, playlists | 100 units |
| `playlistItems.list` | List videos in a playlist | 1 unit |
| `commentThreads.list` | List comment threads for a video | 1 unit |

### Channel Resource (statistics part)

```json
{
  "statistics": {
    "viewCount": "...",
    "subscriberCount": "...",
    "hiddenSubscriberCount": false,
    "videoCount": "..."
  }
}
```

### Video Resource (statistics part)

```json
{
  "statistics": {
    "viewCount": "...",
    "likeCount": "...",
    "dislikeCount": "...",
    "favoriteCount": "...",
    "commentCount": "..."
  }
}
```

---

## 3. YouTube Analytics API — Revenue & Performance Metrics

### API Base

```
GET https://youtubeanalytics.googleapis.com/v2/reports
```

### Revenue Metrics (require `yt-analytics-monetary.readonly` scope)

| Metric | API Name | Description |
|---|---|---|
| **Estimated Revenue** | `estimatedRevenue` | Total net revenue from Google-sold ads + non-ad sources (core metric) |
| **Estimated Ad Revenue** | `estimatedAdRevenue` | Net revenue from Google-sold advertising only |
| **Estimated Red Partner Revenue** | `estimatedRedPartnerRevenue` | Revenue from YouTube Premium subscribers |
| **Gross Revenue** | `grossRevenue` | Gross revenue from Google/DoubleClick-sold ads (before revenue share) |
| **CPM** | `cpm` | Estimated gross revenue per thousand ad impressions |
| **Playback-based CPM** | `playbackBasedCpm` | Estimated gross revenue per thousand playbacks |
| **Ad Impressions** | `adImpressions` | Number of verified ad impressions served |
| **Monetized Playbacks** | `monetizedPlaybacks` | Playbacks where at least one ad was shown |

### Non-Revenue Metrics (available with `yt-analytics.readonly`)

**Core Metrics (subject to Deprecation Policy):**

| Metric | API Name | Description |
|---|---|---|
| Views | `views` | Video view count |
| Estimated Minutes Watched | `estimatedMinutesWatched` | Total watch time |
| Average View Duration | `averageViewDuration` | Avg playback length in seconds |
| Subscribers Gained | `subscribersGained` | New subscriptions |
| Subscribers Lost | `subscribersLost` | Unsubscriptions |
| Likes | `likes` | Positive ratings |
| Dislikes | `dislikes` | Negative ratings |
| Comments | `comments` | Comment count |
| Shares | `shares` | Share count |
| Engaged Views | `engagedViews` | Views past initial seconds |
| Viewer Percentage | `viewerPercentage` | % of logged-in viewers |

**Additional Metrics:**

| Metric | API Name | Description |
|---|---|---|
| Average View Percentage | `averageViewPercentage` | Avg % of video watched |
| Red Views | `redViews` | Views by Premium members |
| Estimated Red Minutes Watched | `estimatedRedMinutesWatched` | Premium watch time |
| Videos Added to Playlists | `videosAddedToPlaylists` | Playlist additions |
| Videos Removed from Playlists | `videosRemovedFromPlaylists` | Playlist removals |
| Average Concurrent Viewers | `averageConcurrentViewers` | Livestream avg viewers |
| Peak Concurrent Viewers | `peakConcurrentViewers` | Livestream peak viewers |

### Key Dimensions for Revenue Reports

| Dimension | API Name | Description |
|---|---|---|
| Day | `day` | Date |
| Month | `month` | Month |
| Country | `country` | Viewer country |
| Video | `video` | Video ID |
| Channel | `channel` | Channel ID |
| Playlist | `playlist` | Playlist ID |
| Ad Type | `adType` | Type of ad format |
| Asset | `asset` | Claimed asset ID |

---

## 4. OAuth 2.0 Scopes

### YouTube Analytics API Scopes

| Scope | Access Level |
|---|---|
| `https://www.googleapis.com/auth/youtube` | **Manage** your YouTube account (full access) |
| `https://www.googleapis.com/auth/youtube.readonly` | **View** your YouTube account (read-only) |
| `https://www.googleapis.com/auth/youtubepartner` | **View and manage** your assets and associated content |
| `https://www.googleapis.com/auth/yt-analytics-monetary.readonly` | **View monetary AND non-monetary** Analytics reports |
| `https://www.googleapis.com/auth/yt-analytics.readonly` | **View** YouTube Analytics reports (non-monetary only) |

### YouTube Reporting API Scopes

| Scope | Access Level |
|---|---|
| `https://www.googleapis.com/auth/yt-analytics-monetary.readonly` | View monetary and non-monetary reports |
| `https://www.googleapis.com/auth/yt-analytics.readonly` | View non-monetary reports |

### Scope Selection Guide

- **Revenue tracking only**: `yt-analytics-monetary.readonly`
- **Performance metrics only (no revenue)**: `yt-analytics.readonly`
- **Channel/video metadata**: `youtube.readonly`
- **Full channel management**: `youtube`
- **Content owner / CMS operations**: `youtubepartner`

### Important Notes

- **Service accounts are NOT supported** — you cannot link a service account to a YouTube account. Use OAuth 2.0 with user consent.
- **App verification required** for public apps accessing user data scopes.
- The `yt-analytics-monetary.readonly` scope grants access to BOTH monetary and non-monetary data (it's a superset of `yt-analytics.readonly`).

---

## 5. Sample API Request — Revenue Report

```http
GET https://youtubeanalytics.googleapis.com/v2/reports
  ?metrics=estimatedRevenue,estimatedAdRevenue,cpm,adImpressions,monetizedPlaybacks
  &dimensions=day,country
  &startDate=2026-01-01
  &endDate=2026-06-01
  &ids=channel==MINE
  &sort=day
  &currency=USD
Authorization: Bearer {ACCESS_TOKEN}
```

---

## 6. Key Takeaways for Revenue Tracking

1. **Revenue data is ONLY available via the YouTube Analytics API** — the Data API v3 does not expose any revenue metrics.
2. **You MUST use OAuth 2.0** — service accounts are not supported.
3. **The `yt-analytics-monetary.readonly` scope is required** for any revenue-related metric.
4. **Revenue figures are estimates** and subject to month-end adjustment. They do not include partner-sold or partner-served advertising.
5. **CPM and RPM are accessible** via the `cpm` and `playbackBasedCpm` metrics (gross, not net).
6. **The `estimatedRevenue` metric** is the primary net revenue figure and is a core metric (protected by the Deprecation Policy).
7. **Quota costs**: Analytics API queries consume quota from your Google Cloud project. Monitor usage via the Google Cloud Console.

---

## 7. References

- [YouTube Partner Program Overview](https://support.google.com/youtube/answer/72851)
- [YouTube Monetization Policies](https://support.google.com/youtube/answer/1311392)
- [YouTube Analytics API Metrics](https://developers.google.com/youtube/analytics/metrics)
- [YouTube Analytics API Dimensions](https://developers.google.com/youtube/analytics/dimensions)
- [YouTube Analytics API Authorization](https://developers.google.com/youtube/reporting/guides/authorization)
- [YouTube Analytics API Reference](https://developers.google.com/youtube/analytics/reference/)
- [YouTube Data API v3 - Channels](https://developers.google.com/youtube/v3/docs/channels)
- [YouTube Data API v3 - Videos](https://developers.google.com/youtube/v3/docs/videos)
