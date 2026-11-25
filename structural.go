package main

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type storedPage struct {
	ID         string
	Path       string
	Title      string
	RevisionID string
	Body       string
	Archived   bool
}

var wikiLinkPattern = regexp.MustCompile(`\[\[([a-z0-9]+(?:-[a-z0-9]+)*)(\|[^\]]*)?\]\]`)
var markdownLinkPattern = regexp.MustCompile(`(\]\()([^)]*)(\))`)

func (s *wikiStore) renamePage(runID, actionID, pageRef, expectedRevision, newPath string) error {
	if !strings.HasPrefix(pageRef, "page:") || !validPagePath(newPath) {
		return &blockedActionError{reason: "Rename target or page reference is invalid."}
	}
	oldPath := strings.TrimPrefix(pageRef, "page:")
	if oldPath == newPath {
		return &blockedActionError{reason: "Rename target must differ from the current page path."}
	}
	pages, err := s.loadPagesForStructure()
	if err != nil {
		return err
	}
	source, ok := findStoredPage(pages, oldPath)
	if !ok || source.Archived || source.RevisionID != expectedRevision {
		return &blockedActionError{reason: "Source page is missing, archived, or changed since planning."}
	}
	if _, exists := findStoredPage(pages, newPath); exists {
		return &blockedActionError{reason: "Rename target path already exists."}
	}
	if _, err := os.Stat(filepath.Join(s.wikiDir, newPath+".md")); err == nil {
		return &blockedActionError{reason: "Rename target file already exists."}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("check rename target file: %w", err)
	}

	rewritten := make(map[string]string)
	for _, page := range pages {
		body, changed := rewriteInternalPageLinks(page.Body, oldPath, newPath)
		if changed {
			rewritten[page.ID] = body
		}
	}
	sourceBody := source.Body
	if body, changed := rewritten[source.ID]; changed {
		sourceBody = body
		delete(rewritten, source.ID)
	}
	mutations := []pageFileMutation{
		{Target: filepath.Join(s.wikiDir, oldPath+".md")},
		{Target: filepath.Join(s.wikiDir, newPath+".md"), Content: &sourceBody},
	}
	affected := make([]storedPage, 0, len(rewritten))
	for _, page := range pages {
		if body, changed := rewritten[page.ID]; changed {
			affected = append(affected, page)
			mutations = append(mutations, pageFileMutation{
				Target:  filepath.Join(s.wikiDir, page.Path+".md"),
				Content: &body,
			})
		}
	}

	validate := func(tx *sql.Tx) error {
		if err := verifyPageRevision(tx, source.ID, oldPath, expectedRevision); err != nil {
			return err
		}
		if _, exists, err := pageIDAtPath(tx, newPath); err != nil {
			return err
		} else if exists {
			return &blockedActionError{reason: "Rename target path was created while the action was being prepared."}
		}
		for _, page := range affected {
			if err := verifyPageRevision(tx, page.ID, page.Path, page.RevisionID); err != nil {
				return &blockedActionError{reason: "An inbound page changed while the rename was being prepared."}
			}
		}
		return nil
	}
	update := func(tx *sql.Tx) error {
		revisionID, title, _, err := insertPageRevisionTx(tx, source.ID, source.RevisionID, sourceBody, newPath, runID, actionID, nil)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE pages SET path = ?, title = ?, current_revision_id = ? WHERE id = ?`,
			newPath, title, revisionID, source.ID); err != nil {
			return fmt.Errorf("rename page record: %w", err)
		}
		for _, page := range affected {
			body := rewritten[page.ID]
			revisionID, title, _, err := insertPageRevisionTx(tx, page.ID, page.RevisionID, body, page.Path, runID, actionID, nil)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(`UPDATE pages SET title = ?, current_revision_id = ? WHERE id = ?`,
				title, revisionID, page.ID); err != nil {
				return fmt.Errorf("update inbound page revision: %w", err)
			}
		}
		result, err := json.Marshal(map[string]any{
			"from":          oldPath,
			"to":            newPath,
			"links_updated": len(affected),
		})
		if err != nil {
			return fmt.Errorf("encode rename result: %w", err)
		}
		if err := completeActionTx(tx, runID, actionID, "page.renamed", string(result), map[string]any{
			"from": oldPath, "to": newPath, "links_updated": len(affected),
		}); err != nil {
			return err
		}
		return nil
	}
	return s.commitFileSet(runID, actionID, mutations, validate, update)
}

func (s *wikiStore) mergePages(runID, actionID, sourcePageRef, sourceRevision, targetPageRef, targetRevision, content string, sourceRefs []string) error {
	if !strings.HasPrefix(sourcePageRef, "page:") || !strings.HasPrefix(targetPageRef, "page:") {
		return &blockedActionError{reason: "Merge page references are invalid."}
	}
	sourcePath := strings.TrimPrefix(sourcePageRef, "page:")
	targetPath := strings.TrimPrefix(targetPageRef, "page:")
	if sourcePath == targetPath || strings.TrimSpace(content) == "" {
		return &blockedActionError{reason: "Merge requires two different pages and non-empty content."}
	}
	pages, err := s.loadPagesForStructure()
	if err != nil {
		return err
	}
	source, sourceOK := findStoredPage(pages, sourcePath)
	target, targetOK := findStoredPage(pages, targetPath)
	if !sourceOK || !targetOK || source.Archived || target.Archived ||
		source.RevisionID != sourceRevision || target.RevisionID != targetRevision {
		return &blockedActionError{reason: "Merge source or target is missing, archived, or changed since planning."}
	}

	rewritten := make(map[string]string)
	for _, page := range pages {
		if page.ID == source.ID {
			continue
		}
		body, changed := rewriteInternalPageLinks(page.Body, sourcePath, targetPath)
		if changed {
			rewritten[page.ID] = body
		}
	}
	targetBody, _ := rewriteInternalPageLinks(content, sourcePath, targetPath)
	delete(rewritten, target.ID)
	mutations := []pageFileMutation{{
		Target:  filepath.Join(s.wikiDir, target.Path+".md"),
		Content: &targetBody,
	}}
	affected := make([]storedPage, 0, len(rewritten))
	for _, page := range pages {
		if body, changed := rewritten[page.ID]; changed {
			affected = append(affected, page)
			mutations = append(mutations, pageFileMutation{
				Target:  filepath.Join(s.wikiDir, page.Path+".md"),
				Content: &body,
			})
		}
	}

	validate := func(tx *sql.Tx) error {
		if err := verifyPageRevision(tx, source.ID, sourcePath, sourceRevision); err != nil {
			return err
		}
		if err := verifyPageRevision(tx, target.ID, targetPath, targetRevision); err != nil {
			return err
		}
		for _, page := range affected {
			if err := verifyPageRevision(tx, page.ID, page.Path, page.RevisionID); err != nil {
				return &blockedActionError{reason: "An inbound page changed while the merge was being prepared."}
			}
		}
		return nil
	}
	update := func(tx *sql.Tx) error {
		linkedSources, err := revisionSourcesTx(tx, target.RevisionID, source.RevisionID, sourceRefs)
		if err != nil {
			return err
		}
		targetNewRevision, title, _, err := insertPageRevisionTx(tx, target.ID, target.RevisionID, targetBody, targetPath,
			runID, actionID, linkedSources)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE pages SET title = ?, current_revision_id = ? WHERE id = ?`,
			title, targetNewRevision, target.ID); err != nil {
			return fmt.Errorf("update merge target: %w", err)
		}
		if _, err := tx.Exec(`UPDATE pages SET archived = 1 WHERE id = ?`, source.ID); err != nil {
			return fmt.Errorf("archive merge source: %w", err)
		}
		for _, page := range affected {
			body := rewritten[page.ID]
			revisionID, title, _, err := insertPageRevisionTx(tx, page.ID, page.RevisionID, body, page.Path, runID, actionID, nil)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(`UPDATE pages SET title = ?, current_revision_id = ? WHERE id = ?`,
				title, revisionID, page.ID); err != nil {
				return fmt.Errorf("update merged inbound page: %w", err)
			}
		}
		result, err := json.Marshal(map[string]any{
			"source":             sourcePath,
			"target":             targetPath,
			"links_updated":      len(affected),
			"target_revision_id": targetNewRevision,
		})
		if err != nil {
			return fmt.Errorf("encode merge result: %w", err)
		}
		return completeActionTx(tx, runID, actionID, "pages.merged", string(result), map[string]any{
			"source": sourcePath, "target": targetPath, "links_updated": len(affected),
		})
	}
	return s.commitFileSet(runID, actionID, mutations, validate, update)
}

