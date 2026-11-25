package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (s *wikiStore) saveRunPlan(runID, sourceVersionID string, plan maintenancePlan) error {
	analysisJSON, err := json.Marshal(plan.Analysis)
	if err != nil {
		return fmt.Errorf("encode run analysis: %w", err)
	}
	followupsJSON, err := json.Marshal(plan.Analysis.FollowUpCandidates)
	if err != nil {
		return fmt.Errorf("encode follow-up candidates: %w", err)
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin run plan persistence: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`INSERT INTO run_plans (run_id, analysis_json, followup_candidates_json, created_at)
		VALUES (?, ?, ?, ?)`, runID, string(analysisJSON), string(followupsJSON), utcNow()); err != nil {
		return fmt.Errorf("persist run plan: %w", err)
	}
	for _, assessment := range plan.Analysis.Assessments {
		id, err := newID("asmt-")
		if err != nil {
			return err
		}
		sourceRefs, _ := json.Marshal(assessment.SourceRefs)
		relations, _ := json.Marshal(assessment.Relations)
		observations, _ := json.Marshal(assessment.Observations)
		evidenceRefs, _ := json.Marshal(assessment.EvidenceRefs)
		if _, err := tx.Exec(`INSERT INTO assessments
			(id, run_id, source_refs_json, page_ref, relations_json, observations_json, evidence_refs_json, summary)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			id, runID, string(sourceRefs), assessment.PageRef, string(relations), string(observations),
			string(evidenceRefs), assessment.Summary); err != nil {
			return fmt.Errorf("persist assessment: %w", err)
		}
	}
	for sequence, action := range plan.Actions {
		id := runID + ":" + action.ID
		input := strings.TrimSpace(string(action.Input))
		if _, err := tx.Exec(`INSERT INTO maintenance_actions
			(id, run_id, sequence, type, input_json, status)
			VALUES (?, ?, ?, ?, ?, 'planned')`, id, runID, sequence+1, action.Type, input); err != nil {
			return fmt.Errorf("persist action %q: %w", action.ID, err)
		}
	}
	if err := insertEvent(tx, runID, "", "run.plan_validated", map[string]int{
		"actions":     len(plan.Actions),
		"assessments": len(plan.Analysis.Assessments),
	}, utcNow()); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *wikiStore) updateAction(runID, actionID, status, message string, result any) error {
	resultJSON := ""
	if result != nil {
		encoded, err := json.Marshal(result)
		if err != nil {
			return fmt.Errorf("encode action result: %w", err)
		}
		resultJSON = string(encoded)
	}
	id := runID + ":" + actionID
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin action update: %w", err)
	}
	defer tx.Rollback()
	update, err := tx.Exec(`UPDATE maintenance_actions
		SET status = ?, error = ?, result_json = ?
		WHERE id = ? AND run_id = ? AND status IN ('planned', 'blocked', 'failed')`,
		status, message, resultJSON, id, runID)
	if err != nil {
		return fmt.Errorf("update action status: %w", err)
	}
	changed, err := update.RowsAffected()
	if err != nil {
		return fmt.Errorf("check action update: %w", err)
	}
	if changed != 1 {
		return fmt.Errorf("action %q is not in an updateable state", actionID)
	}
	if err := insertEvent(tx, runID, id, "action."+status, map[string]string{
		"message": message,
	}, utcNow()); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *wikiStore) createFollowUps(runID string, followups []followUpOutput) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin follow-up creation: %w", err)
	}
	defer tx.Rollback()
	for _, followup := range followups {
		id, err := newID("fu-")
		if err != nil {
			return err
		}
		sourceRefs, _ := json.Marshal(followup.SourceRefs)
		pageRefs, _ := json.Marshal(followup.PageRefs)
		assessmentRefs, _ := json.Marshal(followup.AssessmentRefs)
		now := utcNow()
		if _, err := tx.Exec(`INSERT INTO followups
			(id, origin_run_id, type, question, reason, source_refs_json, page_refs_json, assessment_refs_json, status, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'pending', ?, ?)`,
			id, runID, followup.Type, followup.Question, followup.Reason,
			string(sourceRefs), string(pageRefs), string(assessmentRefs), now, now); err != nil {
			return fmt.Errorf("create follow-up: %w", err)
		}
		if err := insertEvent(tx, runID, "", "followup.created", map[string]string{
			"followup_id": id,
			"type":        followup.Type,
		}, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *wikiStore) getCurrentPageByRef(pageRef string) (*wikiPage, error) {
	const prefix = "page:"
	if !strings.HasPrefix(pageRef, prefix) {
		return nil, fmt.Errorf("invalid page reference")
	}
	return s.readPage(strings.TrimPrefix(pageRef, prefix))
}

func (s *wikiStore) markInterruptedRuns() error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin interrupted-run recovery: %w", err)
	}
	defer tx.Rollback()
	rows, err := tx.Query(`SELECT id FROM runs WHERE status = 'running'`)
	if err != nil {
		return fmt.Errorf("find interrupted runs: %w", err)
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return fmt.Errorf("read interrupted run: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close interrupted-run rows: %w", err)
	}
	for _, id := range ids {
		if _, err := tx.Exec(`UPDATE runs SET status = 'failed', error = 'Process stopped before the run completed.', finished_at = ?
			WHERE id = ?`, utcNow(), id); err != nil {
			return fmt.Errorf("mark interrupted run %s: %w", id, err)
		}
		if err := insertEvent(tx, id, "", "run.interrupted", map[string]string{"recovery": "manual_retry_required"}, utcNow()); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *wikiStore) cleanupSourceSnapshots() error {
	rows, err := s.db.Query(`SELECT filename FROM source_versions`)
	if err != nil {
		return fmt.Errorf("list registered source snapshots: %w", err)
	}
	registered := make(map[string]bool)
	for rows.Next() {
		var filename string
		if err := rows.Scan(&filename); err != nil {
			rows.Close()
			return fmt.Errorf("read registered source snapshot: %w", err)
		}
		registered[filename] = true
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close source snapshot rows: %w", err)
	}
	entries, err := os.ReadDir(s.rawDir)
	if err != nil {
		return fmt.Errorf("read source snapshot directory: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, ".source-") && strings.HasSuffix(name, ".tmp") {
			if err := os.Remove(filepath.Join(s.rawDir, name)); err != nil {
				return fmt.Errorf("remove orphan source temporary file %q: %w", name, err)
			}
			continue
		}
		if strings.HasPrefix(name, "sv-") && !registered[name] {
			if err := os.Remove(filepath.Join(s.rawDir, name)); err != nil {
				return fmt.Errorf("remove orphan source snapshot %q: %w", name, err)
			}
		}
	}
	return nil
}

func (s *wikiStore) hasValidRun(runID string) (bool, error) {
	var status string
	err := s.db.QueryRow(`SELECT status FROM runs WHERE id = ?`, runID).Scan(&status)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return status == "running", nil
}
