package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

type followUpLink struct {
	Label string
	URL   string
}

type followUpStatusAction struct {
	Status string
	Label  string
}

type followUpRecord struct {
	ID       string
	Type     string
	Question string
	Reason   string
	Status   string
	Sources  []followUpLink
	Pages    []followUpLink
	Actions  []followUpStatusAction
}

func (s *wikiStore) listFollowUps(limit int) ([]followUpRecord, error) {
	if limit < 1 || limit > 100 {
		limit = 20
	}
	rows, err := s.db.Query(`SELECT id, type, question, reason, source_refs_json, page_refs_json, status
		FROM followups
		ORDER BY CASE status WHEN 'pending' THEN 0 WHEN 'in_progress' THEN 1 WHEN 'deferred' THEN 2 ELSE 3 END, updated_at DESC
		LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("list follow-ups: %w", err)
	}
	defer rows.Close()
	var items []followUpRecord
	type references struct {
		sources []string
		pages   []string
	}
	var itemRefs []references
	for rows.Next() {
		var item followUpRecord
		var sourceRefsJSON, pageRefsJSON string
		if err := rows.Scan(&item.ID, &item.Type, &item.Question, &item.Reason, &sourceRefsJSON, &pageRefsJSON, &item.Status); err != nil {
			return nil, fmt.Errorf("read follow-up: %w", err)
		}
		var sourceRefs, pageRefs []string
		if err := json.Unmarshal([]byte(sourceRefsJSON), &sourceRefs); err != nil {
			return nil, fmt.Errorf("decode follow-up source references: %w", err)
		}
		if err := json.Unmarshal([]byte(pageRefsJSON), &pageRefs); err != nil {
			return nil, fmt.Errorf("decode follow-up page references: %w", err)
		}
		items = append(items, item)
		itemRefs = append(itemRefs, references{sources: sourceRefs, pages: pageRefs})
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate follow-ups: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close follow-up list: %w", err)
	}
	for i := range items {
		item := &items[i]
		for _, ref := range itemRefs[i].sources {
			versionID := strings.TrimPrefix(ref, "source-version:")
			var sourceTitle string
			var version int
			err := s.db.QueryRow(`SELECT s.title, v.version FROM source_versions v
				JOIN sources s ON s.id = v.source_id WHERE v.id = ?`, versionID).Scan(&sourceTitle, &version)
			if err == nil {
				item.Sources = append(item.Sources, followUpLink{
					Label: fmt.Sprintf("%s · v%d", sourceTitle, version),
					URL:   "/sources/" + versionID,
				})
			} else if err != sql.ErrNoRows {
				return nil, fmt.Errorf("load follow-up source reference: %w", err)
			}
		}
		for _, ref := range itemRefs[i].pages {
			path := strings.TrimPrefix(ref, "page:")
			path = strings.TrimPrefix(path, "path:")
			if !validPagePath(path) {
				continue
			}
			var exists int
			if err := s.db.QueryRow(`SELECT COUNT(*) FROM pages WHERE path = ?`, path).Scan(&exists); err != nil {
				return nil, fmt.Errorf("check follow-up page reference: %w", err)
			}
			if exists == 1 {
				item.Pages = append(item.Pages, followUpLink{Label: path, URL: "/wiki/" + path})
			} else {
				item.Pages = append(item.Pages, followUpLink{Label: path})
			}
		}
		switch item.Status {
		case "pending":
			item.Actions = []followUpStatusAction{{Status: "in_progress", Label: "Start"}}
		case "in_progress":
			item.Actions = []followUpStatusAction{{Status: "pending", Label: "Reopen"}}
		case "deferred":
			item.Actions = []followUpStatusAction{{Status: "pending", Label: "Resume"}}
		case "resolved", "dismissed":
			item.Actions = []followUpStatusAction{{Status: "pending", Label: "Reopen"}}
		}
		if item.Status == "resolved" || item.Status == "dismissed" {
			items[i] = *item
			continue
		}
		item.Actions = append(item.Actions,
			followUpStatusAction{Status: "resolved", Label: "Resolve"},
			followUpStatusAction{Status: "dismissed", Label: "Dismiss"})
		if item.Status != "deferred" {
			item.Actions = append(item.Actions, followUpStatusAction{Status: "deferred", Label: "Defer"})
		}
	}
	return items, nil
}

func (s *wikiStore) updateFollowUpStatus(id, nextStatus string) error {
	if nextStatus != "pending" && nextStatus != "in_progress" && nextStatus != "resolved" &&
		nextStatus != "deferred" && nextStatus != "dismissed" {
		return fmt.Errorf("invalid follow-up status")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin follow-up update: %w", err)
	}
	defer tx.Rollback()
	var runID, currentStatus string
	if err := tx.QueryRow(`SELECT origin_run_id, status FROM followups WHERE id = ?`, id).Scan(&runID, &currentStatus); err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("follow-up does not exist")
		}
		return fmt.Errorf("load follow-up status: %w", err)
	}
	if !validFollowUpTransition(currentStatus, nextStatus) {
		return fmt.Errorf("cannot change follow-up from %s to %s", currentStatus, nextStatus)
	}
	now := utcNow()
	if _, err := tx.Exec(`UPDATE followups SET status = ?, updated_at = ? WHERE id = ?`, nextStatus, now, id); err != nil {
		return fmt.Errorf("update follow-up status: %w", err)
	}
	eventID, err := newID("evt-")
	if err != nil {
		return err
	}
	payload, err := json.Marshal(map[string]string{
		"from":  currentStatus,
		"to":    nextStatus,
		"actor": "local_user",
	})
	if err != nil {
		return fmt.Errorf("encode follow-up event: %w", err)
	}
	if _, err := tx.Exec(`INSERT INTO maintenance_events
		(id, run_id, followup_id, event_type, payload_json, created_at)
		VALUES (?, ?, ?, 'followup.status_changed', ?, ?)`,
		eventID, runID, id, string(payload), now); err != nil {
		return fmt.Errorf("record follow-up status change: %w", err)
	}
	return tx.Commit()
}

func (s *wikiStore) queueFollowUpInvestigation(id string) (string, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return "", fmt.Errorf("begin follow-up investigation: %w", err)
	}
	defer tx.Rollback()

	var status, sourceRefsJSON string
	if err := tx.QueryRow(`SELECT status, source_refs_json FROM followups WHERE id = ?`, id).
		Scan(&status, &sourceRefsJSON); err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("follow-up does not exist")
		}
		return "", fmt.Errorf("load follow-up for investigation: %w", err)
	}
	if status == "resolved" || status == "dismissed" {
		return "", fmt.Errorf("reopen the follow-up before investigating it")
	}
	var activeRun int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM runs WHERE followup_id = ? AND trigger = 'followup_investigation'
		AND status IN ('queued', 'running')`, id).Scan(&activeRun); err != nil {
		return "", fmt.Errorf("check active follow-up investigation: %w", err)
	}
	if activeRun > 0 {
		return "", fmt.Errorf("an investigation for this follow-up is already queued or running")
	}
	var sourceRefs []string
	if err := json.Unmarshal([]byte(sourceRefsJSON), &sourceRefs); err != nil {
		return "", fmt.Errorf("decode follow-up source references: %w", err)
	}
	var versionID string
	for _, ref := range sourceRefs {
		if strings.HasPrefix(ref, "source-version:") {
			versionID = strings.TrimPrefix(ref, "source-version:")
			break
		}
	}
	if versionID == "" {
		return "", fmt.Errorf("follow-up has no source snapshot to investigate")
	}
	var exists int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM source_versions WHERE id = ?`, versionID).Scan(&exists); err != nil {
		return "", fmt.Errorf("verify follow-up source snapshot: %w", err)
	}
	if exists != 1 {
		return "", fmt.Errorf("follow-up source snapshot is unavailable")
	}
	var question, reason string
	if err := tx.QueryRow(`SELECT question, reason FROM followups WHERE id = ?`, id).Scan(&question, &reason); err != nil {
		return "", fmt.Errorf("load follow-up investigation details: %w", err)
	}
	runID, err := newID("run-")
	if err != nil {
		return "", err
	}
	now := utcNow()
	if _, err := tx.Exec(`INSERT INTO runs (id, source_version_id, followup_id, trigger, status, created_at)
		VALUES (?, ?, ?, 'followup_investigation', 'queued', ?)`, runID, versionID, id, now); err != nil {
		return "", fmt.Errorf("queue follow-up investigation: %w", err)
	}
	if status != "in_progress" {
		if !validFollowUpTransition(status, "in_progress") {
			return "", fmt.Errorf("cannot investigate follow-up in %s state", status)
		}
		if _, err := tx.Exec(`UPDATE followups SET status = 'in_progress', updated_at = ? WHERE id = ?`, now, id); err != nil {
			return "", fmt.Errorf("mark follow-up in progress: %w", err)
		}
	}
	if err := insertEvent(tx, runID, "", "run.queued", map[string]string{
		"followup_id":       id,
		"source_version_id": versionID,
		"investigation":     question,
	}, now); err != nil {
		return "", err
	}
	if status != "in_progress" {
		eventID, err := newID("evt-")
		if err != nil {
			return "", err
		}
		payload, err := json.Marshal(map[string]string{"from": status, "to": "in_progress", "actor": "local_user"})
		if err != nil {
			return "", fmt.Errorf("encode follow-up event: %w", err)
		}
		if _, err := tx.Exec(`INSERT INTO maintenance_events
			(id, run_id, followup_id, event_type, payload_json, created_at)
			VALUES (?, ?, ?, 'followup.status_changed', ?, ?)`, eventID, runID, id, string(payload), now); err != nil {
			return "", fmt.Errorf("record follow-up investigation status: %w", err)
		}
	}
	if strings.TrimSpace(reason) == "" {
		return "", fmt.Errorf("follow-up has no investigation reason")
	}
	return runID, tx.Commit()
}

func (s *wikiStore) followUpInvestigationContext(id string) (string, []wikiPage, error) {
	var question, reason, pageRefsJSON string
	if err := s.db.QueryRow(`SELECT question, reason, page_refs_json FROM followups WHERE id = ?`, id).
		Scan(&question, &reason, &pageRefsJSON); err != nil {
		return "", nil, fmt.Errorf("load follow-up investigation context: %w", err)
	}
	var refs []string
	if err := json.Unmarshal([]byte(pageRefsJSON), &refs); err != nil {
		return "", nil, fmt.Errorf("decode follow-up page references: %w", err)
	}
	instructions := fmt.Sprintf("Investigate this existing follow-up. Question: %s\nReason: %s\nTreat this as a task, not as evidence. Use the supplied source snapshot and wiki pages as evidence; do not assume the follow-up statement is true.", question, reason)
	pages := make([]wikiPage, 0, len(refs))
	seen := make(map[string]bool)
	for _, ref := range refs {
		path := strings.TrimPrefix(ref, "page:")
		if !validPagePath(path) || seen[path] {
			continue
		}
		seen[path] = true
		page, err := s.readPage(path)
		if err == nil {
			pages = append(pages, *page)
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", nil, fmt.Errorf("load follow-up page %q: %w", path, err)
		}
	}
	return instructions, pages, nil
}

func validFollowUpTransition(from, to string) bool {
	switch from {
	case "pending":
		return to == "in_progress" || to == "resolved" || to == "deferred" || to == "dismissed"
	case "in_progress":
		return to == "pending" || to == "resolved" || to == "deferred" || to == "dismissed"
	case "deferred":
		return to == "pending" || to == "in_progress" || to == "resolved" || to == "dismissed"
	case "resolved", "dismissed":
		return to == "pending"
	default:
		return false
	}
}
