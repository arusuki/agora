# 0098 Explore map: forks in the drawing

Goal: the drawing shows the stages as the tree that 0096 made of them: a
fork below the stage that it goes on from, on a line of its own, and, while
that stage is open, a button on the step that it goes on from, which opens
it in its place.

Starts from `main` (52f725b), which has 0094, 0096, and 0097. The form was
accepted by the user on 2026-12-03, as a prototype (the explore map mock's
v9, outside the repository); where 0096 decided otherwise, 0096 counts.

Paths: `internal/server/explore_drawing.go`,
`internal/server/explore_drawing_test.go`,
`internal/server/static/explore.js`, `internal/server/static/style.css`
(the drawing's rules only), `tasks/0098-explore-forks.md`. No change of
`api/`, of the schema, or of the lists.

Acceptance, as `api/web.md` and `api/explore.md` of 0096 say:
- The drawing's stages have `main` and `from` (the stage, the step, and the
  post, if any), as `explore.Map` gives them.
- The main line has the main line's stages only. A fork is below the stage
  that it goes on from, on a line of its own that leaves that stage, below
  everything that is drawn above it, and opens as a stage does, along its
  own line. So do forks of forks.
- While the stage that it goes on from is open, a fork is a button that
  hangs on the step that it goes on from as a step would, after what hangs
  there, and is folded with it: on a step of the way, on one beside it, and
  on a beginning off it. A click on the button opens the fork in its place;
  a click there brings the button back, at the same places on the screen.
- A closed fork with an `active` step is marked as being done, as its button
  is.
- The fork in the button is drawn, never a character: the drawing's own
  files have no character outside ASCII but those that a test lists.

New tests, which don't build on 52f725b (`drawnFrom`, `Main`, and `From`
don't exist there): `TestDrawingForks` and `TestDrawingCharacters`. With
this task's `explore_drawing.go` and 52f725b's script, `TestDrawingForks`
fails, as the script doesn't look for the words that mark a fork.

Changed tests: `TestDrawingIsTheMaps`. Its `differs` also compares `main` and
`from` with `explore.Map`'s, and its random boards must have forks and a
stage that goes on from another by no origin, which they have.

`TestDrawingCharacters`: every character outside ASCII in `explore.js`,
`style.css`, and `explore.html` is in a list, each with what it is for, in
three groups. Shown in the drawing's texts: `…` and `−`, which Segoe UI and
Microsoft YaHei have. Shown in the page around the drawing, in HTML, as the
page had them when 0094 was measured: `×`, `’`, `▶`, `❚`, `·`, the arrows,
`▸`, `▾`, and `🖼`. Never shown, only looked for in what people wrote: the
full-width colon and the punctuation that stays with the word before it. The
list is what 52f725b's files have. A character that isn't in it fails the
test with its file and line, and the hint to draw it or measure zooming with
it first. With the prototype's way, `'⑂ ' +` before the button's name, it
fails:

    --- FAIL: TestDrawingCharacters (0.00s)
        explore_drawing_test.go:659: static/explore.js:262 has '⑂' (U+2442), which the page's fonts may lack: draw it instead, or measure zooming with it first

Decided here, where 0096 is silent or needs a reading:
- The button looks like the "N more" of 0094: the fork drawn as a path, the
  fork's name, cut to 240 pixels, and, after it, the findings of the fork
  and of its own forks as dots, as "N more" has those that it hides, so that
  no finding is lost while a fork is a button. A step's folded row has those
  of the buttons on it, too, as they fold with it.
- A step that only buttons hang on has no switch: a switch is for a step
  that steps hang on, and says how many steps it hides. A button on a step
  beside the way without one goes on from the end of the step's title, as a
  switch would.
- While the stage that it goes on from is open, a fork is its button only,
  and folded with its step, it isn't drawn at all; the prototype drew it as a
  line of its own then. The forks of a fork that is a button aren't drawn
  either; their findings are among the button's.
- "At the place of the button" is read as under the pointer: the fork's
  stage comes to where the button was clicked, at the same scale, and a click
  on it puts the button back where it was. A fork opened otherwise, by a
  click on its stage, closes as any stage does. Any other click, looking
  back, "Close all", and going to a step forget where the button was.
