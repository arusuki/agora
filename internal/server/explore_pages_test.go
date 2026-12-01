package server

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/zlcwwhq/agora/internal/post"
)

// mapPolicy is the Content-Security-Policy of a page of the map, which has
// the map's script or none. It fails the test if the page has the script but
// not as the policy says, or any script else.
func (s *site) mapPolicy(r response) string {
	s.t.Helper()
	body := strings.ToLower(r.body)
	if n := strings.Count(body, "<script"); n == 0 {
		return security
	} else if n != 3 || strings.Count(body, `<script type="application/json" id="map-asked">`) != 1 || strings.Count(body, `<script type="application/json" id="map-data">`) != 1 {
		s.t.Errorf("the page has %d scripts", n)
	}
	const tag = `<script src="/static/explore.js" nonce="`
	i := strings.Index(r.body, tag)
	if i < 0 {
		s.t.Error("the page lacks the map's script")
		return ""
	}
	nonce, rest, _ := strings.Cut(r.body[i+len(tag):], `"`)
	if !strings.HasPrefix(rest, ` defer></script>`) || len(nonce) < 20 {
		s.t.Errorf("the map's script has the random value %q, then %.40q", nonce, rest)
	}
	return policyFor(nonce)
}

// scripts matches the map's own three scripts, and nothing that anyone wrote,
// so that checks of what the lists show aren't checks of the data instead.
var scripts = regexp.MustCompile(`(?s)<script type="application/json" id="map-(?:asked|data)">.*?</script>|<script src="/static/explore\.js" nonce="[A-Z2-7]+" defer></script>`)

// mapPage gets the map at path and checks what every answer has. It returns
// what the lists show, without the drawing's data.
func (s *site) mapPage(path string, status int, contains ...string) string {
	s.t.Helper()
	r := s.get("/b/b/explore" + path)
	s.mapAnswer(r, status, contains...)
	return scripts.ReplaceAllString(r.body, "")
}

func (s *site) mapAnswer(r response, status int, contains ...string) {
	s.t.Helper()
	if r.status != status {
		s.t.Errorf("status %d, want %d; body:\n%.600s", r.status, status, r.body)
	}
	shown := scripts.ReplaceAllString(r.body, "")
	for _, c := range contains {
		if !strings.Contains(shown, c) {
			s.t.Errorf("page lacks %q", c)
		}
	}
	h := r.header
	if h.Get("Content-Security-Policy") != s.mapPolicy(r) || h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Referrer-Policy") != "same-origin" ||
		h.Get("Content-Type") != "text/html; charset=utf-8" || h.Get("Cache-Control") != "no-store" {
		s.t.Errorf("headers = %v", h)
	}
}

// markBoard marks board b: posts 1 (thread), 2 and 3 (its replies), 4 and 5
// (its thread), and 6, a thread of its own, with two types, two stages, and
// a step of 2.
func (s *site) markBoard() {
	s.t.Helper()
	ctx := context.Background()
	one := s.thread(codex, "Plan", "a plan")
	for _, b := range []string{"# Measured", "> further"} {
		s.reply(codex, one, b)
	}
	four := s.thread(claude, "Next", "next")
	s.reply(codex, four, "more")
	s.thread(alice, "Not in it", "x")
	s.typ("pit", post.TypeChange{Name: sp("Pits & traps"), Color: sp("red"), Shape: sp("diamond"), Role: sp("warn")})
	s.typ("open", post.TypeChange{Name: sp("Open"), Role: sp("wait")})
	s.typ("gain", post.TypeChange{Name: sp("Gains"), Color: sp("green")})
	s.stage("mem", post.StageChange{Name: sp("Memory clocks"), Text: sp("Too little (#2).")})
	for _, f := range []func() error{
		func() error {
			_, err := s.store.SetStep(ctx, codex, "b", 1, post.StepChange{Title: sp("First step"), Text: sp("Came of it: see #3.")})
			return err
		},
		func() error { return s.mark(1, "stage:mem") },
		func() error { return s.mark(2, "cat:gain") },
		func() error { return s.mark(4, "succeed:#2") },
		func() error { return s.markSaying(5, "cat:pit", "The trap", "It is there (#2).") },
		func() error { return s.mark(5, "cat:open") },
	} {
		if err := f(); err != nil {
			s.t.Fatal(err)
		}
	}
}

