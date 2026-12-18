package wiki

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"karo/internal/core"
	"karo/internal/document"
)

var (
	// ErrNotFound reports that no page currently exists at the requested path.
	ErrNotFound = errors.New("wiki: page not found")
	// ErrStale reports that the base revision is no longer the current one.
	ErrStale = errors.New("wiki: stale base revision")
	// ErrPathTaken reports that a page address is already owned by a page.
	ErrPathTaken = errors.New("wiki: page path already owned")
	// ErrPageMismatch reports that page identity does not match the stored page.
	ErrPageMismatch = errors.New("wiki: page identity mismatch")
)

// StoredPage is one immutable page snapshot as persisted by a PageStore. It
// contains only core values; parsing artifacts and diagnostics are not stored.
type StoredPage struct {
	Page          Page
	Revision      Revision
	Relationships []Relationship
}

// PageStore is the read/write port for page snapshots. Implementations own
// persistence and atomicity, including base checks, path availability, and
// page identity uniqueness.
type PageStore interface {
	// ReadPage returns the current snapshot at pagePath, or ErrNotFound.
	ReadPage(ctx context.Context, pagePath string) (StoredPage, error)
	// ReadRevisions returns snapshots for pageID newest first, or ErrNotFound
	// when the page identity has never been stored.
	ReadRevisions(ctx context.Context, pageID PageID) ([]StoredPage, error)
	// CommitSnapshot atomically stores snapshot when the current page at
	// snapshot.Page.Path() still has revision base (empty base means create:
	// the path and page identity must be free).
	CommitSnapshot(ctx context.Context, base RevisionID, snapshot StoredPage) error
	// MoveAddress moves the page from from to to when the page at from still
	// has revision base and to is currently unused.
	MoveAddress(ctx context.Context, base RevisionID, from, to Path, moved Page) error
}

// PageRevisionStore is an optional read port for loading one exact historical
// revision. Keeping it separate from PageStore avoids forcing every store to
// expose revision-by-ID lookup.
type PageRevisionStore interface {
	ReadRevision(ctx context.Context, pageID PageID, revisionID RevisionID) (StoredPage, error)
}

