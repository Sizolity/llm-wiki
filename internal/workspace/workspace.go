// Package workspace stores pages as Markdown files in a Git worktree.
package workspace

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"karo/internal/core"
	"karo/internal/document"
	"karo/internal/git"
	kos "karo/internal/os"
	"karo/wiki"
)

const (
	defaultAuthor = "Wiki Core"
	defaultEmail  = "wiki@localhost"
	metaPrefix    = "Wiki-Meta: "
)

var (
	_ wiki.PageStore         = (*Workspace)(nil)
	_ wiki.PageRevisionStore = (*Workspace)(nil)
	_ wiki.PageCatalog       = (*Workspace)(nil)
	_ wiki.Snapshot          = (*Workspace)(nil)
)

// Workspace runs all operations serially through one task queue.
type Workspace struct {
	root      *kos.Root
	repo      *git.Repo
	queue     *taskQueue
	closeOnce sync.Once
}

// Init creates or opens dir as a Git worktree and opens it as a workspace.
func Init(ctx context.Context, dir string) (*Workspace, error) {
	if _, err := git.Init(ctx, dir); err != nil {
		return nil, err
	}
	return Open(ctx, dir)
}

// Open opens an existing Git worktree as a workspace.
func Open(ctx context.Context, dir string) (*Workspace, error) {
	repo, err := git.Open(ctx, dir)
	if err != nil {
		return nil, err
	}
	root, err := kos.Open(repo.Dir())
	if err != nil {
		return nil, fmt.Errorf("workspace: open root: %w", err)
	}
	return &Workspace{root: root, repo: repo, queue: newTaskQueue()}, nil
}

// Close stops the task queue after already queued tasks finish.
func (w *Workspace) Close() {
	w.closeOnce.Do(func() { w.queue.close() })
}

// Dir returns the canonical worktree root.
func (w *Workspace) Dir() string { return w.repo.Dir() }

type commitMeta struct {
	Op         string `json:"op"`
	PageID     string `json:"page_id"`
	RevisionID string `json:"revision_id,omitempty"`
	Path       string `json:"path"`
	CreatedAt  string `json:"created_at,omitempty"`
	Actor      string `json:"actor,omitempty"`
}

type revisionCommit struct {
	commit git.Commit
	meta   commitMeta
}

func parseCommitMeta(message string) (commitMeta, bool) {
	for line := range strings.SplitSeq(message, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, metaPrefix) {
			continue
		}
		var meta commitMeta
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, metaPrefix)), &meta); err != nil {
			return commitMeta{}, false
		}
		return meta, true
	}
	return commitMeta{}, false
}

func formatCommitMessage(summary string, meta commitMeta) (string, error) {
	encoded, err := json.Marshal(meta)
	if err != nil {
		return "", fmt.Errorf("workspace: encode commit metadata: %w", err)
	}
	return summary + "\n\n" + metaPrefix + string(encoded), nil
}

func revisionMetaFromCommit(meta commitMeta) ([]wiki.RevisionMeta, error) {
	if meta.CreatedAt == "" && meta.Actor == "" {
		return nil, nil
	}
	if meta.CreatedAt == "" || meta.Actor == "" {
		return nil, fmt.Errorf("workspace: incomplete revision metadata in commit")
	}
	createdAt, err := time.Parse(time.RFC3339Nano, meta.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("workspace: decode revision created_at: %w", err)
	}
	revisionMeta, err := wiki.NewRevisionMeta(createdAt, meta.Actor)
	if err != nil {
		return nil, fmt.Errorf("workspace: invalid revision metadata: %w", err)
	}
	return []wiki.RevisionMeta{revisionMeta}, nil
}

// workspaceSnapshot is a read-only view over the current worktree pages.
type workspaceSnapshot struct {
	root    *kos.Root
	pages   map[string]wiki.PageID
	anchors map[wiki.PageID]map[string]bool
}

func (s *workspaceSnapshot) PageByPath(pagePath string) (wiki.PageID, bool) {
	id, ok := s.pages[pagePath]
	return id, ok
}

