package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type sourceRecord struct {
	ID       string
	Title    string
	Active   bool
	Versions int
}

type runRecord struct {
	ID          string
	SourceID    string
	SourceTitle string
	Version     int
	Status      string
	Summary     string
	Error       string
	CreatedAt   string
	StartedAt   string
	FinishedAt  string
}

type sourceVersionRecord struct {
	ID               string
	SourceID         string
	SourceTitle      string
	Version          int
	Filename         string
	OriginalFilename string
	ContentType      string
}

type queuedSource struct {
	RunID         string
	SourceVersion string
	SourceTitle   string
	Version       int
	Filename      string
	FollowUpID    string
	Content       []byte
}

type ingestReceipt struct {
	RunID    string
	SourceID string
	Version  int
	Status   string
}

func newID(prefix string) (string, error) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", fmt.Errorf("generate ID: %w", err)
	}
	return prefix + hex.EncodeToString(random[:]), nil
}

func (s *wikiStore) importExistingPages() error {
	entries, err := os.ReadDir(s.wikiDir)
	if err != nil {
		return fmt.Errorf("read wiki directory: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || strings.ToLower(filepath.Ext(entry.Name())) != ".md" {
			continue
		}
		path := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		var existing string
		err := s.db.QueryRow(`SELECT id FROM pages WHERE path = ?`, path).Scan(&existing)
		if err == nil {
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("check imported page %q: %w", path, err)
		}
		content, err := os.ReadFile(filepath.Join(s.wikiDir, entry.Name()))
		if err != nil {
			return fmt.Errorf("read imported page %q: %w", path, err)
		}
		if err := s.importPage(path, string(content)); err != nil {
			return err
		}
	}
	return nil
}

func (s *wikiStore) importPage(path, content string) error {
	pageID, err := newID("pg-")
	if err != nil {
		return err
	}
	revisionID, err := newID("rev-")
	if err != nil {
		return err
	}
	now := utcNow()
	hash := sha256.Sum256([]byte(content))
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin page import: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.Exec(`INSERT INTO pages (id, path, title, current_revision_id, created_at) VALUES (?, ?, ?, ?, ?)`,
		pageID, path, titleFromMarkdown(content, path), revisionID, now)
	if err != nil {
		return fmt.Errorf("import page %q: %w", path, err)
	}
	_, err = tx.Exec(`INSERT INTO page_revisions (id, page_id, revision, content, sha256, created_at)
		VALUES (?, ?, 1, ?, ?, ?)`, revisionID, pageID, content, hex.EncodeToString(hash[:]), now)
	if err != nil {
		return fmt.Errorf("record initial revision for %q: %w", path, err)
	}
	return tx.Commit()
}

