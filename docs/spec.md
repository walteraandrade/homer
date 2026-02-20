# Homer Specification

Authoritative behavioral contract for Homer.

## Overview

Homer watches a git repository, detects new commits via filesystem events, groups them into narrative units, generates prose through a pluggable narrator, and displays the chronicle in a terminal UI.

## Startup Sequence

1. Load config from `~/.homer/config.toml` (missing file = defaults)
2. Apply env overrides: `HOMER_API_KEY`, `HOMER_PROJECT_PATH`
3. CLI arg `homer /path` overrides `project.path`
4. Ensure `~/.homer/` directory exists
5. Open SQLite DB at `~/.homer/homer.db`, run migrations
6. If `project.path` empty → show Setup screen
7. If `project.path` set → init project (open repo, upsert in DB, build narrator)

## Config Resolution

Priority (highest wins):
1. CLI arg (`os.Args[1]` → project path only)
2. Environment variables (`HOMER_API_KEY`, `HOMER_PROJECT_PATH`)
3. Config file (`~/.homer/config.toml`)
4. Defaults: provider=`openrouter`, model=`anthropic/claude-3.5-sonnet`

Config file format:
```toml
[project]
path = "/path/to/repo"
name = "my-project"

[narrator]
provider = "openrouter"
api_key = "sk-or-..."
model = "anthropic/claude-3.5-sonnet"
```

## Watcher

- Uses `fsnotify` on `.git/refs`, `.git/refs/heads`, `.git/`
- Filters: only `Write` and `Create` events
- Debounce: 300ms (collapses rapid events into one)
- Channel buffer: 1 (drops events if consumer is busy)
- Returns cleanup function that closes watcher + done channel

## Git Commit Reading

