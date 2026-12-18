package workspace_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"karo/internal/git"
	"karo/internal/workspace"
	"karo/wiki"
)

func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skipf("git executable unavailable: %v", err)
	}
}

func newWorkspace(t *testing.T) (*workspace.Workspace, string) {
	t.Helper()
	requireGit(t)
	dir := t.TempDir()
	ws, err := workspace.Init(context.Background(), dir)
	if err != nil {
		t.Fatalf("workspace.Init: %v", err)
	}
	t.Cleanup(ws.Close)
	return ws, dir
}

func TestWorkspacePageLifecycle(t *testing.T) {
	ctx := context.Background()
	ws, dir := newWorkspace(t)
	if err := os.MkdirAll(filepath.Join(dir, "sources"), 0o755); err != nil {
		t.Fatalf("mkdir sources: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sources", "doc.pdf"), []byte("pdf"), 0o644); err != nil {
		t.Fatalf("write source: %v", err)
	}

	targetRaw := []byte("<!-- wiki-meta\nid: pg_target\n-->\n# Target\n\n## 概述\n")
	if _, err := wiki.CreatePage(ctx, ws, "wiki/target.md", targetRaw, "rev-target-1", ws); err != nil {
		t.Fatalf("CreatePage target: %v", err)
	}
	homeRaw := []byte("<!-- wiki-meta\nid: pg_home\n-->\n# Home\n\n[目标][p-target] [锚点][p-target-anchor] [来源][c-doc]\n\n[p-target]: ./target.md\n[p-target-anchor]: ./target.md#概述\n[c-doc]: ../sources/doc.pdf\n")
	created, err := wiki.CreatePage(ctx, ws, "wiki/home.md", homeRaw, "rev-home-1", ws)
	if err != nil {
		t.Fatalf("CreatePage home: %v", err)
	}
	if created.Page.ID() != "pg_home" || created.Revision.ID() != "rev-home-1" || len(created.Diagnostics) != 0 {
		t.Fatalf("created = %+v", created)
	}

	read, err := wiki.ReadPage(ctx, ws, "wiki/home.md")
	if err != nil {
		t.Fatalf("ReadPage home: %v", err)
	}
	if read.Page.ID() != "pg_home" || read.Page.Current() != "rev-home-1" || read.Page.Path() != "wiki/home.md" {
		t.Fatalf("read page = %+v", read.Page)
	}
	if len(read.Relationships) != 1 || read.Relationships[0].To() != "pg_target" {
		t.Fatalf("relationships = %+v", read.Relationships)
	}
	if cites := read.Revision.Citations(); len(cites) != 1 || cites[0].Source() != "sources/doc.pdf" {
		t.Fatalf("citations = %+v", cites)
	}
	onDisk, err := os.ReadFile(filepath.Join(dir, "wiki", "home.md"))
	if err != nil || string(onDisk) != string(homeRaw) {
		t.Fatalf("worktree page = %q, %v", onDisk, err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".wiki")); !os.IsNotExist(err) {
		t.Fatalf("workspace must not create .wiki metadata directory: %v", err)
	}

	if id, ok := ws.PageByPath("wiki/home.md"); !ok || id != "pg_home" {
		t.Fatalf("PageByPath = %q, %v", id, ok)
	}
	if kind, ok := ws.FileKind("sources/doc.pdf"); !ok || kind != wiki.FileSource {
		t.Fatalf("FileKind source = %q, %v", kind, ok)
	}
	if kind, ok := ws.FileKind("other.bin"); ok || kind != "" {
		t.Fatalf("FileKind missing = %q, %v", kind, ok)
	}
	if !ws.HasAnchor("pg_target", "概述") || ws.HasAnchor("pg_target", "missing") {
		t.Fatalf("HasAnchor mismatch")
	}

	if _, err := wiki.CreatePage(ctx, ws, "wiki/home.md", []byte("<!-- wiki-meta\nid: pg_other\n-->\n# Other\n"), "rev-x", ws); !errors.Is(err, wiki.ErrPathTaken) {
		t.Fatalf("create on taken path err = %v", err)
	}
	if _, err := wiki.RevisePage(ctx, ws, "wiki/home.md", "rev-wrong", []byte("<!-- wiki-meta\nid: pg_home\n-->\n# Wrong\n"), "rev-bad", ws); !errors.Is(err, wiki.ErrStale) {
		t.Fatalf("stale revise err = %v", err)
	}

	homeRaw2 := []byte("<!-- wiki-meta\nid: pg_home\n-->\n# Home v2\n\n[目标][p-target]\n\n[p-target]: ./target.md\n")
	if _, err := wiki.RevisePage(ctx, ws, "wiki/home.md", "rev-home-1", homeRaw2, "rev-home-2", ws); err != nil {
		t.Fatalf("RevisePage: %v", err)
	}
	read, err = wiki.ReadPage(ctx, ws, "wiki/home.md")
	if err != nil || read.Page.Current() != "rev-home-2" || read.Revision.Content().String() != string(homeRaw2) || len(read.Revision.Citations()) != 0 {
		t.Fatalf("revised read = %+v, %v", read, err)
	}
	oldRev, err := wiki.ReadRevision(ctx, ws, "pg_home", "rev-home-1")
	if err != nil {
		t.Fatalf("ReadRevision old: %v", err)
	}
	if oldRev.Page.Path() != "wiki/home.md" || oldRev.Revision.Content().String() != string(homeRaw) || len(oldRev.Revision.Citations()) != 1 {
		t.Fatalf("old revision = %+v", oldRev)
	}
	if _, err := wiki.ReadRevision(ctx, ws, "pg_home", "rev-missing"); !errors.Is(err, wiki.ErrNotFound) {
		t.Fatalf("missing revision err = %v", err)
	}

	revisions, err := wiki.ReadRevisions(ctx, ws, "pg_home")
	if err != nil || len(revisions) != 2 || revisions[0].Revision.ID() != "rev-home-2" || revisions[1].Revision.ID() != "rev-home-1" {
		t.Fatalf("revisions = %+v, %v", revisions, err)
	}

	if _, err := wiki.RenamePage(ctx, ws, "rev-home-2", "wiki/home.md", "wiki/index.md"); err != nil {
		t.Fatalf("RenamePage: %v", err)
	}
	if _, err := wiki.ReadPage(ctx, ws, "wiki/home.md"); !errors.Is(err, wiki.ErrNotFound) {
		t.Fatalf("old path read err = %v", err)
	}
	moved, err := wiki.ReadPage(ctx, ws, "wiki/index.md")
	if err != nil || moved.Page.ID() != "pg_home" || moved.Page.Path() != "wiki/index.md" || moved.Page.Current() != "rev-home-2" {
		t.Fatalf("moved page = %+v, %v", moved.Page, err)
	}
	if id, ok := ws.PageByPath("wiki/home.md"); ok {
		t.Fatalf("old path must not resolve after move: %q", id)
	}
	oldAfterMove, err := wiki.ReadRevision(ctx, ws, "pg_home", "rev-home-1")
	if err != nil || oldAfterMove.Page.Path() != "wiki/home.md" {
		t.Fatalf("historical revision after move = %+v, %v", oldAfterMove, err)
	}
	if revisions, err := wiki.ReadRevisions(ctx, ws, "pg_home"); err != nil || len(revisions) != 2 {
		t.Fatalf("revisions after move = %+v, %v", revisions, err)
	}

	if _, err := wiki.CreatePage(ctx, ws, "wiki/home.md", []byte("<!-- wiki-meta\nid: pg_new\n-->\n# New\n"), "rev-new", ws); err != nil {
		t.Fatalf("old address should be reusable after move: %v", err)
	}
	repo, err := git.Open(ctx, dir)
	if err != nil {
		t.Fatalf("git.Open: %v", err)
	}
	commits, err := repo.Commits(ctx, 0)
	if err != nil || len(commits) < 5 {
		t.Fatalf("git commits = %d, %v", len(commits), err)
	}
}