func (s *workspaceSnapshot) FileKind(pagePath string) (wiki.FileKind, bool) {
	return fileKindAt(s.root, pagePath)
}

func (s *workspaceSnapshot) HasAnchor(pageID wiki.PageID, slug string) bool {
	return s.anchors[pageID][slug]
}

func fileKindAt(root *kos.Root, pagePath string) (wiki.FileKind, bool) {
	if strings.HasPrefix(pagePath, ".git/") || strings.HasSuffix(pagePath, ".md") {
		return "", false
	}
	info, err := root.Stat(pagePath)
	if err != nil || info.IsDir {
		return "", false
	}
	if strings.HasPrefix(pagePath, "sources/") {
		return wiki.FileSource, true
	}
	return wiki.FileAsset, true
}

func (w *Workspace) scanSnapshot() (*workspaceSnapshot, error) {
	snap := &workspaceSnapshot{
		root:    w.root,
		pages:   make(map[string]wiki.PageID),
		anchors: make(map[wiki.PageID]map[string]bool),
	}
	err := w.root.Walk("", func(entry kos.Entry) error {
		if strings.HasPrefix(entry.Path, ".git/") || !strings.HasSuffix(entry.Path, ".md") {
			return nil
		}
		file, err := w.root.Read(entry.Path)
		if err != nil {
			return nil
		}
		doc, err := document.Parse(entry.Path, file.Bytes)
		if err != nil || doc.Meta.ID == "" {
			return nil
		}
		pageID, err := core.NewPageID(doc.Meta.ID)
		if err != nil {
			return nil
		}
		id := pageID
		snap.pages[entry.Path] = id
		slugs := make(map[string]bool)
		collectSlugs(doc.Sections, slugs)
		snap.anchors[id] = slugs
		return nil
	})
	if err != nil {
		return nil, mapOSError(err)
	}
	return snap, nil
}

func collectSlugs(sections []document.Section, out map[string]bool) {
	for _, section := range sections {
		out[section.Heading.Slug] = true
		collectSlugs(section.Children, out)
	}
}

func (w *Workspace) buildStored(ctx context.Context, pagePath string, raw []byte, revisionID string, meta []wiki.RevisionMeta, snap wiki.Snapshot) (wiki.StoredPage, error) {
	if err := ctx.Err(); err != nil {
		return wiki.StoredPage{}, err
	}
	result, err := wiki.Build(pagePath, raw, wiki.RevisionID(revisionID), snap, meta...)
	if err != nil {
		return wiki.StoredPage{}, err
	}
	return wiki.StoredPage{
		Page:          result.Page,
		Revision:      result.Revision,
		Relationships: result.Relationships,
	}, nil
}

func (w *Workspace) revisionCommits(ctx context.Context, pageID string) ([]revisionCommit, error) {
	commits, err := w.repo.Commits(ctx, 0)
	if err != nil {
		return nil, err
	}
	out := make([]revisionCommit, 0)
	seen := make(map[string]bool)
	for _, commit := range commits {
		meta, ok := parseCommitMeta(commit.Message)
		if !ok || meta.Op != "revision" || meta.PageID != pageID || meta.RevisionID == "" || meta.Path == "" {
			continue
		}
		if seen[meta.RevisionID] {
			continue
		}
		seen[meta.RevisionID] = true
		out = append(out, revisionCommit{commit: commit, meta: meta})
	}
	return out, nil
}

func (w *Workspace) loadRevision(ctx context.Context, rc revisionCommit, snap wiki.Snapshot) (wiki.StoredPage, error) {
	raw, err := w.repo.ReadFile(ctx, string(rc.commit.ID), rc.meta.Path)
	if err != nil {
		if errors.Is(err, git.ErrNotFound) {
			return wiki.StoredPage{}, wiki.ErrNotFound
		}
		return wiki.StoredPage{}, err
	}
	meta, err := revisionMetaFromCommit(rc.meta)
	if err != nil {
		return wiki.StoredPage{}, err
	}
	return w.buildStored(ctx, rc.meta.Path, raw, rc.meta.RevisionID, meta, snap)
}

