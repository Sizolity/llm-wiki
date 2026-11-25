package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenamePageRewritesKnownLinksAndRetainsRevisionHistory(t *testing.T) {
	root := t.TempDir()
	wikiDir := filepath.Join(root, "wiki")
	if err := os.MkdirAll(wikiDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wikiDir, "old-name.md"), []byte("# Old name\n\nOriginal page."), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wikiDir, "home.md"), []byte("# Home\n\n[[old-name]] and [details](old-name.md#history)."), 0o644); err != nil {
		t.Fatal(err)
	}
	store := newTestStore(t, root)
	receipt, err := store.queueIngest("", "Rename request", "rename.txt", ".txt", []byte("The old-name page should be renamed."))
	if err != nil {
		t.Fatal(err)
	}
	queued, err := store.claimNextRun()
	if err != nil {
		t.Fatal(err)
	}
	a := &app{store: store, llm: renamePageTestLLM{}}
	a.processMaintenanceRun(context.Background(), queued)

	renamed, err := store.readPage("new-name")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(renamed.Body, "Original page.") {
		t.Fatalf("renamed page lost its content: %q", renamed.Body)
	}
	if _, err := store.readPage("old-name"); err == nil {
		t.Fatal("old path should not remain as an alias")
	}
	home, err := store.readPage("home")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(home.Body, "[[new-name]]") || !strings.Contains(home.Body, "new-name.md#history") {
		t.Fatalf("known inbound links were not rewritten: %q", home.Body)
	}
	if renamed.RevisionID == "" {
		t.Fatal("rename should create a new page revision")
	}
	runs, err := store.listRuns(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || runs[0].ID != receipt.RunID || runs[0].Status != "completed" {
		t.Fatalf("unexpected rename run: %+v", runs)
	}
}

func TestMergeArchivesSourceAndRewritesInboundLinks(t *testing.T) {
	root := t.TempDir()
	wikiDir := filepath.Join(root, "wiki")
	if err := os.MkdirAll(wikiDir, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"alpha-topic.md":    "# Alpha topic\n\nSource material.",
		"combined-topic.md": "# Combined topic\n\nExisting target.",
		"home.md":           "# Home\n\nSee [Alpha](alpha-topic.md).",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(wikiDir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	store := newTestStore(t, root)
	receipt, err := store.queueIngest("", "Merge request", "merge.txt", ".txt", []byte("Combine the alpha-topic with the combined-topic."))
	if err != nil {
		t.Fatal(err)
	}
	queued, err := store.claimNextRun()
	if err != nil {
		t.Fatal(err)
	}
	a := &app{store: store, llm: mergePagesTestLLM{}}
	a.processMaintenanceRun(context.Background(), queued)

	source, err := store.readPage("alpha-topic")
	if err != nil {
		t.Fatal(err)
	}
	if !source.Archived {
		t.Fatal("merge source should remain directly accessible as archived")
	}
	pages, err := store.listPages()
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range pages {
		if page.Slug == "alpha-topic" {
			t.Fatal("archived source should be hidden from the normal page list")
		}
	}
	target, err := store.readPage("combined-topic")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(target.Body, "Merged knowledge.") {
		t.Fatalf("merge target did not receive merged content: %q", target.Body)
	}
	home, err := store.readPage("home")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(home.Body, "combined-topic.md") {
		t.Fatalf("inbound link was not rewritten: %q", home.Body)
	}
	runs, err := store.listRuns(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || runs[0].ID != receipt.RunID || runs[0].Status != "completed" {
		t.Fatalf("unexpected merge run: %+v", runs)
	}
}

type renamePageTestLLM struct{}

func (renamePageTestLLM) buildMaintenancePlan(_ context.Context, _ string, _ []byte, _ string, _ string, pages []wikiPage) (maintenancePlan, error) {
	for _, page := range pages {
		if page.Slug == "old-name" {
			input, err := json.Marshal(actionInput{
				PageRef:         "page:old-name",
				BaseRevisionRef: "revision:" + page.RevisionID,
				NewPath:         "new-name",
			})
			if err != nil {
				return maintenancePlan{}, err
			}
			return testPlan("renamed the page", "rename", "rename_page", input), nil
		}
	}
	return maintenancePlan{}, os.ErrNotExist
}

func (renamePageTestLLM) answer(context.Context, string, string) (string, error) {
	return "", nil
}

type mergePagesTestLLM struct{}

func (mergePagesTestLLM) buildMaintenancePlan(_ context.Context, _ string, _ []byte, sourceRef, _ string, pages []wikiPage) (maintenancePlan, error) {
	var source, target *wikiPage
	for i := range pages {
		switch pages[i].Slug {
		case "alpha-topic":
			source = &pages[i]
		case "combined-topic":
			target = &pages[i]
		}
	}
	if source == nil || target == nil {
		return maintenancePlan{}, os.ErrNotExist
	}
	input, err := json.Marshal(actionInput{
		SourcePageRef:         "page:" + source.Slug,
		SourceBaseRevisionRef: "revision:" + source.RevisionID,
		TargetPageRef:         "page:" + target.Slug,
		TargetBaseRevisionRef: "revision:" + target.RevisionID,
		Content:               "# Combined topic\n\nMerged knowledge.",
		SourceRefs:            []string{sourceRef},
	})
	if err != nil {
		return maintenancePlan{}, err
	}
	return testPlan("merged the source page", "merge", "merge_pages", input), nil
}

func (mergePagesTestLLM) answer(context.Context, string, string) (string, error) {
	return "", nil
}

func testPlan(summary, actionID, actionType string, input json.RawMessage) maintenancePlan {
	return maintenancePlan{
		Analysis: planAnalysis{
			Summary:            summary,
			Assessments:        []assessmentOutput{},
			FollowUpCandidates: []followUpOutput{},
		},
		Actions: []maintenanceAction{{
			ID:        actionID,
			Type:      actionType,
			DependsOn: []string{},
			Input:     input,
		}},
	}
}
