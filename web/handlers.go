package main

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"path"
	"strings"
	"time"
)

//go:embed templates/*.html static/*
var webFS embed.FS

type ViewData struct {
	DocTitle  string
	Fragment  bool
	Query     string
	Entries   []CatalogEntry
	Title     string
	HTML      template.HTML
	Headings  []Heading
	Backlinks []CatalogEntry
	Results   []SearchResult
	Message   string
}

type Server struct {
	store     *Store
	templates map[string]*template.Template
	staticFS  fs.FS
	handler   http.Handler
}

func NewServer(store *Store) (*Server, error) {
	staticFS, err := fs.Sub(webFS, "static")
	if err != nil {
		return nil, fmt.Errorf("static fs: %w", err)
	}

	s := &Server{
		store:     store,
		templates: map[string]*template.Template{},
		staticFS:  staticFS,
	}
	baseFiles := []string{"templates/layout.html", "templates/partials.html"}
	for _, page := range []string{"home", "page", "source", "search", "error"} {
		files := append([]string{}, baseFiles...)
		files = append(files, "templates/"+page+".html")
		tmpl, err := template.New("layout").ParseFS(webFS, files...)
		if err != nil {
			return nil, fmt.Errorf("parse templates (%s): %w", page, err)
		}
		s.templates[page] = tmpl
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleHome)
	mux.HandleFunc("GET /wiki/{slug}", s.handleWiki)
	mux.HandleFunc("GET /sources/{path...}", s.handleSource)
	mux.HandleFunc("GET /assets/{path...}", s.handleAsset)
	mux.HandleFunc("GET /static/{path...}", s.handleStatic)
	mux.HandleFunc("GET /search", s.handleSearch)
	mux.HandleFunc("GET /", s.handleNotFound)

	s.handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		mux.ServeHTTP(w, r)
	})
	return s, nil
}

func (s *Server) Handler() http.Handler {
	return s.handler
}

func isHX(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

func (s *Server) renderView(w http.ResponseWriter, r *http.Request, status int, page string, data ViewData) {
	tmpl, ok := s.templates[page]
	if !ok {
		http.Error(w, "template missing", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Vary", "HX-Request")
	w.WriteHeader(status)

	if isHX(r) {
		data.Fragment = true
		if err := tmpl.ExecuteTemplate(w, "content", data); err != nil {
			log.Printf("render template %s (fragment): %v", page, err)
		}
		return
	}
	if data.DocTitle == "" {
		data.DocTitle = "LLM Wiki"
	}
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("render template %s: %v", page, err)
	}
}

func (s *Server) renderError(w http.ResponseWriter, r *http.Request, status int, message string) {
	title := "出错了 — LLM Wiki"
	if status == http.StatusNotFound {
		title = "页面不存在 — LLM Wiki"
	}
	s.renderView(w, r, status, "error", ViewData{
		DocTitle: title,
		Message:  message,
	})
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	entries, err := s.store.Catalog()
	if err != nil {
		log.Printf("catalog: %v", err)
		s.renderError(w, r, http.StatusInternalServerError, "读取 wiki 目录失败")
		return
	}
	s.renderView(w, r, http.StatusOK, "home", ViewData{
		DocTitle: "LLM Wiki",
		Entries:  entries,
	})
}

func (s *Server) handleWiki(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if !slugRe.MatchString(slug) {
		s.renderError(w, r, http.StatusNotFound, "页面不存在")
		return
	}
	md, err := s.store.ReadPage(slug)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			s.renderError(w, r, http.StatusNotFound, "页面不存在")
		} else {
			log.Printf("read page %s: %v", slug, err)
			s.renderError(w, r, http.StatusInternalServerError, "读取页面失败")
		}
		return
	}
	info, html, err := RenderMarkdown("wiki/"+slug+".md", md)
	if err != nil {
		log.Printf("render page %s: %v", slug, err)
		s.renderError(w, r, http.StatusInternalServerError, "渲染页面失败")
		return
	}
	backlinks, err := s.store.Backlinks(slug)
	if err != nil {
		log.Printf("backlinks %s: %v", slug, err)
		s.renderError(w, r, http.StatusInternalServerError, "计算链入页面失败")
		return
	}
	s.renderView(w, r, http.StatusOK, "page", ViewData{
		DocTitle:  info.Title + " — LLM Wiki",
		Title:     info.Title,
		HTML:      template.HTML(html),
		Headings:  info.Headings,
		Backlinks: backlinks,
	})
}

