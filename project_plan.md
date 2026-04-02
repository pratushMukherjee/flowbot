# FlowBot — Project Plan

## Goals
Build a production-quality CLI tool that automates equity-research workflows, demonstrating automation, developer tooling, AI integration, and clean Go architecture for a Point72 AI Intern portfolio project.

## CLI Design
Five subcommands powered by Cobra:
- **fetch** — pull or generate market data (OHLCV) and store in SQLite
- **analyze** — run AI-assisted sentiment, fundamental, or technical analysis
- **report** — generate Markdown research reports from stored data
- **schedule** — manage recurring task schedules (add, list, remove, run)
- **review** — AI-powered code review with structured output

## Architecture
```
main.go -> cmd/ (Cobra commands)
             |-> internal/services/ (business logic)
                   |-> internal/models/ (DB operations)
                   |-> internal/ai/ (OpenAI client + mock)
                   |-> internal/database/ (SQLite setup)
```

## Data Model
Four SQLite tables: tasks, market_data, reports, schedules. Pure Go driver (modernc.org/sqlite) eliminates CGO dependency.

## AI Integration
- OpenAI/Codex client with automatic mock fallback when no API key is set
- Mock mode generates realistic, deterministic responses for demos
- Code review returns structured Markdown with issues, suggestions, and scores

## Testing Strategy
- 16 tests across four packages (ai, models, services, cmd)
- Temp DB per test for isolation
- Seed data helpers for integration tests
- No external dependencies required to run tests
