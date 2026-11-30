package store

import (
	"context"
	"database/sql"

	"github.com/zlcwwhq/agora/internal/post"
)

// steps returns the steps of a board that where, which names the row x,
// selects, by post, those of a post in the order in which they were set,
// with their keys, and, with all, also those that ended.
func steps(ctx context.Context, q querier, board, where string, all bool, args ...any) ([]post.Step, []int64, error) {
	out, keys, err := bareSteps(ctx, q, where, all, args...)
	if err != nil {
		return nil, nil, err
	}
	for i := range out {
		if out[i].Refs, err = refsIn(ctx, q, board, out[i].Post, out[i].Text); err != nil {
			return nil, nil, err
		}
	}
	return out, keys, nil
}

// bareSteps is steps without their Refs.
func bareSteps(ctx context.Context, q querier, where string, all bool, args ...any) ([]post.Step, []int64, error) {
	rs, err := q.QueryContext(ctx, `SELECT x.id, p.n, x.title, x.text, `+changeColumns+`
		FROM steps x JOIN posts p ON p.pk = x.post`+changeJoins+`
		WHERE `+where+onlyCurrent(all)+` ORDER BY p.n, x.id`, args...)
	if err != nil {
		return nil, nil, err
	}
	out, keys := []post.Step{}, []int64{}
	for rs.Next() {
		var st post.Step
		var c changeScan
		var key int64
		if err := rs.Scan(append([]any{&key, &st.Post, &st.Title, &st.Text}, c.dest()...)...); err != nil {
			_ = rs.Close()
			return nil, nil, err
		}
		st.Given, st.Ended = c.changes()
		out, keys = append(out, st), append(keys, key)
	}
	return out, keys, rs.Close()
}

// step returns the step of the post whose key is pk, or nil.
func step(ctx context.Context, q querier, board string, pk int64) (*post.Step, error) {
	st, _, err := stepRow(ctx, q, board, pk)
	return st, err
}

// stepRow is step, with the key of the step's row.
func stepRow(ctx context.Context, q querier, board string, pk int64) (*post.Step, int64, error) {
	sts, keys, err := steps(ctx, q, board, "x.post = ?", false, pk)
	if err != nil || len(sts) == 0 {
		return nil, 0, err
	}
	return &sts[0], keys[0], nil
}

// Step returns a post's step.
func (s *Store) Step(ctx context.Context, board string, id int64) (post.Stepped, error) {
	out := post.Stepped{ID: id}
	err := s.tx(ctx, func(tx *sql.Tx) error {
		if err := checkBoard(ctx, tx, board); err != nil {
			return err
		}
		pk, thread, err := postKeys(ctx, tx, board, id)
		if err != nil {
			return err
		}
		out.Thread = thread
		out.Step, err = step(ctx, tx, board, pk)
		return err
	})
	return out, err
}

// Steps returns the board's steps, by post, and, with all, also those that
// ended.
func (s *Store) Steps(ctx context.Context, board string, all bool) ([]post.Step, error) {
	var out []post.Step
	err := s.tx(ctx, func(tx *sql.Tx) error {
		if err := checkBoard(ctx, tx, board); err != nil {
			return err
		}
		var err error
		out, _, err = steps(ctx, tx, board, "p.board = ?", all, board)
		return err
	})
	return out, err
}

// SetStep sets a post's step. Anyone may, and it isn't an edit.
func (s *Store) SetStep(ctx context.Context, who post.Identity, board string, id int64, req post.StepChange) (post.Stepped, error) {
	return s.changeStep(ctx, who, board, id, func(title, text string) (string, string, error) { return req.Apply(title, text) })
}

// ClearStep clears a post's step, if it has one. Anyone may, and it isn't an
// edit.
func (s *Store) ClearStep(ctx context.Context, who post.Identity, board string, id int64) (post.Stepped, error) {
	return s.changeStep(ctx, who, board, id, func(string, string) (string, string, error) { return "", "", nil })
}

// changeStep makes a post's step what f returns, none if its title is empty,
// given the step's title and sentence, empty without one.
func (s *Store) changeStep(ctx context.Context, who post.Identity, board string, id int64, f func(title, text string) (string, string, error)) (post.Stepped, error) {
	out := post.Stepped{ID: id}
	err := s.change(ctx, who, board, func(c *changer) error {
		pk, thread, err := postKeys(ctx, c.tx, board, id)
		if err != nil {
			return err
		}
		out.Thread = thread
		has, key, err := stepRow(ctx, c.tx, board, pk)
		if err != nil {
			return err
		}
		var old post.Step
		if has != nil {
			old = *has
		}
		title, text, err := f(old.Title, old.Text)
		if err != nil {
			return err
		}
		if title != old.Title || text != old.Text {
			if has != nil {
				if err := c.end(ctx, "steps", "id", key); err != nil {
					return err
				}
			}
			if title != "" {
				num, err := c.num(ctx)
				if err != nil {
					return err
				}
				if _, err := c.tx.ExecContext(ctx, "INSERT INTO steps (post, title, text, given) VALUES (?, ?, ?, ?)", pk, title, text, num); err != nil {
					return err
				}
			}
		}
		out.Step, err = step(ctx, c.tx, board, pk)
		return err
	})
	return out, err
}
