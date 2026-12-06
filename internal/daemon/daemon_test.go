package daemon

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// syncBuffer is a log that the daemon writes while a test reads it.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// eventually fails the test unless f holds within 10 seconds.
func eventually(t *testing.T, what string, f func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !f() {
		if time.Now().After(deadline) {
			t.Fatalf("never %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// now is the time of the tests' daemons.
func now() time.Time { return time.Date(2026, 12, 6, 10, 0, 0, 0, time.FixedZone("", 3600)) }

// idle runs a join until it is stopped.
func idle(ctx context.Context, _ Handed, _ *Progress) error {
	<-ctx.Done()
	return nil
}

// serving runs d until the test ends, and returns what stops it, which
// waits for it to stop.
func serving(t *testing.T, d *Daemon) func() {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- d.Serve(ctx) }()
	stop := func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("serve: %v", err)
			}
		case <-time.After(15 * time.Second):
			t.Fatal("the daemon didn't stop")
		}
	}
	var once sync.Once
	t.Cleanup(func() { once.Do(stop) })
	return func() { once.Do(stop) }
}

// rawAnswer sends a request's line, and returns the answer's line, or the
// error that reading it gave.
func rawAnswer(t *testing.T, sock, line string) (string, error) {
	t.Helper()
	conn, err := net.Dial("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(10 * time.Second))
	if _, err := io.WriteString(conn, line); err != nil {
		return "", err
	}
	return bufio.NewReader(conn).ReadString('\n')
}

// The daemon makes its directory, accessible only to its owner, and its
// socket; a second daemon fails while the first answers, and replaces the
// socket of one that is gone. Stopping removes the socket.
func TestOpenDaemon(t *testing.T) {
	dir := filepath.Join(shortDir(t), "d")
	var log syncBuffer
	open := func() (*Daemon, error) {
		return Open(Options{Dir: dir, Version: "v-test", Run: idle, Log: &log, Now: now})
	}
	d, err := open()
	if err != nil {
		t.Fatal(err)
	}
	if d.Socket() != filepath.Join(dir, SocketName) || d.File() != filepath.Join(dir, FileName) || d.Joins() != 0 {
		t.Errorf("socket %s, file %s, %d joins", d.Socket(), d.File(), d.Joins())
	}
	if runtime.GOOS != "windows" {
		if fi, err := os.Stat(dir); err != nil || fi.Mode().Perm() != 0o700 {
			t.Errorf("the directory's mode = %v, %v", fi.Mode(), err)
		}
		if fi, err := os.Stat(d.Socket()); err != nil || fi.Mode().Perm() != 0o600 || fi.Mode().Type() != os.ModeSocket {
			t.Errorf("the socket's mode = %v, %v", fi.Mode(), err)
		}
	}
	stop := serving(t, d)
	if v, err := Hello(t.Context(), d.Socket()); err != nil || v != "v-test" {
		t.Errorf("hello = %q, %v", v, err)
	}
	if _, err := open(); err == nil || !strings.Contains(err.Error(), "a daemon, of agora v-test, already answers at "+d.Socket()) {
		t.Errorf("a second daemon: %v", err)
	}
	stop()
	if _, err := os.Stat(d.Socket()); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the socket after the daemon stopped: %v", err)
	}
	if !strings.Contains(log.String(), "agora: stopped: the joins stay in "+d.File()) {
		t.Errorf("log = %q", log.String())
	}

	// A socket at which nothing answers, as a daemon that was killed leaves.
	l, err := net.Listen("unix", d.Socket())
	if err != nil {
		t.Fatal(err)
	}
	l.(*net.UnixListener).SetUnlinkOnClose(false)
	l.Close()
	if _, err := os.Stat(d.Socket()); err != nil {
		t.Fatalf("the stale socket: %v", err)
	}
	d, err = open()
	if err != nil {
		t.Fatalf("replacing a stale socket: %v", err)
	}
	serving(t, d)
	if _, err := Hello(t.Context(), d.Socket()); err != nil {
		t.Errorf("hello: %v", err)
	}
}