type fixedClock struct{ at time.Time }

func (c fixedClock) Now() time.Time { return c.at }

func TestWorkspaceRevisionMetadataRoundTrip(t *testing.T) {
	ctx := context.Background()
	ws, _ := newWorkspace(t)
	clock := fixedClock{at: time.Date(2026, 12, 17, 9, 30, 0, 123456789, time.UTC)}
	meta, err := wiki.NewRevisionMetaAt(clock, "agent:test")
	if err != nil {
		t.Fatalf("NewRevisionMetaAt: %v", err)
	}
	raw := []byte("<!-- wiki-meta\nid: pg_meta\n-->\n# Meta\n")
	if _, err := wiki.CreatePage(ctx, ws, "wiki/meta.md", raw, "rev-meta-1", ws, meta); err != nil {
		t.Fatalf("CreatePage with meta: %v", err)
	}
	read, err := wiki.ReadPage(ctx, ws, "wiki/meta.md")
	if err != nil {
		t.Fatalf("ReadPage: %v", err)
	}
	if !read.Revision.CreatedAt().Equal(clock.Now()) || read.Revision.Actor() != "agent:test" {
		t.Fatalf("metadata = %v / %q", read.Revision.CreatedAt(), read.Revision.Actor())
	}
	historical, err := wiki.ReadRevision(ctx, ws, "pg_meta", "rev-meta-1")
	if err != nil || !historical.Revision.CreatedAt().Equal(clock.Now()) || historical.Revision.Actor() != "agent:test" {
		t.Fatalf("historical metadata = %+v, %v", historical, err)
	}
	if _, err := wiki.NewRevisionMetaAt(nil, "agent:test"); !errors.Is(err, wiki.ErrInvalid) {
		t.Fatalf("nil clock meta err = %v, want ErrInvalid", err)
	}
	if _, err := wiki.NewRevisionMeta(time.Time{}, "agent"); !errors.Is(err, wiki.ErrInvalid) {
		t.Fatalf("zero time meta err = %v, want ErrInvalid", err)
	}
	if _, err := wiki.NewRevisionMeta(clock.Now(), ""); !errors.Is(err, wiki.ErrInvalid) {
		t.Fatalf("empty actor meta err = %v, want ErrInvalid", err)
	}
}

