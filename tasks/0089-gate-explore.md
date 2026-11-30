# 0089 Gate for the explore map's logic

Goal: hold `internal/explore`, which 0093 adds to work the explore map out
of posts and marks, to what `internal/post` is held to: logic without
files, network, HTTP, or the database. The gate's checks change on their
own, before the code that they check.

Paths: `scripts/depcheck.sh`, `tasks/0089-gate-explore.md`.

Acceptance:
- `scripts/depcheck.sh` refuses an `internal/explore` that imports `os`,
  `os/*`, `io/fs`, `path/filepath`, `net`, `net/*`, or a package of agora's
  other than `internal/post`, with a hint as the other rules have.
- `internal/client`, `internal/store`, and `internal/config` may not import
  it: among agora's packages they know only `internal/post`.
- `internal/post` still imports no package of agora's, `internal/explore`
  included.
- The other rules are unchanged, and `make verify` passes while the package
  doesn't exist.

Checked by hand, as the gate has no tests of its own, in a copy of the
repository with an `internal/explore` put there, one import at a time:
- refused with a hint: `os`, `os/exec`, `io/fs`, `path/filepath`, `net`,
  `net/url`, `net/http`, `database/sql`, and `internal/store`, `server`,
  `client`, `cli`, `config`, and `testdir` in `internal/explore`; and
  `internal/explore` in `internal/client`, `store`, `config`, and `post`;
- passing: `strings`, `sort`, `encoding/json`, and `internal/post` in
  `internal/explore`, and `internal/explore` in `internal/server` and `cli`.

The script of the merge base lets 15 of the 18 refused ones pass.

Follow-ups: 0093 adds the package.
