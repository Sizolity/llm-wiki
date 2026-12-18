package document

import (
	"fmt"
	"slices"
	"strings"

	"karo/internal/core"
)

// Result is the core value set produced for one page snapshot.
type Result struct {
	Page          core.Page
	Revision      core.Revision
	Relationships []core.Relationship
}

// Assemble converts a resolved document, revision ID, and raw bytes into core values.
func Assemble(resolved ResolvedDocument, revisionID core.RevisionID, raw []byte, meta ...core.RevisionMeta) (Result, error) {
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
		if link.Role != RoleCitation {
			continue
		}
		if link.Locator == "" {
			return Result{}, fmt.Errorf("assemble: %w: citation %q has no source locator", core.ErrInvalid, link.Text)
		}
		if seenSources[link.Locator] {
			continue
		}
		source, err := core.NewSource(link.Locator)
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

	revision, err := core.NewRevision(revisionID, pageID, core.NewContent(raw), citations, meta...)
	if err != nil {
		return Result{}, fmt.Errorf("assemble: %w", err)
	}
	page, err := core.NewPage(pageID, pagePath, revisionID)
	if err != nil {
		return Result{}, fmt.Errorf("assemble: %w", err)
	}

	targets := make([]core.PageID, 0)
	seenTargets := make(map[core.PageID]bool)
	for _, link := range resolved.Links {
		if link.Role != RolePage || link.Page == "" || link.Page == pageID || seenTargets[link.Page] {
			continue
		}
		seenTargets[link.Page] = true
		targets = append(targets, link.Page)
	}
	slices.SortFunc(targets, func(a, b core.PageID) int {
		return strings.Compare(string(a), string(b))
	})
	relationships := make([]core.Relationship, 0, len(targets))
	for _, target := range targets {
		rel, err := core.NewRelationship(pageID, target, core.RelationLink)
		if err != nil {
			return Result{}, fmt.Errorf("assemble: %w", err)
		}
		relationships = append(relationships, rel)
	}

	return Result{Page: page, Revision: revision, Relationships: relationships}, nil
}