func (s *wikiStore) queueIngest(sourceID, title, filename, ext string, content []byte) (ingestReceipt, error) {
	hash := sha256.Sum256(content)
	hashText := hex.EncodeToString(hash[:])
	now := utcNow()
	tx, err := s.db.Begin()
	if err != nil {
		return ingestReceipt{}, fmt.Errorf("begin source ingest: %w", err)
	}
	defer tx.Rollback()

	if sourceID == "" {
		sourceID, err = newID("src-")
		if err != nil {
			return ingestReceipt{}, err
		}
		if _, err := tx.Exec(`INSERT INTO sources (id, title, created_at) VALUES (?, ?, ?)`, sourceID, title, now); err != nil {
			return ingestReceipt{}, fmt.Errorf("create source: %w", err)
		}
	} else {
		var active int
		if err := tx.QueryRow(`SELECT active FROM sources WHERE id = ?`, sourceID).Scan(&active); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ingestReceipt{}, fmt.Errorf("selected source does not exist")
			}
			return ingestReceipt{}, fmt.Errorf("load selected source: %w", err)
		}
		if active == 0 {
			return ingestReceipt{}, fmt.Errorf("selected source is inactive")
		}
		if err := tx.QueryRow(`SELECT title FROM sources WHERE id = ?`, sourceID).Scan(&title); err != nil {
			return ingestReceipt{}, fmt.Errorf("load selected source title: %w", err)
		}
	}

	var existingVersion, duplicateRun string
	var existingNumber int
	err = tx.QueryRow(`SELECT id, version FROM source_versions WHERE source_id = ? AND sha256 = ?`,
		sourceID, hashText).Scan(&existingVersion, &existingNumber)
	if err == nil {
		_ = tx.QueryRow(`SELECT id FROM runs WHERE source_version_id = ? ORDER BY created_at DESC LIMIT 1`,
			existingVersion).Scan(&duplicateRun)
		runID, idErr := newID("run-")
		if idErr != nil {
			return ingestReceipt{}, idErr
		}
		if _, err := tx.Exec(`INSERT INTO runs (id, source_version_id, trigger, status, duplicate_of_run_id, created_at, finished_at)
			VALUES (?, ?, 'source_ingest', 'skipped_duplicate', ?, ?, ?)`,
			runID, existingVersion, nullableString(duplicateRun), now, now); err != nil {
			return ingestReceipt{}, fmt.Errorf("record duplicate run: %w", err)
		}
		if err := insertEvent(tx, runID, "", "run.skipped_duplicate", map[string]string{
			"source_version_id": existingVersion,
			"sha256":            hashText,
		}, now); err != nil {
			return ingestReceipt{}, err
		}
		if err := tx.Commit(); err != nil {
			return ingestReceipt{}, fmt.Errorf("commit duplicate run: %w", err)
		}
		return ingestReceipt{RunID: runID, SourceID: sourceID, Version: existingNumber, Status: "skipped_duplicate"}, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return ingestReceipt{}, fmt.Errorf("check duplicate source version: %w", err)
	}

	var version int
	if err := tx.QueryRow(`SELECT COALESCE(MAX(version), 0) + 1 FROM source_versions WHERE source_id = ?`, sourceID).Scan(&version); err != nil {
		return ingestReceipt{}, fmt.Errorf("allocate source version: %w", err)
	}
	versionID, err := newID("sv-")
	if err != nil {
		return ingestReceipt{}, err
	}
	runID, err := newID("run-")
	if err != nil {
		return ingestReceipt{}, err
	}
	finalName := versionID + ext
	temp, err := os.CreateTemp(s.rawDir, ".source-*.tmp")
	if err != nil {
		return ingestReceipt{}, fmt.Errorf("create source snapshot: %w", err)
	}
	tempName := temp.Name()
	defer os.Remove(tempName)
	if _, err := io.Copy(temp, bytes.NewReader(content)); err != nil {
		temp.Close()
		return ingestReceipt{}, fmt.Errorf("write source snapshot: %w", err)
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return ingestReceipt{}, fmt.Errorf("sync source snapshot: %w", err)
	}
	if err := temp.Close(); err != nil {
		return ingestReceipt{}, fmt.Errorf("close source snapshot: %w", err)
	}
	finalPath := filepath.Join(s.rawDir, finalName)
	if err := os.Rename(tempName, finalPath); err != nil {
		return ingestReceipt{}, fmt.Errorf("commit source snapshot: %w", err)
	}
	committedFile := false
	defer func() {
		if !committedFile {
			_ = os.Remove(finalPath)
		}
	}()

	if _, err := tx.Exec(`INSERT INTO source_versions
		(id, source_id, version, sha256, filename, original_filename, content_type, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, versionID, sourceID, version, hashText, finalName, filepath.Base(filename), ext, now); err != nil {
		return ingestReceipt{}, fmt.Errorf("record source version: %w", err)
	}
	if _, err := tx.Exec(`INSERT INTO runs (id, source_version_id, trigger, status, created_at)
		VALUES (?, ?, 'source_ingest', 'queued', ?)`, runID, versionID, now); err != nil {
		return ingestReceipt{}, fmt.Errorf("queue source maintenance: %w", err)
	}
	if err := insertEvent(tx, runID, "", "run.queued", map[string]string{
		"source_version_id": versionID,
		"source_id":         sourceID,
		"version":           fmt.Sprint(version),
	}, now); err != nil {
		return ingestReceipt{}, err
	}
	if err := tx.Commit(); err != nil {
		return ingestReceipt{}, fmt.Errorf("commit source ingest: %w", err)
	}
	committedFile = true
	return ingestReceipt{RunID: runID, SourceID: sourceID, Version: version, Status: "queued"}, nil
}

func (s *wikiStore) listSources() ([]sourceRecord, error) {
	rows, err := s.db.Query(`SELECT s.id, s.title, s.active, COUNT(v.id)
		FROM sources s LEFT JOIN source_versions v ON v.source_id = s.id
		GROUP BY s.id ORDER BY s.created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list sources: %w", err)
	}
	defer rows.Close()
	var sources []sourceRecord
	for rows.Next() {
		var source sourceRecord
		var active int
		if err := rows.Scan(&source.ID, &source.Title, &active, &source.Versions); err != nil {
			return nil, fmt.Errorf("read source: %w", err)
		}
		source.Active = active == 1
		sources = append(sources, source)
	}
	return sources, rows.Err()
}

func (s *wikiStore) readSourceVersion(versionID string) (sourceVersionRecord, []byte, error) {
	var source sourceVersionRecord
	var expectedHash string
	err := s.db.QueryRow(`SELECT v.id, s.id, s.title, v.version, v.filename, v.original_filename, v.content_type, v.sha256
		FROM source_versions v JOIN sources s ON s.id = v.source_id WHERE v.id = ?`, versionID).
		Scan(&source.ID, &source.SourceID, &source.SourceTitle, &source.Version, &source.Filename,
			&source.OriginalFilename, &source.ContentType, &expectedHash)
	if errors.Is(err, sql.ErrNoRows) {
		return sourceVersionRecord{}, nil, os.ErrNotExist
	}
	if err != nil {
		return sourceVersionRecord{}, nil, fmt.Errorf("load source version: %w", err)
	}
	if filepath.Base(source.Filename) != source.Filename || !strings.HasPrefix(source.Filename, "sv-") {
		return sourceVersionRecord{}, nil, fmt.Errorf("source version has an invalid snapshot path")
	}
	content, err := os.ReadFile(filepath.Join(s.rawDir, source.Filename))
	if err != nil {
		return sourceVersionRecord{}, nil, fmt.Errorf("read source snapshot: %w", err)
	}
	hash := sha256.Sum256(content)
	if hex.EncodeToString(hash[:]) != expectedHash {
		return sourceVersionRecord{}, nil, fmt.Errorf("source snapshot checksum mismatch")
	}
	return source, content, nil
}