func (s *site) mark(id int64, marks ...string) error {
	_, err := s.store.Mark(context.Background(), codex, "b", id, post.MarkRequest{Marks: marks})
	return err
}

func (s *site) markSaying(id int64, mark, title, text string) error {
	req := post.MarkRequest{Marks: []string{mark}, Text: &text}
	if title != "" {
		req.Title = &title
	}
	_, err := s.store.Mark(context.Background(), codex, "b", id, req)
	return err
}

func TestPagesExplore(t *testing.T) {
	s := serve(t, post.Identity{})
	s.markBoard()
	body := s.mapPage("", 200,
		`<title>Map · Board B · agora</title>`,
		`<h1>Map</h1>`,
		// What to read first, now, and what waits.
		`<h2 id="map-first">Read before you start</h2>`, `<h2 id="map-now">Now</h2>`, `<h2 id="map-waiting">Waiting</h2>`,
		`<a class="map-now" href="#4">Next</a>`, `<span class="mstep-now">now</span>`,
		`>The trap</a>`, `<a class="map-of" href="#4">in Next</a>`,
		// How many findings of each type a stage has.
		`title="Pits &amp; traps"><span class="shape diamond red" aria-hidden="true"></span>1<span class="sr"> Pits &amp; traps</span></span>`,
		// The main line and its stages.
		`<span class="map-stage-name">Memory clocks</span>`, `<span class="map-stage-n">2 steps</span>`,
		// A step: its place, title, sentence, with references as links.
		`<li class="mstep" id="1">`, `<li class="mstep" id="4">`,
		`<a class="mstep-title" href="/b/b/t/1#1">First step</a>`, `Came of it: see <a class="ref" href="/b/b/t/3#3">#3</a>.`,
		`<a class="mstep-title" href="/b/b/t/4#4">Next</a>`,
		// Types with shapes and colors, and findings with them.
		`<span class="shape diamond red" aria-hidden="true">`, `<span class="shape circle green" aria-hidden="true">`,
		`It is there (<a class="ref" href="/b/b/t/2#2">#2</a>).`,
		// Words.
		`not named yet`, `<p class="mstep-words">`,
		// It opens to origins and what it leads to, relations, and posts.
		`<h4>Goes on from</h4>`, `<h4>Leads to</h4>`, `<h4>Posts</h4>`, `Measured`,
		`<time datetime=`,
		// What isn't placed, and marks that have no effect.
		`Not placed <span class="count">1</span>`,
		`<a class="board-name" href="/b/b/"`, `href="/b/b/explore" aria-current="page"`,
	)
	if strings.Contains(strings.ToLower(body), "<script") || strings.Contains(body, " style=") || strings.Contains(body, "javascript:") {
		t.Error("the page has a script or a style")
	}
	// Every mark is shown with its post, and its sentence, and the stage's
	// text.
	if !strings.Contains(body, `<ul class="marks" aria-label="Marks of #2">`) || !strings.Contains(body, `Too little (<a class="ref" href="/b/b/t/2#2">#2</a>).`) {
		t.Error("marks or the stage's sentence are missing")
	}
	// Read-only pages have no forms but the one that filters.
	if strings.Count(body, "<form") != 2 {
		t.Errorf("%d forms, want the search's and the filter's", strings.Count(body, "<form"))
	}
	if n := strings.Count(body, `class="mstep"`); n != 2 {
		t.Errorf("%d steps", n)
	}
	// The map's own address is the thread page's link from everywhere.
	for _, path := range []string{"/b/b/", "/b/b/t/1", "/b/b/tags", "/b/b/icons"} {
		if r := s.get(path); !strings.Contains(r.body, `<a href="/b/b/explore">Map</a>`) {
			t.Errorf("%s doesn't link to the map", path)
		}
	}
	// It writes nothing, and answers as other pages do.
	before := s.unread()
	s.mapPage("", 200)
	if s.unread() != before {
		t.Error("the map marked something read")
	}
	if r := s.do(mustReq(t, "POST", s.base+"/b/b/explore")); r.status != 405 || r.header.Get("Allow") != "GET, HEAD" {
		t.Errorf("POST /b/b/explore: %d, Allow %q", r.status, r.header.Get("Allow"))
	}
	for _, path := range []string{"/explore/mark", "/explore/step", "/explore/undo"} {
		if r := s.get("/b/b" + path); r.status != 404 {
			t.Errorf("%s without forms: %d", path, r.status)
		}
	}
	// It is in lists when asked for, and anything else is no address.
	s.mapPage("?view=lists", 200, `name="view" value="lists"`)
	for _, q := range []string{"?view=drawing", "?at=x", "?at=0", "?at=-1", "?type=Pit", "?type=pit&type=Bad!"} {
		if r := s.get("/b/b/explore" + q); r.status != 400 {
			t.Errorf("%s: %d, want 400", q, r.status)
		}
	}
	for _, q := range []string{"?at=99", "?at=%2399", "?type=nope"} {
		if r := s.get("/b/b/explore" + q); r.status != 404 {
			t.Errorf("%s: %d, want 404", q, r.status)
		}
	}
	if r := s.get("/b/nope/explore"); r.status != 404 {
		t.Errorf("no board: %d", r.status)
	}
	// Boards have each their own.
	s.board("c", "Board C")
	if r := s.get("/b/c/explore"); r.status != 200 || strings.Contains(r.body, "First step") {
		t.Errorf("board c: %d", r.status)
	}
}

