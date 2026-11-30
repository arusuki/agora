package server

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"net/url"

	"github.com/zlcwwhq/agora/internal/explore"
	"github.com/zlcwwhq/agora/internal/post"
)

// maxMade is the most changes that the map lists.
const maxMade = 20

func (p *pages) routeExplore(mux *http.ServeMux) {
	mux.HandleFunc("/b/{board}/explore", p.handle(handlers{http.MethodGet: p.inBoard(p.explore)}))
	if p.forms {
		mux.HandleFunc("/b/{board}/explore/mark", p.handle(handlers{http.MethodPost: p.inBoard(p.exploreMark)}))
		mux.HandleFunc("/b/{board}/explore/step", p.handle(handlers{http.MethodPost: p.inBoard(p.exploreStep)}))
		mux.HandleFunc("/b/{board}/explore/undo", p.handle(handlers{http.MethodPost: p.inBoard(p.exploreUndo)}))
	}
}

// explore shows /b/BOARD/explore, the board's map in lists.
func (p *pages) explore(w http.ResponseWriter, r *http.Request, b *post.Board, _ form) {
	q := r.URL.Query()
	v, err := p.mapView(r, b, q)
	if err != nil {
		p.boardFailed(w, r, b, err, form{})
		return
	}
	if v.Draw != nil {
		w.Header().Set("Content-Security-Policy", policyFor(v.Draw.Nonce))
	}
	p.render(w, r, http.StatusOK, "explore", v)
}

// mapView works out the map that a request asks for, and what the page shows
// of it.
func (p *pages) mapView(r *http.Request, b *post.Board, q url.Values) (*mapView, error) {
	if v := q.Get("view"); v != "" && v != listsView {
		return nil, post.Errorf(post.Invalid, "invalid view %q: want %s, or nothing", v, listsView)
	}
	var types []string
	for _, t := range q["type"] {
		if t == "" {
			continue
		}
		if err := post.CheckDefID("type", t); err != nil {
			return nil, err
		}
		types = append(types, t)
	}
	m, x, err := p.s.mapOf(r.Context(), b.ID, q)
	if err != nil {
		return nil, err
	}
	findings, err := m.FindingsOf(types, "")
	if err != nil {
		return nil, err
	}
	v := &mapView{base: p.base(b, "map", "Map", query{}), Lists: q.Get("view") == listsView, Q: q.Get("q"), Defs: defs{m.Types, x.Stages}, Change: p.forms && m.At == nil}
	if v.Change {
		made, err := p.s.Store.Changes(r.Context(), b.ID, maxMade, 2)
		if err != nil {
			return nil, err
		}
		for _, c := range made {
			v.Made = append(v.Made, madeView{ID: c.Change.ID, Counts: c.Counts(), Given: p.given("made", c.Change)})
		}
	}
	newMapper(p, v, m, x, types, findings).fill()
	if !v.Lists && !v.Empty {
		data, err := p.drawings.get(x, func(at string) string { return p.stamp(at).Abs })
		if err != nil {
			return nil, err
		}
		v.Draw = &drawView{Nonce: rand.Text(), Data: data, Types: types, Q: v.Q}
		if m.At != nil {
			v.Draw.At = *m.At
		}
	}
	return v, nil
}

// exploreURL is the address of step's place on the map of a board, or of the
// map if step is 0. lists is kept as the parameter view.
func exploreURL(board string, lists bool, step int64) string {
	to := boardURL(board, "explore")
	if lists {
		to += "?view=" + listsView
	}
	if step != 0 {
		to += fmt.Sprintf("#%d", step)
	}
	return to
}

// exploreForm reads the fields post and view that the map's forms have.
func (p *pages) exploreForm(w http.ResponseWriter, r *http.Request, b *post.Board, f form) (id int64, lists, ok bool) {
	lists = r.PostForm.Get("view") == listsView
	id, err := post.ParseID(r.PostForm.Get("post"))
	if err != nil {
		p.failIn(w, r, b, http.StatusBadRequest, sentence(err.Error()), f)
		return 0, lists, false
	}
	return id, lists, true
}

// toStep leads to the step that post id is in now, or to the post in its
// thread if it is in none, with the parameter view in either case if lists is
// set.
func (p *pages) toStep(w http.ResponseWriter, r *http.Request, b *post.Board, f form, id, thread int64, lists bool) {
	x, err := p.s.Store.Explore(r.Context(), b.ID)
	if err != nil {
		p.boardFailed(w, r, b, err, f)
		return
	}
	m, err := explore.Map(x, 0)
	if err != nil {
		p.boardFailed(w, r, b, err, f)
		return
	}
	to := inThread(b.ID, thread, id)
	if lists {
		to = fmt.Sprintf("/b/%s/t/%d?view=%s#%d", b.ID, thread, listsView, id)
	}
	for _, s := range m.Steps {
		for _, q := range s.Posts {
			if q == id {
				to = exploreURL(b.ID, lists, s.ID)
			}
		}
	}
	http.Redirect(w, r, to, http.StatusSeeOther)
}

// exploreMark gives the mark that the field mark names, or takes back the one
// that the field undo does, of the post that the field post names.
func (p *pages) exploreMark(w http.ResponseWriter, r *http.Request, b *post.Board, f form) {
	f.Body = r.PostForm.Get("text")
	id, lists, ok := p.exploreForm(w, r, b, f)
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
	p.toStep(w, r, b, f, marked.ID, marked.Thread, lists)
}

// exploreStep sets the step of the post that the field post names, or clears
// it.
func (p *pages) exploreStep(w http.ResponseWriter, r *http.Request, b *post.Board, f form) {
	f.Body = r.PostForm.Get("text")
	id, lists, ok := p.exploreForm(w, r, b, f)
	if !ok {
		return
	}
	stepped, err := p.setStep(r, b.ID, id)
	if err != nil {
		p.boardFailed(w, r, b, err, f)
		return
	}
	p.toStep(w, r, b, f, stepped.ID, stepped.Thread, lists)
}

// exploreUndo takes back the change that the field change names.
func (p *pages) exploreUndo(w http.ResponseWriter, r *http.Request, b *post.Board, f form) {
	id, err := parseChange(r.PostForm.Get("change"))
	if err != nil {
		p.failIn(w, r, b, http.StatusBadRequest, sentence(err.Error()), f)
		return
	}
	if _, err := p.s.Store.Undo(r.Context(), p.s.Person, b.ID, id); err != nil {
		p.boardFailed(w, r, b, err, f)
		return
	}
	http.Redirect(w, r, exploreURL(b.ID, r.PostForm.Get("view") == listsView, 0), http.StatusSeeOther)
}