func (s *wikiStore) loadPagesForStructure() ([]storedPage, error) {
	rows, err := s.db.Query(`SELECT p.id, p.path, p.title, p.current_revision_id, p.archived, r.sha256
		FROM pages p JOIN page_revisions r ON r.id = p.current_revision_id ORDER BY p.path`)
	if err != nil {
		return nil, fmt.Errorf("load pages for structural action: %w", err)
	}
	defer rows.Close()
	var pages []storedPage
	for rows.Next() {
		var page storedPage
		var archived int
		var expectedHash string
		if err := rows.Scan(&page.ID, &page.Path, &page.Title, &page.RevisionID, &archived, &expectedHash); err != nil {
			return nil, fmt.Errorf("read page for structural action: %w", err)
		}
		page.Archived = archived == 1
		body, err := os.ReadFile(filepath.Join(s.wikiDir, page.Path+".md"))
		if err != nil {
			return nil, fmt.Errorf("read page %q for structural action: %w", page.Path, err)
		}
		page.Body = string(body)
		hash := sha256.Sum256(body)
		if hex.EncodeToString(hash[:]) != expectedHash {
			return nil, &blockedActionError{reason: fmt.Sprintf("Page %q differs from its stored revision.", page.Path)}
		}
		pages = append(pages, page)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate structural pages: %w", err)
	}
	return pages, nil
}

