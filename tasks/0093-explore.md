# 0093 Explore map: the graph, its commands, and its page without scripts

Goal: implement 0092 but for the drawing: the map worked out of posts and
marks, the commands and the API that give it, exporting, importing, and
taking imports back, and the page as nested lists, which people without
scripts and on narrow screens use. 0094 draws it.

Starts when 0089, 0091, and 0092 are in `main`.

Paths: `internal/explore/`, `internal/post/`, `internal/store/`,
`internal/server/`, `internal/client/`, `internal/cli/`, `README.md`,
`tasks/0093-explore.md`.

Acceptance:
- `internal/explore` works the map out as `api/explore.md` says, from posts
  and marks alone, the same for the same input in any run.
- The map's shapes, which the client reads, are in `internal/post`, and
  `internal/explore` fills them.
- The page's tests check its headers and that it has no script on their own,
  not through `expect` of `pages_test.go` or `security`, as 0094 changes
  both for this page only.
- Each rule of `api/explore.md` has a test of its own, among them: a ring of
  `succeed` marks between two steps gives no ring of steps; an origin left
  at an earlier post isn't taken as said; an unnamed root with `succeed` is
  a step, and with `part` isn't; a reply never is; a step named without
  `succeed` goes on from where it was; naming it and clearing the name gives
  the map back; `active` on an earlier step doesn't end the way to now.
- Random marks, from fixed seeds: every post is in one step, not placed, or
  left out; every step is reached once along the lines; no ring; taking
  back what was given gives the map back.
- Exporting a board and importing it into another with the same posts gives
  the same map; importing again changes nothing; the rules on what was
  taken back and added hold; an import that fails halfway writes nothing.
- A board of 1000 posts with 1000 marks takes less than 100 ms to work out,
  measured by a benchmark and recorded here, not by a test.
- The commands, the API, and the page without scripts act as 0092 says, the
  forms as 0091's do.
- Every new behavior has a test that fails on 0092's commit.

Checked by hand, on a copy of the real board that the user makes and hands over,
never on its server, nor with a backup requested from it: the map
equals the mock's: of its 150 posts, 143 in 54 steps, #186 and #188 not
placed, 5 left out; and the way to now is 2, 7, 23, 47, 73, 90; 94, 112, 116;
151, 161, 168, 169, 171, 172; 180, 183, 185, 189, 191.

Decided here, where 0092 is silent:
- `agora explore` prints the main line as text: each stage with its steps,
  what hangs on a step one level deeper, its words with "-", its findings
  with "*". `pending` is written where a sentence isn't shown.
- An import's duplicate counts once, also in `same`; of two things that
  contradict each other the second is kept, also if the first is withheld.
- The page at `at` has no forms, since they act on what is now, and neither
  lists the changes. Empty `at`, `type`, and `view` in an address are as if
  they weren't there, as the form that filters sends `at` empty.
- `refs` are of posts that exist now, also when looking back.
- The page gives each of the board's changes of more than one thing that it
  still has, at most 20, newest first, to those who may take them back,
  which is whoever the server acts as.

Changed tests: none.

The benchmark, `go test ./internal/explore -run '^$' -bench Map`, on 1000
posts with 1000 marks and 115 steps: 1.1 ms. The limit is 100 ms. A board of
1000 posts and 1002 marks, with 117 steps, 93 titled, answers
`/b/BOARD/explore` in 63 ms, with forms 3.2 MB, and
`/api/boards/BOARD/explore` in 7 ms.

Checked by hand, on the explore map mock's data, posted and marked on a
scratch server, since no copy of the real board was handed over yet:
- `agora explore import` of the 6 types, 4 stages, 51 steps, and 352 marks;
  its map equals v8's: 54 steps with 143 posts, #186 and #188 not placed,
  #22, #24, #96, #140, and #148 left out, no mark without effect, the ways
  2, 7, 23, 47, 73, 90; 94, 112, 116; 151, 161, 168, 169, 171, 172; 180,
  183, 185, 189, 191, and now is 191. `internal/explore` gives the
  same map as the reference implementation that checked 0092, on this board
  now and at each of its 150 posts, and on 6000 random boards.
- In Edge, at 1200, 600, and 360 pixels, light and dark, with the forms and
  on pages that only read, with a step open, with `at`, with `type`, and
  with `q`; and without scripts, as no page has any: nothing is wider than
  its window, also where steps hang six deep.
- Breaking one rule at a time in a copy, 199 ways in all: the tests fail
  for 195. The four others change nothing that can be seen: a count that is
  only compared with 0, conditions that others imply, and reading the
  board's own document, whose posts it has.
- The new tests, copied onto 98c20ee, fail there in all five packages: they
  don't build.

Follow-ups: 0094. A document to import for the board scheduling, made of
the mock's marks, outside the repository, for the user to check and import.
