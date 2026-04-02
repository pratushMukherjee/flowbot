# FlowBot

## Quick Start
```
go build -o flowbot.exe .
./flowbot.exe fetch --ticker AAPL --days 10
./flowbot.exe analyze --ticker AAPL --type sentiment
```

## Testing
```
go test ./... -v
```

## Key Design Decisions
- Pure Go SQLite (modernc.org/sqlite) — no CGO, works everywhere
- Mock AI mode when OPENAI_API_KEY is absent
- Cobra CLI framework for structured commands
- All seed data loads automatically so the app works out of the box
