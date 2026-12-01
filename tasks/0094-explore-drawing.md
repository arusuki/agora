# 0094 Explore map: the drawing

Goal: draw the map of 0093 as 0092 says and the user accepted: the main
line that itself opens, branches below the step that they came out of, and
switches that fold and unfold them, with zooming and animations.

Starts when 0093 is in `main`.

Paths: `internal/server/`, `README.md`, `tasks/0094-explore-drawing.md`.

Acceptance:
- Only `/b/BOARD/explore` has a script, one file of the pages' own, with a
  random value that differs in every answer and is in that answer's
  `Content-Security-Policy`; no other page has one, nor an inline style.
- The script is in two parts of one file: one that only computes, the
  layout and what a click changes, which doesn't touch the page and is given
  the widths of texts, and one that draws. It has no library, and uses
  neither `fetch`, `XMLHttpRequest`, `WebSocket`, `sendBeacon`, `innerHTML`,
  nor `eval`, which a test checks in the file.
- Text with markup in titles, sentences, and names is shown as text, with
  and without the script.
- Without the script, and on narrow screens, 0093's lists are there.

Changed tests: 0093's that the explore page has no script and the other
pages' headers; now it has one, and its own `Content-Security-Policy`. The
tests of the other pages stay. Also `mapPage`, with which the other tests of
the explore page look at it: it leaves the drawing's data out of what it
returns, since the data has every map that can be looked back to, and those
tests are about the lists, so `mapAnswer` looks for what a page must have in
the same; and the policy that they compare with is worked out
of the answer's own random value.

Not in the gate: `make verify` runs no JavaScript, so what the script does
with the map is checked by hand, with the results written here, at 1440x900,
1920x1080, and 1366x768, in light and dark, with a mouse, a touch screen,
and a keyboard:
- clicking anything and then the same place gives the same picture back;
- 160 random clicks, on the real board's copy and on a synthetic one of 900
  posts: no texts overlap, no line or dot lies on a text, no mark is lost;
- every origin that isn't drawn is said in words;
- nothing lies under the controls on opening a stage; 1366x768 is the mock's
  known fault, where the last row of two stages does;
- frames on opening, with their median and maximum.

The user decided on 2026-11-30 that the gate doesn't run JavaScript for now.
If that changes, it is a task of its own, and the checks above that need no
browser move into tests.

Decided here, where 0092 is silent or needs a reading:
- Looking back needs no requests and no second implementation of the map: the
  server works out the map at each post and of now, with `explore.Map`, and
  the page has them as data, each thing once and of each map only how its
  lists differ. `explore_drawing_test.go` checks field by field that each is
  the map that `explore.Map` gives. It is kept, per board, until the board's
  posts or marks change. The first view after a change takes 0.1 s for the
  mock's 150 posts, and 0.7 to 1.0 s for about 1000, on 32 cores, and the
  next ones 21 ms and 81 to 92 ms. The data has 164 KB of the page's 0.9 MB,
  and for 1000 posts 533 KB of 3.6. `drawingOf` alone, on the benchmark's kind
  of board with 150, 300, 600, 1000, 2000, and 4000 posts, the best of three:
  23, 59, 191, 462, 1706, and 6925 ms with 32 cores, 21, 69, 238, 662, 2374,
  and 9643 ms with 4, and 31, 121, 489, 1421, 5619, and 21751 ms with one. It
  grows with the square of the posts.
- The details are the lists' own, with their forms, taken from the page. "All
  that a list has is in the drawing" is read as the page's own map: at
  another post than the page's, the details have no marks and forms, and say
  that the lists have them. Not placed, left out, the marks without effect,
  and the changes are in a panel, as of the page's map. The buttons that move
  the map and that zoom it are read as both of "there are buttons for both".
- The drawing has the waiting findings as a step of the last stage, since
  the list that "waits" shows is otherwise only a panel's.
- Several types may be chosen at once, as the parameter `type` may be given
  more than once. Choosing a type that steps are of by shape dims the steps
  that aren't of it.
- In the words of a step, another step's title is shortened to the part before
  a full-width colon, if no other step has that part or it is longer than 3
  characters, so two steps may be named alike. Stages' names and sentences
  take at most two and three lines, steps' titles three.
- The address is followed, so `#23` opens the step 23, and so do a link and
  a submitted form's redirect.