func TestWorkspaceRenameRepairLinks(t *testing.T) {
	ctx := context.Background()
	ws, dir := newWorkspace(t)
	if _, err := wiki.CreatePage(ctx, ws, "wiki/target.md", []byte("<!-- wiki-meta\nid: pg_target\n-->\n# Target\n"), "rev-t1", ws); err != nil {
		t.Fatalf("create target: %v", err)
	}
	homeRaw := []byte("<!-- wiki-meta\nid: pg_home\n-->\n# Home\n\n[目标](./target.md) 与 [目标2][p-target]\n\n[p-target]: ./target.md\n")
	if _, err := wiki.CreatePage(ctx, ws, "wiki/home.md", homeRaw, "rev-h1", ws); err != nil {
		t.Fatalf("create home: %v", err)
	}
	pages, err := ws.ListPages(ctx)
	if err != nil || len(pages) != 2 || pages[0].Page.Path() != "wiki/home.md" {
		t.Fatalf("ListPages = %+v, %v", pages, err)
	}
	ids := &seqIDs{}
	result, err := wiki.RenamePageAndRepairLinks(ctx, ws, ws, ids, ws, "rev-t1", "wiki/target.md", "wiki/moved.md")
	if err != nil {
		t.Fatalf("RenamePageAndRepairLinks: %v", err)
	}
	if result.Moved.ID() != "pg_target" || len(result.Updated) != 1 {
		t.Fatalf("rename result = %+v", result)
	}
	home, err := wiki.ReadPage(ctx, ws, "wiki/home.md")
	if err != nil {
		t.Fatalf("read home: %v", err)
	}
	if !strings.Contains(home.Revision.Content().String(), "[目标](./moved.md)") ||
		!strings.Contains(home.Revision.Content().String(), "[p-target]: ./moved.md") {
		t.Fatalf("home not repaired: %q", home.Revision.Content().String())
	}
	onDisk, err := os.ReadFile(filepath.Join(dir, "wiki", "home.md"))
	if err != nil || !strings.Contains(string(onDisk), "./moved.md") {
		t.Fatalf("worktree home not repaired: %q, %v", onDisk, err)
	}
	again, err := wiki.RepairMovedLinks(ctx, ws, ws, ids, ws, "pg_target", "wiki/target.md", "wiki/moved.md")
	if err != nil || len(again) != 0 {
		t.Fatalf("idempotent repair = %d, %v", len(again), err)
	}
	moved, err := wiki.ReadPage(ctx, ws, "wiki/moved.md")
	if err != nil || moved.Page.ID() != "pg_target" {
		t.Fatalf("read moved target: %+v, %v", moved.Page, err)
	}
	repo, err := git.Open(ctx, dir)
	if err != nil {
		t.Fatalf("git.Open: %v", err)
	}
	commits, err := repo.Commits(ctx, 0)
	if err != nil || len(commits) < 4 {
		t.Fatalf("commits = %d, %v", len(commits), err)
	}
}