- Reads from HEAD backwards via `git.LogOrderCommitterTime`
- Stops when it hits `sinceHash` (last known commit) or `limit` (default 50)
- Returns commits in chronological order (reversed from log order)
- All commits get the current branch name (limitation: doesn't track per-commit branch)
- On first run (no `sinceHash`), reads up to 50 most recent commits as seed

## Analyzer — Narrative Unit Classification

Input: list of `CommitInfo`. Output: list of `NarrativeUnit`.

### Algorithm

1. Sort commits by timestamp ascending
2. Group by branch (preserving first-seen order)
3. Per branch group, split at **2-hour gaps** (`gapThreshold`) between consecutive commits
4. Classify each chunk:

### Classification Rules (evaluated in order)

| Rule | Condition | Type |
|------|-----------|------|
| Merge | Any commit in chunk has >1 parent | `merge` |
| Single | Exactly 1 commit | `single` |
| Burst (tight) | ≥3 commits AND total duration ≤30min | `burst` |
| Burst (default) | Everything else (2+ commits) | `burst` |

### Constants

| Name | Value | Purpose |
|------|-------|---------|
| `gapThreshold` | 2h | Split point between sessions |
| `burstThreshold` | 30min | Max duration for tight burst |
| `burstMinCount` | 3 | Min commits for tight burst |

### Title Generation

- Single: first commit message (truncated at 80 chars)
- Merge: `"merge: "` + first commit message (truncated at 60 chars)
- Burst: first commit message (truncated at 60 chars)

### Output Ordering

Final units sorted by `StartedAt` ascending across all branches.

## Narrator System

### Interface

```go
type Narrator interface {
    Narrate(ctx context.Context, input NarrativeInput) (NarrativeOutput, error)
}
```

`NarrativeInput` contains: project name, narrative unit, up to 3 recent chronicle entries (for continuity).

`NarrativeOutput` contains: prose text, narrator name (`"openrouter"` or `"heuristic"`), model name.

### Narrator Selection

```
API key present?
  ├─ yes → FallbackNarrator { primary: OpenRouter, fallback: Heuristic }
  └─ no  → Heuristic only
```

### OpenRouter Narrator

- Endpoint: `https://openrouter.ai/api/v1` (OpenAI-compatible)
- System prompt: *"You are Homer, a chronicler of software development. You write concise, honest narratives about code changes in third person, past tense..."*
- Temperature: 0.7
- Max tokens: 300
- User prompt includes: project name, unit type, time range, all commits with hash/author/message, recent entries for continuity
- On error → FallbackNarrator silently switches to heuristic

### Heuristic Narrator

Template-based, zero network calls. Patterns:

- **Single**: `"On {time}, a single commit arrived in {project}: "{message}" — by {author} on the {branch} branch."`
- **Merge**: `"Between {start} and {end}, a merge brought {n} commits into {project}:"` + bullet list
- **Burst**: `"Between {start} and {end}, a burst of {n} commits hit {project}:"` + bullet list

Timestamp format: `"Jan 2 15:04"`

## Database Schema

SQLite with WAL journal mode, foreign keys enabled, 5s busy timeout.

### Tables

**projects**
| Column | Type | Notes |
|--------|------|-------|
| id | INTEGER PK | auto |
| name | TEXT | not null |
| path | TEXT | not null, unique |
| created_at | DATETIME | default now |
| last_commit_hash | TEXT | default empty, tracks progress |

**commits**
| Column | Type | Notes |
|--------|------|-------|
| id | INTEGER PK | auto |
| project_id | INTEGER FK | → projects |
| hash | TEXT | not null, unique |
| author | TEXT | not null |
| message | TEXT | not null |
| branch | TEXT | default empty |
| timestamp | DATETIME | not null |

**narrative_units**
| Column | Type | Notes |
|--------|------|-------|
| id | INTEGER PK | auto |
| project_id | INTEGER FK | → projects |
| unit_type | TEXT | burst/single/merge |
| title | TEXT | summary from analyzer |
| first_commit_hash | TEXT | range start |
| last_commit_hash | TEXT | range end |
| commit_count | INTEGER | default 1 |
| started_at | DATETIME | first commit time |
| ended_at | DATETIME | last commit time |

**chronicle_entries**
| Column | Type | Notes |
|--------|------|-------|
| id | INTEGER PK | auto |
| project_id | INTEGER FK | → projects |
| narrative_unit_id | INTEGER FK | → narrative_units |
| prose | TEXT | generated text |
| narrator | TEXT | "openrouter" or "heuristic" |
| model | TEXT | e.g. "anthropic/claude-3.5-sonnet", empty for heuristic |
| created_at | DATETIME | default now |

### Migrations

Run sequentially on `db.Open()`. All use `CREATE TABLE IF NOT EXISTS` — idempotent.

## Commit Processing Pipeline

Triggered by watcher event or seed on first run.

1. Read new commits from git (since `last_commit_hash`, max 50)
2. Insert each commit into `commits` table
3. Update `projects.last_commit_hash` to latest commit
4. Run `analyzer.Analyze()` → narrative units
5. For each unit:
   a. Insert into `narrative_units` table
   b. Build `NarrativeInput` with unit + 3 recent entries
   c. Call `narrator.Narrate()`
   d. Insert result into `chronicle_entries`
6. Send last entry to TUI via `NarrationDoneMsg`

Errors in individual units are silently skipped (processing continues).

## TUI Screens

### Screen Transitions

```
              ┌──────────┐
              │  Setup   │ ← shown when project.path empty
              └────┬─────┘
                   │ DoneMsg (path + name saved)
                   ▼
              ┌──────────┐  s key   ┌──────────┐
              │Chronicle │ ───────► │ Settings │
              └──────────┘ ◄─────── └──────────┘
                              esc key   SavedMsg
```

### Setup Screen
- Two text inputs: repo path, project name
- On submit: saves config, transitions to Chronicle, triggers `initProject()`

### Chronicle Screen
- Scrollable viewport (bubbles/viewport)
- Entries rendered oldest-first (bottom = newest)
- Each entry: metadata line `[Jan 2 15:04] via openrouter (model)` + prose
- Loading state shows "narrating..." spinner
- Empty state: "no entries yet. waiting for commits..."
- Keys: `s` → settings, `q`/`ctrl+c` → quit, `?` → help

### Settings Screen
- Four text inputs: repository path, project name, API key (password-masked), model name
- On save: updates config file, rebuilds narrator, returns to Chronicle

### Key Bindings

| Key | Action | Context |
|-----|--------|---------|
| `ctrl+c` | Quit | Setup |
| `q`, `ctrl+c` | Quit | Chronicle |
| `s` | Open settings | Chronicle |
| `esc` | Back | Settings → Chronicle |
| `?` | Help | Any (not yet implemented) |

## Extension Points

### Adding a New Narrator

1. Implement `narrator.Narrator` interface in `internal/narrator/`
2. Add construction logic to `buildNarrator()` in `internal/tui/model.go`
3. Optionally add config fields to `NarratorConfig` in `internal/config/config.go`

### Adding a New TUI Screen

1. Create package under `internal/tui/yourscreen/`
2. Implement `Model` with `Init()`, `Update()`, `View()` (Bubbletea pattern)
3. Add `Screen` constant in `internal/tui/model.go`
4. Add message type for screen transition in `internal/tui/messages.go`
5. Wire into main `Update()` switch

### Adding a New DB Table

1. Add migration string to `migrations` slice in `internal/db/schema.go`
2. Add reader functions + types in `internal/db/readers.go`
3. Add writer functions in `internal/db/writers.go`
