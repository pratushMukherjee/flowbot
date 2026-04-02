package ai

import (
	"strings"
	"testing"
)

func TestMockModeEnabled(t *testing.T) {
	c := NewClient("")
	if !c.MockMode {
		t.Fatal("expected mock mode when API key is empty")
	}

	c2 := NewClient("sk-test-key")
	if c2.MockMode {
		t.Fatal("expected real mode when API key is provided")
	}
}

func TestMockAnalysis(t *testing.T) {
	c := NewClient("")

	result, err := c.Analyze("Perform a sentiment analysis for AAPL")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == "" {
		t.Fatal("expected non-empty analysis result")
	}
	if !strings.Contains(result, "AAPL") {
		t.Errorf("expected result to mention AAPL, got: %s", result[:80])
	}
	if !strings.Contains(result, "Sentiment") {
		t.Errorf("expected result to contain Sentiment header")
	}
}

func TestMockAnalysisFundamental(t *testing.T) {
	c := NewClient("")

	result, err := c.Analyze("Perform a fundamental analysis for MSFT")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "MSFT") {
		t.Errorf("expected result to mention MSFT")
	}
	if !strings.Contains(result, "Fundamental") {
		t.Errorf("expected result to contain Fundamental header")
	}
}

func TestMockCodeReview(t *testing.T) {
	code := `import requests

def fetch(url):
    response = requests.get(url)
    data = response.json()
    if data["value"] > 0.05:
        return data
    return None
`
	c := NewClient("")

	review, err := c.ReviewCode(code, "python")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	required := []string{
		"## Code Review",
		"### Issues Found",
		"### Suggestions",
		"### Overall:",
	}
	for _, r := range required {
		if !strings.Contains(review, r) {
			t.Errorf("review missing section %q", r)
		}
	}

	if !strings.Contains(review, "type hints") {
		t.Errorf("expected Python-specific suggestion about type hints")
	}
}
