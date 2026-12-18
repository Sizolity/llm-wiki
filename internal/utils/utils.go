// Package utils provides stateless helpers shared across packages.
package utils

import (
	"errors"
	"fmt"
	"path"
	"strings"
)

var (
	// ErrInvalidPath reports a malformed or non-portable relative path.
	ErrInvalidPath = errors.New("tools: invalid relative path")
	// ErrPathEscape reports a path that escapes the workspace root.
	ErrPathEscape = errors.New("tools: path escapes workspace root")
)

// CleanPath validates raw and returns its canonical slash-separated form.
// When allowRoot is true, "" and "." denote the root and clean to "".
func CleanPath(raw string, allowRoot bool) (string, error) {
	if raw == "" || raw == "." {
		if allowRoot {
			return "", nil
		}
		return "", fmt.Errorf("%w: empty path", ErrInvalidPath)
	}
	if strings.HasPrefix(raw, "/") || hasDrivePrefix(raw) {
		return "", fmt.Errorf("%w: %q", ErrPathEscape, raw)
	}
	if strings.ContainsRune(raw, '\\') {
		return "", fmt.Errorf("%w: %q must use forward slashes", ErrInvalidPath, raw)
	}
	segments := strings.Split(raw, "/")
	for _, segment := range segments {
		if segment == ".." {
			return "", fmt.Errorf("%w: %q", ErrPathEscape, raw)
		}
		if segment == "" || segment == "." {
			return "", fmt.Errorf("%w: %q has an empty or relative segment", ErrInvalidPath, raw)
		}
		if strings.HasSuffix(segment, ".") || strings.HasSuffix(segment, " ") {
			return "", fmt.Errorf("%w: %q ends with dot or space", ErrInvalidPath, raw)
		}
		if strings.ContainsAny(segment, `<>:"|?*`) {
			return "", fmt.Errorf("%w: %q contains a reserved character", ErrInvalidPath, raw)
		}
		for _, r := range segment {
			if r < 0x20 || r == 0x7f {
				return "", fmt.Errorf("%w: %q contains a control character", ErrInvalidPath, raw)
			}
		}
		if reservedName(segment) {
			return "", fmt.Errorf("%w: %q is a reserved device name", ErrInvalidPath, raw)
		}
	}
	return strings.Join(segments, "/"), nil
}

// JoinPath resolves target relative to the directory containing fromFile.
// Targets may ascend as long as the result stays inside the workspace root.
func JoinPath(fromFile, target string) (string, error) {
	if target == "" || strings.HasSuffix(target, "/") {
		return "", fmt.Errorf("%w: invalid local target %q", ErrInvalidPath, target)
	}
	if strings.HasPrefix(target, "/") || hasDrivePrefix(target) {
		return "", fmt.Errorf("%w: %q", ErrPathEscape, target)
	}
	if strings.ContainsRune(target, '\\') {
		return "", fmt.Errorf("%w: %q must use forward slashes", ErrInvalidPath, target)
	}
	dir := path.Dir(fromFile)
	if dir == "/" {
		dir = "."
	}
	joined := path.Clean(path.Join(dir, target))
	if joined == "." || joined == ".." || strings.HasPrefix(joined, "../") {
		return "", fmt.Errorf("%w: %q", ErrPathEscape, target)
	}
	return CleanPath(joined, false)
}

// RelPath returns the slash-separated link target from the page at fromFile to
// the clean workspace path target. Same-directory and descendant targets are
// prefixed with "./"; upward targets start with "../".
func RelPath(fromFile, target string) string {
	fromDir := path.Dir(fromFile)
	if fromDir == "/" || fromDir == "." {
		fromDir = ""
	}
	var fromParts []string
	if fromDir != "" {
		fromParts = strings.Split(fromDir, "/")
	}
	toParts := strings.Split(target, "/")
	common := 0
	for common < len(fromParts) && common < len(toParts) && fromParts[common] == toParts[common] {
		common++
	}
	parts := make([]string, 0, len(fromParts)-common+len(toParts)-common)
	for i := common; i < len(fromParts); i++ {
		parts = append(parts, "..")
	}
	parts = append(parts, toParts[common:]...)
	rel := strings.Join(parts, "/")
	if rel == "" {
		return "."
	}
	if !strings.HasPrefix(rel, "../") && rel != ".." {
		rel = "./" + rel
	}
	return rel
}

// BaseName returns the last slash-separated segment of rel.
func BaseName(rel string) string {
	base := path.Base(rel)
	if base == "/" {
		return "."
	}
	return base
}

func hasDrivePrefix(raw string) bool {
	if len(raw) < 2 || raw[1] != ':' {
		return false
	}
	letter := raw[0]
	if (letter < 'A' || letter > 'Z') && (letter < 'a' || letter > 'z') {
		return false
	}
	return len(raw) == 2 || raw[2] == '/' || raw[2] == '\\'
}

func reservedName(segment string) bool {
	base := strings.ToUpper(segment)
	if before, _, ok := strings.Cut(base, "."); ok {
		base = before
	}
	switch base {
	case "CON", "PRN", "AUX", "NUL":
		return true
	default:
	}
	if len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) {
		digit := base[3]
		return digit >= '1' && digit <= '9'
	}
	return false
}
