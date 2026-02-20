# Homer - Claude Code Instructions

Go TUI app that watches git repos, groups commits into narrative units, generates prose via LLM/heuristic, displays chronicle in terminal.

## Stack

Go 1.25 + Bubbletea + go-git + SQLite (modernc) + OpenRouter (OpenAI-compatible)

## Commands

```bash
make build        # go build -o homer .
make run          # build + run
make test         # go test ./...
make install      # build + copy to ~/go/bin/
```

## Architecture

```
main.go  -->  config.Load()  -->  db.Open()  -->  tui.NewModel()  -->  tea.Run()

Data flow:
  .git/refs change  -->  watcher (fsnotify, 300ms debounce)
    -->  git.ReadNewCommits()
    -->  db.InsertCommit()
    -->  analyzer.Analyze()       # groups into burst/single/merge
    -->  narrator.Narrate()       # LLM or heuristic fallback
    -->  db.InsertChronicleEntry()
    -->  chronicle viewport       # scrollable TUI display
```

## Package Map

| Package | Path | Purpose |
|---------|------|---------|
| config | `internal/config/` | TOML config load/save, env overrides (`HOMER_API_KEY`, `HOMER_PROJECT_PATH`) |
| db | `internal/db/` | SQLite: open, migrations, CRUD. Tables: projects, commits, narrative_units, chronicle_entries |
| git | `internal/git/` | go-git wrapper: open repo, read commits, current branch |
| watcher | `internal/watcher/` | fsnotify watcher on `.git/refs` with debounce |
| analyzer | `internal/analyzer/` | Groups commits into NarrativeUnits (burst=3+ in 30min, single, merge). Splits at 2h gaps |
| narrator | `internal/narrator/` | `Narrator` interface. Implementations: OpenRouter (LLM), Heuristic (templates), FallbackNarrator |
| tui | `internal/tui/` | Bubbletea app. 3 screens: Setup, Chronicle, Settings |
| style | `internal/style/` | Lipgloss styles. Primary: #7C3AED |

## Key Files

- `main.go` - entry point
- `internal/tui/model.go` - main TUI model, event loop, screen routing
- `internal/tui/messages.go` - all Bubbletea message types
- `internal/analyzer/analyzer.go` - commit grouping logic (core domain)
- `internal/narrator/openrouter.go` - LLM integration
- `internal/narrator/heuristic.go` - template-based fallback narrator
- `internal/db/schema.go` - DDL migrations
- `internal/db/readers.go` - query functions + data types
- `internal/config/config.go` - config struct + load/save

## Config

File: `~/.homer/config.toml`
```toml
[project]
path = "/path/to/repo"
name = "my-project"

[narrator]
provider = "openrouter"
api_key = "sk-or-..."
model = "anthropic/claude-3.5-sonnet"
```

DB: `~/.homer/homer.db` (SQLite, WAL mode)

## Code Style

- Idiomatic Go. Follow stdlib conventions
- Error handling: return errors, wrap with context (`fmt.Errorf("action: %w", err)`)
- No functional style - use standard Go patterns (structs, methods, interfaces)
- Package-level organization: one concern per package
- Tests live next to source (`_test.go` suffix)
- Keep functions short. If >40 lines, consider splitting

## Docs

- `docs/spec.md` — authoritative behavioral contract (analyzer rules, narrator flow, TUI screens, DB schema, extension points)

## Rules

- Always run `make test` before considering work done
- Never modify `config.toml` in the repo root (contains user API key)
- Never commit `.db` files or API keys
- When adding new Bubbletea message types, add them to `internal/tui/messages.go`
- When adding new styles, add them to `internal/style/style.go`
- New DB tables/columns go through migrations in `internal/db/schema.go`
- The `Narrator` interface is the extension point for new narration backends
