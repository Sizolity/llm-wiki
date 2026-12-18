package wiki

import (
	"context"
	"fmt"
	"strings"

	"karo/internal/document"
	"karo/internal/utils"
)

// RenameResult reports the moved page and the link-repair revisions committed after it.
type RenameResult struct {
	Moved   Page
	Updated []BuildResult
}

// RenamePageAndRepairLinks moves a page and then rewrites links that point at its old address. The snapshot must reflect the workspace after the move.
func RenamePageAndRepairLinks(ctx context.Context, store PageStore, catalog PageCatalog, ids RevisionIDs, snap Snapshot, base RevisionID, from, to Path, meta ...RevisionMeta) (RenameResult, error) {
	moved, err := MovePage(ctx, store, base, from, to)
	if err != nil {
		return RenameResult{}, err
	}
	oldClean, err := validateStorePagePath(string(from))
	if err != nil {
		return RenameResult{Moved: moved}, err
	}
	newClean, err := validateStorePagePath(string(to))
	if err != nil {
		return RenameResult{Moved: moved}, err
	}
	updated, err := RepairMovedLinks(ctx, store, catalog, ids, snap, moved.ID(), oldClean, newClean, meta...)
	return RenameResult{Moved: moved, Updated: updated}, err
}

// RepairMovedLinks rewrites links from oldPath to newPath relative to each page. Already repaired pages are skipped.
func RepairMovedLinks(ctx context.Context, store PageStore, catalog PageCatalog, ids RevisionIDs, snap Snapshot, pageID PageID, oldPath, newPath string, meta ...RevisionMeta) ([]BuildResult, error) {
	oldClean, err := validateStorePagePath(oldPath)
	if err != nil {
		return nil, err
	}
	newClean, err := validateStorePagePath(newPath)
	if err != nil {
		return nil, err
	}
	pages, err := catalog.ListPages(ctx)
	if err != nil {
		return nil, err
	}
	updated := make([]BuildResult, 0)
	for _, stored := range pages {
		if err := ctx.Err(); err != nil {
			return updated, err
		}
		pagePath := string(stored.Page.Path())
		raw := stored.Revision.Content().Body()
		doc, err := document.Parse(pagePath, raw)
		if err != nil {
			return updated, fmt.Errorf("wiki: repair %s: %w", pagePath, err)
		}
		resolved := document.Resolve(doc, snapshotBridge{snap})
		replacements := make(map[string]string)
		for _, link := range resolved.Links {
			if !linkTargetsOldPage(link, pageID, oldClean) {
				continue
			}
			target := utils.RelPath(pagePath, newClean)
			if link.Fragment != "" {
				target += "#" + link.Fragment
			}
			replacements[link.Target] = target
		}
		if len(replacements) == 0 {
			continue
		}
		newRaw, changed, err := document.RewriteTargets(raw, doc, func(target string) (string, bool) {
			replacement, ok := replacements[target]
			return replacement, ok
		})
		if err != nil {
			return updated, fmt.Errorf("wiki: repair %s: %w", pagePath, err)
		}
		if !changed {
			continue
		}
		if ids == nil {
			return updated, fmt.Errorf("%w: revision ID source is required", ErrInvalid)
		}
		draft, err := BuildDraft(pagePath, newRaw, ids.NextRevisionID(), snap, meta...)
		if err != nil {
			return updated, err
		}
		committed, err := CommitRevision(ctx, store, stored.Page.Current(), draft)
		if err != nil {
			return updated, err
		}
		updated = append(updated, committed)
	}
	return updated, nil
}

func linkTargetsOldPage(link document.ResolvedLink, pageID PageID, oldClean string) bool {
	if link.Role != document.RolePage || link.Locator != oldClean || strings.TrimSpace(link.Target) == "" {
		return false
	}
	return link.Page == pageID || link.Page == ""
}
