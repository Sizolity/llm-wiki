package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestNewWikiStoreImportsMarkdownPageRevision(t *testing.T) {
	root := t.TempDir()
	wikiDir := filepath.Join(root, "wiki")
	if err := os.MkdirAll(wikiDir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "# Research Notes\n\nA durable page body."
	if err := os.WriteFile(filepath.Join(wikiDir, "research-notes.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	store := newTestStore(t, root)
	page, err := store.readPage("research-notes")
	if err != nil {
		t.Fatal(err)
	}
	if page.Title != "Research Notes" || page.Body != content || page.RevisionID == "" {
		t.Fatalf("page was not imported with an initial revision: %+v", page)
	}
	pages, err := store.listPages()
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 1 || pages[0].Slug != "research-notes" {
		t.Fatalf("expected imported page in listing, got %+v", pages)
	}
}

func TestReadPageRejectsPathTraversal(t *testing.T) {
	store := newTestStore(t, t.TempDir())
	if _, err := store.readPage("../outside"); err == nil {
		t.Fatal("expected path traversal slug to be rejected")
	}
}

func TestQueueIngestDeduplicatesWithinSource(t *testing.T) {
	store := newTestStore(t, t.TempDir())
	content := []byte("# Notes\n\nThe source content.")
	first, err := store.queueIngest("", "Research Notes", "notes.md", ".md", content)
	if err != nil {
		t.Fatal(err)
	}
	if first.Status != "queued" || first.Version != 1 {
		t.Fatalf("unexpected first receipt: %+v", first)
	}

	duplicate, err := store.queueIngest(first.SourceID, "ignored title", "renamed.md", ".md", content)
	if err != nil {
		t.Fatal(err)
	}
	if duplicate.Status != "skipped_duplicate" || duplicate.SourceID != first.SourceID || duplicate.Version != 1 {
		t.Fatalf("unexpected duplicate receipt: %+v", duplicate)
	}

	sources, err := store.listSources()
	if err != nil {
		t.Fatal(err)
	}
	if len(sources) != 1 || sources[0].Versions != 1 {
		t.Fatalf("expected one source version, got %+v", sources)
	}

	runs, err := store.listRuns(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 2 {
		t.Fatalf("expected queued and duplicate runs, got %+v", runs)
	}
	statuses := map[string]bool{}
	for _, run := range runs {
		statuses[run.Status] = true
	}
	if !statuses["queued"] || !statuses["skipped_duplicate"] {
		t.Fatalf("unexpected run states: %+v", statuses)
	}
}

func TestMaintenanceWorkerCreatesPageAndRevisionFromQueuedSource(t *testing.T) {
	store := newTestStore(t, t.TempDir())
	receipt, err := store.queueIngest("", "Research Notes", "notes.md", ".md", []byte("A source with reusable knowledge."))
	if err != nil {
		t.Fatal(err)
	}
	queued, err := store.claimNextRun()
	if err != nil {
		t.Fatal(err)
	}
	if queued == nil || queued.RunID != receipt.RunID {
		t.Fatalf("expected queued run %q, got %+v", receipt.RunID, queued)
	}

	a := &app{store: store, llm: createPageTestLLM{}}
	a.processMaintenanceRun(context.Background(), queued)

	runs, err := store.listRuns(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || runs[0].Status != "completed" {
		t.Fatalf("expected completed run, got %+v", runs)
	}
	page, err := store.readPage("reusable-knowledge")
	if err != nil {
		t.Fatal(err)
	}
	if page.RevisionID == "" || page.Body != "# Reusable knowledge\n\nA maintained note.\n" {
		t.Fatalf("unexpected created page: %+v", page)
	}
	var linkedSources int
	if err := store.db.QueryRow(`SELECT COUNT(*) FROM page_revision_sources WHERE revision_id = ?`, page.RevisionID).
		Scan(&linkedSources); err != nil {
		t.Fatal(err)
	}
	if linkedSources != 1 {
		t.Fatalf("expected revision linked to source, got %d links", linkedSources)
	}
}

func TestPageRevisionRejectsStaleBaseWithoutOverwriting(t *testing.T) {
	root := t.TempDir()
	wikiDir := filepath.Join(root, "wiki")
	if err := os.MkdirAll(wikiDir, 0o755); err != nil {
		t.Fatal(err)
	}
	original := "# Topic\n\nOriginal content."
	if err := os.WriteFile(filepath.Join(wikiDir, "topic.md"), []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	store := newTestStore(t, root)
	page, err := store.readPage("topic")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.commitPageRevision("", "", "topic", "# Topic\n\nUpdated content.", page.RevisionID, nil, false); err != nil {
		t.Fatal(err)
	}
	updated, err := store.readPage("topic")
	if err != nil {
		t.Fatal(err)
	}
	if updated.RevisionID == page.RevisionID {
		t.Fatal("expected a new page revision")
	}
	_, err = store.commitPageRevision("", "", "topic", "# Topic\n\nStale overwrite.", page.RevisionID, nil, false)
	var blocked *blockedActionError
	if !errors.As(err, &blocked) {
		t.Fatalf("expected stale update to be blocked, got %v", err)
	}
	current, err := store.readPage("topic")
	if err != nil {
		t.Fatal(err)
	}
	if current.Body != "# Topic\n\nUpdated content." {
		t.Fatalf("stale update overwrote current content: %q", current.Body)
	}
}

func TestManualPageRevisionIsRecordedWithoutRun(t *testing.T) {
	root := t.TempDir()
	wikiDir := filepath.Join(root, "wiki")
	if err := os.MkdirAll(wikiDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wikiDir, "topic.md"), []byte("# Topic\n\nOriginal."), 0o644); err != nil {
		t.Fatal(err)
	}
	store := newTestStore(t, root)
	page, err := store.readPage("topic")
	if err != nil {
		t.Fatal(err)
	}
	result, err := store.commitPageRevision("", "", "topic", "# Topic\n\nEdited by hand.", page.RevisionID, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if result.Page.Revision != 2 || result.Page.Body != "# Topic\n\nEdited by hand." {
		t.Fatalf("unexpected manual revision: %+v", result.Page)
	}
	var events, runLinks int
	if err := store.db.QueryRow(`SELECT COUNT(*), COUNT(run_id) FROM maintenance_events
		WHERE event_type = 'page.manual_revision_created'`).Scan(&events, &runLinks); err != nil {
		t.Fatal(err)
	}
	if events != 1 || runLinks != 0 {
		t.Fatalf("manual revision event should be recorded without a run, got events=%d run_links=%d", events, runLinks)
	}
}

func TestSourceVersionKeepsOriginalFilenameAndVerifiesSnapshot(t *testing.T) {
	store := newTestStore(t, t.TempDir())
	content := []byte("# Source")
	receipt, err := store.queueIngest("", "Research Notes", "notes.original.md", ".md", content)
	if err != nil {
		t.Fatal(err)
	}
	var versionID string
	if err := store.db.QueryRow(`SELECT id FROM source_versions WHERE source_id = ?`, receipt.SourceID).Scan(&versionID); err != nil {
		t.Fatal(err)
	}
	version, snapshot, err := store.readSourceVersion(versionID)
	if err != nil {
		t.Fatal(err)
	}
	if version.OriginalFilename != "notes.original.md" || string(snapshot) != string(content) {
		t.Fatalf("unexpected source snapshot: %+v %q", version, snapshot)
	}
	if err := os.WriteFile(filepath.Join(store.rawDir, version.Filename), []byte("tampered"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.readSourceVersion(versionID); err == nil {
		t.Fatal("expected snapshot checksum mismatch")
	}
}

func newTestStore(t *testing.T, root string) *wikiStore {
	t.Helper()
	store, err := newWikiStore(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.close(); err != nil {
			t.Errorf("close store: %v", err)
		}
	})
	return store
}

type createPageTestLLM struct{}

func (createPageTestLLM) buildMaintenancePlan(_ context.Context, _ string, _ []byte, sourceRef, _ string, _ []wikiPage) (maintenancePlan, error) {
	input, err := json.Marshal(actionInput{
		Path:       "reusable-knowledge",
		Content:    "# Reusable knowledge\n\nA maintained note.\n",
		SourceRefs: []string{sourceRef},
	})
	if err != nil {
		return maintenancePlan{}, err
	}
	return maintenancePlan{
		Analysis: planAnalysis{
			Summary:            "Created a reusable wiki page.",
			Assessments:        []assessmentOutput{},
			FollowUpCandidates: []followUpOutput{},
		},
		Actions: []maintenanceAction{{
			ID:        "create-page",
			Type:      "create_page",
			DependsOn: []string{},
			Input:     input,
		}},
	}, nil
}

func (createPageTestLLM) answer(context.Context, string, string) (string, error) {
	return "", nil
}
