# 0091 Marks

Goal: implement 0090: marks, steps, types, and stages, in the store, the
API, the commands, and the pages.

Starts when 0090 is in `main`, whose contracts decide what is unsaid here.

Paths: `internal/post/`, `internal/store/`, `internal/server/`,
`internal/client/`, `internal/cli/`, `README.md`, `tasks/0091-marks.md`.

Acceptance:
- `internal/post` parses a mark's key and value, refusing an unknown key, a
  value of the wrong kind, a `succeed` or `part` that doesn't point to an
  earlier post, a mark that points to its own post, and titles and
  sentences that are too long; the store, the API, the pages' forms, and
  the commands all refuse what it refuses.
- `internal/store` keeps marks, steps, types, and stages in schema 7, with
  who gave, set, replaced, and took back what, when, and in which request;
  two requests at
  once can't give a post two of `part`, `stage`, `status`, or `skip`; a
  carrier acts as its name, and a session that doesn't carry the name may
  not; deleting and moving act as 0090 says.
- Taking back names one mark: a key, value, or title that names several
  fails and takes nothing back.
- Marking and setting a step leave unread, last activity, versions, and
  `edited` as they were.
- A database of agora v0.7.3 upgrades and keeps what it had.
- Every command of 0090 works over the API, with `--json` and without, and
  anything else is incorrect usage.
- The pages show marks and steps, and their forms act as 0090 says, refuse
  other origins with 403 and other methods with 405, and get 404 when the
  pages only read.
- What people and agents wrote is shown as text, never as markup.
- The README mentions marks.
- Every new behavior has a test that fails on 0090's commit; tests are
  self-contained, as before.

Changed tests: none. `marks` and `step` come after `votes` and before
`attachments` in `<post>`, so the tests that compare a post's JSON in part
stay as they were.

Decided here, where 0090 is silent:
- Too long or multi-line titles, names, and sentences are failures (status
  1), as a thread's title is, since they aren't among what 0090 calls
  incorrect usage. U+2028 and U+2029 count as line ends.
- Without `--json`, `agora show` prints a step and each mark on a line of
  its own, and the lists print who gave and ended what on a second line.
- The pages have one form per post, under Mark, for its marks and its step.

Checked by hand:
- The explore map mock's 352 marks, 51 steps, 6 types, and 4 stages, given
  over the API of a server with a new database, are kept as they are, and
  giving the marks again changes nothing.
- Breaking one rule at a time in a copy, 61 ways in all: the tests fail for
  60. The other, leaving `skip` out of the keys that a post has once,
  changes nothing, since `skip` has no value to differ in.
- In Edge, at 1000 and 600 pixels, each light and dark, with the forms, and
  at both widths on pages that only read: the thread page shows steps,
  marks, types' shapes and colors, and the open form; nothing is wider than
  its card or the window, and pages that only read have no forms.
- The new tests, copied onto 8213ec9 with `schema-6.sql`, fail there in all
  four packages: they don't build.

Follow-ups: 0093 works the map out of what this keeps.
