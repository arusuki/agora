package server

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/zlcwwhq/agora/internal/explore"
	"github.com/zlcwwhq/agora/internal/post"
)

// apply changes a list as the script does.
func apply(list []int, splices [][]int) []int {
	for _, s := range splices {
		list = slices.Concat(list[:s[0]], s[2:], list[s[0]+s[1]:])
	}
	return list
}

// Every list that the splices make of another is the one that was asked for.
func TestSplices(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 5))
	for range 3000 {
		list := func() []int {
			all := r.Perm(12)
			return all[:r.IntN(len(all)+1)]
		}
		was, is := list(), list()
		if r.IntN(2) == 0 { // of which most stays in its order
			is = slices.Clone(was)
			for range r.IntN(4) {
				if len(is) > 0 && r.IntN(2) == 0 {
					i := r.IntN(len(is))
					is = slices.Delete(is, i, i+1)
				} else {
					is = slices.Insert(is, r.IntN(len(is)+1), 100+r.IntN(50))
				}
			}
			slices.Sort(is)
			was = slices.Clone(was)
			slices.Sort(was)
			is = slices.Compact(is)
		}
		if got := apply(slices.Clone(was), splices(was, is)); !slices.Equal(got, is) {
			t.Fatalf("%v becomes %v by %v, want %v", was, got, splices(was, is), is)
		}
	}
	if s := splices([]int{1, 2, 3}, []int{1, 2, 3}); s != nil {
		t.Errorf("nothing changed, but it splices %v", s)
	}
	if s := splices([]int{1, 2, 3}, []int{1, 9, 3}); len(s) != 1 || !slices.Equal(s[0], []int{1, 1, 9}) {
		t.Errorf("one changed, and it splices %v", s)
	}
}

// maps is what the script would draw of each time of a drawing: what it has
// of the maps, as the lists that it makes.
func (d drawing) maps(t *testing.T) []drawnTime {
	t.Helper()
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	var back drawing
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	return back.Times
}

func TestDrawingIsTheMaps(t *testing.T) {
	var seen struct{ origins, words, named, posts, relations, on, steps, refs, forks, byNone int }
	for board, c := range randomDrawings(t) {
		d, err := drawingOf(c, func(s string) string { return "at " + s })
		if err != nil {
			t.Fatal(err)
		}
		var lists [4][]int
		for i, time := range d.maps(t) {
			for k, s := range [][][]int{time.Stages, time.Steps, time.Findings, time.Waiting} {
				lists[k] = apply(slices.Clone(lists[k]), s)
			}
			var at int64
			if i < len(c.Posts) {
				at = c.Posts[i].ID
			}
			if time.At != at {
				t.Fatalf("time %d is at %d, want %d", i, time.At, at)
			}
			m, err := explore.Map(c, at)
			if err != nil {
				t.Fatal(err)
			}
			got := drawnMap{Now: time.Now}
			for _, k := range lists[0] {
				got.Stages = append(got.Stages, d.Stages[k])
			}
			for _, k := range lists[1] {
				got.Steps = append(got.Steps, d.Steps[k])
			}
			for _, k := range lists[2] {
				got.Findings = append(got.Findings, d.Findings[k])
			}
			for _, k := range lists[3] {
				got.Waiting = append(got.Waiting, d.Findings[k])
			}
			for _, v := range got.Steps {
				seen.origins += len(v.Origins)
				seen.relations += len(v.Relations)
				seen.on += int(min(v.On, 1))
				for _, w := range v.Words {
					seen.words += len(w.Steps)
					seen.posts += int(min(w.Post, 1))
				}
				for _, p := range v.Text {
					seen.refs += int(min(p.To, 1))
				}
			}
			for _, v := range got.Findings {
				seen.steps += int(min(v.Step, 1))
			}
			for _, v := range got.Stages {
				if !v.Main {
					seen.forks++
				}
				if v.From != nil && v.From.At == 0 {
					seen.byNone++
				}
			}
			if diff := got.differs(m, c.Has()); diff != "" {
				t.Fatalf("board %d at #%d: %s; the drawing has\n%+v\nthe map\n%+v", board, at, diff, got, m)
			}
		}
		seen.named += len(d.Posts)
		if len(d.Types) != len(c.Types) || len(d.Posts) != len(c.Posts) || d.Board != c.Board {
			t.Errorf("the drawing has %d types and %d posts of board %q", len(d.Types), len(d.Posts), d.Board)
		}
	}
	// Nothing of it was looked for in vain.
	if seen.origins == 0 || seen.words == 0 || seen.posts == 0 || seen.relations == 0 || seen.on == 0 || seen.steps == 0 || seen.refs == 0 || seen.forks == 0 || seen.byNone == 0 {
		t.Errorf("the boards lack something to look at: %+v", seen)
	}
}

