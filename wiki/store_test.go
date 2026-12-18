package wiki_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"karo/wiki"
)

type memStore struct {
	current map[string]wiki.StoredPage
	history map[wiki.PageID][]wiki.StoredPage
}

func newMemStore() *memStore {
	return &memStore{
		current: make(map[string]wiki.StoredPage),
		history: make(map[wiki.PageID][]wiki.StoredPage),
	}
}

func cloneStored(s wiki.StoredPage) wiki.StoredPage {
	s.Relationships = append([]wiki.Relationship(nil), s.Relationships...)
	return s
}

func (m *memStore) ReadPage(_ context.Context, pagePath string) (wiki.StoredPage, error) {
	snapshot, ok := m.current[pagePath]
	if !ok {
		return wiki.StoredPage{}, wiki.ErrNotFound
	}
	return cloneStored(snapshot), nil
}

func (m *memStore) ReadRevisions(_ context.Context, pageID wiki.PageID) ([]wiki.StoredPage, error) {
	revisions, ok := m.history[pageID]
	if !ok {
		return nil, wiki.ErrNotFound
	}
	out := make([]wiki.StoredPage, len(revisions))
	for i, rev := range revisions {
		out[i] = cloneStored(rev)
	}
	return out, nil
}

func (m *memStore) ReadRevision(_ context.Context, pageID wiki.PageID, revisionID wiki.RevisionID) (wiki.StoredPage, error) {
	for _, rev := range m.history[pageID] {
		if rev.Revision.ID() == revisionID {
			return cloneStored(rev), nil
		}
	}
	return wiki.StoredPage{}, wiki.ErrNotFound
}

func (m *memStore) ListPages(_ context.Context) ([]wiki.StoredPage, error) {
	paths := make([]string, 0, len(m.current))
	for pagePath := range m.current {
		paths = append(paths, pagePath)
	}
	slices.Sort(paths)
	out := make([]wiki.StoredPage, 0, len(paths))
	for _, pagePath := range paths {
		out = append(out, cloneStored(m.current[pagePath]))
	}
	return out, nil
}

func (m *memStore) PageByPath(pagePath string) (wiki.PageID, bool) {
	snapshot, ok := m.current[pagePath]
	if !ok {
		return "", false
	}
	return snapshot.Page.ID(), true
}

func (m *memStore) FileKind(string) (wiki.FileKind, bool) { return "", false }

func (m *memStore) HasAnchor(id wiki.PageID, slug string) bool {
	return id == "pg_target" && slug == "sec"
}

func (m *memStore) CommitSnapshot(_ context.Context, base wiki.RevisionID, snapshot wiki.StoredPage) error {
	pagePath := string(snapshot.Page.Path())
	if base == "" {
		if _, exists := m.current[pagePath]; exists {
			return wiki.ErrPathTaken
		}
		if _, exists := m.history[snapshot.Page.ID()]; exists {
			return wiki.ErrPageMismatch
		}
	} else {
		current, ok := m.current[pagePath]
		if !ok {
			return wiki.ErrNotFound
		}
		if !current.Page.Accepts(base) {
			return wiki.ErrStale
		}
		if current.Page.ID() != snapshot.Page.ID() {
			return wiki.ErrPageMismatch
		}
	}
	stored := cloneStored(snapshot)
	m.current[pagePath] = stored
	m.history[stored.Page.ID()] = append([]wiki.StoredPage{stored}, m.history[stored.Page.ID()]...)
	return nil
}

func (m *memStore) MoveAddress(_ context.Context, base wiki.RevisionID, from, to wiki.Path, moved wiki.Page) error {
	current, ok := m.current[string(from)]
	if !ok {
		return wiki.ErrNotFound
	}
	if !current.Page.Accepts(base) {
		return wiki.ErrStale
	}
	if current.Page.ID() != moved.ID() {
		return wiki.ErrPageMismatch
	}
	if _, taken := m.current[string(to)]; taken {
		return wiki.ErrPathTaken
	}
	delete(m.current, string(from))
	current.Page = moved
	m.current[string(to)] = cloneStored(current)
	return nil
}

