package server

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	"github.com/zlcwwhq/agora/internal/explore"
	"github.com/zlcwwhq/agora/internal/post"
)

// ExploreStore is what the server needs of the store for a board's map.
type ExploreStore interface {
	Explore(ctx context.Context, board string) (post.Exploration, error)
	Import(ctx context.Context, who post.Identity, board string, req post.ImportRequest) (post.Imported, error)
	// Changes returns at most n changes, each of which gave at least least
	// things that the board still has.
	Changes(ctx context.Context, board string, n, least int) ([]post.Made, error)
	Undo(ctx context.Context, who post.Identity, board string, change int64) (post.Undone, error)
}

func (s *server) routeExploreAPI(mux *http.ServeMux, b string) {
	b += "/explore"
	mux.HandleFunc("GET "+b, s.mapped(func(m post.Map, _ url.Values) (any, error) { return m, nil }))
	mux.HandleFunc("GET "+b+"/findings", s.mapped(findings))
	mux.HandleFunc("GET "+b+"/export", s.apiExport)
	mux.HandleFunc("GET "+b+"/changes", s.apiChanges)
	mux.HandleFunc("POST "+b+"/import", s.apiImport)
	mux.HandleFunc("DELETE "+b+"/changes/{change}", s.apiUndo)
	for path, allow := range map[string]string{
		b:                       "GET, HEAD",
		b + "/findings":         "GET, HEAD",
		b + "/export":           "GET, HEAD",
		b + "/changes":          "GET, HEAD",
		b + "/import":           "POST",
		b + "/changes/{change}": "DELETE",
	} {
		mux.HandleFunc(path, notAllowed(allow))
	}
}

// notAllowed answers methods that an address doesn't take, given those that
// it does.
func notAllowed(allow string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", allow)
		writeError(w, http.StatusMethodNotAllowed, r.Method+" isn't allowed here: use "+allow)
	}
}

// mapOf works out the map of the board, at the post that the parameter at
// names, if it does.
func (s *server) mapOf(ctx context.Context, board string, q url.Values) (post.Map, post.Exploration, error) {
	var at int64
	if v := q.Get("at"); v != "" {
		var err error
		if at, err = post.ParseID(v); err != nil {
			return post.Map{}, post.Exploration{}, err
		}
	}
	x, err := s.Store.Explore(ctx, board)
	if err != nil {
		return post.Map{}, x, err
	}
	m, err := explore.Map(x, at)
	return m, x, err
}

// mapped handles a request that answers what f makes of the board's map.
func (s *server) mapped(f func(post.Map, url.Values) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		board, ok := pathBoard(w, r)
		if !ok {
			return
		}
		q := r.URL.Query()
		m, _, err := s.mapOf(r.Context(), board, q)
		var out any
		if err == nil {
			out, err = f(m, q)
		}
		if err != nil {
			s.fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	}
}

// findings answers with the map's findings that the parameters name.
func findings(m post.Map, q url.Values) (any, error) {
	for _, t := range q["type"] {
		if err := post.CheckDefID("type", t); err != nil {
			return nil, err
		}
	}
	role := q.Get("role")
	if role != "" {
		if err := post.CheckRole(role); err != nil {
			return nil, err
		}
	}
	return m.FindingsOf(q["type"], role)
}

func (s *server) apiExport(w http.ResponseWriter, r *http.Request) {
	board, ok := pathBoard(w, r)
	if !ok {
		return
	}
	x, err := s.Store.Explore(r.Context(), board)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, x.Export())
}

func (s *server) apiChanges(w http.ResponseWriter, r *http.Request) {
	board, ok := pathBoard(w, r)
	if !ok {
		return
	}
	n := post.DefaultLimit
	if v := r.URL.Query().Get("n"); v != "" {
		var err error
		if n, err = strconv.Atoi(v); err != nil || n < 1 {
			s.fail(w, post.Errorf(post.Invalid, "invalid n %q: want a number of at least 1", v))
			return
		}
	}
	made, err := s.Store.Changes(r.Context(), board, n, 1)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, made)
}

func (s *server) apiImport(w http.ResponseWriter, r *http.Request) {
	board, ok := pathBoard(w, r)
	if !ok {
		return
	}
	who, ok := writer(w, r)
	if !ok {
		return
	}
	var req post.ImportRequest
	if !decode(w, r, &req) {
		return
	}
	imported, err := s.Store.Import(r.Context(), who, board, req)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, imported)
}

func (s *server) apiUndo(w http.ResponseWriter, r *http.Request) {
	board, ok := pathBoard(w, r)
	if !ok {
		return
	}
	who, ok := writer(w, r)
	if !ok {
		return
	}
	id, err := parseChange(r.PathValue("change"))
	if err != nil {
		s.fail(w, err)
		return
	}
	undone, err := s.Store.Undo(r.Context(), who, board, id)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, undone)
}

// parseChange parses the number of a change.
func parseChange(s string) (int64, error) {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n < 1 {
		return 0, post.Errorf(post.Invalid, "invalid change %q: want a change's number", s)
	}
	return n, nil
}
