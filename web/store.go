package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Heading struct {
	Level int
	Text  string
	ID    string
}

type PageInfo struct {
	Slug      string
	Title     string
	Summary   string
	PlainText string
	Headings  []Heading
	OutPages  []string
}

type CatalogEntry struct {
	Slug    string
	Title   string
	Summary string
}

type SearchResult struct {
	Slug    string
	Title   string
	Summary string
	Snippet string
	score   int
}

type Store struct {
	root    *os.Root
	rootDir string
}

func NewStore(rootDir string) (*Store, error) {
	abs, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, fmt.Errorf("resolve root: %w", err)
	}
	root, err := os.OpenRoot(abs)
	if err != nil {
		return nil, fmt.Errorf("open root %s: %w", abs, err)
	}
	info, err := fs.Stat(root.FS(), "wiki")
	if err != nil || !info.IsDir() {
		_ = root.Close()
		return nil, fmt.Errorf("根目录缺少 wiki/：%s", abs)
	}
	return &Store{root: root, rootDir: abs}, nil
}

func (s *Store) Close() error {
	return s.root.Close()
}

func (s *Store) FS() fs.FS {
	return s.root.FS()
}

func (s *Store) Open(name string) (*os.File, error) {
	return s.root.Open(name)
}

func (s *Store) listWikiSlugs() ([]string, error) {
	entries, err := fs.ReadDir(s.root.FS(), "wiki")
	if err != nil {
		return nil, err
	}
	var slugs []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || strings.HasPrefix(name, ".") || !strings.HasSuffix(name, ".md") {
			continue
		}
		slug := strings.TrimSuffix(name, ".md")
		if !slugRe.MatchString(slug) {
			continue
		}
		slugs = append(slugs, slug)
	}
	sort.Strings(slugs)
	return slugs, nil
}

func (s *Store) ReadPage(slug string) ([]byte, error) {
	if !slugRe.MatchString(slug) {
		return nil, fmt.Errorf("非法 slug: %q", slug)
	}
	return fs.ReadFile(s.root.FS(), "wiki/"+slug+".md")
}

func (s *Store) PageInfo(slug string) (PageInfo, error) {
	data, err := s.ReadPage(slug)
	if err != nil {
		return PageInfo{}, err
	}
	info := AnalyzeMarkdown("wiki/"+slug+".md", data)
	return PageInfo{
		Slug:      slug,
		Title:     info.Title,
		Summary:   info.Summary,
		PlainText: info.PlainText,
		Headings:  info.Headings,
		OutPages:  info.OutPages,
	}, nil
}

func (s *Store) allInfos() ([]PageInfo, error) {
	slugs, err := s.listWikiSlugs()
	if err != nil {
		return nil, err
	}
	infos := make([]PageInfo, 0, len(slugs))
	for _, slug := range slugs {
		info, err := s.PageInfo(slug)
		if err != nil {
			return nil, err
		}
		infos = append(infos, info)
	}
	return infos, nil
}

func (s *Store) Catalog() ([]CatalogEntry, error) {
	infos, err := s.allInfos()
	if err != nil {
		return nil, err
	}
	entries := make([]CatalogEntry, 0, len(infos))
	for _, info := range infos {
		entries = append(entries, CatalogEntry{
			Slug:    info.Slug,
			Title:   info.Title,
			Summary: info.Summary,
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		a, b := strings.ToLower(entries[i].Title), strings.ToLower(entries[j].Title)
		if a == b {
			return entries[i].Slug < entries[j].Slug
		}
		return a < b
	})
	return entries, nil
}

func (s *Store) Backlinks(slug string) ([]CatalogEntry, error) {
	infos, err := s.allInfos()
	if err != nil {
		return nil, err
	}
	var links []CatalogEntry
	for _, info := range infos {
		if info.Slug == slug {
			continue
		}
		for _, out := range info.OutPages {
			if out == slug {
				links = append(links, CatalogEntry{
					Slug:    info.Slug,
					Title:   info.Title,
					Summary: info.Summary,
				})
				break
			}
		}
	}
	sort.Slice(links, func(i, j int) bool {
		return strings.ToLower(links[i].Title) < strings.ToLower(links[j].Title)
	})
	return links, nil
}

func (s *Store) Search(query string) ([]SearchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	infos, err := s.allInfos()
	if err != nil {
		return nil, err
	}
	q := strings.ToLower(query)
	var results []SearchResult
	for _, info := range infos {
		title := strings.ToLower(info.Title)
		summary := strings.ToLower(info.Summary)
		body := strings.ToLower(info.PlainText)
		score := 0
		if strings.Contains(title, q) {
			score += 3
		}
		if strings.Contains(summary, q) {
			score += 2
		}
		if strings.Contains(body, q) {
			score++
		}
		if score == 0 {
			continue
		}
		results = append(results, SearchResult{
			Slug:    info.Slug,
			Title:   info.Title,
			Summary: info.Summary,
			Snippet: snippetOf(info.PlainText, query, 48),
			score:   score,
		})
	}
	sort.SliceStable(results, func(i, j int) bool {
		if results[i].score != results[j].score {
			return results[i].score > results[j].score
		}
		return strings.ToLower(results[i].Title) < strings.ToLower(results[j].Title)
	})
	if len(results) > 50 {
		results = results[:50]
	}
	return results, nil
}

func snippetOf(text, query string, radius int) string {
	text = strings.Join(strings.Fields(text), " ")
	if text == "" {
		return ""
	}
	runes := []rune(text)
	lowerRunes := []rune(strings.ToLower(text))
	qRunes := []rune(strings.ToLower(query))
	pos := -1
	for i := 0; i+len(qRunes) <= len(lowerRunes); i++ {
		if string(lowerRunes[i:i+len(qRunes)]) == string(qRunes) {
			pos = i
			break
		}
	}
	if pos < 0 {
		if len(runes) <= radius*2 {
			return text
		}
		return string(runes[:radius*2]) + "…"
	}
	start := pos - radius
	if start < 0 {
		start = 0
	}
	end := pos + len(qRunes) + radius
	if end > len(runes) {
		end = len(runes)
	}
	out := string(runes[start:end])
	if start > 0 {
		out = "…" + out
	}
	if end < len(runes) {
		out += "…"
	}
	return out
}
