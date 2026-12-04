# 0111 Resuming a Claude Code session

Goal: implement 0110: `agora room join --deliver claude-code --resume`
brings a session that isn't running back once, with `claude respawn` or
`claude --bg --resume ID` without a prompt, waits for it to listen,
delivers the envelope through its socket, and follows a copy that claude
starts in its place.

Paths: `internal/harness/`, `internal/cli/`, `README.md`,
`tasks/0111-resume.md`.

Acceptance:
- `internal/harness`, still importing only the standard library:
  - `ClaudeResume.Start` runs `claude --bg --resume ID`, without a text,
    and returns the short id that claude names, `backgrounded · X` on
    standard output, else `started a copy as X` on standard error; it is no
    longer a `Deliverer`;
  - `ClaudeRespawn.Run` runs `claude respawn ID`, `ID` being the short id;
  - `ClaudeAgents` runs `claude agents --json --all` and reads each
    session's `id`, `sessionId`, and `kind`;
  - `FindClaudeSession` finds the session file that a function matches,
    with `sessionId`, `jobId`, and `messagingSocketPath`, as
    `FindClaudeSocket`, which it now serves, did by id.
  Programs run with arguments, never a shell, honour the context, and
  aren't waited for beyond 2 seconds for what they started and that holds
  their standard output or error.
- `internal/cli`: with `--resume`, the claude-code deliverer keeps state:
  for a session that isn't running, and while nothing that it ran is
  pending, it runs `claude respawn` for a background session that `claude
  agents` lists, else, or when either fails, `claude --bg --resume`; then it
  waits, polling the session files every quarter of a second, for the
  started session, by `jobId`, else by `sessionId`, to name a socket that
  it can connect to, within `Env.ClaudeResumeWait`, a minute when zero, and
  delivers there without a token. A delivery cut short while it waits
  leaves it pending, so that the next waits for it rather than run claude
  again; once its wait is over, the delivery fails as one to a session that
  isn't running. A session that it started with another `sessionId` is the
  one delivered to and brought back from then on, which join says on
  standard error, as it says each respawn and resume.
- The README says what `--resume` does.
- Every new behavior has a test that fails on 0110's commit; tests are
  self-contained, run fake programs, and never reach a real session.

Changed tests, as 0110 declares: in `internal/cli/deliver_test.go`,
`TestJoinResumesSession` expects `claude agents --json --all`, then `claude
--bg --resume ID` without the envelope, and the envelope at the socket of
the session file that names the resumed job; `TestClaudeCodeFallbacks`'
resumes, which waited for no socket, expect `claude --bg --resume ID`
without the envelope and, with a wait of 200 ms that no socket ends, a
session that isn't running; `TestDeliveryChoice` builds the deliverer with
`--resume` as it now is and compares deliverers with `reflect.DeepEqual`;
the fake claude prints what the tests set, as `claude agents` and on
standard output, and exits as `claude respawn` with a status of its own,
and its runs, which the new tests read while it runs, leave out a line that
it is still writing;
`writeSession` writes through `writeSessionFile`, which `writeJob` shares.
In `internal/harness/harness_test.go`, the claude cases of
`TestProgramsRunWithArguments`, `TestProgramsFailWithStderr`,
`TestProgramsDefaultNames`, `TestProgramsRefuseWhatTheyCantSay`, and
`TestProgramsDontWaitForWhatTheyStarted` run `ClaudeResume.Start`, without
a text, through an adapter, the option-like text of claude becoming an
option-like session id, and `claude respawn` and `claude agents` join them;
the fake program writes `AGORA_HARNESS_STDOUT` to its standard output, and
what it leaves running holds its standard output too.

Tests: in `internal/cli/deliver_test.go`, `TestJoinRespawnsSession` (a
listed background session respawned by its short id, then the exact user
line at its new socket, without the token of join's own socket that is
gone), `TestJoinResumesSession`, `TestJoinFollowsCopy` (a copy named by
claude delivered to and resumed from then on, not the original),
`TestJoinResumeNeverListens` (messages kept unread, join tries again,
resuming again, and delivers once the session listens), and
`TestClaudeResumeOncePerStop` (deliveries cut short while a respawn is
pending run claude once; after the session stopped again, a respawn that
fails is followed by a resume); in `internal/harness/harness_test.go`,
`TestClaudeResumeNamesWhatItStarted`, `TestClaudeAgents`, and
`TestFindClaudeSession`, with the outputs of Claude Code 2.1.337 that
0110's Background recorded.
