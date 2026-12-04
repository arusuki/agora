# 0110 Resuming a Claude Code session: contract

Goal: make `agora room join --deliver claude-code --resume` bring back a
Claude Code session that stopped without starting copies of it, and keep
what it delivers framed as a message from another session. Until now join
ran `claude --bg --resume ID ENVELOPE` for every delivery that found the
session not running: the envelope became the session's own user turn, and
nothing kept a second delivery from resuming again before the first resume
listened, or from resuming the old id for ever once a resume had started a
copy under a new one.

Paths: `api/cli.md`, `tasks/0110-contract-resume.md`.

Acceptance: cli.md's `agora room join` specifies, for `--deliver
claude-code --resume`, on a session that isn't running:
- **how it comes back**: `claude respawn SHORT` when `claude agents --json
  --all` lists a background session whose `sessionId` is `ID`, `SHORT`
  being its `id`; otherwise, and when `claude agents` or `respawn` fails,
  `claude --bg --resume ID` without a prompt. The envelope is never an
  argument of claude;
- **delivery**: join waits, at most about a minute after it ran claude, for
  a session file of the session that claude started, by `jobId`, the id
  that claude named, else by `sessionId`, to name a socket that answers, and
  delivers the envelope there, without a token, as `--session` does;
- **copies**: a started session whose `sessionId` isn't `ID` is the one
  that join delivers to and brings back from then on, which it says on
  standard error; without `--session`, join's own socket and token are then
  no longer used;
- **once per stop**: while a respawn or resume that join ran hasn't given a
  socket within its minute, deliveries wait for it rather than run claude
  again; after the minute, the messages stay unread and join tries again
  later, as for a session that isn't running, running claude again only if
  the session still isn't running;
- **failures**: a `claude --bg --resume` that exits with a status other than
  0 is a failed delivery, tried again after the pause, as before.

`--resume` stays opt-in; nothing else in join changes: the socket, the
token, the session files, `auto`, `codex`, `print`, Windows, and named
pipes are as before.

Settled in writing the contract:
- respawn first, for the background sessions that `claude agents` lists,
  as it is the command that restarts one; `--bg --resume` without a prompt
  is the fallback, since it also brings back sessions that never ran in the
  background, and, below, kept the id of a stopped background session too;
- the started session is found by the session files' `jobId`, the id that
  `respawn`, `stop`, and `logs` take, which claude prints, so that a copy is
  told apart from the original without another run of `claude agents`;
- the wait is inside the delivery: join's loop delivers one envelope at a
  time, so a delivery that waits for the session holds the next one back,
  and a delivery cut short while a resume is under way finds it still under
  way and waits for it rather than run claude again;
- no neutral prompt: below, a resume without one starts the session idle,
  listening within a second.

Changed tests, in 0111: `TestJoinResumesSession` in
`internal/cli/deliver_test.go`, which expected the envelope as claude's last
argument, expects `claude agents --json --all`, then `claude --bg --resume
ID` without it, and the envelope at the session's socket;
`TestClaudeCodeFallbacks`' cases of `--resume`, likewise; `TestDeliveryChoice`
compares the claude-code deliverers by their contents, as one with
`--resume` keeps state; the fake programs of `deliver_test.go` and
`internal/harness/harness_test.go` learn to print what claude prints; and
the claude cases of `harness_test.go`'s `TestProgramsRunWithArguments`,
`TestProgramsFailWithStderr`, `TestProgramsDefaultNames`,
`TestProgramsRefuseWhatTheyCantSay`, and `TestProgramsDontWaitForWhatTheyStarted`,
which ran `ClaudeResume` with a text, run it without one.

## Background: bringing back a Claude Code session (2026-12-04, Claude Code 2.1.337)

Checked on this machine with throwaway sessions on `--model haiku`, in a
scratch directory outside any git repository, with this session's
`CLAUDE_CODE_*` variables removed:

- **Background sessions.** `claude --bg -n NAME PROMPT` prints
  `backgrounded · 68530e0c · NAME` and the commands that take that short
  id. Its session file, `sessions/PID.json`, has `kind` `bg`, `sessionId`
  (`68530e0c-9299-…`), `jobId` (`68530e0c`), `messagingSocketPath`
  (`$XDG_RUNTIME_DIR/cc-socks/PID.sock`), and `status` `idle`. `claude stop
  68530e0c` removes the file and the socket; `claude agents --json --all`
  still lists it, `kind` `background`, `state` `done`, without `pid` or
  `status`.
- **Respawn.** `claude respawn` takes the short id, not the session id:
  with `68530e0c-9299-…` it says `No session matching '…'` and exits 1.
  `claude respawn 68530e0c` prints `restarted 68530e0c` after 0.7 s; the
  session has the same `sessionId` and `jobId`, a new pid and socket, which
  answered as soon as respawn returned, and is idle, starting no turn. A
  `user` line written to that socket without a token, `Reply PONG.`, was
  taken up: `claude logs` shows "Another Claude session sent a message: …
  This came from another Claude session — not typed by your user", then
  `PONG`.
- **Resuming a stopped background session**, `claude --bg --resume
  68530e0c-9299-… "Reply AGAIN."`: same id, no copy, nothing created in
  the directory; standard error says `note: woke session 68530e0c with its
  saved options (-n, --model).`, standard output `backgrounded · 68530e0c ·
  NAME`. The prompt arrived as the user's own turn, `❯ Reply AGAIN.`,
  without the framing of a message from another session.
- **Resuming a running session** starts a copy: `claude --bg --resume ID`
  on the running 68530e0c printed `backgrounded · dd27a657 (idle — send a
  prompt to start)` on standard output and, on standard error, `note:
  session 68530e0c is already running in the background, so this started a
  copy as dd27a657. …`; the copy has `sessionId` `dd27a657-…`. 0078's copy
  of a stopped session, with `--model`, `--settings`, and `--allowedTools`,
  wasn't seen: a stopped background session's resume reused its saved
  options, and an ended `-p` session's, below, with `--model haiku`, kept
  its id.
- **Resuming a session that ended, not a background one**: a `claude -p
  --output-format json` session, `04d9eae5-…`, isn't in `claude agents`, and
  `claude respawn 04d9eae5` says `No session matching '04d9eae5'`, exit 1.
  `claude --bg --resume 04d9eae5-… "Reply BACK."` kept the id, printed
  `backgrounded · 04d9eae5`, and made it a background session: a session
  file with `kind` `bg` and `jobId` `04d9eae5`, a socket that answered, and
  an entry in `claude agents`.
- **Without a prompt**, `claude --bg --resume ID`, on a stopped background
  session and on an ended `-p` one: same id, `backgrounded · SHORT (idle —
  send a prompt to start)`, no turn started, a socket that answered 0.7 s
  after claude started; a `user` line then written to it was taken up with
  the framing above. No neutral prompt is needed.
- **Telling them apart**: `claude agents --json --all` lists only
  background sessions, those started with `--bg` and those resumed with
  it, each with `id` (the short id), `sessionId`, `kind` `background`,
  `state`, and, while it runs, `pid` and `status`; interactive and `-p`
  sessions aren't in it, running or not. The short id isn't always the
  start of the session id: here one background session's `id` is
  `c1cc3dcb` and its `sessionId` `61c6fd28-…`, so the id that respawn takes
  comes from `claude agents`. Session files exist while a session runs,
  `kind` `bg` or `interactive`, but one of a process gone since a restart
  of the machine stayed, naming a socket that didn't exist: a file is no
  proof that a session runs, a socket that answers is.

Every session started for this was stopped and removed with `claude rm`;
`claude agents --json --all` listed 43 sessions before and after, and the
session files were as before.

Follow-ups: 0111 implements it.
