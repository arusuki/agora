package cli

import (
	"context"
	"errors"
	"io"

	"github.com/zlcwwhq/agora/internal/harness"
)

// delivery is how join delivers: the deliverer, the mode that it is, and,
// when auto chose it, why.
type delivery struct {
	harness.Deliverer
	mode, why string
}

// windowsClaude is why join can't deliver into Claude Code on Windows.
const windowsClaude = "Claude Code's inbox is a named pipe on Windows, which agora can't reach yet"

// delivery chooses how join delivers, as --deliver says, printing to stdout.
// It fails if the mode can't deliver at all.
func (c *ctx) delivery(stdout io.Writer) (delivery, error) {
	switch c.o.deliver {
	case "print":
		if c.o.set["session"] || c.o.set["resume"] {
			return delivery{}, usagef("--session and --resume aren't for --deliver print, which delivers to standard output")
		}
		return delivery{Deliverer: harness.Print{W: stdout}, mode: "print"}, nil
	case "auto":
		return c.autoDelivery(stdout)
	case "claude-code":
		return c.claudeDelivery(c.o.session)
	case "codex":
		return c.codexDelivery(c.o.session)
	}
	return delivery{}, usagef("invalid --deliver %q: want auto, print, claude-code, or codex", c.o.deliver)
}

// autoDelivery chooses the first of claude-code, codex, and print that
// applies. When it chooses print, its why says what kept it from the others.
func (c *ctx) autoDelivery(stdout io.Writer) (delivery, error) {
	var notClaude string
	switch self := c.env.Getenv("CLAUDE_CODE_SESSION_ID"); {
	case c.env.Getenv("CLAUDE_CODE_MESSAGING_SOCKET") == "":
		notClaude = "CLAUDE_CODE_MESSAGING_SOCKET isn't set"
	case c.env.GOOS == "windows":
		notClaude = windowsClaude
	case c.o.session != "" && c.o.session != self:
		notClaude = "--session isn't the session that runs join"
	default:
		// The session that runs join is delivered to through its own socket.
		return c.claudeDelivery("")
	}

	who, _, _ := c.identity(true) // a failure shows when join resolves it again
	thread := c.o.session
	if thread == "" {
		thread = c.env.Getenv("CODEX_THREAD_ID")
	}
	var notCodex string
	switch {
	case who.Harness != "codex":
		notCodex = "the identity's harness isn't codex"
	case thread == "":
		notCodex = "no Codex thread is known: --session or CODEX_THREAD_ID gives one"
	default:
		return c.codexDelivery(thread)
	}
	return delivery{Deliverer: harness.Print{W: stdout}, mode: "print",
		why: "not claude-code: " + notClaude + "; not codex: " + notCodex}, nil
}

// codexDelivery delivers into the Codex thread, else CODEX_THREAD_ID, with
// codex queue.
func (c *ctx) codexDelivery(thread string) (delivery, error) {
	if thread == "" {
		thread = c.env.Getenv("CODEX_THREAD_ID")
	}
	if thread == "" {
		return delivery{}, errors.New("--deliver codex needs a thread: pass --session ID or set CODEX_THREAD_ID")
	}
	return delivery{Deliverer: harness.CodexQueue{Program: c.env.CodexProgram, Thread: thread, Resume: c.o.resume}, mode: "codex"}, nil
}

// claudeDelivery delivers into the Claude Code session with id session, or,
// without one, into the session that runs join.
func (c *ctx) claudeDelivery(session string) (delivery, error) {
	if c.env.GOOS == "windows" {
		return delivery{}, errors.New("--deliver claude-code can't be used here: " + windowsClaude + "; --deliver print writes the messages to standard output")
	}
	d := claudeCode{session: session}
	if dirs := c.harnessDirs("CLAUDE_CONFIG_DIR", ".claude"); len(dirs) > 0 {
		d.configDir = dirs[0]
	}
	if session == "" {
		d.inbox = harness.ClaudeInbox{Socket: c.env.Getenv("CLAUDE_CODE_MESSAGING_SOCKET"), Token: c.env.Getenv("CLAUDE_CODE_MESSAGING_TOKEN")}
		if d.inbox.Socket == "" {
			return delivery{}, errors.New("--deliver claude-code without --session needs CLAUDE_CODE_MESSAGING_SOCKET, which Claude Code gives the commands of its session: " +
				"run join from one, or pass --session ID to deliver to a session by its id")
		}
		d.session = c.env.Getenv("CLAUDE_CODE_SESSION_ID")
	}
	if c.o.resume {
		if d.session == "" {
			return delivery{}, errors.New("--resume needs the session to resume: pass --session ID or set CLAUDE_CODE_SESSION_ID")
		}
		d.resume = harness.ClaudeResume{Program: c.env.ClaudeProgram, Session: d.session}
	}
	if (session != "" || c.o.resume) && d.configDir == "" {
		return delivery{}, errors.New("can't tell where Claude Code keeps its session files: set CLAUDE_CONFIG_DIR to an absolute path, or HOME")
	}
	return delivery{Deliverer: d, mode: "claude-code"}, nil
}

// claudeCode delivers into a Claude Code session's inbox, and, with resume,
// resumes the session where it doesn't run.
type claudeCode struct {
	// inbox is the socket and token of the session that runs join, when
	// join delivers to it; else the session is looked up by its id.
	inbox harness.ClaudeInbox
	// session is the id of the session to look up, or to resume; configDir
	// is where Claude Code keeps its session files.
	session, configDir string
	// resume, if set, delivers to a session that isn't running.
	resume harness.Deliverer
}

// Deliver delivers text into the session, resuming it when it doesn't run
// and join was told to.
func (d claudeCode) Deliver(ctx context.Context, text string) error {
	err := d.toInbox(ctx, text)
	if d.resume != nil && errors.Is(err, harness.ErrNotRunning) {
		return d.resume.Deliver(ctx, text)
	}
	return err
}

// toInbox delivers text to the session's inbox. A session found by its id is
// looked up for each delivery, as one that was resumed or restarted listens
// on a socket of its own; it is delivered to without a token, so that its
// crossSessionInbound setting decides whether it takes the text.
func (d claudeCode) toInbox(ctx context.Context, text string) error {
	if d.inbox.Socket != "" {
		err := d.inbox.Deliver(ctx, text)
		// With resume, a socket that is gone may be the session's before it
		// was resumed, which now listens at another.
		if d.resume == nil || !errors.Is(err, harness.ErrNotRunning) {
			return err
		}
	}
	socket, err := harness.FindClaudeSocket(d.configDir, d.session)
	if err != nil {
		return err
	}
	return harness.ClaudeInbox{Socket: socket}.Deliver(ctx, text)
}