// ReadRevision reads one exact historical snapshot for pageID. Unlike
// ReadPage it never returns the current head by address; the revision must be
// stored for that page.
func ReadRevision(ctx context.Context, store PageRevisionStore, pageID PageID, revisionID RevisionID) (StoredPage, error) {
	if _, err := core.NewPageID(string(pageID)); err != nil {
		return StoredPage{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if _, err := core.NewRevisionID(string(revisionID)); err != nil {
		return StoredPage{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	snapshot, err := store.ReadRevision(ctx, pageID, revisionID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return StoredPage{}, fmt.Errorf("%w: %s@%s", ErrNotFound, pageID, revisionID)
		}
		return StoredPage{}, err
	}
	snapshot.Relationships = slices.Clone(snapshot.Relationships)
	return snapshot, nil
}

// PageCatalog is the read-side query port used by workflows that must visit
// all current pages (for example rename link repair). Implementations return
// current immutable snapshots and must not expose storage handles.
type PageCatalog interface {
	ListPages(ctx context.Context) ([]StoredPage, error)
}

// RevisionIDs supplies revision identities for workflows that create new
// revisions; keeping it as a port makes workflows deterministic in tests and
// lets callers choose their ID policy.
type RevisionIDs interface {
	NextRevisionID() RevisionID
}

// ReadPage reads the current immutable snapshot for a page address.
func ReadPage(ctx context.Context, store PageStore, pagePath string) (StoredPage, error) {
	clean, err := validateStorePagePath(pagePath)
	if err != nil {
		return StoredPage{}, err
	}
	snapshot, err := store.ReadPage(ctx, clean)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return StoredPage{}, fmt.Errorf("%w: %s", ErrNotFound, clean)
		}
		return StoredPage{}, err
	}
	return snapshot, nil
}

// ReadRevisions returns stored revisions for a page identity, newest first.
func ReadRevisions(ctx context.Context, store PageStore, pageID PageID) ([]StoredPage, error) {
	if _, err := core.NewPageID(string(pageID)); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	revisions, err := store.ReadRevisions(ctx, pageID)
	if err != nil {
		return nil, err
	}
	return slices.Clone(revisions), nil
}

// CommitRevision atomically appends one revision snapshot. An empty base
// creates a new page; otherwise the stored page at the snapshot's address must
// still be at base and carry the same page identity.
func CommitRevision(ctx context.Context, store PageStore, base RevisionID, draft BuildResult) (BuildResult, error) {
	pagePath, err := validateStorePagePath(string(draft.Page.Path()))
	if err != nil {
		return BuildResult{}, err
	}
	if string(draft.Page.Path()) != pagePath {
		return BuildResult{}, fmt.Errorf("%w: page path is not canonical", ErrInvalid)
	}
	if draft.Page.ID() == "" || draft.Revision.ID() == "" {
		return BuildResult{}, fmt.Errorf("%w: page and revision identities are required", ErrInvalid)
	}
	if draft.Revision.Page() != draft.Page.ID() || draft.Page.Current() != draft.Revision.ID() {
		return BuildResult{}, fmt.Errorf("%w: page and revision do not match", ErrInvalid)
	}

	current, err := store.ReadPage(ctx, pagePath)
	switch {
	case base == "":
		if err == nil {
			return BuildResult{}, fmt.Errorf("%w: %s", ErrPathTaken, pagePath)
		}
		if !errors.Is(err, ErrNotFound) {
			return BuildResult{}, err
		}
	case err != nil:
		if errors.Is(err, ErrNotFound) {
			return BuildResult{}, fmt.Errorf("%w: %s", ErrNotFound, pagePath)
		}
		return BuildResult{}, err
	default:
		if !current.Page.Accepts(base) {
			return BuildResult{}, fmt.Errorf("%w: %s", ErrStale, pagePath)
		}
		if current.Page.ID() != draft.Page.ID() {
			return BuildResult{}, fmt.Errorf("%w: %s", ErrPageMismatch, pagePath)
		}
	}

	snapshot := StoredPage{
		Page:          draft.Page,
		Revision:      draft.Revision,
		Relationships: slices.Clone(draft.Relationships),
	}
	if err := store.CommitSnapshot(ctx, base, snapshot); err != nil {
		return BuildResult{}, err
	}
	return BuildResult{
		Page:          draft.Page,
		Revision:      draft.Revision,
		Relationships: slices.Clone(draft.Relationships),
		Diagnostics:   slices.Clone(draft.Diagnostics),
	}, nil
}

// MovePage moves an existing page address without changing its identity or
// current revision. The base revision must be current and the destination path
// must be currently unused.
func MovePage(ctx context.Context, store PageStore, base RevisionID, from, to Path) (Page, error) {
	fromClean, err := validateStorePagePath(string(from))
	if err != nil {
		return Page{}, err
	}
	toClean, err := validateStorePagePath(string(to))
	if err != nil {
		return Page{}, err
	}
	if fromClean == toClean {
		return Page{}, fmt.Errorf("%w: source and destination are identical", ErrInvalid)
	}
	current, err := store.ReadPage(ctx, fromClean)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return Page{}, fmt.Errorf("%w: %s", ErrNotFound, fromClean)
		}
		return Page{}, err
	}
	if !current.Page.Accepts(base) {
		return Page{}, fmt.Errorf("%w: %s", ErrStale, fromClean)
	}
	moved, err := current.Page.Move(Path(toClean))
	if err != nil {
		return Page{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if _, err := store.ReadPage(ctx, toClean); err == nil {
		return Page{}, fmt.Errorf("%w: %s", ErrPathTaken, toClean)
	} else if !errors.Is(err, ErrNotFound) {
		return Page{}, err
	}
	if err := store.MoveAddress(ctx, base, Path(fromClean), Path(toClean), moved); err != nil {
		return Page{}, err
	}
	return moved, nil
}

func validateStorePagePath(raw string) (string, error) {
	clean, err := document.ValidatePagePath(raw)
	if err != nil {
		return "", fmt.Errorf("%w: %s", ErrInvalidPath, raw)
	}
	return clean, nil
}
