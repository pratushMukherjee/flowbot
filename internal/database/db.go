package database

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// Open opens or creates a SQLite database at the given path and runs migrations.
func Open(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	// Enable WAL mode for better concurrent read performance.
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		db.Close()
		return nil, fmt.Errorf("setting WAL mode: %w", err)
	}

	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("running migrations: %w", err)
	}

	return db, nil
}

// migrate creates all tables if they do not exist.
func migrate(db *sql.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			command TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'pending',
			result TEXT,
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			completed_at TEXT
		)`,
		`CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status)`,

		`CREATE TABLE IF NOT EXISTS market_data (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			ticker TEXT NOT NULL,
			date TEXT NOT NULL,
			open_price REAL NOT NULL,
			high_price REAL NOT NULL,
			low_price REAL NOT NULL,
			close_price REAL NOT NULL,
			volume INTEGER NOT NULL,
			fetched_at TEXT NOT NULL DEFAULT (datetime('now')),
			UNIQUE(ticker, date)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_market_data_ticker ON market_data(ticker)`,

		`CREATE TABLE IF NOT EXISTS reports (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			report_type TEXT NOT NULL,
			content TEXT NOT NULL,
			tickers TEXT,
			created_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`,

		`CREATE TABLE IF NOT EXISTS schedules (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			command TEXT NOT NULL,
			cron_expr TEXT NOT NULL,
			is_active INTEGER NOT NULL DEFAULT 1,
			last_run TEXT,
			next_run TEXT,
			created_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`,
	}

	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("executing %q: %w", stmt[:40], err)
		}
	}

	return nil
}

// Seed inserts demo data into a freshly-migrated database.
func Seed(db *sql.DB) error {
	// Seed tasks
	taskInsert := `INSERT OR IGNORE INTO tasks (name, command, status, result) VALUES (?, ?, ?, ?)`
	tasks := []struct {
		name, command, status, result string
	}{
		{"Fetch AAPL data", "fetch --ticker AAPL --days 10", "completed", "Fetched 10 records for AAPL"},
		{"Analyze MSFT sentiment", "analyze --ticker MSFT --type sentiment", "completed", "Bullish sentiment detected"},
		{"Generate daily report", "report --type daily_summary", "pending", ""},
	}
	for _, t := range tasks {
		if _, err := db.Exec(taskInsert, t.name, t.command, t.status, t.result); err != nil {
			return fmt.Errorf("seeding task: %w", err)
		}
	}

	// Seed schedules
	schedInsert := `INSERT OR IGNORE INTO schedules (name, command, cron_expr) VALUES (?, ?, ?)`
	schedules := []struct{ name, command, cron string }{
		{"daily-fetch", "fetch --ticker AAPL --days 1", "0 9 * * 1-5"},
		{"weekly-report", "report --type portfolio_review", "0 17 * * 5"},
	}
	for _, s := range schedules {
		if _, err := db.Exec(schedInsert, s.name, s.command, s.cron); err != nil {
			return fmt.Errorf("seeding schedule: %w", err)
		}
	}

	// Seed reports
	reportInsert := `INSERT OR IGNORE INTO reports (title, report_type, content, tickers) VALUES (?, ?, ?, ?)`
	reports := []struct{ title, rtype, content, tickers string }{
		{
			"Daily Market Summary — 2026-04-01",
			"daily_summary",
			"## Market Summary\n\nMarkets closed mixed today.\n\n## Price Action\n\nAAPL closed at $178.25, up 0.8%.\nMSFT closed at $425.10, down 0.3%.\n\n## Analysis\n\nTech sector showed resilience.\n\n## Recommendation\n\nHold current positions.",
			"AAPL,MSFT",
		},
		{
			"AAPL Stock Analysis",
			"stock_analysis",
			"## Stock Analysis: AAPL\n\n### Price Trend\n\n10-day uptrend with moderate volume.\n\n### Key Metrics\n\n- Avg Close: $176.50\n- Volatility: 1.4%\n- Avg Volume: 52M\n\n### Recommendation\n\nBuy on pullback to $174 support.",
			"AAPL",
		},
	}
	for _, r := range reports {
		if _, err := db.Exec(reportInsert, r.title, r.rtype, r.content, r.tickers); err != nil {
			return fmt.Errorf("seeding report: %w", err)
		}
	}

	return nil
}
