package main

import (
	"strings"
	"testing"
)

func TestFollowUpInvestigationQueuesRunAndRecordsTransitions(t *testing.T) {
	store := newTestStore(t, t.TempDir())
	receipt, err := store.queueIngest("", "Research Notes", "notes.md", ".md", []byte("The source evidence."))
	if err != nil {
		t.Fatal(err)
	}
	var versionID string
	if err := store.db.QueryRow(`SELECT id FROM source_versions WHERE source_id = ?`, receipt.SourceID).Scan(&versionID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.commitPageRevision("", "", "reference-page", "# Reference\n\nCurrent wiki content.", "", nil, true); err != nil {
		t.Fatal(err)
	}
	if err := store.createFollowUps(receipt.RunID, []followUpOutput{{
		Type:           "investigation",
		Question:       "Does the evidence change the current explanation?",
		Reason:         "The source appears to qualify an existing claim.",
		SourceRefs:     []string{"source-version:" + versionID},
		PageRefs:       []string{"page:reference-page"},
		AssessmentRefs: []int{},
	}}); err != nil {
		t.Fatal(err)
	}
	if err := store.setRunState(receipt.RunID, "completed", "Source processed.", ""); err != nil {
		t.Fatal(err)
	}

	items, err := store.listFollowUps(20)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || len(items[0].Sources) != 1 || len(items[0].Pages) != 1 {
		t.Fatalf("follow-up context links were not loaded: %+v", items)
	}
	followUpID := items[0].ID

	runID, err := store.queueFollowUpInvestigation(followUpID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.queueFollowUpInvestigation(followUpID); err == nil {
		t.Fatal("expected a duplicate active investigation to be rejected")
	}
	var runStatus, runFollowUpID string
	if err := store.db.QueryRow(`SELECT status, followup_id FROM runs WHERE id = ?`, runID).
		Scan(&runStatus, &runFollowUpID); err != nil {
		t.Fatal(err)
	}
	if runStatus != "queued" || runFollowUpID != followUpID {
		t.Fatalf("unexpected investigation run state: status=%q follow-up=%q", runStatus, runFollowUpID)
	}
	if err := store.updateFollowUpStatus(followUpID, "resolved"); err != nil {
		t.Fatal(err)
	}
	if err := store.updateFollowUpStatus(followUpID, "pending"); err != nil {
		t.Fatal(err)
	}
	var transitionEvents int
	if err := store.db.QueryRow(`SELECT COUNT(*) FROM maintenance_events
		WHERE followup_id = ? AND event_type = 'followup.status_changed'`, followUpID).Scan(&transitionEvents); err != nil {
		t.Fatal(err)
	}
	if transitionEvents != 3 {
		t.Fatalf("expected investigation, resolve, and reopen events; got %d", transitionEvents)
	}

	queued, err := store.claimNextRun()
	if err != nil {
		t.Fatal(err)
	}
	if queued == nil || queued.RunID != runID || queued.FollowUpID != followUpID {
		t.Fatalf("investigation run was not claimable: %+v", queued)
	}
	instructions, pages, err := store.followUpInvestigationContext(queued.FollowUpID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(instructions, "Does the evidence change the current explanation?") ||
		len(pages) != 1 || pages[0].Slug != "reference-page" {
		t.Fatalf("investigation context missing question or referenced page: %q %+v", instructions, pages)
	}
}
