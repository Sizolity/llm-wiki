package main

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type pageFileJournal struct {
	Target    string            `json:"target"`
	Staged    string            `json:"staged"`
	Backup    string            `json:"backup"`
	Existed   bool              `json:"existed"`
	Delete    bool              `json:"delete,omitempty"`
	NewSHA256 string            `json:"new_sha256"`
	OldSHA256 string            `json:"old_sha256"`
	Changes   []pageFileJournal `json:"changes,omitempty"`
}

type pageFileMutation struct {
	Target  string
	Content *string
}

type pageWriteResult struct {
	Page    wikiPage
	Skipped bool
}

func (s *wikiStore) archivePage(runID, actionID, pageRef, expectedRevision string) error {
	const prefix = "page:"
	if !strings.HasPrefix(pageRef, prefix) {
		return fmt.Errorf("invalid page reference")
	}
	path := strings.TrimPrefix(pageRef, prefix)
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin page archive: %w", err)
	}
	defer tx.Rollback()
	var currentRevision string
	var archived int
	if err := tx.QueryRow(`SELECT current_revision_id, archived FROM pages WHERE path = ?`, path).
		Scan(&currentRevision, &archived); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return &blockedActionError{reason: "Page to archive no longer exists."}
		}
		return fmt.Errorf("load page for archive: %w", err)
	}
	if archived == 1 || currentRevision != expectedRevision {
		return &blockedActionError{reason: "Page changed or was archived since the plan was generated."}
	}
	if _, err := tx.Exec(`UPDATE pages SET archived = 1 WHERE path = ?`, path); err != nil {
		return fmt.Errorf("archive page: %w", err)
	}
	resultJSON, _ := json.Marshal(map[string]string{"path": path})
	if result, err := tx.Exec(`UPDATE maintenance_actions SET status = 'succeeded', result_json = ?
		WHERE id = ? AND status = 'planned'`, string(resultJSON), actionDBID(runID, actionID)); err != nil {
		return fmt.Errorf("complete archive action: %w", err)
	} else if changed, err := result.RowsAffected(); err != nil || changed != 1 {
		if err == nil {
			err = fmt.Errorf("expected one planned action, updated %d", changed)
		}
		return fmt.Errorf("complete archive action: %w", err)
	}
	if err := insertEvent(tx, runID, actionDBID(runID, actionID), "page.archived", map[string]string{
		"path": path,
	}, utcNow()); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *wikiStore) commitPageRevision(runID, actionID, path, content, expectedRevision string, sourceRefs []string, create bool) (pageWriteResult, error) {
	if !validPagePath(path) {
		return pageWriteResult{}, fmt.Errorf("invalid page path %q", path)
	}
	var pageID, oldRevision string
	var archived int
	err := s.db.QueryRow(`SELECT id, current_revision_id, archived FROM pages WHERE path = ?`, path).
		Scan(&pageID, &oldRevision, &archived)
	exists := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return pageWriteResult{}, fmt.Errorf("load page before revision: %w", err)
	}
	if create && exists {
		return pageWriteResult{}, &blockedActionError{reason: fmt.Sprintf("page %q already exists", path)}
	}
	if create {
		if _, err := os.Stat(filepath.Join(s.wikiDir, path+".md")); err == nil {
			return pageWriteResult{}, &blockedActionError{reason: fmt.Sprintf("page file %q already exists", path)}
		} else if !errors.Is(err, os.ErrNotExist) {
			return pageWriteResult{}, fmt.Errorf("check target page file: %w", err)
		}
	}
	if !create && !exists {
		return pageWriteResult{}, &blockedActionError{reason: fmt.Sprintf("page %q does not exist", path)}
	}
	if exists && archived == 1 {
		return pageWriteResult{}, &blockedActionError{reason: fmt.Sprintf("page %q is archived", path)}
	}
	if expectedRevision != oldRevision {
		return pageWriteResult{}, &blockedActionError{reason: fmt.Sprintf("page %q changed since the plan was generated", path)}
	}
	if !create {
		var currentHash string
		if err := s.db.QueryRow(`SELECT sha256 FROM page_revisions WHERE id = ?`, oldRevision).Scan(&currentHash); err != nil {
			return pageWriteResult{}, fmt.Errorf("load current page revision: %w", err)
		}
		newHash := sha256.Sum256([]byte(content))
		if currentHash == hex.EncodeToString(newHash[:]) {
			page, err := s.readPage(path)
			if err != nil {
				return pageWriteResult{}, err
			}
			return pageWriteResult{Page: *page, Skipped: true}, nil
		}
	}

	if create {
		var err error
		pageID, err = newID("pg-")
		if err != nil {
			return pageWriteResult{}, err
		}
	}
	revisionID, err := newID("rev-")
	if err != nil {
		return pageWriteResult{}, err
	}
	journalID, err := newID("journal-")
	if err != nil {
		return pageWriteResult{}, err
	}
	newHash := sha256.Sum256([]byte(content))
	newHashText := hex.EncodeToString(newHash[:])
	target := filepath.Join(s.wikiDir, path+".md")
	stage, err := os.CreateTemp(s.wikiDir, ".page-*.tmp")
	if err != nil {
		return pageWriteResult{}, fmt.Errorf("stage page revision: %w", err)
	}
	stagePath := stage.Name()
	defer os.Remove(stagePath)
	if _, err := stage.WriteString(content); err != nil {
		stage.Close()
		return pageWriteResult{}, fmt.Errorf("write staged page revision: %w", err)
	}
	if err := stage.Sync(); err != nil {
		stage.Close()
		return pageWriteResult{}, fmt.Errorf("sync staged page revision: %w", err)
	}
	if err := stage.Close(); err != nil {
		return pageWriteResult{}, fmt.Errorf("close staged page revision: %w", err)
	}

	journalDir := filepath.Join(s.root, ".journal")
	if err := os.MkdirAll(journalDir, 0o700); err != nil {
		return pageWriteResult{}, fmt.Errorf("create journal directory: %w", err)
	}
	journal := pageFileJournal{
		Target:    relativeToRoot(s.root, target),
		Staged:    relativeToRoot(s.root, stagePath),
		NewSHA256: newHashText,
	}
	if _, err := os.Stat(target); err == nil {
		journal.Existed = true
		oldBytes, err := os.ReadFile(target)
		if err != nil {
			return pageWriteResult{}, fmt.Errorf("backup current page: %w", err)
		}
		oldHash := sha256.Sum256(oldBytes)
		journal.OldSHA256 = hex.EncodeToString(oldHash[:])
		backup, err := os.CreateTemp(journalDir, ".backup-*.tmp")
		if err != nil {
			return pageWriteResult{}, fmt.Errorf("create page backup: %w", err)
		}
		backupPath := backup.Name()
		if _, err := backup.Write(oldBytes); err != nil {
			backup.Close()
			os.Remove(backupPath)
			return pageWriteResult{}, fmt.Errorf("write page backup: %w", err)
		}
		if err := backup.Sync(); err != nil {
			backup.Close()
			os.Remove(backupPath)
			return pageWriteResult{}, fmt.Errorf("sync page backup: %w", err)
		}
		if err := backup.Close(); err != nil {
			os.Remove(backupPath)
			return pageWriteResult{}, fmt.Errorf("close page backup: %w", err)
		}
		journal.Backup = relativeToRoot(s.root, backupPath)
	} else if !errors.Is(err, os.ErrNotExist) {
		return pageWriteResult{}, fmt.Errorf("check current page file: %w", err)
	}

	payload, err := json.Marshal(journal)
	if err != nil {
		return pageWriteResult{}, fmt.Errorf("encode commit journal: %w", err)
	}
	now := utcNow()
	if _, err := s.db.Exec(`INSERT INTO commit_journal (id, run_id, action_id, state, payload_json, created_at, updated_at)
		VALUES (?, ?, ?, 'prepared', ?, ?, ?)`, journalID, nullableString(runID),
		nullableString(actionDBID(runID, actionID)), string(payload), now, now); err != nil {
		return pageWriteResult{}, fmt.Errorf("persist commit journal: %w", err)
	}

	tx, err := s.db.Begin()
	if err != nil {
		return pageWriteResult{}, s.rollbackPageCommit(journalID, journal, fmt.Errorf("begin page revision commit: %w", err))
	}
	defer tx.Rollback()
	rollback := func(cause error) error {
		_ = tx.Rollback()
		return s.rollbackPageCommit(journalID, journal, cause)
	}
	var currentID, currentRevision string
	var currentArchived int
	err = tx.QueryRow(`SELECT id, current_revision_id, archived FROM pages WHERE path = ?`, path).
		Scan(&currentID, &currentRevision, &currentArchived)
	if create {
		if err == nil {
			return pageWriteResult{}, rollback(&blockedActionError{reason: fmt.Sprintf("page %q was created while the action was being prepared", path)})
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return pageWriteResult{}, rollback(fmt.Errorf("recheck create target: %w", err))
		}
	} else {
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return pageWriteResult{}, rollback(&blockedActionError{reason: fmt.Sprintf("page %q no longer exists", path)})
			}
			return pageWriteResult{}, rollback(fmt.Errorf("recheck update target: %w", err))
		}
		if currentID != pageID || currentArchived == 1 || currentRevision != expectedRevision {
			return pageWriteResult{}, rollback(&blockedActionError{reason: fmt.Sprintf("page %q changed while the action was being prepared", path)})
		}
	}
	if err := verifyJournalCurrentFile(s.root, journal); err != nil {
		return pageWriteResult{}, rollback(err)
	}
	if err := os.Rename(stagePath, target); err != nil {
		return pageWriteResult{}, rollback(fmt.Errorf("replace page file: %w", err))
	}
	if create {
		_, err = tx.Exec(`INSERT INTO pages (id, path, title, current_revision_id, created_at)
			VALUES (?, ?, ?, NULL, ?)`, pageID, path, titleFromMarkdown(content, path), now)
		if err != nil {
			return pageWriteResult{}, rollback(fmt.Errorf("create page record: %w", err))
		}
	}
	revisionNumber := 1
	if exists {
		if err := tx.QueryRow(`SELECT COALESCE(MAX(revision), 0) + 1 FROM page_revisions WHERE page_id = ?`, pageID).Scan(&revisionNumber); err != nil {
			return pageWriteResult{}, rollback(fmt.Errorf("allocate page revision: %w", err))
		}
	}
	_, err = tx.Exec(`INSERT INTO page_revisions
		(id, page_id, revision, content, sha256, run_id, action_id, previous_revision_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		revisionID, pageID, revisionNumber, content, newHashText, nullableString(runID),
		nullableString(actionDBID(runID, actionID)), nullableString(oldRevision), now)
	if err != nil {
		return pageWriteResult{}, rollback(fmt.Errorf("record page revision: %w", err))
	}
	for _, sourceRef := range sourceRefs {
		sourceVersionID := strings.TrimPrefix(sourceRef, "source-version:")
		if _, err := tx.Exec(`INSERT INTO page_revision_sources (revision_id, source_version_id) VALUES (?, ?)`,
			revisionID, sourceVersionID); err != nil {
			return pageWriteResult{}, rollback(fmt.Errorf("link page revision to source: %w", err))
		}
	}
	if _, err := tx.Exec(`UPDATE pages SET title = ?, current_revision_id = ? WHERE id = ?`,
		titleFromMarkdown(content, path), revisionID, pageID); err != nil {
		return pageWriteResult{}, rollback(fmt.Errorf("update current page revision: %w", err))
	}
	if runID != "" && actionID != "" {
		resultJSON, err := json.Marshal(map[string]string{"path": path, "revision_id": revisionID, "sha256": newHashText})
		if err != nil {
			return pageWriteResult{}, rollback(fmt.Errorf("encode page action result: %w", err))
		}
		result, err := tx.Exec(`UPDATE maintenance_actions SET status = 'succeeded', result_json = ?
			WHERE id = ? AND status = 'planned'`, string(resultJSON), actionDBID(runID, actionID))
		if err != nil {
			return pageWriteResult{}, rollback(fmt.Errorf("complete page action: %w", err))
		}
		changed, err := result.RowsAffected()
		if err != nil || changed != 1 {
			if err == nil {
				err = fmt.Errorf("expected one planned action, updated %d", changed)
			}
			return pageWriteResult{}, rollback(fmt.Errorf("complete page action: %w", err))
		}
		if err := insertEvent(tx, runID, actionDBID(runID, actionID), "page.revision_created", map[string]string{
			"path": path, "revision_id": revisionID, "sha256": newHashText,
		}, now); err != nil {
			return pageWriteResult{}, rollback(err)
		}
	} else {
		if err := insertEvent(tx, "", "", "page.manual_revision_created", map[string]string{
			"path": path, "revision_id": revisionID, "sha256": newHashText,
		}, now); err != nil {
			return pageWriteResult{}, rollback(err)
		}
	}
	if _, err := tx.Exec(`UPDATE commit_journal SET state = 'committed', updated_at = ? WHERE id = ?`, utcNow(), journalID); err != nil {
		return pageWriteResult{}, rollback(fmt.Errorf("mark commit journal complete: %w", err))
	}
	if err := tx.Commit(); err != nil {
		return pageWriteResult{}, s.rollbackPageCommit(journalID, journal, fmt.Errorf("commit page revision: %w", err))
	}
	if journal.Backup != "" {
		_ = os.Remove(filepath.Join(s.root, journal.Backup))
	}
	page, err := s.readPage(path)
	if err != nil {
		return pageWriteResult{}, fmt.Errorf("read committed page: %w", err)
	}
	return pageWriteResult{Page: *page}, nil
}

func (s *wikiStore) rollbackPageCommit(journalID string, journal pageFileJournal, cause error) error {
	if err := s.restorePageFile(journal); err != nil {
		_ = s.updateJournalState(journalID, "recovery_required")
		return errors.Join(cause, fmt.Errorf("page rollback requires recovery: %w", err))
	}
	if err := s.updateJournalState(journalID, "rolled_back"); err != nil {
		return errors.Join(cause, fmt.Errorf("mark page rollback: %w", err))
	}
	return cause
}

func (s *wikiStore) restorePageFile(journal pageFileJournal) error {
	if len(journal.Changes) > 0 {
		for i := len(journal.Changes) - 1; i >= 0; i-- {
			if err := s.restoreSinglePageFile(journal.Changes[i]); err != nil {
				return fmt.Errorf("restore file %d: %w", i, err)
			}
		}
		return nil
	}
	return s.restoreSinglePageFile(journal)
}

func (s *wikiStore) restoreSinglePageFile(journal pageFileJournal) error {
	target, err := resolveLocalPath(s.root, journal.Target)
	if err != nil {
		return err
	}
	current, err := os.ReadFile(target)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read target during recovery: %w", err)
	}
	if err == nil {
		hash := sha256.Sum256(current)
		currentHash := hex.EncodeToString(hash[:])
		if journal.Existed && currentHash == journal.OldSHA256 {
			return nil
		}
		if !journal.Delete && currentHash != journal.NewSHA256 {
			return fmt.Errorf("target changed outside the interrupted commit; refusing to overwrite it")
		}
	}
	if journal.Existed {
		backup, err := resolveLocalPath(s.root, journal.Backup)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(backup)
		if err != nil {
			return fmt.Errorf("read page backup: %w", err)
		}
		hash := sha256.Sum256(data)
		if hex.EncodeToString(hash[:]) != journal.OldSHA256 {
			return fmt.Errorf("page backup checksum mismatch")
		}
		restore, err := os.CreateTemp(filepath.Dir(target), ".restore-*.tmp")
		if err != nil {
			return fmt.Errorf("stage page recovery: %w", err)
		}
		restorePath := restore.Name()
		defer os.Remove(restorePath)
		if _, err := restore.Write(data); err != nil {
			restore.Close()
			return fmt.Errorf("write page recovery: %w", err)
		}
		if err := restore.Sync(); err != nil {
			restore.Close()
			return fmt.Errorf("sync page recovery: %w", err)
		}
		if err := restore.Close(); err != nil {
			return fmt.Errorf("close page recovery: %w", err)
		}
		if err := os.Rename(restorePath, target); err != nil {
			return fmt.Errorf("restore previous page: %w", err)
		}
	} else if err == nil {
		if err := os.Remove(target); err != nil {
			return fmt.Errorf("remove uncommitted page: %w", err)
		}
	}
	return nil
}

func verifyJournalCurrentFile(root string, journal pageFileJournal) error {
	target, err := resolveLocalPath(root, journal.Target)
	if err != nil {
		return err
	}
	current, err := os.ReadFile(target)
	if errors.Is(err, os.ErrNotExist) {
		if journal.Existed {
			return &blockedActionError{reason: "A page file disappeared while the action was being prepared."}
		}
		return nil
	}
	if err != nil {
		return fmt.Errorf("check current page file: %w", err)
	}
	if !journal.Existed {
		return &blockedActionError{reason: "A page file appeared while the action was being prepared."}
	}
	hash := sha256.Sum256(current)
	if hex.EncodeToString(hash[:]) != journal.OldSHA256 {
		return &blockedActionError{reason: "A page file changed outside the current wiki revision."}
	}
	return nil
}

func (s *wikiStore) updateJournalState(journalID, state string) error {
	_, err := s.db.Exec(`UPDATE commit_journal SET state = ?, updated_at = ? WHERE id = ?`, state, utcNow(), journalID)
	return err
}

func (s *wikiStore) recoverPageCommits() error {
	rows, err := s.db.Query(`SELECT id, COALESCE(action_id, ''), state, payload_json FROM commit_journal
		WHERE state IN ('prepared', 'committed', 'recovery_required')`)
	if err != nil {
		return fmt.Errorf("load commit journal: %w", err)
	}
	type record struct {
		id      string
		action  string
		state   string
		payload string
	}
	var records []record
	for rows.Next() {
		var item record
		if err := rows.Scan(&item.id, &item.action, &item.state, &item.payload); err != nil {
			rows.Close()
			return fmt.Errorf("read commit journal: %w", err)
		}
		records = append(records, item)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close commit journal rows: %w", err)
	}
	for _, item := range records {
		var journal pageFileJournal
		if err := json.Unmarshal([]byte(item.payload), &journal); err != nil {
			return fmt.Errorf("decode commit journal %s: %w", item.id, err)
		}
		switch item.state {
		case "committed":
			s.cleanupJournalFiles(journal)
		case "prepared", "recovery_required":
			if err := s.restorePageFile(journal); err != nil {
				_ = s.updateJournalState(item.id, "recovery_required")
				return fmt.Errorf("recover page commit %s: %w", item.id, err)
			}
			if err := s.updateJournalState(item.id, "rolled_back"); err != nil {
				return fmt.Errorf("mark recovered commit %s: %w", item.id, err)
			}
			if item.action != "" {
				if _, err := s.db.Exec(`UPDATE maintenance_actions SET status = 'failed', error = 'Interrupted page commit was rolled back.'
					WHERE id = ? AND status = 'planned'`, item.action); err != nil {
					return fmt.Errorf("mark interrupted action: %w", err)
				}
			}
			s.cleanupJournalFiles(journal)
		}
	}
	return nil
}

func (s *wikiStore) cleanupJournalFiles(journal pageFileJournal) {
	if len(journal.Changes) > 0 {
		for _, change := range journal.Changes {
			s.cleanupJournalFiles(change)
		}
		return
	}
	if journal.Staged != "" {
		if path, err := resolveLocalPath(s.root, journal.Staged); err == nil {
			_ = os.Remove(path)
		}
	}
	if journal.Backup != "" {
		if path, err := resolveLocalPath(s.root, journal.Backup); err == nil {
			_ = os.Remove(path)
		}
	}
}

func (s *wikiStore) commitFileSet(runID, actionID string, mutations []pageFileMutation, validate func(*sql.Tx) error, update func(*sql.Tx) error) error {
	if len(mutations) == 0 {
		return fmt.Errorf("file commit has no mutations")
	}
	journalID, err := newID("journal-")
	if err != nil {
		return err
	}
	journalDir := filepath.Join(s.root, ".journal")
	if err := os.MkdirAll(journalDir, 0o700); err != nil {
		return fmt.Errorf("create journal directory: %w", err)
	}
	payload := pageFileJournal{Changes: make([]pageFileJournal, 0, len(mutations))}
	journalPersisted := false
	defer func() {
		if !journalPersisted {
			s.cleanupJournalFiles(payload)
		}
	}()
	wikiRoot, err := filepath.Abs(s.wikiDir)
	if err != nil {
		return fmt.Errorf("resolve wiki directory: %w", err)
	}
	for _, mutation := range mutations {
		target, err := filepath.Abs(mutation.Target)
		if err != nil {
			return fmt.Errorf("resolve mutation target: %w", err)
		}
		if !isWithin(wikiRoot, target) {
			return fmt.Errorf("mutation target is outside the wiki directory")
		}
		change := pageFileJournal{Target: relativeToRoot(s.root, target), Delete: mutation.Content == nil}
		oldBytes, readErr := os.ReadFile(target)
		switch {
		case readErr == nil:
			change.Existed = true
			oldHash := sha256.Sum256(oldBytes)
			change.OldSHA256 = hex.EncodeToString(oldHash[:])
		case errors.Is(readErr, os.ErrNotExist):
		default:
			return fmt.Errorf("read current file %s: %w", target, readErr)
		}
		if mutation.Content == nil && !change.Existed {
			return fmt.Errorf("cannot remove missing wiki file %s", target)
		}
		if mutation.Content != nil {
			newHash := sha256.Sum256([]byte(*mutation.Content))
			change.NewSHA256 = hex.EncodeToString(newHash[:])
			staged, err := os.CreateTemp(s.wikiDir, ".page-*.tmp")
			if err != nil {
				return fmt.Errorf("stage structural page: %w", err)
			}
			change.Staged = relativeToRoot(s.root, staged.Name())
			if _, err := staged.WriteString(*mutation.Content); err != nil {
				staged.Close()
				return fmt.Errorf("write structural page: %w", err)
			}
			if err := staged.Sync(); err != nil {
				staged.Close()
				return fmt.Errorf("sync structural page: %w", err)
			}
			if err := staged.Close(); err != nil {
				return fmt.Errorf("close structural page: %w", err)
			}
		}
		if change.Existed {
			backup, err := os.CreateTemp(journalDir, ".backup-*.tmp")
			if err != nil {
				return fmt.Errorf("create structural page backup: %w", err)
			}
			change.Backup = relativeToRoot(s.root, backup.Name())
			if _, err := backup.Write(oldBytes); err != nil {
				backup.Close()
				return fmt.Errorf("write structural page backup: %w", err)
			}
			if err := backup.Sync(); err != nil {
				backup.Close()
				return fmt.Errorf("sync structural page backup: %w", err)
			}
			if err := backup.Close(); err != nil {
				return fmt.Errorf("close structural page backup: %w", err)
			}
		}
		payload.Changes = append(payload.Changes, change)
	}
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode structural journal: %w", err)
	}
	now := utcNow()
	if _, err := s.db.Exec(`INSERT INTO commit_journal (id, run_id, action_id, state, payload_json, created_at, updated_at)
		VALUES (?, ?, ?, 'prepared', ?, ?, ?)`, journalID, nullableString(runID),
		nullableString(actionDBID(runID, actionID)), string(payloadJSON), now, now); err != nil {
		return fmt.Errorf("persist structural journal: %w", err)
	}
	journalPersisted = true
	tx, err := s.db.Begin()
	if err != nil {
		return s.rollbackPageCommit(journalID, payload, fmt.Errorf("begin structural commit: %w", err))
	}
	if validate != nil {
		if err := validate(tx); err != nil {
			tx.Rollback()
			_ = s.updateJournalState(journalID, "rolled_back")
			s.cleanupJournalFiles(payload)
			return err
		}
	}
	for _, change := range payload.Changes {
		if err := verifyJournalCurrentFile(s.root, change); err != nil {
			tx.Rollback()
			_ = s.updateJournalState(journalID, "rolled_back")
			s.cleanupJournalFiles(payload)
			return err
		}
	}
	for _, change := range payload.Changes {
		target, err := resolveLocalPath(s.root, change.Target)
		if err != nil {
			tx.Rollback()
			return s.rollbackPageCommit(journalID, payload, err)
		}
		if change.Delete {
			err = os.Remove(target)
		} else {
			staged, pathErr := resolveLocalPath(s.root, change.Staged)
			if pathErr != nil {
				tx.Rollback()
				return s.rollbackPageCommit(journalID, payload, pathErr)
			}
			err = os.Rename(staged, target)
		}
		if err != nil {
			tx.Rollback()
			return s.rollbackPageCommit(journalID, payload, fmt.Errorf("apply structural file change: %w", err))
		}
	}
	if update != nil {
		if err := update(tx); err != nil {
			tx.Rollback()
			return s.rollbackPageCommit(journalID, payload, err)
		}
	}
	if _, err := tx.Exec(`UPDATE commit_journal SET state = 'committed', updated_at = ? WHERE id = ?`, utcNow(), journalID); err != nil {
		tx.Rollback()
		return s.rollbackPageCommit(journalID, payload, fmt.Errorf("mark structural journal committed: %w", err))
	}
	if err := tx.Commit(); err != nil {
		return s.rollbackPageCommit(journalID, payload, fmt.Errorf("commit structural action: %w", err))
	}
	s.cleanupJournalFiles(payload)
	return nil
}

func resolveLocalPath(root, relative string) (string, error) {
	if relative == "" || !filepath.IsLocal(relative) {
		return "", fmt.Errorf("journal contains an unsafe local path")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("resolve journal root: %w", err)
	}
	path, err := filepath.Abs(filepath.Join(root, relative))
	if err != nil {
		return "", fmt.Errorf("resolve journal path: %w", err)
	}
	if !isWithin(root, path) {
		return "", fmt.Errorf("journal path escapes the data directory")
	}
	return path, nil
}

func isWithin(root, path string) bool {
	root, err := filepath.Abs(root)
	if err != nil {
		return false
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return false
	}
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return filepath.IsLocal(relative)
}

func relativeToRoot(root, path string) string {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return relative
}

func actionDBID(runID, actionID string) string {
	if runID == "" || actionID == "" {
		return ""
	}
	return runID + ":" + actionID
}
