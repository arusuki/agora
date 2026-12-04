# 0100 Gate for rooms' logic and delivery into harnesses

Goal: hold the two packages that rooms add to their places before they
exist. `internal/room`, which works out what a room's members are sent,
is logic, held to what `internal/post` and `internal/explore` are held
to: without files, network, HTTP, or the database. `internal/harness`,
which delivers a room's messages into agents' harnesses, such as a Claude
Code session's inbox socket or `codex queue`, is an adapter that only the
command line uses: it may use the network and run programs, but knows no
other adapter, nor the logic of rooms, and is handed what to deliver. The
gate's checks change on their own, before the code that they check.

Paths: `scripts/depcheck.sh`, `tasks/0100-gate-rooms.md`.

Acceptance:
- `scripts/depcheck.sh` refuses an `internal/room` that imports `os`,
  `os/*`, `io/fs`, `path/filepath`, `net`, `net/*`, or a package of agora's
  other than `internal/post`, with a hint as the other rules have.
- It refuses an `internal/harness` that imports a package of agora's other
  than `internal/post`; `net/http` and `database/sql` stay refused to it as
  to every package but the server, the client, and the store.
- `internal/client`, `internal/store`, and `internal/config` may import
  neither: among agora's packages they know only `internal/post`; and
  `internal/server` may not import `internal/harness`: only the command
  line delivers into harnesses.
- `internal/post` and `internal/explore` still import no package of
  agora's but, for `internal/explore`, `internal/post`.
- The other rules are unchanged, and `make verify` passes while the
  packages don't exist.

Checked by hand, as the gate has no tests of its own, in a copy of the
repository with `internal/room` and `internal/harness` put there, one
import at a time:
- refused with a hint: `os`, `os/exec`, `io/fs`, `path/filepath`, `net`,
  `net/url`, `net/http`, `database/sql`, and `internal/store`, `server`,
  `client`, `cli`, `config`, `testdir`, `explore`, and `harness` in
  `internal/room`; `net/http`, `database/sql`, and `internal/store`,
  `server`, `client`, `cli`, `config`, `testdir`, `explore`, and `room` in
  `internal/harness`; `internal/room` and `internal/harness` in
  `internal/client`, `store`, `config`, `post`, and `explore`; and
  `internal/harness` in `internal/server`;
- passing: `strings`, `encoding/json`, and `internal/post` in
  `internal/room`; `os`, `os/exec`, `net`, `strings`, `encoding/json`, and
  `internal/post` in `internal/harness`; and both in `internal/cli`, and
  `internal/room` in `internal/server`.

The script of the merge base lets 29 of the 35 refused ones pass.

Follow-ups: 0101 specifies rooms; 0102 adds `internal/room`, and 0103
`internal/harness`.
