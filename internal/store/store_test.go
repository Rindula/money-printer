package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"money-printer/models"
)

func testDB(t *testing.T) *DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open() error: %v", err)
	}
	return db
}

func TestOpen(t *testing.T) {
	db := testDB(t)
	defer db.Close()

	ver, err := db.SchemaVersion()
	if err != nil {
		t.Fatalf("SchemaVersion() error: %v", err)
	}
	if ver != 1 {
		t.Errorf("SchemaVersion = %d, want 1", ver)
	}
}

func TestOpenInMemory(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open(:memory:) error: %v", err)
	}
	defer db.Close()
}

func TestSaveAndGetChannel(t *testing.T) {
	db := testDB(t)
	defer db.Close()

	ch := &models.Channel{
		ID:              "UCtest123",
		Title:           "Test Channel",
		Description:     "A test channel",
		CustomURL:       "@testchannel",
		PublishedAt:     time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		ThumbnailURL:    "https://example.com/thumb.jpg",
		Country:         "US",
		DefaultLanguage: "en",
		ViewCount:       100000,
		SubscriberCount: 5000,
		VideoCount:      100,
		FetchedAt:       time.Now().UTC(),
	}

	if err := db.SaveChannel(ch); err != nil {
		t.Fatalf("SaveChannel() error: %v", err)
	}

	got, err := db.GetChannel("UCtest123")
	if err != nil {
		t.Fatalf("GetChannel() error: %v", err)
	}
	if got == nil {
		t.Fatal("GetChannel() returned nil")
	}
	if got.Title != "Test Channel" {
		t.Errorf("Title = %q, want %q", got.Title, "Test Channel")
	}
	if got.SubscriberCount != 5000 {
		t.Errorf("SubscriberCount = %d, want 5000", got.SubscriberCount)
	}
	if got.ViewCount != 100000 {
		t.Errorf("ViewCount = %d, want 100000", got.ViewCount)
	}
}

func TestGetChannelNotFound(t *testing.T) {
	db := testDB(t)
	defer db.Close()

	got, err := db.GetChannel("nonexistent")
	if err != nil {
		t.Fatalf("GetChannel() error: %v", err)
	}
	if got != nil {
		t.Error("GetChannel() should return nil for nonexistent channel")
	}
}

func TestSaveChannelUpdate(t *testing.T) {
	db := testDB(t)
	defer db.Close()

	ch := &models.Channel{
		ID:              "UCtest123",
		Title:           "Original Title",
		SubscriberCount: 100,
		FetchedAt:       time.Now().UTC(),
	}
	if err := db.SaveChannel(ch); err != nil {
		t.Fatalf("SaveChannel() error: %v", err)
	}

	ch.Title = "Updated Title"
	ch.SubscriberCount = 200
	if err := db.SaveChannel(ch); err != nil {
		t.Fatalf("SaveChannel() update error: %v", err)
	}

	got, err := db.GetChannel("UCtest123")
	if err != nil {
		t.Fatalf("GetChannel() error: %v", err)
	}
	if got.Title != "Updated Title" {
		t.Errorf("Title = %q, want %q", got.Title, "Updated Title")
	}
	if got.SubscriberCount != 200 {
		t.Errorf("SubscriberCount = %d, want 200", got.SubscriberCount)
	}
}

func TestSaveAndGetVideo(t *testing.T) {
	db := testDB(t)
	defer db.Close()

	v := &models.Video{
		ID:          "vid123",
		ChannelID:   "UCtest123",
		Title:       "Test Video",
		Description: "A test video",
		PublishedAt: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		ViewCount:   5000,
		LikeCount:   100,
		FetchedAt:   time.Now().UTC(),
	}

	if err := db.SaveVideo(v); err != nil {
		t.Fatalf("SaveVideo() error: %v", err)
	}
}

