# Homer

A chronicler of software development. Homer watches your git commits and weaves them into narrative prose.

Third sibling to mr-argus and arachne.

## What it does

Homer monitors a git repository for new commits. When commits arrive, it groups them into narrative units (bursts, singles, merges), generates prose via a pluggable narrator engine (OpenRouter LLM or template-based heuristic), and displays an evolving chronicle in a terminal UI.

## Stack

Go + bubbletea + go-git + SQLite + OpenRouter

## Usage

```bash
homer /path/to/repo
```

Or configure `~/.homer/config.toml` and just run `homer`.
