package cmd_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/user/flowbot/internal/ai"
	"github.com/user/flowbot/internal/models"
	"github.com/user/flowbot/internal/services"
	"github.com/user/flowbot/internal/testutil"
)

// These tests exercise the service layer directly with a temp DB to avoid
// Cobra output-capture complexity while still validating full integration.

func TestFetchCommand(t *testing.T) {
	db, cleanup := testutil.TempDB(t)
	defer cleanup()

	fetcher := services.NewFetcher(db)
	records, err := fetcher.FetchData("AAPL", 10)
	if err != nil {
		t.Fatalf("FetchData: %v", err)
	}
	if len(records) != 10 {
		t.Fatalf("expected 10 records, got %d", len(records))
	}

	// Verify stored.
	stored, err := models.GetMarketData(db, "AAPL")
	if err != nil {
		t.Fatalf("GetMarketData: %v", err)
	}
	if len(stored) != 10 {
		t.Errorf("expected 10 stored records, got %d", len(stored))
	}
}

func TestAnalyzeCommand(t *testing.T) {
	db, cleanup := testutil.TempDB(t)
	defer cleanup()

	// Need data first.
	fetcher := services.NewFetcher(db)
	if _, err := fetcher.FetchData("AAPL", 5); err != nil {
		t.Fatalf("FetchData: %v", err)
	}

	client := ai.NewClient("")
	analyzer := services.NewAnalyzer(db, client)

	result, err := analyzer.AnalyzeStock("AAPL", "sentiment")
	if err != nil {
		t.Fatalf("AnalyzeStock: %v", err)
	}
	if result == "" {
		t.Fatal("expected non-empty analysis")
	}
	if !strings.Contains(result, "AAPL") {
		t.Errorf("expected analysis to mention AAPL")
	}
}

func TestReportCommand(t *testing.T) {
	db, cleanup := testutil.TempDB(t)
	defer cleanup()

	fetcher := services.NewFetcher(db)
	if _, err := fetcher.FetchData("MSFT", 5); err != nil {
		t.Fatalf("FetchData: %v", err)
	}

	client := ai.NewClient("")
	reporter := services.NewReporter(db, client)

	report, err := reporter.GenerateReport("MSFT", "daily_summary")
	if err != nil {
		t.Fatalf("GenerateReport: %v", err)
	}

	// Optionally save to file.
	outFile := filepath.Join(t.TempDir(), "report.md")
	if err := os.WriteFile(outFile, []byte(report.Content), 0644); err != nil {
		t.Fatalf("writing file: %v", err)
	}

	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("reading file: %v", err)
	}
	if !strings.Contains(string(data), "## Market Summary") {
		t.Error("saved report missing Market Summary section")
	}
}

func TestScheduleList(t *testing.T) {
	db, cleanup := testutil.TempDBSeeded(t)
	defer cleanup()

	sched := services.NewScheduler(db)
	list, err := sched.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) < 2 {
		t.Errorf("expected at least 2 seeded schedules, got %d", len(list))
	}
}

func TestScheduleAddAndRemove(t *testing.T) {
	db, cleanup := testutil.TempDB(t)
	defer cleanup()

	sched := services.NewScheduler(db)
	if err := sched.Add("daily-fetch", "fetch --ticker TSLA --days 1", "0 9 * * *"); err != nil {
		t.Fatalf("Add: %v", err)
	}

	list, _ := sched.List()
	if len(list) != 1 {
		t.Fatalf("expected 1 schedule, got %d", len(list))
	}

	if err := sched.Remove("daily-fetch"); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	list, _ = sched.List()
	if len(list) != 0 {
		t.Errorf("expected 0 schedules, got %d", len(list))
	}
}

func TestReviewCommand(t *testing.T) {
	client := ai.NewClient("")

	code := `import requests

def fetch(url):
    response = requests.get(url)
    data = response.json()
    if data["value"] > 0.05:
        return data
    return None
`
	review, err := client.ReviewCode(code, "python")
	if err != nil {
		t.Fatalf("ReviewCode: %v", err)
	}
	if !strings.Contains(review, "## Code Review") {
		t.Error("review missing header")
	}
	if !strings.Contains(review, "### Issues Found") {
		t.Error("review missing issues section")
	}
}
