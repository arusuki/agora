# 0116 The daemon

Goal: implement 0115: `agora daemon`, which runs, outside any sandbox, the
joins that `agora room join --detach` hands it through a local socket, so
that a Codex thread, and a Claude Code session that may stop, have a room's
messages pushed into them without a join of their own that keeps running;
and `agora daemon status`.

Paths: `internal/daemon/`, `internal/cli/`, `README.md`,
`tasks/0116-daemon.md`.

Acceptance:
- `internal/daemon`, importing no package of agora's but `internal/post`,
  as 0114's gate holds it: the socket and what is said on it, as
  daemon.md specifies (one request and one answer per connection,
  `"daemon": 1`, `hello`, `join`, `status`, errors, requests with unknown
  keys, ops, or values refused, unknown keys in answers ignored, 1 MiB and
  10 seconds); `daemon.json`, written whole and renamed into place,
  readable and writable only by its owner, refused, naming it, when it
  isn't one that daemon.md describes; and the joins that the daemon runs,
  keyed by server, room, and member, started, replaced, and stopped
  through a function that the command line hands it, which knows how to
  deliver. Its directory and socket are made accessible only to their
  owner where the system has such modes.
- `internal/cli`: `agora daemon` and `agora daemon status`, and
  `agora room join --detach`, as cli.md says: the daemon asked before
  joining; `--deliver print` with `--detach` incorrect usage, and `auto`
  that would choose `print` a failure; the handed join worked out as join
  works out its delivery; status 1, leaving the member joined, when the
  daemon refuses it or can't be reached after joining; the `<member>`
  alone with `--json`. The daemon's joins run join's own loop, with the
  identity, carrier, and model that join's requests carried, and stop,
  removed from the file, where join would stop with status 1. Detached
  `claude-code` without `--session` falls back to `CLAUDE_CODE_SESSION_ID`
  in the session files once its socket can't be connected to.
- Nothing in `internal/cli` reads the process's environment, home, or
  configuration directory, as 0105 settled: the daemon directory comes from
  the command line's `Env`, and the daemon runs `Env.ClaudeProgram` and
  `Env.CodexProgram`. Tests never reach a real daemon, session, or thread.
- The README says how to start the daemon, outside any sandbox, and how a
  Codex thread and a Claude Code session join a room with `--detach`.
- Every new behavior has a test that fails on 0115's commit; tests are
  self-contained, as before: their own server, daemon directory, sockets at
  paths short enough for macOS, and fake programs.
- `make verify` passes.

Settled in implementing, where 0115 left it open:
- `internal/daemon` reads requests, answers, and the file with
  `encoding/json/v2`: keys match exactly, so `"Daemon"` or `"OP"` is a key
  that it doesn't know; a key twice, invalid UTF-8, or anything after the
  object is a request, or a file, that isn't JSON. It reads `"daemon"`
  first, so that a request, answer, or file of another version is refused
  as such, whatever else it holds. Commands read answers with the same
  package, ignoring the keys that they don't know.
- The values that the daemon doesn't take, beyond daemon.md's rules for
  `deliver`: a `server` that isn't `http://HOST:PORT` (with a path, a
  query, or a user, or https); a `room` that isn't a room's id; a `member`
  that isn't `HARNESS/NAME`, `NAME` a name or a whole session; an `author`
  that isn't `HARNESS/SESSION@NODE`; a `carrier` that isn't empty or
  `HARNESS/SESSION`; a `model` that `--model` refuses; a `config_dir` that
  isn't absolute; and, in `deliver`, a value for a key of the other mode
  (`thread` with `claude-code`, `session`, `socket`, `token`, or
  `config_dir` with `codex`). The keys of `deliver` that the daemon knows
  are both modes', and it writes those of the join's mode alone, as
  daemon.md shows them. `hello` and `status` with a `join` are refused;
  `"join": null` is none.
- The file is also refused, naming it, for a join that a request with it
  would be refused for, a `since` that isn't an RFC 3339 time, and two
  joins of the same server, room, and member. It is written indented, to
  `daemon.json.*` in the same directory, made by `os.CreateTemp` (0600),
  synced, and renamed over `daemon.json`.
