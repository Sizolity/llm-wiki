package main

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func newTestServer(t *testing.T) (*Server, string) {
	t.Helper()
	store, root := newTestStore(t)
	server, err := NewServer(store)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	return server, root
}

func get(t *testing.T, handler http.Handler, method, target string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestHomeAndWikiPage(t *testing.T) {
	server, _ := newTestServer(t)
	h := server.Handler()

	rec := get(t, h, http.MethodGet, "/", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "页面 A") || !strings.Contains(body, "页面 B") {
		t.Fatalf("home missing pages:\n%s", body)
	}
	if !strings.Contains(body, `href="/wiki/a"`) {
		t.Fatalf("home missing page link:\n%s", body)
	}

	rec = get(t, h, http.MethodGet, "/wiki/a", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /wiki/a status = %d", rec.Code)
	}
	body = rec.Body.String()
	for _, want := range []string{
		`<h1 id="页面 A">`,
		`href="/wiki/b"`,
		`hx-get="/wiki/b"`,
		`<sup class="cite">[1]</sup>`,
		`href="https://example.com"`,
		`链入页面`,
		`目录`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page missing %q:\n%s", want, body)
		}
	}

	rec = get(t, h, http.MethodGet, "/wiki/a", map[string]string{"HX-Request": "true"})
	if rec.Code != http.StatusOK {
		t.Fatalf("HX GET /wiki/a status = %d", rec.Code)
	}
	frag := rec.Body.String()
	if strings.Contains(frag, "<!DOCTYPE html>") || strings.Contains(frag, `<header class="site-header">`) {
		t.Fatalf("HX response should be a fragment:\n%s", frag)
	}
	if !strings.Contains(frag, `hx-swap-oob="true"`) || !strings.Contains(frag, "页面 A — LLM Wiki") {
		t.Fatalf("HX response missing title oob:\n%s", frag)
	}

	if rec := get(t, h, http.MethodGet, "/wiki/missing", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("missing page status = %d", rec.Code)
	}
	if rec := get(t, h, http.MethodGet, "/wiki/Bad_Slug", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("invalid slug status = %d", rec.Code)
	}
}

func TestSourcesAssetsAndStatic(t *testing.T) {
	server, _ := newTestServer(t)
	h := server.Handler()

	rec := get(t, h, http.MethodGet, "/sources/src.md", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET source status = %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `id="来源文档"`) || !strings.Contains(body, "来源资料") {
		t.Fatalf("source render unexpected:\n%s", body)
	}
	if rec := get(t, h, http.MethodGet, "/sources/nope.md", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("missing source status = %d", rec.Code)
	}

	rec = get(t, h, http.MethodGet, "/assets/logo.svg", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<svg") {
		t.Fatalf("asset response: %d %q", rec.Code, rec.Body.String())
	}

	rec = get(t, h, http.MethodGet, "/static/htmx.min.js", nil)
	if rec.Code != http.StatusOK || rec.Body.Len() == 0 {
		t.Fatalf("static htmx response: %d", rec.Code)
	}
	rec = get(t, h, http.MethodGet, "/static/app.css", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "text/css") {
		t.Fatalf("static css response: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
}

func TestSearchAndHTMXFragment(t *testing.T) {
	server, _ := newTestServer(t)
	h := server.Handler()

	rec := get(t, h, http.MethodGet, "/search?q=alpha", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("search status = %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "页面 A") || !strings.Contains(body, "<!DOCTYPE html>") {
		t.Fatalf("full search page unexpected:\n%s", body)
	}

	rec = get(t, h, http.MethodGet, "/search?q=alpha", map[string]string{"HX-Request": "true"})
	if rec.Code != http.StatusOK {
		t.Fatalf("HX search status = %d", rec.Code)
	}
	frag := rec.Body.String()
	if strings.Contains(frag, "<!DOCTYPE html>") || !strings.Contains(frag, "页面 A") {
		t.Fatalf("HX search fragment unexpected:\n%s", frag)
	}

	rec = get(t, h, http.MethodGet, "/search?q=nomatch", map[string]string{"HX-Request": "true"})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "没有找到匹配") {
		t.Fatalf("empty search unexpected: %d %q", rec.Code, rec.Body.String())
	}
}

func TestReadOnlyAndMethodGuard(t *testing.T) {
	server, root := newTestServer(t)
	h := server.Handler()

	before := snapshotTree(t, root)
	paths := []string{"/", "/wiki/a", "/wiki/b", "/sources/src.md", "/assets/logo.svg", "/search?q=alpha", "/static/app.css"}
	for _, p := range paths {
		if rec := get(t, h, http.MethodGet, p, nil); rec.Code >= 400 {
			t.Fatalf("GET %s status = %d", p, rec.Code)
		}
	}
	after := snapshotTree(t, root)
	if fmt.Sprint(before) != fmt.Sprint(after) {
		t.Fatalf("read-only requests modified workspace:\nbefore=%v\nafter=%v", before, after)
	}

	rec := get(t, h, http.MethodPost, "/wiki/a", nil)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status = %d", rec.Code)
	}
	if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
		t.Fatalf("Allow = %q", got)
	}

	for _, target := range []string{"/assets/%2e%2e/wiki/a.md", "/sources/../wiki/a.md", "/assets/nope.svg"} {
		rec := get(t, h, http.MethodGet, target, nil)
		if rec.Code == http.StatusOK {
			t.Fatalf("traversal/missing path %s unexpectedly OK", target)
		}
	}
}

func snapshotTree(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		out = append(out, fmt.Sprintf("%s:%x:%d", filepath.ToSlash(rel), sha256.Sum256(data), info.Size()))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(out)
	return out
}
