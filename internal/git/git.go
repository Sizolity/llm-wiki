package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"karo/internal/osfs"
	"karo/internal/paths"
)

var (
	// ErrGit wraps any failed git command or missing git executable.
	ErrGit = errors.New("git: command failed")
	// ErrInvalid reports invalid input to a git operation.
	ErrInvalid = errors.New("git: invalid argument")
	// ErrNotRepository reports a directory that is not inside a Git worktree.
	ErrNotRepository = errors.New("git: not a repository")
	// ErrNoCommits reports an unborn HEAD with no commits yet.
	ErrNoCommits = errors.New("git: repository has no commits")
	// ErrNotFound reports a missing file at the requested revision.
	ErrNotFound = errors.New("git: path not found at revision")
	// ErrNoChanges reports a commit request whose paths have no staged diff.
	ErrNoChanges = errors.New("git: no changes to commit")
)

// CommitID is a full Git object name for a commit.
type CommitID string

// Signature is a Git author/committer identity.
type Signature struct {
	Name  string
	Email string
}

// Entry is one entry in a recursive Git tree listing.
type Entry struct {
	Path   string
	Mode   string
	Type   string
	Object string
}

// Commit is one history record read from git log.
type Commit struct {
	ID      CommitID
	Parents []CommitID
	Author  Signature
	Time    time.Time
	Message string
}

// CommitRequest records worktree paths already changed by the caller. Paths
// are relative to the repository root, slash separated, and non-empty.
type CommitRequest struct {
	Message string
	Author  Signature // optional; when empty, repository Git config is used
	Paths   []string
}

// Repo is an opened Git worktree. It has no mutable state.
type Repo struct {
	dir string
}

// Init creates dir when needed, initializes a Git repository, and opens it.
func Init(ctx context.Context, dir string) (*Repo, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, fmt.Errorf("%w: empty directory", ErrInvalid)
	}
	owner, err := osfs.Open(dir)
	if err != nil {
		return nil, fmt.Errorf("git: prepare directory: %w", err)
	}
	if _, err := runGit(ctx, owner.Root(), nil, "init", "-q"); err != nil {
		return nil, err
	}
	return Open(ctx, owner.Root())
}

// Open locates the worktree containing dir and returns its top-level repo.
func Open(ctx context.Context, dir string) (*Repo, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, fmt.Errorf("%w: empty directory", ErrInvalid)
	}
	out, err := runGit(ctx, dir, nil, "rev-parse", "--show-toplevel")
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return nil, fmt.Errorf("%w: %s", ErrNotRepository, dir)
	}
	top := strings.TrimSpace(string(out))
	if top == "" {
		return nil, fmt.Errorf("%w: %s", ErrNotRepository, dir)
	}
	canonical, err := osfs.CanonicalDir(top)
	if err != nil {
		return nil, fmt.Errorf("git: resolve worktree: %w", err)
	}
	return &Repo{dir: canonical}, nil
}

// Dir returns the canonical worktree root.
func (r *Repo) Dir() string { return r.dir }

// Head returns the current HEAD commit, or ErrNoCommits for an unborn branch.
func (r *Repo) Head(ctx context.Context) (CommitID, error) {
	out, err := r.run(ctx, nil, "rev-parse", "--verify", "--quiet", "HEAD")
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return "", ctxErr
		}
		return "", ErrNoCommits
	}
	return CommitID(strings.TrimSpace(string(out))), nil
}

// Tree lists every entry below rev recursively. An empty rev means HEAD.
func (r *Repo) Tree(ctx context.Context, rev string) ([]Entry, error) {
	revision, err := normalizeRevision(rev)
	if err != nil {
		return nil, err
	}
	out, err := r.run(ctx, nil, "ls-tree", "-r", "-z", "--full-tree", revision)
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0)
	for record := range bytes.SplitSeq(out, []byte{0}) {
		if len(record) == 0 {
			continue
		}
		meta, rel, ok := bytes.Cut(record, []byte{'\t'})
		if !ok {
			return nil, fmt.Errorf("%w: unexpected ls-tree record", ErrGit)
		}
		fields := strings.Fields(string(meta))
		if len(fields) != 3 {
			return nil, fmt.Errorf("%w: unexpected ls-tree fields", ErrGit)
		}
		entries = append(entries, Entry{Path: string(rel), Mode: fields[0], Type: fields[1], Object: fields[2]})
	}
	return entries, nil
}

// ReadFile returns the raw bytes of path at rev. An empty rev means HEAD.
func (r *Repo) ReadFile(ctx context.Context, rev, rel string) ([]byte, error) {
	revision, err := normalizeRevision(rev)
	if err != nil {
		return nil, err
	}
	clean, err := normalizePath(rel)
	if err != nil {
		return nil, err
	}
	out, err := r.run(ctx, nil, "cat-file", "-p", revision+":"+clean)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		var cmdErr *commandError
		if errors.As(err, &cmdErr) && missingObject(cmdErr.stderr) {
			return nil, fmt.Errorf("%w: %s at %s", ErrNotFound, clean, revision)
		}
		return nil, err
	}
	return out, nil
}

