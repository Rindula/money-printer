# money-printer

`monetool` — A CLI tool for tracking YouTube channel revenue, analytics, and YPP eligibility.

Pulls data from the YouTube Analytics API and YouTube Data API v3, caches it locally in SQLite, and renders terminal dashboards with optional CSV/HTML report export.

## Features

- **Revenue Dashboard** — Daily, monthly, and custom date-range revenue reports
- **YPP Eligibility Tracking** — Progress bars for subscribers, watch hours, and Shorts views
- **Video Analytics** — Top videos by revenue, views, likes, or CPM
- **Country Breakdown** — Revenue grouped by country
- **CSV/HTML Export** — Generate shareable reports
- **SQLite Caching** — Avoid redundant API calls; data persists across runs
- **JSON Output** — Machine-readable output for scripting
- **Daemon Mode** — Periodic polling for background data collection
- **OAuth2 Authentication** — Local server redirect or device code flow

## Prerequisites

- Go 1.25+
- A Google Cloud project with YouTube Data API v3 and YouTube Analytics API enabled
- OAuth2 credentials (Client ID + Client Secret)

## Installation

```bash
git clone https://github.com/yourusername/money-printer.git
cd money-printer
go build -o monetool .
```

## Quick Start

### 1. Create an OAuth2 App