- A fork's line leaves its stage on the right, goes down beside the stage's
  findings, and then right to the fork. The forks are placed from the main
  line's end back, so those of a stage are below those of the stages after
  it, whose lines go down to the right of its own. In the first order, from
  the main line's beginning, the random clicks found the lines of a later
  stage's forks crossing the texts of an earlier stage's open fork.
- Marked as being done: a dashed ring in the accent color on the fork's
  stage, and a dashed border on its button. The script reads it off the
  words at the end of the fork's way, "also being done", which the server
  gives, so it works nothing out; `TestDrawingForks` holds the script to
  that phrase.
- A fork's line and way are drawn thinner than the main line's.

Not in the gate: `make verify` runs no JavaScript, so the drawing was checked
by hand, in headless Edge on Windows, with the script of this commit, on two
copies served by scratch servers:
- the scheduling board's copy of 0096 and 0097, with its marks of
  2026-12-03 and #216 (`stage:moe2 succeed:#112`): moe2 forks off shapes at
  #112. With `status:active` on #216, taken back after, the main line is
  memclock, shapes, moe2, and mixing forks off shapes at #116, split off
  mixing at #171, and codesign, also being done, off split at #189.
- a board of 47 posts made for it, with 9 forks: off steps of the way with
  and without steps beside them, off steps beside the way with and without
  steps on them, off a beginning off the way, two at one step, deep in a
  stage of 36 steps, a fork of a fork, and one that is also being done.

Checked by hand:
- Each fork's button, clicked with the mouse and then again at the same
  place, with the stages down to it opened by their buttons: the fork opens,
  and the second click gives the same picture back, every thing at the same
  place on the screen to a pixel, and the same state. Real board: 1 of 1
  without `active`, 3 of 3 with it, at 1440x900 light and 1366x768 dark; 2 of
  2 looking back at #176, where shapes and mixing fork off memclock. Made
  board: 9 of 9, at both. 0 wrong.
- 160 random clicks, with motion left out, a third of them on fork buttons
  when one is there, and after each: no texts overlap, no line and no dot
  lies on a text, and no finding of a step is lost. Real board with
  `active` at 1440x900 light and 1366x768 dark, without it at both, and the
  made board at both: 0 faults in each of the six runs, with 4 to 14 clicks
  on fork buttons, 1 to 17 on switches, 32 to 63 on steps, 34 to 102 on
  stages, and 10 to 46 on findings, the rest showing the whole map. An
  earlier state of the script failed it, which shows that it can: lines of
  forks through the texts of other forks, 37 and 49 in two runs, now fixed.
- Folding the step that a button hangs on hides the button, and its fork's
  finding goes into the folded row by the switch; unfolding brings both
  back.
- With the keyboard: Enter on a button opens its fork, and Enter on the
  fork's stage brings the button back; Tab reaches the buttons.
- Zooming and opening, against 52f725b's drawing on the same copy (with
  `active`, which 52f725b draws on one line), at 1440x900, 40 steps of the
  wheel, three runs each: per layout, the whole map 4.3 to 4.7 ms on
  52f725b and 3.9 to 5.3 ms here; with shapes open, and a fork's button
  shown, 1.4 to 1.5 ms and 0.9 to 1.3 ms. A traced open, a fork opened and
  back (on 52f725b a switch folded and back), ten zoom steps, and closing:
  layout 438 to 458 ms and 475 to 477 ms, paint 388 to 424 ms and 432 to 455
  ms. The same, within what runs differ by. The check can see the fault: a
  text "⑂ fork" put into the drawing makes each layout 2.8 to 3.2 ms slower
  (7.2 and 4.2 ms), and 0.4 to 0.8 ms once it is hidden again. The play
  button's "▶", which the fonts lack too, but which is in HTML, not in the
  drawing, makes none: without `active`, with ">" instead, 4.4 to 4.6 and
  1.6 ms, and 4.5 to 4.7 and 1.7 ms with it.
- The real board's titles and names: its stages' names and sentences, its
  steps' titles and sentences, its findings' names and sentences, its types'
  names, and its 165 posts' headings and authors have, outside ASCII, only
  `×–—’…≈`, all of which Segoe UI and Microsoft YaHei have, as their files
  in `C:\Windows\Fonts` say (read by a script of the hand checks). So none
  would make the drawing look for another font.
- The server's part, 8 rules broken one at a time in a copy (`main` and
  `from` left out, turned, or taken from elsewhere): the tests fail for all.

Follow-ups: a test of the script that runs it, if the gate runs JavaScript.
