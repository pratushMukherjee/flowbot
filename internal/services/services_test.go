package services_test

import (
	"strings"
	"testing"

	"github.com/user/flowbot/internal/ai"
	"github.com/user/flowbot/internal/models"
	"github.com/user/flowbot/internal/services"
	"github.com/user/flowbot/internal/testutil"
)

func TestFetcherMockData(t *testing.T) {
	db, cleanup := testutil.TempDB(t)
	defer cleanup()

	fetcher := services.NewFetcher(db)
	records, err := fetcher.FetchData("AAPL", 5)
	if err != nil {
		t.Fatalf("FetchData: %v", err)
	}

	if len(records) != 5 {
		t.Fatalf("expected 5 records, got %d", len(records))
	}

	for _, r := range records {
		if r.Ticker != "AAPL" {
			t.Errorf("expected ticker AAPL, got %q", r.Ticker)
		}
		if r.OpenPrice <= 0 || r.ClosePrice <= 0 {
			t.Errorf("prices must be positive: open=%.2f close=%.2f", r.OpenPrice, r.ClosePrice)
		}
		if r.HighPrice < r.OpenPrice || r.HighPrice < r.ClosePrice {
			t.Errorf("high (%.2f) should be >= open (%.2f) and close (%.2f)", r.HighPrice, r.OpenPrice, r.ClosePrice)
		}
		if r.LowPrice > r.OpenPrice || r.LowPrice > r.ClosePrice {
			t.Errorf("low (%.2f) should be <= open (%.2f) and close (%.2f)", r.LowPrice, r.OpenPrice, r.ClosePrice)
		}
		if r.Volume <= 0 {
			t.Errorf("volume must be positive, got %d", r.Volume)
		}
	}

	// Verify data was persisted.
	stored, err := models.GetMarketData(db, "AAPL")
	if err != nil {
		t.Fatalf("GetMarketData: %v", err)
	}
	if len(stored) != 5 {
		t.Errorf("expected 5 stored records, got %d", len(stored))
	}
}

func TestAnalyzerBasicStats(t *testing.T) {
	data := []models.MarketData{
		{Ticker: "TEST", Date: "2026-03-01", OpenPrice: 100, HighPrice: 105, LowPrice: 98, ClosePrice: 102, Volume: 1000000},
		{Ticker: "TEST", Date: "2026-03-02", OpenPrice: 102, HighPrice: 108, LowPrice: 101, ClosePrice: 106, Volume: 1200000},
		{Ticker: "TEST", Date: "2026-03-03", OpenPrice: 106, HighPrice: 110, LowPrice: 104, ClosePrice: 108, Volume: 1100000},
	}

	stats := services.ComputeStats(data)

	if stats.Ticker != "TEST" {
		t.Errorf("expected ticker TEST, got %q", stats.Ticker)
	}
	if stats.Days != 3 {
		t.Errorf("expected 3 days, got %d", stats.Days)
	}

	// Average close = (102+106+108)/3 = 105.33
	expectedAvg := 105.33
	if stats.AvgClose != expectedAvg {
		t.Errorf("expected avg close %.2f, got %.2f", expectedAvg, stats.AvgClose)
	}
	if stats.MinClose != 102 {
		t.Errorf("expected min close 102, got %.2f", stats.MinClose)
	}
	if stats.MaxClose != 108 {
		t.Errorf("expected max close 108, got %.2f", stats.MaxClose)
	}

	// Price change = (108-102)/102 * 100 = 5.88%
	if stats.PriceChange < 5.5 || stats.PriceChange > 6.5 {
		t.Errorf("expected price change ~5.88%%, got %.2f%%", stats.PriceChange)
	}

	if stats.Volatility <= 0 {
		t.Errorf("expected positive volatility, got %.2f", stats.Volatility)
	}
}

func TestReporterMarkdownFormat(t *testing.T) {
	db, cleanup := testutil.TempDB(t)
	defer cleanup()

	// Insert some data.
	fetcher := services.NewFetcher(db)
	if _, err := fetcher.FetchData("AAPL", 5); err != nil {
		t.Fatalf("FetchData: %v", err)
	}

	client := ai.NewClient("")
	reporter := services.NewReporter(db, client)

	report, err := reporter.GenerateReport("AAPL", "stock_analysis")
	if err != nil {
		t.Fatalf("GenerateReport: %v", err)
	}

	requiredSections := []string{
		"## Market Summary",
		"## Price Action",
		"## Analysis",
		"## Recommendation",
	}
	for _, section := range requiredSections {
		if !strings.Contains(report.Content, section) {
			t.Errorf("report missing section %q", section)
		}
	}

	if report.ReportType != "stock_analysis" {
		t.Errorf("expected report type stock_analysis, got %q", report.ReportType)
	}
	if report.ID <= 0 {
		t.Errorf("expected report to be saved with positive ID, got %d", report.ID)
	}
}

func TestSchedulerAddAndRemove(t *testing.T) {
	db, cleanup := testutil.TempDB(t)
	defer cleanup()

	sched := services.NewScheduler(db)

	err := sched.Add("test-sched", "fetch --ticker AAPL", "0 9 * * 1-5")
	if err != nil {
		t.Fatalf("Add: %v", err)
	}

	list, err := sched.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 schedule, got %d", len(list))
	}
	if list[0].Name != "test-sched" {
		t.Errorf("expected name 'test-sched', got %q", list[0].Name)
	}

	err = sched.Remove("test-sched")
	if err != nil {
		t.Fatalf("Remove: %v", err)
	}

	list, _ = sched.List()
	if len(list) != 0 {
		t.Errorf("expected 0 schedules after remove, got %d", len(list))
	}
}
