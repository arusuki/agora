package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/zlcwwhq/agora/internal/client"
	"github.com/zlcwwhq/agora/internal/harness"
	"github.com/zlcwwhq/agora/internal/post"
	"github.com/zlcwwhq/agora/internal/room"
)

// joinWindow is how long join waits, once an answer has messages, for those
// that arrive meanwhile, which it delivers with them.
const joinWindow = 2 * time.Second

// joinPause returns how long join pauses after failures that failed in a
// row: a second, doubling up to a minute.
func joinPause(failures int) time.Duration {
	return min(time.Second<<min(failures-1, 6), time.Minute)
}

// delivery is how join delivers: the deliverer, the mode that it is, and,
// when auto chose it, why.
type delivery struct {
	harness.Deliverer
	mode, why string
}

// delivery chooses how join delivers, as --deliver says, printing to stdout.
// It fails if the mode can't deliver at all. This is where the modes that
// deliver into harnesses, and auto's choice of them, come in.
func (c *ctx) delivery(stdout io.Writer) (delivery, error) {
	switch c.o.deliver {
	case "print":
		if c.o.set["session"] || c.o.set["resume"] {
			return delivery{}, usagef("--session and --resume aren't for --deliver print, which delivers to standard output")
		}
		return delivery{Deliverer: harness.Print{W: stdout}, mode: "print"}, nil
	case "auto":
		return delivery{Deliverer: harness.Print{W: stdout}, mode: "print",
			why: "delivery into Claude Code and Codex comes with a later version of agora"}, nil
	case "claude-code", "codex":
		return delivery{}, fmt.Errorf("--deliver %s comes with a later version of agora: --deliver print writes the messages to standard output", c.o.deliver)
	}
	return delivery{}, usagef("invalid --deliver %q: want auto, print, claude-code, or codex", c.o.deliver)
}