func (w *Workspace) currentRevision(ctx context.Context, pageID string) (revisionCommit, error) {
	commits, err := w.revisionCommits(ctx, pageID)
	if err != nil {
		return revisionCommit{}, err
	}
	if len(commits) == 0 {
		return revisionCommit{}, wiki.ErrNotFound
	}
	return commits[0], nil
}

func pageIDAt(pagePath string, raw []byte) (wiki.PageID, error) {
	doc, err := document.Parse(pagePath, raw)
	if err != nil {
		return "", fmt.Errorf("%w: %v", wiki.ErrInvalid, err)
	}
	if doc.Meta.ID == "" {
		return "", fmt.Errorf("%w: page has no meta id", wiki.ErrInvalid)
	}
	if _, err := core.NewPageID(doc.Meta.ID); err != nil {
		return "", fmt.Errorf("%w: %v", wiki.ErrInvalid, err)
	}
	return wiki.PageID(doc.Meta.ID), nil
}

func (w *Workspace) readPageLocked(ctx context.Context, pagePath string) (wiki.StoredPage, error) {
	file, err := w.root.Read(pagePath)
	if err != nil {
		return wiki.StoredPage{}, mapOSError(err)
	}
	pageID, err := pageIDAt(pagePath, file.Bytes)
	if err != nil {
		return wiki.StoredPage{}, err
	}
	current, err := w.currentRevision(ctx, string(pageID))
	if err != nil {
		return wiki.StoredPage{}, err
	}
	meta, err := revisionMetaFromCommit(current.meta)
	if err != nil {
		return wiki.StoredPage{}, err
	}
	snap, err := w.scanSnapshot()
	if err != nil {
		return wiki.StoredPage{}, err
	}
	return w.buildStored(ctx, pagePath, file.Bytes, current.meta.RevisionID, meta, snap)
}

// ReadPage returns the current page snapshot at pagePath.
func (w *Workspace) ReadPage(ctx context.Context, pagePath string) (wiki.StoredPage, error) {
	var out wiki.StoredPage
	err := w.queue.submit(ctx, func() error {
		snapshot, err := w.readPageLocked(ctx, pagePath)
		if err != nil {
			return err
		}
		out = snapshot
		return nil
	})
	return out, err
}

// ReadRevisions returns stored revisions for pageID newest first.
func (w *Workspace) ReadRevisions(ctx context.Context, pageID wiki.PageID) ([]wiki.StoredPage, error) {
	var out []wiki.StoredPage
	err := w.queue.submit(ctx, func() error {
		commits, err := w.revisionCommits(ctx, string(pageID))
		if err != nil {
			return err
		}
		if len(commits) == 0 {
			return wiki.ErrNotFound
		}
		snap, err := w.scanSnapshot()
		if err != nil {
			return err
		}
		revisions := make([]wiki.StoredPage, 0, len(commits))
		for _, rc := range commits {
			stored, err := w.loadRevision(ctx, rc, snap)
			if err != nil {
				return err
			}
			revisions = append(revisions, stored)
		}
		out = revisions
		return nil
	})
	return out, err
}

// ReadRevision returns one exact historical snapshot for pageID.
func (w *Workspace) ReadRevision(ctx context.Context, pageID wiki.PageID, revisionID wiki.RevisionID) (wiki.StoredPage, error) {
	var out wiki.StoredPage
	err := w.queue.submit(ctx, func() error {
		commits, err := w.revisionCommits(ctx, string(pageID))
		if err != nil {
			return err
		}
		for _, rc := range commits {
			if rc.meta.RevisionID != string(revisionID) {
				continue
			}
			snap, err := w.scanSnapshot()
			if err != nil {
				return err
			}
			stored, err := w.loadRevision(ctx, rc, snap)
			if err != nil {
				return err
			}
			out = stored
			return nil
		}
		return wiki.ErrNotFound
	})
	return out, err
}