func TestUpsertRevenueReport(t *testing.T) {
	db := testDB(t)
	defer db.Close()

	day := time.Date(2025, 7, 15, 0, 0, 0, 0, time.UTC)
	r := &models.RevenueReport{
		Source:              "revenue",
		Day:                 &day,
		ChannelID:           "MINE",
		EstimatedRevenue:    100.50,
		Views:               10000,
		EstimatedMinutesWatched: 500,
		FetchedAt:           time.Now().UTC(),
	}

	if err := db.UpsertRevenueReport(r); err != nil {
		t.Fatalf("UpsertRevenueReport() error: %v", err)
	}
}

func TestUpsertRevenueReports(t *testing.T) {
	db := testDB(t)
	defer db.Close()

	day1 := time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC)
	day2 := time.Date(2025, 7, 2, 0, 0, 0, 0, time.UTC)
	rows := []models.RevenueReport{
		{Day: &day1, ChannelID: "MINE", EstimatedRevenue: 50, FetchedAt: time.Now().UTC()},
		{Day: &day2, ChannelID: "MINE", EstimatedRevenue: 75, FetchedAt: time.Now().UTC()},
	}

	if err := db.UpsertRevenueReports(rows); err != nil {
		t.Fatalf("UpsertRevenueReports() error: %v", err)
	}
}

func TestGetDailyRevenue(t *testing.T) {
	db := testDB(t)
	defer db.Close()

	day1 := time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC)
	day2 := time.Date(2025, 7, 2, 0, 0, 0, 0, time.UTC)
	day3 := time.Date(2025, 7, 3, 0, 0, 0, 0, time.UTC)
	rows := []models.RevenueReport{
		{Day: &day1, ChannelID: "MINE", EstimatedRevenue: 50, FetchedAt: time.Now().UTC()},
		{Day: &day2, ChannelID: "MINE", EstimatedRevenue: 75, FetchedAt: time.Now().UTC()},
		{Day: &day3, ChannelID: "MINE", EstimatedRevenue: 100, FetchedAt: time.Now().UTC()},
	}
	if err := db.UpsertRevenueReports(rows); err != nil {
		t.Fatalf("setup error: %v", err)
	}

	got, err := db.GetDailyRevenue("MINE", "2025-07-01", "2025-07-02")
	if err != nil {
		t.Fatalf("GetDailyRevenue() error: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("GetDailyRevenue() returned %d rows, want 2", len(got))
	}
}

func TestGetMonthlyRevenue(t *testing.T) {
	db := testDB(t)
	defer db.Close()

	month := "2025-07"
	rows := []models.RevenueReport{
		{Month: &month, ChannelID: "MINE", EstimatedRevenue: 1000, FetchedAt: time.Now().UTC()},
	}
	if err := db.UpsertRevenueReports(rows); err != nil {
		t.Fatalf("setup error: %v", err)
	}

	got, err := db.GetMonthlyRevenue("MINE", 2025)
	if err != nil {
		t.Fatalf("GetMonthlyRevenue() error: %v", err)
	}
	if len(got) != 1 {
		t.Errorf("GetMonthlyRevenue() returned %d rows, want 1", len(got))
	}
}

func TestGetLatestRevenueDate(t *testing.T) {
	db := testDB(t)
	defer db.Close()

	// Empty DB should return empty string
	latest, err := db.GetLatestRevenueDate("MINE")
	if err != nil {
		t.Fatalf("GetLatestRevenueDate() error: %v", err)
	}
	if latest != "" {
		t.Errorf("GetLatestRevenueDate() = %q, want empty", latest)
	}

	// Insert data
	day := time.Date(2025, 7, 15, 0, 0, 0, 0, time.UTC)
	r := &models.RevenueReport{
		Day:       &day,
		ChannelID: "MINE",
		FetchedAt: time.Now().UTC(),
	}
	if err := db.UpsertRevenueReport(r); err != nil {
		t.Fatalf("setup error: %v", err)
	}

	latest, err = db.GetLatestRevenueDate("MINE")
	if err != nil {
		t.Fatalf("GetLatestRevenueDate() error: %v", err)
	}
	if latest != "2025-07-15" {
		t.Errorf("GetLatestRevenueDate() = %q, want %q", latest, "2025-07-15")
	}
}

