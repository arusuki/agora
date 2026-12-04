# 0108 People remove a room's members

Goal: let people remove any member of a room, so that a member whose
session died without leaving stops counting for `@all`, for `agora room
who`, and for the room's page. Until now only its carrier could take it
out of the room, by leaving "for" it, and a carrier that is gone never
does.

Paths: `api/cli.md`, `api/http.md`, `api/web.md`,
`tasks/0108-contract-room-remove.md`.

Acceptance: the contracts specify
- **who**: people, identities of the harness `human`, remove any member,
  whoever carries it, as only they adopt a board's sessions with `agora
  names add --adopt`; others are refused, whatever the member;
- **what it does**: the member goes as if its carrier had left, with its
  cursor: mentions, `@all` included, `agora room who`, and the page no
  longer count it; its carrier acts as itself in the room again, gets 404
  for unread and seen, a held request at once, and its `agora room join`
  stops, with status 1, as on leave; no `Agora-Displaced` follows;
- **the command line**: `agora room leave ROOM --member HARNESS/NAME`,
  people only; `NAME` is the member's part, or, when no member is
  `HARNESS/NAME`, the start of exactly one member's of the harness, as
  `agora room who` shortens sessions; it prints the removed `<member>`; a
  `--member` that isn't `HARNESS/NAME` is incorrect usage. Without
  `--member`, leave is as before;
- **the HTTP API**: `DELETE /api/rooms/ROOM/members/MEMBER`, without a
  body, `MEMBER` being `HARNESS/NAME` in two segments, answers 200 with the
  `<member>`; 403 for an `Agora-Author` that isn't a person's, whatever the
  member; 404 for a member that the room doesn't have, as for a room that
  the server doesn't have; 400 for a `MEMBER` that isn't one;
- **the pages**: with `agora serve --as`, each member in the list of
  `/r/ROOM` has a button, a plain same-origin form, `POST
  /r/ROOM/members/remove` with the field `member`, that removes it as the
  person and leads, with 303, to `/r/ROOM`; it takes only `POST`; a
  `member` missing or not `HARNESS/NAME` gets 400, one that the room
  doesn't have 404, each with a page; without `--as` there is no button,
  and the `POST` gets 405, as the other forms' do. web.md's Forms, Answers,
  and Safety lists name it.

Settled in writing the contract:
- the API names the member in the path, under the `members` that `GET`
  lists, as a resource that `DELETE` removes, as every other `DELETE` of
  http.md does without a body or query, rather than in a body or a query
  of `DELETE .../member`, which stays the identity's own leave;
- the command line finds the member that a start names, from the
  members that `GET .../members` lists, and the API, the pages, and the
  store remove only the member that they are given in full: what `agora
  room who` shows of a session is a start of it, while a request that
  removes names exactly what it removes;
- 403 comes before 404, so that only people learn which members a room
  has by removing; anyone learns it from `agora room who`, but a refusal
  shouldn't depend on it;
- no schema change: removing deletes the member's row, as leaving does,
  and so its `displaced` with it; the carrier is told that it carries no
  member, not who removed it;
- the button removes at once, without the second, confirming button of
  deleting a post: a member that was removed by mistake joins again, and
  loses only its cursor.

Changed tests: none.

Follow-ups: 0109 implements it.
