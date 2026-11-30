-- Brings a database of version 6, of agora v0.7.3, to version 7, as
-- schema.sql creates it. The store runs it in the transaction that opens the
-- database.

-- Changes, marks, steps, types, and stages, as schema.sql has them. A board
-- of version 6 has none.
CREATE TABLE changes (
	id      INTEGER PRIMARY KEY AUTOINCREMENT,
	board   TEXT NOT NULL REFERENCES boards (id),
	created TEXT NOT NULL,
	harness TEXT NOT NULL,
	session TEXT NOT NULL,
	node    TEXT NOT NULL,
	carrier TEXT NOT NULL,
	model   TEXT NOT NULL
);

CREATE TABLE marks (
	id     INTEGER PRIMARY KEY AUTOINCREMENT,
	post   INTEGER NOT NULL REFERENCES posts (pk) ON DELETE CASCADE,
	key    TEXT NOT NULL,
	target INTEGER REFERENCES posts (pk) ON DELETE CASCADE,
	word   TEXT NOT NULL,
	title  TEXT NOT NULL,
	text   TEXT NOT NULL,
	given  INTEGER NOT NULL REFERENCES changes (id),
	ended  INTEGER REFERENCES changes (id),
	CHECK (target IS NULL OR (word = '' AND title = ''))
);
CREATE UNIQUE INDEX marks_to ON marks (post, key, target) WHERE ended IS NULL AND target IS NOT NULL;
CREATE UNIQUE INDEX marks_word ON marks (post, key, word, title) WHERE ended IS NULL AND target IS NULL;
CREATE UNIQUE INDEX marks_one ON marks (post, key) WHERE ended IS NULL AND key IN ('part', 'stage', 'status', 'skip');
CREATE INDEX marks_post ON marks (post);
CREATE INDEX marks_target ON marks (target);
CREATE INDEX marks_used ON marks (key, word) WHERE ended IS NULL;
CREATE INDEX marks_given ON marks (given);
CREATE INDEX marks_ended ON marks (ended);

CREATE TABLE steps (
	id    INTEGER PRIMARY KEY AUTOINCREMENT,
	post  INTEGER NOT NULL REFERENCES posts (pk) ON DELETE CASCADE,
	title TEXT NOT NULL,
	text  TEXT NOT NULL,
	given INTEGER NOT NULL REFERENCES changes (id),
	ended INTEGER REFERENCES changes (id)
);
CREATE UNIQUE INDEX steps_now ON steps (post) WHERE ended IS NULL;
CREATE INDEX steps_post ON steps (post);
CREATE INDEX steps_given ON steps (given);
CREATE INDEX steps_ended ON steps (ended);

CREATE TABLE types (
	pk    INTEGER PRIMARY KEY AUTOINCREMENT,
	board TEXT NOT NULL REFERENCES boards (id),
	id    TEXT NOT NULL,
	pos   INTEGER NOT NULL,
	name  TEXT NOT NULL,
	color TEXT NOT NULL,
	shape TEXT NOT NULL,
	role  TEXT NOT NULL,
	text  TEXT NOT NULL,
	given INTEGER NOT NULL REFERENCES changes (id),
	ended INTEGER REFERENCES changes (id)
);
CREATE UNIQUE INDEX types_now ON types (board, id) WHERE ended IS NULL;
CREATE INDEX types_given ON types (given);
CREATE INDEX types_ended ON types (ended);

CREATE TABLE stages (
	pk    INTEGER PRIMARY KEY AUTOINCREMENT,
	board TEXT NOT NULL REFERENCES boards (id),
	id    TEXT NOT NULL,
	pos   INTEGER NOT NULL,
	name  TEXT NOT NULL,
	text  TEXT NOT NULL,
	given INTEGER NOT NULL REFERENCES changes (id),
	ended INTEGER REFERENCES changes (id)
);
CREATE UNIQUE INDEX stages_now ON stages (board, id) WHERE ended IS NULL;
CREATE INDEX stages_given ON stages (given);
CREATE INDEX stages_ended ON stages (ended);

PRAGMA user_version = 7;
