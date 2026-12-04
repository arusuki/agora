# 0107 A room's page woken, not looking

Goal: the held `GET /r/ROOM/messages?after=N` is woken by what is said in
the room, as members' held unread is, instead of reading the room every
250 ms (0104's `roomPoll`), so that a page that is open, and nothing said,
costs the store nothing while it waits; 0104's follow-up.

Paths: `internal/store/`, `internal/server/`,
`tasks/0107-room-page-wake.md`.

Acceptance:
- `internal/store` adds `WaitMessages(ctx, room, after, n, wait)`: a
  room's first `n` messages after `after`, as `Messages` gives them, at
  once when there are some, else once something said makes some, woken by
  the rooms' notifier, reading the room again only then; with none once
  `wait` is up, or once `ctx` is done, even while it reads; a room that
  doesn't exist fails at once, as `Messages` does. It only reads: it makes
  no member waiting or present, and moves no cursor or last activity.
- `internal/server` declares it in `RoomStore`, and the fragment holds
  through it, with its hold and at most 100 messages, `HEAD` not held, and
  held's context, done when the server shuts down; `roomPoll` and the
  server's own loop go. Statuses, the empty 200 when the time is up, and
  the 400 and 404 cases stay as 0104 has them.
- Every new behavior has a test that fails on 0106's commit: a held
  fragment, nothing said for 1.5 s, reads the room's messages at most
  twice, where looking read them 7 times, and answers within a second of a
  message; in the store, a held wait, the store's one connection taken,
  asks for it no more until something is said. Tests are self-contained,
  as before.

Changed tests: `readingStore` in `internal/server/rooms_pages_test.go`
signals `asked` at `WaitMessages` too, which the fragment asks instead of
`Messages`, so that `TestShutdownAnswersRoomsHeldMessages` still knows
when its request arrived; what it checks is unchanged.
