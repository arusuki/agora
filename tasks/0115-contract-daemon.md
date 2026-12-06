# 0115 The daemon: contract

Goal: let a session whose harness can't keep `agora room join` running
still have a room's messages pushed into it. `agora room join` delivers for
as long as it runs, so whatever starts it has to keep it running: a Codex
thread can't, as its sandbox keeps no process that outlives the command, so
the room skill has had Codex ask the user to run join in a terminal of
their own for each thread; and a Claude Code session's background command
stops with the session, so the join that `--resume` needs, to bring that
session back, has to run outside it too. `agora daemon` runs joins for
them, one daemon per user and machine, which the user starts once, outside
any sandbox; `agora room join --detach` joins, hands the delivering to the
daemon through a local socket, and exits.

Paths: `api/cli.md`, `api/daemon.md`, `tasks/0115-contract-daemon.md`.

Acceptance: the contracts specify
- **the daemon** (cli.md, The daemon): one per daemon directory,
  `AGORA_DAEMON_DIR` if absolute, else agora's state directory, holding the
  socket `daemon.sock` and the file `daemon.json`; only the user reaches
  it, and what reaching it allows, sandboxes included; the user starts it,
  outside any sandbox, and no command does; it runs the `claude` and
  `codex` of its own `PATH`; it never joins; versions refuse what they
  don't fully understand;
- **`agora room join --detach`**: it asks the daemon before it joins, and
  fails at once without one; joins as join does; hands the daemon the join
  (server, room, member, the identity, carrier, and model of its requests,
  `--all`, and where and how to deliver, worked out as without
  `--detach`), which replaces the daemon's join of the same member, room,
  and server; and exits with status 0, printing the `<member>` with
  `--json`. `--deliver print` with `--detach` is incorrect usage, and
  `auto` that would choose `print` fails. The daemon then delivers as join
  would, and stops the join, removing it, where join would stop with
  status 1. With `--detach`, `claude-code` without `--session` delivers
  through the socket of the session that ran join, with its token, and,
  once that socket can't be connected to, to `CLAUDE_CODE_SESSION_ID`
  looked up in the session files, as with `--session`;
- **`agora daemon`**: runs until interrupted, fails if a daemon answers at
  its socket and replaces a socket at which nothing answers, refuses a
  file that it can't read or that a later version wrote, needs no
  identity, board, or server, prints `{"socket", "file", "joins"}` once it
  listens, logs on standard error, and stops with status 0, removing its
  socket and keeping its file;
- **`agora daemon status`**: the daemon's joins, `[<join>, ...]`, without
  tokens;
- **daemon.md**: one JSON request and one JSON answer per connection,
  `"daemon": 1` in each; `hello`, `join`, and `status`; errors; the daemon
  refusing requests with unknown keys or values, and commands ignoring
  unknown keys in answers; the handed join, `<handed>`, with its
  `deliver` for `codex` and `claude-code`; and `daemon.json`, written whole
  and renamed into place, readable only by its owner.

Nothing else changes: not the HTTP API, the schema, or the pages, nor join
without `--detach`.

Settled in writing the contract:
- `--detach` on join rather than a command of its own, so that joining,
  taking a member over, and join's failures and output stay join's, and
  the daemon only takes over its loop; join without `--detach` stays as it
  is, and a Claude Code session may still run it as a background command.
- Both Codex and Claude Code: the daemon's join of a Claude Code session
  outlives the session, which is what `--resume` needs.
- A local socket rather than the server: the daemon runs programs on its
  own machine, so it is the machine's business, and neither the server, its
  API, nor its schema learns of it. The price is that a sandbox has to let
  its commands connect to the socket as well as to the server; see
  Background.
- No command starts the daemon: one that a sandboxed join started would run
  in its sandbox, as Landlock, seccomp filters, and Seatbelt profiles pass
  to the processes that a sandboxed one starts, where `codex queue` and
  `claude` may fail, and it might stop with the command. Starting it once
  per machine replaces a terminal per thread.
- The daemon never joins, so that one started again never takes back a
  member that another session took meanwhile.
- The daemon keeps its joins by server, room, and member, as an identity
  carries at most one member of a room and a member has one carrier: a
  takeover by another identity that also detaches replaces the daemon's
  join of the member rather than run two. The member is in full, not as
  `<member>`'s `member` displays it: a member that joined without `--name`
  is its session, which the display shortens to 8 characters, and Codex's
  thread ids, which begin with the time, share their first 8 characters for
  about a minute, so two threads started within it would take each other's
  joins.
- `claude-code` without `--session`, detached, falls back to the session's
  id in the session files once its own socket can't be connected to, since
  the daemon's join outlives the socket of the session that started it;
  without `--detach`, join keeps to its own socket, as before.