// differs says what the drawing of a map has otherwise than the map itself,
// as it was asked for, field by field, and not by what made the drawing.
func (d drawnMap) differs(m post.Map, has func(int64) bool) string {
	if d.Now != now(m) {
		return "now"
	}
	if len(d.Stages) != len(m.Stages) || len(d.Steps) != len(m.Steps) || len(d.Findings) != len(m.Findings) || len(d.Waiting) != len(m.Waiting) {
		return "how many there are"
	}
	for i, s := range m.Stages {
		v := d.Stages[i]
		if v.ID != s.ID || v.Name != s.Name || v.Pending != s.Pending || !slices.Equal(v.Way, s.Way) || !slices.Equal(v.Off, s.Beginnings) || said(v.Text, s.Text, post.RefsIn(s.Text, 0, has)) != "" {
			return fmt.Sprintf("stage %d", i)
		}
		if v.Main != s.Main || (v.From == nil) != (s.From == nil) {
			return fmt.Sprintf("whether stage %d is on the main line, or goes on from one", i)
		}
		if f := s.From; f != nil {
			var at int64
			if f.Post != nil {
				at = *f.Post
			}
			if *v.From != (drawnFrom{Stage: f.Stage, Step: f.Step, At: at}) {
				return fmt.Sprintf("what stage %d goes on from: %+v, want %+v", i, *v.From, *f)
			}
		}
	}
	for i, s := range m.Steps {
		v := d.Steps[i]
		var on int64
		if s.On != nil {
			on = *s.On
		}
		if v.ID != s.ID || v.Title != s.Title || v.Named != s.Named || v.Pending != s.Pending || v.Way != s.Way || v.On != on || !slices.Equal(v.Types, s.Types) || !slices.Equal(v.Posts, s.Posts) || !slices.Equal(v.Joins, s.Joins) {
			return fmt.Sprintf("step %d", s.ID)
		}
		if w := said(v.Text, s.Text, post.RefsIn(s.Text, s.ID, has)); w != "" {
			return fmt.Sprintf("the sentence of %d: %s", s.ID, w)
		}
		if len(v.Origins) != len(s.Origins) || len(v.Words) != len(s.Words) || len(v.Relations) != len(s.Relations) {
			return fmt.Sprintf("how many origins, words, or relations %d has", s.ID)
		}
		for k, o := range s.Origins {
			if v.Origins[k] != [2]int64{o.Step, o.Post} {
				return fmt.Sprintf("an origin of %d", s.ID)
			}
		}
		for k, w := range s.Words {
			phrase := map[string]string{
				post.WordFrom: "goes on from", post.WordAnew: "begins anew", post.WordPaused: "paused", post.WordDropped: "dropped", post.WordNow: "now",
				post.WordUnnamed: "not named yet", post.WordLater: "also goes on from", post.WordUses: "also uses", post.WordLeads: "also leads to",
				post.WordActive: "also being done",
			}[w.Kind]
			if w.Kind == post.WordAnew && len(w.Steps) > 0 {
				phrase += ", and informs"
			}
			var at int64
			if w.Post != nil {
				at = *w.Post
			}
			if v.Words[k].Phrase != phrase || !slices.Equal(v.Words[k].Steps, w.Steps) || v.Words[k].Post != at {
				return fmt.Sprintf("the words of %d: %+v, of %+v", s.ID, v.Words[k], w)
			}
		}
		for k, q := range s.Relations {
			if v.Relations[k] != (drawnRelation{Key: q.Key, Post: q.Post, To: q.To, Step: q.Step}) {
				return fmt.Sprintf("a relation of %d", s.ID)
			}
		}
	}
	for k, pair := range []struct {
		got  []drawnFinding
		want []post.Finding
	}{{d.Findings, m.Findings}, {d.Waiting, m.Waiting}} {
		for i, f := range pair.want {
			v := pair.got[i]
			var step int64
			if f.Step != nil {
				step = *f.Step
			}
			if v.Post != f.Post || v.Type != f.Type || v.Name != f.Name || v.Step != step {
				return fmt.Sprintf("finding %d of list %d", i, k)
			}
			if w := said(v.Text, f.Text, f.Refs); w != "" {
				return fmt.Sprintf("the sentence of finding %d: %s", i, w)
			}
		}
	}
	return ""
}

