package services

import (
	"database/sql"
	"fmt"
	"math"
	"strings"

	"github.com/user/flowbot/internal/ai"
	"github.com/user/flowbot/internal/models"
)

// Analyzer runs AI-assisted equity analysis.
type Analyzer struct {
	DB       *sql.DB
	AIClient *ai.Client
}

// NewAnalyzer creates an Analyzer.
func NewAnalyzer(db *sql.DB, client *ai.Client) *Analyzer {
	return &Analyzer{DB: db, AIClient: client}
}

// StockStats holds basic statistical summaries computed from market data.
type StockStats struct {
	Ticker       string
	Days         int
	AvgClose     float64
	MinClose     float64
	MaxClose     float64
	PriceChange  float64 // percent change first to last
	AvgVolume    float64
	Volatility   float64 // std dev of daily returns
}

// ComputeStats calculates basic statistics from a slice of MarketData.
func ComputeStats(data []models.MarketData) StockStats {
	if len(data) == 0 {
		return StockStats{}
	}

	stats := StockStats{
		Ticker:   data[0].Ticker,
		Days:     len(data),
		MinClose: data[0].ClosePrice,
		MaxClose: data[0].ClosePrice,
	}

	var sumClose, sumVol float64
	returns := make([]float64, 0, len(data)-1)

	for i, d := range data {
		sumClose += d.ClosePrice
		sumVol += float64(d.Volume)
		if d.ClosePrice < stats.MinClose {
			stats.MinClose = d.ClosePrice
		}
		if d.ClosePrice > stats.MaxClose {
			stats.MaxClose = d.ClosePrice
		}
		if i > 0 {
			ret := (d.ClosePrice - data[i-1].ClosePrice) / data[i-1].ClosePrice
			returns = append(returns, ret)
		}
	}

	n := float64(len(data))
	stats.AvgClose = round2(sumClose / n)
	stats.AvgVolume = math.Round(sumVol / n)
	stats.PriceChange = round2((data[len(data)-1].ClosePrice - data[0].ClosePrice) / data[0].ClosePrice * 100)

	// Volatility = std dev of daily returns.
	if len(returns) > 0 {
		var mean float64
		for _, r := range returns {
			mean += r
		}
		mean /= float64(len(returns))
		var variance float64
		for _, r := range returns {
			variance += (r - mean) * (r - mean)
		}
		variance /= float64(len(returns))
		stats.Volatility = round2(math.Sqrt(variance) * 100) // as percent
	}

	return stats
}

// AnalyzeStock runs an analysis of the requested type and stores the result.
func (a *Analyzer) AnalyzeStock(ticker string, analysisType string) (string, error) {
	data, err := models.GetMarketData(a.DB, ticker)
	if err != nil {
		return "", fmt.Errorf("fetching data for %s: %w", ticker, err)
	}
	if len(data) == 0 {
		return "", fmt.Errorf("no market data for %s — run 'flowbot fetch --ticker %s' first", ticker, ticker)
	}

	stats := ComputeStats(data)

	prompt := buildAnalysisPrompt(stats, analysisType)
	result, err := a.AIClient.Analyze(prompt)
	if err != nil {
		return "", fmt.Errorf("AI analysis failed: %w", err)
	}

	// Record as a task.
	taskName := fmt.Sprintf("Analyze %s (%s)", ticker, analysisType)
	taskCmd := fmt.Sprintf("analyze --ticker %s --type %s", ticker, analysisType)
	taskID, err := models.CreateTask(a.DB, taskName, taskCmd)
	if err != nil {
		return "", fmt.Errorf("creating task: %w", err)
	}
	if err := models.UpdateTaskStatus(a.DB, taskID, "completed", result); err != nil {
		return "", fmt.Errorf("updating task: %w", err)
	}

	return result, nil
}

func buildAnalysisPrompt(s StockStats, analysisType string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Perform a %s analysis for %s.\n\n", analysisType, s.Ticker)
	fmt.Fprintf(&b, "Data summary (%d trading days):\n", s.Days)
	fmt.Fprintf(&b, "- Average close: $%.2f\n", s.AvgClose)
	fmt.Fprintf(&b, "- Price range: $%.2f - $%.2f\n", s.MinClose, s.MaxClose)
	fmt.Fprintf(&b, "- Period return: %.2f%%\n", s.PriceChange)
	fmt.Fprintf(&b, "- Average volume: %.0f\n", s.AvgVolume)
	fmt.Fprintf(&b, "- Daily volatility: %.2f%%\n", s.Volatility)

	trend := "flat"
	if s.PriceChange > 1 {
		trend = "upward"
	} else if s.PriceChange < -1 {
		trend = "downward"
	}
	fmt.Fprintf(&b, "- Trend: %s\n", trend)

	return b.String()
}
