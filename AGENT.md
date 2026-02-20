# Homer - Agent Instructions

Generic agent guidance (Copilot, Cursor, Windsurf, etc.)

## Quick Reference

```bash
make build   # compile
make test    # run all tests
make run     # build + run
```

## Architecture

Go TUI (Bubbletea) that watches git repos and generates narrative prose from commits.

```
watcher -> git -> db -> analyzer -> narrator -> chronicle TUI
```

### Packages (`internal/`)

- **config** - TOML config (~/.homer/config.toml)
- **db** - SQLite persistence (projects, commits, narrative_units, chronicle_entries)
- **git** - go-git wrapper (read commits, branches)
- **watcher** - fsnotify on .git/refs, debounced
- **analyzer** - groups commits into narrative units (burst/single/merge)
- **narrator** - prose generation interface. Implementations: OpenRouter (LLM), Heuristic (templates)
- **tui** - Bubbletea screens: Setup, Chronicle, Settings
- **style** - lipgloss styles

## Code Style

- Idiomatic Go, stdlib conventions
- Standard error handling (`return fmt.Errorf("x: %w", err)`)
- Structs + methods + interfaces, not functional patterns
- One concern per package
- Tests next to source (`_test.go`)

## Key Patterns

- **Narrator interface** (`internal/narrator/narrator.go`): implement `Narrate(ctx, NarrativeInput) -> NarrativeOutput` for new backends
- **FallbackNarrator**: wraps primary + fallback narrators, tries primary first
- **Bubbletea messages** centralized in `internal/tui/messages.go`
- **DB migrations** in `internal/db/schema.go` (run on Open)
- **Analyzer constants**: BurstWindow=30min, BurstMinCommits=3, SessionGap=2h

## Don'ts

- Don't commit API keys or .db files
- Don't modify repo-root config.toml (has user secrets)
- Don't skip tests