type seqIDs struct{ n int }

func (s *seqIDs) NextRevisionID() wiki.RevisionID {
	s.n++
	return wiki.RevisionID(fmt.Sprintf("rev-repair-%d", s.n))
}

func TestWorkspaceRollbackOnCommitFailure(t *testing.T) {
	ctx := context.Background()
	ws, dir := newWorkspace(t)
	raw1 := []byte("<!-- wiki-meta\nid: pg_rollback\n-->\n# Rollback v1\n")
	if _, err := wiki.CreatePage(ctx, ws, "wiki/rollback.md", raw1, "rev-r1", ws); err != nil {
		t.Fatalf("initial CreatePage: %v", err)
	}
	hookPath := filepath.Join(dir, ".git", "hooks", "pre-commit")
	if err := os.MkdirAll(filepath.Dir(hookPath), 0o755); err != nil {
		t.Fatalf("mkdir hooks: %v", err)
	}
	if err := os.WriteFile(hookPath, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatalf("write hook: %v", err)
	}
	removeHook := func() { _ = os.Remove(hookPath) }
	defer removeHook()

	raw2 := []byte("<!-- wiki-meta\nid: pg_rollback\n-->\n# Rollback v2\n")
	if _, err := wiki.RevisePage(ctx, ws, "wiki/rollback.md", "rev-r1", raw2, "rev-r2", ws); err == nil {
		t.Fatal("revise with failing pre-commit hook must fail")
	}
	read, err := wiki.ReadPage(ctx, ws, "wiki/rollback.md")
	if err != nil || read.Page.Current() != "rev-r1" || read.Revision.Content().String() != string(raw1) {
		t.Fatalf("page after failed revise = %+v, %v", read.Page, err)
	}
	onDisk, err := os.ReadFile(filepath.Join(dir, "wiki", "rollback.md"))
	if err != nil || string(onDisk) != string(raw1) {
		t.Fatalf("worktree after failed revise = %q, %v", onDisk, err)
	}
	if revisions, err := wiki.ReadRevisions(ctx, ws, "pg_rollback"); err != nil || len(revisions) != 1 {
		t.Fatalf("revisions after failed revise = %+v, %v", revisions, err)
	}

	if _, err := wiki.MovePage(ctx, ws, "rev-r1", "wiki/rollback.md", "wiki/moved.md"); err == nil {
		t.Fatal("move with failing pre-commit hook must fail")
	}
	if _, err := wiki.ReadPage(ctx, ws, "wiki/rollback.md"); err != nil {
		t.Fatalf("old path after failed move: %v", err)
	}
	if _, err := wiki.ReadPage(ctx, ws, "wiki/moved.md"); !errors.Is(err, wiki.ErrNotFound) {
		t.Fatalf("new path after failed move err = %v, want ErrNotFound", err)
	}

	if err := os.Remove(hookPath); err != nil {
		t.Fatalf("remove hook: %v", err)
	}
	if _, err := wiki.RevisePage(ctx, ws, "wiki/rollback.md", "rev-r1", raw2, "rev-r2", ws); err != nil {
		t.Fatalf("revise after hook removal: %v", err)
	}
	if _, err := wiki.MovePage(ctx, ws, "rev-r2", "wiki/rollback.md", "wiki/moved.md"); err != nil {
		t.Fatalf("move after hook removal: %v", err)
	}
	read, err = wiki.ReadPage(ctx, ws, "wiki/moved.md")
	if err != nil || read.Page.ID() != "pg_rollback" || read.Page.Current() != "rev-r2" {
		t.Fatalf("moved page after retry = %+v, %v", read.Page, err)
	}
}