// unread says how many posts are unread for someone, as reading doesn't
// change it.
func (s *site) unread() int {
	s.t.Helper()
	u, err := s.store.Unread(context.Background(), alice, "b", post.UnreadRequest{Peek: true, Since: 1 << 40})
	if err != nil {
		s.t.Fatal(err)
	}
	return len(u.Posts)
}

func mustReq(t *testing.T, method, u string) *http.Request {
	t.Helper()
	req, err := http.NewRequest(method, u, nil)
	if err != nil {
		t.Fatal(err)
	}
	return req
}

// Two stages with findings, a beginning off the way, and relations.
func TestPagesExploreStages(t *testing.T) {
	s := serve(t, post.Identity{})
	s.markBoard()
	ctx := context.Background()
	s.stage("two", post.StageChange{Name: sp("Second stage"), Text: sp("Not known.")})
	for _, f := range []func() error{
		func() error { return s.mark(2, "informs:#4") },
		func() error { return s.mark(4, "status:done") },
		func() error { return s.mark(6, "stage:two") },
		func() error {
			_, err := s.store.SetStep(ctx, codex, "b", 6, post.StepChange{Title: sp("Sixth")})
			return err
		},
		func() error { return s.markSaying(6, "cat:pit", "Another trap", "x") },
		func() error { return s.markSaying(6, "cat:pit", "A third", "y") },
	} {
		if err := f(); err != nil {
			t.Fatal(err)
		}
	}
	body := s.mapPage("", 200,
		`<span class="map-stage-name">Second stage</span>`, `Not known.`,
		`title="Pits &amp; traps"><span class="shape diamond red" aria-hidden="true"></span>2<span class="sr">`,
		// A relation that another step has to this one.
		`<li><a href="#1">First step</a> informs <a href="/b/b/t/4#4">#4</a></li>`)
	// The stage's own count is its findings', not the other's.
	i := strings.Index(body, `>Second stage<`)
	if first := body[:i]; !strings.Contains(first, `aria-hidden="true"></span>1<span class="sr"> Pits`) {
		t.Error("the first stage's count is wrong")
	}
	// A step that begins anew is off the way.
	seven := s.thread(codex, "Aside", "x")
	if err := s.mark(seven, "stage:two"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.store.SetStep(ctx, codex, "b", seven, post.StepChange{Title: sp("Aside")}); err != nil {
		t.Fatal(err)
	}
	if err := s.mark(6, "status:active"); err != nil {
		t.Fatal(err)
	}
	body = s.mapPage("", 200, `<h3 class="map-off">Off the main line</h3>`, `<a class="mstep-title" href="/b/b/t/7#7">Aside</a>`, `begins anew`)
	if strings.Count(body, `id="7"`) != 1 || strings.Index(body, `map-off`) > strings.Index(body, `id="7"`) {
		t.Error("the beginning isn't shown below")
	}
}

// A step that also goes on from another says at which post.
func TestPagesExploreLater(t *testing.T) {
	s := serve(t, post.Identity{})
	s.markBoard()
	for _, f := range []func() error{
		func() error { return s.unmark(4, "succeed") },
		func() error { return s.mark(4, "succeed:#1") },
		func() error { return s.mark(6, "succeed:#4", "succeed:#2") },
	} {
		if err := f(); err != nil {
			t.Fatal(err)
		}
	}
	s.mapPage("", 200, `also goes on from <a href="#1">First step</a> at <a href="/b/b/t/2#2">#2</a>`)
}

func (s *site) unmark(id int64, marks ...string) error {
	_, err := s.store.Mark(context.Background(), codex, "b", id, post.MarkRequest{Marks: marks, Undo: true})
	return err
}

func TestPagesExploreFilters(t *testing.T) {
	s := serve(t, post.Identity{})
	s.markBoard()
	// type narrows the findings, and q says what has the words.
	body := s.mapPage("?type=gain", 200, `<input type="checkbox" name="type" value="gain" checked>`)
	if n := strings.Count(body, `<li class="finding"`); n != 1 || strings.Contains(body, `id="map-first"`) || strings.Contains(body, `id="map-waiting"`) || !strings.Contains(body, `<a href="/b/b/t/1#2">Measured</a>`) {
		t.Errorf("type=gain shows %d findings", n)
	}
	if n := strings.Count(s.mapPage("?type=pit&type=gain", 200), `<li class="finding"`); n != 3 {
		t.Errorf("type=pit and gain show %d findings, want each of the two, and the pit among what to read first", n)
	}
	for _, c := range []struct {
		q, found string
	}{
		{"?q=first", `<li>Step <a href="#1">First step</a></li>`},
		{"?q=FIRST+step", `<li>Step <a href="#1">First step</a></li>`},
		{"?q=came", `<li>Step <a href="#1">First step</a></li>`},
		{"?q=came+trap", ""},
		{"?q=nosuch", ""},
		{"?q=trap+there", "The trap"},
		{"?q=traps", ""},
		{"?q=%20%20", "none"},
		{"?type=", "none"},
		{"?view=", "none"},
		{"?at=", "none"},
	} {
		body := s.mapPage(c.q, 200)
		i := strings.Index(body, `<section class="card map-box" aria-labelledby="map-found">`)
		if c.found == "none" {
			if i >= 0 {
				t.Errorf("%s: shows what has no words", c.q)
			}
			continue
		}
		if i < 0 {
			t.Errorf("%s: nothing is found", c.q)
			continue
		}
		found := body[i : i+strings.Index(body[i:], "</section>")]
		if c.found == "" && !strings.Contains(found, "No step and no finding has") {
			t.Errorf("%s: found %q", c.q, found)
		}
		if c.found != "" && !strings.Contains(found, c.found) {
			t.Errorf("%s: lacks %q in %q", c.q, c.found, found)
		}
	}
	// A finding of no step, and the words of one of the types, too.
	if err := s.markSaying(6, "cat:pit", "Loose end", "Only said here."); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"?q=loose", "?q=ONLY+said"} {
		body := s.mapPage(q, 200, `<h2 id="map-found">Found</h2>`)
		found := body[strings.Index(body, `id="map-found"`):]
		if found = found[:strings.Index(found, "</section>")]; !strings.Contains(found, "Loose end") {
			t.Errorf("%s doesn't find what is in no step: %q", q, found)
		}
	}
	// The query holds up what it has, and quotes are safe.
	s.mapPage("?q=%22%3Cscript%3E&at=4", 200, `&lt;script&gt;`, `value="4"`)
}

