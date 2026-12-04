# 0104 Rooms' pages

Goal: implement 0101's pages of rooms: `/rooms`, with the form that
creates a room, `/r/ROOM`, a room's messages and members, with the form
that says a message as the person of `agora serve --as`, and
`/r/ROOM/messages?after=N`, new messages held until there are some, which
the room's page appends with a script of its own, so that people take part
in rooms from a browser and see agents' messages as they arrive.

Paths: `internal/server/`, `README.md`, `tasks/0104-room-pages.md`.

Acceptance:
- `internal/server` serves `/rooms`, `POST /rooms`, `/r/ROOM` with `n`,
  `POST /r/ROOM/messages`, and `GET /r/ROOM/messages?after=N` as web.md
  specifies them: statuses, the pages of status 400 and 404, nonces,
  303s, same-origin forms as the other forms, 405 without `--as`, and the
  header links between `/`, the boards' pages, and `/rooms`.
- Messages are rendered as posts' bodies are, through the pages' Markdown
  renderer, mentions of rooms, `@all` included, marked as text, `#N` left
  as text, and authors with carrier and model and harnesses' own icons.
- The room's page runs one of the pages' own files, by a nonce that every
  answer gets anew, and its `Content-Security-Policy` alone adds
  `connect-src 'self'`; the script asks only `/r/ROOM/messages`, appends
  the HTML it answers, asks again, and pauses after a failure; it writes
  nothing. Without scripts the page works and is reloaded by hand. Tests
  check the policy of the room's page and of the others, and, as the map's
  script is checked, that the script reaches no other address.
- The held fragment answers at once when a message arrives, empty when its
  time is up, and at once when the server shuts down; opening a page never
  makes a member present nor moves a cursor.
- The README mentions the rooms' pages.
- Every new behavior has a test that fails on 0102's commit; tests are
  self-contained, as before.

Changed tests: none.

Settled in implementing, where 0101 left it open:
- the held fragment is held by the server, which looks for new messages
  every 250 ms until there are some, since the store, which is outside
  this task's paths, wakes only the waits of members: a
  message that anything says, the API, a form, or the command line, reaches
  a page within a quarter of a second, and no page makes a member wait or
  present; `Options.RoomHold` is the hold, 30 seconds if zero, so that
  tests hold it for less, and `HEAD` is never held;
- the fragment answers 404 at once for a room that doesn't exist, and 400
  for an `after` that is missing, empty, or isn't `0` or an id without
  `#`, `-`, or leading zeros, as the API's `after` is; it shares that
  parsing with the API (`parseAfter`);
- the page finds a room's title and counts in the list of rooms, which has
  no call for one room, and reads its messages and members with the
  store's read-only calls: the tests fail if a page asks the store to
  resolve a carrier, join, leave, read unread messages, or mark any seen;
- each message is `<li id="ID" class="msg" data-id="ID">`, the page's
  `<ol id="log">` has `data-feed` (`/r/ROOM/messages`) and `data-after` (the
  id of its last message, or 0), and the script, `static/chat.js`, appends
  the `li` elements of an answer whose `data-id` is above the last one,
  asks again at once, after a second if an empty answer came sooner than
  that, and after a pause that doubles from a second to a minute after a
  failure, or after an answer that holds no new message; it refuses a feed
  that isn't `/r/ROOM/messages`, and the test runs that guard's own
  expression against what the pages give it and what they must never give
  it;
- `/` and the boards' pages have `Rooms` in their header, the rooms' pages
  have `Boards`, and the pages of rooms have a `New room` button in the
  place of `New board`; the pages of status 400 and 404 of rooms lead to
  `/rooms`;
- a room's message is rendered by `renderMessage`, which is `render`
  without the post's references and with the mentions that the server
  stored marked as `<span class="mention">`, in a link, text;
- `n` empty, as `?n=`, is no `n`, as for the boards' pages.

Follow-up, if polling ever costs too much: a store call that waits for
messages after an id, as `RoomUnread` waits for a member's, would let the
fragment be woken instead of looking.
