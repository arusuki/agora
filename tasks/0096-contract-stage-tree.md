# 0096 Explore map contract: stages as a tree

Goal: whoever takes up an earlier topic again, with a step of a new stage
that goes on from a post of an earlier one, sees that stage fork off the
one that it goes on from, at that step, instead of following the last stage
on the main line and taking now away from what is being done there. The
stages make a tree; the main line is its way to what is being done.

Starts from `main` (053e616), which has 0092 and 0093. The form was accepted
by the user on 2026-12-03, as a prototype on 0094's code (the explore map
mock's v9, outside the repository). The user chose then that the main line
and now go to the newest `active` step.

Paths: `api/explore.md`, `api/web.md`, `api/cli.md`,
`tasks/0096-contract-stage-tree.md`. No schema change and no new key of a
mark: the tree follows from `stage` and `succeed`.

Acceptance: `api/explore.md` specifies
- Stages. Every stage but the first goes on from one that began earlier:
  the stage of the first remaining origin of its way's first step that is
  in a stage that began earlier, at that origin's step; without one, the
  stage that began just before it, at that one's end. So no ring, every
  stage is reached from the first, and a board without such origins has the
  stages one after the other, as before.
- The main line ends at the stage of the last `active` step, or, without
  one, at the stage that began last, and goes back through what each goes
  on from. The others are forks.
- Ways. The main line's last stage ends as the last stage did; a stage
  before it at the exit, the step that the next one goes on from by an
  origin, or, by none, as the last one does; a fork as the last one does.
- Now is the end of the main line's way, unless paused, dropped, or done.
  A fork with an `active` step says at the end of its way that it is also
  being done (word `active`).
- `shown: way` is the origin that a stage goes on from, on the main line or
  not, and `leads` leaves out those. `<map stage>` has `main` and `from`
  (stage, step, post, or `null`); `stages` are all, in the order in which
  they began; a step's `way` is whether it is on its stage's way.

and the other contracts
- the page's lists: the main line's stages, each followed by the stages
  that fork off it, nested, each saying the step that it goes on from;
- the drawing: a fork below the stage that it goes on from, on a line of
  its own that leaves that stage; while that stage is open, a button that
  hangs on the step that it goes on from as a step would, which opens the
  fork in its place, and a click there brings the button back; a closed
  fork with an `active` step is marked;
- `agora explore`: the main line's stages, each followed by its forks, each
  saying what it goes on from.

Decided while writing, differing from the prototype or beyond it:
- The lists and `agora explore` nest a fork after the stage that it goes on
  from, as a tree; the prototype listed the stages in the order in which
  they began, with one line saying where a fork goes on from.
- While its stage is open, a fork's button hangs on the step that it goes
  on from as a step would, wherever that step is, and is folded with it;
  the prototype put it below the way's step that the step hangs below, and
  drew a fork from a beginning off the way, which has none, as a line of its
  own.
- Lines: a step joins candidates only if none of the three is on its
  stage's way, as before, when every stage was on the main line.
- What a stage goes on from is read off its way's first step, not its first
  step: on the real board the stage split begins with #176, which goes on
  from memclock and shapes, while its way begins with #180, which goes on
  from mixing.
- A step without `stage` and without origins is still in the stage that
  began last, which may now be a fork.

What follows, which the user was told, with a picture of #176, before
accepting the form: looking back at #176 to #179 of the real board, split has only #176, and nothing is `active` yet,
so the main line is memclock, then split, and shapes and mixing fork off
memclock; from #180 on, it is the chain of five stages again.

Checked by hand, with the prototype (`internal/explore` changed as above,
the page drawing forks) on a copy of the scheduling board with the marks
that were given to it on 2026-12-03, 164 posts and 5 stages, and one more
post, #216, in a sixth stage:
- Old and new rules, `GET /api/boards/scheduling/explore?at=ID` at each post
  and now, without `main` and `from`: 166 maps, 6 differ. One is #216, a
  post added in the copy, with `stage:moe2 succeed:#112`, and one is now:
  moe2 forks off shapes at #112, now stays #214, which is `active`, instead
  of moving to #216. The other four are #176 to #179, as above.
- With `status:active` on #216, taken back after: the main line is memclock,
  shapes, moe2; mixing forks off shapes at #116, split off mixing at #171,
  codesign off split at #189; #214 is also being done.
- 0093's tests on the prototype: the random boards' properties hold; the
  example "an origin two stages back" now forks, the API's shapes have
  `main` and `from`, and the drawing has the word `active`.
- The page in Edge, light at 1440x900: a fork's button opens it under the
  pointer, and a click there gives the same picture back, at the same
  screen positions. Dark at 1366x768: the whole map only. A character that the page's
  font lacks, "⑂" in the prototype's button, made every layout on zooming
  2.8 ms slower, even hidden; the button has a fork drawn instead.

Follow-ups:
- 0097 implements it in `internal/explore`, `internal/post`, the lists of
  `internal/server`, `internal/cli`, and `README.md` (stages are no longer
  only the parts of the main line). Tests that it changes, as this contract
  says: the example "an origin two stages back" of `TestTheWayToNow`, and
  the API's and the drawing's expected shapes.
- 0098 draws forks, after 0094 is in `main`. It checks that the drawing
  adds no character of its own that the page's fonts may lack, and a real
  board's titles and names for such characters too.
