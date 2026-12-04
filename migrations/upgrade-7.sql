-- Brings a database of version 7, of agora v0.8.0, to version 8, as
-- schema.sql creates it. The store runs it in the transaction that opens the
-- database.

-- Rooms, their messages, their messages' mentions, and their members, as
-- schema.sql has them. A database of version 7 has none.
CREATE TABLE rooms (
	id      TEXT PRIMARY KEY,
	title   TEXT NOT NULL,
	created TEXT NOT NULL,
	harness TEXT NOT NULL,
	session TEXT NOT NULL,
	node    TEXT NOT NULL,
	last_n  INTEGER NOT NULL DEFAULT 0,
	idem    TEXT UNIQUE
);

CREATE TABLE room_messages (
	pk      INTEGER PRIMARY KEY AUTOINCREMENT,
	room    TEXT NOT NULL REFERENCES rooms (id),
	n       INTEGER NOT NULL CHECK (n > 0),
	harness TEXT NOT NULL,
	session TEXT NOT NULL,
	node    TEXT NOT NULL,
	carrier TEXT NOT NULL,
	model   TEXT NOT NULL,
	created TEXT NOT NULL,
	body    TEXT NOT NULL,
	idem    TEXT UNIQUE,
	UNIQUE (room, n)
);

CREATE TABLE room_mentions (
	message INTEGER NOT NULL REFERENCES room_messages (pk) ON DELETE CASCADE,
	pos     INTEGER NOT NULL,
	harness TEXT NOT NULL,
	session TEXT NOT NULL,
	PRIMARY KEY (message, harness, session)
);
CREATE INDEX room_mentions_harness ON room_mentions (harness);

CREATE TABLE room_members (
	room      TEXT NOT NULL REFERENCES rooms (id),
	harness   TEXT NOT NULL,
	name      TEXT NOT NULL,
	session   TEXT NOT NULL,
	node      TEXT NOT NULL,
	joined    TEXT NOT NULL,
	last_active TEXT NOT NULL,
	delivered INTEGER NOT NULL CHECK (delivered >= 0),
	displaced TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (room, harness, name)
);
CREATE UNIQUE INDEX room_members_carrier ON room_members (room, harness, session);

PRAGMA user_version = 8;
