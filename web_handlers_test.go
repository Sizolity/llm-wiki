package main

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestWikiEditHandlerSavesRevisionAndPreservesStaleDraft(t *testing.T) {
	store := newTestStore(t, t.TempDir())
	receipt, err := store.queueIngest("", "Evidence", "evidence.md", ".md", []byte("Evidence used by this page."))
	if err != nil {
		t.Fatal(err)
	}

	var sourceVersionID string
	if err := store.db.QueryRow(`SELECT id FROM source_versions WHERE source_id = ?`, receipt.SourceID).Scan(&sourceVersionID); err != nil {
		t.Fatal(err)
	}
	created, err := store.commitPageRevision("", "", "topic", "# Topic\n\nOriginal.", "", []string{"source-version:" + sourceVersionID}, true)
	if err != nil {
		t.Fatal(err)
	}
	templates, err := template.ParseFS(webFiles, "web/templates/*.html")
	if err != nil {
		t.Fatal(err)
	}
	a := &app{store: store, templates: templates}

	getRequest := httptest.NewRequest(http.MethodGet, "/wiki/topic/edit", nil)
	getRequest.SetPathValue("slug", "topic")
	getResponse := httptest.NewRecorder()
	a.editPage(getResponse, getRequest)
	if getResponse.Code != http.StatusOK || !strings.Contains(getResponse.Body.String(), `value="`+created.Page.RevisionID+`"`) {
		t.Fatalf("edit form did not load the current revision: %d %s", getResponse.Code, getResponse.Body.String())
	}

	draft := "# Topic\n\nSaved from the editor."
	form := url.Values{"base_revision": {created.Page.RevisionID}, "content": {draft}}
	saveRequest := httptest.NewRequest(http.MethodPost, "/wiki/topic/edit", strings.NewReader(form.Encode()))
	saveRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	saveRequest.SetPathValue("slug", "topic")
	saveResponse := httptest.NewRecorder()
	a.savePageEdit(saveResponse, saveRequest)
	if saveResponse.Code != http.StatusOK {
		t.Fatalf("manual page edit failed: %d %s", saveResponse.Code, saveResponse.Body.String())
	}
	current, err := store.readPage("topic")
	if err != nil {
		t.Fatal(err)
	}
	if current.Revision != 2 || current.Body != draft || len(current.Sources) != 1 ||
		current.Sources[0].VersionID != sourceVersionID ||
		!strings.Contains(saveResponse.Header().Get("HX-Trigger"), "wikiUpdated") {
		t.Fatalf("manual edit did not commit and notify a new revision: %+v", current)
	}

	if _, err := store.commitPageRevision("", "", "topic", "# Topic\n\nConcurrent update.", current.RevisionID, nil, false); err != nil {
		t.Fatal(err)
	}
	staleDraft := "# Topic\n\nMy draft must remain available."
	staleForm := url.Values{"base_revision": {current.RevisionID}, "content": {staleDraft}}
	staleRequest := httptest.NewRequest(http.MethodPost, "/wiki/topic/edit", strings.NewReader(staleForm.Encode()))
	staleRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	staleRequest.SetPathValue("slug", "topic")
	staleResponse := httptest.NewRecorder()
	a.savePageEdit(staleResponse, staleRequest)
	body := staleResponse.Body.String()
	if staleResponse.Code != http.StatusConflict ||
		!strings.Contains(body, "My draft must remain available.") ||
		!strings.Contains(body, "Concurrent update.") ||
		!strings.Contains(body, `value="`+current.RevisionID+`"`) {
		t.Fatalf("stale edit should preserve the draft and show the current revision: %d %s", staleResponse.Code, body)
	}
}

func TestHomeRendersFollowUpControlsAndCurrentLayout(t *testing.T) {
	store := newTestStore(t, t.TempDir())
	receipt, err := store.queueIngest("", "Research Notes", "notes.md", ".md", []byte("An unresolved question."))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.createFollowUps(receipt.RunID, []followUpOutput{{
		Type:       "investigation",
		Question:   "What does this evidence imply?",
		Reason:     "The evidence needs a closer look.",
		SourceRefs: []string{},
		PageRefs:   []string{"path:future-page"},
	}}); err != nil {
		t.Fatal(err)
	}
	templates, err := template.ParseFS(webFiles, "web/templates/*.html")
	if err != nil {
		t.Fatal(err)
	}
	a := &app{store: store, templates: templates}
	response := httptest.NewRecorder()
	a.home(response, httptest.NewRequest(http.MethodGet, "/", nil))
	body := response.Body.String()
	for _, expected := range []string{
		"followup-panel",
		"What does this evidence imply?",
		"Investigate",
		"Resolve",
		"sidebar",
		"chat-pane",
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("home response is missing %q", expected)
		}
	}
	if response.Code != http.StatusOK {
		t.Fatalf("home page rendered with status %d: %s", response.Code, body)
	}
}
