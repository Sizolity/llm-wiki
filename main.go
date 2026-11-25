package main

import (
	"context"
	"embed"
	"errors"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed web/templates/*.html web/static/*
var webFiles embed.FS

const maxSourceBytes = 128 << 10

type app struct {
	store     *wikiStore
	llm       llmClient
	templates *template.Template
}

type pageData struct {
	Pages         []wikiPage
	Active        *wikiPage
	Sources       []sourceRecord
	Runs          []runRecord
	FollowUps     []followUpRecord
	FollowUpError string
}

type noticeData struct {
	Text    string
	RunID   string
	Status  string
	Source  string
	Version int
	Page    *wikiPage
}

type chatData struct {
	Question string
	Answer   string
	Error    string
}

type wikiEditData struct {
	Active       *wikiPage
	Draft        string
	BaseRevision string
	Error        string
	HasConflict  bool
}

type sourceVersionData struct {
	Source  sourceVersionRecord
	Content string
}

func main() {
	dataDir := os.Getenv("WIKI_DATA_DIR")
	if dataDir == "" {
		dataDir = "data"
	}

	store, err := newWikiStore(dataDir)
	if err != nil {
		log.Fatal(err)
	}
	defer store.close()

	templates, err := template.ParseFS(webFiles, "web/templates/*.html")
	if err != nil {
		log.Fatal(err)
	}

	a := &app{
		store:     store,
		llm:       newDeepSeekClient(),
		templates: templates,
	}

	workerCtx, cancelWorker := context.WithCancel(context.Background())
	defer cancelWorker()
	go a.runWorker(workerCtx)

	staticFiles, err := fs.Sub(webFiles, "web/static")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFiles))))
	mux.HandleFunc("GET /", a.home)
	mux.HandleFunc("GET /wiki/list", a.wikiList)
	mux.HandleFunc("GET /wiki/search", a.wikiSearch)
	mux.HandleFunc("GET /runs/list", a.runList)
	mux.HandleFunc("GET /followups/list", a.followUpList)
	mux.HandleFunc("POST /followups/{id}/status", a.changeFollowUpStatus)
	mux.HandleFunc("POST /followups/{id}/investigate", a.investigateFollowUp)
	mux.HandleFunc("GET /wiki/{slug}/edit", a.editPage)
	mux.HandleFunc("POST /wiki/{slug}/edit", a.savePageEdit)
	mux.HandleFunc("GET /wiki/{slug}", a.wikiPage)
	mux.HandleFunc("GET /sources/{versionID}", a.sourceVersion)
	mux.HandleFunc("POST /ingest", a.ingest)
	mux.HandleFunc("POST /chat", a.chat)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	log.Printf("LLM Wiki demo listening on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func (a *app) home(w http.ResponseWriter, r *http.Request) {
	pages, err := a.store.listPages()
	if err != nil {
		http.Error(w, "Unable to load wiki pages", http.StatusInternalServerError)
		return
	}

	sources, err := a.store.listSources()
	if err != nil {
		http.Error(w, "Unable to load sources", http.StatusInternalServerError)
		return
	}
	runs, err := a.store.listRuns(20)
	if err != nil {
		http.Error(w, "Unable to load maintenance runs", http.StatusInternalServerError)
		return
	}
	followUps, err := a.store.listFollowUps(20)
	if err != nil {
		http.Error(w, "Unable to load follow-ups", http.StatusInternalServerError)
		return
	}

	var active *wikiPage
	for i := range pages {
		if pages[i].Slug == "overview" {
			active = &pages[i]
			break
		}
	}
	a.render(w, "index.html", pageData{
		Pages: pages, Active: active, Sources: sources, Runs: runs, FollowUps: followUps,
	})
}

func (a *app) wikiList(w http.ResponseWriter, r *http.Request) {
	pages, err := a.store.listPages()
	if err != nil {
		http.Error(w, "Unable to load wiki pages", http.StatusInternalServerError)
		return
	}
	a.render(w, "wiki-list.html", pageData{Pages: pages})
}

func (a *app) wikiSearch(w http.ResponseWriter, r *http.Request) {
	pages, err := a.store.listPages()
	if err != nil {
		http.Error(w, "Unable to search wiki pages", http.StatusInternalServerError)
		return
	}

	query := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("q")))
	if query != "" {
		filtered := make([]wikiPage, 0, len(pages))
		for _, page := range pages {
			if strings.Contains(strings.ToLower(page.Title+"\n"+page.Body), query) {
				filtered = append(filtered, page)
			}
		}
		pages = filtered
	}

	a.render(w, "wiki-list.html", pageData{Pages: pages})
}

func (a *app) wikiPage(w http.ResponseWriter, r *http.Request) {
	page, err := a.store.readPage(r.PathValue("slug"))
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load wiki page", http.StatusInternalServerError)
		return
	}
	a.render(w, "wiki-content.html", pageData{Active: page})
}

func (a *app) editPage(w http.ResponseWriter, r *http.Request) {
	page, err := a.store.readPage(r.PathValue("slug"))
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load wiki page", http.StatusInternalServerError)
		return
	}
	if page.Archived {
		http.Error(w, "Archived pages are read-only.", http.StatusConflict)
		return
	}
	a.render(w, "wiki-edit.html", wikiEditData{
		Active: page, Draft: page.Body, BaseRevision: page.RevisionID,
	})
}

func (a *app) savePageEdit(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := r.ParseForm(); err != nil {
		a.renderEditError(w, http.StatusBadRequest, r.PathValue("slug"), "", "", "The edit must be under 1 MB.")
		return
	}
	slug := r.PathValue("slug")
	page, err := a.store.readPage(slug)
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load wiki page", http.StatusInternalServerError)
		return
	}
	draft := r.FormValue("content")
	baseRevision := r.FormValue("base_revision")
	if page.Archived {
		a.renderEditError(w, http.StatusConflict, slug, draft, baseRevision, "Archived pages are read-only.")
		return
	}
	if strings.TrimSpace(draft) == "" {
		a.renderEditError(w, http.StatusBadRequest, slug, draft, baseRevision, "Page content cannot be empty.")
		return
	}
	if baseRevision != page.RevisionID {
		a.renderEditError(w, http.StatusConflict, slug, draft, baseRevision, "This page changed in another edit. Compare the saved revision below with your draft before saving.")
		return
	}
	sourceRefs := make([]string, 0, len(page.Sources))
	for _, source := range page.Sources {
		sourceRefs = append(sourceRefs, "source-version:"+source.VersionID)
	}
	result, err := a.store.commitPageRevision("", "", slug, draft, baseRevision, sourceRefs, false)
	if err != nil {
		var blocked *blockedActionError
		if errors.As(err, &blocked) {
			a.renderEditError(w, http.StatusConflict, slug, draft, baseRevision, err.Error())
			return
		}
		http.Error(w, "Unable to save the wiki revision.", http.StatusInternalServerError)
		log.Printf("save wiki page %s: %v", slug, err)
		return
	}
	w.Header().Set("HX-Trigger", "wikiUpdated")
	a.render(w, "wiki-content.html", pageData{Active: &result.Page})
}

func (a *app) renderEditError(w http.ResponseWriter, status int, slug, draft, baseRevision, message string) {
	page, err := a.store.readPage(slug)
	if err != nil {
		http.Error(w, "Unable to reload wiki page after edit error.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if baseRevision == "" {
		baseRevision = page.RevisionID
	}
	if err := a.templates.ExecuteTemplate(w, "wiki-edit.html", wikiEditData{
		Active: page, Draft: draft, BaseRevision: baseRevision, Error: message,
		HasConflict: status == http.StatusConflict,
	}); err != nil {
		log.Printf("render edit error: %v", err)
	}
}

func (a *app) sourceVersion(w http.ResponseWriter, r *http.Request) {
	source, content, err := a.store.readSourceVersion(r.PathValue("versionID"))
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load source snapshot", http.StatusInternalServerError)
		return
	}
	a.render(w, "wiki-source.html", sourceVersionData{Source: source, Content: string(content)})
}

func (a *app) runList(w http.ResponseWriter, r *http.Request) {
	runs, err := a.store.listRuns(20)
	if err != nil {
		http.Error(w, "Unable to load maintenance runs", http.StatusInternalServerError)
		return
	}
	a.render(w, "runs-list.html", pageData{Runs: runs})
}

func (a *app) followUpList(w http.ResponseWriter, r *http.Request) {
	items, err := a.store.listFollowUps(20)
	if err != nil {
		http.Error(w, "Unable to load follow-ups", http.StatusInternalServerError)
		return
	}
	a.render(w, "followups-list.html", pageData{FollowUps: items})
}

func (a *app) changeFollowUpStatus(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Unable to read follow-up update.", http.StatusBadRequest)
		return
	}
	if err := a.store.updateFollowUpStatus(r.PathValue("id"), r.FormValue("status")); err != nil {
		a.renderFollowUpError(w, http.StatusConflict, err.Error())
		return
	}
	w.Header().Set("HX-Trigger", "followupUpdated")
	a.followUpList(w, r)
}

func (a *app) investigateFollowUp(w http.ResponseWriter, r *http.Request) {
	runID, err := a.store.queueFollowUpInvestigation(r.PathValue("id"))
	if err != nil {
		a.renderFollowUpError(w, http.StatusConflict, err.Error())
		return
	}
	w.Header().Set("HX-Trigger", "runQueued")
	items, err := a.store.listFollowUps(20)
	if err != nil {
		http.Error(w, "Investigation queued, but follow-ups could not be refreshed.", http.StatusInternalServerError)
		log.Printf("load follow-ups after queueing run %s: %v", runID, err)
		return
	}
	a.render(w, "followups-list.html", pageData{FollowUps: items})
}

func (a *app) renderFollowUpError(w http.ResponseWriter, status int, message string) {
	items, err := a.store.listFollowUps(20)
	if err != nil {
		http.Error(w, "Unable to load follow-ups after update error.", http.StatusInternalServerError)
		return
	}
	a.renderStatus(w, "followups-list.html", status, pageData{FollowUps: items, FollowUpError: message})
}

func (a *app) ingest(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxSourceBytes+(1<<20))
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		a.renderNotice(w, http.StatusBadRequest, "Choose a Markdown or plain-text file under 128 KB.")
		return
	}

	file, header, err := r.FormFile("source")
	if err != nil {
		a.renderNotice(w, http.StatusBadRequest, "Select a file to ingest.")
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".md" && ext != ".txt" {
		a.renderNotice(w, http.StatusBadRequest, "Only .md and .txt files are supported.")
		return
	}

	content, err := io.ReadAll(io.LimitReader(file, maxSourceBytes+1))
	if err != nil {
		a.renderNotice(w, http.StatusBadRequest, "Unable to read the uploaded file.")
		return
	}
	if len(content) == 0 || len(content) > maxSourceBytes {
		a.renderNotice(w, http.StatusBadRequest, "The file must contain text and be no larger than 128 KB.")
		return
	}

	title := titleFromFilename(header.Filename)
	receipt, err := a.store.queueIngest(r.FormValue("source_id"), title, header.Filename, ext, content)
	if err != nil {
		a.renderNotice(w, http.StatusBadRequest, "Unable to queue this source: "+err.Error())
		return
	}

	w.Header().Set("HX-Trigger", "runQueued")
	message := "Source version queued for wiki maintenance."
	if receipt.Status == "skipped_duplicate" {
		message = "This exact source version was already processed; no new LLM run was started."
	}
	a.render(w, "ingest-result.html", noticeData{
		Text:    message,
		RunID:   receipt.RunID,
		Status:  receipt.Status,
		Source:  title,
		Version: receipt.Version,
	})
}

func (a *app) chat(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		a.renderChat(w, http.StatusBadRequest, chatData{Error: "Unable to read the message."})
		return
	}

	question := strings.TrimSpace(r.FormValue("question"))
	if question == "" {
		a.renderChat(w, http.StatusBadRequest, chatData{Error: "Enter a question first."})
		return
	}

	contextText, err := a.store.chatContext(40_000)
	if err != nil {
		a.renderChat(w, http.StatusInternalServerError, chatData{Question: question, Error: "Unable to read the wiki."})
		return
	}
	if strings.TrimSpace(contextText) == "" {
		a.renderChat(w, http.StatusBadRequest, chatData{
			Question: question,
			Error:    "The wiki is empty. Add a source before asking a question.",
		})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	answer, err := a.llm.answer(ctx, question, contextText)
	if err != nil {
		a.renderChat(w, http.StatusBadGateway, chatData{Question: question, Error: err.Error()})
		return
	}
	a.renderChat(w, http.StatusOK, chatData{Question: question, Answer: answer})
}

func (a *app) render(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := a.templates.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("render %s: %v", name, err)
		http.Error(w, "Unable to render page", http.StatusInternalServerError)
	}
}

func (a *app) renderNotice(w http.ResponseWriter, status int, message string) {
	a.renderStatus(w, "ingest-result.html", status, noticeData{Text: message})
}

func (a *app) renderChat(w http.ResponseWriter, status int, data chatData) {
	a.renderStatus(w, "chat-result.html", status, data)
}

func (a *app) renderStatus(w http.ResponseWriter, name string, status int, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := a.templates.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("render %s: %v", name, err)
	}
}

func titleFromFilename(filename string) string {
	name := strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename))
	name = strings.ReplaceAll(name, "_", " ")
	name = strings.ReplaceAll(name, "-", " ")
	name = strings.Join(strings.Fields(name), " ")
	if name == "" {
		return "Untitled source"
	}
	return name
}
