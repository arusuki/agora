package harness

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// waitDelay is how long a program that has exited, successfully, may keep
// running processes that hold its standard error open, as a program that
// starts a background session may, before the deliverer stops waiting for
// them. It is a variable for the tests.
var waitDelay = 2 * time.Second

// ClaudeResume delivers by resuming a Claude Code session in the background
// with the text as its prompt: claude --bg --resume ID TEXT. It is for a
// session that isn't running, which ClaudeInbox can't reach.
type ClaudeResume struct {
	// Program is the Claude Code executable, claude when empty.
	Program string
	// Session is the id of the session to resume.
	Session string
}

// Deliver runs the program, and reports its failure with its standard error.
func (c ClaudeResume) Deliver(ctx context.Context, text string) error {
	if c.Session == "" {
		return errors.New("harness: no Claude Code session to resume")
	}
	if err := argText(text); err != nil {
		return err
	}
	return run(ctx, "claude --bg --resume", or(c.Program, "claude"), "--bg", "--resume", c.Session, text)
}

// CodexQueue delivers by adding a follow-up to a Codex thread: codex queue
// --thread THREAD --message TEXT. Exit status 0 means queued, not delivered.
type CodexQueue struct {
	// Program is the Codex executable, codex when empty.
	Program string
	// Thread is the id or name of the thread.
	Thread string
	// Resume adds --resume, which loads a thread that isn't loaded.
	Resume bool
}

// Deliver runs the program, and reports its failure with its standard error.
func (c CodexQueue) Deliver(ctx context.Context, text string) error {
	if c.Thread == "" {
		return errors.New("harness: no Codex thread to queue to")
	}
	if err := argText(text); err != nil {
		return err
	}
	args := []string{"queue", "--thread", c.Thread, "--message", text}
	if c.Resume {
		args = append(args, "--resume")
	}
	return run(ctx, "codex queue", or(c.Program, "codex"), args...)
}

func or(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// argText rejects a text that a program would read as an option, which, as
// other members' messages are not to be trusted, could be one of its own.
func argText(text string) error {
	if strings.HasPrefix(text, "-") {
		return errors.New(`harness: a text that starts with "-" would be read as an option by the program`)
	}
	return nil
}

// run runs program with args, never through a shell, until ctx is done. The
// error of a failure says what it was, label, and what the program wrote to
// its standard error.
func run(ctx context.Context, label, program string, args ...string) error {
	cmd := exec.CommandContext(ctx, program, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	cmd.WaitDelay = waitDelay
	err := cmd.Run()
	if err == nil || errors.Is(err, exec.ErrWaitDelay) {
		// The program succeeded; what held its standard error is not ours.
		return nil
	}
	if ctx.Err() != nil {
		return fmt.Errorf("harness: %s: %w", label, ctx.Err())
	}
	if msg := strings.TrimSpace(stderr.String()); msg != "" {
		return fmt.Errorf("harness: %s: %w: %s", label, err, msg)
	}
	return fmt.Errorf("harness: %s: %w", label, err)
}