// stdinIsTerminal reports whether standard input is a terminal.
func (c *ctx) stdinIsTerminal() bool {
	if c.env.StdinIsTerminal != nil {
		return c.env.StdinIsTerminal()
	}
	f, ok := c.env.Stdin.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

// roomJoin is agora room join: it joins, then delivers the member's unread
// messages until it is stopped.
func (c *ctx) roomJoin(roomID string) error {
	if c.o.set["name"] {
		if err := post.CheckName("x", c.o.name); err != nil {
			return usagef("invalid --name %q: want 1 to 32 lowercase letters, digits and '-', starting with a letter, such as reviewer", c.o.name)
		}
	}
	// join writes as it goes, also with --json.
	stdout := c.env.Stdout
	d, err := c.delivery(stdout)
	if err != nil {
		return err
	}
	cl, err := c.serverClient(true)
	if err != nil {
		return err
	}
	ctx := c.env.Context
	if ctx == nil {
		var stop context.CancelFunc
		ctx, stop = signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	log := &stopWriter{w: c.env.Stderr}
	defer log.stop()

	m, err := cl.Join(ctx, roomID, post.JoinRequest{Name: c.o.name})
	if err != nil {
		return err
	}
	if c.o.json {
		if err := writeJSONLine(stdout, m); err != nil {
			return err
		}
	}
	fmt.Fprintf(log, "agora: joined room %s as %s, carried by %s\n", roomID, m.Member, m.Carrier)
	if d.why != "" {
		fmt.Fprintf(log, "agora: delivering with %s: %s\n", d.mode, d.why)
	} else {
		fmt.Fprintf(log, "agora: delivering with %s\n", d.mode)
	}
	j := &joiner{cl: cl, room: roomID, member: m.Member, all: c.o.all, deliver: d, text: room.Envelope, log: log, window: joinWindow, pause: joinPause}
	if c.o.json {
		if d.mode == "print" {
			// print writes the <unread> instead of the envelope.
			j.text = jsonLine
		} else {
			j.delivered = func(u post.RoomUnread) error { return writeJSONLine(stdout, u) }
		}
	}
	if d.mode == "print" && c.stdinIsTerminal() {
		sayer := *cl
		go sayLines(ctx, &sayer, roomID, c.env.Stdin, log)
	}
	err = j.run(ctx)
	// join says itself that the member was taken.
	cl.Displaced = ""
	return err
}

// jsonLine returns v as JSON on one line, without its newline.
func jsonLine(v post.RoomUnread) string {
	data, _ := json.Marshal(v)
	return string(data)
}

// writeJSONLine writes v as JSON on one line.
func writeJSONLine(w io.Writer, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s\n", data)
	return err
}

// sayLines says in a room each line of in but empty ones, as agora room say
// would, until in ends or ctx is done.
func sayLines(ctx context.Context, cl *client.Client, roomID string, in io.Reader, log io.Writer) {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		if ctx.Err() != nil {
			return
		}
		m, err := cl.Say(ctx, roomID, post.NewMessage{Body: line})
		if err != nil {
			fmt.Fprintf(log, "agora: saying a line in room %s: %v\n", roomID, err)
			continue
		}
		fmt.Fprintf(log, "agora: said #%d\n", m.ID)
	}
}

// joiner delivers a member's unread messages, as agora room join does once
// it joined.
type joiner struct {
	cl     *client.Client
	room   string
	member string
	all    bool
	// deliver delivers the text of each answer that has messages, which
	// text makes; delivered, if set, is told of each once it is delivered,
	// before it is marked.
	deliver   harness.Deliverer
	text      func(post.RoomUnread) string
	delivered func(post.RoomUnread) error
	// log is where it says what it does, and what fails.
	log io.Writer
	// window is how long it waits, once an answer has messages, for those
	// that arrive meanwhile; pause how long it pauses after failures in a
	// row.
	window time.Duration
	pause  func(failures int) time.Duration
}

// errNothing is a round that found nothing to deliver.
var errNothing = errors.New("nothing to deliver")

// run delivers until ctx is done, which returns nil, or until the identity
// no longer carries the member, which returns why. Other failures are said,
// and tried again after a pause.
func (j *joiner) run(ctx context.Context) error {
	failures := 0
	for {
		err := j.round(ctx)
		switch {
		case ctx.Err() != nil:
			return nil
		case err == nil || errors.Is(err, errNothing):
			failures = 0
			continue
		case lost(err):
			return fmt.Errorf("stopped delivering to %s in room %s: %w", j.member, j.room, err)
		}
		failures++
		pause := j.pause(failures)
		fmt.Fprintf(j.log, "agora: %v; trying again in %s\n", err, pause)
		if !sleep(ctx, pause) {
			return nil
		}
	}
}

// lost reports whether err says that the identity no longer carries the
// member: it left, another identity took it, or another carries it.
func lost(err error) bool {
	switch post.KindOf(err) {
	case post.NotFound, post.Conflict, post.Forbidden:
		return true
	}
	return false
}

// round waits for the member's unread messages, then, window later, asks for
// them again, delivers them all at once, and marks them delivered.
func (j *joiner) round(ctx context.Context) error {
	req := post.RoomUnreadRequest{All: j.all, Wait: int64(post.MaxWait / time.Second)}
	first, err := j.cl.RoomUnread(ctx, j.room, req)
	if err != nil {
		return err
	}
	if len(first.Messages) == 0 {
		return errNothing
	}
	if !sleep(ctx, j.window) {
		return ctx.Err()
	}
	req.Wait = 0
	then, err := j.cl.RoomUnread(ctx, j.room, req)
	if err != nil {
		return err
	}
	u := room.Merge(first, then)
	if err := j.deliver.Deliver(ctx, j.text(u)); err != nil {
		return fmt.Errorf("delivering %s failed: %w", room.Span(u), err)
	}
	if j.delivered != nil {
		if err := j.delivered(u); err != nil {
			return err
		}
	}
	fmt.Fprintf(j.log, "agora: delivered %s\n", room.Span(u))
	if _, err := j.cl.Seen(ctx, j.room, u.Upto); err != nil {
		return fmt.Errorf("marking %s delivered: %w", room.Span(u), err)
	}
	return nil
}

// sleep waits for d, and reports whether ctx stayed undone meanwhile.
func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-ctx.Done():
		return false
	}
}

// stopWriter writes to w, one write at a time, until stop, after which it
// drops what it is given, so that what runs on after a command returns
// doesn't write to its output.
type stopWriter struct {
	mu      sync.Mutex
	w       io.Writer
	stopped bool
}

func (s *stopWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return len(p), nil
	}
	return s.w.Write(p)
}

func (s *stopWriter) stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopped = true
}
