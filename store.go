package main

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type wikiStore struct {
	root    string
	rawDir  string
	wikiDir string
	db      *sql.DB
}

type wikiPage struct {
	ID         string
	Slug       string
	Title      string
	Body       string
	RevisionID string
	Revision   int
	Archived   bool
	Sources    []pageSourceLink
}

type pageSourceLink struct {
	VersionID string
	Title     string
	Version   int
	Filename  string
}

func newWikiStore(root string) (*wikiStore, error) {
	store := &wikiStore{
		root:    root,
		rawDir:  filepath.Join(root, "raw"),
		wikiDir: filepath.Join(root, "wiki"),
	}
	if err := os.MkdirAll(store.rawDir, 0o755); err != nil {
		return nil, fmt.Errorf("create raw source directory: %w", err)
	}
	if err := os.MkdirAll(store.wikiDir, 0o755); err != nil {
		return nil, fmt.Errorf("create wiki directory: %w", err)
	}
	db, err := openWikiDatabase(root)
	if err != nil {
		return nil, err
	}
	store.db = db
	if err := store.recoverPageCommits(); err != nil {
		store.db.Close()
		return nil, err
	}
	if err := store.cleanupSourceSnapshots(); err != nil {
		store.db.Close()
		return nil, err
	}
	if err := store.markInterruptedRuns(); err != nil {
		store.db.Close()
		return nil, err
	}
	if err := store.importExistingPages(); err != nil {
		store.db.Close()
		return nil, err
	}
	return store, nil
}

func (s *wikiStore) close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *wikiStore) listPages() ([]wikiPage, error) {
	rows, err := s.db.Query(`SELECT path FROM pages WHERE archived = 0 ORDER BY path`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var paths []string
	for rows.Next() {
		var path string
		if err := rows.Scan(&path); err != nil {
			return nil, fmt.Errorf("read wiki page path: %w", err)
		}
		paths = append(paths, path)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wiki page paths: %w", err)
	}

	pages := make([]wikiPage, 0, len(paths))
	for _, path := range paths {
		page, err := s.readPage(path)
		if err != nil {
			return nil, err
		}
		pages = append(pages, *page)
	}
	sort.Slice(pages, func(i, j int) bool {
		iOverview := pages[i].Slug == "overview"
		jOverview := pages[j].Slug == "overview"
		if iOverview != jOverview {
			return iOverview
		}
		return strings.ToLower(pages[i].Title) < strings.ToLower(pages[j].Title)
	})
	return pages, nil
}

func (s *wikiStore) readPage(slug string) (*wikiPage, error) {
	if slug == "" || strings.ContainsAny(slug, `/\`) || strings.Contains(slug, "..") {
		return nil, os.ErrNotExist
	}
	var page wikiPage
	var archived int
	err := s.db.QueryRow(`SELECT p.id, p.title, p.current_revision_id, p.archived, r.revision
		FROM pages p JOIN page_revisions r ON r.id = p.current_revision_id WHERE p.path = ?`, slug).
		Scan(&page.ID, &page.Title, &page.RevisionID, &archived, &page.Revision)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, os.ErrNotExist
	}
	if err != nil {
		return nil, err
	}
	body, err := os.ReadFile(filepath.Join(s.wikiDir, slug+".md"))
	if err != nil {
		return nil, err
	}
	page.Slug = slug
	page.Body = string(body)
	page.Archived = archived == 1
	if page.Title == "" {
		page.Title = titleFromMarkdown(page.Body, slug)
	}
	rows, err := s.db.Query(`SELECT v.id, s.title, v.version, v.original_filename
		FROM page_revision_sources prs
		JOIN source_versions v ON v.id = prs.source_version_id
		JOIN sources s ON s.id = v.source_id
		WHERE prs.revision_id = ? ORDER BY s.title, v.version`, page.RevisionID)
	if err != nil {
		return nil, fmt.Errorf("load page source links: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var source pageSourceLink
		if err := rows.Scan(&source.VersionID, &source.Title, &source.Version, &source.Filename); err != nil {
			return nil, fmt.Errorf("read page source link: %w", err)
		}
		page.Sources = append(page.Sources, source)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate page source links: %w", err)
	}
	return &page, nil
}

func (s *wikiStore) readPageBody(slug string) (string, error) {
	page, err := s.readPage(slug)
	if err != nil {
		return "", err
	}
	return page.Body, nil
}

func (s *wikiStore) writeIndex() error {
	pages, err := s.listPages()
	if err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("# Wiki Index\n\n")
	b.WriteString("- [Overview](overview.md) — evolving synthesis of the collected sources.\n")
	for _, page := range pages {
		if page.Slug == "overview" || page.Slug == "index" {
			continue
		}
		fmt.Fprintf(&b, "- [%s](%s.md)\n", page.Title, page.Slug)
	}
	return os.WriteFile(filepath.Join(s.wikiDir, "index.md"), []byte(b.String()), 0o644)
}

func (s *wikiStore) chatContext(maxRunes int) (string, error) {
	pages, err := s.listPages()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, page := range pages {
		if page.Slug == "index" {
			continue
		}
		fmt.Fprintf(&b, "\n## %s (%s.md)\n%s\n", page.Title, page.Slug, page.Body)
	}
	runes := []rune(b.String())
	if len(runes) > maxRunes {
		runes = runes[:maxRunes]
	}
	return string(runes), nil
}

func titleFromMarkdown(content, fallback string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "# "))
		}
	}
	return strings.ReplaceAll(fallback, "-", " ")
}

func markdownLinkText(text string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `[`, `\[`, `]`, `\]`)
	return replacer.Replace(text)
}
