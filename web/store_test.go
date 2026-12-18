package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTestFile(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func newTestStore(t *testing.T) (*Store, string) {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, root, "wiki/a.md", `# 页面 A

> A 的摘要。

这是页面 A 的导言，包含关键词 alpha[1]，参见 [页面 B][p-b]。

## 内容

更多 alpha 内容。

## 参考

1. [来源][c-s]

## 外部链接

- [Example][u-e]

[p-b]: ./b.md
[c-s]: ../sources/src.md
[u-e]: https://example.com
`)
	writeTestFile(t, root, "wiki/b.md", `# 页面 B

页面 B 提到页面 A。

## 相关页面

- [页面 A][p-a]

[p-a]: ./a.md
`)
	writeTestFile(t, root, "wiki/.gitkeep", "")
	writeTestFile(t, root, "sources/src.md", `# 来源文档

## 节

来源内容。
`)
	writeTestFile(t, root, "assets/logo.svg", `<svg xmlns="http://www.w3.org/2000/svg"></svg>`)
	if err := os.MkdirAll(filepath.Join(root, "wiki"), 0o755); err != nil {
		t.Fatal(err)
	}
	store, err := NewStore(root)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store, root
}

func TestStoreCatalogAndBacklinks(t *testing.T) {
	store, _ := newTestStore(t)

	entries, err := store.Catalog()
	if err != nil {
		t.Fatalf("Catalog: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("entries = %#v", entries)
	}
	if entries[0].Slug != "a" || entries[0].Title != "页面 A" || entries[0].Summary != "A 的摘要。" {
		t.Fatalf("first entry = %#v", entries[0])
	}
	if entries[1].Slug != "b" {
		t.Fatalf("second entry = %#v", entries[1])
	}

	links, err := store.Backlinks("a")
	if err != nil {
		t.Fatalf("Backlinks: %v", err)
	}
	if len(links) != 1 || links[0].Slug != "b" {
		t.Fatalf("backlinks(a) = %#v", links)
	}

	if _, err := store.PageInfo("bad/slug"); err == nil {
		t.Fatal("invalid slug should fail")
	}
	if _, err := store.ReadPage("missing"); err == nil {
		t.Fatal("missing page should fail")
	}
}

func TestStoreSearch(t *testing.T) {
	store, _ := newTestStore(t)

	results, err := store.Search("ALPHA")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 1 || results[0].Slug != "a" {
		t.Fatalf("results = %#v", results)
	}
	if results[0].Snippet == "" {
		t.Fatalf("missing snippet: %#v", results[0])
	}

	byTitle, err := store.Search("页面 B")
	if err != nil {
		t.Fatalf("Search title: %v", err)
	}
	if len(byTitle) == 0 || byTitle[0].Slug != "b" {
		t.Fatalf("title results = %#v", byTitle)
	}

	empty, err := store.Search("   ")
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty search = %#v, %v", empty, err)
	}
}
