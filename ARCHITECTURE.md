# money-printer — Architecture & Data Model

## Overview

money-printer is a Go CLI tool for tracking YouTube channel revenue and
performance metrics via the YouTube Analytics API. It helps creators monitor
progress toward YouTube Partner Program (YPP) eligibility thresholds and
analyze monetization revenue over time.

The tool talks to the YouTube Data API v3 (channel/video metadata) and the
YouTube Analytics API (revenue and performance metrics). It caches fetched
metrics locally in SQLite to avoid redundant API calls and stay within quota
limits.

## Storage Decision: SQLite

We use **SQLite** (via `modernc.org/sqlite` — pure-Go, no CGO) for local
metric caching.

Rationale:

| Factor | SQLite | JSON files |
|--------|--------|------------|
| Concurrent reads | Safe (WAFER mode) | Race-prone without locks |
| Query ranges (e.g. revenue by date range) | Simple SQL | Load all, filter in Go |
| Schema migrations | `user_version` + DDL | None — manual |
| Binary size | +~2 MB (modernc) | Zero |
| Portability | Single `.db` file | Many `.json` files |

JSON files would work but make time-range queries and deduplication harder.
SQLite is a single file, requires no server, and gives us SQL for free.

## Project Structure

```
money-printer/
├── main.go                    # Entrypoint, CLI flag wiring
├── go.mod
├── go.sum
├── ARCHITECTURE.md            # This file
├── config.yaml                # Default config (API keys, OAuth paths)
├── models/                    # Domain types
│   ├── channel.go             # Channel struct + YPP status
│   ├── video.go               # Video struct
│   ├── report.go              # RevenueReport + AnalyticsReport
│   ├── metrics.go             # API metric constants (enum-like)
│   └── oauth.go               # OAuth token + flow types
├── config/
│   └── config.go              # Config loading (YAML + env + flags)
├── cmd/
│   └── root.go                # Cobra root command + subcommands
├── internal/
│   ├── api/
│   │   ├── youtube_data.go    # YouTube Data API v3 client
│   │   └── youtube_analytics.go # YouTube Analytics API client
│   ├── store/
│   │   ├── db.go              # SQLite connection + schema init
│   │   ├── channel_store.go   # Channel CRUD + cache
│   │   ├── video_store.go     # Video CRUD + cache
│   │   └── report_store.go    # Revenue report persistence
│   ├── ypp/
│   │   └── eligibility.go     # YPP threshold checking logic
│   └── render/
│       ├── table.go           # Terminal table output
│       └── chart.go           # ASCII sparkline / bar chart (stretch)
├── .github/workflows/build.yml
├── Dockerfile
└── k8s/                       # Kubernetes manifests (cronjob for polling)
```

## Package Dependencies

```
cmd         -> config, internal/api, internal/store, internal/ypp, models
internal/api -> models, oauth (from models/oauth), net/http wrapper
internal/store -> models, modernc.org/sqlite
internal/ypp  -> models, internal/api
config       -> models (Config struct)
```

## CLI Design (Cobra)

```
money-printer [command] [flags]
```

### Root Flags

| Flag | Env Var | Default | Description |
|------|---------|---------|-------------|
| `--config` | `MP_CONFIG` | `./config.yaml` | Path to config file |
| `--db` | `MP_DB_PATH` | `./moneyprinter.db` | SQLite database path |
| `--log-level` | `MP_LOG_LEVEL` | `info` | debug, info, warn, error |
| `--json` | `MP_JSON` | `false` | Output as JSON (machine-readable) |

### Subcommands

| Command | Aliases | Purpose |
|---------|---------|---------|
| `auth` | — | OAuth2 login flow (opens browser, stores token) |
| `channel info` | `ch` | Show channel metadata + YPP progress |
| `revenue` | `rev` | Revenue reports (default: last 30 days) |
| `revenue daily` | — | Daily revenue breakdown |
| `revenue monthly` | — | Monthly revenue breakdown |
| `revenue by-country` | — | Revenue grouped by country |
| `videos` | `v` | List top videos by revenue/views |
| `videos stats <id>` | — | Detailed stats for a single video |
| `ypp` | — | Check YPP eligibility status |
| `daemon` | `d` | Start periodic polling (or use k8s CronJob) |

