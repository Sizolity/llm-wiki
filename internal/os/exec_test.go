package os

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"
)

func TestRunCapturesOutput(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skipf("git executable unavailable: %v", err)
	}
	res, err := Run(context.Background(), Command{Name: "git", Args: []string{"--version"}})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !strings.HasPrefix(string(res.Stdout), "git version") || len(res.Stderr) != 0 {
		t.Fatalf("result = %q / %q", res.Stdout, res.Stderr)
	}
}

func TestRunFailureAndInvalid(t *testing.T) {
	if _, err := Run(context.Background(), Command{Name: " "}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("empty name err = %v, want ErrInvalidCommand", err)
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skipf("git executable unavailable: %v", err)
	}
	_, err := Run(context.Background(), Command{Name: "git", Args: []string{"definitely-not-a-command"}})
	if !errors.Is(err, ErrCommand) {
		t.Fatalf("bad command err = %v, want ErrCommand", err)
	}
	var cmdErr *CommandError
	if !errors.As(err, &cmdErr) {
		t.Fatalf("err type = %T, want *CommandError", err)
	}
	if cmdErr.Name != "git" || cmdErr.ExitCode == 0 || cmdErr.Stderr == "" || cmdErr.Error() == "" {
		t.Fatalf("command error = %+v", cmdErr)
	}
	plain := &CommandError{Name: "tool", Args: []string{"a"}, Err: errors.New("boom")}
	if !strings.Contains(plain.Error(), "boom") || !errors.Is(plain, ErrCommand) || errors.Is(plain, ErrInvalidCommand) {
		t.Fatalf("plain command error behavior: %v", plain.Error())
	}
}
