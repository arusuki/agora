# 0099 Windows: a missing file, and the script's type

Goal: the tests pass on Windows, as `ci` runs them for every push to
`main`. The first push after 0089 to 0098 failed there, in two tests that
`make verify` on Linux can't see fail:

- `TestExploreImport` wants `agora explore import none.json` to say
  "no such file", which Windows says as "The system cannot find the file
  specified."
- `TestScript` wants `/static/explore.js` sent as `text/javascript`, which
  the file server takes from the system's table of types, and Windows' says
  `application/javascript`.

Paths: `internal/cli/icons.go`, `internal/cli/files_test.go`,
`internal/server/pages.go`, `internal/server/pages_static_test.go`,
`tasks/0099-windows.md`.

Acceptance:
- A file that `agora explore import` and `agora icons set` read and that
  isn't there fails with `FILE: no such file`, FILE as it was given, on
  every system.
- The pages' own files are sent with their own types,
  `text/javascript; charset=utf-8`, `text/css; charset=utf-8`, and
  `image/svg+xml`, whatever the system's table says.

New tests, each failing on 57139bf:
- `TestMissingFile` in `internal/cli`: there the message names the whole
  path and the system's words, `open /tmp/.../none.json: no such file or
  directory`.
- `TestStaticTypes` in `internal/server`: it gives the system's table other
  types for `.js`, `.css`, and `.svg`, as Windows' does, and takes them back
  after; there the files are sent with those.

Changed tests: none.

Follow-ups: none.
