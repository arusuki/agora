package harness

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// dialTimeout bounds connecting to a socket, which waits when the
	// session's backlog is full.
	dialTimeout = 5 * time.Second
	// writeTimeout bounds writing, when the context has no deadline.
	writeTimeout = 10 * time.Second
	// pipePrefix starts the path of a Windows named pipe.
	pipePrefix = `\\.\pipe\`
)

// ErrNamedPipe is what errors wrap when a Claude Code session's inbox is a
// Windows named pipe, which this package can't write to yet.
var ErrNamedPipe = errors.New("harness: Claude Code's inbox is a named pipe, which can't be reached on Windows yet")

// dial connects to the Unix socket at path. It is a variable for the tests,
// which make a connection that doesn't take what is written, as sockets
// that are not Windows' do when a large write fills their buffers.
var dial = func(ctx context.Context, path string) (net.Conn, error) {
	return (&net.Dialer{Timeout: dialTimeout}).DialContext(ctx, "unix", path)
}

// ClaudeInbox delivers into the inbox socket of a running Claude Code
// session, as its cross-session messaging takes it: newline-delimited JSON
// on a Unix socket, an optional line to authenticate, then the message.
type ClaudeInbox struct {
	// Socket is the socket's path, such as the session's
	// CLAUDE_CODE_MESSAGING_SOCKET.
	Socket string
	// Token, if not empty, is the session's CLAUDE_CODE_MESSAGING_TOKEN.
	Token string
}

// inboxAuth and inboxUser are the lines that Claude Code's inbox reads.
type inboxAuth struct {
	Type  string `json:"type"`
	Token string `json:"token"`
}

type inboxUser struct {
	Type    string `json:"type"`
	Message struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"message"`
}

// Deliver dials the socket, writes the lines, and closes the connection,
// within ctx and a few seconds. A socket that can't be dialed gives an error
// that wraps ErrNotRunning, so that the text can be sent again later.
func (c ClaudeInbox) Deliver(ctx context.Context, text string) error {
	if c.Socket == "" {
		return errors.New("harness: no inbox socket to deliver to")
	}
	if isNamedPipe(c.Socket) {
		return fmt.Errorf("%w: %s", ErrNamedPipe, c.Socket)
	}
	lines, err := c.lines(text)
	if err != nil {
		return err
	}
	conn, err := dial(ctx, c.Socket)
	if err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("harness: dialing %s: %w", c.Socket, ctx.Err())
		}
		return fmt.Errorf("%w: %w", ErrNotRunning, err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(writeTimeout)); err != nil {
		return err
	}
	// A context that is done makes a write that waits fail at once.
	stop := context.AfterFunc(ctx, func() { _ = conn.SetDeadline(time.Unix(1, 0)) })
	defer stop()
	_, err = conn.Write(lines)
	if cerr := conn.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("harness: writing to %s: %w", c.Socket, ctx.Err())
		}
		return fmt.Errorf("harness: writing to %s: %w", c.Socket, err)
	}
	return nil
}

// lines returns what one delivery writes. The JSON keeps newlines and
// quotes in text escaped, so that each message is one line.
func (c ClaudeInbox) lines(text string) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if c.Token != "" {
		if err := enc.Encode(inboxAuth{Type: "auth", Token: c.Token}); err != nil {
			return nil, err
		}
	}
	u := inboxUser{Type: "user"}
	u.Message.Role, u.Message.Content = "user", text
	if err := enc.Encode(u); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// isNamedPipe reports whether path is a Windows named pipe's, \\.\pipe\NAME.
func isNamedPipe(path string) bool {
	p := strings.ReplaceAll(path, "/", `\`)
	return len(p) >= len(pipePrefix) && strings.EqualFold(p[:len(pipePrefix)], pipePrefix)
}

// ClaudeSession is a Claude Code session as its session file names it.
type ClaudeSession struct {
	// SessionID is the session's id.
	SessionID string `json:"sessionId"`
	// JobID, for a background session, is its short id, which claude prints
	// when it starts or restarts it, and claude respawn takes.
	JobID string `json:"jobId"`
	// Socket is the path of its inbox socket.
	Socket string `json:"messagingSocketPath"`
}

// FindClaudeSocket returns the inbox socket of the Claude Code session with
// id sessionID, as FindClaudeSession finds it.
func FindClaudeSocket(configDir, sessionID string) (string, error) {
	if sessionID == "" {
		return "", errors.New("harness: finding a session's socket needs a session id")
	}
	s, err := FindClaudeSession(configDir, func(s ClaudeSession) bool { return s.SessionID == sessionID })
	if err != nil {
		return "", fmt.Errorf("%w for session %s", err, sessionID)
	}
	return s.Socket, nil
}

// FindClaudeSession returns the Claude Code session for which match reports
// true, as the session files in configDir, Claude Code's configuration
// directory, name it: sessions/*.json, which hold sessionId, jobId, and
// messagingSocketPath among other fields. When several files match, the most
// recently modified one counts. It wraps ErrNotRunning when no file matches
// or the one that counts names no socket. Files that can't be read or aren't
// JSON objects are skipped, as are the directory's other files, such as its
// keys. A file is no proof that the session runs: one of a process that is
// gone may stay, naming a socket that no longer answers.
func FindClaudeSession(configDir string, match func(ClaudeSession) bool) (ClaudeSession, error) {
	if configDir == "" {
		return ClaudeSession{}, errors.New("harness: finding a session needs Claude Code's configuration directory")
	}
	dir := filepath.Join(configDir, "sessions")
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return ClaudeSession{}, fmt.Errorf("%w: no session files in %s", ErrNotRunning, dir)
	}
	if err != nil {
		return ClaudeSession{}, fmt.Errorf("harness: %w", err)
	}
	var found ClaudeSession
	var newest time.Time
	matched := false
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var s ClaudeSession
		if json.Unmarshal(raw, &s) != nil || !match(s) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		// The later name wins a tie, which names are sorted for.
		if !matched || !info.ModTime().Before(newest) {
			found, newest, matched = s, info.ModTime(), true
		}
	}
	if found.Socket == "" {
		return ClaudeSession{}, fmt.Errorf("%w: no socket in %s", ErrNotRunning, dir)
	}
	return found, nil
}