- The 1 MiB is the request's line without its newline; a connection that
  ends before the newline is a request that isn't complete, closed without
  an answer. The 10 seconds run from accepting the connection until the
  newline; writing the answer has 10 seconds of its own. A command's 10
  seconds cover connecting, writing, and reading the answer, which it reads
  up to 64 MiB.
- A socket's path may have 103 bytes on macOS and the BSDs, 107 elsewhere
  (`sun_path` less its NUL); the daemon, and each command before it
  connects, check it and suggest a shorter `AGORA_DAEMON_DIR`.
- `agora daemon` creates the directory with `os.MkdirAll` and 0700, so a
  missing parent too, and leaves an existing one as it is; it listens, then
  makes the socket 0600, where the system has modes (not Windows). It
  listens before it reads its file, so that a daemon that already runs is
  what it says; a file that it refuses then closes the listener, which
  removes the socket. When the socket's path is taken, it connects there:
  if something accepts, it fails, naming the version of a daemon that
  answers `hello`, or saying that something else listens; if nothing does,
  it removes the socket and listens again. A directory, or, but on
  Windows, a regular file, at the socket's path is refused, not removed.
- `agora room join --detach` checks, in this order: `--deliver print`,
  incorrect usage; the delivery, as without `--detach`, with its failures;
  `auto` choosing `print`, status 1, with why it chose neither; for
  `claude-code` with a session's id but no directory of session files
  (neither an absolute `CLAUDE_CONFIG_DIR` nor `HOME`), status 1, as
  daemon.md's handed join needs `config_dir` with `session`; the identity
  and model; then `hello`; then it joins and hands the join.
- join hands the member in full, `<member>`'s `harness` and `name`, as
  0115 now says, so that two threads, or sessions, whose ids begin alike
  are two joins; the daemon's log and `agora daemon status` show it in
  full too, while join's own lines on standard error, and its failures
  after joining, show it as `<member>`'s `member` does.
- A join handed for a member that the daemon runs is written last in the
  file, as the last handed; the daemon then stops the one that it replaces
  and waits for it to stop before it starts the new one, so that the two
  never deliver at once, and answers once the new one started. Joins handed
  at once are kept one after another.
- A join stops for good, and is removed from the file, when the function
  that runs it returns while the daemon neither stops nor replaces it:
  join's loop returns only where join would exit with status 1 (the
  identity no longer carries the member, or a named pipe); a `claude-code`
  join that a daemon on Windows was handed stops at once, saying why.
