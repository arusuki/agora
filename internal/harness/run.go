package harness

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"
)

// waitDelay is how long a program that has exited, successfully, may keep
// running processes that hold its output open, as a program that
// starts a background session may, before the deliverer stops waiting for
// them. It is a variable for the tests.
var waitDelay = 2 * time.Second

// ClaudeResume continues a Claude Code session in the background, idle and
// without a prompt: claude --bg --resume ID. It is for a session that isn't
// running, which ClaudeInbox can't reach; once it listens, ClaudeInbox
// delivers to it, so that what it is sent arrives as a message from another
// session rather than as its user's turn.
type ClaudeResume struct {
	// Program is the Claude Code executable, claude when empty.
	Program string
	// Session is the id of the session to resume.
	Session string
}

// Start runs the program, and reports its failure with its standard error.
// It returns the short id under which claude says that it started the
// session, which claude respawn, stop, and logs take, and session files name
// as jobId: the session's own, or, when the session was running after all,
// that of a copy; empty when claude named none.
func (c ClaudeResume) Start(ctx context.Context) (string, error) {
	if c.Session == "" {
		return "", errors.New("harness: no Claude Code session to resume")
	}
	if err := argText(c.Session); err != nil {
		return "", err
	}
	out, err := runOutput(ctx, "claude --bg --resume", or(c.Program, "claude"), "--bg", "--resume", c.Session)
	if err != nil {
		return "", err
	}
	return out.started(), nil
}

// ClaudeRespawn restarts a background Claude Code session under the same id,
// idle: claude respawn ID.
type ClaudeRespawn struct {
	// Program is the Claude Code executable, claude when empty.
	Program string
	// ID is the session's short id, as claude agents lists it, which isn't
	// always the start of its session id.
	ID string
}

// Run runs the program, and reports its failure with its standard error.
func (c ClaudeRespawn) Run(ctx context.Context) error {
	if c.ID == "" {
		return errors.New("harness: no Claude Code session to respawn")
	}
	if err := argText(c.ID); err != nil {
		return err
	}
	_, err := runOutput(ctx, "claude respawn", or(c.Program, "claude"), "respawn", c.ID)
	return err
}

// ClaudeAgent is a background Claude Code session as claude agents lists it.
type ClaudeAgent struct {
	// ID is the short id that claude respawn, stop, and logs take.
	ID string `json:"id"`
	// SessionID is the session's id.
	SessionID string `json:"sessionId"`
	// Kind is background for the sessions that run, or ran, in the
	// background.
	Kind string `json:"kind"`
}

// ClaudeAgents lists the background Claude Code sessions, running or not:
// claude agents --json --all. Sessions that never ran in the background,
// interactive ones and those of claude -p, aren't in it.
func ClaudeAgents(ctx context.Context, program string) ([]ClaudeAgent, error) {
	out, err := runOutput(ctx, "claude agents", or(program, "claude"), "agents", "--json", "--all")
	if err != nil {
		return nil, err
	}
	var agents []ClaudeAgent
	if err := json.Unmarshal([]byte(out.stdout), &agents); err != nil {
		return nil, fmt.Errorf("harness: claude agents: reading its list: %w", err)
	}
	return agents, nil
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

// AntigravitySend delivers into an Antigravity conversation through its
// running language server: agy agentapi send-message -- CONVERSATION TEXT.
// Exit status 0 means accepted by the language server, not read.
type AntigravitySend struct {
	// Program is the Antigravity executable that handles the agentapi
	// subcommand, such as ANTIGRAVITY_AGENTAPI_EXE, or agy when empty.
	Program string
	// Conversation is the id of the conversation to deliver to.
	Conversation string
	// Address and Token are the language server's ANTIGRAVITY_LS_ADDRESS
	// and ANTIGRAVITY_CSRF_TOKEN, passed to the program in its environment.
	Address, Token string
}

// Deliver runs the program, passing Address and Token in its environment and
// clearing ANTIGRAVITY_CONVERSATION_ID and ANTIGRAVITY_SOURCE_METADATA so
// that Antigravity delivers text as a system message. A failure reports the
// JSON error on standard output when there is one, else standard error or
// standard output.
func (a AntigravitySend) Deliver(ctx context.Context, text string) error {
	if a.Conversation == "" {
		return errors.New("harness: no Antigravity conversation to send to")
	}
	if a.Address == "" {
		return errors.New("harness: no Antigravity language server address")
	}
	if a.Token == "" {
		return errors.New("harness: no Antigravity CSRF token")
	}
	env := envWith(os.Environ(), map[string]string{
		"ANTIGRAVITY_LS_ADDRESS": a.Address,
		"ANTIGRAVITY_CSRF_TOKEN": a.Token,
	}, "ANTIGRAVITY_CONVERSATION_ID", "ANTIGRAVITY_SOURCE_METADATA")
	const label = "agy agentapi send-message"
	out, err := runCmd(ctx, label, or(a.Program, "agy"), env,
		"agentapi", "send-message", "--", a.Conversation, text)
	if err == nil || ctx.Err() != nil {
		return err
	}
	if msg := agentapiError(out.stdout); msg != "" {
		return formatCmdError(label, err, msg)
	}
	if strings.TrimSpace(out.stderr) == "" {
		if msg := strings.TrimSpace(out.stdout); msg != "" {
			return formatCmdError(label, err, msg)
		}
	}
	return err
}

// agentapiError extracts the trimmed error message from the JSON object that
// agy agentapi writes to standard output on failure, or "" if there is none.
func agentapiError(stdout string) string {
	var body struct {
		Error string `json:"error"`
	}
	if json.Unmarshal([]byte(stdout), &body) != nil {
		return ""
	}
	return strings.TrimSpace(body.Error)
}

// formatCmdError reports a failed program with msg, unwrapping any earlier
// label so the returned error still wraps the *exec.ExitError without
// duplicating the prefix.
func formatCmdError(label string, err error, msg string) error {
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return fmt.Errorf("harness: %s: %w: %s", label, ee, msg)
	}
	return fmt.Errorf("harness: %s: %w: %s", label, err, msg)
}