1. Go to [Google Cloud Console](https://console.cloud.google.com/)
2. Create a new project (or select an existing one)
3. Enable **YouTube Data API v3** and **YouTube Analytics API**
4. Go to **Credentials** → **Create Credentials** → **OAuth client ID**
5. Choose **Desktop app** as the application type
6. Download the client credentials JSON — you'll need the **Client ID** and **Client Secret**

### 2. Configure

Set environment variables:

```bash
export MP_OAUTH_CLIENT_ID="your-client-id.apps.googleusercontent.com"
export MP_OAUTH_CLIENT_SECRET="your-client-secret"
```

Or create a `config.yaml`:

```yaml
oauth:
  client_id: "your-client-id.apps.googleusercontent.com"
  client_secret: "your-client-secret"
  redirect_uri: "http://localhost:8888/callback"
  token_file: "~/.moneyprinter/token.json"

quota:
  max_daily_units: 10000
  safety_margin: 0.8

poll:
  interval: 6h

log_level: info
```

### 3. Authenticate

```bash
./monetool auth
```

This opens your browser for OAuth2 authorization. The token is saved locally for future use.

### 4. Run Commands

```bash
# Revenue report for the last 30 days
./monetool report

# Revenue for a specific month
./monetool report --month 2025-07

# Revenue for a custom date range
./monetool report --from 2025-07-01 --to 2025-07-31

# Export as CSV
./monetool report --month 2025-07 --format csv --output july.csv

# Export as HTML
./monetool report --month 2025-07 --format html --output july.html

# JSON output
./monetool report --month 2025-07 --json

# Daily breakdown (last 30 days)
./monetool daily --days 30

# Monthly breakdown for a year
./monetool monthly --year 2025

# Top 10 videos by revenue
./monetool videos --from 2025-07-01 --to 2025-07-31 --limit 10

# Revenue by country
./monetool by-country --from 2025-07-01 --to 2025-07-31

# Channel info and YPP status
./monetool channel

# Revenue trend (sparkline)
./monetool trend --days 30

# Start daemon for periodic polling
./monetool daemon

# Print version
./monetool version
```

## Commands Reference

| Command | Description | Key Flags |
|---------|-------------|-----------|
| `report` | Revenue report for a date range | `--month`, `--from`, `--to`, `--format`, `--output`, `--json` |
| `daily` | Daily revenue breakdown | `--days`, `--format`, `--output` |
| `monthly` | Monthly revenue breakdown | `--year`, `--format`, `--output` |
| `videos` | Top videos by revenue | `--from`, `--to`, `--limit`, `--sort`, `--format`, `--output` |
| `by-country` | Revenue grouped by country | `--from`, `--to` |
| `channel` | Channel info and YPP progress | — |
| `trend` | Revenue sparkline | `--days` |
| `auth` | Authenticate with YouTube | — |
| `daemon` | Run periodic polling | — |
| `version` | Print version | — |

### Global Flags

| Flag | Description |
|------|-------------|
| `--config` | Path to config file |
| `--db` | Path to SQLite database |
| `--json` | Output as JSON |

## Configuration

Configuration is loaded from (in order of precedence):

1. CLI flags (highest priority)
2. Environment variables (prefixed with `MP_`)
3. Config file (`config.yaml`)
4. Defaults (lowest priority)

### Environment Variables

| Variable | Description |
|----------|-------------|
| `MP_OAUTH_CLIENT_ID` | OAuth2 Client ID |
| `MP_OAUTH_CLIENT_SECRET` | OAuth2 Client Secret |
| `MP_OAUTH_REDIRECT_URI` | OAuth2 Redirect URI |
| `MP_OAUTH_TOKEN_FILE` | Path to token file |
| `MP_DB` | SQLite database path |
| `MP_QUOTA_MAX_DAILY_UNITS` | Daily API quota limit |
| `MP_QUOTA_SAFETY_MARGIN` | Quota safety margin (0.0–1.0) |
| `MP_POLL_INTERVAL` | Daemon poll interval |
| `MP_LOG_LEVEL` | Log level (debug, info, warn, error) |
| `MP_JSON` | Enable JSON output mode |

## Data Model

### Cached Data

All API responses are cached in a local SQLite database:

- **channels** — Channel metadata and statistics
- **videos** — Video metadata and statistics
- **revenue_reports** — Revenue and analytics data (unique on channel/day/month/country/video/ad_type)
- **quota_usage** — Daily API quota tracking

### Revenue Metrics

The following metrics are available from the YouTube Analytics API:

- `estimatedRevenue` — Total estimated revenue
- `estimatedAdRevenue` — Ad revenue
- `estimatedRedPartnerRevenue` — YouTube Premium revenue
- `grossRevenue` — Gross revenue
- `cpm` — Cost per 1000 impressions
- `playbackBasedCpm` — Playback-based CPM
- `adImpressions` — Number of ad impressions
- `monetizedPlaybacks` — Monetized playbacks
- `views` — Total views
- `estimatedMinutesWatched` — Watch time in minutes
- `averageViewDuration` — Average view duration
- `subscribersGained` / `subscribersLost` — Subscriber changes
- `likes`, `comments`, `shares` — Engagement metrics

## YPP Eligibility

The `channel` command shows your progress toward YouTube Partner Program eligibility:

- **Long-form path**: 1,000 subscribers + 4,000 watch hours (12 months)
- **Shorts path**: 1,000 subscribers + 10,000,000 Shorts views (90 days)

Progress bars show how close you are to each threshold.

## Testing

```bash
# Run all tests
go test ./...

# Run tests for a specific package
go test ./models/ -v
go test ./config/ -v
go test ./internal/store/ -v
go test ./internal/report/ -v
go test ./internal/render/ -v
go test ./internal/ytclient/ -v

# Run integration tests (requires OAuth credentials)
MP_INTEGRATION=1 MP_OAUTH_CLIENT_ID=xxx MP_OAUTH_CLIENT_SECRET=yyy go test ./internal/ytclient/ -run Integration -v
```

### Test Coverage

| Package | Tests | Description |
|---------|-------|-------------|
| `models` | 24 | Metrics, dimensions, YPP status, aggregation, revenue report keys, OAuth config, token validation |
| `config` | 10 | Defaults, file loading, env vars, overrides, poll duration, directory creation |
| `store` | 15 | CRUD operations for channels, videos, revenue reports, quota usage, top videos |
| `report` | 5 | CSV export, HTML export, empty data handling |
| `render` | 28 | Formatting, tables, progress bars, sparklines, YPP status display |
| `ytclient` | 12+3 | Client creation, auth state, token copy, HTTP requests, retry logic, API error parsing, integration tests |

## Project Structure

```
money-printer/
├── main.go                    # Entry point
├── cmd/
│   └── root.go                # Cobra CLI commands (11 subcommands)
├── config/
│   ├── config.go              # Configuration loading (viper)
│   └── config_test.go         # Config tests
├── models/
│   ├── channel.go             # Channel model + YPP logic
│   ├── video.go               # Video model
│   ├── metrics.go             # Metric/dimension types
│   ├── report.go              # Revenue report + aggregation
│   ├── oauth.go               # OAuth config + token
│   └── models_test.go         # Model tests
├── internal/
│   ├── ytclient/
│   │   ├── ytclient.go        # Client creation, token management
│   │   ├── client.go          # HTTP client with retry + rate limiting
│   │   ├── oauth.go           # OAuth2 flows (server + device code)
│   │   ├── youtube_data.go    # YouTube Data API v3 calls
│   │   ├── youtube_analytics.go # YouTube Analytics API calls
│   │   ├── ratelimit.go       # Token bucket rate limiter
│   │   ├── ytclient_test.go   # Unit tests
│   │   └── integration_test.go # Integration tests (skipped by default)
│   ├── store/
│   │   ├── db.go              # SQLite database + schema
│   │   ├── store.go           # CRUD operations
│   │   └── store_test.go      # Store tests
│   ├── report/
│   │   ├── generator.go       # Report generation (API + cache)
│   │   ├── export.go          # CSV/HTML export
│   │   └── report_test.go     # Export tests
│   └── render/
│       ├── table.go           # Terminal rendering (tables, progress bars, sparklines)
│       └── render_test.go     # Render tests
├── go.mod
├── go.sum
└── README.md
```

## API Quotas

The YouTube Analytics API has a daily quota of 10,000 units. The tool tracks usage and respects a configurable safety margin (default: 80%).

| API Call | Quota Cost |
|----------|-----------|
| `channels.list` | 1 unit |
| `videos.list` | 1 unit |
| `playlistItems.list` | 1 unit |
| `analytics.reports.query` | 1 unit |

## License

MIT
