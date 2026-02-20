package db

import (
	"database/sql"
	"time"
)

func UpsertProject(db *sql.DB, name, path string) (int64, error) {
	res, err := db.Exec(
		`INSERT INTO projects (name, path) VALUES (?, ?)
		 ON CONFLICT(path) DO UPDATE SET name=excluded.name`,
		name, path,
	)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil || id == 0 {
		row := db.QueryRow("SELECT id FROM projects WHERE path = ?", path)
		err = row.Scan(&id)
	}
	return id, err
}

func UpdateLastCommitHash(db *sql.DB, projectID int64, hash string) error {
	_, err := db.Exec("UPDATE projects SET last_commit_hash = ? WHERE id = ?", hash, projectID)
	return err
}

func InsertCommit(db *sql.DB, projectID int64, hash, author, message, branch string, ts time.Time) error {
	_, err := db.Exec(
		`INSERT OR IGNORE INTO commits (project_id, hash, author, message, branch, timestamp)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		projectID, hash, author, message, branch, ts,
	)
	return err
}

func InsertNarrativeUnit(db *sql.DB, projectID int64, unitType, title, firstHash, lastHash string, commitCount int, startedAt, endedAt time.Time) (int64, error) {
	res, err := db.Exec(
		`INSERT OR IGNORE INTO narrative_units (project_id, unit_type, title, first_commit_hash, last_commit_hash, commit_count, started_at, ended_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		projectID, unitType, title, firstHash, lastHash, commitCount, startedAt, endedAt,
	)
	if err != nil {
		return 0, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	if affected == 0 {
		return 0, nil // duplicate unit
	}
	return res.LastInsertId()
}

func InsertChronicleEntry(db *sql.DB, projectID, narrativeUnitID int64, prose, narrator, model string) (int64, error) {
	res, err := db.Exec(
		`INSERT INTO chronicle_entries (project_id, narrative_unit_id, prose, narrator, model)
		 VALUES (?, ?, ?, ?, ?)`,
		projectID, narrativeUnitID, prose, narrator, model,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}