// Something else that listens at the socket, and a file in its way, stop
// the daemon; so does a file that it can't read, which it names, without
// leaving its socket behind.
func TestOpenRefusals(t *testing.T) {
	dir := shortDir(t)
	var log syncBuffer
	open := func() error {
		d, err := Open(Options{Dir: dir, Run: idle, Log: &log})
		if err == nil {
			d.Close()
		}
		return err
	}
	sock := SocketIn(dir)
	answering(t, sock, func(string) []byte { return []byte("hello\n") })
	if err := open(); err == nil || !strings.Contains(err.Error(), "doesn't answer as agora's daemon") {
		t.Errorf("another program's socket: %v", err)
	}

	dir = shortDir(t)
	sock = SocketIn(dir)
	if runtime.GOOS != "windows" {
		if err := os.WriteFile(sock, []byte("mine"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := open(); err == nil || !strings.Contains(err.Error(), "isn't one") {
			t.Errorf("a file in the way: %v", err)
		}
		if b, _ := os.ReadFile(sock); string(b) != "mine" {
			t.Errorf("the file in the way holds %q", b)
		}
		os.Remove(sock)
	}

	if err := os.WriteFile(FileIn(dir), []byte(`{"daemon": 2, "joins": []}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := open(); err == nil || !strings.Contains(err.Error(), FileIn(dir)) || !strings.Contains(err.Error(), "version 2") {
		t.Errorf("a later version's file: %v", err)
	}
	if _, err := os.Stat(sock); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the socket after a file that was refused: %v", err)
	}

	long := filepath.Join(dir, strings.Repeat("d", 110))
	if _, err := Open(Options{Dir: long, Run: idle, Log: &log}); err == nil || !strings.Contains(err.Error(), "AGORA_DAEMON_DIR") {
		t.Errorf("a socket's path too long: %v", err)
	}
}

// A request longer than 1 MiB, or not complete within the timeout, is
// closed without an answer; a refused request is answered with the
// daemon's version and why.
func TestRequestLimits(t *testing.T) {
	var log syncBuffer
	start := func(timeout time.Duration) string {
		d, err := Open(Options{Dir: shortDir(t), Version: "v-test", Run: idle, Log: &log, Now: now})
		if err != nil {
			t.Fatal(err)
		}
		d.timeout = timeout
		serving(t, d)
		return d.Socket()
	}
	sock, hurried := start(Timeout), start(300*time.Millisecond)

	pad := `{"daemon":1,"op":"hello","pad":"` + strings.Repeat("x", MaxRequest) + `"}` + "\n"
	if a, err := rawAnswer(t, sock, pad); err == nil || a != "" {
		t.Errorf("a request of more than 1 MiB was answered %q", a)
	}
	begun := time.Now()
	if a, err := rawAnswer(t, hurried, `{"daemon":1,"op":"hello"}`); err == nil || a != "" || time.Since(begun) > 5*time.Second {
		t.Errorf("a request without its newline was answered %q, %v, after %s", a, err, time.Since(begun))
	}
	// One of exactly 1 MiB is read whole, and refused for its key.
	exact := `{"daemon":1,"op":"hello","pad":"`
	exact += strings.Repeat("x", MaxRequest-len(exact)-2) + `"}`
	a, err := rawAnswer(t, sock, exact+"\n")
	if err != nil {
		t.Fatal(err)
	}
	var ans map[string]any
	if err := json.Unmarshal([]byte(a), &ans); err != nil || ans["daemon"] != 1.0 || ans["agora"] != "v-test" ||
		ans["error"] != `agora v-test's daemon doesn't take this request: unknown key "pad"` || len(ans) != 3 {
		t.Errorf("answer = %s, %v", a, err)
	}
	if a, err := rawAnswer(t, sock, `{"daemon":1,"op":"status"}`+"\n"); err != nil || a != `{"daemon":1,"agora":"v-test","joins":[]}`+"\n" {
		t.Errorf("status = %q, %v", a, err)
	}
	if a, err := rawAnswer(t, sock, `{"daemon":1,"op":"hello"}`+"\n"); err != nil || a != `{"daemon":1,"agora":"v-test"}`+"\n" {
		t.Errorf("hello = %q, %v", a, err)
	}
	if !strings.Contains(log.String(), `agora: refused a request: unknown key "pad"`) {
		t.Errorf("log = %q", log.String())
	}
}

// scripted runs joins as a test says: it tells of each join that starts,
// by its thread, and of each that the daemon stops; a join stops for good
// with the error sent to its thread's channel.
type scripted struct {
	mu       sync.Mutex
	events   []string
	over     map[string]chan error
	progress map[string]*Progress
}

func newScripted() *scripted {
	return &scripted{over: map[string]chan error{}, progress: map[string]*Progress{}}
}

func (s *scripted) run(ctx context.Context, h Handed, p *Progress) error {
	s.mu.Lock()
	thread := h.Deliver.Thread
	s.events = append(s.events, "start "+thread)
	over := make(chan error, 1)
	s.over[thread], s.progress[thread] = over, p
	s.mu.Unlock()
	fmt.Fprintf(p, "agora: delivering to %s\n", thread)
	select {
	case <-ctx.Done():
		s.mu.Lock()
		s.events = append(s.events, "stop "+thread)
		s.mu.Unlock()
		return nil
	case err := <-over:
		return err
	}
}

// seen returns whether the events are want, those of each group in any
// order, as joins that start or stop at once tell of themselves.
func (s *scripted) seen(want ...[]string) func() bool {
	return func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		i := 0
		for _, group := range want {
			if i+len(group) > len(s.events) {
				return false
			}
			got := slices.Clone(s.events[i : i+len(group)])
			slices.Sort(got)
			if !slices.Equal(got, slices.Sorted(slices.Values(group))) {
				return false
			}
			i += len(group)
		}
		return i == len(s.events)
	}
}

// in returns the groups of events, one each.
func in(events ...string) [][]string {
	out := make([][]string, len(events))
	for i, e := range events {
		out[i] = []string{e}
	}
	return out
}

func (s *scripted) of(thread string) (*Progress, chan error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.progress[thread], s.over[thread]
}

// joinOf returns the codex join of member delivering to thread.
func joinOf(member, thread string) Handed {
	h := codexJoin()
	h.Member, h.Deliver.Thread = member, thread
	return h
}

// The daemon runs the joins of its file again, keeps each that it is handed
// in its file before it answers, replaces one of the same member, records
// what each says of itself, and removes one that stops for good; stopped,
// it keeps them.
func TestDaemonJoins(t *testing.T) {
	dir := shortDir(t)
	a := joinOf("codex/a", "thread-a")
	if err := Save(FileIn(dir), []Kept{{Since: "2026-12-05T09:00:00Z", Join: a}}); err != nil {
		t.Fatal(err)
	}
	s := newScripted()
	var log syncBuffer
	d, err := Open(Options{Dir: dir, Version: "v-test", Run: s.run, Log: &log, Now: now})
	if err != nil {
		t.Fatal(err)
	}
	if d.Joins() != 1 {
		t.Errorf("joins = %d", d.Joins())
	}
	stop := serving(t, d)
	sock, ctx := d.Socket(), t.Context()
	eventually(t, "ran the file's join again", s.seen(in("start thread-a")...))

	b := joinOf("codex/b", "thread-b1")
	j, err := Hand(ctx, sock, b)
	if err != nil {
		t.Fatal(err)
	}
	want := Join{Server: b.Server, Room: "dev", Member: "codex/b", Carrier: "codex/019a2b3c@laptop", Deliver: "codex", Session: "thread-b1",
		Resume: true, Since: "2026-12-06T10:00:00+01:00"}
	if j != want {
		t.Errorf("join = %+v, want %+v", j, want)
	}
	if kept, err := Load(d.File()); err != nil || len(kept) != 2 || kept[0].Join != a || kept[1].Join != b || kept[1].Since != want.Since {
		t.Errorf("the file once the join was answered: %+v, %v", kept, err)
	}
	eventually(t, "started the join", s.seen(in("start thread-a", "start thread-b1")...))

	// The same member, room, and server: the join is replaced, stopping
	// before the new one starts, and goes last.
	b2 := joinOf("codex/b", "thread-b2")
	c := joinOf("codex/c", "thread-c")
	if _, err := Hand(ctx, sock, c); err != nil {
		t.Fatal(err)
	}
	eventually(t, "started the third join", s.seen(in("start thread-a", "start thread-b1", "start thread-c")...))
	if _, err := Hand(ctx, sock, b2); err != nil {
		t.Fatal(err)
	}
	ran := in("start thread-a", "start thread-b1", "start thread-c", "stop thread-b1", "start thread-b2")
	eventually(t, "replaced the join", s.seen(ran...))
	status, err := Status(ctx, sock)
	if err != nil || len(status) != 3 || status[0].Member != "codex/a" || status[0].Since != "2026-12-05T09:00:00Z" ||
		status[1].Member != "codex/c" || status[2].Session != "thread-b2" {
		t.Errorf("status = %+v, %v", status, err)
	}
	if kept, err := Load(d.File()); err != nil || len(kept) != 3 || kept[2].Join != b2 {
		t.Errorf("the file: %+v, %v", kept, err)
	}
	// The same member of another room is another join.
	other := joinOf("codex/b", "thread-b3")
	other.Room = "ops"
	if _, err := Hand(ctx, sock, other); err != nil {
		t.Fatal(err)
	}
	ran = append(ran, []string{"start thread-b3"})
	eventually(t, "started the other room's", s.seen(ran...))

	// What a join says of itself.
	p, _ := s.of("thread-b2")
	p.Delivered(42)
	p.Failed(errors.New("delivering #43 failed: codex queue: exit status 3"))
	status, _ = Status(ctx, sock)
	if j := status[2]; j.Delivered != "2026-12-06T10:00:00+01:00" || j.Upto != 42 || j.Error != "delivering #43 failed: codex queue: exit status 3" || j.Failed != "2026-12-06T10:00:00+01:00" {
		t.Errorf("status = %+v", j)
	}
	p.OK()
	status, _ = Status(ctx, sock)
	if j := status[2]; j.Upto != 42 || j.Error != "" || j.Failed != "" {
		t.Errorf("status after a round that succeeded = %+v", j)
	}
	for _, line := range []string{
		"agora: running again the join of codex/a in room dev on http://127.0.0.1:7777, handed 2026-12-05T09:00:00Z\n",
		"agora: started the join of codex/b in room dev on http://127.0.0.1:7777: delivering with codex to thread-b1, as codex/019a2b3c-0000@laptop, resuming it where it isn't running\n",
		"agora: replaced the join of codex/b in room dev on http://127.0.0.1:7777: delivering with codex to thread-b2",
		"agora: room dev, codex/b: delivering to thread-b2\n",
		"agora: room ops, codex/b: delivering to thread-b3\n",
	} {
		if !strings.Contains(log.String(), line) {
			t.Errorf("log lacks %q: %q", line, log.String())
		}
	}

	// A join that stops for good is removed, from the file too.
	_, over := s.of("thread-c")
	over <- errors.New("stopped delivering to codex/c in room dev: another session took it")
	eventually(t, "removed the join", func() bool {
		status, _ := Status(ctx, sock)
		return len(status) == 3
	})
	if kept, err := Load(d.File()); err != nil || len(kept) != 3 || kept[0].Join != a || kept[1].Join != b2 || kept[2].Join != other {
		t.Errorf("the file: %+v, %v", kept, err)
	}
	if !strings.Contains(log.String(), "agora: stopped the join of codex/c in room dev on http://127.0.0.1:7777 for good, and removed it from "+d.File()+
		": stopped delivering to codex/c in room dev: another session took it\n") {
		t.Errorf("log = %q", log.String())
	}

	// A join that can't be kept in the file, as when a directory is in its
	// way, changes nothing.
	file := d.File()
	if err := os.Rename(file, file+".away"); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(file, "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	var r *RefusedError
	if _, err := Hand(ctx, sock, joinOf("codex/d", "thread-d")); !errors.As(err, &r) || !strings.Contains(err.Error(), "couldn't keep the join") {
		t.Errorf("a join that can't be kept: %v", err)
	}
	if err := os.RemoveAll(file); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(file+".away", file); err != nil {
		t.Fatal(err)
	}
	if status, _ := Status(ctx, sock); len(status) != 3 {
		t.Errorf("status = %+v", status)
	}
	if !s.seen(ran...)() {
		t.Errorf("a join that couldn't be kept ran: %q", s.events)
	}

	// Stopped, the daemon stops its joins and keeps them in its file.
	stop()
	if !s.seen(append(ran, []string{"stop thread-a", "stop thread-b2", "stop thread-b3"})...)() {
		t.Errorf("events = %q", s.events)
	}
	if kept, err := Load(file); err != nil || len(kept) != 3 {
		t.Errorf("the file once the daemon stopped: %+v, %v", kept, err)
	}
	if !strings.Contains(log.String(), "agora: stopped the join of codex/b in room ops on http://127.0.0.1:7777, as the daemon stops: it runs again once the daemon is started again\n") {
		t.Errorf("log = %q", log.String())
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("the directory holds %d files once the daemon stopped", len(entries))
	}

	// Started again, it runs them again.
	s = newScripted()
	d, err = Open(Options{Dir: dir, Version: "v-test", Run: s.run, Log: &log, Now: now})
	if err != nil {
		t.Fatal(err)
	}
	serving(t, d)
	eventually(t, "ran the joins again", s.seen([]string{"start thread-a", "start thread-b2", "start thread-b3"}))
}