// ListPages returns current page snapshots sorted by page path.
func (w *Workspace) ListPages(ctx context.Context) ([]wiki.StoredPage, error) {
	var out []wiki.StoredPage
	err := w.queue.submit(ctx, func() error {
		snap, err := w.scanSnapshot()
		if err != nil {
			return err
		}
		paths := make([]string, 0, len(snap.pages))
		for pagePath := range snap.pages {
			paths = append(paths, pagePath)
		}
		slices.Sort(paths)
		pages := make([]wiki.StoredPage, 0, len(paths))
		for _, pagePath := range paths {
			stored, err := w.readPageLocked(ctx, pagePath)
			if err != nil {
				return err
			}
			pages = append(pages, stored)
		}
		out = pages
		return nil
	})
	return out, err
}

type fileBackup struct {
	rel     string
	existed bool
	data    []byte
}

func (w *Workspace) backupFiles(paths ...string) ([]fileBackup, error) {
	backups := make([]fileBackup, 0, len(paths))
	for _, rel := range paths {
		exists, err := w.root.Exists(rel)
		if err != nil {
			return nil, mapOSError(err)
		}
		backup := fileBackup{rel: rel, existed: exists}
		if exists {
			file, err := w.root.Read(rel)
			if err != nil {
				return nil, mapOSError(err)
			}
			backup.data = file.Bytes
		}
		backups = append(backups, backup)
	}
	return backups, nil
}

