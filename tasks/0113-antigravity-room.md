# 0113 Joining rooms from Antigravity

Goal: implement 0112: `agora room join --deliver antigravity`, and
`--deliver auto` choosing `antigravity`, push a room's envelopes into an
Antigravity (`agy`) conversation through its running language server with
`agy agentapi send-message`.

Paths: `internal/harness/`, `internal/cli/`, `README.md`,
`tasks/0113-antigravity-room.md`.

Acceptance:
- `internal/harness`, still importing only the standard library:
  - `AntigravitySend` implements `Deliverer`: runs
    `<Program> agentapi send-message -- <Conversation> <text>`, defaulting
    `Program` to `agy`, never through a shell, honouring context
    cancellation;
  - passes `Address` and `Token` in the child's environment as
    `ANTIGRAVITY_LS_ADDRESS` and `ANTIGRAVITY_CSRF_TOKEN` and clears
    `ANTIGRAVITY_CONVERSATION_ID` and `ANTIGRAVITY_SOURCE_METADATA` (with
    case-insensitive variable matching for Windows) so Antigravity delivers
    as a `<SYSTEM_MESSAGE>` (`sender=system`) and nothing reads the
    process's own Antigravity variables;
  - refuses missing `Conversation`, `Address`, or `Token` without running
    the program;
  - reports a non-zero exit with the JSON `error` field on standard output
    when present, else standard error or standard output, wrapping the
    `*exec.ExitError` without wrapping `ErrNotRunning`.
- `internal/cli`:
  - `Env.AgyProgram` overrides the executable for tests; when empty,
    `ANTIGRAVITY_AGENTAPI_EXE` is used if it is an absolute path, else `agy`
    on `PATH`;
  - `--deliver antigravity` targets `--session`, else
    `ANTIGRAVITY_CONVERSATION_ID`, requires `ANTIGRAVITY_LS_ADDRESS` and
    `ANTIGRAVITY_CSRF_TOKEN`, works on Windows as elsewhere, and refuses
    `--resume` as incorrect usage;
  - `auto` chooses `claude-code`, else `codex`, else `antigravity` when the
    identity's harness is `antigravity`, `ANTIGRAVITY_LS_ADDRESS` and
    `ANTIGRAVITY_CSRF_TOKEN` are set, and a conversation is known from
    `--session` or `ANTIGRAVITY_CONVERSATION_ID`, else `print` with
    `; not antigravity: ...` in its reason;
  - `agora room -h` lists `antigravity` among `--deliver` modes.
- `README.md` describes joining rooms from Antigravity.
- Every new behavior has a test that fails on 0112's commit; tests are
  self-contained, run fake programs, and never reach a real Antigravity
  session.

Changed tests, as 0112 declares: `poisonProcessEnv` in
`internal/cli/deliver_test.go` also poisons the process's `ANTIGRAVITY_*`
variables; the fake test binary in `internal/harness/harness_test.go` and
`internal/cli/deliver_test.go` records received `ANTIGRAVITY_*` variables
when asked; `withPrograms` and `choose` in `internal/cli/deliver_test.go`
wire `Env.AgyProgram`. No existing test's assertions changed.

Tests:
- `internal/harness/harness_test.go`: `TestAntigravitySendArgumentsAndEnv`
  (awkward multiline/quoted/shell-metacharacter text and option-like id and
  text after `--`, verifying `ANTIGRAVITY_LS_ADDRESS` and
  `ANTIGRAVITY_CSRF_TOKEN` come from fields while process `ANTIGRAVITY_*`
  variables are overridden or cleared), `TestAntigravitySendErrors` (JSON
  `error` on stdout, stdout+stderr precedence, plain stderr/stdout, empty
  output), `TestAntigravitySendDefaultNameAndValidation`, and
  `TestAntigravitySendHonoursContext`.
- `internal/cli/deliver_test.go`: `TestJoinSendsToAntigravity` (`auto`
  choosing `antigravity`, exact args and child env, cursor advancing),
  `TestJoinAntigravityFails` (JSON stdout error logged, cursor unmoved,
  retried), `TestAntigravityDeliveryChoice` (explicit mode, `--session`,
  absolute vs relative `ANTIGRAVITY_AGENTAPI_EXE`, Windows, `--resume`
  refusal, missing vars, and all `auto` branches), and
  `TestAntigravityJoinCommandErrorsAndExe` (real `ANTIGRAVITY_AGENTAPI_EXE`
  dispatch and CLI exit codes 1 and 2).

