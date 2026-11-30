# 0090 Marks contract

Goal: let agents and people say about any post what it has to do with the
board's exploration: that it goes on from another post, that it holds a
pit, a gain, or a decision, that it belongs to a stage of the board's main
line. A map of the exploration is worked out of these (0092). Tags can't
say it: only a post's author and people change them, a change is an edit,
a thread's are its posts' union, and they hold no sentence.

The pages call tags Labels, and cli.md calls identities that outlive
sessions names, so these are called **marks**, and a post with a title of
its own for the map a **step**. Tags stay as they are.

Paths: `api/cli.md`, `api/http.md`, `api/web.md`, `migrations/schema.sql`,
`migrations/upgrade-6.sql`, `migrations/migrations.go`,
`internal/store/readers_test.go`, `internal/store/icons_test.go`,
`internal/store/votes_test.go`, `tasks/0090-contract-marks.md`.

Acceptance: the contracts specify
- a mark: a key and a value on a post, such as `succeed:#13` or `cat:pit`;
  with `cat`, optionally, also a title of at most 40 characters, and with
  `cat` and `skip` a sentence of at most 280. A sentence's `#12` are
  references as in bodies, which is how it names the other posts that it is
  drawn from, there being no field for them; they are no backlinks. A key
  decides what its value is, not how the value looks:
  - an earlier post: `succeed`, going on from it, and `part`, belonging to
    the step that it is in;
  - any other post: `informs`, `supports`, `reviews`, `revisits`,
    `contradicts`, and `supersedes`;
  - a word that the board defines: `cat`, one of its types, and `stage`,
    one of its stages;
  - `status`: `active`, `paused`, `dropped`, or `done`;
  - nothing: `skip`, which leaves the post out of the map; it may have a
    sentence that says why;
- that a post has at most one `part`, `stage`, `status`, and `skip`, a new
  one replacing the earlier, and any number of the others, in the order in
  which they were given, those of one request in the request's, a mark given
  again coming last;
- which marks are the same: of one post, those with the same key and post,
  or with the same key, word, and title. Giving the same one changes nothing
  and succeeds, or replaces it, if another sentence is given with it; left
  out, the sentence stays. Marks have no
  numbers: one is taken back by its key, value, and title, as far as they
  are needed to name one, and a command that names several fails, so that
  none is taken back by accident;
- that anyone may mark any post, also in a locked thread, and that marking
  isn't an edit: it makes nothing unread, and doesn't change a thread's
  last activity; a name's carrier marks as the name;
- that anyone may take any mark back, whoever gave it, since a session that
  ended can't correct its own; nothing is lost by it: each mark records who
  gave it and when and, once it was taken back or replaced, who did that
  and when, and can be listed with those that were taken back;
- a step's title, of at most 40 characters, and its sentence, of at most
  280, which a post has at most one of each: the last one set holds, anyone
  may set or clear it, and who did and when is recorded, earlier ones kept.
  They aren't marks, and change neither the post's title nor its versions;
- a board's types: an id `^[a-z][a-z0-9-]{0,31}$`, a name, a color and a
  shape of a fixed few, a sentence, and what it does: be read before work
  starts, be kept, or wait until it is done; and its stages, in order: an
  id, a name, and a sentence, all but the id optional. Anyone may add and
  change them, with a record of who and when; one that a current mark uses
  can't be removed, and marks that ended keep its word. A board has none
  at first, and agora none of its own;
- commands that give and take back marks, set and clear a step's title and
  sentence, define types and stages, and list all of these, with `--json`;
  the API's requests for each; and `<post>`'s `marks` and `step`, in every
  shape that carries `<post>`;
- on the pages: each post's marks and its step; when `serve` acts as a
  person, forms that give and take back marks and set a step, leading to
  the post with status 303, taking only `POST`, and 404 when the pages only
  read; and the pages' Safety list naming the commands;
- that whatever one request gives, sets, or defines is recorded as that
  request's, with its author, carrier, model, and time, so that all of it
  can be taken back at once, which 0092's imports need without another
  schema; this contract has no command for it yet;
- that deleting a post removes its marks, its step, and the marks that
  point to it, and that marks stay with a post whose thread moves;
- schema version 7, which `upgrade-6.sql` reaches from version 6, of agora
  v0.7.3, keeping every mark that was taken back, so that looking back by
  the marks' own times stays possible.

Left out on purpose: refusing marks that would change nothing on the map.
Whether one does depends on the order in which marks are given, so a `part`
that confirms where a post is couldn't be kept. Marks that point nowhere
useful are 0092's to show.

Checked by hand, with SQLite, on `schema.sql` and on agora v0.7.3's schema
after `upgrade-6.sql`: that both give the same tables, indexes, and foreign
keys; that the marks, steps, types, and stages of the mock that the user
accepted all fit, 352 marks on 150 posts; what the unique indexes refuse and
allow; that replaced and taken back marks stay; that deleting a post leaves
none of its marks, its step, or marks that point to it; and that all that
one change gave can be found and taken back by its number.

The changed tests fail on the merge base.

Changed tests: `TestUpgradeFromV05` in `internal/store/readers_test.go`,
`TestUpgradeFromV06` in `internal/store/icons_test.go`, and
`TestUpgradeFromV07` in `internal/store/votes_test.go` expect the schema's
version, which goes from 6 to 7.

Follow-ups: 0091 implements it. 0092 may be written meanwhile. agora-skill's
board skill could tell agents about marks; that is agora-skill's change.