- What is said: a daemon's error answers start `agora VERSION's daemon
  doesn't take this request:` or `agora VERSION's daemon couldn't keep the
  join:`. A command that reaches no daemon says `no daemon answers at
  SOCKET` and to `start agora daemon, outside any sandbox, and let a
  sandbox that this command runs in connect to SOCKET`; one refused, or
  that can't read the answer, names the daemon's version and says to start
  the daemon again with the agora that ran the command, naming its
  version; after joining, it adds that the member stays in the room, that
  `agora room leave ROOM` lets it go, and that join with `--detach` hands
  it on again. The daemon logs `started`, `replaced`, `running again`,
  `stopped ... for good, and removed it from FILE: WHY`, and `stopped ...,
  as the daemon stops` for each join, requests that it refused, and, for
  each join, join's own lines as `agora: room ROOM, MEMBER: LINE`.
- Without `--json`, `agora daemon` prints `agora daemon listening on
  SOCKET` and `file FILE, N joins to run again`, and `agora daemon status`
  two to four lines for each join.
- `<join>`: `delivered` and `upto` are recorded once the harness took the
  envelope, before it is marked delivered; `error` and `failed` for each
  failure that the join tries again after, both cleared by the next round
  that succeeds; times are RFC 3339, from `Env.Now`. `carrier` is the
  handed `author`, as it is displayed.
- The daemon directory is `AGORA_DAEMON_DIR` through `Env.Getenv`, a
  relative one counting for nothing, as with `CLAUDE_CONFIG_DIR`, else
  `config.StateDir`. `cmd/agora` is unchanged: the daemon runs
  `Env.ClaudeProgram`, `Env.CodexProgram`, and `Env.ClaudeResumeWait`, as
  join does.
- A detached `claude-code` join tries the socket and token of the session
  that ran join first, for each delivery, and looks the session up by its
  id once that socket can't be connected to, as join with `--resume`
  already did; without an id, it is a session that isn't running. join's
  loop gained hooks for the rounds that succeed and the failures that it
  tries again after, which only the daemon sets.

Changed tests: none.

Tests: in `internal/daemon`, `TestRequestRoundTrip` (each op, both modes,
a member that is a whole session, and the keys that each mode's `deliver`
is written with),
`TestRequestRefusals` (what isn't a JSON object or isn't JSON, a duplicate
key, trailing data, a missing or other `daemon`, a missing or unknown `op`,
unknown keys at the top, in `join`, and in `deliver`, keys in another case,
a `join` with `hello` or `status` or none with `join`, every value and mode
rule), `TestAnswers` (unknown keys in answers ignored, at any depth; an
answer of version 2, without `daemon`, not JSON, or with a value of the
wrong type, and a refusal, as `RefusedError`; a connection closed without
an answer, an answer that doesn't come, and no daemon, as
`UnreachableError`), `TestSocketPathTooLong`, `TestFileRoundTrip` (order,
times, 0600, renamed over the old file while it is open, no file left
behind), `TestFileRefused` (each refusal names the file and leaves it as it
was), `TestOpenDaemon` (a directory made 0700, a socket 0600, `hello`, a
second daemon refused naming the first's version, the socket removed once
stopped, a stale socket replaced), `TestOpenRefusals` (another program
listening, a file in the socket's way, a later version's file, which leaves
no socket, a path too long), `TestRequestLimits` (over 1 MiB and
incomplete within the timeout closed without an answer; exactly 1 MiB read
and refused for its key with the daemon's version; the exact answers of
`hello` and `status`), and `TestDaemonJoins` (the file's joins run again,
kept in the file before the answer, replaced in order, another room's apart,
what a join says of itself in status and the log, one that stops for good
removed from the file, one that can't be kept changing nothing, the joins
kept once the daemon stops, and run again); in
`internal/cli/daemon_test.go`, `TestDaemonCmd` (a stale socket replaced, no
identity, board, or server needed, a second daemon failing, empty status,
the socket removed and the file kept once stopped, what was said meanwhile
delivered once it runs again, a member that left meanwhile stopping its
join without a join of the daemon's own, a later version's file refused
naming it), `TestDetachCodex` (`--json` printing the `<member>` alone, the
lines on standard error, the member waiting, the exact `codex queue`
arguments with `--resume`, the cursor, the daemon's line, every key of
`<join>`, a failure shown and cleared, status as text),
`TestDetachClaude` (the session's own socket with the auth and user lines,
no token in status, the token in the file, 0600, then the session by its id
once its socket is gone, without the token), `TestDetachResume`,
`TestDetachTwins` (two Codex threads whose ids share their first 8
characters, joined without `--name`, kept as two joins with their members in
full, and both delivered to), `TestDetachReplace` (a second thread, and
another identity, replacing the
join, delivered once), `TestDetachLeave` (`agora room leave` and a
takeover stopping the join and removing it from the file),
`TestDetachFails` (no daemon, before joining, saying where it looked and
what to do; `print`, 2; `auto` choosing `print`, 1; no directory of session
files; the state directory without `AGORA_DAEMON_DIR` or with a relative
one), and `TestDetachRefused` (a daemon of version 2 before joining; a
refusal, and no answer, after joining, leaving the member, with `--json`
printing nothing).

The new tests, copied onto 0115's commit `414bc3e`, fail there: they don't
build, as `internal/daemon` doesn't exist there. `TestDetachTwins` also
fails on `b36f0ff`, this task's commit before 0115 was amended, which handed
`<member>`'s shortened `member` and kept one join of the two.
