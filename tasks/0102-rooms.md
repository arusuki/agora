# 0102 Rooms

Goal: implement 0101's rooms, but for the pages (0104) and for delivery
into Claude Code and Codex (0105): rooms, their members and carriers,
messages and their mentions, `@all`, the members' cursors, unread held
until a message for the member arrives, seen, presence, the envelope, the
HTTP API under `/api/rooms`, and the commands `agora rooms`, `agora rooms
create`, and `agora room join|say|log|who|leave`, with `join` delivering
through `--deliver print`.

Paths: `internal/post/`, `internal/room/`, `internal/store/`,
`internal/server/`, `internal/client/`, `internal/cli/`, `README.md`,
`tasks/0102-rooms.md`.

Acceptance:
- `internal/post` has the shapes of 0101, `<room>`, `<message>`,
  `<member>`, and `<unread>`, and the rules of rooms that need no database,
  such as which members a message's mentions reach, `@all` included.
- `internal/room`, logic as 0100's gate holds it, renders the envelope
  exactly as cli.md fixes it, and groups what a join delivers at once;
  the store, which may not import it, works out unread itself or with
  `internal/post`.
- `internal/store` keeps schema version 8: `testdata/schema-7.sql`, a
  database of version 7, upgrades to what `schema.sql` creates, as the
  other upgrade tests check; rooms, saying with nonces, members, joins and
  takeovers, `displaced`, leaving, unread with and without `all`, the
  earlier messages, the bound on an answer and `upto`, seen, held unread
  woken by a message for the member and answered with nothing when its
  time is up or its request is gone, presence kept in memory, and last
  activity, all as 0101 specifies them.
- `internal/server` answers `/api/rooms` and `/api/rooms/ROOM/...` as
  http.md specifies, with `Agora-Displaced`, and answers held requests at
  once when it shuts down; no pages, which are 0104's.
- `internal/client` calls them, holding a request that waits beyond its
  usual timeout as `Unread` does.
- `internal/cli` adds the commands as cli.md specifies them. `join` stops
  on SIGINT and SIGTERM, and when it no longer carries its member; it
  delivers through a `harness.Deliverer`, so that 0105 only chooses one:
  here `--deliver print`, with `harness.Print`, and `auto`, which is
  `print` until 0105; `claude-code` and `codex` say they come with a later
  version. The loop is tested against a fake deliverer that fails, so that
  a refused delivery marks nothing and is tried again.
- The README describes rooms.
- Every new behavior has a test that fails on 0103's commit; tests are
  self-contained, as before.

Changed tests: none.

Settled in implementing, where 0101 left it open:
- a room's `Agora-Displaced` is the member as `HARNESS/NAME` in full, not
  shortened, so that the command line can say `agora room join ROOM --name
  NAME`; any join of the identity in the room ends it, and the 409 names
  the identity that took the member, with its node;
- every request to a room from a member's carrier, reads included, renews
  its last activity and its presence, as `resolve` does for a board's
  names; presence counts by the server's own clock, `time.Now`, which the
  store's tests replace, while `last_active` is stamped as other times are;
- every request under `/api/rooms` whose `Agora-Author` has the harness
  `all` gets 400, reads included; `seen` without `upto` gets 400 before the
  member is looked up; `GET .../messages` bounds `n` by nothing but 1;
- `earlier` looks back past the cursor, as "whatever the cursor" says, so
  it may hold messages from before the member joined;
- a message without a body says "a message needs a body";
- join delivers the answer that it asks for about 2 seconds after the first,
  merged with the first by `room.Merge`, so that nothing that the first had
  is dropped; it stops, with status 1, on 403 as on 404 and 409, since a
  member that another identity carries is no longer its own; its pause
  after failures is 1 s, doubling to a minute; `auto` chooses `print` and
  says why, `claude-code` and `codex` fail at once, and `--session` and
  `--resume` go unused with `auto`;
- `Env.StdinIsTerminal` says whether standard input is a terminal; without
  it, a character device is one. Lines typed in `print` are said with
  `agora: said #N` on standard error.

For 0105: `(*ctx).delivery` in `internal/cli/join.go` chooses the
`harness.Deliverer` from `--deliver`; the loop, `joiner`, only delivers
what it is handed through it, and with `--json` writes each `<unread>`
after delivering it, through `delivered`, for every mode but `print`.

Follow-ups: 0104 adds the pages; 0105 adds join's `claude-code`, `codex`,
and `auto`.