// envWith returns base with the variables in set replaced or added and those
// in drop removed. Variable names match case-insensitively, as Windows' do.
func envWith(base []string, set map[string]string, drop ...string) []string {
	omit := func(k string) bool {
		for name := range set {
			if strings.EqualFold(k, name) {
				return true
			}
		}
		for _, name := range drop {
			if strings.EqualFold(k, name) {
				return true
			}
		}
		return false
	}
	env := make([]string, 0, len(base)+len(set))
	for _, entry := range base {
		k, _, ok := strings.Cut(entry, "=")
		if ok && omit(k) {
			continue
		}
		env = append(env, entry)
	}
	for _, k := range slices.Sorted(maps.Keys(set)) {
		env = append(env, k+"="+set[k])
	}
	return env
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

// output is what a program wrote.
type output struct {
	stdout, stderr string
}

// shortID matches the short ids that claude prints.
var shortID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

// started returns the short id that claude --bg names, on standard output,
// "backgrounded · ID", or else on standard error, "started a copy as ID.";
// empty when it names none.
func (o output) started() string {
	for _, l := range []struct{ text, after string }{{o.stdout, "backgrounded · "}, {o.stderr, "started a copy as "}} {
		for line := range strings.Lines(l.text) {
			_, rest, ok := strings.Cut(line, l.after)
			if !ok {
				continue
			}
			if f := strings.Fields(rest); len(f) > 0 {
				if id := strings.TrimRight(f[0], ".,;:"); shortID.MatchString(id) {
					return id
				}
			}
		}
	}
	return ""
}

// run runs program with args, as runOutput does, ignoring its output.
func run(ctx context.Context, label, program string, args ...string) error {
	_, err := runOutput(ctx, label, program, args...)
	return err
}

// runOutput runs program with args, never through a shell, until ctx is
// done, and returns what it wrote. The error of a failure says what it was,
// label, and what the program wrote to its standard error.
func runOutput(ctx context.Context, label, program string, args ...string) (output, error) {
	return runCmd(ctx, label, program, nil, args...)
}

// runCmd is runOutput with an explicit process environment when env isn't nil.
func runCmd(ctx context.Context, label, program string, env []string, args ...string) (output, error) {
	cmd := exec.CommandContext(ctx, program, args...)
	if env != nil {
		cmd.Env = env
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.WaitDelay = waitDelay
	err := cmd.Run()
	out := output{stdout.String(), stderr.String()}
	if err == nil || errors.Is(err, exec.ErrWaitDelay) {
		// The program succeeded; what held its output is not ours.
		return out, nil
	}
	if ctx.Err() != nil {
		return out, fmt.Errorf("harness: %s: %w", label, ctx.Err())
	}
	if msg := strings.TrimSpace(out.stderr); msg != "" {
		return out, fmt.Errorf("harness: %s: %w: %s", label, err, msg)
	}
	return out, fmt.Errorf("harness: %s: %w", label, err)
}