func (s *wikiStore) validatePlanActionScopes(actions []maintenanceAction) error {
	pages, err := s.loadPagesForStructure()
	if err != nil {
		return err
	}
	existing := make(map[string]storedPage, len(pages))
	for _, page := range pages {
		existing[page.Path] = page
	}
	owners := make(map[string]string)
	structuralScopes := make(map[string]map[string]bool)
	for _, action := range actions {
		input, err := decodeActionInput(action.Type, action.Input)
		if err != nil {
			return err
		}
		var directTargets []string
		switch action.Type {
		case "create_page":
			if _, exists := existing[input.Path]; exists {
				return &blockedActionError{reason: fmt.Sprintf("Create target %q already exists.", input.Path)}
			}
			directTargets = append(directTargets, input.Path)
		case "update_page", "archive_page":
			directTargets = append(directTargets, strings.TrimPrefix(input.PageRef, "page:"))
		case "rename_page":
			oldPath := strings.TrimPrefix(input.PageRef, "page:")
			directTargets = append(directTargets, oldPath, input.NewPath)
			scope := map[string]bool{oldPath: true, input.NewPath: true}
			for _, page := range pages {
				if _, changed := rewriteInternalPageLinks(page.Body, oldPath, input.NewPath); changed {
					scope[page.Path] = true
				}
			}
			structuralScopes[action.ID] = scope
		case "merge_pages":
			sourcePath := strings.TrimPrefix(input.SourcePageRef, "page:")
			targetPath := strings.TrimPrefix(input.TargetPageRef, "page:")
			directTargets = append(directTargets, sourcePath, targetPath)
			scope := map[string]bool{sourcePath: true, targetPath: true}
			for _, page := range pages {
				if _, changed := rewriteInternalPageLinks(page.Body, sourcePath, targetPath); changed {
					scope[page.Path] = true
				}
			}
			structuralScopes[action.ID] = scope
		}
		for _, path := range directTargets {
			if owner, exists := owners[path]; exists && owner != action.ID {
				return &blockedActionError{reason: fmt.Sprintf("Actions %q and %q overlap on page %q.", owner, action.ID, path)}
			}
			owners[path] = action.ID
		}
	}
	for actionID, scope := range structuralScopes {
		for path := range scope {
			if owner, exists := owners[path]; exists && owner != actionID {
				return &blockedActionError{reason: fmt.Sprintf("Structural action %q overlaps action %q on page %q.", actionID, owner, path)}
			}
		}
	}
	return nil
}

func findStoredPage(pages []storedPage, path string) (storedPage, bool) {
	for _, page := range pages {
		if page.Path == path {
			return page, true
		}
	}
	return storedPage{}, false
}

func rewriteInternalPageLinks(content, oldPath, newPath string) (string, bool) {
	changed := false
	content = wikiLinkPattern.ReplaceAllStringFunc(content, func(link string) string {
		parts := wikiLinkPattern.FindStringSubmatch(link)
		if len(parts) < 3 || parts[1] != oldPath {
			return link
		}
		changed = true
		return "[[" + newPath + parts[2] + "]]"
	})
	content = markdownLinkPattern.ReplaceAllStringFunc(content, func(link string) string {
		parts := markdownLinkPattern.FindStringSubmatch(link)
		if len(parts) != 4 {
			return link
		}
		newTarget, ok := rewriteMarkdownTarget(parts[2], oldPath, newPath)
		if !ok {
			return link
		}
		changed = true
		return parts[1] + newTarget + parts[3]
	})
	return content, changed
}

func rewriteMarkdownTarget(target, oldPath, newPath string) (string, bool) {
	if strings.Contains(target, "://") || strings.HasPrefix(target, "#") || strings.HasPrefix(target, "mailto:") {
		return target, false
	}
	value := target
	prefix := ""
	switch {
	case strings.HasPrefix(value, "/wiki/"):
		prefix = "/wiki/"
		value = strings.TrimPrefix(value, prefix)
	case strings.HasPrefix(value, "./"):
		prefix = "./"
		value = strings.TrimPrefix(value, prefix)
	}
	suffix := ""
	if index := strings.IndexAny(value, "?#"); index >= 0 {
		suffix = value[index:]
		value = value[:index]
	}
	extension := ""
	if strings.HasSuffix(value, ".md") {
		extension = ".md"
		value = strings.TrimSuffix(value, extension)
	}
	if value != oldPath {
		return target, false
	}
	return prefix + newPath + extension + suffix, true
}

