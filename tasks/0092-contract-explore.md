# 0092 Explore map contract

Goal: a page per board that shows whoever opens it the way that led here,
and lets them find quickly the pits that were stepped in: one main line,
whose stages open to the steps on the way to now and to what was tried
beside it, worked out live from posts and marks (0090), so that there is
no document to keep up to date. Agents read the same as data.

Starts when 0090 is in `main`; needs none of 0091's code. The form was
accepted by the user on 2026-11-30, as a mock. It replaces the maps of the
branches 0087 and 0088, which were documents that somebody submitted; those
were never in `main`, and nothing of them is used.

Paths: `api/explore.md`, `api/cli.md`, `api/http.md`, `api/web.md`,
`tasks/0092-contract-explore.md`. The schema is 0090's.

Acceptance: `api/explore.md` specifies how the map follows from a board's
posts, in the order of their ids, and its marks:
- Steps. A post is a step if it has a step's title. A thread's root without
  one is a step too, shown as not named yet under its title, if it has a
  `succeed` to a post that is in a step and no `part` that puts it into
  one. Replies without a step's title never are. So steps grow with
  threads at most, not with replies.
- Posts that aren't steps belong to the step that their `part`'s post is
  in; else to the step of their thread that began last; else to the step
  that earlier posts of the thread were put in; else to the one that the
  first of their own `succeed` that is in one points into. Those that belong
  nowhere are listed as not placed, those with `skip` as left out, with the
  reason.
- Origins. A step's are the steps that its first post's `succeed` marks
  point into, each at the latest post that they name there, without those
  that begin with a later post: so no marks can make a ring. A step with a
  title that has neither `succeed` nor `stage` goes on from the last post
  before it of the step that it would be in without the title; no mark is
  written for that.
- An origin is said already, and not repeated, only if another way leads to
  the step that left that origin at the named post or later. One that left
  it earlier doesn't know what came after.
- Stages. A step's is its `stage`, else its first origin's, else the latest
  one begun, or one without a name on a board without stages. `stage` and
  `status` count on a step's first post; elsewhere, also once a title was
  cleared, they have no effect, and are listed as such. Neither makes a post
  a step.
- Lines. A step hangs on the one of its remaining origins in its stage that
  no other of them comes from; of several, on the one whose `succeed` was
  given first. The others are drawn as joining it if they are ends, hang on
  one step, and are off the way to now; else they are said in words.
- The way to now. It ends at the newest step that comes from the latest
  step that is `active` in the last stage, that one included, without
  paused and dropped ones, or, if none is active, at the stage's last step.
  From there it goes back along the lines, and from each stage's first step
  on it through that step's origin in the stage before; without one, it
  ends in that stage as it does in the last. Everything else hangs below
  the step that it came out of; a step that came out of none stands below,
  without a line.
- Now. What is being done is the way's end, and only that is shown so, or,
  while the last stage is closed, that stage; `status:active` stays as it
  was given, and isn't shown.
- Words, for what lines don't show: also leads to, goes on from, also goes
  on from with the post, also uses, for a `succeed` amid a step, which is
  no origin and draws no line, begins anew, and what it informs, paused,
  dropped, not named yet.
- Findings. A `cat` mark without a title on a step's first post is the
  step's own type. Every other `cat` is one of its step's findings, under
  its title or, without one, its post's title or first line. Findings of a
  type that waits are also listed at now until they are taken back.
- Looking back goes by posts' times: the board as it was when a post was
  written, with the marks of now on the posts of then, and what came of a
  step only from its last post on.

The other contracts specify
- commands that print the map, with `--json` in full, and the findings of a
  type with the steps that they are in, for agents to read before they
  start something; and the API's requests for them;
- exporting: a document of the board's types, stages, marks, and steps'
  titles and sentences, which, imported into a board with the same posts,
  gives the same map;
- importing: a check that says what would change and writes nothing; what
  the board has already is left alone; what somebody took back isn't
  brought back, nor what somebody added removed; all of it in the name of
  who imports, or, if any of it can't be, none; and taking an import back,
  which removes what it added and nobody changed since;