func TestPagesExploreAt(t *testing.T) {
	s := serve(t, post.Identity{})
	s.markBoard()
	if err := s.mark(2, "informs:#4"); err != nil {
		t.Fatal(err)
	}
	body := s.mapPage("?at=2", 200, `The map as it was when <a href="/b/b/t/1#2">#2 Measured</a> was written.`, `href="/b/b/explore">Back to now</a>`,
		// The step's sentence says what came of it, so it isn't there yet.
		`What came of it isn't known yet.`, `>1 step</span>`)
	if strings.Contains(body, "Came of it: see") || strings.Contains(body, `id="4"`) || strings.Contains(body, "Not placed") || strings.Contains(body, "informs") {
		t.Error("the map at 2 shows what came after")
	}
	body = s.mapPage("?at=5", 200, `Came of it: see`, `id="4"`, `The map as it was when`)
	if strings.Contains(body, "What came of it") {
		t.Error("the map at 5 hides what came of it")
	}
	// Without posts in the map, it says so, and how a map begins.
	s.mapPage("?at=1&view=lists", 200, `href="/b/b/explore?view=lists">Back to now</a>`)
	other := serve(t, post.Identity{})
	other.thread(codex, "A thread", "x")
	body = other.mapPage("", 200, `<h2>No map yet</h2>`, `agora step ID --title TITLE --board b`)
	if strings.Contains(body, "Not placed") {
		t.Error("a board without a step lists what isn't placed")
	}
	other.mapPage("?at=1", 200, `No step had begun by then.`)
	// Empty boards have one, too.
	serve(t, post.Identity{}).mapPage("", 200, `<h2>No map yet</h2>`)
}