// said says how pieces aren't the text, with the references refs, in order.
func said(pieces []drawnPiece, text string, refs []int64) string {
	var all string
	var to []int64
	for _, p := range pieces {
		all += p.Text
		if p.To != 0 {
			to = append(to, p.To)
			if p.Text != fmt.Sprintf("#%d", p.To) {
				return fmt.Sprintf("%q is a reference to %d", p.Text, p.To)
			}
		}
	}
	if all != text {
		return fmt.Sprintf("%q, want %q", all, text)
	}
	if !slices.Equal(slices.Compact(slices.Sorted(slices.Values(to))), slices.Compact(slices.Sorted(slices.Values(refs)))) {
		return fmt.Sprintf("refers to %v, want %v", to, refs)
	}
	return ""
}

type drawnMap struct {
	Now               int64
	Stages            []drawnStage
	Steps             []drawnStep
	Findings, Waiting []drawnFinding
}

func now(m post.Map) int64 {
	if m.Now == nil {
		return 0
	}
	return *m.Now
}

// randomDrawings are boards with marks, steps, and stages at random.
func randomDrawings(t *testing.T) []post.Exploration {
	t.Helper()
	ctx := context.Background()
	var out []post.Exploration
	for seed := range uint64(6) {
		r := rand.New(rand.NewPCG(seed, 9))
		s := serve(t, post.Identity{})
		const n = 22
		var roots []int64
		for id := int64(1); id <= n; id++ {
			if len(roots) == 0 || r.IntN(3) == 0 {
				roots = append(roots, s.thread(codex, fmt.Sprintf("Thread %d", id), fmt.Sprintf("See #%d.", 1+r.Int64N(n))))
			} else {
				s.reply(codex, roots[r.IntN(len(roots))], fmt.Sprintf("Reply %d, see #1.", id))
			}
		}
		s.typ("pit", post.TypeChange{Role: sp("warn")})
		s.typ("open", post.TypeChange{Role: sp("wait")})
		s.typ("gain", post.TypeChange{Shape: sp("diamond")})
		s.stage("one", post.StageChange{Text: sp("It came of #2.")})
		s.stage("two", post.StageChange{})
		for range 70 {
			id := 1 + r.Int64N(n)
			var m string
			switch r.IntN(11) {
			case 0, 1:
				if id > 1 {
					m = fmt.Sprintf("succeed:#%d", 1+r.Int64N(id-1))
				}
			case 2:
				if id > 1 {
					m = fmt.Sprintf("part:#%d", 1+r.Int64N(id-1))
				}
			case 3:
				m = "stage:" + []string{"one", "two"}[r.IntN(2)]
			case 4:
				m = "status:" + post.Statuses[r.IntN(4)]
			case 5, 6, 7:
				m = "cat:" + []string{"pit", "open", "gain"}[r.IntN(3)]
			case 8:
				if r.IntN(8) == 0 {
					m = "skip"
				}
			case 9, 10:
				if to := 1 + r.Int64N(n); to != id {
					m = fmt.Sprintf("%s:#%d", []string{"informs", "supports", "reviews"}[r.IntN(3)], to)
				}
			}
			if m != "" {
				text := fmt.Sprintf("Text %d, as in #%d.", id, 1+r.Int64N(n))
				req := post.MarkRequest{Marks: []string{m}}
				if strings.HasPrefix(m, "cat") && r.IntN(2) == 0 {
					req.Text = &text
				}
				if _, err := s.store.Mark(ctx, codex, "b", id, req); err != nil {
					t.Fatal(err)
				}
			}
			if r.IntN(5) == 0 {
				if _, err := s.store.SetStep(ctx, codex, "b", id, post.StepChange{Title: sp(fmt.Sprintf("Step %d", id)), Text: sp("Came of #2.")}); err != nil {
					t.Fatal(err)
				}
			}
		}
		x, err := s.store.Explore(ctx, "b")
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, x)
	}
	return out
}

