# FlowBot

**Research Workflow Automation CLI** for equity research teams.

```
                          +-------------------+
                          |     FlowBot CLI   |
                          +--------+----------+
                                   |
          +----------+------+------+------+-----------+
          |          |      |      |      |           |
       fetch    analyze  report  schedule  review
          |          |      |      |      |           |
          +-----+----+------+------+------+-----------+
                |                          |
          +-----v------+           +------v-------+
          |   SQLite    |           |  AI Service  |
          |  (pure Go)  |           | (mock/live)  |
          +-------------+           +--------------+
```

## Installation

```bash
git clone https://github.com/user/flowbot.git
cd flowbot
go build -o flowbot.exe .
```

## Usage

### Fetch market data
```bash
./flowbot.exe fetch --ticker AAPL --days 10
./flowbot.exe fetch --ticker MSFT --days 20
```

### Analyze a stock
```bash
./flowbot.exe analyze --ticker AAPL --type sentiment
./flowbot.exe analyze --ticker MSFT --type technical
./flowbot.exe analyze --ticker AAPL --type fundamental
```

### Generate reports
```bash
./flowbot.exe report --ticker AAPL --type daily_summary
./flowbot.exe report --ticker MSFT --type stock_analysis --output report.md
./flowbot.exe report --ticker AAPL --type portfolio_review
```

### Manage schedules
```bash
./flowbot.exe schedule --list
./flowbot.exe schedule --add morning-fetch --command "fetch --ticker AAPL --days 1" --cron "0 9 * * 1-5"
./flowbot.exe schedule --run morning-fetch
./flowbot.exe schedule --remove morning-fetch
```

### AI code review
```bash
./flowbot.exe review --file testdata/sample_code.py
./flowbot.exe review --file main.go --language go
```

## Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `OPENAI_API_KEY` | OpenAI API key for live AI features | (empty = mock mode) |
| `FLOWBOT_DB` | Path to SQLite database file | `./flowbot.db` |

## Mock Mode

When `OPENAI_API_KEY` is not set, FlowBot runs in **mock mode**:
- Analysis commands return realistic, deterministic responses based on price data
- Code review returns structured feedback with common suggestions
- All commands work identically — no API key required for demos

## Testing

```bash
go test ./... -v -count=1
```

All 16 tests run against temporary in-memory databases with no external dependencies.

## Tech Stack

- **Go** with Cobra CLI framework
- **SQLite** via modernc.org/sqlite (pure Go, no CGO)
- **OpenAI API** with automatic mock fallback