func (w *Workspace) restoreFiles(backups []fileBackup) error {
	var firstErr error
	for i := len(backups) - 1; i >= 0; i-- {
		backup := backups[i]
		var err error
		if backup.existed {
			err = w.root.Write(backup.rel, backup.data)
		} else {
			err = w.root.Remove(backup.rel)
			if errors.Is(err, kos.ErrNotFound) {
				err = nil
			}
		}
		if err != nil {
			err = mapOSError(err)
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}

func rollbackWith(w *Workspace, backups []fileBackup, cause error) error {
	if rollbackErr := w.restoreFiles(backups); rollbackErr != nil {
		return fmt.Errorf("%w (rollback failed: %v)", cause, rollbackErr)
	}
	return cause
}

// CommitSnapshot writes one page file and records a Git commit for it.
func (w *Workspace) CommitSnapshot(ctx context.Context, base wiki.RevisionID, snapshot wiki.StoredPage) error {
	return w.queue.submit(ctx, func() error {
		rawPath := string(snapshot.Page.Path())
		pagePath, err := document.ValidatePagePath(rawPath)
		if err != nil {
			return fmt.Errorf("%w: %s", wiki.ErrInvalidPath, rawPath)
		}
		pageID := string(snapshot.Page.ID())
		revisionID := string(snapshot.Revision.ID())
		exists, err := w.root.Exists(pagePath)
		if err != nil {
			return mapOSError(err)
		}
		if base == "" {
			if exists {
				return wiki.ErrPathTaken
			}
			snap, err := w.scanSnapshot()
			if err != nil {
				return err
			}
			for _, id := range snap.pages {
				if id == wiki.PageID(pageID) {
					return wiki.ErrPageMismatch
				}
			}
		} else {
			if !exists {
				return wiki.ErrNotFound
			}
			current, err := w.readPageLocked(ctx, pagePath)
			if err != nil {
				return err
			}
			if current.Page.Current() != base {
				return wiki.ErrStale
			}
			if current.Page.ID() != snapshot.Page.ID() {
				return wiki.ErrPageMismatch
			}
			commits, err := w.revisionCommits(ctx, pageID)
			if err != nil {
				return err
			}
			for _, rc := range commits {
				if rc.meta.RevisionID == revisionID {
					return fmt.Errorf("%w: revision %s already exists", wiki.ErrInvalid, revisionID)
				}
			}
		}
		meta := commitMeta{
			Op:         "revision",
			PageID:     pageID,
			RevisionID: revisionID,
			Path:       pagePath,
		}
		if createdAt := snapshot.Revision.CreatedAt(); !createdAt.IsZero() {
			meta.CreatedAt = createdAt.Format(time.RFC3339Nano)
			meta.Actor = string(snapshot.Revision.Actor())
		}
		message, err := formatCommitMessage("wiki: record revision "+revisionID+" for "+pagePath, meta)
		if err != nil {
			return err
		}
		backups, err := w.backupFiles(pagePath)
		if err != nil {
			return err
		}
		body := snapshot.Revision.Content().Body()
		if err := w.root.Write(pagePath, body); err != nil {
			return mapOSError(err)
		}
		if _, err := w.repo.Commit(ctx, git.CommitRequest{
			Message: message,
			Author:  git.Signature{Name: defaultAuthor, Email: defaultEmail},
			Paths:   []string{pagePath},
		}); err != nil {
			return rollbackWith(w, backups, err)
		}
		return nil
	})
}

// MoveAddress moves one page file in the worktree and commits the rename.
func (w *Workspace) MoveAddress(ctx context.Context, base wiki.RevisionID, from, to wiki.Path, moved wiki.Page) error {
	return w.queue.submit(ctx, func() error {
		fromPath := string(from)
		toPath := string(to)
		cleanTo, err := document.ValidatePagePath(toPath)
		if err != nil {
			return fmt.Errorf("%w: %s", wiki.ErrInvalidPath, toPath)
		}
		toPath = cleanTo
		if fromPath == toPath {
			return fmt.Errorf("%w: source and destination are identical", wiki.ErrInvalid)
		}
		fromExists, err := w.root.Exists(fromPath)
		if err != nil {
			return mapOSError(err)
		}
		if !fromExists {
			return wiki.ErrNotFound
		}
		current, err := w.readPageLocked(ctx, fromPath)
		if err != nil {
			return err
		}
		if current.Page.Current() != base {
			return wiki.ErrStale
		}
		if current.Page.ID() != moved.ID() || string(moved.Path()) != toPath {
			return wiki.ErrPageMismatch
		}
		toExists, err := w.root.Exists(toPath)
		if err != nil {
			return mapOSError(err)
		}
		if toExists {
			return wiki.ErrPathTaken
		}
		meta := commitMeta{Op: "move", PageID: string(moved.ID()), Path: toPath}
		message, err := formatCommitMessage("wiki: move "+fromPath+" to "+toPath, meta)
		if err != nil {
			return err
		}
		backups, err := w.backupFiles(fromPath, toPath)
		if err != nil {
			return err
		}
		if err := w.root.Move(fromPath, toPath); err != nil {
			return mapOSError(err)
		}
		if _, err := w.repo.Commit(ctx, git.CommitRequest{
			Message: message,
			Author:  git.Signature{Name: defaultAuthor, Email: defaultEmail},
			Paths:   []string{fromPath, toPath},
		}); err != nil {
			return rollbackWith(w, backups, err)
		}
		return nil
	})
}

// PageByPath resolves a current page file path to its page identity.
func (w *Workspace) PageByPath(pagePath string) (wiki.PageID, bool) {
	var id wiki.PageID
	var ok bool
	_ = w.queue.submit(context.Background(), func() error {
		snap, err := w.scanSnapshot()
		if err != nil {
			return err
		}
		id, ok = snap.pages[pagePath]
		return nil
	})
	return id, ok
}

// FileKind classifies an existing non-page file as source or asset.
func (w *Workspace) FileKind(pagePath string) (wiki.FileKind, bool) {
	var kind wiki.FileKind
	var ok bool
	_ = w.queue.submit(context.Background(), func() error {
		kind, ok = fileKindAt(w.root, pagePath)
		return nil
	})
	return kind, ok
}

// HasAnchor reports whether the current page contains a heading with slug.
func (w *Workspace) HasAnchor(pageID wiki.PageID, slug string) bool {
	var found bool
	_ = w.queue.submit(context.Background(), func() error {
		snap, err := w.scanSnapshot()
		if err != nil {
			return err
		}
		found = snap.anchors[pageID][slug]
		return nil
	})
	return found
}

func mapOSError(err error) error {
	switch {
	case errors.Is(err, kos.ErrNotFound):
		return wiki.ErrNotFound
	case errors.Is(err, kos.ErrInvalidPath), errors.Is(err, kos.ErrOutsideRoot), errors.Is(err, kos.ErrNotRegular), errors.Is(err, kos.ErrSymlink):
		return fmt.Errorf("%w: %v", wiki.ErrInvalid, err)
	default:
		return err
	}
}
