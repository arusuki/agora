# 0105 Joining rooms from Claude Code and Codex

Goal: implement the rest of 0101's `agora room join`: `--deliver
claude-code`, `codex`, and `auto`, `--session`, and `--resume`, with the
deliverers of 0103, so that a Claude Code session that runs join in the
background, or a Codex thread whose join runs beside it, takes up what its
member is sent without anyone typing.

Paths: `internal/cli/`, `README.md`, `tasks/0105-room-delivery.md`.

Acceptance:
- `--deliver claude-code` delivers through `harness.ClaudeInbox`: without
  `--session`, to `CLAUDE_CODE_MESSAGING_SOCKET` with
  `CLAUDE_CODE_MESSAGING_TOKEN`; with `--session ID`, to the socket that
  `harness.FindClaudeSocket` finds in `CLAUDE_CONFIG_DIR`, else
  `~/.claude`, without a token. A session that isn't running keeps its
  messages unread and join tries again, as cli.md says; with `--resume`, it
  runs `harness.ClaudeResume` instead. On Windows, and for a named pipe,
  join says that Claude Code can't be reached and suggests `--deliver
  print`.
- `--deliver codex` delivers through `harness.CodexQueue` to `--session`,
  else `CODEX_THREAD_ID`, with `--resume` when join has it.
- `auto` chooses as cli.md says; the flags that don't go together are
  refused as cli.md says, before joining.
- Every variable and the home directory come from the command line's
  `Env`, never from the process, so that tests never reach a real session.
  Tests deliver into a Unix socket of their own and run fake programs as
  0103's tests do.
- The README says how a Claude Code session and a Codex thread join a
  room.
- Every new behavior has a test that fails on 0102's commit; tests are
  self-contained, as before.

Changed tests: `internal/cli/rooms_test.go`'s `TestRoomJoinCommand`,
whose expectations that `claude-code` and `codex` come with a later version,
and that `auto` delivers with `print` because of it, this task replaces by
what they now do; nothing else in it changes.

Settled in implementing, where 0101 and cli.md left it open:
- the programs that join runs, `claude` and `codex`, are `Env.ClaudeProgram`
  and `Env.CodexProgram`, empty for those names on the `PATH`, which
  `cmd/agora` leaves; the operating system is `Env.GOOS`, which tests set to
  `windows`. Nothing in `internal/cli` reads the process's variables, home,
  or configuration directory: the tests point the process's own
  `CLAUDE_CODE_*`, `CLAUDE_CONFIG_DIR`, and `CODEX_THREAD_ID` at a socket
  that fails the test if it gets anything;
- `--deliver claude-code` without `--session` delivers to
  `CLAUDE_CODE_MESSAGING_SOCKET` with its token, and fails at once without
  the socket, also with `--resume`. With `--session`, the socket is looked
  up in the session files for each delivery, so that a session that
  restarted or was resumed is found at its new socket, and the session's own
  socket and token are left alone;
- the session files are in `CLAUDE_CONFIG_DIR` if it is an absolute path,
  else `~/.claude` if the home directory is, as model detection finds them;
  a join that needs them, with `--session` or `--resume`, and has neither,
  fails at once;
- `--resume` runs `claude --bg --resume ID ENVELOPE` only for a session that
  isn't running: without `--session`, once the session's own socket can't be
  reached, join looks for the session `CLAUDE_CODE_SESSION_ID` in the
  session files before it runs claude, since a session resumed in the
  background listens at a socket of its own, and resuming it again for
  each delivery would start copies of it. A claude that exits with a status
  other than 0 is a failed delivery, tried again after the pause, not a
  session that isn't running; a named pipe, found in the session files or
  in `CLAUDE_CODE_MESSAGING_SOCKET`, stops join with status 1, also with
  `--resume`, saying that Claude Code can't be reached and suggesting
  `--deliver print`, without running claude;
- on Windows, `--deliver claude-code` fails at once, with `--session` and
  `--resume` too, saying that the inbox is a named pipe and suggesting
  `--deliver print`; `codex` and `print` work there as elsewhere;
- `auto` chooses `claude-code` when the socket is set, it isn't Windows, and
  `--session` is absent or `CLAUDE_CODE_SESSION_ID`; then the session that
  runs join is delivered to at its own socket and token, as without
  `--session`. Else it chooses `codex` when the identity, as it resolves,
  is a codex one and `--session` or `CODEX_THREAD_ID` names a thread, else
  `print`, whose standard-error line says why: `not claude-code: ...; not
  codex: ...`. `--session` and `--resume` go unused with `print`, and
  `--resume` goes to `codex queue` when `auto` chooses codex;
- `--deliver codex` fails at once without `--session` or `CODEX_THREAD_ID`.

Changed `TestRoomJoinCommand`, as the task allows: its first join, a Codex
thread's identity with `CODEX_THREAD_ID` set, now passes `--deliver print`,
since `auto` would deliver to that thread through `codex queue`; it expects
the standard-error line `delivering with print` in place of the one that
said that Claude Code and Codex came with a later version; and its two
refusals that said so become that `--deliver claude-code` without a socket
fails, as does `--deliver codex` without a thread (with `CODEX_THREAD_ID`
removed for that one command). Nothing else in it changes.

Tests, in `internal/cli/deliver_test.go`, whose test binary doubles as the
fake `claude` and `codex`, as 0103's do: `TestJoinIntoOwnInbox` (the exact
bytes that a Unix socket gets, the auth line and the user line, with `auto`
choosing claude-code), `TestJoinIntoSessionByID` (the socket found in a
session file, no auth line, a session that isn't running keeping the
messages unread until its file names a socket, and a restarted one found at
its new socket), `TestJoinResumesSession` and `TestJoinQueuesToCodex` (the
arguments of the fake programs), `TestJoinCodexFails`,
`TestJoinStopsAtNamedPipe`, `TestJoinClaudeCodeOnWindows`,
`TestDeliveryChoice` (each mode's target, `auto`'s choices and reasons, and
the combinations that are refused), `TestClaudeCodeFallbacks`, and
`TestCodexQueueArguments`.