func TestCreateReadReviseFlow(t *testing.T) {
	ctx := context.Background()
	store := newMemStore()
	raw1 := []byte(`<!-- wiki-meta
id: pg_home
-->
# Home

[目标][p-target] [来源][c-doc]

[p-target]: ./target.md
[c-doc]: ../sources/doc.pdf
`)
	created, err := wiki.CreatePage(ctx, store, "wiki/home.md", raw1, "rev-1", flowSnapshot{})
	if err != nil {
		t.Fatalf("CreatePage: %v", err)
	}
	if created.Page.ID() != "pg_home" || created.Page.Current() != "rev-1" {
		t.Fatalf("created = %+v", created)
	}
	read, err := wiki.ReadPage(ctx, store, "wiki/home.md")
	if err != nil {
		t.Fatalf("ReadPage: %v", err)
	}
	if read.Page.ID() != "pg_home" || read.Page.Path() != "wiki/home.md" || read.Page.Current() != "rev-1" {
		t.Fatalf("read page = %+v", read.Page)
	}
	if len(read.Relationships) != 1 || read.Relationships[0].To() != "pg_target" {
		t.Fatalf("read relationships = %+v", read.Relationships)
	}
	if cites := read.Revision.Citations(); len(cites) != 1 || cites[0].Source() != "sources/doc.pdf" {
		t.Fatalf("read citations = %+v", cites)
	}
	revisions, err := wiki.ReadRevisions(ctx, store, "pg_home")
	if err != nil || len(revisions) != 1 || revisions[0].Revision.ID() != "rev-1" {
		t.Fatalf("initial revisions = %+v, %v", revisions, err)
	}

	if _, err := wiki.CreatePage(ctx, store, "wiki/home.md", []byte("<!-- wiki-meta\nid: pg_other\n-->\n# Other\n"), "rev-x", flowSnapshot{}); !errors.Is(err, wiki.ErrPathTaken) {
		t.Fatalf("create on taken path err = %v, want ErrPathTaken", err)
	}
	if _, err := wiki.RevisePage(ctx, store, "wiki/home.md", "rev-wrong", []byte("<!-- wiki-meta\nid: pg_home\n-->\n# Home v2\n"), "rev-2", flowSnapshot{}); !errors.Is(err, wiki.ErrStale) {
		t.Fatalf("revise stale base err = %v, want ErrStale", err)
	}

	raw2 := []byte("<!-- wiki-meta\nid: pg_home\n-->\n# Home v2\n\n[目标][p-target]\n\n[p-target]: ./target.md\n")
	if _, err := wiki.RevisePage(ctx, store, "wiki/home.md", "rev-1", raw2, "rev-2", flowSnapshot{}); err != nil {
		t.Fatalf("RevisePage: %v", err)
	}
	read, err = wiki.ReadPage(ctx, store, "wiki/home.md")
	if err != nil {
		t.Fatalf("ReadPage after revise: %v", err)
	}
	if read.Page.Current() != "rev-2" || read.Revision.Content().String() != string(raw2) {
		t.Fatalf("revised page = %+v", read.Page)
	}
	if len(read.Revision.Citations()) != 0 {
		t.Fatalf("revised citations should be frozen to revision 2: %+v", read.Revision.Citations())
	}
	revisions, err = wiki.ReadRevisions(ctx, store, "pg_home")
	if err != nil || len(revisions) != 2 || revisions[0].Revision.ID() != "rev-2" || revisions[1].Revision.ID() != "rev-1" {
		t.Fatalf("revisions = %+v, %v", revisions, err)
	}
	if revisions[1].Revision.Content().String() != string(raw1) || len(revisions[1].Revision.Citations()) != 1 {
		t.Fatalf("revision history not immutable: %+v", revisions[1])
	}
	if _, err := wiki.RevisePage(ctx, store, "wiki/home.md", "rev-1", raw2, "rev-3", flowSnapshot{}); !errors.Is(err, wiki.ErrStale) {
		t.Fatalf("second stale revise err = %v, want ErrStale", err)
	}
	oldRev, err := wiki.ReadRevision(ctx, store, "pg_home", "rev-1")
	if err != nil {
		t.Fatalf("ReadRevision old: %v", err)
	}
	if oldRev.Revision.ID() != "rev-1" || oldRev.Page.Path() != "wiki/home.md" || oldRev.Revision.Content().String() != string(raw1) {
		t.Fatalf("old revision = %+v", oldRev)
	}
	if len(oldRev.Revision.Citations()) != 1 || len(oldRev.Relationships) != 1 {
		t.Fatalf("old revision citations/relationships = %+v / %+v", oldRev.Revision.Citations(), oldRev.Relationships)
	}
	if _, err := wiki.ReadRevision(ctx, store, "pg_home", "rev-missing"); !errors.Is(err, wiki.ErrNotFound) {
		t.Fatalf("missing revision err = %v, want ErrNotFound", err)
	}
	if _, err := wiki.ReadRevision(ctx, store, "pg_home", ""); !errors.Is(err, wiki.ErrInvalid) {
		t.Fatalf("empty revision id err = %v, want ErrInvalid", err)
	}
}