- Now is marked at the step that is now, and, while the last stage is closed,
  at that stage, which is what explore.md's "shown only there" is read as.
  Findings that are in no step are found by searching and shown in panels,
  as the lists have them.

Checked by hand, on the mock's board of 150 posts with its 352 marks, and on
a synthetic one of 918 posts with 1868, served by a scratch server, in Edge.
Not on the real board's copy, which the user hasn't handed over. All of the
following ran on the script of this commit (compared with what the server
sent), with light and a window of 1440x900 unless it says otherwise, except:
the three negative controls, the versions without the fixes, and the server's
broken rules ran on earlier states of it. The keyboard that couldn't open the
details and the search that left out findings of no step were found by
reading the code, not by these checks, which then got both.

- Clicking anything twice at the same place, each step, title's end, switch,
  and a finding: 136 pairs a run at 1440x900 and 1920x1080, 119 at 1366x768,
  where 17 were off the screen or under the controls, and 132 in the one with
  60 ms by touch, where 4 were. 0 wrong, and the scale is back, in every run:
  with 750 ms between the clicks, by mouse at the three sizes in light and
  dark, and by touch at 1440x900 and 1366x768 in light and 1920x1080 in dark;
  by mouse with 150 ms and 60 ms, by touch with 60 ms, at 1440x900. The runs
  with 60 ms found faults, now fixed: findings that were still flying took
  the second click, and zooming wasn't taken back. Versions without the fixes
  fail them.
- 160 random clicks, 6 times, with the pictures at rest (motion left out): on
  the mock's board at 1440x900 (light), 1920x1080 (dark), and 1366x768
  (light), and on the synthetic one at the same sizes (light, dark, dark). No
  texts overlap, no dot and no line lies on a text, and no finding is lost.
  Mid-motion, texts may pass over each other. The checks could see it on an earlier state: with the
  spacing broken on purpose, 802 lines and 702 dots are on texts, and with
  titles on each other, 1003 texts overlap.
- Origins: of the 67 on the mock's board, 47 are lines, 2 join, 3 are on the
  main line, 3 are said as later, 7 as led to, and 5 are said already by
  another way. Of the 347 of the synthetic board, 297 are lines, 8 on the main
  line, 16 said as later, 15 as led to, and 11 said already. Each line, join,
  later, and led-to origin was found in the picture or in the words of the
  steps (one that led to may be among those that "and N more" counts). Those
  on the main line and those said already weren't looked for again: they are
  what `explore.Map` says.
- Looking back: the 151 maps that the slider reaches (each post of the mock's
  board, and now) equal the API's in their steps, findings, ways, now, and
  how many wait.
- Searching finds what the lists' Found has, for "loose" (a finding of a post
  in no step), "cap", "join", "power", and a word that nothing has: 1, 25, 7,
  12, and 0 in both.
- Nothing lies under the controls on opening a stage at 1440x900 and
  1920x1080, reduced motion. At 1366x768, the last row of the first stage does
  (six texts and dots), the mock's known fault, which has it in two stages.
- With Tab, Enter, Space, and Escape: the four stages are reached, opened,
  and closed, a step's i is reached after it and opens its details, and
  what the keyboard reaches is in the view (30 of 30 tried). Pinching,
  dragging, the wheel, and the buttons that move do what they say, and a
  drag that begins on a stage opens none.
- Frames on opening a stage, with nothing else running: median 4.2 to 8.2 ms,
  longest 8.5 to 29.0 ms.
- Forms: a mark given from the details, taken back there, and a step
  renamed, in the page's drawing, lead back to the step with the map drawn
  again.
- Markup in titles, sentences, the names of stages and types, and marks:
  `<img onerror>`, `</script>`, and `<b>` are text in the drawing, the
  details, the tip, and the types' buttons.
- 1440 pixels are drawn, 890 in lists, 1000 drawn again; `view=lists` has no
  script, and the page without scripts is the lists.
- The server's part, 39 rules broken one at a time in a copy: the tests fail
  for 38. The other is an error that can't come, as the maps are at posts
  that are there. The script's rules weren't broken in this way. A script and
  a style put into the lists of the final page are noticed by the tests.
- The new tests, and the changed ones, copied onto the merge base, fail there:
  they don't build.

Follow-ups: the hand checks on the copy of the real board that the user
makes. A test of the script that runs it, if the gate runs JavaScript.