// A map that can be drawn has a script, with a random value that every
// answer gets anew, and its data. Others have none.
func TestDrawingPages(t *testing.T) {
	s := serve(t, post.Identity{})
	if r := s.get("/b/b/explore"); s.mapPolicy(r) != security || strings.Contains(r.body, "<script") {
		t.Error("a board without a step has a script")
	}
	s.markBoard()
	seen := map[string]bool{}
	for range 3 {
		r := s.get("/b/b/explore")
		policy := r.header.Get("Content-Security-Policy")
		if policy != s.mapPolicy(r) || policy == security {
			t.Errorf("policy %q", policy)
		}
		if seen[policy] {
			t.Errorf("policy %q came twice", policy)
		}
		seen[policy] = true
	}
	for _, directive := range []string{"script-src 'nonce-", "default-src 'none'", "style-src 'self'", "form-action 'self'", "base-uri 'none'", "frame-ancestors 'none'"} {
		if !strings.Contains(s.get("/b/b/explore").header.Get("Content-Security-Policy"), directive) {
			t.Errorf("the policy lacks %s", directive)
		}
	}
	for path, status := range map[string]int{"/b/b/explore?view=lists": 200, "/b/b/explore?view=x": 400, "/b/b/explore?at=99": 404, "/b/b/explore?type=none": 404, "/b/b/explore?type=Bad": 400} {
		r := s.get(path)
		if r.status != status || strings.Contains(r.body, "<script") || r.header.Get("Content-Security-Policy") != security {
			t.Errorf("%s: status %d, want %d, and no script", path, r.status, status)
		}
	}
	// What it is asked for, and that it stays so in the drawing.
	asked := between(s.get("/b/b/explore?at=4&q=trap&type=pit&type=open").body, `id="map-asked">`, "</script>")
	if asked != `{"at":4,"q":"trap","types":["pit","open"]}` {
		t.Errorf("the drawing is asked for %s", asked)
	}
	if body := s.get("/b/b/explore").body; !strings.Contains(body, `"at":0`) || !strings.Contains(body, `"q":""`) || !strings.Contains(body, `"types":[]`) || strings.Contains(body, `null`) && strings.Contains(between(body, `id="map-asked">`, "</script>"), "null") {
		t.Error("the drawing isn't asked for nothing in particular")
	}
	if r := s.getHead("/b/b/explore"); r.status != 200 || r.header.Get("Content-Security-Policy") == security || r.body != "" {
		t.Errorf("HEAD: %d %v", r.status, r.header)
	}
	// Every other page has none, and what runs it isn't among them.
	for _, path := range []string{"/", "/b/b/", "/b/b/t/1", "/b/b/tags", "/b/b/icons"} {
		if r := s.get(path); strings.Contains(r.body, "<script") || r.header.Get("Content-Security-Policy") != security {
			t.Errorf("%s has a script or another policy", path)
		}
	}
}

func (s *site) getHead(path string) response {
	s.t.Helper()
	req, err := http.NewRequest(http.MethodHead, s.base+path, nil)
	if err != nil {
		s.t.Fatal(err)
	}
	return s.do(req)
}

func between(s, a, b string) string {
	_, s, _ = strings.Cut(s, a)
	s, _, _ = strings.Cut(s, b)
	return s
}

// What people wrote can't end the data, or be taken for what it isn't.
func TestDrawingData(t *testing.T) {
	s := serve(t, post.Identity{})
	s.markBoard()
	evil := "</script><script>alert(1)</script><!--   ' \" \\"
	if _, err := s.store.SetStep(context.Background(), codex, "b", 1, post.StepChange{Title: sp("</script><i>x"), Text: sp(strings.ReplaceAll(evil, "\u2028", "?"))}); err != nil {
		t.Fatal(err)
	}
	if err := s.markSaying(2, "cat:pit", "</ScRiPt><svg onload=x>", strings.ReplaceAll(evil, "\u2028", "?")); err != nil {
		t.Fatal(err)
	}
	r := s.get("/b/b/explore")
	s.mapAnswer(r, 200)
	raw := between(r.body, `<script type="application/json" id="map-data">`, "</script>")
	if strings.ContainsAny(raw, "<>&") || strings.Contains(r.body, "<svg onload") {
		t.Errorf("the data has markup: %.300s", raw)
	}
	var d drawing
	if err := json.Unmarshal([]byte(raw), &d); err != nil {
		t.Fatal(err)
	}
	var title, found bool
	for _, st := range d.Steps {
		title = title || st.Title == "</script><i>x" && len(st.Text) > 0 && st.Text[0].Text != ""
	}
	for _, f := range d.Findings {
		found = found || f.Name == "</ScRiPt><svg onload=x>"
	}
	if !title || !found {
		t.Error("the data lacks what was written")
	}
	// References in sentences are pieces, so nothing parses them again.
	if _, err := s.store.SetStep(context.Background(), codex, "b", 4, post.StepChange{Title: sp("T"), Text: sp("Came of #2 and #99.")}); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(between(s.get("/b/b/explore").body, `id="map-data">`, "</script>")), &d); err != nil {
		t.Fatal(err)
	}
	var text []drawnPiece
	for _, st := range d.Steps {
		if st.ID == 4 {
			text = st.Text
		}
	}
	if !reflect.DeepEqual(text, []drawnPiece{{"Came of ", 0}, {"#2", 2}, {" and #99.", 0}}) {
		t.Errorf("pieces %+v", text)
	}
}

