// Package paths is the single definition of workspace-relative path policy.
//
// Paths are slash-separated, relative to the workspace root, and portable
// across Windows and Unix. The package imports only the standard library and
// performs no file-system access; osfs converts clean paths to native paths.
package paths

import (
	"errors"
	"fmt"
	"path"
	"strings"
)

var (
	// ErrInvalid reports a malformed or non-portable relative path.
	ErrInvalid = errors.New("paths: invalid relative path")
	// ErrEscape reports a path that escapes the workspace root.
	ErrEscape = errors.New("paths: path escapes workspace root")
)

// Clean validates raw and returns its canonical slash-separated form. When
// allowRoot is true, "" and "." denote the workspace root and clean to "".
func Clean(raw string, allowRoot bool) (string, error) {
	if raw == "" || raw == "." {
		if allowRoot {
			return "", nil
		}
		return "", fmt.Errorf("%w: empty path", ErrInvalid)
	}
	if strings.HasPrefix(raw, "/") || hasDrivePrefix(raw) {
		return "", fmt.Errorf("%w: %q", ErrEscape, raw)
	}
	if strings.ContainsRune(raw, '\\') {
		return "", fmt.Errorf("%w: %q must use forward slashes", ErrInvalid, raw)
	}
	segments := strings.Split(raw, "/")
	for _, segment := range segments {
		if segment == ".." {
			return "", fmt.Errorf("%w: %q", ErrEscape, raw)
		}
		if segment == "" || segment == "." {
			return "", fmt.Errorf("%w: %q has an empty or relative segment", ErrInvalid, raw)
		}
		if strings.HasSuffix(segment, ".") || strings.HasSuffix(segment, " ") {
			return "", fmt.Errorf("%w: %q ends with dot or space", ErrInvalid, raw)
		}
		if strings.ContainsAny(segment, `<>:"|?*`) {
			return "", fmt.Errorf("%w: %q contains a reserved character", ErrInvalid, raw)
		}
		for _, r := range segment {
			if r < 0x20 || r == 0x7f {
				return "", fmt.Errorf("%w: %q contains a control character", ErrInvalid, raw)
			}
		}
		if reservedName(segment) {
			return "", fmt.Errorf("%w: %q is a reserved device name", ErrInvalid, raw)
		}
	}
	return strings.Join(segments, "/"), nil
}

// CleanPage validates a page path and requires the .md suffix.
func CleanPage(raw string) (string, error) {
	clean, err := Clean(raw, false)
	if err != nil {
		return "", err
	}
	if !IsPageFile(clean) {
		return "", fmt.Errorf("%w: page path %q must end with .md", ErrInvalid, raw)
	}
	return clean, nil
}

// IsPageFile reports whether a clean path has the page extension.
func IsPageFile(rel string) bool {
	return strings.HasSuffix(rel, ".md")
}

// Dir returns the parent directory of a clean path, or "." at the root.
func Dir(rel string) string {
	dir := path.Dir(rel)
	if dir == "/" {
		return "."
	}
	return dir
}

// Title derives the fallback page title from a page path: its base name
// without the .md suffix.
func Title(rel string) string {
	base := path.Base(rel)
	base = strings.TrimSuffix(base, ".md")
	if base == "" || base == "." {
		return rel
	}
	return base
}

// Resolve resolves a local link target relative to the directory of fromFile.
// Targets may traverse parent directories as long as the result stays inside
// the workspace root; absolute, backslash, trailing-slash and escaping targets
// are rejected.
func Resolve(fromFile, target string) (string, error) {
	if target == "" || strings.HasSuffix(target, "/") {
		return "", fmt.Errorf("%w: invalid local target %q", ErrInvalid, target)
	}
	if strings.HasPrefix(target, "/") || hasDrivePrefix(target) {
		return "", fmt.Errorf("%w: %q", ErrEscape, target)
	}
	if strings.ContainsRune(target, '\\') {
		return "", fmt.Errorf("%w: %q must use forward slashes", ErrInvalid, target)
	}
	joined := path.Clean(path.Join(Dir(fromFile), target))
	if joined == "." || joined == ".." || strings.HasPrefix(joined, "../") {
		return "", fmt.Errorf("%w: %q", ErrEscape, target)
	}
	return Clean(joined, false)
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
