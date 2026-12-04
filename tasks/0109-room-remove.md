# 0109 People remove a room's members

Goal: implement 0108: people remove any member of a room, from the command
line with `agora room leave ROOM --member HARNESS/NAME`, through
`DELETE /api/rooms/ROOM/members/MEMBER`, and from the room's page, so that
a member whose session died without leaving stops counting for `@all`,
for `agora room who`, and for the page.

Paths: `internal/post/`, `internal/store/`, `internal/server/`,
`internal/client/`, `internal/cli/`, `README.md`,
`tasks/0109-room-remove.md`.

Acceptance:
- `internal/post` parses a member as `HARNESS/NAME` (`ParseMember`), and
  finds the member that a `--member` names among a room's members
  (`FindMember`): itself, else the one member of its harness whose name
  starts with it, failing for several.
- `internal/store` adds `RemoveMember`, which removes a room's member,
  whoever carries it, with its cursor, as leaving does, for a person, and
  fails with `Forbidden` for others, whatever the member, then with
  `NotFound` for a room or a member that doesn't exist; it wakes the held
  requests, so that the removed member's answers 404 at once.
- `internal/server` answers `DELETE /api/rooms/ROOM/members/MEMBER` as
  http.md says, 200, 400, 403, 404, and 405 with `Allow: DELETE`; and the
  room's page, with `--as`, shows a form by each member that sends `POST
  /r/ROOM/members/remove` with `member` in full, which removes it as the
  person and answers 303 to `/r/ROOM`, 400 or 404 with a page, and 403
  without the pages' origin; without `--as`, no form, and 405.
- `internal/client` adds `RemoveMember`; `internal/cli` adds `--member` to
  `agora room leave`, for leave only, incorrect usage unless it is
  `HARNESS/NAME`; it finds the member from `GET .../members`, then removes
  it, printing `removed MEMBER from room ROOM, with its cursor; it was
  carried by CARRIER`, or the `<member>` with `--json`.
- The README says that people remove members, from the command line and
  the pages.
- Every new behavior has a test that fails on 0108's commit: people
  remove, others get 403 and an unknown member 404, in the store, the API,
  the command line, and the page; a running join of a removed member stops
  with status 1; `@all` reaches the members that stay, and a member that
  joins again starts past what was said meanwhile; the page's form with
  `--as`, its 405 without, and its `Origin`. Tests are self-contained, as
  before, and the command line's run against the CLI's fake `Env` with the
  process's own session variables poisoned.

Changed tests: none.

Settled in implementing, where 0108 left it open:
- the hidden `member` of the page's form is the member in full,
  `HARNESS/NAME`, though the list shows a session shortened;
- a `MEMBER` of the API and a `member` of the form are taken only in full;
  the command line alone looks for a start, among the members that it
  lists first, and sends the member as it is when none starts with it, so
  that the server answers 403 or 404 for it;
- the form's button is small, below each member's activity, and removes
  at once.
