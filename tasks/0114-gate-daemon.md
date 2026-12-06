# 0114 Gate for the daemon's package

Goal: hold the package that the daemon adds to its place before it exists.
`internal/daemon` keeps the daemon's side of `agora daemon` (0115): its
socket, the requests on it, the file of the deliveries that it keeps, and
starting, replacing, and stopping one delivery per member. It is an adapter
that only the command line uses: it may use the network, files, and
programs, but knows no other adapter, nor the logic of rooms, nor how a
room's messages are fetched or delivered, which the command line hands it.
The gate's checks change on their own, before the code that they check.

Paths: `scripts/depcheck.sh`, `tasks/0114-gate-daemon.md`.

Acceptance:
- `scripts/depcheck.sh` refuses an `internal/daemon` that imports a
  package of agora's other than `internal/post`, with a hint as the other
  rules have; `net/http` and `database/sql` stay refused to it as to every
  package but the server, the client, and the store.
- `internal/client`, `internal/store`, `internal/config`, and
  `internal/server` may not import it, nor may `internal/post`,
  `internal/explore`, `internal/room`, and `internal/harness`, whose rules
  already refuse every package of agora's but `internal/post`: only the
  command line runs the daemon and talks to it.
- The other rules are unchanged, and `make verify` passes while the package
  doesn't exist.

Checked by hand, as the gate has no tests of its own, in a copy of the
repository with `internal/daemon` put there, one import at a time:
- refused with a hint: `net/http`, `database/sql`, and `internal/store`,
  `server`, `client`, `cli`, `config`, `testdir`, `explore`, `room`, and
  `harness` in `internal/daemon`; `internal/daemon` in `internal/client`,
  `store`, `config`, `post`, `explore`, `room`, `harness`, and `server`;
- passing: `os`, `os/exec`, `net`, `net/url`, `encoding/json`, `strings`,
  `path/filepath`, and `internal/post` in `internal/daemon`; and
  `internal/daemon` in `internal/cli`.

The script of the merge base lets 13 of the 19 refused ones pass: all but
`net/http` and `database/sql` in `internal/daemon`, and `internal/daemon`
in `internal/client`, `store`, `config`, and `server`.

Follow-ups: 0115 specifies `agora daemon` and `agora room join --detach`;
0116 adds `internal/daemon` and implements them.
