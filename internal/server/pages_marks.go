package server

import (
	"context"
	"net/http"
	"strings"

	"github.com/zlcwwhq/agora/internal/post"
)

func (p *pages) routeMarkForms(mux *http.ServeMux) {
	mux.HandleFunc("/b/{board}/t/{id}/mark", p.handle(handlers{http.MethodPost: p.inBoard(p.mark)}))
	mux.HandleFunc("/b/{board}/t/{id}/step", p.handle(handlers{http.MethodPost: p.inBoard(p.step)}))
}

// mark gives the mark that the field mark names, or takes back the one that
// the field undo does.
func (p *pages) mark(w http.ResponseWriter, r *http.Request, b *post.Board, f form) {
	f.Body = r.PostForm.Get("text")
	id, ok := p.pathID(w, r, b, f)
	if !ok {
		return
	}
	undo, ok := p.markOrUndo(w, r, b, f)
	if !ok {
		return
	}
	marked, err := p.s.Store.Mark(r.Context(), p.s.Person, b.ID, id, markForm(r, undo))
	if err != nil {
		p.boardFailed(w, r, b, err, f)
		return
	}
	http.Redirect(w, r, inThread(b.ID, marked.Thread, marked.ID), http.StatusSeeOther)
}

// markForm returns what the form that marks asks for, or, with undo, a
// mark's button that takes it back.
func markForm(r *http.Request, undo bool) post.MarkRequest {
	field := func(name string) *string {
		if v := strings.TrimSpace(r.PostForm.Get(name)); v != "" {
			return &v
		}
		return nil
	}
	if !undo {
		return post.MarkRequest{Marks: []string{strings.TrimSpace(r.PostForm.Get("mark"))}, Title: field("title"), Text: field("text")}
	}
	req := post.MarkRequest{Marks: []string{r.PostForm.Get("undo")}, Undo: true}
	// An empty title names the mark without one, and only marks cat have
	// titles.
	if m, err := post.ParseMark(req.Marks[0], true); err == nil && m.Key == post.KeyCat {
		title := r.PostForm.Get("title")
		req.Title = &title
	}
	return req
}

// markOrUndo reports whether a form that marks takes a mark back, answering
// the request unless it has one of the fields mark and undo alone.
func (p *pages) markOrUndo(w http.ResponseWriter, r *http.Request, b *post.Board, f form) (undo, ok bool) {
	_, give := r.PostForm["mark"]
	_, undo = r.PostForm["undo"]
	if give == undo {
		p.failIn(w, r, b, http.StatusBadRequest, "A mark is given with the field mark, or taken back with the field undo: send one of them.", f)
	}
	return undo, give != undo
}

// setStep sets a post's step as a form says, or clears it if the form's
// title is empty.
func (p *pages) setStep(r *http.Request, board string, id int64) (post.Stepped, error) {
	title, text := r.PostForm.Get("title"), r.PostForm.Get("text")
	switch {
	case strings.TrimSpace(title) != "":
		return p.s.Store.SetStep(r.Context(), p.s.Person, board, id, post.StepChange{Title: &title, Text: &text})
	case strings.TrimSpace(text) != "":
		return post.Stepped{}, post.Errorf(post.Invalid, "a step needs a title: without one, its sentence must be empty, too, which clears it")
	default:
		return p.s.Store.ClearStep(r.Context(), p.s.Person, board, id)
	}
}

// step sets the post's step, or clears it if the form's title is empty.
func (p *pages) step(w http.ResponseWriter, r *http.Request, b *post.Board, f form) {
	f.Body = r.PostForm.Get("text")
	id, ok := p.pathID(w, r, b, f)
	if !ok {
		return
	}
	stepped, err := p.setStep(r, b.ID, id)
	if err != nil {
		p.boardFailed(w, r, b, err, f)
		return
	}
	http.Redirect(w, r, inThread(b.ID, stepped.Thread, stepped.ID), http.StatusSeeOther)
}

// markView is a post's mark as its thread's page shows it.
type markView struct {
	// Key, To, and Mark are the mark's, To being 0 without one, and Word
	// is its word, or its type's or stage's name.
	Key, Word, Mark string
	To              int64
	// Color and Shape are its type's, if it is a cat mark.
	Color, Shape string
	Title        string
	Text         []post.RefPiece
	Given        string
}

// stepView is a post's step as its thread's page shows it. Sentence is its
// sentence as it was written, for the form.
type stepView struct {
	Title, Sentence string
	Text            []post.RefPiece
	Given           string
}

// defs are a board's types and stages.
type defs struct {
	Types  []post.Type
	Stages []post.Stage
}

func (p *pages) defs(ctx context.Context, board string) (defs, error) {
	ts, err := p.s.Store.Types(ctx, board, false)
	if err != nil {
		return defs{}, err
	}
	ss, err := p.s.Store.Stages(ctx, board, false)
	return defs{Types: ts, Stages: ss}, err
}

// Keys are the keys that name posts, for the form that marks.
func (defs) Keys() (keys []string) {
	for _, k := range post.MarkKeys {
		if post.KeyTakesPost(k) {
			keys = append(keys, k)
		}
	}
	return keys
}

// Statuses are the values of status, for the form that marks.
func (defs) Statuses() []string { return post.Statuses }

// given says who made a change, and when.
func (p *pages) given(verb string, c post.Change) string {
	s := verb + " by " + c.Author
	if c.Carrier != "" {
		s += " via " + c.Carrier
	}
	if c.Model != "" {
		s += " (" + c.Model + ")"
	}
	return s + " on " + p.stamp(c.Time).Abs
}

// markViews returns a post's marks as its thread's page shows them.
func (p *pages) markViews(ms []post.Mark, d defs) []markView {
	var out []markView
	for _, m := range ms {
		v := markView{Key: m.Key, Word: m.Word, Mark: m.Mark, Title: m.Title, Text: post.SplitRefs(m.Text, m.Refs), Given: p.given("Given", m.Given)}
		if m.To != nil {
			v.To = *m.To
		}
		switch m.Key {
		case post.KeyCat:
			v.Color, v.Shape = post.DefaultColor, post.DefaultShape
			for _, t := range d.Types {
				if t.ID == m.Word {
					v.Word, v.Color, v.Shape = t.Name, t.Color, t.Shape
				}
			}
		case post.KeyStage:
			for _, s := range d.Stages {
				if s.ID == m.Word {
					v.Word = s.Name
				}
			}
		}
		out = append(out, v)
	}
	return out
}

// stepView returns a post's step as its thread's page shows it, nil without
// one.
func (p *pages) stepView(st *post.Step) *stepView {
	if st == nil {
		return nil
	}
	return &stepView{Title: st.Title, Sentence: st.Text, Text: post.SplitRefs(st.Text, st.Refs), Given: p.given("Set", st.Given)}
}