// The drawings of a board are kept until what they follow from changes, and
// many at once give the same.
func TestDrawingIsKept(t *testing.T) {
	s := serve(t, post.Identity{})
	s.markBoard()
	ctx := context.Background()
	x := func() post.Exploration {
		v, err := s.store.Explore(ctx, "b")
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	var d drawings
	a, err := d.get(x(), func(s string) string { return s })
	if err != nil {
		t.Fatal(err)
	}
	b, err := d.get(x(), func(string) string { t.Error("worked out twice"); return "" })
	if err != nil || string(a) != string(b) {
		t.Errorf("the second is another: %v", err)
	}
	if err := s.mark(3, "cat:pit"); err != nil {
		t.Fatal(err)
	}
	c, err := d.get(x(), func(s string) string { return s })
	if err != nil || string(a) == string(c) {
		t.Errorf("a mark doesn't change it: %v", err)
	}
	var all sync.WaitGroup
	for range 8 {
		all.Go(func() {
			if v, err := d.get(x(), func(s string) string { return s }); err != nil || string(v) != string(c) {
				t.Errorf("at once: %v", err)
			}
		})
	}
	all.Wait()
	// Many boards, of which some go.
	var many drawings
	for i := range 2 * maxDrawings {
		e := x()
		e.Board = fmt.Sprintf("board-%d", i)
		if _, err := many.get(e, func(s string) string { return s }); err != nil {
			t.Fatal(err)
		}
	}
	if len(many.kept) > maxDrawings {
		t.Errorf("%d drawings are kept", len(many.kept))
	}
}

// The script has two parts. One computes, and knows nothing of the page. It
// sends nothing, and puts no markup into the page.
func TestScript(t *testing.T) {
	raw, err := files.ReadFile("static/explore.js")
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	for _, word := range []string{"fetch", "XMLHttpRequest", "WebSocket", "sendBeacon", "innerHTML", "outerHTML", "insertAdjacentHTML", "document.write", "eval", "Function(", "setAttribute('style'", "import(", "import ", "require(", "https://", "http://www.w3.org/1999"} {
		if strings.Contains(src, word) {
			t.Errorf("the script has %q", word)
		}
	}
	const computing, drawing = "// == Computing ==\n", "// == Drawing ==\n"
	i, j := strings.Index(src, computing), strings.Index(src, drawing)
	if i < 0 || j < i || strings.Count(src, computing) != 1 || strings.Count(src, drawing) != 1 {
		t.Fatal("the script lacks one of its parts")
	}
	for _, word := range []string{"document", "window", "navigator", "location", "localStorage", "getComputedStyle", "matchMedia", "performance", "requestAnimationFrame", "addEventListener", "setTimeout", "createElement", "setInterval", "postMessage", "console."} {
		if regexp.MustCompile(`\b` + regexp.QuoteMeta(word)).MatchString(src[i:j]) {
			t.Errorf("the part that computes has %q", word)
		}
	}
	if strings.Contains(src, "http://www.w3.org/2000/svg") != true {
		t.Error("the script draws nothing")
	}
	r := serve(t, post.Identity{}).get("/static/explore.js")
	if r.status != 200 || !strings.HasPrefix(r.header.Get("Content-Type"), "text/javascript") || r.header.Get("Content-Security-Policy") != security || r.header.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("the script is sent with %d %v", r.status, r.header)
	}
}