func cleanRequestPath(raw string) (string, bool) {
	if raw == "" || strings.ContainsRune(raw, '\x00') {
		return "", false
	}
	cleaned := path.Clean(raw)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
		return "", false
	}
	if cleaned != raw {
		// 允许路径末尾没有多余字符；规范化后不一致时拒绝，防止绕过。
		return "", false
	}
	return cleaned, true
}

func (s *Server) handleSource(w http.ResponseWriter, r *http.Request) {
	raw := r.PathValue("path")
	cleaned, ok := cleanRequestPath(raw)
	if !ok {
		s.renderError(w, r, http.StatusNotFound, "来源资料不存在")
		return
	}
	rel := "sources/" + cleaned
	if strings.HasSuffix(strings.ToLower(cleaned), ".md") {
		data, err := fs.ReadFile(s.store.FS(), rel)
		if err != nil {
			s.renderError(w, r, http.StatusNotFound, "来源资料不存在")
			return
		}
		info, html, err := RenderMarkdown(rel, data)
		if err != nil {
			log.Printf("render source %s: %v", rel, err)
			s.renderError(w, r, http.StatusInternalServerError, "渲染来源失败")
			return
		}
		title := info.Title
		if title == "" {
			title = cleaned
		}
		s.renderView(w, r, http.StatusOK, "source", ViewData{
			DocTitle: title + " — LLM Wiki",
			Title:    title,
			HTML:     template.HTML(html),
		})
		return
	}
	s.serveReadOnlyFile(w, r, rel, path.Base(cleaned))
}

func (s *Server) handleAsset(w http.ResponseWriter, r *http.Request) {
	raw := r.PathValue("path")
	cleaned, ok := cleanRequestPath(raw)
	if !ok {
		s.renderError(w, r, http.StatusNotFound, "文件不存在")
		return
	}
	s.serveReadOnlyFile(w, r, "assets/"+cleaned, path.Base(cleaned))
}

func (s *Server) serveReadOnlyFile(w http.ResponseWriter, r *http.Request, rel, name string) {
	f, err := s.store.Open(rel)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrInvalid) {
			s.renderError(w, r, http.StatusNotFound, "文件不存在")
		} else {
			s.renderError(w, r, http.StatusNotFound, "文件不存在")
		}
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.IsDir() {
		s.renderError(w, r, http.StatusNotFound, "文件不存在")
		return
	}
	http.ServeContent(w, r, name, info.ModTime(), f)
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	raw := r.PathValue("path")
	cleaned, ok := cleanRequestPath(raw)
	if !ok {
		http.NotFound(w, r)
		return
	}
	data, err := fs.ReadFile(s.staticFS, cleaned)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	info, err := fs.Stat(s.staticFS, cleaned)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	if strings.HasSuffix(cleaned, ".css") {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	} else if strings.HasSuffix(cleaned, ".js") {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	} else if strings.HasSuffix(cleaned, ".woff2") {
		w.Header().Set("Content-Type", "font/woff2")
	} else if strings.HasSuffix(cleaned, ".woff") {
		w.Header().Set("Content-Type", "font/woff")
	} else if strings.HasSuffix(cleaned, ".ttf") {
		w.Header().Set("Content-Type", "font/ttf")
	}
	http.ServeContent(w, r, path.Base(cleaned), modTime(info), bytes.NewReader(data))
}

func modTime(info fs.FileInfo) time.Time {
	if info == nil {
		return time.Time{}
	}
	return info.ModTime()
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	results, err := s.store.Search(q)
	if err != nil {
		log.Printf("search %q: %v", q, err)
		s.renderError(w, r, http.StatusInternalServerError, "搜索失败")
		return
	}
	data := ViewData{
		DocTitle: "搜索 — LLM Wiki",
		Query:    q,
		Results:  results,
	}
	if isHX(r) {
		tmpl := s.templates["search"]
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Vary", "HX-Request")
		if err := tmpl.ExecuteTemplate(w, "search_results", data); err != nil {
			log.Printf("render search fragment: %v", err)
		}
		return
	}
	s.renderView(w, r, http.StatusOK, "search", data)
}

func (s *Server) handleNotFound(w http.ResponseWriter, r *http.Request) {
	s.renderError(w, r, http.StatusNotFound, "页面不存在")
}
