package assemble

import (
	"fmt"
	"sort"
	"strings"

	"karo/internal/core"
	"karo/internal/resolve"
)

// Result is the core value set produced for one page snapshot. Citations are
// carried by Revision; Relationships are derived and never stored in Revision.
type Result struct {
	Page          core.Page
	Revision      core.Revision
	Relationships []core.Relationship
}

// Assemble converts a resolved document, its revision ID, and the exact raw
// file bytes into core values. Diagnostics never block assembly; only broken
// identity, path, revision, or citation values are errors.
func Assemble(resolved resolve.ResolvedDocument, revisionID core.RevisionID, raw []byte) (Result, error) {
	pageID, err := core.NewPageID(resolved.Source.Meta.ID)
	if err != nil {
		return Result{}, fmt.Errorf("assemble: %w", err)
	}
	pagePath, err := core.NewPath(resolved.Source.Path)
	if err != nil {
		return Result{}, fmt.Errorf("assemble: %w", err)
	}
	if _, err := core.NewRevisionID(string(revisionID)); err != nil {
		return Result{}, fmt.Errorf("assemble: %w", err)
	}

	citations := make([]core.Citation, 0)
	seenSources := make(map[string]bool)
	for _, link := range resolved.Links {
		if link.Role != resolve.RoleCitation {
			continue
		}
		if link.Locator == "" {
			return Result{}, fmt.Errorf("assemble: %w: citation %q has no source locator", core.ErrInvalid, link.Text)
		}
		if seenSources[link.Locator] {
			continue
		}
		source, err := core.NewSourceLocator(link.Locator)
		if err != nil {
			return Result{}, fmt.Errorf("assemble: %w", err)
		}
		citation, err := core.NewCitation(revisionID, source)
		if err != nil {
			return Result{}, fmt.Errorf("assemble: %w", err)
		}
		seenSources[link.Locator] = true
		citations = append(citations, citation)
	}

	revision, err := core.NewRevision(revisionID, pageID, core.NewContent(raw), citations)
	if err != nil {
		return Result{}, fmt.Errorf("assemble: %w", err)
	}
	page, err := core.NewPage(pageID, pagePath, revisionID)
	if err != nil {
		return Result{}, fmt.Errorf("assemble: %w", err)
	}

	relationships := make([]core.Relationship, 0)
	seenTargets := make(map[core.PageID]bool)
	for _, link := range resolved.Links {
		if link.Role != resolve.RolePage || link.Page == "" || link.Page == pageID || seenTargets[link.Page] {
			continue
		}
		rel, err := core.NewRelationship(pageID, link.Page, core.RelationLink)
		if err != nil {
			return Result{}, fmt.Errorf("assemble: %w", err)
		}
		seenTargets[link.Page] = true
		relationships = append(relationships, rel)
	}
	sort.Slice(relationships, func(i, j int) bool {
		return strings.Compare(string(relationships[i].To()), string(relationships[j].To())) < 0
	})

	return Result{Page: page, Revision: revision, Relationships: relationships}, nil
}
