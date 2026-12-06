// Package harness delivers a text into an agent's harness: the inbox socket
// of a running Claude Code session, a Codex thread's queue, an Antigravity
// conversation's language server, or standard output. It also brings back a
// Claude Code session that isn't running, by respawning or resuming it in
// the background, so that its inbox can be delivered to. It knows nothing
// of what the text is: the caller, which hands it each one, picks the
// deliverer, and passes in everything the deliverer needs, so that nothing
// here reads the process's environment but to hand it on to the programs
// that it runs.
package harness

import (
	"context"
	"errors"
	"io"
)

// Deliverer delivers a text into a harness. A nil error means the harness
// took it, which for the inbox and Codex's queue means accepted, not read.
type Deliverer interface {
	Deliver(ctx context.Context, text string) error
}

// ErrNotRunning is what errors wrap when the session that a text is for
// isn't there: its socket can't be dialed, or no session file names it. The
// text can be sent again once the session runs.
var ErrNotRunning = errors.New("harness: session not running")

var (
	_ Deliverer = ClaudeInbox{}
	_ Deliverer = CodexQueue{}
	_ Deliverer = AntigravitySend{}
	_ Deliverer = Print{}
)

// Print writes each text and a newline to W, in one write, so that texts
// delivered at once don't interleave.
type Print struct {
	W io.Writer
}

// Deliver writes text and a newline.
func (p Print) Deliver(_ context.Context, text string) error {
	_, err := io.WriteString(p.W, text+"\n")
	return err
}