func verifyPageRevision(tx *sql.Tx, pageID, path, revisionID string) error {
	var currentRevision string
	var currentPath string
	var archived int
	if err := tx.QueryRow(`SELECT path, current_revision_id, archived FROM pages WHERE id = ?`, pageID).
		Scan(&currentPath, &currentRevision, &archived); err != nil {
		return &blockedActionError{reason: "A structural action target no longer exists."}
	}
	if currentPath != path || archived == 1 || currentRevision != revisionID {
		return &blockedActionError{reason: "A structural action target changed while the action was being prepared."}
	}
	return nil
}

func pageIDAtPath(tx *sql.Tx, path string) (string, bool, error) {
	var id string
	err := tx.QueryRow(`SELECT id FROM pages WHERE path = ?`, path).Scan(&id)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("check page path: %w", err)
	}
	return id, true, nil
}

func insertPageRevisionTx(tx *sql.Tx, pageID, previousRevision, content, fallbackPath, runID, actionID string, sourceIDs []string) (string, string, string, error) {
	revisionID, err := newID("rev-")
	if err != nil {
		return "", "", "", err
	}
	var revision int
	if err := tx.QueryRow(`SELECT COALESCE(MAX(revision), 0) + 1 FROM page_revisions WHERE page_id = ?`, pageID).Scan(&revision); err != nil {
		return "", "", "", fmt.Errorf("allocate page revision: %w", err)
	}
	hash := sha256.Sum256([]byte(content))
	hashText := hex.EncodeToString(hash[:])
	if _, err := tx.Exec(`INSERT INTO page_revisions
		(id, page_id, revision, content, sha256, run_id, action_id, previous_revision_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		revisionID, pageID, revision, content, hashText, nullableString(runID),
		nullableString(actionDBID(runID, actionID)), nullableString(previousRevision), utcNow()); err != nil {
		return "", "", "", fmt.Errorf("insert page revision: %w", err)
	}
	if sourceIDs == nil && previousRevision != "" {
		sourceIDs, err = revisionSourcesTx(tx, previousRevision)
		if err != nil {
			return "", "", "", err
		}
	}
	for _, sourceID := range sourceIDs {
		if _, err := tx.Exec(`INSERT INTO page_revision_sources (revision_id, source_version_id) VALUES (?, ?)`,
			revisionID, sourceID); err != nil {
			return "", "", "", fmt.Errorf("copy page revision source: %w", err)
		}
	}
	return revisionID, titleFromMarkdown(content, fallbackPath), hashText, nil
}

func revisionSourcesTx(tx *sql.Tx, revisions ...any) ([]string, error) {
	unique := make(map[string]bool)
	for _, revision := range revisions {
		switch value := revision.(type) {
		case string:
			if value == "" {
				continue
			}
			if strings.HasPrefix(value, "source-version:") {
				unique[strings.TrimPrefix(value, "source-version:")] = true
				continue
			}
			rows, err := tx.Query(`SELECT source_version_id FROM page_revision_sources WHERE revision_id = ?`, value)
			if err != nil {
				return nil, fmt.Errorf("read revision source links: %w", err)
			}
			for rows.Next() {
				var sourceID string
				if err := rows.Scan(&sourceID); err != nil {
					rows.Close()
					return nil, fmt.Errorf("read revision source link: %w", err)
				}
				unique[sourceID] = true
			}
			if err := rows.Close(); err != nil {
				return nil, fmt.Errorf("close revision source links: %w", err)
			}
		case []string:
			for _, ref := range value {
				unique[strings.TrimPrefix(ref, "source-version:")] = true
			}
		}
	}
	values := make([]string, 0, len(unique))
	for sourceID := range unique {
		values = append(values, sourceID)
	}
	return values, nil
}

func completeActionTx(tx *sql.Tx, runID, actionID, eventType, resultJSON string, payload any) error {
	result, err := tx.Exec(`UPDATE maintenance_actions SET status = 'succeeded', result_json = ?
		WHERE id = ? AND status = 'planned'`, resultJSON, actionDBID(runID, actionID))
	if err != nil {
		return fmt.Errorf("complete structural action: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil || changed != 1 {
		if err == nil {
			err = fmt.Errorf("expected one planned action, updated %d", changed)
		}
		return fmt.Errorf("complete structural action: %w", err)
	}
	if err := insertEvent(tx, runID, actionDBID(runID, actionID), eventType, payload, utcNow()); err != nil {
		return err
	}
	return nil
}
