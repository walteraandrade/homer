package db

import (
	"database/sql"
	"time"
)

type Project struct {
	ID             int64
	Name           string
	Path           string
	CreatedAt      time.Time
	LastCommitHash string
}

type ChronicleEntry struct {
	ID              int64
	ProjectID       int64
	NarrativeUnitID int64
	Prose           string
	Narrator        string
	Model           string
	CreatedAt       time.Time
}

func GetProjectByPath(db *sql.DB, path string) (*Project, error) {
	p := &Project{}
	err := db.QueryRow(
		"SELECT id, name, path, created_at, last_commit_hash FROM projects WHERE path = ?",
		path,
	).Scan(&p.ID, &p.Name, &p.Path, &p.CreatedAt, &p.LastCommitHash)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return p, err
}

func GetChronicleEntries(db *sql.DB, projectID int64, limit int) ([]ChronicleEntry, error) {
	rows, err := db.Query(
		`SELECT id, project_id, narrative_unit_id, prose, narrator, model, created_at
		 FROM chronicle_entries WHERE project_id = ?
		 ORDER BY created_at DESC LIMIT ?`,
		projectID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []ChronicleEntry
	for rows.Next() {
		var e ChronicleEntry
		if err := rows.Scan(&e.ID, &e.ProjectID, &e.NarrativeUnitID, &e.Prose, &e.Narrator, &e.Model, &e.CreatedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func GetRecentEntries(db *sql.DB, projectID int64, n int) ([]ChronicleEntry, error) {
	return GetChronicleEntries(db, projectID, n)
}