func TestMovePageContract(t *testing.T) {
	ctx := context.Background()
	store := newMemStore()
	rawA := []byte("<!-- wiki-meta\nid: pg_a\n-->\n# A\n")
	created, err := wiki.CreatePage(ctx, store, "wiki/a.md", rawA, "rev-a1", flowSnapshot{})
	if err != nil {
		t.Fatalf("CreatePage: %v", err)
	}
	if _, err := wiki.MovePage(ctx, store, "rev-wrong", "wiki/a.md", "wiki/b.md"); !errors.Is(err, wiki.ErrStale) {
		t.Fatalf("stale move err = %v, want ErrStale", err)
	}
	if _, err := wiki.MovePage(ctx, store, "rev-a1", "wiki/a.md", "wiki/a.txt"); !errors.Is(err, wiki.ErrInvalidPath) {
		t.Fatalf("non-page move target err = %v, want ErrInvalidPath", err)
	}
	if _, err := wiki.MovePage(ctx, store, "rev-a1", "wiki/a.md", "wiki/a.md"); !errors.Is(err, wiki.ErrInvalid) {
		t.Fatalf("same path move err = %v, want ErrInvalid", err)
	}
	if _, err := wiki.RenamePage(ctx, store, "rev-a1", "wiki/a.md", "wiki/b.md"); err != nil {
		t.Fatalf("RenamePage: %v", err)
	}
	if _, err := wiki.ReadPage(ctx, store, "wiki/a.md"); !errors.Is(err, wiki.ErrNotFound) {
		t.Fatalf("old path read err = %v, want ErrNotFound", err)
	}
	moved, err := wiki.ReadPage(ctx, store, "wiki/b.md")
	if err != nil {
		t.Fatalf("ReadPage moved: %v", err)
	}
	if moved.Page.ID() != created.Page.ID() || moved.Page.Path() != "wiki/b.md" || moved.Page.Current() != "rev-a1" {
		t.Fatalf("moved page = %+v", moved.Page)
	}
	if len(moved.Revision.Citations()) != 0 || moved.Revision.Content().String() != string(rawA) {
		t.Fatalf("move must preserve revision snapshot: %+v", moved.Revision)
	}
	revisions, err := wiki.ReadRevisions(ctx, store, "pg_a")
	if err != nil || len(revisions) != 1 || revisions[0].Page.Path() != "wiki/a.md" {
		t.Fatalf("move must not append content revision: %+v, %v", revisions, err)
	}
	if _, err := wiki.MovePage(ctx, store, "rev-a1", "wiki/b.md", "wiki/a.md"); err != nil {
		t.Fatalf("move back to old path: %v", err)
	}
	back, err := wiki.ReadPage(ctx, store, "wiki/a.md")
	if err != nil || back.Page.ID() != "pg_a" || back.Page.Path() != "wiki/a.md" {
		t.Fatalf("moved back page = %+v, %v", back.Page, err)
	}

	rawC := []byte("<!-- wiki-meta\nid: pg_c\n-->\n# C\n")
	if _, err := wiki.CreatePage(ctx, store, "wiki/c.md", rawC, "rev-c1", flowSnapshot{}); err != nil {
		t.Fatalf("CreatePage C: %v", err)
	}
	if _, err := wiki.MovePage(ctx, store, "rev-a1", "wiki/a.md", "wiki/c.md"); !errors.Is(err, wiki.ErrPathTaken) {
		t.Fatalf("move onto current page err = %v, want ErrPathTaken", err)
	}
	if _, err := wiki.MovePage(ctx, store, "rev-a1", "wiki/missing.md", "wiki/d.md"); !errors.Is(err, wiki.ErrNotFound) {
		t.Fatalf("move missing page err = %v, want ErrNotFound", err)
	}
	if _, err := wiki.MovePage(ctx, store, "rev-a1", "wiki/a.md", "../escape.md"); !errors.Is(err, wiki.ErrInvalidPath) {
		t.Fatalf("escaping move target err = %v, want ErrInvalidPath", err)
	}
}