func TestQuotaUsage(t *testing.T) {
	db := testDB(t)
	defer db.Close()

	// Initially zero
	usage, err := db.GetQuotaUsage()
	if err != nil {
		t.Fatalf("GetQuotaUsage() error: %v", err)
	}
	if usage != 0 {
		t.Errorf("GetQuotaUsage() = %d, want 0", usage)
	}

	// Increment
	if err := db.IncrementQuotaUsage(100); err != nil {
		t.Fatalf("IncrementQuotaUsage() error: %v", err)
	}

	usage, err = db.GetQuotaUsage()
	if err != nil {
		t.Fatalf("GetQuotaUsage() error: %v", err)
	}
	if usage != 100 {
		t.Errorf("GetQuotaUsage() = %d, want 100", usage)
	}

	// Increment again
	if err := db.IncrementQuotaUsage(50); err != nil {
		t.Fatalf("IncrementQuotaUsage() error: %v", err)
	}

	usage, err = db.GetQuotaUsage()
	if err != nil {
		t.Fatalf("GetQuotaUsage() error: %v", err)
	}
	if usage != 150 {
		t.Errorf("GetQuotaUsage() = %d, want 150", usage)
	}
}

func TestGetTopVideos(t *testing.T) {
	db := testDB(t)
	defer db.Close()

	v1 := &models.Video{ID: "v1", ChannelID: "UCtest", Title: "Video 1", ViewCount: 1000, FetchedAt: time.Now().UTC()}
	v2 := &models.Video{ID: "v2", ChannelID: "UCtest", Title: "Video 2", ViewCount: 5000, FetchedAt: time.Now().UTC()}
	v3 := &models.Video{ID: "v3", ChannelID: "UCtest", Title: "Video 3", ViewCount: 2000, FetchedAt: time.Now().UTC()}

	for _, v := range []*models.Video{v1, v2, v3} {
		if err := db.SaveVideo(v); err != nil {
			t.Fatalf("SaveVideo() error: %v", err)
		}
	}

	videos, err := db.GetTopVideos("UCtest", models.SortByViews, 2)
	if err != nil {
		t.Fatalf("GetTopVideos() error: %v", err)
	}
	if len(videos) != 2 {
		t.Fatalf("GetTopVideos() returned %d videos, want 2", len(videos))
	}
	// Should be ordered by view_count DESC
	if videos[0].ID != "v2" {
		t.Errorf("first video = %q, want %q", videos[0].ID, "v2")
	}
	if videos[1].ID != "v3" {
		t.Errorf("second video = %q, want %q", videos[1].ID, "v3")
	}
}

func TestGetRevenueByVideo(t *testing.T) {
	db := testDB(t)
	defer db.Close()

	day := time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC)
	rows := []models.RevenueReport{
		{Day: &day, ChannelID: "MINE", VideoID: "vid1", EstimatedRevenue: 100, FetchedAt: time.Now().UTC()},
		{Day: &day, ChannelID: "MINE", VideoID: "vid2", EstimatedRevenue: 200, FetchedAt: time.Now().UTC()},
	}
	if err := db.UpsertRevenueReports(rows); err != nil {
		t.Fatalf("setup error: %v", err)
	}

	got, err := db.GetRevenueByVideo("MINE", "2025-07-01", "2025-07-01", 10)
	if err != nil {
		t.Fatalf("GetRevenueByVideo() error: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("GetRevenueByVideo() returned %d rows, want 2", len(got))
	}
}

func TestClose(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open() error: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Errorf("Close() error: %v", err)
	}
}

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
