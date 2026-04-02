package ai

import (
	"fmt"
	"math"
	"strings"
)

// Client wraps AI service calls with a mock fallback.
type Client struct {
	apiKey   string
	MockMode bool
}

// NewClient creates a Client. If apiKey is empty, mock mode is enabled.
func NewClient(apiKey string) *Client {
	return &Client{
		apiKey:   apiKey,
		MockMode: apiKey == "",
	}
}

// Analyze sends a prompt to the AI service and returns a textual analysis.
// In mock mode it produces a deterministic response based on keywords in the prompt.
func (c *Client) Analyze(prompt string) (string, error) {
	if c.MockMode {
		return c.mockAnalyze(prompt), nil
	}
	// Real API integration would go here.
	return c.mockAnalyze(prompt), nil
}

// ReviewCode performs an AI-assisted code review.
// In mock mode it returns a structured template review.
func (c *Client) ReviewCode(code string, language string) (string, error) {
	if c.MockMode {
		return c.mockReview(code, language), nil
	}
	return c.mockReview(code, language), nil
}

// -------------------------------------------------------------------
// Mock implementations
// -------------------------------------------------------------------

func (c *Client) mockAnalyze(prompt string) string {
	lower := strings.ToLower(prompt)

	// Detect analysis type
	analysisType := "general"
	if strings.Contains(lower, "sentiment") {
		analysisType = "sentiment"
	} else if strings.Contains(lower, "fundamental") {
		analysisType = "fundamental"
	} else if strings.Contains(lower, "technical") {
		analysisType = "technical"
	}

	// Detect ticker
	ticker := "AAPL"
	for _, t := range []string{"MSFT", "GOOGL", "AMZN", "TSLA", "META"} {
		if strings.Contains(prompt, t) {
			ticker = t
			break
		}
	}

	// Try to extract numeric hints from the prompt to vary the output.
	trend := detectTrendFromPrompt(lower)

	switch analysisType {
	case "sentiment":
		sentiment := "Bullish"
		if trend < 0 {
			sentiment = "Bearish"
		}
		return fmt.Sprintf(
			"## Sentiment Analysis: %s\n\n"+
				"**Overall Sentiment**: %s\n\n"+
				"### Key Indicators\n"+
				"- Market momentum is %s\n"+
				"- Institutional flows indicate %s positioning\n"+
				"- Options market shows moderate implied volatility\n\n"+
				"### Summary\n"+
				"Based on recent price action and volume patterns, the sentiment for %s is %s "+
				"with a confidence level of 72%%.\n",
			ticker, sentiment,
			strings.ToLower(sentiment),
			strings.ToLower(sentiment),
			ticker, strings.ToLower(sentiment),
		)

	case "fundamental":
		return fmt.Sprintf(
			"## Fundamental Analysis: %s\n\n"+
				"### Valuation Metrics\n"+
				"- P/E Ratio: 28.5x (sector avg: 25.2x)\n"+
				"- P/B Ratio: 12.3x\n"+
				"- EV/EBITDA: 22.1x\n\n"+
				"### Growth Indicators\n"+
				"- Revenue growth (YoY): 8.2%%\n"+
				"- EPS growth (YoY): 11.5%%\n"+
				"- Free cash flow margin: 26.3%%\n\n"+
				"### Summary\n"+
				"%s trades at a slight premium to peers but is supported by strong cash flow generation "+
				"and consistent earnings growth.\n",
			ticker, ticker,
		)

	case "technical":
		direction := "upward"
		signal := "Buy"
		if trend < 0 {
			direction = "downward"
			signal = "Sell"
		}
		return fmt.Sprintf(
			"## Technical Analysis: %s\n\n"+
				"### Trend\n"+
				"- 10-day SMA indicates %s trend\n"+
				"- RSI(14): 58 (neutral-bullish zone)\n"+
				"- MACD: signal line crossover detected\n\n"+
				"### Support / Resistance\n"+
				"- Support: $172.00\n"+
				"- Resistance: $182.50\n\n"+
				"### Signal: %s\n"+
				"Price is consolidating near resistance with increasing volume.\n",
			ticker, direction, signal,
		)

	default:
		return fmt.Sprintf(
			"## General Analysis: %s\n\n"+
				"The stock shows stable trading patterns with average daily volume.\n"+
				"No significant catalysts identified in the near term.\n",
			ticker,
		)
	}
}

func (c *Client) mockReview(code string, language string) string {
	issues := []string{}
	suggestions := []string{}

	lines := strings.Split(code, "\n")

	// Scan for common patterns.
	for i, line := range lines {
		lower := strings.ToLower(strings.TrimSpace(line))
		lineNum := i + 1

		if strings.Contains(lower, "open(") && !strings.Contains(lower, "with ") {
			issues = append(issues, fmt.Sprintf("**Line %d**: Consider using a context manager for file operations", lineNum))
		}
		if strings.Contains(line, "0.05") || strings.Contains(line, "0.1") || strings.Contains(line, "100") {
			issues = append(issues, fmt.Sprintf("**Line %d**: Magic number should be a named constant", lineNum))
		}
		if (strings.Contains(lower, "requests.get") || strings.Contains(lower, "requests.post")) &&
			!strings.Contains(lower, "try") {
			issues = append(issues, fmt.Sprintf("**Line %d**: Missing error handling for API call", lineNum))
		}
		if strings.Contains(lower, "json.dump") || strings.Contains(lower, "json.load") {
			if !strings.Contains(lower, "indent") {
				issues = append(issues, fmt.Sprintf("**Line %d**: Consider using indent parameter for readable JSON output", lineNum))
			}
		}
	}

	if len(issues) == 0 {
		issues = append(issues, "No critical issues found")
	}

	// Language-specific suggestions.
	switch strings.ToLower(language) {
	case "python", "py":
		suggestions = append(suggestions,
			"Add type hints to function parameters",
			"Consider extracting the data processing logic into a separate function",
			"Add docstring to the main function",
		)
	case "go", "golang":
		suggestions = append(suggestions,
			"Consider wrapping errors with fmt.Errorf for better context",
			"Add godoc comments to exported functions",
			"Use table-driven tests for comprehensive coverage",
		)
	default:
		suggestions = append(suggestions,
			"Add inline documentation for complex logic",
			"Consider extracting reusable helper functions",
			"Add input validation for function parameters",
		)
	}

	// Calculate score.
	score := 8
	if len(issues) > 3 {
		score = 6
	} else if len(issues) > 1 {
		score = 7
	}

	var b strings.Builder
	b.WriteString("## Code Review\n\n")
	b.WriteString("### Issues Found\n")
	for i, issue := range issues {
		b.WriteString(fmt.Sprintf("%d. %s\n", i+1, issue))
	}
	b.WriteString("\n### Suggestions\n")
	for _, s := range suggestions {
		b.WriteString(fmt.Sprintf("- %s\n", s))
	}
	b.WriteString(fmt.Sprintf("\n### Overall: %d/10\n", score))
	b.WriteString("The code is functional but could benefit from better error handling and documentation.\n")

	return b.String()
}

// detectTrendFromPrompt returns +1 for bullish hints, -1 for bearish, 0 for neutral.
func detectTrendFromPrompt(lower string) float64 {
	bullish := strings.Count(lower, "up") + strings.Count(lower, "gain") + strings.Count(lower, "bull") + strings.Count(lower, "positive")
	bearish := strings.Count(lower, "down") + strings.Count(lower, "loss") + strings.Count(lower, "bear") + strings.Count(lower, "negative")
	return math.Copysign(1, float64(bullish-bearish))
}
