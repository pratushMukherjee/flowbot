package models_test

import (
	"strings"
	"testing"

	"github.com/user/flowbot/internal/models"
	"github.com/user/flowbot/internal/testutil"
)

func TestCreateTask(t *testing.T) {
	db, cleanup := testutil.TempDB(t)
	defer cleanup()

	id, err := models.CreateTask(db, "Test task", "fetch --ticker AAPL")
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	if id <= 0 {
		t.Fatalf("expected positive ID, got %d", id)
	}

	task, err := models.GetTask(db, id)
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}
	if task.Name != "Test task" {
		t.Errorf("expected name 'Test task', got %q", task.Name)
	}
	if task.Status != "pending" {
		t.Errorf("expected status 'pending', got %q", task.Status)
	}
}

func TestUpdateTaskStatus(t *testing.T) {
	db, cleanup := testutil.TempDB(t)
	defer cleanup()

	id, _ := models.CreateTask(db, "Status test", "analyze --ticker MSFT")
	err := models.UpdateTaskStatus(db, id, "completed", "Analysis done")
	if err != nil {
		t.Fatalf("UpdateTaskStatus: %v", err)
	}

	task, _ := models.GetTask(db, id)
	if task.Status != "completed" {
		t.Errorf("expected status 'completed', got %q", task.Status)
	}
	if task.Result != "Analysis done" {
		t.Errorf("expected result 'Analysis done', got %q", task.Result)
	}
}

func TestCreateMarketData(t *testing.T) {
	db, cleanup := testutil.TempDB(t)
	defer cleanup()

	md := &models.MarketData{
		Ticker:     "AAPL",
		Date:       "2026-04-01",
		OpenPrice:  178.00,
		HighPrice:  180.50,
		LowPrice:   177.20,
		ClosePrice: 179.80,
		Volume:     50000000,
	}

	id, err := models.InsertMarketData(db, md)
	if err != nil {
		t.Fatalf("InsertMarketData: %v", err)
	}
	if id <= 0 {
		t.Fatalf("expected positive ID, got %d", id)
	}

	data, err := models.GetMarketData(db, "AAPL")
	if err != nil {
		t.Fatalf("GetMarketData: %v", err)
	}
	if len(data) != 1 {
		t.Fatalf("expected 1 record, got %d", len(data))
	}
	if data[0].ClosePrice != 179.80 {
		t.Errorf("expected close 179.80, got %.2f", data[0].ClosePrice)
	}
}

func TestMarketDataUniqueConstraint(t *testing.T) {
	db, cleanup := testutil.TempDB(t)
	defer cleanup()

	md := &models.MarketData{
		Ticker:     "AAPL",
		Date:       "2026-04-01",
		OpenPrice:  178.00,
		HighPrice:  180.50,
		LowPrice:   177.20,
		ClosePrice: 179.80,
		Volume:     50000000,
	}

	_, err := models.InsertMarketDataStrict(db, md)
	if err != nil {
		t.Fatalf("first insert failed: %v", err)
	}

	_, err = models.InsertMarketDataStrict(db, md)
	if err == nil {
		t.Fatal("expected error on duplicate insert, got nil")
	}
	if !strings.Contains(err.Error(), "UNIQUE") {
		t.Errorf("expected UNIQUE constraint error, got: %v", err)
	}
}