- The token of the session's inbox goes into the daemon's file, readable
  only by its owner, so that a daemon started again can still deliver into
  a session that runs; it is handed only to a process of the same user.
- The daemon refuses requests with keys or values that it doesn't know, so
  that an older daemon never leaves out what a newer join meant, such as a
  delivery mode that it doesn't have; commands ignore unknown keys in
  answers, which only add to what they show.
- `AGORA_DAEMON_DIR` lets tests, and users, put the socket at a short path,
  as a socket's path is limited to 104 bytes on macOS, and run a second
  daemon apart from the first.
- Windows: the socket is a Unix domain socket there too, which Go supports
  on Windows 10 1803 and later; `--deliver claude-code` stays refused on
  Windows, as without `--detach`.
- Antigravity, which PR #2 (0112, 0113) adds to join, has no `mode` here:
  whichever of the two lands second makes `--detach` with `--deliver
  antigravity` incorrect usage, until a contract says what the daemon needs
  of `ANTIGRAVITY_*` to deliver.

Changed tests: none.

## Background: sandboxes and the daemon's socket (2026-12-06, not yet checked)

A sandboxed `agora room join --detach` must connect to the socket in the
daemon directory, `~/.local/state/agora/daemon.sock` by default, outside the
sandbox's writable roots. What follows comes from Codex's documentation and
third-party copies of its sandbox code; Codex isn't installed on this
machine, and none of it is checked:

- Codex's permission profiles allow Unix sockets by path, in
  `[permissions.NAME.network.unix_sockets]` (`"/path" = "allow"`, matching
  sockets below an allowed directory too); with none listed, none is
  allowed, and `dangerously_allow_all_unix_sockets` allows all. On macOS,
  Unix sockets go through Codex's network proxy, which other systems
  refuse.
- Whether `[sandbox_workspace_write] network_access = true`, which
  agora-skill's setup has Codex users set so that agora reaches its server,
  also lets a command connect to a Unix socket, on macOS or on Linux, isn't
  documented; on macOS it does (see below).

To check, on the Mac of 0101's Background (Codex CLI 0.173.0 or later),
with a build of 0116: with `network_access = true` only, and then with a
permission profile that allows the daemon directory, whether `agora room
join ROOM --name ops --detach` from a Codex thread reaches a daemon started
in a terminal; what it says when it can't; and that the daemon's `codex
queue` then reaches the thread as join's did in 0101's Background.

## Background: the daemon and Codex, checked on a Mac (2026-12-06, Codex CLI 0.174.0, macOS 15.7.3 arm64)

With agora `v0.9.1-0.20261206094246-acca811a8d07` (0116), a server and a
daemon of the test's own, `AGORA_DAEMON_DIR` in the test's directory and
outside the thread's working directory `work/`, and a Codex TUI with
`sandbox_mode = "workspace-write"` and `[sandbox_workspace_write]
network_access = true`, without a permission profile:

- From the thread's sandbox, `agora daemon status` reached the daemon's
  socket, a path of 75 bytes outside the sandbox's writable roots, without
  asking for approval, and `agora room join dev --name ops --detach`
  returned 0 within about 30 ms. The directory was `drwx------`, the socket
  `srw-------`; a second `agora daemon` failed with status 1, naming the
  first one's version.
- A mention of `codex/ops` reached the idle thread through the daemon's
  `codex queue` about 8 s after it was said; the thread's reply was
  `codex/ops … via codex/01a24ac1`, with the thread's model, as in 0101's
  Background, and wasn't delivered back.
- A message said while the daemon was stopped was delivered once it was
  started again, which said `1 join to run again`, and the thread started
  a turn about 10 s after the start and replied.
- `--detach --resume` replaced the daemon's join of the member. With the
  TUI closed, the daemon's `codex queue --resume` ran a turn without it,
  and the reply was in the room 12 s after the message. Opening the thread
  with `codex resume` afterwards showed that turn, and Codex said that the
  thread was open in another app.
- `agora room leave --member codex/ops`, by a person, stopped the daemon's
  join for good, and `daemon.json` was left with no joins.
- Ctrl-C on `agora daemon 2>&1 | tee -a FILE` interrupts tee too, so that
  the daemon's last lines, written as it stops, were lost; with
  `| (trap '' INT; exec tee -a FILE)`, they were there, and the daemon and
  tee exited 0. The daemon did as specified either way: its socket was
  removed and its file kept.
- Not checked: a permission profile (`default_permissions`), with or
  without the socket in `[permissions.NAME.network.unix_sockets]`, nor
  Linux.

Follow-ups: 0116 implements it. Then, in agora-skill, the room skill has
Codex join with `--detach`, rather than give the user a command for each
thread, and Claude Code where it wants `--resume`, and the setup skill
starts the daemon and lets Codex's sandbox reach its socket.
