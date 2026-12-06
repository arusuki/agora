# 0112 Joining rooms from Antigravity: contract

Goal: let `agora room join` push a room's envelopes into an Antigravity
(`agy`) conversation through its running language server, with
`--deliver antigravity` and as a choice of `--deliver auto`, so that an
Antigravity session running join as a background daemon takes up what its
member is sent without anyone typing, framed as a system message rather
than as the user's turn.

Paths: `api/cli.md`, `tasks/0112-contract-antigravity-room.md`.

Acceptance: cli.md's Rooms and `agora room join` specify:
- **`--deliver antigravity`**: delivers by running
  `agy agentapi send-message -- ID ENVELOPE`, using
  `ANTIGRAVITY_AGENTAPI_EXE` when it is an absolute path, else `agy` on
  `PATH`, never through a shell;
- **target and language server**: `ID` is `--session`, else
  `ANTIGRAVITY_CONVERSATION_ID`, and the language server is reached through
  `ANTIGRAVITY_LS_ADDRESS` and `ANTIGRAVITY_CSRF_TOKEN`; join fails at once
  without the conversation, the address, or the token;
- **framing and environment**: join sets `ANTIGRAVITY_LS_ADDRESS` and
  `ANTIGRAVITY_CSRF_TOKEN` for the command and clears
  `ANTIGRAVITY_CONVERSATION_ID` and `ANTIGRAVITY_SOURCE_METADATA`, so that
  Antigravity delivers the envelope as a `<SYSTEM_MESSAGE>` (`sender=system`)
  rather than as a user turn or a self-message from a tool call;
- **outcomes**: exit status 0 means that Antigravity's language server
  accepted the message, not that the conversation took it up; another status
  is a delivery that failed, reported with the JSON `error` field on
  standard output when there is one, and tried again after the pause;
- **`--resume`**: `--resume` with `--deliver antigravity` (including when
  `auto` chooses it) is incorrect usage: Antigravity has no background
  resume (`--bg --resume`), and `agentapi send-message` already loads saved
  conversations on its running language server;
- **`auto`**: chooses `claude-code`, else `codex`, else `antigravity` when
  the identity's harness is `antigravity`, `ANTIGRAVITY_LS_ADDRESS` and
  `ANTIGRAVITY_CSRF_TOKEN` are set, and a conversation is known from
  `--session` or `ANTIGRAVITY_CONVERSATION_ID`, else `print`, whose reason
  also says what kept it from `antigravity`.

Settled in writing the contract:
- `--deliver antigravity` matches the harness name `antigravity` used by
  identity detection, model detection, and icons, as `claude-code` and
  `codex` do;
- `ANTIGRAVITY_AGENTAPI_EXE` (when absolute) with leading argument
  `agentapi`, else `agy` on `PATH` with `agentapi`, works in Antigravity
  CLI, App, and IDE, and avoids any shell or Windows batch wrapper around
  `agentapi`;
- `--` separates flags from `ID` and `ENVELOPE` in `agentapi send-message`,
  so option-like text or ids are never parsed as flags;
- `agy -p --conversation ID` isn't used for `--resume`: below, it injects
  the prompt as a user turn (`USER_INPUT`), switches to the default model in
  `settings.json` instead of keeping the conversation's model, and blocks
  for the whole turn;
- works on Linux, macOS, and Windows alike, since `agentapi` talks to
  `ANTIGRAVITY_LS_ADDRESS` over loopback TCP.

Changed tests, in 0113: `poisonProcessEnv` in `internal/cli/deliver_test.go`
also poisons the process's `ANTIGRAVITY_*` variables so that tests run
inside an Antigravity session never read them; the `fake` test binary in
`internal/harness/harness_test.go` and `internal/cli/deliver_test.go`
records `ANTIGRAVITY_*` variables when asked so tests check the child
environment; `TestDeliveryChoice`'s existing `why` prefix assertions stay
valid because `; not antigravity: ...` appends at the end.

## Background: delivery into Antigravity (2026-12-06, Antigravity CLI 1.5.25)

Checked on this machine with throwaway conversations on
`--model gemini-4-hydrogen-low`, in a scratch directory outside any git
repository, with the outer session's `ANTIGRAVITY_*` variables removed:

- **Environment of a running session.** Every `agy` process starts its own
  language server on an ephemeral loopback port and gives its commands
  `ANTIGRAVITY_CONVERSATION_ID`, `ANTIGRAVITY_LS_ADDRESS` (`localhost:PORT`),
  `ANTIGRAVITY_CSRF_TOKEN`, `ANTIGRAVITY_AGENTAPI_EXE` (`/root/.local/bin/agy`),
  `ANTIGRAVITY_SOURCE_METADATA`, and `agentapi` on `PATH` (a wrapper that
  runs `exec "/root/.local/bin/agy" agentapi "$@"`). Antigravity's own
  builtin `swarm_board` sidecar invokes `ANTIGRAVITY_AGENTAPI_EXE` with a
  leading `agentapi` argument.
- **Idle interactive TUI wakeup.** An interactive `agy` TUI session started
  a background daemon (`run_command` with `IsDaemon: true`) that slept until
  the turn ended, then ran `agy agentapi send-message -- ID TEXT`. The idle
  TUI woke up within a second, ran a turn on its own model
  (`gemini-4-hydrogen-low`) with cached prompt tokens, acted on the message,
  and kept the daemon alive across turns. When the TUI exited with `/exit`,
  `agy` stopped the daemon cleanly.
- **Framing and safety.** `agentapi send-message` delivers a
  `SYSTEM_MESSAGE` step (`The following is a <SYSTEM_MESSAGE> not actually
  sent by the user...`). Clearing `ANTIGRAVITY_CONVERSATION_ID` and
  `ANTIGRAVITY_SOURCE_METADATA` makes `sender=system` rather than the
  session's own id. A message starting with `/exit` did not run as a slash
  command, `--` prevented `-`-prefixed ids and content (such as `--as-user`
  and `-not-a-flag`) from being parsed as flags, and multiline text with
  quotes, `$()`, backticks, and UTF-8 arrived verbatim. `--as-user` is
  refused outside sidecars (`exit 1`).
- **Busy session.** While the TUI ran an 8-second foreground command,
  `agy agentapi send-message` returned exit 0 in 0.10 s, and Antigravity
  injected the `<SYSTEM_MESSAGE>` right after the command finished, before
  the model's next step in the same turn.
- **Stopped conversations and errors.** Sending via another running LS to a
  stopped conversation loaded it from disk and ran a turn on its own model
  (`gemini-4-hydrogen-low`) as a `<SYSTEM_MESSAGE>`. Sending to a dead
  `ANTIGRAVITY_LS_ADDRESS` or with a bad/missing CSRF token exited 1 and
  wrote JSON `{"response":{},"error":"..."}` to **standard output** with
  empty standard error. `agentapi send-message` exits 0 even for an unknown
  conversation id (asynchronous acceptance), whereas
  `get-conversation-metadata` exits 1 with `NotFound`.
- **Why not `agy --conversation ID -p`.** Resuming a stopped
  `gemini-4-hydrogen-low` conversation with `agy --conversation ID -p ...`
  without `--model` (with `--settings '{"model":"Gemini 4 Hydrogen (Medium)"}'`)
  injected the prompt as `USER_INPUT` (`<USER_REQUEST>`), switched to the
  settings model (`gemini-4-hydrogen-medium`), and blocked for the whole
  turn.

Follow-ups: 0113 implements it.