// Commits returns history newest first. limit <= 0 returns all commits.
func (r *Repo) Commits(ctx context.Context, limit int) ([]Commit, error) {
	if _, err := r.Head(ctx); err != nil {
		if errors.Is(err, ErrNoCommits) {
			return []Commit{}, nil
		}
		return nil, err
	}
	const format = "%H%x1f%P%x1f%an%x1f%ae%x1f%aI%x1f%B%x1e"
	args := []string{"log", "--format=" + format}
	if limit > 0 {
		args = append(args, "-n", strconv.Itoa(limit))
	}
	out, err := r.run(ctx, nil, args...)
	if err != nil {
		return nil, err
	}
	commits := make([]Commit, 0)
	for record := range strings.SplitSeq(string(out), "\x1e") {
		record = strings.Trim(record, "\r\n")
		if record == "" {
			continue
		}
		fields := strings.SplitN(record, "\x1f", 6)
		if len(fields) != 6 {
			return nil, fmt.Errorf("%w: unexpected log record", ErrGit)
		}
		when, err := time.Parse(time.RFC3339, fields[4])
		if err != nil {
			return nil, fmt.Errorf("%w: parse commit time: %v", ErrGit, err)
		}
		commit := Commit{
			ID:      CommitID(fields[0]),
			Author:  Signature{Name: fields[2], Email: fields[3]},
			Time:    when,
			Message: strings.TrimRight(fields[5], "\r\n"),
		}
		for parent := range strings.FieldsSeq(fields[1]) {
			commit.Parents = append(commit.Parents, CommitID(parent))
		}
		commits = append(commits, commit)
	}
	return commits, nil
}

// Commit stages exactly the requested paths (adds, modifications, deletions)
// and creates one commit for them. The caller must have already applied the
// same changes to the worktree through osfs; this method never writes files.
func (r *Repo) Commit(ctx context.Context, req CommitRequest) (CommitID, error) {
	message := strings.TrimSpace(req.Message)
	if message == "" {
		return "", fmt.Errorf("%w: empty commit message", ErrInvalid)
	}
	paths, err := normalizePaths(req.Paths)
	if err != nil {
		return "", err
	}
	env, err := authorEnv(req.Author)
	if err != nil {
		return "", err
	}
	addArgs := append([]string{"add", "-A", "--"}, paths...)
	if _, err := r.run(ctx, env, addArgs...); err != nil {
		return "", err
	}
	diffArgs := append([]string{"diff", "--cached", "--name-only", "-z", "--"}, paths...)
	staged, err := r.run(ctx, env, diffArgs...)
	if err != nil {
		return "", err
	}
	if len(staged) == 0 {
		return "", ErrNoChanges
	}
	commitArgs := append([]string{"commit", "-q", "-m", message, "--"}, paths...)
	if _, err := r.run(ctx, env, commitArgs...); err != nil {
		return "", err
	}
	return r.Head(ctx)
}

func normalizeRevision(rev string) (string, error) {
	if rev == "" {
		return "HEAD", nil
	}
	if strings.HasPrefix(rev, "-") || strings.ContainsAny(rev, " \t\r\n:") {
		return "", fmt.Errorf("%w: invalid revision %q", ErrInvalid, rev)
	}
	for _, r := range rev {
		if r < 0x20 || r == 0x7f {
			return "", fmt.Errorf("%w: invalid revision %q", ErrInvalid, rev)
		}
	}
	return rev, nil
}

func normalizePaths(rawPaths []string) ([]string, error) {
	if len(rawPaths) == 0 {
		return nil, fmt.Errorf("%w: no paths", ErrInvalid)
	}
	out := make([]string, 0, len(rawPaths))
	seen := make(map[string]bool, len(rawPaths))
	for _, raw := range rawPaths {
		clean, err := normalizePath(raw)
		if err != nil {
			return nil, err
		}
		if seen[clean] {
			continue
		}
		seen[clean] = true
		out = append(out, clean)
	}
	return out, nil
}

func normalizePath(rel string) (string, error) {
	clean, err := paths.Clean(rel, false)
	if err != nil {
		return "", fmt.Errorf("%w: invalid path %q", ErrInvalid, rel)
	}
	return clean, nil
}

func authorEnv(author Signature) ([]string, error) {
	if author.Name == "" && author.Email == "" {
		return nil, nil
	}
	if strings.TrimSpace(author.Name) == "" || strings.TrimSpace(author.Email) == "" {
		return nil, fmt.Errorf("%w: author requires both name and email", ErrInvalid)
	}
	return []string{
		"GIT_AUTHOR_NAME=" + author.Name,
		"GIT_AUTHOR_EMAIL=" + author.Email,
		"GIT_COMMITTER_NAME=" + author.Name,
		"GIT_COMMITTER_EMAIL=" + author.Email,
	}, nil
}

func (r *Repo) run(ctx context.Context, env []string, args ...string) ([]byte, error) {
	return runGit(ctx, r.dir, env, args...)
}

type commandError struct {
	args   []string
	stderr string
	err    error
}

func (e *commandError) Error() string {
	detail := e.stderr
	if detail == "" {
		detail = e.err.Error()
	}
	return fmt.Sprintf("%s: git %s: %s", ErrGit, strings.Join(e.args, " "), detail)
}

func (e *commandError) Unwrap() error { return e.err }

func (e *commandError) Is(target error) bool { return target == ErrGit }

func runGit(ctx context.Context, dir string, env []string, args ...string) ([]byte, error) {
	fullArgs := make([]string, 0, len(args)+4)
	fullArgs = append(fullArgs, "-C", dir, "-c", "core.quotepath=false")
	fullArgs = append(fullArgs, args...)
	cmd := exec.CommandContext(ctx, "git", fullArgs...)
	cmd.Env = append(osfs.Environ(), "GIT_TERMINAL_PROMPT=0")
	cmd.Env = append(cmd.Env, env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, &commandError{args: args, stderr: strings.TrimSpace(stderr.String()), err: err}
	}
	return stdout.Bytes(), nil
}

func missingObject(stderr string) bool {
	return strings.Contains(stderr, "does not exist") ||
		strings.Contains(stderr, "Not a valid object name") ||
		strings.Contains(stderr, "invalid object name") ||
		strings.Contains(stderr, "exists on disk, but not in")
}
