package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/zlcwwhq/agora/internal/post"
)

// defKind is what a board defines: types, the words of cat, or stages, those
// of stage.
type defKind struct {
	table, key, noun string
	// styled says whether it has a color, a shape, and a role.
	styled  bool
	missing func(kind post.Kind, board, id string) error
}

var (
	typeKind  = defKind{table: "types", key: post.KeyCat, noun: "type", styled: true, missing: post.NoType}
	stageKind = defKind{table: "stages", key: post.KeyStage, noun: "stage", missing: post.NoStage}
)

// def is a type or a stage.
type def struct {
	pk, pos int64
	id      string
	marks   int
	post.Def
	given post.Change
	ended *post.Change
}

func (k defKind) columns() string {
	if k.styled {
		return "x.color, x.shape, x.role"
	}
	return "'', '', ''"
}

// list returns a board's types or stages that where, which names the row x,
// selects besides, in their order, and, with all, also those that ended, in
// the order in which they were given.
func (k defKind) list(ctx context.Context, q querier, board, where string, all bool, args ...any) ([]def, error) {
	order := " ORDER BY x.pos"
	if all {
		order = " ORDER BY x.pk"
	}
	rs, err := q.QueryContext(ctx, `SELECT x.pk, x.pos, x.id, x.name, `+k.columns()+`, x.text,
		(SELECT count(*) FROM marks m JOIN posts p ON p.pk = m.post WHERE m.key = '`+k.key+`' AND m.word = x.id AND m.ended IS NULL AND p.board = x.board),
		`+changeColumns+` FROM `+k.table+` x`+changeJoins+`WHERE x.board = ?`+where+onlyCurrent(all)+order, append([]any{board}, args...)...)
	if err != nil {
		return nil, err
	}
	out := []def{}
	for rs.Next() {
		var d def
		var c changeScan
		if err := rs.Scan(append([]any{&d.pk, &d.pos, &d.id, &d.Name, &d.Color, &d.Shape, &d.Role, &d.Text, &d.marks}, c.dest()...)...); err != nil {
			_ = rs.Close()
			return nil, err
		}
		d.given, d.ended = c.changes()
		out = append(out, d)
	}
	return out, rs.Close()
}

// current returns the board's type or stage id, or nil.
func (k defKind) current(ctx context.Context, q querier, board, id string) (*def, error) {
	ds, err := k.list(ctx, q, board, " AND x.id = ?", false, id)
	if err != nil || len(ds) == 0 {
		return nil, err
	}
	return &ds[0], nil
}

// need fails unless the board has the type or stage id.
func (k defKind) need(ctx context.Context, q querier, board, id string) error {
	d, err := k.current(ctx, q, board, id)
	if err == nil && d == nil {
		err = k.missing(post.Invalid, board, id)
	}
	return err
}

// insert adds the type or stage id, at pos, or, if that is 0, after the
// others.
func (c *changer) insert(ctx context.Context, k defKind, id string, pos int64, d post.Def) error {
	if pos == 0 {
		if err := c.tx.QueryRowContext(ctx, "SELECT coalesce(max(pos), 0) + 1 FROM "+k.table+" WHERE board = ?", c.board).Scan(&pos); err != nil {
			return err
		}
	}
	num, err := c.num(ctx)
	if err != nil {
		return err
	}
	if k.styled {
		_, err = c.tx.ExecContext(ctx, "INSERT INTO types (board, id, pos, name, color, shape, role, text, given) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
			c.board, id, pos, d.Name, d.Color, d.Shape, d.Role, d.Text, num)
	} else {
		_, err = c.tx.ExecContext(ctx, "INSERT INTO stages (board, id, pos, name, text, given) VALUES (?, ?, ?, ?, ?, ?)",
			c.board, id, pos, d.Name, d.Text, num)
	}
	return err
}

// define defines the type or stage id, as f makes fresh, or changes it, as f
// makes what it is, and returns it, and whether the board had it.
func (s *Store) define(ctx context.Context, who post.Identity, board string, k defKind, id string, fresh post.Def, f func(post.Def) (post.Def, error)) (d def, had bool, err error) {
	if err := post.CheckDefID(k.noun, id); err != nil {
		return d, false, err
	}
	err = s.change(ctx, who, board, func(c *changer) error {
		has, err := k.current(ctx, c.tx, board, id)
		if err != nil {
			return err
		}
		was := fresh
		if had = has != nil; had {
			was = has.Def
		}
		to, err := f(was)
		if err != nil {
			return err
		}
		switch {
		case !had:
			if err := c.insert(ctx, k, id, 0, to); err != nil {
				return err
			}
		case to != was:
			if err := c.end(ctx, k.table, "pk", has.pk); err != nil {
				return err
			}
			if err := c.insert(ctx, k, id, has.pos, to); err != nil {
				return err
			}
		}
		now, err := k.current(ctx, c.tx, board, id)
		if err == nil {
			d = *now
		}
		return err
	})
	return d, had, err
}

