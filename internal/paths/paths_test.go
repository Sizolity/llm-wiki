package paths

import (
	"errors"
	"testing"
)

func TestClean(t *testing.T) {
	valid := []string{"index.md", "wiki/markdown.md", "目录/页.md", ".wiki/meta.json"}
	for _, raw := range valid {
		if got, err := Clean(raw, false); err != nil || got != raw {
			t.Errorf("Clean(%q) = %q, %v; want unchanged", raw, got, err)
		}
	}
	if got, err := Clean("", true); err != nil || got != "" {
		t.Errorf("Clean root = %q, %v; want empty", got, err)
	}
	if got, err := Clean(".", true); err != nil || got != "" {
		t.Errorf("Clean . root = %q, %v; want empty", got, err)
	}
	escapes := []string{"/abs.md", "C:/abs.md", "../a.md", "a/../../b.md"}
	for _, raw := range escapes {
		if _, err := Clean(raw, false); !errors.Is(err, ErrEscape) {
			t.Errorf("Clean(%q) err = %v, want ErrEscape", raw, err)
		}
	}
	invalid := []string{"", ".", "wiki/", "wiki//a.md", "wiki/./a.md", "wiki\\a.md", "a:b.md", "CON.md", "wiki/trailing.", "wiki/trailing ", "wiki/\x00.md"}
	for _, raw := range invalid {
		if _, err := Clean(raw, false); !errors.Is(err, ErrInvalid) {
			t.Errorf("Clean(%q) err = %v, want ErrInvalid", raw, err)
		}
	}
}

func TestPageHelpers(t *testing.T) {
	if got, err := CleanPage("wiki/page.md"); err != nil || got != "wiki/page.md" {
		t.Fatalf("CleanPage = %q, %v", got, err)
	}
	if _, err := CleanPage("wiki/page.txt"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("CleanPage non-md err = %v, want ErrInvalid", err)
	}
	if IsPageFile("a/b.md") != true || IsPageFile("a/b.txt") != false {
		t.Fatal("IsPageFile mismatch")
	}
	if Dir("index.md") != "." || Dir("wiki/a.md") != "wiki" || Dir("a/b/c.md") != "a/b" {
		t.Fatalf("Dir mismatch: %q %q %q", Dir("index.md"), Dir("wiki/a.md"), Dir("a/b/c.md"))
	}
	if Title("wiki/Markdown Extra.md") != "Markdown Extra" || Title("a/b") != "b" {
		t.Fatalf("Title mismatch: %q %q", Title("wiki/Markdown Extra.md"), Title("a/b"))
	}
}

func TestResolve(t *testing.T) {
	cases := []struct {
		from, target, want string
	}{
		{"wiki/markdown.md", "./extra.md", "wiki/extra.md"},
		{"wiki/markdown.md", "../sources/doc.pdf", "sources/doc.pdf"},
		{"wiki/a/b.md", "../c.md", "wiki/c.md"},
		{"index.md", "sub/a.md", "sub/a.md"},
	}
	for _, tc := range cases {
		got, err := Resolve(tc.from, tc.target)
		if err != nil || got != tc.want {
			t.Errorf("Resolve(%q, %q) = %q, %v; want %q", tc.from, tc.target, got, err, tc.want)
		}
	}
	escapes := []struct{ from, target string }{
		{"wiki/a.md", "../../outside.md"},
		{"a.md", "../outside.md"},
		{"wiki/a.md", "/root.md"},
		{"wiki/a.md", "C:/x.md"},
	}
	for _, tc := range escapes {
		if _, err := Resolve(tc.from, tc.target); !errors.Is(err, ErrEscape) {
			t.Errorf("Resolve(%q, %q) err = %v, want ErrEscape", tc.from, tc.target, err)
		}
	}
	invalid := []struct{ from, target string }{
		{"wiki/a.md", ""},
		{"wiki/a.md", "dir/"},
		{"wiki/a.md", ".\\x.md"},
		{"wiki/a.md", "a:b.md"},
	}
	for _, tc := range invalid {
		if _, err := Resolve(tc.from, tc.target); !errors.Is(err, ErrInvalid) {
			t.Errorf("Resolve(%q, %q) err = %v, want ErrInvalid", tc.from, tc.target, err)
		}
	}
}