type seqIDs struct{ n int }

func (s *seqIDs) NextRevisionID() wiki.RevisionID {
	s.n++
	return wiki.RevisionID(fmt.Sprintf("rev-auto-%d", s.n))
}

type failOnceStore struct {
	*memStore
	failPath string
	failed   bool
}

func (s *failOnceStore) CommitSnapshot(ctx context.Context, base wiki.RevisionID, snapshot wiki.StoredPage) error {
	if !s.failed && string(snapshot.Page.Path()) == s.failPath {
		s.failed = true
		return errors.New("injected commit failure")
	}
	return s.memStore.CommitSnapshot(ctx, base, snapshot)
}

func TestRenameRepairsLinksIdempotently(t *testing.T) {
	ctx := context.Background()
	baseStore := newMemStore()
	targetRaw := []byte("<!-- wiki-meta\nid: pg_target\n-->\n# Target\n")
	if _, err := wiki.CreatePage(ctx, baseStore, "wiki/target.md", targetRaw, "rev-target-1", baseStore); err != nil {
		t.Fatalf("create target: %v", err)
	}
	homeRaw := []byte("<!-- wiki-meta\nid: pg_home\n-->\n# Home\n\n[目标](./target.md) 与 [目标2][p-target]\n\n[p-target]: ./target.md\n")
	if _, err := wiki.CreatePage(ctx, baseStore, "wiki/home.md", homeRaw, "rev-home-1", baseStore); err != nil {
		t.Fatalf("create home: %v", err)
	}
	otherRaw := []byte("<!-- wiki-meta\nid: pg_other\n-->\n# Other\n\n[目标](../target.md#sec)\n")
	if _, err := wiki.CreatePage(ctx, baseStore, "wiki/sub/other.md", otherRaw, "rev-other-1", baseStore); err != nil {
		t.Fatalf("create other: %v", err)
	}

	ids := &seqIDs{}
	result, err := wiki.RenamePageAndRepairLinks(ctx, baseStore, baseStore, ids, baseStore, "rev-target-1", "wiki/target.md", "wiki/moved/target.md")
	if err != nil {
		t.Fatalf("RenamePageAndRepairLinks: %v", err)
	}
	if result.Moved.ID() != "pg_target" || result.Moved.Path() != "wiki/moved/target.md" || result.Moved.Current() != "rev-target-1" {
		t.Fatalf("moved = %+v", result.Moved)
	}
	if len(result.Updated) != 2 {
		t.Fatalf("updated = %d, want 2: %+v", len(result.Updated), result.Updated)
	}
	moved, err := wiki.ReadPage(ctx, baseStore, "wiki/moved/target.md")
	if err != nil || moved.Page.ID() != "pg_target" || moved.Page.Current() != "rev-target-1" {
		t.Fatalf("read moved = %+v, %v", moved.Page, err)
	}
	home, err := wiki.ReadPage(ctx, baseStore, "wiki/home.md")
	if err != nil {
		t.Fatalf("read home: %v", err)
	}
	homeBody := home.Revision.Content().String()
	if want := "[目标](./moved/target.md)"; !strings.Contains(homeBody, want) {
		t.Fatalf("home inline link not rewritten: %q", homeBody)
	}
	if want := "[p-target]: ./moved/target.md"; !strings.Contains(homeBody, want) {
		t.Fatalf("home definition not rewritten: %q", homeBody)
	}
	if len(home.Relationships) != 1 || home.Relationships[0].To() != "pg_target" {
		t.Fatalf("home relationships = %+v", home.Relationships)
	}
	other, err := wiki.ReadPage(ctx, baseStore, "wiki/sub/other.md")
	if err != nil {
		t.Fatalf("read other: %v", err)
	}
	if want := "[目标](../moved/target.md#sec)"; !strings.Contains(other.Revision.Content().String(), want) {
		t.Fatalf("other link not rewritten: %q", other.Revision.Content().String())
	}
	if home.Page.Current() == "rev-home-1" || other.Page.Current() == "rev-other-1" {
		t.Fatal("rewritten pages must get new revisions")
	}

	again, err := wiki.RepairMovedLinks(ctx, baseStore, baseStore, ids, baseStore, "pg_target", "wiki/target.md", "wiki/moved/target.md")
	if err != nil || len(again) != 0 {
		t.Fatalf("idempotent repair = %d updated, %v", len(again), err)
	}
	homeRevisions, err := wiki.ReadRevisions(ctx, baseStore, "pg_home")
	if err != nil || len(homeRevisions) != 2 {
		t.Fatalf("home revisions = %d, %v", len(homeRevisions), err)
	}
	if homeRevisions[1].Revision.Content().String() != string(homeRaw) {
		t.Fatal("home original revision must stay immutable")
	}
}

