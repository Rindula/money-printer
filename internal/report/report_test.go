package report

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"money-printer/models"
)

func TestExportCSV(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.csv")

	day := time.Date(2025, 7, 15, 0, 0, 0, 0, time.UTC)
	rows := []models.RevenueReport{
		{
			Day:                &day,
			ChannelID:          "MINE",
			EstimatedRevenue:   100.50,
			EstimatedAdRevenue: 80.00,
			CPM:                5.0,
			AdImpressions:      5000,
			Views:              10000,
			EstimatedMinutesWatched: 500,
			AverageViewDuration: 30,
			SubscribersGained:  10,
			SubscribersLost:    2,
			Likes:              100,
			Comments:           20,
			Shares:             5,
			Finalized:          true,
			FetchedAt:          time.Now().UTC(),
		},
	}

	if err := ExportCSV(path, rows); err != nil {
		t.Fatalf("ExportCSV() error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading CSV: %v", err)
	}

	content := string(data)
	if !strings.Contains(content, "Day") {
		t.Error("CSV missing header")
	}
	if !strings.Contains(content, "2025-07-15") {
		t.Error("CSV missing date")
	}
	if !strings.Contains(content, "100.50") {
		t.Error("CSV missing revenue")
	}
}

func TestExportCSVEmpty(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "empty.csv")

	if err := ExportCSV(path, nil); err != nil {
		t.Fatalf("ExportCSV() error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading CSV: %v", err)
	}

	content := string(data)
	lines := strings.Split(strings.TrimSpace(content), "\n")
	if len(lines) != 1 {
		t.Errorf("CSV should have only header, got %d lines", len(lines))
	}
}

func TestExportHTML(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.html")

	day := time.Date(2025, 7, 15, 0, 0, 0, 0, time.UTC)
	summary := &models.AnalyticsSummary{
		Rows: []models.RevenueReport{
			{
				Day:              &day,
				EstimatedRevenue: 100.50,
				CPM:              5.0,
				AdImpressions:    5000,
				Views:            10000,
			},
		},
		TotalEstimatedRevenue:   100.50,
		TotalViews:              10000,
		TotalAdImpressions:      5000,
		AvgCPM:                  5.0,
		TotalMinutesWatched:     500,
		NetSubscribers:          8,
		TotalLikes:              100,
		TotalComments:           20,
	}

	if err := ExportHTML(path, summary, "Test Report"); err != nil {
		t.Fatalf("ExportHTML() error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading HTML: %v", err)
	}

	content := string(data)
	if !strings.Contains(content, "Test Report") {
		t.Error("HTML missing title")
	}
	if !strings.Contains(content, "100.50") {
		t.Error("HTML missing revenue")
	}
	if !strings.Contains(content, "<!DOCTYPE html>") {
		t.Error("HTML missing doctype")
	}
	if !strings.Contains(content, "<table>") {
		t.Error("HTML missing table")
	}
}

func TestExportHTMLNilDay(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.html")

	summary := &models.AnalyticsSummary{
		Rows: []models.RevenueReport{
			{
				Day:              nil,
				EstimatedRevenue: 50,
			},
		},
		TotalEstimatedRevenue: 50,
	}

	if err := ExportHTML(path, summary, "Nil Day Report"); err != nil {
		t.Fatalf("ExportHTML() error: %v", err)
	}
}

func TestExportCSVMultipleRows(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "multi.csv")

	day1 := time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC)
	day2 := time.Date(2025, 7, 2, 0, 0, 0, 0, time.UTC)
	month := "2025-07"
	rows := []models.RevenueReport{
		{Day: &day1, ChannelID: "MINE", EstimatedRevenue: 50, FetchedAt: time.Now().UTC()},
		{Day: &day2, ChannelID: "MINE", EstimatedRevenue: 75, FetchedAt: time.Now().UTC()},
		{Month: &month, ChannelID: "MINE", EstimatedRevenue: 125, FetchedAt: time.Now().UTC()},
	}

	if err := ExportCSV(path, rows); err != nil {
		t.Fatalf("ExportCSV() error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading CSV: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	// Header + 3 data rows
	if len(lines) != 4 {
		t.Errorf("CSV has %d lines, want 4 (header + 3 rows)", len(lines))
	}
}
