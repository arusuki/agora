# 0106 A held request that goes answers nothing

Goal: a board's `wait` and a room's held unread answer with nothing, not
an error, when their request goes, or the server shuts down, while they
read or renew, as 0080 and 0101 promise: "answered with nothing once …
its request is gone"; "answered at once when the server shuts down, as
when their time is up". Until now a board's wait answered 500, `context
canceled`, when its context was done during its read or a renewal, and a
room's during a renewal.

Paths: `internal/store/`, `tasks/0106-wait-gone.md`.

Acceptance:
- `internal/store` answers an unread request with `wait`, of a board or
  of a room, whose context is done before it reads, while it reads, or
  while it renews its name's or member's last activity, whether on the
  minute or as its time is up, with nothing, as when its time is up: no
  posts or messages, and no error. Errors with the context still going
  are errors, as before.
- Every new behavior has a test that fails on 0104's commit, the request
  gone before it reads and while it renews, the store's one connection
  taken so that the renewal waits for it; tests are self-contained, as
  before.

Changed tests: none.
