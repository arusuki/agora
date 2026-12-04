# 0103 Delivery into harnesses

Goal: add `internal/harness`, which delivers a text, a room's envelope as
0101 specifies it, into an agent's harness: a running Claude Code session's
inbox socket, a Codex thread through `codex queue`, or standard output.
The command line, in 0105, picks a deliverer and hands it each envelope;
this package knows nothing of rooms, the server, or the configuration
(0100's gate).

Paths: `internal/harness/`, `tasks/0103-harness.md`.

Acceptance:
- A `Deliverer` interface, `Deliver(ctx context.Context, text string)
  error`, and these deliverers:
  - **Claude Code inbox** (socket path, optional token): dials the Unix
    socket only when called, with a short dial timeout, writes
    `{"type":"auth","token":T}\n` when there is a token, then
    `{"type":"user","message":{"role":"user","content":TEXT}}\n`, JSON
    encoded so that any text, newlines and quotes included, stays one line,
    then closes the connection. A socket that can't be dialed, such as a
    session that stopped, gives an error that `errors.Is` reports as
    `ErrNotRunning`, so that the caller keeps the messages unread and tries
    again. A path of a Windows named pipe (`\\.\pipe\...`) gives an error
    saying Claude Code's inbox can't be reached on Windows yet, which
    `errors.Is` reports as `ErrNamedPipe`.
  - **Finding a Claude Code session's socket** by session id, in a Claude
    Code configuration directory given by the caller (`~/.claude`, or
    `CLAUDE_CONFIG_DIR`): reads `sessions/*.json`, whose objects have
    `sessionId` and `messagingSocketPath` among other fields, and returns
    the socket of the entry with that id, the most recently modified one
    when several have it; `ErrNotRunning` when none has it or it names no
    socket; unreadable or malformed files are skipped.
  - **Claude Code resume** (program, default `claude`, session id): runs
    `claude --bg --resume ID TEXT` and reports a failure with the program's
    standard error.
  - **Codex queue** (program, default `codex`, thread, resume): runs
    `codex queue --thread THREAD --message TEXT`, adding `--resume` when
    asked, and reports a failure with the program's standard error.
  - **Print** (a writer): writes the text and a newline.
- Programs are run with arguments, never through a shell, and honour the
  context's cancellation. A text that starts with `-` is refused, as the
  program would read it as an option. A program that exited with status 0
  isn't waited for beyond 2 seconds for processes that it started and that
  still hold its standard error, as `claude --bg` may leave.
- Tests are self-contained: the inbox tests listen on their own Unix socket
  in a short directory (socket paths are limited to about 104 bytes on
  macOS) and check the bytes received; program tests run the test binary
  itself as the fake `claude` or `codex`, so that they run on Linux, macOS,
  and Windows alike, without `t.Skip`. No test reads the process's real
  `CLAUDE_CODE_*` or `CODEX_*` variables or dials a real session's socket.
- Every new behavior has a test that fails on 0100's commit; `make verify`
  passes.

Changed tests: none.

Follow-ups: 0105 wires these into `agora room join --deliver`.