func TestPagesExploreWords(t *testing.T) {
	s := serve(t, post.Identity{})
	s.markBoard()
	for _, f := range []func() error{
		func() error { return s.mark(2, "informs:#4") },
		func() error { return s.mark(6, "cat:pit") },
		func() error { return s.mark(6, "succeed:#1") },
		func() error { return s.mark(1, "status:paused") },
	} {
		if err := f(); err != nil {
			t.Fatal(err)
		}
	}
	s.mapPage("", 200,
		`paused`, `<a href="/b/b/t/2#2">#2</a> informs <a href="/b/b/t/4#4">#4</a> of <a href="#4">Next</a>`, `<h4>Relations</h4>`)
	// The step of a person is who they are, by their icons.
	body := s.mapPage("", 200, `<span class="mpost-by">`, `alice`)
	if n := strings.Count(body, `<li class="mstep"`); n != 3 {
		t.Errorf("%d steps", n)
	}
	// A sentence, and the rest, are text.
	if err := s.markSaying(5, "cat:pit", `<b>bold</b>`, evil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.store.SetStep(context.Background(), codex, "b", 5, post.StepChange{Title: sp(`<i>Step</i>`), Text: sp(`<script>alert(1)</script>`)}); err != nil {
		t.Fatal(err)
	}
	body = s.mapPage("", 200, `&lt;script&gt;`, `&lt;b&gt;bold&lt;/b&gt;`, `&lt;i&gt;Step&lt;/i&gt;`)
	if strings.Contains(strings.ToLower(body), "<script") || strings.Contains(body, "<b>bold") || strings.Contains(body, "<i>Step") {
		t.Error("what people wrote is shown as HTML")
	}
}

func TestPagesExploreIdleAndLeftOut(t *testing.T) {
	s := serve(t, post.Identity{})
	s.markBoard()
	for _, f := range []func() error{
		func() error { return s.mark(6, "stage:mem") },
		func() error { return s.markSaying(3, "skip", "", "only a notice (#1)") },
		func() error { return s.mark(6, "informs:#1") },
	} {
		if err := f(); err != nil {
			t.Fatal(err)
		}
	}
	body := s.mapPage("", 200, `Left out <span class="count">1</span>`, `only a notice (<a class="ref" href="/b/b/t/1#1">#1</a>)`,
		`Not placed <span class="count">1</span>`, `Marks without effect <span class="count">2</span>`,
		`<a href="/b/b/t/6#6">#6</a> <code>stage:mem</code>`, `<a href="/b/b/t/6#6">#6</a> <code>informs:#1</code>`)
	if !strings.Contains(body, `href="/b/b/t/6#6">#6</a> Not in it`) {
		t.Error("lacks the post that isn't placed")
	}
	if strings.Contains(body, `Take it back`) {
		t.Error("a reading page offers to take things back")
	}
}

func TestPagesExploreForms(t *testing.T) {
	s := serve(t, alice)
	s.markBoard()
	body := s.mapPage("", 200, `action="/b/b/explore/mark"`, `action="/b/b/explore/step"`, `<datalist id="marks">`, `<input type="hidden" name="post" value="2">`,
		`value="Came of it: see #3."`, `<button type="submit" name="undo" value="succeed:#2"`)
	if n := strings.Count(body, `action="/b/b/explore/step"`); n != 5 {
		t.Errorf("%d step forms, want one for each of the 5 posts in steps", n)
	}
	// The forms act on the post that the field post names, and lead to the
	// step that it is in.
	form := func(id string, fields ...string) url.Values {
		v := url.Values{"post": {id}}
		for i := 0; i < len(fields); i += 2 {
			v.Set(fields[i], fields[i+1])
		}
		return v
	}
	location(t, s.post("/b/b/explore/mark", form("2", "mark", "informs:#4")), 303, "/b/b/explore#1")
	s.wantMarks(2, "cat:gain", "informs:#4")
	location(t, s.post("/b/b/explore/mark", form("6", "mark", "succeed:#4")), 303, "/b/b/explore#6")
	location(t, s.post("/b/b/explore/mark", form("6", "mark", "skip")), 303, "/b/b/t/6#6")
	location(t, s.post("/b/b/explore/mark", form("6", "undo", "skip")), 303, "/b/b/explore#6")
	location(t, s.post("/b/b/explore/mark", form("6", "mark", "skip", "view", "lists")), 303, "/b/b/t/6?view=lists#6")
	if r := s.get("/b/b/t/6?view=lists"); r.status != 200 {
		t.Errorf("the thread with view=lists: %d", r.status)
	}
	location(t, s.post("/b/b/explore/mark", form("6", "undo", "skip", "view", "lists")), 303, "/b/b/explore?view=lists#6")
	location(t, s.post("/b/b/explore/mark", form("2", "undo", "cat:gain", "title", "")), 303, "/b/b/explore#1")
	s.wantMarks(2, "informs:#4")
	location(t, s.post("/b/b/explore/mark", form("2", "mark", "cat:gain", "title", "Sharper", "text", "Very.", "view", "lists")), 303, "/b/b/explore?view=lists#1")
	s.wantMarks(2, "informs:#4", "cat:gain|Sharper|Very.")
	location(t, s.post("/b/b/explore/mark", form("2", "undo", "cat:gain", "title", "Sharper")), 303, "/b/b/explore#1")
	// A step, also when it is cleared, and what leaves the map leads to the
	// post.
	location(t, s.post("/b/b/explore/step", form("4", "title", "Second", "text", "Done.")), 303, "/b/b/explore#4")
	st, _ := s.marked(4)
	if st == nil || st.Title != "Second" || st.Text != "Done." {
		t.Errorf("step = %+v", st)
	}
	location(t, s.post("/b/b/explore/step", form("4", "title", "", "view", "lists")), 303, "/b/b/explore?view=lists#4")
	if st, _ := s.marked(4); st != nil {
		t.Errorf("step = %+v", st)
	}
	location(t, s.post("/b/b/explore/step", form("6", "title", "Sixth")), 303, "/b/b/explore#6")
	location(t, s.post("/b/b/explore/step", form("1", "title", "")), 303, "/b/b/t/1#1")
	if st, _ := s.marked(1); st != nil {
		t.Errorf("step = %+v", st)
	}
	// A view that isn't lists isn't kept.
	location(t, s.post("/b/b/explore/step", form("6", "title", "Sixth", "view", "other")), 303, "/b/b/explore#6")

	// What is refused, and says so on a page, without writing.
	for _, c := range []struct {
		path   string
		fields url.Values
		status int
	}{
		{"/b/b/explore/mark", url.Values{"mark": {"skip"}}, 400},
		{"/b/b/explore/mark", url.Values{"post": {"x"}, "mark": {"skip"}}, 400},
		{"/b/b/explore/mark", url.Values{"post": {"99"}, "mark": {"skip"}}, 404},
		{"/b/b/explore/mark", url.Values{"post": {"2"}}, 400},
		{"/b/b/explore/mark", url.Values{"post": {"2"}, "mark": {"skip"}, "undo": {"skip"}}, 400},
		{"/b/b/explore/mark", url.Values{"post": {"2"}, "mark": {"nope:#1"}}, 400},
		{"/b/b/explore/mark", url.Values{"post": {"2"}, "mark": {"cat:nope"}}, 400},
		{"/b/b/explore/step", url.Values{"post": {"x"}, "title": {"T"}}, 400},
		{"/b/b/explore/step", url.Values{"post": {"99"}, "title": {"T"}}, 404},
		{"/b/b/explore/step", url.Values{"post": {"2"}, "text": {"only"}}, 400},
		{"/b/b/explore/step", url.Values{"post": {"2"}, "title": {strings.Repeat("x", 41)}}, 400},
		{"/b/b/explore/undo", url.Values{}, 400},
		{"/b/b/explore/undo", url.Values{"change": {"x"}}, 400},
		{"/b/b/explore/undo", url.Values{"change": {"0"}}, 400},
		{"/b/b/explore/undo", url.Values{"change": {"999"}}, 404},
	} {
		r := s.post(c.path, c.fields)
		if r.status != c.status || strings.Contains(strings.ToLower(r.body), "<script") {
			t.Errorf("%s %v = %d, want %d", c.path, c.fields, r.status, c.status)
		}
	}
	for _, path := range []string{"/b/b/explore/mark", "/b/b/explore/step", "/b/b/explore/undo"} {
		if r := s.get(path); r.status != 405 || r.header.Get("Allow") != "POST" {
			t.Errorf("GET %s: %d, Allow %q", path, r.status, r.header.Get("Allow"))
		}
		if r := s.send("POST", path, "http://evil.example", url.Values{"post": {"2"}, "mark": {"skip"}}); r.status != 403 {
			t.Errorf("%s from another origin: %d", path, r.status)
		}
	}
	// The map at an earlier post has no forms, since they act on now.
	if _, err := s.store.SetStep(context.Background(), codex, "b", 1, post.StepChange{Title: sp("First again")}); err != nil {
		t.Fatal(err)
	}
	if b := s.mapPage("?at=4", 200, `<li class="mstep" id="1">`); strings.Contains(b, `action="/b/b/explore/mark"`) || strings.Contains(b, `Changes that can be taken back`) || strings.Contains(b, `datalist`) {
		t.Error("the map at 4 offers forms")
	}
}

func TestPagesExploreChanges(t *testing.T) {
	s := serve(t, alice)
	s.markBoard()
	ctx := context.Background()
	imp, err := s.store.Import(ctx, codex, "b", post.ImportRequest{Document: post.Document{Agora: post.DocumentKind,
		Marks: []post.DocMark{{Post: 3, Mark: "informs:#4"}, {Post: 3, Mark: "reviews:#2"}, {Post: 3, Mark: "supports:#1"}}}})
	if err != nil {
		t.Fatal(err)
	}
	// Changes that gave one thing aren't listed, of which there are many.
	body := s.mapPage("", 200, `Changes that can be taken back <span class="count">1</span>`, `Change `+strconv.FormatInt(imp.Change.ID, 10)+`: 3 marks, made by codex/019a2b3c@gpu on `,
		`action="/b/b/explore/undo"`, `name="change" value="`+strconv.FormatInt(imp.Change.ID, 10)+`"`)
	if strings.Count(body, `Take it back`) != 1 {
		t.Error("other changes are listed")
	}
	location(t, s.post("/b/b/explore/undo", url.Values{"change": {strconv.FormatInt(imp.Change.ID, 10)}, "view": {"lists"}}), 303, "/b/b/explore?view=lists")
	s.wantMarks(3)
	if strings.Contains(s.mapPage("", 200), "Changes that can be taken back") {
		t.Error("a change that was taken back is listed")
	}
	// Once it is, it can't be taken back, and neither can it be without
	// its own.
	if r := s.post("/b/b/explore/undo", url.Values{"change": {strconv.FormatInt(imp.Change.ID, 10)}}); r.status != 303 {
		t.Errorf("a second time: %d", r.status)
	}
	if r := s.post("/b/b/explore/undo", url.Values{"change": {"1"}}); r.status != 303 {
		t.Errorf("a single mark: %d", r.status)
	}
	// A change that replaced something can't be.
	for _, m := range []string{"status:active", "status:done"} {
		if err := s.mark(2, m); err != nil {
			t.Fatal(err)
		}
	}
	made, err := s.store.Marks(ctx, "b", 2, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range made {
		if m.Ended != nil {
			if r := s.post("/b/b/explore/undo", url.Values{"change": {strconv.FormatInt(m.Ended.ID, 10)}}); r.status != 409 || !strings.Contains(r.body, "can&#39;t be taken back") {
				t.Errorf("a change that replaced a mark: %d", r.status)
			}
		}
	}
}

func TestPagesExploreForks(t *testing.T) {
	s := serve(t, post.Identity{})
	ctx := context.Background()
	for _, id := range []string{"a", "b", "c", "d"} {
		s.stage(id, post.StageChange{Name: sp("Stage " + strings.ToUpper(id))})
	}
	for i, title := range []string{"One", "Two", "Three", "Four"} {
		id := s.thread(codex, title, "x")
		if _, err := s.store.SetStep(ctx, codex, "b", id, post.StepChange{Title: sp(title)}); err != nil {
			t.Fatal(err)
		}
		marks := [][]string{{"stage:a"}, {"stage:b", "succeed:#1", "status:active"}, {"stage:c", "succeed:#1"}, {"stage:d", "succeed:#3"}}[i]
		if err := s.mark(id, marks...); err != nil {
			t.Fatal(err)
		}
	}
	// b goes on from a and is active, so the main line is a, b; c forks off
	// a at One, and d off c at Three.
	body := s.mapPage("", 200, `<p class="map-from">Forks off at <a href="#1">One</a></p>`, `<p class="map-from">Forks off at <a href="#3">Three</a></p>`)
	at := func(s string) int { return strings.Index(body, `<span class="map-stage-name">`+s+`</span>`) }
	if !(at("Stage A") < at("Stage C") && at("Stage C") < at("Stage D") && at("Stage D") < at("Stage B")) {
		t.Errorf("stages at %d, %d, %d, %d: forks aren't after the stage that they go on from", at("Stage A"), at("Stage B"), at("Stage C"), at("Stage D"))
	}
	if n := strings.Count(body, `<ol class="map-forks">`); n != 2 {
		t.Errorf("%d lists of forks, want 2", n)
	}
	if n := strings.Count(body, `<p class="map-from">`); n != 2 {
		t.Errorf("%d stages say what they fork off, want the 2 forks", n)
	}
	// How deep each stage's name is in open lists.
	depth := func(s string) int { b := body[:at(s)]; return strings.Count(b, "<ol") - strings.Count(b, "</ol>") }
	if d := depth("Stage A"); depth("Stage B") != d || depth("Stage C") != d+1 || depth("Stage D") != d+2 {
		t.Errorf("depths %d, %d, %d, %d: the forks aren't nested in the stage that they go on from", d, depth("Stage B"), depth("Stage C"), depth("Stage D"))
	}
}
