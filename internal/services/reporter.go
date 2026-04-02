package services

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/user/flowbot/internal/ai"
	"github.com/user/flowbot/internal/models"
)

// Reporter generates Markdown equity-research reports.
type Reporter struct {
	DB       *sql.DB
	AIClient *ai.Client
}

// NewReporter creates a Reporter.
func NewReporter(db *sql.DB, client *ai.Client) *Reporter {
	return &Reporter{DB: db, AIClient: client}
}

// GenerateReport builds a Markdown report, saves it to the database, and
// returns the Report object.
func (r *Reporter) GenerateReport(ticker string, reportType string) (*models.Report, error) {
	data, err := models.GetMarketData(r.DB, ticker)
	if err != nil {
		return nil, fmt.Errorf("loading market data: %w", err)
	}

	var content string
	switch reportType {
	case "daily_summary":
		content = r.dailySummary(ticker, data)
	case "stock_analysis":
		content = r.stockAnalysis(ticker, data)
	case "portfolio_review":
		content = r.portfolioReview(ticker, data)
	default:
		content = r.stockAnalysis(ticker, data)
	}

	title := fmt.Sprintf("%s — %s (%s)", strings.Title(strings.ReplaceAll(reportType, "_", " ")), ticker, time.Now().Format("2006-01-02"))

	report := &models.Report{
		Title:      title,
		ReportType: reportType,
		Content:    content,
		Tickers:    ticker,
	}

	id, err := models.CreateReport(r.DB, report)
	if err != nil {
		return nil, fmt.Errorf("saving report: %w", err)
	}
	report.ID = id

	return report, nil
}

func (r *Reporter) dailySummary(ticker string, data []models.MarketData) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("# Daily Market Summary — %s\n\n", time.Now().Format("2006-01-02")))

	b.WriteString("## Market Summary\n\n")
	if len(data) == 0 {
		b.WriteString("No data available. Run `flowbot fetch` to pull market data.\n\n")
		return b.String()
	}

	stats := ComputeStats(data)
	latest := data[len(data)-1]

	b.WriteString(fmt.Sprintf("**%s** closed at **$%.2f** on %s.\n\n", ticker, latest.ClosePrice, latest.Date))

	b.WriteString("## Price Action\n\n")
	b.WriteString(fmt.Sprintf("| Metric | Value |\n|--------|-------|\n"))
	b.WriteString(fmt.Sprintf("| Open | $%.2f |\n", latest.OpenPrice))
	b.WriteString(fmt.Sprintf("| High | $%.2f |\n", latest.HighPrice))
	b.WriteString(fmt.Sprintf("| Low | $%.2f |\n", latest.LowPrice))
	b.WriteString(fmt.Sprintf("| Close | $%.2f |\n", latest.ClosePrice))
	b.WriteString(fmt.Sprintf("| Volume | %d |\n\n", latest.Volume))

	b.WriteString("## Analysis\n\n")
	trend := "flat"
	if stats.PriceChange > 1 {
		trend = "an uptrend"
	} else if stats.PriceChange < -1 {
		trend = "a downtrend"
	}
	b.WriteString(fmt.Sprintf("Over the past %d trading days, %s is in %s with a return of %.2f%% and daily volatility of %.2f%%.\n\n",
		stats.Days, ticker, trend, stats.PriceChange, stats.Volatility))

	b.WriteString("## Recommendation\n\n")
	if stats.PriceChange > 2 {
		b.WriteString("Consider taking partial profits near resistance levels.\n")
	} else if stats.PriceChange < -2 {
		b.WriteString("Watch for support levels before adding to positions.\n")
	} else {
		b.WriteString("Hold current positions; no strong directional signal.\n")
	}

	return b.String()
}

func (r *Reporter) stockAnalysis(ticker string, data []models.MarketData) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("# Stock Analysis: %s\n\n", ticker))

	if len(data) == 0 {
		b.WriteString("No data available. Run `flowbot fetch` to pull market data.\n")
		return b.String()
	}

	stats := ComputeStats(data)

	b.WriteString("## Market Summary\n\n")
	b.WriteString(fmt.Sprintf("Analysis based on %d trading days of data.\n\n", stats.Days))

	b.WriteString("## Price Action\n\n")
	b.WriteString(fmt.Sprintf("- Average Close: $%.2f\n", stats.AvgClose))
	b.WriteString(fmt.Sprintf("- Price Range: $%.2f — $%.2f\n", stats.MinClose, stats.MaxClose))
	b.WriteString(fmt.Sprintf("- Period Return: %.2f%%\n", stats.PriceChange))
	b.WriteString(fmt.Sprintf("- Daily Volatility: %.2f%%\n", stats.Volatility))
	b.WriteString(fmt.Sprintf("- Average Volume: %.0f\n\n", stats.AvgVolume))

	b.WriteString("## Analysis\n\n")
	prompt := buildAnalysisPrompt(stats, "technical")
	analysis, err := r.AIClient.Analyze(prompt)
	if err != nil {
		b.WriteString("AI analysis unavailable.\n\n")
	} else {
		b.WriteString(analysis)
		b.WriteString("\n\n")
	}

	b.WriteString("## Recommendation\n\n")
	if stats.PriceChange > 3 {
		b.WriteString(fmt.Sprintf("Strong uptrend — consider trailing stop at $%.2f.\n", stats.MinClose*1.02))
	} else if stats.PriceChange < -3 {
		b.WriteString(fmt.Sprintf("Downtrend — watch for support at $%.2f before buying.\n", stats.MinClose))
	} else {
		b.WriteString("Range-bound trading — accumulate on dips near support.\n")
	}

	return b.String()
}

func (r *Reporter) portfolioReview(ticker string, data []models.MarketData) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("# Portfolio Review — %s\n\n", time.Now().Format("2006-01-02")))

	b.WriteString("## Market Summary\n\n")
	b.WriteString("This report reviews the current portfolio positions and recent performance.\n\n")

	if len(data) == 0 {
		b.WriteString("No market data available. Run `flowbot fetch` to populate data.\n\n")
		return b.String()
	}

	stats := ComputeStats(data)

	b.WriteString("## Price Action\n\n")
	b.WriteString(fmt.Sprintf("### %s\n", ticker))
	b.WriteString(fmt.Sprintf("- Current Price: $%.2f\n", data[len(data)-1].ClosePrice))
	b.WriteString(fmt.Sprintf("- Period Return: %.2f%%\n", stats.PriceChange))
	b.WriteString(fmt.Sprintf("- Volatility: %.2f%%\n\n", stats.Volatility))

	b.WriteString("## Analysis\n\n")
	b.WriteString(fmt.Sprintf("Portfolio concentration in %s. ", ticker))
	if stats.PriceChange > 0 {
		b.WriteString("Position is performing well.\n\n")
	} else {
		b.WriteString("Position is under water — review thesis.\n\n")
	}

	b.WriteString("## Recommendation\n\n")
	b.WriteString("Diversify across sectors to reduce single-name risk.\n")

	return b.String()
}