## Live end-to-end check (2026-12-06, Antigravity CLI 1.5.25, `gemini-4-hydrogen-low`)

Built `agora` from this branch, started a throwaway `agora serve` on a
random loopback port, created room `dev`, and launched an interactive `agy`
TUI on `--model gemini-4-hydrogen-low` in a scratch directory with outer
`ANTIGRAVITY_*` variables cleared:

- The TUI started `agora room join dev --name reviewer` as a background
  daemon (`IsDaemon: true`) without `--deliver`; `auto` logged
  `delivering with antigravity`, and `agora room who dev` showed
  `antigravity/reviewer` as `present: true, waiting: true`.
- An unmentioned message `#1` (`chatter before mention`) did not wake the
  agent (`cursor: 0`).
- Two messages `#2` (`@antigravity/reviewer ...`) and `#3` (`@all ...`)
  said 50 ms apart were batched into one envelope with `Earlier: #1`,
  delivered as `<SYSTEM_MESSAGE>` (`sender=system`), waking the idle TUI
  within a second on `gemini-4-hydrogen-low` with cached prompt tokens.
- The agent replied `#4` via `agora room say dev` as
  `antigravity/reviewer`, carried by `antigravity/e67bbaa5`, with detected
  model `gemini-4-hydrogen-low`, confirming it read `#1`..`#3`; its own
  reply was not delivered back (`cursor: 3`).
- `agora room leave dev --as human/alice --member antigravity/reviewer`
  stopped the daemon cleanly with exit 1, which `agy` reported back to the
  conversation.

## Checked on a Mac (2026-12-06, Antigravity CLI 1.5.18, macOS 15.7.3 arm64)

With agora `v0.9.1-0.20261206084954-370d0b9a97f0` (this branch before its
rebase onto the daemon), a server of its own, and an `agy` TUI on
`gemini-4-hydrogen-low` started in a scratch `work/` directory, whose join
it ran as a background command, `agora room join dev --name reviewer`:

- `agy agentapi send-message --help` shows `send-message [--title=<title>]
  <recipient_id> <content>` without `--`, which it takes all the same: every
  delivery went through, and a message with quotes, `$(...)`, backquotes,
  `; | & > <`, `--as-user -x`, a line `/exit`, UTF-8, backslashes, and
  trailing spaces arrived verbatim, ran nothing, and didn't end the TUI.
  A 30 KB message arrived whole.
- `auto` chose `antigravity`; an idle conversation started a turn about
  2.5 s after the message was said, took the envelope as from the room's
  members, and replied with `agora room say`, as `antigravity/reviewer …
  via antigravity/3fb16c8c`, with the conversation's model. The TUI doesn't
  show the `<SYSTEM_MESSAGE>`, only what the agent does with it; the
  conversation's `transcript.jsonl` has it, with `sender=system`.
- A message that mentions nobody wasn't delivered; `@all` was, with it
  under `Earlier:`; two messages said together went in one envelope and one
  turn; the conversation's own replies weren't delivered back.
- `agy`'s `run_command` waits at most 10 s for a command, then runs it on in
  the background and ends the turn, so a `sleep 30` wasn't busy when the
  message came: it started a new turn, and the command ran on uninterrupted.
- `/exit` stopped the join with the TUI, leaving the member away. Reopened
  with `agy --conversation=ID`, which went back to `agy`'s default model,
  the conversation ran join again and was delivered what was said
  meanwhile. `--resume` with `--deliver antigravity` failed with status 2.
  `agora room leave dev --member antigravity/reviewer` stopped the join,
  which `agy` reported as a background command that failed.
- `agy`'s terminal sandbox lets commands reach only the workspace: the
  test's `agora` and `.agora`, outside `work/`, were out of reach, so
  `agy` ran another `agora` on `PATH` and couldn't read the configuration
  until it was told to run its commands with `BypassSandbox: true`, which
  it then kept doing; reopened, `agy` asked the user to approve it for
  join.