// The drawing knows of each stage whether it is on the main line, and what
// it goes on from, so that it draws forks off the main line where they go on
// from, and of the end of a fork's way that it is also being done.
func TestDrawingForks(t *testing.T) {
	s := serve(t, post.Identity{})
	ctx := context.Background()
	for _, id := range []string{"a", "b", "c", "d", "e", "f"} {
		s.stage(id, post.StageChange{})
	}
	for i, marks := range [][]string{
		{"stage:a"},
		{"stage:b", "succeed:#1", "status:active"},
		{"stage:c", "succeed:#1"},
		{"stage:d", "succeed:#3", "status:active"},
		{"stage:e", "succeed:#2"},
		{"stage:f"},
	} {
		id := s.thread(codex, fmt.Sprintf("Step %d", i+1), "x")
		if _, err := s.store.SetStep(ctx, codex, "b", id, post.StepChange{Title: sp(fmt.Sprintf("Step %d", id))}); err != nil {
			t.Fatal(err)
		}
		if err := s.mark(id, marks...); err != nil {
			t.Fatal(err)
		}
	}
	var d drawing
	if err := json.Unmarshal([]byte(between(s.get("/b/b/explore").body, `id="map-data">`, "</script>")), &d); err != nil {
		t.Fatal(err)
	}
	var lists [4][]int
	for _, time := range d.maps(t) {
		lists[0] = apply(lists[0], time.Stages)
		lists[1] = apply(lists[1], time.Steps)
	}
	// The main line ends at d, as 4 is the last that is active, and goes
	// back to a through c. b forks off a, e off b, and f, which began last,
	// goes on from e at its end, by no origin.
	want := map[string]string{
		"a": `{"main":true}`,
		"b": `{"from":{"stage":"a","step":1,"at":1}}`,
		"c": `{"main":true,"from":{"stage":"a","step":1,"at":1}}`,
		"d": `{"main":true,"from":{"stage":"c","step":3,"at":3}}`,
		"e": `{"from":{"stage":"b","step":2,"at":2}}`,
		"f": `{"from":{"stage":"e","step":5}}`,
	}
	for _, k := range lists[0] {
		v := d.Stages[k]
		got, err := json.Marshal(struct {
			Main bool       `json:"main,omitempty"`
			From *drawnFrom `json:"from,omitempty"`
		}{v.Main, v.From})
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want[v.ID] {
			t.Errorf("stage %s is %s, want %s", v.ID, got, want[v.ID])
		}
		delete(want, v.ID)
	}
	if len(want) > 0 {
		t.Errorf("the drawing lacks the stages %v", want)
	}
	// b, a fork with a step that is active, says so at the end of its way,
	// which the script marks it by while it is closed.
	for _, k := range lists[1] {
		v := d.Steps[k]
		also := slices.ContainsFunc(v.Words, func(w drawnWord) bool { return w.Phrase == "also being done" })
		if also != (v.ID == 2) {
			t.Errorf("step %d says also being done: %v", v.ID, also)
		}
	}
	raw, err := files.ReadFile("static/explore.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `w.p === 'also being done'`) {
		t.Error("the script doesn't look for the words that mark a fork as being done")
	}
}

// What the drawing's own files have outside ASCII. A character that the
// page's fonts lack, wherever it is in the page, even hidden, makes every
// layout of the drawing's texts look for a font that has it, and zooming
// slower: a "⑂" in a button made each 2.8 ms slower. So an icon is drawn,
// and a character that isn't among these is added only after measuring
// zooming with it, in Edge on Windows, where the page's fonts are Segoe UI
// and Microsoft YaHei.
var drawingCharacters = map[string]string{
	// Shown in the drawing's texts: in Segoe UI and in Microsoft YaHei.
	"…": "the end of a shortened text", "−": "the switch that folds",
	// Shown in the page around the drawing, as the page had them when
	// zooming was measured at about 2 ms a layout, with the drawing of 0094.
	"×": "the buttons that close", "’": "in sentences of the script", "▶": "playing", "❚": "pausing", "·": "between the counts",
	"←": "the buttons that move", "↑": "", "→": "", "↓": "", "▸": "the lists' markers", "▾": "", "🖼": "the attachments' icon",
	// Never shown: what is looked for in what people wrote.
	"：": "the colon that a title is cut at", "，": "punctuation that stays with the word before", "、": "", "。": "", "；": "", "！": "", "？": "", "）": "", "”": "",
}

func TestDrawingCharacters(t *testing.T) {
	for _, name := range []string{"static/explore.js", "static/style.css", "templates/explore.html"} {
		raw, err := files.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(raw), "\n") {
			for _, r := range line {
				if _, ok := drawingCharacters[string(r)]; r > 127 && !ok {
					t.Errorf("%s:%d has %q (U+%04X), which the page's fonts may lack: draw it instead, or measure zooming with it first", name, i+1, r, r)
				}
			}
		}
	}
}