func (s *wikiStore) listRuns(limit int) ([]runRecord, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}
	rows, err := s.db.Query(`SELECT r.id, COALESCE(s.id, ''), COALESCE(s.title, ''), COALESCE(v.version, 0),
			r.status, r.summary, r.error, r.created_at, COALESCE(r.started_at, ''), COALESCE(r.finished_at, '')
		FROM runs r
		LEFT JOIN source_versions v ON v.id = r.source_version_id
		LEFT JOIN sources s ON s.id = v.source_id
		ORDER BY r.created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("list maintenance runs: %w", err)
	}
	defer rows.Close()
	var runs []runRecord
	for rows.Next() {
		var run runRecord
		if err := rows.Scan(&run.ID, &run.SourceID, &run.SourceTitle, &run.Version, &run.Status,
			&run.Summary, &run.Error, &run.CreatedAt, &run.StartedAt, &run.FinishedAt); err != nil {
			return nil, fmt.Errorf("read maintenance run: %w", err)
		}
		runs = append(runs, run)
	}
	return runs, rows.Err()
}

func (s *wikiStore) claimNextRun() (*queuedSource, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("begin run claim: %w", err)
	}
	defer tx.Rollback()
	var runID, versionID, title, filename string
	var followUpID sql.NullString
	var version int
	err = tx.QueryRow(`SELECT r.id, v.id, s.title, v.version, v.filename, r.followup_id
		FROM runs r
		JOIN source_versions v ON v.id = r.source_version_id
		JOIN sources s ON s.id = v.source_id
		WHERE r.status = 'queued'
		ORDER BY r.created_at
		LIMIT 1`).Scan(&runID, &versionID, &title, &version, &filename, &followUpID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("select queued run: %w", err)
	}
	content, err := os.ReadFile(filepath.Join(s.rawDir, filename))
	if err != nil {
		message := fmt.Sprintf("Source snapshot is unavailable: %v", err)
		if _, updateErr := tx.Exec(`UPDATE runs SET status = 'failed', error = ?, finished_at = ? WHERE id = ?`,
			message, utcNow(), runID); updateErr != nil {
			return nil, fmt.Errorf("mark run with missing snapshot failed: %w", updateErr)
		}
		if eventErr := insertEvent(tx, runID, "", "run.failed", map[string]string{"error": message}, utcNow()); eventErr != nil {
			return nil, eventErr
		}
		if commitErr := tx.Commit(); commitErr != nil {
			return nil, fmt.Errorf("commit missing-snapshot failure: %w", commitErr)
		}
		return nil, fmt.Errorf("run %s failed: %s", runID, message)
	}
	now := utcNow()
	result, err := tx.Exec(`UPDATE runs SET status = 'running', started_at = ? WHERE id = ? AND status = 'queued'`, now, runID)
	if err != nil {
		return nil, fmt.Errorf("claim queued run: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("check run claim: %w", err)
	}
	if changed != 1 {
		return nil, nil
	}
	if err := insertEvent(tx, runID, "", "run.started", map[string]string{"source_version_id": versionID}, now); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit run claim: %w", err)
	}
	return &queuedSource{
		RunID: runID, SourceVersion: versionID, SourceTitle: title, Version: version,
		Filename: filename, FollowUpID: followUpID.String, Content: content,
	}, nil
}

func (s *wikiStore) setRunState(runID, status, summary, message string) error {
	now := utcNow()
	var finished any
	if status == "completed" || status == "partial" || status == "failed" {
		finished = now
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin run update: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE runs SET status = ?, summary = ?, error = ?, finished_at = ? WHERE id = ?`,
		status, summary, message, finished, runID); err != nil {
		return fmt.Errorf("update run state: %w", err)
	}
	payload, _ := json.Marshal(map[string]string{"status": status, "summary": summary, "error": message})
	eventID, err := newID("evt-")
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO maintenance_events (id, run_id, event_type, payload_json, created_at)
		VALUES (?, ?, 'run.finished', ?, ?)`, eventID, runID, string(payload), utcNow()); err != nil {
		return fmt.Errorf("record run completion: %w", err)
	}
	return tx.Commit()
}

func (s *wikiStore) failQueuedRun(runID, message string) error {
	return s.setRunState(runID, "failed", "", message)
}

func insertEvent(tx *sql.Tx, runID, actionID, eventType string, payload any, createdAt string) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode event payload: %w", err)
	}
	eventID, err := newID("evt-")
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO maintenance_events (id, run_id, action_id, event_type, payload_json, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`, eventID, nullableString(runID), nullableString(actionID), eventType, string(data), createdAt); err != nil {
		return fmt.Errorf("append maintenance event %q: %w", eventType, err)
	}
	return nil
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func utcNow() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}
