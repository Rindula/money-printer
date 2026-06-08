package store

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// DB wraps sql.DB with money-printer schema management.
type DB struct {
	db *sql.DB
}

// Open opens or creates the SQLite database at path and initializes the schema.
func Open(path string) (*DB, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, fmt.Errorf("opening sqlite db: %w", err)
	}

	db.SetMaxOpenConns(1) // SQLite single-writer

	wrapper := &DB{db: db}
	if err := wrapper.initSchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("initializing schema: %w", err)
	}

	return wrapper, nil
}

// Close closes the database connection.
func (d *DB) Close() error {
	return d.db.Close()
}

// initSchema creates tables if they don't exist.
func (d *DB) initSchema() error {
	schema := `
	PRAGMA user_version = 1;

	CREATE TABLE IF NOT EXISTS channels (
		id              TEXT PRIMARY KEY,
		title           TEXT NOT NULL DEFAULT '',
		description     TEXT NOT NULL DEFAULT '',
		custom_url      TEXT NOT NULL DEFAULT '',
		published_at    TEXT NOT NULL DEFAULT '',
		thumbnail_url   TEXT NOT NULL DEFAULT '',
		country         TEXT NOT NULL DEFAULT '',
		default_language TEXT NOT NULL DEFAULT '',
		view_count      INTEGER NOT NULL DEFAULT 0,
		subscriber_count INTEGER NOT NULL DEFAULT 0,
		video_count     INTEGER NOT NULL DEFAULT 0,
		hidden_subscriber_count INTEGER NOT NULL DEFAULT 0,
		watch_hours_12m  REAL NOT NULL DEFAULT 0,
		shorts_views_90d INTEGER NOT NULL DEFAULT 0,
		eligible_for_ypp INTEGER NOT NULL DEFAULT 0,
		ypp_check_date   TEXT NOT NULL DEFAULT '',
		fetched_at       TEXT NOT NULL DEFAULT ''
	);

	CREATE TABLE IF NOT EXISTS videos (
		id                    TEXT PRIMARY KEY,
		channel_id            TEXT NOT NULL DEFAULT '',
		title                 TEXT NOT NULL DEFAULT '',
		description           TEXT NOT NULL DEFAULT '',
		published_at          TEXT NOT NULL DEFAULT '',
		thumbnail_url         TEXT NOT NULL DEFAULT '',
		language              TEXT NOT NULL DEFAULT '',
		duration_iso          TEXT NOT NULL DEFAULT '',
		live_broadcast        TEXT NOT NULL DEFAULT 'none',
		license               TEXT NOT NULL DEFAULT 'youtube',
		cc_license            TEXT NOT NULL DEFAULT '',
		view_count            INTEGER NOT NULL DEFAULT 0,
		like_count            INTEGER NOT NULL DEFAULT 0,
		comment_count         INTEGER NOT NULL DEFAULT 0,
		estimated_revenue     REAL NOT NULL DEFAULT 0,
		estimated_ad_revenue  REAL NOT NULL DEFAULT 0,
		cpm                   REAL NOT NULL DEFAULT 0,
		playback_based_cpm    REAL NOT NULL DEFAULT 0,
		ad_impressions        INTEGER NOT NULL DEFAULT 0,
		monetized_playbacks   INTEGER NOT NULL DEFAULT 0,
		avg_view_duration_secs REAL NOT NULL DEFAULT 0,
		avg_view_percentage   REAL NOT NULL DEFAULT 0,
		fetched_at            TEXT NOT NULL DEFAULT ''
	);

	CREATE INDEX IF NOT EXISTS idx_videos_channel ON videos(channel_id);

	CREATE TABLE IF NOT EXISTS revenue_reports (
		id                        INTEGER PRIMARY KEY AUTOINCREMENT,
		source                    TEXT NOT NULL DEFAULT 'revenue',
		day                       TEXT,
		month                     TEXT,
		country                   TEXT NOT NULL DEFAULT '',
		video_id                  TEXT NOT NULL DEFAULT '',
		channel_id                TEXT NOT NULL DEFAULT '',
		ad_type                   TEXT NOT NULL DEFAULT '',
		estimated_revenue         REAL NOT NULL DEFAULT 0,
		estimated_ad_revenue      REAL NOT NULL DEFAULT 0,
		estimated_red_partner_revenue REAL NOT NULL DEFAULT 0,
		gross_revenue             REAL NOT NULL DEFAULT 0,
		cpm                       REAL NOT NULL DEFAULT 0,
		playback_based_cpm        REAL NOT NULL DEFAULT 0,
		ad_impressions            INTEGER NOT NULL DEFAULT 0,
		monetized_playbacks       INTEGER NOT NULL DEFAULT 0,
		views                     INTEGER NOT NULL DEFAULT 0,
		estimated_minutes_watched REAL NOT NULL DEFAULT 0,
		average_view_duration     REAL NOT NULL DEFAULT 0,
		subscribers_gained        INTEGER NOT NULL DEFAULT 0,
		subscribers_lost          INTEGER NOT NULL DEFAULT 0,
		likes                     INTEGER NOT NULL DEFAULT 0,
		comments                  INTEGER NOT NULL DEFAULT 0,
		shares                    INTEGER NOT NULL DEFAULT 0,
		fetched_at                TEXT NOT NULL DEFAULT '',
		finalized                 INTEGER NOT NULL DEFAULT 0,

		UNIQUE(channel_id, day, month, country, video_id, ad_type)
	);

	CREATE INDEX IF NOT EXISTS idx_revenue_channel_day ON revenue_reports(channel_id, day);
	CREATE INDEX IF NOT EXISTS idx_revenue_month ON revenue_reports(month);

	CREATE TABLE IF NOT EXISTS quota_usage (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		date       TEXT NOT NULL UNIQUE,  -- "YYYY-MM-DD"
		units_used INTEGER NOT NULL DEFAULT 0,
		updated_at TEXT NOT NULL DEFAULT ''
	);
	`

	_, err := d.db.Exec(schema)
	return err
}

// SchemaVersion returns the current user_version of the database.
func (d *DB) SchemaVersion() (int, error) {
	var ver int
	err := d.db.QueryRow("PRAGMA user_version").Scan(&ver)
	return ver, err
}

// Exec executes a query without returning rows.
func (d *DB) Exec(query string, args ...interface{}) (sql.Result, error) {
	return d.db.Exec(query, args...)
}

// Query executes a query that returns rows.
func (d *DB) Query(query string, args ...interface{}) (*sql.Rows, error) {
	return d.db.Query(query, args...)
}

// QueryRow executes a query that returns a single row.
func (d *DB) QueryRow(query string, args ...interface{}) *sql.Row {
	return d.db.QueryRow(query, args...)
}
