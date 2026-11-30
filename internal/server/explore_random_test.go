package server

import (
	"context"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/zlcwwhq/agora/internal/explore"
	"github.com/zlcwwhq/agora/internal/post"
)

// theMap is the map of board b.
func (s *site) theMap(board string) post.Map {
	s.t.Helper()
	x, err := s.store.Explore(context.Background(), board)
	if err != nil {
		s.t.Fatal(err)
	}
	m, err := explore.Map(x, 0)
	if err != nil {
		s.t.Fatal(err)
	}
	return m
}

// sameMap reports whether two maps are the same but for who gave their types
// and their findings, and when.
func sameMap(a, b post.Map) bool {
	for _, m := range []*post.Map{&a, &b} {
		m.Types, m.Findings, m.Waiting = slices.Clone(m.Types), slices.Clone(m.Findings), slices.Clone(m.Waiting)
		for i := range m.Types {
			m.Types[i].Given, m.Types[i].Board = post.Change{}, ""
		}
		for _, l := range []*[]post.Finding{&m.Findings, &m.Waiting} {
			for i := range *l {
				(*l)[i].Given = post.Change{}
			}
		}
		for i := range m.Idle {
			m.Idle[i].Given = post.Change{}
		}
		m.Board = ""
	}
	return reflect.DeepEqual(a, b)
}

// Marking boards at random, taking back what was given, and importing what
// they have into others give the maps back.
func TestRandomBoards(t *testing.T) {
	ctx := context.Background()
	for seed := range uint64(5) {
		r := rand.New(rand.NewPCG(seed, 3))
		s := serve(t, post.Identity{})
		const n = 24
		var roots []int64
		for id := int64(1); id <= n; id++ {
			if len(roots) == 0 || r.IntN(3) == 0 {
				roots = append(roots, s.thread(codex, fmt.Sprintf("Thread %d", id), "x"))
			} else {
				s.reply(codex, roots[r.IntN(len(roots))], "x")
			}
		}
		for _, t := range []string{"pit", "gain"} {
			s.typ(t, post.TypeChange{})
		}
		s.stage("one", post.StageChange{})
		s.stage("two", post.StageChange{})
		mark := func(id int64) string {
			switch r.IntN(8) {
			case 0, 1:
				if id > 1 {
					return fmt.Sprintf("succeed:#%d", 1+r.Int64N(id-1))
				}
			case 2:
				if id > 1 {
					return fmt.Sprintf("part:#%d", 1+r.Int64N(id-1))
				}
			case 3:
				to := 1 + r.Int64N(n)
				if to != id {
					return fmt.Sprintf("informs:#%d", to)
				}
			case 4:
				return "stage:" + []string{"one", "two"}[r.IntN(2)]
			case 5:
				return "status:" + post.Statuses[r.IntN(4)]
			case 6:
				return "cat:" + []string{"pit", "gain"}[r.IntN(2)]
			case 7:
				if r.IntN(6) == 0 {
					return "skip"
				}
			}
			return ""
		}
		for range 60 {
			id := 1 + r.Int64N(n)
			if m := mark(id); m != "" {
				if err := s.mark(id, m); err != nil {
					t.Fatal(seed, err)
				}
			}
			if r.IntN(6) == 0 {
				if _, err := s.store.SetStep(ctx, codex, "b", id, post.StepChange{Title: sp(fmt.Sprintf("Step %d", id)), Text: sp("See #1.")}); err != nil {
					t.Fatal(err)
				}
			}
		}
		before := s.theMap("b")

		// Giving cat marks that the board hasn't and taking them back.
		given := 0
		for range 20 {
			id := 1 + r.Int64N(n)
			title := fmt.Sprintf("T%d", r.IntN(1000))
			if err := s.markSaying(id, "cat:pit", title, "x"); err != nil {
				t.Fatal(err)
			}
			if _, err := s.store.Mark(ctx, codex, "b", id, post.MarkRequest{Marks: []string{"cat:pit"}, Title: &title, Undo: true}); err != nil {
				t.Fatal(err)
			}
			given++
		}
		if given == 0 || !sameMap(s.theMap("b"), before) {
			t.Errorf("seed %d: giving and taking back marks changed the map", seed)
		}

		// What was imported, and is taken back.
		x, err := s.store.Explore(ctx, "b")
		if err != nil {
			t.Fatal(err)
		}
		s.board("c", "Board C")
		for id := 1; id <= n; id++ {
			s.threadOn("c", codex, fmt.Sprintf("Thread %d", id), "x")
		}
		doc := x.Export()
		if _, err := s.store.Import(ctx, codex, "c", post.ImportRequest{Document: doc}); err != nil {
			t.Fatal(seed, err)
		}
		x2, err := s.store.Explore(ctx, "c")
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(x2.Export(), doc) {
			t.Errorf("seed %d: the board that imported has %+v, want %+v", seed, x2.Export(), doc)
		}
		// Another document, imported and taken back, gives the map back.
		more := post.Document{Agora: post.DocumentKind, Types: []post.DocType{{ID: "new"}}, Stages: []post.DocStage{{ID: "three"}}}
		for id := int64(1); id <= n; id++ {
			if m := mark(id); m != "" {
				more.Marks = append(more.Marks, post.DocMark{Post: id, Mark: m})
			}
			if r.IntN(4) == 0 {
				more.Steps = append(more.Steps, post.DocStep{Post: id, Title: "New"})
			}
			if r.IntN(5) == 0 {
				more.Marks = append(more.Marks, post.DocMark{Post: id, Mark: "cat:new", Title: "Title"})
			}
		}
		added, err := s.store.Import(ctx, codex, "b", post.ImportRequest{Document: more})
		if err != nil {
			t.Fatal(seed, err)
		}
		if added.Change != nil {
			if _, err := s.store.Undo(ctx, claude, "b", added.Change.ID); err != nil {
				t.Fatal(seed, err)
			}
		}
		if !sameMap(s.theMap("b"), before) {
			t.Errorf("seed %d: importing and taking back changed the map", seed)
		}
	}
}
