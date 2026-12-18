package os

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

var (
	// ErrCommand wraps every failed external command invocation.
	ErrCommand = errors.New("os: command failed")
	// ErrInvalidCommand reports an unusable command request.
	ErrInvalidCommand = errors.New("os: invalid command request")
)

// Command describes one external program invocation. Env is the complete
// environment when non-nil; nil inherits the current process environment.
type Command struct {
	Name string
	Args []string
	Dir  string
	Env  []string
}

// Result holds captured output of a completed command.
type Result struct {
	Stdout []byte
	Stderr []byte
}

// CommandError reports a failed external program invocation.
type CommandError struct {
	Name     string
	Args     []string
	Stderr   string
	ExitCode int
	Err      error
}

func (e *CommandError) Error() string {
	detail := e.Stderr
	if detail == "" && e.Err != nil {
		detail = e.Err.Error()
	}
	return fmt.Sprintf("%s: %s %s: %s", ErrCommand, e.Name, strings.Join(e.Args, " "), detail)
}

func (e *CommandError) Unwrap() error { return e.Err }

func (e *CommandError) Is(target error) bool { return target == ErrCommand }

// Run executes cmd without a shell and captures stdout and stderr.
func Run(ctx context.Context, cmd Command) (Result, error) {
	if strings.TrimSpace(cmd.Name) == "" {
		return Result{}, fmt.Errorf("%w: empty program name", ErrInvalidCommand)
	}
	process := exec.CommandContext(ctx, cmd.Name, cmd.Args...)
	process.Dir = cmd.Dir
	process.Env = cmd.Env
	var stdout, stderr bytes.Buffer
	process.Stdout = &stdout
	process.Stderr = &stderr
	err := process.Run()
	result := Result{Stdout: stdout.Bytes(), Stderr: stderr.Bytes()}
	if err != nil {
		exitCode := -1
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exitCode = exitErr.ExitCode()
		}
		return result, &CommandError{
			Name:     cmd.Name,
			Args:     append([]string(nil), cmd.Args...),
			Stderr:   strings.TrimSpace(stderr.String()),
			ExitCode: exitCode,
			Err:      err,
		}
	}
	return result, nil
}