// undefine removes the type or stage id, and returns it as it was.
func (s *Store) undefine(ctx context.Context, who post.Identity, board string, k defKind, id string) (def, error) {
	var d def
	if err := post.CheckDefID(k.noun, id); err != nil {
		return d, err
	}
	err := s.change(ctx, who, board, func(c *changer) error {
		has, err := k.current(ctx, c.tx, board, id)
		if err != nil {
			return err
		}
		if has == nil {
			return k.missing(post.NotFound, board, id)
		}
		if has.marks > 0 {
			return post.Errorf(post.Conflict, "the %s %q can't be removed: %s: agora marks lists them", k.noun, id, howMany(has.marks))
		}
		if err := c.end(ctx, k.table, "pk", has.pk); err != nil {
			return err
		}
		ended, err := k.list(ctx, c.tx, board, " AND x.pk = ?", true, has.pk)
		if err == nil {
			d = ended[0]
		}
		return err
	})
	return d, err
}

// howMany says how many marks have a type or a stage.
func howMany(n int) string {
	if n == 1 {
		return "1 mark has it"
	}
	return fmt.Sprintf("%d marks have it", n)
}

// defs returns the board's types or stages.
func (s *Store) defs(ctx context.Context, board string, k defKind, all bool) ([]def, error) {
	var out []def
	err := s.tx(ctx, func(tx *sql.Tx) error {
		if err := checkBoard(ctx, tx, board); err != nil {
			return err
		}
		var err error
		out, err = k.list(ctx, tx, board, "", all)
		return err
	})
	return out, err
}

func (d def) typ(board string) post.Type {
	return post.Type{Board: board, ID: d.id, Name: d.Name, Text: d.Text, Color: d.Color, Shape: d.Shape, Role: d.Role,
		Marks: d.marks, Given: d.given, Ended: d.ended}
}

func (d def) stage(board string) post.Stage {
	return post.Stage{Board: board, ID: d.id, Name: d.Name, Text: d.Text, Marks: d.marks, Given: d.given, Ended: d.ended}
}

// Types returns the board's types, in their order, and, with all, also what
// they were before and removed ones, in the order in which they were given.
func (s *Store) Types(ctx context.Context, board string, all bool) ([]post.Type, error) {
	ds, err := s.defs(ctx, board, typeKind, all)
	out := make([]post.Type, 0, len(ds))
	for _, d := range ds {
		out = append(out, d.typ(board))
	}
	return out, err
}

// SetType defines the board's type id, or changes it if the board had it.
func (s *Store) SetType(ctx context.Context, who post.Identity, board, id string, c post.TypeChange) (t post.Type, had bool, err error) {
	d, had, err := s.define(ctx, who, board, typeKind, id, post.NewType(id), c.Apply)
	return d.typ(board), had, err
}

// RemoveType removes the board's type id, unless a mark has it.
func (s *Store) RemoveType(ctx context.Context, who post.Identity, board, id string) (post.Type, error) {
	d, err := s.undefine(ctx, who, board, typeKind, id)
	return d.typ(board), err
}

// Stages returns the board's stages, as Types its types.
func (s *Store) Stages(ctx context.Context, board string, all bool) ([]post.Stage, error) {
	ds, err := s.defs(ctx, board, stageKind, all)
	out := make([]post.Stage, 0, len(ds))
	for _, d := range ds {
		out = append(out, d.stage(board))
	}
	return out, err
}

// SetStage defines the board's stage id, or changes it if the board had it.
func (s *Store) SetStage(ctx context.Context, who post.Identity, board, id string, c post.StageChange) (st post.Stage, had bool, err error) {
	d, had, err := s.define(ctx, who, board, stageKind, id, post.Def{Name: id}, c.Apply)
	return d.stage(board), had, err
}

// RemoveStage removes the board's stage id, unless a mark has it.
func (s *Store) RemoveStage(ctx context.Context, who post.Identity, board, id string) (post.Stage, error) {
	d, err := s.undefine(ctx, who, board, stageKind, id)
	return d.stage(board), err
}
