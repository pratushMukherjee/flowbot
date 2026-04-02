package models

import (
	"database/sql"
	"fmt"
)

// MarketData represents a single OHLCV record for a ticker on a given date.
type MarketData struct {
	ID         int64
	Ticker     string
	Date       string
	OpenPrice  float64
	HighPrice  float64
	LowPrice   float64
	ClosePrice float64
	Volume     int64
	FetchedAt  string
}

// InsertMarketData inserts a single OHLCV record. It uses INSERT OR IGNORE
// so duplicate (ticker, date) pairs are silently skipped.
func InsertMarketData(db *sql.DB, md *MarketData) (int64, error) {
	res, err := db.Exec(
		`INSERT OR IGNORE INTO market_data (ticker, date, open_price, high_price, low_price, close_price, volume)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		md.Ticker, md.Date, md.OpenPrice, md.HighPrice, md.LowPrice, md.ClosePrice, md.Volume,
	)
	if err != nil {
		return 0, fmt.Errorf("inserting market data: %w", err)
	}
	return res.LastInsertId()
}

// InsertMarketDataStrict inserts a single OHLCV record. It returns an error
// if a duplicate (ticker, date) pair exists.
func InsertMarketDataStrict(db *sql.DB, md *MarketData) (int64, error) {
	res, err := db.Exec(
		`INSERT INTO market_data (ticker, date, open_price, high_price, low_price, close_price, volume)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		md.Ticker, md.Date, md.OpenPrice, md.HighPrice, md.LowPrice, md.ClosePrice, md.Volume,
	)
	if err != nil {
		return 0, fmt.Errorf("inserting market data (strict): %w", err)
	}
	return res.LastInsertId()
}

// GetMarketData returns all records for a ticker ordered by date.
func GetMarketData(db *sql.DB, ticker string) ([]MarketData, error) {
	rows, err := db.Query(
		`SELECT id, ticker, date, open_price, high_price, low_price, close_price, volume, fetched_at
		 FROM market_data WHERE ticker = ? ORDER BY date ASC`, ticker,
	)
	if err != nil {
		return nil, fmt.Errorf("querying market data: %w", err)
	}
	defer rows.Close()

	var data []MarketData
	for rows.Next() {
		var md MarketData
		if err := rows.Scan(&md.ID, &md.Ticker, &md.Date, &md.OpenPrice, &md.HighPrice, &md.LowPrice, &md.ClosePrice, &md.Volume, &md.FetchedAt); err != nil {
			return nil, fmt.Errorf("scanning market data: %w", err)
		}
		data = append(data, md)
	}
	return data, rows.Err()
}

// GetLatestMarketData returns the most recent N records for a ticker.
func GetLatestMarketData(db *sql.DB, ticker string, limit int) ([]MarketData, error) {
	rows, err := db.Query(
		`SELECT id, ticker, date, open_price, high_price, low_price, close_price, volume, fetched_at
		 FROM market_data WHERE ticker = ? ORDER BY date DESC LIMIT ?`, ticker, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("querying latest market data: %w", err)
	}
	defer rows.Close()

	var data []MarketData
	for rows.Next() {
		var md MarketData
		if err := rows.Scan(&md.ID, &md.Ticker, &md.Date, &md.OpenPrice, &md.HighPrice, &md.LowPrice, &md.ClosePrice, &md.Volume, &md.FetchedAt); err != nil {
			return nil, fmt.Errorf("scanning market data: %w", err)
		}
		data = append(data, md)
	}
	return data, rows.Err()
}
