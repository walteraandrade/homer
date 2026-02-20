package db

var migrations = []string{
	`CREATE TABLE IF NOT EXISTS projects (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		path TEXT NOT NULL UNIQUE,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		last_commit_hash TEXT DEFAULT ''
	)`,

	`CREATE TABLE IF NOT EXISTS commits (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project_id INTEGER NOT NULL REFERENCES projects(id),
		hash TEXT NOT NULL UNIQUE,
		author TEXT NOT NULL,
		message TEXT NOT NULL,
		branch TEXT NOT NULL DEFAULT '',
		timestamp DATETIME NOT NULL
	)`,

	`CREATE TABLE IF NOT EXISTS narrative_units (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project_id INTEGER NOT NULL REFERENCES projects(id),
		unit_type TEXT NOT NULL,
		title TEXT NOT NULL,
		first_commit_hash TEXT NOT NULL,
		last_commit_hash TEXT NOT NULL,
		commit_count INTEGER NOT NULL DEFAULT 1,
		started_at DATETIME NOT NULL,
		ended_at DATETIME NOT NULL
	)`,

	`CREATE TABLE IF NOT EXISTS chronicle_entries (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project_id INTEGER NOT NULL REFERENCES projects(id),
		narrative_unit_id INTEGER NOT NULL REFERENCES narrative_units(id),
		prose TEXT NOT NULL,
		narrator TEXT NOT NULL,
		model TEXT NOT NULL DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`,

	`CREATE INDEX IF NOT EXISTS idx_chronicle_entries_project
	 ON chronicle_entries(project_id, created_at DESC)`,

	`CREATE INDEX IF NOT EXISTS idx_commits_project
	 ON commits(project_id, timestamp)`,

	`CREATE UNIQUE INDEX IF NOT EXISTS idx_narrative_units_commits
	 ON narrative_units(project_id, first_commit_hash, last_commit_hash)`,
}