### Example Invocations

```bash
# One-time OAuth setup
money-printer auth

# Quick channel overview
money-printer channel info

# Last 30 days revenue as table
money-printer revenue --from 2026-05-01 --to 2026-05-31

# Monthly revenue for 2026, JSON output
money-printer revenue monthly --year 2026 --json

# Top 10 videos by estimated revenue
money-printer videos --sort revenue --limit 10

# YPP eligibility check (subscribers, watch hours)
money-printer ypp

# Run as daemon polling every 6 hours
money-printer daemon --interval 6h
```

## Configuration (config.yaml)

```yaml
# YouTube API OAuth2 credentials
oauth:
  client_id: "YOUR_CLIENT_ID.apps.googleusercontent.com"
  client_secret: "YOUR_SECRET"
  redirect_uri: "http://localhost:8888/callback"
  token_file: "~/.moneyprinter/token.json"

# API quota budget (max units/day; 10,000 default)
quota:
  max_daily_units: 10000
  safety_margin: 0.8  # stop at 80% of budget

# Polling interval for daemon mode
poll:
  interval: "6h"

# Logging
log_level: "info"
```

Config is loaded in this priority (highest first):
1. CLI flags
2. Environment variables (`MP_*`)
3. Config YAML file

## YouTube API Integration

### OAuth2 Scopes

| Scope | When Needed |
|-------|-------------|
| `youtube.readonly` | Always (channel metadata) |
| `yt-analytics.readonly` | Performance metrics (views, watch time) |
| `yt-analytics-monetary.readonly` | Revenue data (estimatedRevenue, CPM, ...) |

### Quota Budgeting

Analytics API queries cost 1 unit. Data API calls cost 1–100 units. We
track cumulative daily usage in SQLite (`quota_usage` table) and stop 80%
of the budget to avoid surprise exhaustion.

### Caching Strategy

- Channel metadata: cache for 24 hours (subscribers, video count change slowly)
- Video metadata: cache for 1 hour
- Analytics reports: cache by `(metric, dimension, date_range)` for 1 hour
- Revenue figures are estimates and subject to month-end adjustment; we store
  fetch timestamp and mark entries older than 30 days as "finalized"

## YPP Eligibility Tracking

Thresholds (2025–2026):

| Path | Subscribers | Watch Time |
|------|-------------|------------|
| Long-form | 1,000 | 4,000 hrs (trailing 12 months) |
| Shorts | 1,000 | 10M Shorts views (trailing 90 days) |

The `ypp` command queries the Analytics API for subscriber count,
estimatedMinutesWatched, and Shorts views, then renders progress bars
toward each threshold.

## Deployment Modes

1. **Manual CLI** — run commands interactively
2. **Daemon** — long-running process polling on an interval
3. **Kubernetes CronJob** — scheduled job running `money-printer ypp` and
   `money-printer revenue daily` at configured times; uses PersistentVolume
   Claim for the SQLite DB

## Data Flow

```
[YouTube Analytics API]
        |
   internal/api/youtube_analytics.go
        |
        v
   models.RevenueReport / models.AnalyticsReport
        |
   internal/store/report_store.go  (SQLite upsert)
        |
        v
   cmd/  (table rendering or JSON stdout)
```

## Testing Strategy

- Unit tests for `ypp/eligibility.go` (threshold logic is pure Go)
- Integration tests via Google API mock server (`httptest`)
- Fixtures in `test/testdata/` (sample API JSON responses)
- `go test ./...` in CI (GitHub Actions)

## Dependencies

| Package | Purpose |
|---------|---------|
| `spf13/cobra` | CLI framework |
| `spf13/viper` | Config loading (YAML + env + flags) |
| `modernc.org/sqlite` | SQLite driver (pure Go, no CGO) |
| `google.golang.org/api/youtube/v3` | YouTube Data API client |
| `golang.org/x/oauth2` | OAuth2 token flow |
| `olekukonko/tablewriter` | Terminal table output |
| `fatih/color` | Terminal colors (for YPP progress bars, revenue +/-) |
