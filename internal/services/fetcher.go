package services

import (
	"database/sql"
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/user/flowbot/internal/models"
)

// Fetcher generates and stores mock market data.
type Fetcher struct {
	DB *sql.DB
}

// NewFetcher creates a Fetcher backed by the given database.
func NewFetcher(db *sql.DB) *Fetcher {
	return &Fetcher{DB: db}
}

// basePrices maps well-known tickers to a representative price.
var basePrices = map[string]float64{
	"AAPL":  178.0,
	"MSFT":  425.0,
	"GOOGL": 175.0,
	"AMZN":  185.0,
	"TSLA":  245.0,
	"META":  510.0,
	"NVDA":  880.0,
}

// FetchData generates realistic OHLCV data for the given ticker and number of
// trading days, stores it in the database, and returns the records.
func (f *Fetcher) FetchData(ticker string, days int) ([]models.MarketData, error) {
	if days <= 0 {
		days = 10
	}

	base, ok := basePrices[ticker]
	if !ok {
		base = 100.0 // default for unknown tickers
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	records := make([]models.MarketData, 0, days)
	price := base

	// Walk backwards from today, collecting weekdays only, to find a start date
	// that gives us exactly `days` trading days.
	now := time.Now()
	d := now.AddDate(0, 0, -days*2) // generous buffer for weekends
	// Advance to the first weekday.
	for d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
		d = d.AddDate(0, 0, 1)
	}

	generated := 0
	for generated < days {
		// Skip weekends.
		for d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
			d = d.AddDate(0, 0, 1)
		}

		dailyReturn := rng.NormFloat64() * 0.015 // std dev ~1.5 %
		openPrice := price
		closePrice := price * (1 + dailyReturn)
		highPrice := math.Max(openPrice, closePrice) * (1 + rng.Float64()*0.008)
		lowPrice := math.Min(openPrice, closePrice) * (1 - rng.Float64()*0.008)
		volume := int64(40_000_000 + rng.Intn(30_000_000))

		md := models.MarketData{
			Ticker:     ticker,
			Date:       d.Format("2006-01-02"),
			OpenPrice:  round2(openPrice),
			HighPrice:  round2(highPrice),
			LowPrice:   round2(lowPrice),
			ClosePrice: round2(closePrice),
			Volume:     volume,
		}

		if _, err := models.InsertMarketData(f.DB, &md); err != nil {
			return nil, fmt.Errorf("storing data for %s: %w", ticker, err)
		}

		records = append(records, md)
		price = closePrice // carry forward
		generated++
		d = d.AddDate(0, 0, 1) // next calendar day
	}

	return records, nil
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
