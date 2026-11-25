package main

import (
	"database/sql"
	"fmt"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func openWikiDatabase(root string) (*sql.DB, error) {
	path := filepath.Join(root, "wiki.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open wiki database: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if _, err := db.Exec(`PRAGMA foreign_keys = ON; PRAGMA journal_mode = WAL; PRAGMA busy_timeout = 5000;`); err != nil {
		db.Close()
		return nil, fmt.Errorf("configure wiki database: %w", err)
	}
	if err := migrateWikiDatabase(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func migrateWikiDatabase(db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS sources (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    active INTEGER NOT NULL DEFAULT 1 CHECK (active IN (0, 1)),
    created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS source_versions (
    id TEXT PRIMARY KEY,
    source_id TEXT NOT NULL REFERENCES sources(id),
    version INTEGER NOT NULL CHECK (version > 0),
    sha256 TEXT NOT NULL,
    filename TEXT NOT NULL,
    original_filename TEXT NOT NULL,
    content_type TEXT NOT NULL,
    created_at TEXT NOT NULL,
    UNIQUE(source_id, version),
    UNIQUE(source_id, sha256)
);
CREATE TABLE IF NOT EXISTS pages (
    id TEXT PRIMARY KEY,
    path TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    archived INTEGER NOT NULL DEFAULT 0 CHECK (archived IN (0, 1)),
    current_revision_id TEXT,
    created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS page_revisions (
    id TEXT PRIMARY KEY,
    page_id TEXT NOT NULL REFERENCES pages(id),
    revision INTEGER NOT NULL CHECK (revision > 0),
    content TEXT NOT NULL,
    sha256 TEXT NOT NULL,
    run_id TEXT REFERENCES runs(id),
    action_id TEXT,
    previous_revision_id TEXT REFERENCES page_revisions(id),
    created_at TEXT NOT NULL,
    UNIQUE(page_id, revision)
);
CREATE TABLE IF NOT EXISTS runs (
    id TEXT PRIMARY KEY,
    source_version_id TEXT REFERENCES source_versions(id),
    followup_id TEXT,
    trigger TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('queued', 'running', 'completed', 'partial', 'failed', 'skipped_duplicate')),
    summary TEXT NOT NULL DEFAULT '',
    error TEXT NOT NULL DEFAULT '',
    duplicate_of_run_id TEXT REFERENCES runs(id),
    created_at TEXT NOT NULL,
    started_at TEXT,
    finished_at TEXT
);
CREATE TABLE IF NOT EXISTS run_plans (
    run_id TEXT PRIMARY KEY REFERENCES runs(id),
    analysis_json TEXT NOT NULL,
    followup_candidates_json TEXT NOT NULL,
    created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS page_revision_sources (
    revision_id TEXT NOT NULL REFERENCES page_revisions(id),
    source_version_id TEXT NOT NULL REFERENCES source_versions(id),
    PRIMARY KEY(revision_id, source_version_id)
);
CREATE TABLE IF NOT EXISTS maintenance_actions (
    id TEXT PRIMARY KEY,
    run_id TEXT NOT NULL REFERENCES runs(id),
    sequence INTEGER NOT NULL,
    type TEXT NOT NULL,
    input_json TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('planned', 'succeeded', 'blocked', 'failed', 'skipped')),
    error TEXT NOT NULL DEFAULT '',
    result_json TEXT NOT NULL DEFAULT '',
    UNIQUE(run_id, sequence)
);
CREATE TABLE IF NOT EXISTS assessments (
    id TEXT PRIMARY KEY,
    run_id TEXT NOT NULL REFERENCES runs(id),
    source_refs_json TEXT NOT NULL,
    page_ref TEXT NOT NULL,
    relations_json TEXT NOT NULL,
    observations_json TEXT NOT NULL,
    evidence_refs_json TEXT NOT NULL,
    summary TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS followups (
    id TEXT PRIMARY KEY,
    origin_run_id TEXT NOT NULL REFERENCES runs(id),
    type TEXT NOT NULL CHECK (type IN ('investigation', 'user_decision', 'maintenance_action')),
    question TEXT NOT NULL,
    reason TEXT NOT NULL,
    source_refs_json TEXT NOT NULL,
    page_refs_json TEXT NOT NULL,
    assessment_refs_json TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('pending', 'in_progress', 'resolved', 'deferred', 'dismissed')),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS maintenance_events (
    id TEXT PRIMARY KEY,
    run_id TEXT REFERENCES runs(id),
    action_id TEXT REFERENCES maintenance_actions(id),
    followup_id TEXT REFERENCES followups(id),
    event_type TEXT NOT NULL,
    payload_json TEXT NOT NULL DEFAULT '{}',
    created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS commit_journal (
    id TEXT PRIMARY KEY,
    run_id TEXT REFERENCES runs(id),
    action_id TEXT,
    state TEXT NOT NULL CHECK (state IN ('prepared', 'committed', 'rolled_back', 'recovery_required')),
    payload_json TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS source_versions_source_idx ON source_versions(source_id, version DESC);
CREATE INDEX IF NOT EXISTS runs_status_idx ON runs(status, created_at);
CREATE INDEX IF NOT EXISTS actions_run_idx ON maintenance_actions(run_id, sequence);
CREATE INDEX IF NOT EXISTS followups_status_idx ON followups(status, updated_at);
CREATE INDEX IF NOT EXISTS events_run_idx ON maintenance_events(run_id, created_at);
`
	if _, err := db.Exec(schema); err != nil {
		return fmt.Errorf("migrate wiki database: %w", err)
	}
	if err := ensureSourceOriginalFilenameColumn(db); err != nil {
		return err
	}
	return nil
}

func ensureSourceOriginalFilenameColumn(db *sql.DB) error {
	rows, err := db.Query(`PRAGMA table_info(source_versions)`)
	if err != nil {
		return fmt.Errorf("inspect source version schema: %w", err)
	}

	found := false
	for rows.Next() {
		var sequence, notNull, primaryKey int
		var name, columnType string
		var defaultValue any
		if err := rows.Scan(&sequence, &name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			rows.Close()
			return fmt.Errorf("read source version schema: %w", err)
		}
		if name == "original_filename" {
			found = true
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("read source version schema: %w", err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close source version schema: %w", err)
	}
	if found {
		return nil
	}
	if _, err := db.Exec(`ALTER TABLE source_versions ADD COLUMN original_filename TEXT NOT NULL DEFAULT ''`); err != nil {
		return fmt.Errorf("add source original filename column: %w", err)
	}
	if _, err := db.Exec(`UPDATE source_versions SET original_filename = filename WHERE original_filename = ''`); err != nil {
		return fmt.Errorf("backfill source original filenames: %w", err)
	}
	return nil
}
