package server

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/zlcwwhq/agora/internal/client"
	"github.com/zlcwwhq/agora/internal/post"
)

func TestAPIMarks(t *testing.T) {
	base, _ := start(t, post.Identity{})
	ctx := context.Background()
	cx := client.New(base, "b", codex)
	root, err := cx.Post(ctx, post.NewThread{Title: "Plan", Body: "a plan"})
	if err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if _, err := cx.Reply(ctx, root.ID, post.NewReply{Body: "more"}); err != nil {
			t.Fatal(err)
		}
	}
	raw := func(method, path, author, body string) (int, http.Header, string) {
		t.Helper()
		req, _ := http.NewRequest(method, base+"/api/boards/b"+path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if author != "" {
			req.Header.Set(AuthorHeader, author)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		data, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, resp.Header, strings.TrimSpace(string(data))
	}
	// want is a request and its answer, where $C stands for any change.
	want := func(method, path, body string, code int, answer string) {
		t.Helper()
		got, _, b := raw(method, path, codex.Header(), body)
		if got != code || anyChange(b) != answer {
			t.Errorf("%s %s %s = %d\n%s\nwant %d\n%s", method, path, body, got, anyChange(b), code, answer)
		}
	}

	// Posts without any say so, everywhere.
	if _, _, b := raw("GET", "/posts/1", "", ""); strings.Count(b, `"marks":[],"step":null,"attachments":[]`) != 4 {
		t.Errorf("show: %s", b)
	}
	if _, _, b := raw("POST", "/unread", alice.Header(), `{"peek": true, "since": 3600}`); strings.Count(b, `"marks":[],"step":null`) != 4 {
		t.Errorf("unread: %s", b)
	}
	if _, _, b := raw("PATCH", "/posts/2", codex.Header(), `{"body": "edited"}`); !strings.Contains(b, `"marks":[],"step":null`) {
		t.Errorf("edit: %s", b)
	}
	for _, path := range []string{"/marks", "/steps", "/types", "/stages", "/marks?post=2&all=true", "/types?all=false"} {
		want("GET", path, "", 200, `[]`)
	}

	// Types and stages.
	want("PATCH", "/types/pit", `{"name": "Pits", "color": "red", "role": "warn", "text": "Read first."}`, 201,
		`{"board":"b","id":"pit","name":"Pits","text":"Read first.","color":"red","shape":"circle","role":"warn","marks":0,"given":$C,"ended":null}`)
	want("PATCH", "/types/pit", `{"shape": "diamond", "text": ""}`, 200,
		`{"board":"b","id":"pit","name":"Pits","text":"","color":"red","shape":"diamond","role":"warn","marks":0,"given":$C,"ended":null}`)
	want("PATCH", "/types/gain", `{}`, 201, `{"board":"b","id":"gain","name":"gain","text":"","color":"gray","shape":"circle","role":"none","marks":0,"given":$C,"ended":null}`)
	want("PATCH", "/stages/mem", `{"name": "Memory"}`, 201, `{"board":"b","id":"mem","name":"Memory","text":"","marks":0,"given":$C,"ended":null}`)
	want("PATCH", "/stages/mem", `{"text": "Too little."}`, 200, `{"board":"b","id":"mem","name":"Memory","text":"Too little.","marks":0,"given":$C,"ended":null}`)

	// Marks.
	plain := `{"post":2,"mark":"succeed:#1","key":"succeed","to":1,"word":"","title":"","text":"","refs":[],"given":$C,"ended":null}`
	stage := `{"post":2,"mark":"stage:mem","key":"stage","to":null,"word":"mem","title":"","text":"","refs":[],"given":$C,"ended":null}`
	pit := `{"post":2,"mark":"cat:pit","key":"cat","to":null,"word":"pit","title":"Lag","text":"Up to 100 ms (#3, #99).","refs":[3],"given":$C,"ended":null}`
	want("POST", "/posts/2/marks", `{"marks": ["succeed:1", "stage:mem"]}`, 200, `{"id":2,"thread":1,"marks":[`+plain+`,`+stage+`]}`)
	want("POST", "/posts/2/marks", `{"marks": ["cat:pit"], "title": "Lag", "text": "Up to 100 ms (#3, #99)."}`, 200, `{"id":2,"thread":1,"marks":[`+plain+`,`+stage+`,`+pit+`]}`)
	want("GET", "/marks?post=2", "", 200, `[`+plain+`,`+stage+`,`+pit+`]`)
	want("POST", "/posts/2/marks", `{"marks": ["stage"], "undo": true}`, 200, `{"id":2,"thread":1,"marks":[`+plain+`,`+pit+`]}`)
	want("POST", "/posts/2/marks", `{"marks": ["cat:pit"], "title": "", "undo": true}`, 200, `{"id":2,"thread":1,"marks":[`+plain+`,`+pit+`]}`)
	want("GET", "/marks", "", 200, `[`+plain+`,`+pit+`]`)
	want("GET", "/marks?all=true", "", 200, `[`+plain+`,`+strings.Replace(stage, `"ended":null`, `"ended":$C`, 1)+`,`+pit+`]`)
	want("GET", "/types", "", 200, `[{"board":"b","id":"pit","name":"Pits","text":"","color":"red","shape":"diamond","role":"warn","marks":1,"given":$C,"ended":null},`+
		`{"board":"b","id":"gain","name":"gain","text":"","color":"gray","shape":"circle","role":"none","marks":0,"given":$C,"ended":null}]`)
	want("DELETE", "/types/gain", "", 200, `{"board":"b","id":"gain","name":"gain","text":"","color":"gray","shape":"circle","role":"none","marks":0,"given":$C,"ended":$C}`)
	want("DELETE", "/stages/mem", "", 200, `{"board":"b","id":"mem","name":"Memory","text":"Too little.","marks":0,"given":$C,"ended":$C}`)
	want("GET", "/stages", "", 200, `[]`)

	// Steps.
	step := `{"post":3,"title":"Can it be set?","text":"Yes (#2).","refs":[2],"given":$C,"ended":null}`
	want("GET", "/posts/3/step", "", 200, `{"id":3,"thread":1,"step":null}`)
	want("PATCH", "/posts/3/step", `{"title": "Can it be set?", "text": "Yes (#2)."}`, 200, `{"id":3,"thread":1,"step":`+step+`}`)
	want("GET", "/posts/3/step", "", 200, `{"id":3,"thread":1,"step":`+step+`}`)
	want("GET", "/steps", "", 200, `[`+step+`]`)
	want("DELETE", "/posts/3/step", "", 200, `{"id":3,"thread":1,"step":null}`)
	want("DELETE", "/posts/3/step", "", 200, `{"id":3,"thread":1,"step":null}`)
	want("GET", "/steps?all=true", "", 200, `[`+strings.Replace(step, `"ended":null`, `"ended":$C`, 1)+`]`)
	if _, _, b := raw("GET", "/posts/1", "", ""); !strings.Contains(anyChange(b), `},"marks":[`+plain+`,`+pit+`],"step":null,"attachments":[]`) {
		t.Errorf("show: %s", anyChange(b))
	}

	long := strings.Repeat("x", 281)
	for _, c := range []struct {
		method, path, author, body string
		want                       int
	}{
		{"POST", "/posts/2/marks", codex.Header(), `{}`, 400},
		{"POST", "/posts/2/marks", codex.Header(), `{"marks": []}`, 400},
		{"POST", "/posts/2/marks", codex.Header(), `{"marks": ["nope:#1"]}`, 400},
		{"POST", "/posts/2/marks", codex.Header(), `{"marks": ["succeed:#2"]}`, 400},
		{"POST", "/posts/2/marks", codex.Header(), `{"marks": ["succeed:#3"]}`, 400},
		{"POST", "/posts/2/marks", codex.Header(), `{"marks": ["informs:#2"]}`, 400},
		{"POST", "/posts/2/marks", codex.Header(), `{"marks": ["informs:#9"]}`, 400},
		{"POST", "/posts/2/marks", codex.Header(), `{"marks": ["cat:nope"]}`, 400},
		{"POST", "/posts/2/marks", codex.Header(), `{"marks": ["stage:nope"]}`, 400},
		{"POST", "/posts/2/marks", codex.Header(), `{"marks": ["cat:pit"], "title": "` + long[:41] + `"}`, 400},
		{"POST", "/posts/2/marks", codex.Header(), `{"marks": ["cat:pit"], "text": "` + long + `"}`, 400},
		{"POST", "/posts/2/marks", codex.Header(), `{"marks": ["succeed:#1"], "title": "x"}`, 400},
		{"POST", "/posts/2/marks", codex.Header(), `{"marks": ["skip"], "label": "x"}`, 400},
		{"POST", "/posts/9/marks", codex.Header(), `{"marks": ["skip"]}`, 404},
		{"POST", "/posts/x/marks", codex.Header(), `{"marks": ["skip"]}`, 400},
		{"POST", "/posts/2/marks", "", `{"marks": ["skip"]}`, 400},
		{"PATCH", "/posts/3/step", codex.Header(), `{}`, 400},
		{"PATCH", "/posts/3/step", codex.Header(), `{"text": "x"}`, 400},
		{"PATCH", "/posts/3/step", codex.Header(), `{"title": ""}`, 400},
		{"PATCH", "/posts/3/step", codex.Header(), `{"title": "` + long[:41] + `"}`, 400},
		{"PATCH", "/posts/3/step", "", `{"title": "x"}`, 400},
		{"PATCH", "/posts/9/step", codex.Header(), `{"title": "x"}`, 404},
		{"DELETE", "/posts/9/step", codex.Header(), "", 404},
		{"DELETE", "/posts/3/step", "", "", 400},
		{"GET", "/posts/9/step", "", "", 404},
		{"GET", "/marks?post=9", "", "", 404},
		{"GET", "/marks?post=x", "", "", 400},
		{"GET", "/marks?all=yes", "", "", 400},
		{"GET", "/steps?all=1", "", "", 400},
		{"GET", "/types?all=TRUE", "", "", 400},
		{"GET", "/stages?all=no", "", "", 400},
		{"PATCH", "/types/Pit", codex.Header(), `{}`, 400},
		{"PATCH", "/types/new", codex.Header(), `{"color": "blue"}`, 400},
		{"PATCH", "/types/new", codex.Header(), `{"shape": "star"}`, 400},
		{"PATCH", "/types/new", codex.Header(), `{"role": ""}`, 400},
		{"PATCH", "/types/new", codex.Header(), `{"name": ""}`, 400},
		{"PATCH", "/types/new", codex.Header(), `{"id": "x"}`, 400},
		{"PATCH", "/types/new", "", `{}`, 400},
		{"PATCH", "/stages/new", codex.Header(), `{"color": "red"}`, 400},
		{"PATCH", "/stages/new", "", `{}`, 400},
		{"DELETE", "/types/pit", codex.Header(), "", 409},
		{"DELETE", "/types/nope", codex.Header(), "", 404},
		{"DELETE", "/types/Pit", codex.Header(), "", 400},
		{"DELETE", "/types/pit", "", "", 400},
		{"DELETE", "/stages/mem", codex.Header(), "", 404},
	} {
		if code, _, body := raw(c.method, c.path, c.author, c.body); code != c.want || !strings.HasPrefix(body, `{"error":`) {
			t.Errorf("%s %s %s: %d, want %d: %s", c.method, c.path, c.body, code, c.want, body)
		}
	}
	for path, allow := range map[string]string{
		"/posts/2/marks": "POST", "/posts/2/step": "GET, HEAD, PATCH, DELETE", "/marks": "GET, HEAD", "/steps": "GET, HEAD",
		"/types": "GET, HEAD", "/stages": "GET, HEAD", "/types/pit": "PATCH, DELETE", "/stages/mem": "PATCH, DELETE",
	} {
		if code, header, _ := raw("PUT", path, codex.Header(), ""); code != 405 || header.Get("Allow") != allow {
			t.Errorf("PUT %s: %d, Allow %q", path, code, header.Get("Allow"))
		}
	}
	// A board that doesn't exist.
	other := client.New(base, "nope", codex)
	for what, err := range map[string]error{
		"marks": errOf(other.Marks(ctx, 0, true)), "steps": errOf(other.Steps(ctx, false)), "types": errOf(other.Types(ctx, false)),
		"stages": errOf(other.Stages(ctx, true)), "mark": errOf(other.Mark(ctx, 1, post.MarkRequest{Marks: []string{"skip"}})),
		"a type": errOf(other.SetType(ctx, "pit", post.TypeChange{})),
	} {
		if post.KindOf(err) != post.NotFound {
			t.Errorf("%s of no board: %v", what, err)
		}
	}
	if got, err := cx.Marks(ctx, 2, false); err != nil || len(got) != 2 {
		t.Errorf("Marks = %v, %v", got, err)
	}
}

func errOf[T any](_ T, err error) error { return err }

// aChange is a change by codex, as api/cli.md writes it.
var aChange = regexp.MustCompile(`\{"id":[1-9][0-9]*,"time":"[^"]+","author":"codex/019a2b3c@gpu","carrier":"","model":""\}`)

// anyChange replaces every change in an answer by $C.
func anyChange(s string) string { return aChange.ReplaceAllLiteralString(s, "$C") }

// marked returns what marks a post has, as agora mark takes them.
func (s *site) marked(id int64) (*post.Step, []post.Mark) {
	s.t.Helper()
	p, err := s.store.Get(context.Background(), "b", id)
	if err != nil {
		s.t.Fatal(err)
	}
	return p.Step, p.Marks
}

func (s *site) wantMarks(id int64, want ...string) {
	s.t.Helper()
	_, ms := s.marked(id)
	var got []string
	for _, m := range ms {
		x := m.Mark
		if m.Title != "" || m.Text != "" {
			x += "|" + m.Title + "|" + m.Text
		}
		got = append(got, x)
	}
	if strings.Join(got, " & ") != strings.Join(want, " & ") {
		s.t.Errorf("#%d's marks = %q, want %q", id, got, want)
	}
}

func (s *site) typ(id string, c post.TypeChange) {
	s.t.Helper()
	if _, _, err := s.store.SetType(context.Background(), codex, "b", id, c); err != nil {
		s.t.Fatal(err)
	}
}

func (s *site) stage(id string, c post.StageChange) {
	s.t.Helper()
	if _, _, err := s.store.SetStage(context.Background(), codex, "b", id, c); err != nil {
		s.t.Fatal(err)
	}
}

func sp(s string) *string { return &s }

const evil = `<script>alert(1)</script> **b** <b>`

func TestPagesMark(t *testing.T) {
	s := serve(t, alice)
	ctx := context.Background()
	root := s.thread(codex, "Plan", "a plan")
	r := s.reply(claude, root, "done")
	s.typ("pit", post.TypeChange{Name: sp("Pits & traps"), Color: sp("red"), Shape: sp("diamond")})
	s.stage("mem", post.StageChange{Name: sp("Memory clocks?")})
	page := s.get("/b/b/t/1")
	// The form offers the keys and the board's types and stages.
	expect(t, page, 200, `action="/b/b/t/2/mark"`, `<option value="cat:pit">Pits &amp; traps</option>`, `<option value="stage:mem">Memory clocks?</option>`,
		`<option value="succeed:#">`, `<option value="part:#">`, `<option value="supersedes:#">`, `<option value="status:dropped">`, `<option value="skip">`,
		`id="mark-2" type="text" name="mark" list="marks"`)
	lacks(t, page, `class="marks"`, `class="step"`, `name="undo" value="cat`)

	// Its empty title and sentence are none, so that any mark can be given.
	give := func(mark, title, text string) response {
		t.Helper()
		return s.post("/b/b/t/2/mark", url.Values{"mark": {mark}, "title": {title}, "text": {text}})
	}
	location(t, give("succeed:#1", "", ""), 303, "/b/b/t/1#2")
	location(t, give(" informs:1 ", "", " "), 303, "/b/b/t/1#2")
	location(t, give("cat:pit", "Lag", "See #1, not #2 or #99."), 303, "/b/b/t/1#2")
	location(t, give("cat:pit", "", ""), 303, "/b/b/t/1#2")
	location(t, give("stage:mem", "", ""), 303, "/b/b/t/1#2")
	location(t, give("status:active", "", ""), 303, "/b/b/t/1#2")
	location(t, s.post("/b/b/t/2/mark", url.Values{"mark": {"skip"}}), 303, "/b/b/t/1#2")
	all := []string{"succeed:#1", "informs:#1", "cat:pit|Lag|See #1, not #2 or #99.", "cat:pit", "stage:mem", "status:active", "skip"}
	s.wantMarks(r, all...)
	if _, ms := s.marked(r); ms[0].Given.Author != "human/alice@laptop" {
		t.Errorf("the form marked as %q", ms[0].Given.Author)
	}

	page = s.get("/b/b/t/2")
	expect(t, page, 200,
		`<span class="mark-key">succeed</span> <a class="ref" href="/b/b/t/1#1">#1</a>`,
		`<span class="shape diamond red" aria-hidden="true"></span><span class="mark-key">Pits &amp; traps</span> <b>Lag</b> <span class="mark-text">See <a class="ref" href="/b/b/t/1#1">#1</a>, not #2 or #99.</span>`,
		`<span class="mark-key">stage</span> <span>Memory clocks?</span>`,
		`<span class="mark-key">status</span> <span>active</span>`,
		`<span class="mark-key">skip</span>`,
		`title="Given by human/alice@laptop on `,
		`name="undo" value="succeed:#1"`, `name="undo" value="cat:pit"`, `name="title" value="Lag"`)
	lacks(t, page, `href="/b/b/t/2#2">#2</a>, `, `#99</a>`)
	// They are in their order.
	last := -1
	for _, m := range []string{`value="succeed:#1" title`, `value="informs:#1" title`, `value="cat:pit" title`, `value="stage:mem" title`, `value="status:active" title`, `value="skip" title`} {
		i := strings.Index(page.body, m)
		if i <= last {
			t.Errorf("%s isn't in its place", m)
		}
		last = i
	}

	// Every mark's button takes it back, and only it, as the form sends it.
	for i, m := range []struct{ undo, title string }{{"cat:pit", ""}, {"succeed:#1", ""}, {"skip", ""}, {"cat:pit", "Lag"}, {"status:active", ""}, {"informs:#1", ""}, {"stage:mem", ""}} {
		location(t, s.post("/b/b/t/2/mark", url.Values{"undo": {m.undo}, "title": {m.title}}), 303, "/b/b/t/1#2")
		if _, ms := s.marked(r); len(ms) != len(all)-1-i {
			t.Errorf("after taking back %s: %d marks", m.undo, len(ms))
		}
	}
	s.wantMarks(r)
	// What the post doesn't have is taken back.
	location(t, s.post("/b/b/t/2/mark", url.Values{"undo": {"skip"}, "title": {""}}), 303, "/b/b/t/1#2")

	// Names, titles, and sentences are text, and roots have marks, too, as
	// do locked threads.
	yes := true
	s.changeThread(alice, root, post.ThreadChange{Locked: &yes})
	s.typ("evil", post.TypeChange{Name: sp(evil), Text: sp(evil)})
	s.stage("evil", post.StageChange{Name: sp(evil)})
	location(t, s.post("/b/b/t/1/mark", url.Values{"mark": {"cat:evil"}, "title": {evil}, "text": {evil}}), 303, "/b/b/t/1#1")
	location(t, s.post("/b/b/t/1/mark", url.Values{"mark": {"stage:evil"}}), 303, "/b/b/t/1#1")
	location(t, s.post("/b/b/t/1/step", url.Values{"title": {evil}, "text": {evil}}), 303, "/b/b/t/1#1")
	page = s.get("/b/b/t/1")
	expect(t, page, 200, `&lt;script&gt;alert(1)&lt;/script&gt; **b** &lt;b&gt;`)
	lacks(t, page, `<script`, `<strong>b</strong>`, `alert(1)</script>`)

	s.wantMarks(r)
	refuse := func(v url.Values, code int, text ...string) {
		t.Helper()
		expect(t, s.post("/b/b/t/2/mark", v), code, text...)
	}
	refuse(url.Values{"mark": {"skip"}, "undo": {"skip"}}, 400, "send one of them")
	refuse(url.Values{}, 400, "send one of them")
	refuse(url.Values{"mark": {""}}, 400, "Invalid mark")
	refuse(url.Values{"mark": {"cat:nope"}, "title": {"My title"}, "text": {"My sentence"}}, 400, "agora types set", "My title", "My sentence")
	refuse(url.Values{"mark": {"succeed:#2"}}, 400, "points to an earlier post")
	refuse(url.Values{"mark": {"informs:#2"}}, 400, "another post")
	refuse(url.Values{"mark": {"succeed:#1"}, "title": {"x"}}, 400, "has a title")
	refuse(url.Values{"mark": {"cat:pit"}, "title": {strings.Repeat("x", 41)}}, 400, "more than 40")
	refuse(url.Values{"mark": {"cat:pit"}, "text": {strings.Repeat("x", 281)}}, 400, "more than 280")
	refuse(url.Values{"undo": {"nope"}}, 400, "Invalid mark")
	expect(t, s.post("/b/b/t/9/mark", url.Values{"mark": {"skip"}}), 404)
	expect(t, s.post("/b/b/t/x/mark", url.Values{"mark": {"skip"}}), 400)
	s.wantMarks(r)

	// Two marks of which one can't be told aren't taken back.
	for _, title := range []string{"A", "B"} {
		if _, err := s.store.Mark(ctx, codex, "b", r, post.MarkRequest{Marks: []string{"cat:pit"}, Title: &title}); err != nil {
			t.Fatal(err)
		}
	}
	location(t, s.post("/b/b/t/2/mark", url.Values{"undo": {"cat:pit"}}), 303, "/b/b/t/1#2")
	s.wantMarks(r, "cat:pit|A|", "cat:pit|B|")
}

func TestPagesStep(t *testing.T) {
	s := serve(t, alice)
	root := s.thread(codex, "Plan", "a plan")
	r := s.reply(claude, root, "done")
	set := func(title, text string) response {
		t.Helper()
		return s.post("/b/b/t/2/step", url.Values{"title": {title}, "text": {text}})
	}
	// Both empty, without a step, change nothing.
	location(t, set("", " "), 303, "/b/b/t/1#2")
	location(t, set(" Can it be set? ", "Yes (#1)."), 303, "/b/b/t/1#2")
	st, _ := s.marked(r)
	if st == nil || st.Title != "Can it be set?" || st.Text != "Yes (#1)." || st.Given.Author != "human/alice@laptop" {
		t.Fatalf("step = %+v", st)
	}
	page := s.get("/b/b/t/1")
	expect(t, page, 200, `<b>Can it be set?</b> <span class="step-text">Yes (<a class="ref" href="/b/b/t/1#1">#1</a>).</span>`,
		`title="Set by human/alice@laptop on `,
		`id="step-title-2" type="text" name="title" value="Can it be set?"`, `name="text" value="Yes (#1)."`, `id="step-title-1" type="text" name="title" value=""`)
	// The form sets both.
	location(t, set("Can it?", ""), 303, "/b/b/t/1#2")
	if st, _ = s.marked(r); st == nil || st.Title != "Can it?" || st.Text != "" {
		t.Errorf("step = %+v", st)
	}
	expect(t, set("", "a sentence alone"), 400, "A step needs a title", "a sentence alone")
	expect(t, set(strings.Repeat("x", 41), ""), 400, "more than 40")
	expect(t, set("x", strings.Repeat("x", 281)), 400, "more than 280")
	if st, _ = s.marked(r); st == nil || st.Title != "Can it?" {
		t.Errorf("a refused form changed the step: %+v", st)
	}
	location(t, set("", ""), 303, "/b/b/t/1#2")
	if st, _ = s.marked(r); st != nil {
		t.Errorf("step = %+v", st)
	}
	expect(t, set("", "a sentence alone"), 400)
	expect(t, s.post("/b/b/t/9/step", url.Values{"title": {"x"}}), 404)
	expect(t, s.post("/b/b/t/9/step", url.Values{}), 404)

	for _, form := range []struct {
		path string
		v    url.Values
	}{{"/b/b/t/2/step", url.Values{"title": {"x"}}}, {"/b/b/t/2/mark", url.Values{"mark": {"skip"}}}} {
		expect(t, s.send(http.MethodPost, form.path, "http://evil.example", form.v), 403)
		expect(t, s.send(http.MethodPost, form.path, "", form.v), 403)
		if got := s.get(form.path); got.status != 405 || got.header.Get("Allow") != "POST" {
			t.Errorf("GET %s = %d, Allow %q", form.path, got.status, got.header.Get("Allow"))
		}
	}
	if st, ms := s.marked(r); st != nil || len(ms) != 0 {
		t.Errorf("a refused form did something: %+v, %+v", st, ms)
	}
}

func TestPagesThatOnlyReadShowMarks(t *testing.T) {
	s := serve(t, post.Identity{})
	ctx := post.WithVia(context.Background(), post.Via{Model: "gpt-5.5-codex"})
	root := s.thread(codex, "Plan", "a plan")
	s.reply(claude, root, "done")
	s.typ("pit", post.TypeChange{})
	for id, marks := range map[int64][]string{2: {"succeed:#1", "cat:pit"}} {
		if _, err := s.store.Mark(ctx, codex, "b", id, post.MarkRequest{Marks: marks}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.store.SetStep(ctx, codex, "b", 1, post.StepChange{Title: sp("First")}); err != nil {
		t.Fatal(err)
	}
	page := s.get("/b/b/t/1")
	expect(t, page, 200, `<b>First</b>`, `<span class="mark-key">succeed</span> <a class="ref" href="/b/b/t/1#1">#1</a>`,
		`<span class="shape circle gray" aria-hidden="true"></span><span class="mark-key">pit</span>`, `title="Given by codex/019a2b3c@gpu (gpt-5.5-codex) on `)
	lacks(t, page, "/t/1/step", "/t/2/mark", `<form class="mark`, `<datalist`, `name="undo"`)
	for id := 1; id <= 2; id++ {
		for _, what := range []string{"mark", "step"} {
			path := "/b/b/t/" + strconv.Itoa(id) + "/" + what
			expect(t, s.post(path, url.Values{"mark": {"skip"}, "title": {"x"}}), 404)
			expect(t, s.get(path), 404)
		}
	}
	s.wantMarks(2, "succeed:#1", "cat:pit")
}