func TestWorkspaceConcurrentReviseOneStale(t *testing.T) {
	ctx := context.Background()
	ws, _ := newWorkspace(t)
	raw1 := []byte("<!-- wiki-meta\nid: pg_race\n-->\n# Base\n")
	if _, err := wiki.CreatePage(ctx, ws, "wiki/race.md", raw1, "rev-race-1", ws); err != nil {
		t.Fatalf("CreatePage: %v", err)
	}
	type outcome struct {
		raw []byte
		err error
	}
	results := make(chan outcome, 2)
	for i := range 2 {
		go func(n int) {
			raw := []byte(fmt.Sprintf("<!-- wiki-meta\nid: pg_race\n-->\n# Writer %d\n", n))
			rev := wiki.RevisionID(fmt.Sprintf("rev-race-%d", n+2))
			_, err := wiki.RevisePage(ctx, ws, "wiki/race.md", "rev-race-1", raw, rev, ws)
			results <- outcome{raw: raw, err: err}
		}(i)
	}
	var winner []byte
	success, stale := 0, 0
	for range 2 {
		res := <-results
		switch {
		case res.err == nil:
			success++
			winner = res.raw
		case errors.Is(res.err, wiki.ErrStale):
			stale++
		default:
			t.Fatalf("unexpected concurrent revise error: %v", res.err)
		}
	}
	if success != 1 || stale != 1 {
		t.Fatalf("success=%d stale=%d, want 1/1", success, stale)
	}
	read, err := wiki.ReadPage(ctx, ws, "wiki/race.md")
	if err != nil || read.Revision.Content().String() != string(winner) {
		t.Fatalf("winner content mismatch: %+v, %v", read.Page, err)
	}
	if revisions, err := wiki.ReadRevisions(ctx, ws, "pg_race"); err != nil || len(revisions) != 2 {
		t.Fatalf("revisions = %d, %v", len(revisions), err)
	}
}

func TestWorkspaceOpenExistingAndMissing(t *testing.T) {
	ctx := context.Background()
	ws, dir := newWorkspace(t)
	if _, err := wiki.ReadPage(ctx, ws, "wiki/missing.md"); !errors.Is(err, wiki.ErrNotFound) {
		t.Fatalf("missing page err = %v", err)
	}
	if _, err := wiki.ReadRevisions(ctx, ws, "pg_missing"); !errors.Is(err, wiki.ErrNotFound) {
		t.Fatalf("missing revisions err = %v", err)
	}
	opened, err := workspace.Open(ctx, dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer opened.Close()
	if opened.Dir() != ws.Dir() {
		t.Fatalf("dir mismatch: %q vs %q", opened.Dir(), ws.Dir())
	}
	if _, err := workspace.Open(ctx, filepath.Join(dir, "not-a-repo")); !errors.Is(err, git.ErrNotRepository) {
		t.Fatalf("open non-repo err = %v", err)
	}
}
