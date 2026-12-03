# 0097 Explore map: stages as a tree

Goal: implement 0096. A stage goes on from the stage that its way's first
step goes on from, if that one began earlier; taking up an earlier topic
again forks off where it was, instead of following the last stage on the
main line and taking now away from what is being done there.

Starts from `0096-contract-stage-tree` (dc9ea9b), which isn't in `main`
yet: 0096 goes in first, then this, rebased onto it.

Paths: `internal/explore/`, `internal/post/explore.go`,
`internal/server/pages_explore_views.go`,
`internal/server/templates/explore.html`, `internal/server/static/style.css`
(the lists' rules only), `internal/server/explore_test.go`, `internal/server/explore_pages_test.go`,
`internal/cli/explore.go`, `internal/cli/explore_test.go`, `README.md`,
`tasks/0097-stage-tree.md`. No schema change; the drawing (`explore.js` and its
styles) is 0098's.

Acceptance, as `api/explore.md`, `api/web.md`, and `api/cli.md` of 0096 say:
- `internal/explore` gives each stage but the first what it goes on from:
  the first remaining origin of its way's first step that is in a stage that
  began earlier, else the stage that began just before it, at that one's
  end, by no origin. The main line ends at the stage of the last `active`
  step, else of the stage that began last, and goes back through those;
  the others are forks. Ways end as 0096 says, and now is the end of the
  main line's last way unless it rests.
- A fork with an `active` step says `active` ("also being done") at the end
  of its way, after where `now` would be. `shown: way` is the origin that a
  stage goes on from, main or fork; `leads` leaves those out; joins need
  that none of the three steps is on its stage's way.
- `<map stage>` has `main` and `from` (`stage`, `step`, `post` or `null`),
  `null` for the first stage, after `steps`; `stages` are all, in the
  order in which they began.
- The page's lists show the main line's stages, each followed, inside it, by
  a list "Forks" of the stages that fork off it, in the order in which they
  began, each saying "Forks off at" the step that it goes on from, with a
  link to it, and opening to its own forks, too.
- `agora explore` prints the main line's stages, each followed by the
  stages that fork off it, and so on, each of these with a line "forks off
  STAGE at #ID TITLE".
- The README no longer says that stages are the parts of the main line.

New tests, each failing on dc9ea9b (they don't build there, as `main` and
`from` don't exist, and fail without the code otherwise):
`TestStageTree` and the helper `tree` in `internal/explore`,
`TestPagesExploreForks` in `internal/server`, `TestExploreForks` in
`internal/cli`.

Changed tests, as 0096 says:
- `TestTheWayToNow`: the example "an origin two stages back" now forks: c
  goes on from a at 1, b is a fork, and 1 no longer says `leads 3`.
- `TestAPIExplore`: the expected stages have `"main":true,"from":null`.
- `TestWords`: the phrase of `active` is among the phrases.
- `TestRandomMaps`: added properties of the tree: the first stage alone has
  no `from`; every other goes on from one that began earlier, at a step of
  it, by an origin that its way's first step shows as `way`, or by none at
  that one's end; the main line is exactly the path from the stage of the
  last `active` step, else the last, back to the first; a main stage goes on
  from the end of the main stage before; `active` is said exactly at the end
  of the way of a fork with an `active` step; now is the end of the main
  line. The 150 boards must have at least 20 forks, 5 of them by an origin,
  and 5 that say `active` (they have 37, 7, and 7).

Decided here, where 0096 is silent:
- The lists' heading of a stage's forks is "Forks", after "Off the main
  line"; a fork's line is "Forks off at STEP" (its stage is the one that it
  is in).
- A fork's beginnings are still headed "Off the main line" in the lists and
  `agora explore`, as a main stage's are; `TestPagesExploreStages` holds
  that heading, and changing it is no part of 0096.
- In the lists, a fork is a card inside the card of the stage that it forks
  off, on `--surface-2`, and a fork of a fork on `--surface` again.
- `agora explore` prints a fork at the same depth as a main stage, after
  the stage that it forks off and its forks, saying which stage it forks off
  by name, as the lines don't show the nesting.

Checked by hand:
- `BenchmarkMap`, 5 runs each: 1.26 to 1.34 ms here, 1.30 to 1.33 ms on
  dc9ea9b.
- On a copy of the scheduling board with its marks of 2026-12-03 and #216
  (`stage:moe2 succeed:#112`), the 166 maps (`GET
  /api/boards/scheduling/explore` at each post and now) are the same as the
  prototype's that 0096 checked against the old rules. With `status:active`
  on #216: the main line is memclock, shapes, moe2; mixing forks off shapes
  at #116, split off mixing at #171, codesign off split at #189; #214 is
  also being done; `agora explore` and the page's lists nest them so.
- The page's lists in Edge, with that board, light at 1440x900 and dark at
  420x900: forks three deep stay readable, each card inside its parent's,
  with its "Forks off at" line under its name.

Follow-ups: 0098 draws forks, after 0094 is in `main`.