- `/b/BOARD/explore`, which the board's pages link to as Map: what it shows
  (the main line with its stages, each opening to its part of the way to
  now; the rest below the step that it came from; a switch at each split
  that folds and unfolds what is after it; a click on a name shows its
  findings, and on its i its details with its posts; choosing types, searching,
  and looking back), that a click on the same place takes a click back, that
  what was clicked stays under the pointer, zooming and moving, reduced
  motion, and dark; its own words in English, as the other pages', unless
  the user says otherwise, as the mock's are in Chinese;
- what it shows without scripts and on narrow screens: the same, as nested
  lists that open and close, with every link;
- when `serve` acts as a person, forms there that give and take back marks,
  set a step's title and sentence, and take an import back, as 0090's;
- the pages' Safety: pages run no scripts, but for `/b/BOARD/explore`, which
  runs one of the pages' own files, carrying a random value that each answer
  gets anew; it sends no requests, writes nothing, and loads nothing from
  other origins; what people wrote is shown as text.

Decided while writing, differing from the mock or beyond what is above:
- `done` is like `paused` and `dropped`: a step with it doesn't end the way
  to now in place of what is `active`, and the way's end isn't now if it is.
  The real board has no `done`, so its map stays.
- A step with a title goes on from where it would be without it also if its
  `succeed` marks all point to posts that are in no step, rather than being
  cut off by a mark that names nothing.
- A step joins each other candidate that may be joined, not all or none.
- `also leads to` is left out only for the first step of the next stage's
  way; the mock left it out for any step of that way, and so showed some
  origins nowhere.
- No origin can begin with a later post, as `succeed` and `part` point to
  earlier ones, so `api/explore.md` says that instead of leaving them out.
- Looking back is at a post, by ids, which are in the order of the posts'
  times whatever the clock did.
- A `cat` on a post that is in no step is a finding too, of none.
- Marks without effect are all listed, also others than `stage` and
  `status`, and refused nowhere.
- The map's words are data, a kind with the steps, in `<map>`; their English
  is the pages'.
- An import keeps what the board has, withholds what it had, adds the rest,
  and with `--again` what it withholds, as after taking the import back.
  Withholding isn't refusing; a post that the board lacks is.
- The schema can't tell an import from another change, so every change that
  only added can be taken back, and no other: taking back a rename would
  delete the step. `agora explore changes` lists those that can.
- Forms on the map have addresses of their own, which lead back to it.
- At less than 900 pixels, and with `view=lists`, the map is in lists.

Checked by hand, with a reference implementation in Python that follows
`api/explore.md` sentence by sentence, outside the repository, and with the
accepted mock's own graph, read from its page:
- On the real board's 150 posts and 352 marks, all 54 steps are the same in
  their posts, whether they are named, origins, remaining origins, stage,
  what they hang on and join, whether they are on the way, status, types,
  findings, uses, relations, and all 25 words with the steps and posts that
  they name, as are the stages, their ways, and their other beginnings. 143
  posts are in steps, #186 and #188 not placed, 5 left out; no mark is
  without effect; now is #191.
- On 300 boards of random marks on these posts, the two are the same in all
  of that once the reference has the mock's rules on joining, on `leads`,
  and on marks that name nothing, instead of the ones above.
- On 6000 random boards, 88612 steps: every post is in one step, not placed,
  or left out; no ring; every step is on its stage's way or reached from a
  beginning; every remaining origin is shown exactly as `shown` says, and
  none also by `leads`; leaving out a mark without effect changes nothing
  else (which found two mistakes in the rules, mended since); the order of
  marks of different posts doesn't matter; naming a post amid a step lets it
  go on from that step; looking back, posts are in the steps, and steps have
  the origins, stages, and lines, that they have now.
- Exporting, importing, importing again, importing after things were taken
  back or changed, taking an import back with another's mark on one of its
  types, and importing again after that, on rows as 0090's schema has them,
  and 400 boards with marks taken back at random.

Follow-ups: 0093 and 0094 implement it.
