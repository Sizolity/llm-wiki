package wiki

import (
	"context"
)

// BuildDraft composes ParsePage -> ResolveLinks -> AssembleRevision without
// writing any state. It is the pure preparation step for write workflows.
func BuildDraft(pagePath string, raw []byte, revisionID RevisionID, snap Snapshot, meta ...RevisionMeta) (BuildResult, error) {
	return Build(pagePath, raw, revisionID, snap, meta...)
}

// CreatePage builds a new page draft and atomically commits it with an empty
// base revision.
func CreatePage(ctx context.Context, store PageStore, pagePath string, raw []byte, revisionID RevisionID, snap Snapshot, meta ...RevisionMeta) (BuildResult, error) {
	draft, err := BuildDraft(pagePath, raw, revisionID, snap, meta...)
	if err != nil {
		return BuildResult{}, err
	}
	return CommitRevision(ctx, store, "", draft)
}

// RevisePage builds a new revision draft for an existing page and atomically
// commits it when base is still current.
func RevisePage(ctx context.Context, store PageStore, pagePath string, base RevisionID, raw []byte, revisionID RevisionID, snap Snapshot, meta ...RevisionMeta) (BuildResult, error) {
	draft, err := BuildDraft(pagePath, raw, revisionID, snap, meta...)
	if err != nil {
		return BuildResult{}, err
	}
	return CommitRevision(ctx, store, base, draft)
}

// RenamePage moves a page to a new address, preserving its identity and
// current revision.
func RenamePage(ctx context.Context, store PageStore, base RevisionID, from, to Path) (Page, error) {
	return MovePage(ctx, store, base, from, to)
}
