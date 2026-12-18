package utils

import (
	"errors"
	"testing"
)

func TestCleanPath(t *testing.T) {
	valid := []string{"index.md", "wiki/markdown.md", "目录/页.md", ".wiki/meta.json", "wiki/My Page.md", "wiki/a_b.md", "COM12", "LPT12", "COMX", "COM0"}
	for _, raw := range valid {
		if got, err := CleanPath(raw, false); err != nil || got != raw {
			t.Errorf("CleanPath(%q) = %q, %v; want unchanged", raw, got, err)
		}
	}
	if got, err := CleanPath("", true); err != nil || got != "" {
		t.Errorf("CleanPath root = %q, %v; want empty", got, err)
	}
	escapes := []string{"/abs.md", "C:", "A:/abs.md", "C:/abs.md", "Z:/abs.md", "a:/abs.md", "z:/abs.md", "C:\\abs.md", "../a.md", "a/../../b.md"}
	for _, raw := range escapes {
		if _, err := CleanPath(raw, false); !errors.Is(err, ErrPathEscape) {
			t.Errorf("CleanPath(%q) err = %v, want ErrPathEscape", raw, err)
		}
	}
	invalid := []string{"", ".", "wiki/", "wiki//a.md", "wiki/./a.md", "wiki\\a.md", "a:b.md", "C:relative.md", "0:/x.md", "@:/x.md", "CON", "CON.md", "con.txt", "PRN", "AUX", "NUL", "COM1", "COM9", "LPT1", "wiki/trailing.", "wiki/trailing ", "wiki/\x00.md", "wiki/\x1f.md", "wiki/\x7f.md"}
	for _, raw := range invalid {
		if _, err := CleanPath(raw, false); !errors.Is(err, ErrInvalidPath) {
			t.Errorf("CleanPath(%q) err = %v, want ErrInvalidPath", raw, err)
		}
	}
}

func TestJoinPath(t *testing.T) {
	cases := []struct {
		from, target, want string
	}{
		{"wiki/markdown.md", "./extra.md", "wiki/extra.md"},
		{"wiki/markdown.md", "../sources/doc.pdf", "sources/doc.pdf"},
		{"wiki/a/b.md", "../c.md", "wiki/c.md"},
		{"index.md", "sub/a.md", "sub/a.md"},
	}
	for _, tc := range cases {
		got, err := JoinPath(tc.from, tc.target)
		if err != nil || got != tc.want {
			t.Errorf("JoinPath(%q, %q) = %q, %v; want %q", tc.from, tc.target, got, err, tc.want)
		}
	}
	escapes := []struct{ from, target string }{
		{"wiki/a.md", "../../outside.md"},
		{"a.md", "../outside.md"},
		{"a.md", ".."},
		{"a/b.md", "../.."},
		{"a.md", "."},
		{"wiki/a.md", ".."},
		{"wiki/a.md", "/root.md"},
		{"wiki/a.md", "C:/x.md"},
	}
	for _, tc := range escapes {
		if _, err := JoinPath(tc.from, tc.target); !errors.Is(err, ErrPathEscape) {
			t.Errorf("JoinPath(%q, %q) err = %v, want ErrPathEscape", tc.from, tc.target, err)
		}
	}
	invalid := []struct{ from, target string }{
		{"wiki/a.md", ""},
		{"wiki/a.md", "dir/"},
		{"wiki/a.md", ".\\x.md"},
		{"wiki/a.md", "a:b.md"},
		{"wiki/a.md", "9:/x.md"},
	}
	for _, tc := range invalid {
		if _, err := JoinPath(tc.from, tc.target); !errors.Is(err, ErrInvalidPath) {
			t.Errorf("JoinPath(%q, %q) err = %v, want ErrInvalidPath", tc.from, tc.target, err)
		}
	}
}

func TestRelPath(t *testing.T) {
	cases := []struct {
		from, target, want string
	}{
		{"wiki/home.md", "wiki/index.md", "./index.md"},
		{"wiki/a/home.md", "wiki/a/index.md", "./index.md"},
		{"wiki/a/home.md", "wiki/b/index.md", "../b/index.md"},
		{"wiki/home.md", "sources/doc.pdf", "../sources/doc.pdf"},
		{"index.md", "wiki/a.md", "./wiki/a.md"},
		{"a/b/c.md", "a/x/y.md", "../x/y.md"},
	}
	for _, tc := range cases {
		if got := RelPath(tc.from, tc.target); got != tc.want {
			t.Errorf("RelPath(%q, %q) = %q, want %q", tc.from, tc.target, got, tc.want)
		}
	}
}

func TestBaseName(t *testing.T) {
	if BaseName("wiki/Markdown Extra.md") != "Markdown Extra.md" || BaseName("a/b") != "b" || BaseName("") != "." {
		t.Fatalf("BaseName mismatch: %q %q %q", BaseName("wiki/Markdown Extra.md"), BaseName("a/b"), BaseName(""))
	}
}