func TestLinkRepairPartialFailureCanRetry(t *testing.T) {
	ctx := context.Background()
	baseStore := newMemStore()
	if _, err := wiki.CreatePage(ctx, baseStore, "wiki/target.md", []byte("<!-- wiki-meta\nid: pg_target\n-->\n# T\n"), "rev-t", baseStore); err != nil {
		t.Fatalf("create target: %v", err)
	}
	if _, err := wiki.CreatePage(ctx, baseStore, "wiki/a.md", []byte("<!-- wiki-meta\nid: pg_a\n-->\n[目标](./target.md)\n"), "rev-a", baseStore); err != nil {
		t.Fatalf("create a: %v", err)
	}
	if _, err := wiki.CreatePage(ctx, baseStore, "wiki/z.md", []byte("<!-- wiki-meta\nid: pg_z\n-->\n[目标](./target.md)\n"), "rev-z", baseStore); err != nil {
		t.Fatalf("create z: %v", err)
	}
	flaky := &failOnceStore{memStore: baseStore, failPath: "wiki/z.md"}
	ids := &seqIDs{}
	result, err := wiki.RenamePageAndRepairLinks(ctx, flaky, baseStore, ids, baseStore, "rev-t", "wiki/target.md", "wiki/moved.md")
	if err == nil {
		t.Fatal("expected injected repair failure")
	}
	if len(result.Updated) != 1 {
		t.Fatalf("partial updated = %d, want 1", len(result.Updated))
	}
	retried, err := wiki.RepairMovedLinks(ctx, baseStore, baseStore, ids, baseStore, "pg_target", "wiki/target.md", "wiki/moved.md")
	if err != nil {
		t.Fatalf("retry repair: %v", err)
	}
	if len(retried) != 1 {
		t.Fatalf("retry updated = %d, want 1", len(retried))
	}
	a, _ := wiki.ReadPage(ctx, baseStore, "wiki/a.md")
	z, _ := wiki.ReadPage(ctx, baseStore, "wiki/z.md")
	if !strings.Contains(a.Revision.Content().String(), "./moved.md") || !strings.Contains(z.Revision.Content().String(), "./moved.md") {
		t.Fatalf("links not fully repaired: a=%q z=%q", a.Revision.Content().String(), z.Revision.Content().String())
	}
	aRevs, _ := wiki.ReadRevisions(ctx, baseStore, "pg_a")
	zRevs, _ := wiki.ReadRevisions(ctx, baseStore, "pg_z")
	if len(aRevs) != 2 || len(zRevs) != 2 {
		t.Fatalf("revision counts after retry: a=%d z=%d", len(aRevs), len(zRevs))
	}
}

func TestReadContractsValidateInputs(t *testing.T) {
	ctx := context.Background()
	store := newMemStore()
	if _, err := wiki.ReadPage(ctx, store, "wiki/missing.md"); !errors.Is(err, wiki.ErrNotFound) {
		t.Fatalf("ReadPage missing err = %v", err)
	}
	if _, err := wiki.ReadPage(ctx, store, "wiki/bad.txt"); !errors.Is(err, wiki.ErrInvalidPath) {
		t.Fatalf("ReadPage bad path err = %v", err)
	}
	if _, err := wiki.ReadRevisions(ctx, store, ""); !errors.Is(err, wiki.ErrInvalid) {
		t.Fatalf("ReadRevisions empty id err = %v", err)
	}
	if _, err := wiki.ReadRevisions(ctx, store, "pg_unknown"); !errors.Is(err, wiki.ErrNotFound) {
		t.Fatalf("ReadRevisions unknown err = %v", err)
	}
	if _, err := wiki.CommitRevision(ctx, store, "", wiki.BuildResult{}); !errors.Is(err, wiki.ErrInvalidPath) {
		t.Fatalf("CommitRevision empty draft err = %v", err)
	}
}
