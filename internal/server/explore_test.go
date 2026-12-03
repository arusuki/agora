package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/zlcwwhq/agora/internal/client"
	"github.com/zlcwwhq/agora/internal/post"
)

// apiBoard is a server with the board b, which has 5 posts in two threads: 1
// with the replies 2 and 3, and 4 with the reply 5, and whose marks make a
// map.
type apiBoard struct {
	t       *testing.T
	base    string
	cx      *client.Client
	raw     func(method, path, author, body string) (int, http.Header, string)
	answers func(method, path, body string, code int, answer string)
}

func newAPIBoard(t *testing.T) *apiBoard {
	t.Helper()
	base, _ := start(t, post.Identity{})
	ctx := context.Background()
	b := &apiBoard{t: t, base: base, cx: client.New(base, "b", codex)}
	must := func(_ any, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(b.cx.Post(ctx, post.NewThread{Title: "Plan", Body: "a plan"}))
	must(b.cx.Reply(ctx, 1, post.NewReply{Body: "# Measured"}))
	must(b.cx.Reply(ctx, 1, post.NewReply{Body: "> more"}))
	must(b.cx.Post(ctx, post.NewThread{Title: "Next", Body: "next"}))
	must(b.cx.Reply(ctx, 4, post.NewReply{Body: "last"}))
	b.raw = func(method, path, author, body string) (int, http.Header, string) {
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
	b.answers = func(method, path, body string, code int, answer string) {
		t.Helper()
		got, _, s := b.raw(method, path, codex.Header(), body)
		if got != code || anyChange(s) != answer {
			t.Errorf("%s %s %s = %d\n%s\nwant %d\n%s", method, path, body, got, anyChange(s), code, answer)
		}
	}
	return b
}

func (b *apiBoard) mapped() {
	ctx := context.Background()
	for _, f := range []func() error{
		func() error {
			_, err := b.cx.SetType(ctx, "pit", post.TypeChange{Name: sp("Pits"), Color: sp("red"), Role: sp("warn")})
			return err
		},
		func() error {
			_, err := b.cx.SetType(ctx, "open", post.TypeChange{Role: sp("wait")})
			return err
		},
		func() error {
			_, err := b.cx.SetStage(ctx, "mem", post.StageChange{Name: sp("Memory"), Text: sp("Came of #1.")})
			return err
		},
		func() error {
			_, err := b.cx.SetStep(ctx, 1, post.StepChange{Title: sp("First"), Text: sp("Came of it (#2).")})
			return err
		},
		func() error { _, err := b.cx.Mark(ctx, 1, post.MarkRequest{Marks: []string{"stage:mem"}}); return err },
		func() error {
			_, err := b.cx.Mark(ctx, 4, post.MarkRequest{Marks: []string{"succeed:#2"}})
			return err
		},
		func() error {
			_, err := b.cx.Mark(ctx, 2, post.MarkRequest{Marks: []string{"cat:pit"}, Title: sp("Lags"), Text: sp("By 100 ms (#1).")})
			return err
		},
		func() error { _, err := b.cx.Mark(ctx, 5, post.MarkRequest{Marks: []string{"cat:open"}}); return err },
		func() error {
			_, err := b.cx.Mark(ctx, 5, post.MarkRequest{Marks: []string{"informs:#2"}})
			return err
		},
	} {
		if err := f(); err != nil {
			b.t.Fatal(err)
		}
	}
}

func TestAPIExplore(t *testing.T) {
	b := newAPIBoard(t)
	empty := `{"board":"b","at":null,"types":[],"stages":[],"steps":[],"now":null,"findings":[],"waiting":[],"unplaced":[` +
		`{"id":1,"thread":1,"heading":"Plan"},{"id":2,"thread":1,"heading":"Measured"},{"id":3,"thread":1,"heading":"more"},{"id":4,"thread":4,"heading":"Next"},{"id":5,"thread":4,"heading":"last"}],"skipped":[],"idle":[]}`
	b.answers("GET", "/explore", "", 200, empty)
	b.mapped()

	pit := `{"board":"b","id":"pit","name":"Pits","text":"","color":"red","shape":"circle","role":"warn","marks":1,"given":$C,"ended":null}`
	open := `{"board":"b","id":"open","name":"open","text":"","color":"gray","shape":"circle","role":"wait","marks":1,"given":$C,"ended":null}`
	findings := `{"post":2,"thread":1,"type":"pit","name":"Lags","text":"By 100 ms (#1).","refs":[1],"step":1,"stage":"mem","given":$C}`
	waiting := `{"post":5,"thread":4,"type":"open","name":"last","text":"","refs":[],"step":4,"stage":"mem","given":$C}`
	step1 := `{"id":1,"thread":1,"title":"First","text":"Came of it (#2).","refs":[2],"named":true,"pending":false,"stage":"mem","types":[],"status":"","posts":[1,2,3],"way":true,"on":null,"joins":[],"origins":[],"words":[],"relations":[]}`
	step4 := `{"id":4,"thread":4,"title":"Next","text":"","refs":[],"named":false,"pending":false,"stage":"mem","types":[],"status":"","posts":[4,5],"way":true,"on":1,"joins":[],"origins":[{"step":1,"post":2,"shown":"line"}],` +
		`"words":[{"kind":"now","steps":[],"post":null},{"kind":"unnamed","steps":[],"post":null}],"relations":[{"key":"informs","post":5,"to":2,"step":1}]}`
	stage := `{"id":"mem","name":"Memory","text":"Came of #1.","pending":false,"way":[1,4],"beginnings":[],"steps":2,"main":true,"from":null}`
	rest := `"unplaced":[],"skipped":[],"idle":[]}`
	b.answers("GET", "/explore", "", 200, `{"board":"b","at":null,"types":[`+pit+`,`+open+`],"stages":[`+stage+`],"steps":[`+step1+`,`+step4+`],"now":4,"findings":[`+findings+`,`+waiting+`],"waiting":[`+waiting+`],`+rest)

	// Looking back.
	b.answers("GET", "/explore?at=2", "", 200, `{"board":"b","at":2,"types":[`+pit+`,`+open+`],"stages":[{"id":"mem","name":"Memory","text":"","pending":true,"way":[1],"beginnings":[],"steps":1,"main":true,"from":null}],`+
		`"steps":[{"id":1,"thread":1,"title":"First","text":"","refs":[],"named":true,"pending":true,"stage":"mem","types":[],"status":"","posts":[1,2],"way":true,"on":null,"joins":[],"origins":[],"words":[{"kind":"now","steps":[],"post":null}],"relations":[]}],`+
		`"now":1,"findings":[`+findings+`],"waiting":[],"unplaced":[],"skipped":[],"idle":[]}`)
	for _, at := range []string{"0", "x", "-1", "99999999999999999999"} {
		if code, _, _ := b.raw("GET", "/explore?at="+at, "", ""); code != 400 {
			t.Errorf("at=%s: %d", at, code)
		}
	}
	for _, at := range []string{"6", "99"} {
		if code, _, body := b.raw("GET", "/explore?at="+at, "", ""); code != 404 || !strings.Contains(body, "no post #"+at) {
			t.Errorf("at=%s: %d %s", at, code, body)
		}
	}
	if code, _, _ := b.raw("GET", "/explore?at=", "", ""); code != 200 {
		t.Errorf("at empty: %d", code)
	}
	// An id may have its sign.
	b.answers("GET", "/explore/findings?at=%232", "", 200, `[`+findings+`]`)

	// Findings.
	b.answers("GET", "/explore/findings", "", 200, `[`+findings+`,`+waiting+`]`)
	b.answers("GET", "/explore/findings?type=open", "", 200, `[`+waiting+`]`)
	b.answers("GET", "/explore/findings?type=open&type=pit", "", 200, `[`+findings+`,`+waiting+`]`)
	b.answers("GET", "/explore/findings?role=warn", "", 200, `[`+findings+`]`)
	b.answers("GET", "/explore/findings?role=warn&type=open", "", 200, `[]`)
	b.answers("GET", "/explore/findings?role=keep", "", 200, `[]`)
	b.answers("GET", "/explore/findings?at=2&role=warn", "", 200, `[`+findings+`]`)
	b.answers("GET", "/explore/findings?at=1", "", 200, `[]`)
	for _, c := range []struct {
		path string
		code int
		says string
	}{
		{"?type=nope", 404, `no type`},
		{"?type=", 400, "invalid type"},
		{"?type=Bad!", 400, "invalid type"},
		{"?role=", 200, ""},
		{"?role=nope", 400, `invalid role`},
		{"?at=x", 400, "invalid"},
		{"?at=9", 404, "no post #9"},
	} {
		if code, _, body := b.raw("GET", "/explore/findings"+c.path, "", ""); code != c.code || !strings.Contains(body, c.says) {
			t.Errorf("findings%s = %d %s", c.path, code, body)
		}
	}

	// A document.
	doc := `{"agora":"marks 1","types":[{"id":"pit","name":"Pits","color":"red","shape":"circle","role":"warn"},{"id":"open","name":"open","color":"gray","shape":"circle","role":"wait"}],` +
		`"stages":[{"id":"mem","name":"Memory","text":"Came of #1."}],"steps":[{"post":1,"title":"First","text":"Came of it (#2)."}],` +
		`"marks":[{"post":1,"mark":"stage:mem"},{"post":2,"mark":"cat:pit","title":"Lags","text":"By 100 ms (#1)."},{"post":4,"mark":"succeed:#2"},{"post":5,"mark":"cat:open"},{"post":5,"mark":"informs:#2"}]}`
	b.answers("GET", "/explore/export", "", 200, doc)
	b.answers("GET", "/explore/export?at=2", "", 200, doc)
	if code, _, body := b.raw("GET", "/explore/changes", "", ""); code != 200 || strings.Count(body, `"types":`) != 9 {
		t.Errorf("changes = %d %s", code, body)
	}
}

func TestAPIExploreImport(t *testing.T) {
	a, c := newAPIBoard(t), newAPIBoard(t)
	a.mapped()
	ctx := context.Background()
	m, err := a.cx.Map(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := a.cx.Export(ctx)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}

	// Another board with the same posts gets the same map.
	before, err := c.cx.Import(ctx, data, true, false)
	if err != nil || before.Change != nil || before.Added.Counts() != "2 types, 1 stage, 1 step, and 5 marks" {
		t.Fatalf("check = %+v, %v", before, err)
	}
	got, err := c.cx.Import(ctx, data, false, false)
	if err != nil || got.Change == nil || !reflect.DeepEqual(got.Added, before.Added) {
		t.Fatalf("import = %+v, %v", got, err)
	}
	m2, err := c.cx.Map(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []*post.Map{&m, &m2} {
		// What gave it is another change there.
		for i := range x.Types {
			x.Types[i].Given = post.Change{}
		}
		for _, l := range []*[]post.Finding{&x.Findings, &x.Waiting} {
			for i := range *l {
				(*l)[i].Given = post.Change{}
			}
		}
	}
	if !reflect.DeepEqual(m, m2) {
		t.Errorf("the map of what was imported is another: %+v\n%+v", m, m2)
	}
	again, err := c.cx.Import(ctx, data, false, false)
	if err != nil || again.Change != nil || again.Same != 9 {
		t.Errorf("import again = %+v, %v", again, err)
	}

	// Taking it back, and what can be.
	list, err := c.cx.Changes(ctx, 5)
	if err != nil || len(list) != 1 || list[0].Change.ID != got.Change.ID || list[0].Counts() != "2 types, 1 stage, 1 step, and 5 marks" {
		t.Errorf("changes = %+v, %v", list, err)
	}
	undone, err := c.cx.Undo(ctx, got.Change.ID)
	if err != nil || undone.Change == nil || undone.Undid.ID != got.Change.ID || undone.Ended.Counts() != "2 types, 1 stage, 1 step, and 5 marks" || !undone.Kept.Empty() {
		t.Errorf("undo = %+v, %v", undone, err)
	}
	if _, err := c.cx.Undo(ctx, undone.Change.ID); post.KindOf(err) != post.Conflict {
		t.Errorf("undoing an undo: %v", err)
	}
	if list, err := c.cx.Changes(ctx, 5); err != nil || len(list) != 0 {
		t.Errorf("changes = %+v, %v", list, err)
	}

	// What is refused.
	imports := func(body string) (int, string) {
		code, _, s := c.raw("POST", "/explore/import", codex.Header(), body)
		return code, s
	}
	for _, x := range []struct {
		body string
		code int
		want string
	}{
		{`{}`, 400, `agora can import`},
		{`{"document": null}`, 400, `agora can import`},
		{`{"document": {"agora": "marks 2"}}`, 400, `agora can import`},
		{`{"document": {"agora": "marks 1", "extra": 1}}`, 400, `unknown field`},
		{`{"document": {"agora": "marks 1", "types": [{"id": "x", "marks": 1}]}}`, 400, `unknown field`},
		{`{"document": {"agora": "marks 1", "marks": [{"post": 1, "mark": "cat:pit", "given": {}}]}}`, 400, `unknown field`},
		{`{"document": {"agora": "marks 1"}, "yes": true}`, 400, `unknown field`},
		{`{"document": {"agora": "marks 1", "marks": [{"post": 9, "mark": "skip"}]}}`, 400, `no post #9`},
		{`{"document": {"agora": "marks 1", "marks": [{"post": 1, "mark": "cat:nope"}]}}`, 400, `has the type \"nope\"`},
		{`{"document": {"agora": "marks 1", "marks": [{"post": 1, "mark": "stage:nope"}]}}`, 400, `has the stage \"nope\"`},
		{`{"document": {"agora": "marks 1", "marks": [{"post": 1, "mark": "nope:#2"}]}}`, 400, `invalid mark`},
		{`{"document": {"agora": "marks 1", "marks": [{"post": "1", "mark": "skip"}]}}`, 400, `invalid JSON`},
		{`{"document": {"agora": "marks 1"}`, 400, `invalid JSON`},
		{`[]`, 400, `invalid JSON`},
		{`{"document": {"agora": "marks 1"}, "check": 1}`, 400, `invalid JSON`},
	} {
		if code, s := imports(x.body); code != x.code || !strings.Contains(s, x.want) {
			t.Errorf("import %s = %d %s", x.body, code, s)
		}
	}
	if code, s := imports(`{"document": {"agora": "marks 1", "types": [], "stages": [], "steps": [], "marks": []}}`); code != 200 || s != `{"change":null,"added":{"types":[],"stages":[],"steps":[],"marks":[]},"kept":{"types":[],"stages":[],"steps":[],"marks":[]},"withheld":{"types":[],"stages":[],"steps":[],"marks":[]},"same":0}` {
		t.Errorf("an empty document = %d %s", code, s)
	}
	if code, s := imports(`{"document": {"agora": "marks 1", "marks": [{"post": 2, "mark": "succeed:#1"}]}, "check": true}`); code != 200 || !strings.Contains(s, `"added":{"types":[],"stages":[],"steps":[],"marks":[{"post":2,"mark":"succeed:#1"}]}`) || !strings.Contains(s, `"change":null`) {
		t.Errorf("a check = %d %s", code, s)
	}
	if code, s := imports(`{"document": {"agora": "marks 1", "steps": [{"post": 2, "title": "x"}], "stages": [{"id": "z"}]}, "check": true, "again": true}`); code != 200 {
		t.Errorf("a check of what was taken back = %d %s", code, s)
	}
	if code, _, _ := c.raw("POST", "/explore/import", "", `{"document": {"agora": "marks 1"}}`); code != 400 {
		t.Errorf("without an author: %d", code)
	}
	big := `{"document": {"agora": "marks 1", "marks": [` + strings.Repeat(`{"post":1,"mark":"skip"},`, 50000) + `{"post":1,"mark":"skip"}]}}`
	if code, _ := imports(big); code != 413 {
		t.Errorf("a document that is too large: %d", code)
	}
	// A document's text is written as it is, and not longer.
	lt := `{"agora": "marks 1", "stages": [{"id": "s", "name": "a < b & c > d", "text": "` + strings.Repeat("<", 100) + `"}]}`
	if got, err := c.cx.Import(ctx, []byte(lt), false, true); err != nil || *got.Added.Stages[0].Name != "a < b & c > d" {
		t.Errorf("import = %+v, %v", got, err)
	}
	if _, err := c.cx.Import(ctx, []byte("{"), false, false); post.KindOf(err) != post.Invalid {
		t.Errorf("not JSON: %v", err)
	}
}

func TestAPIExploreRefuses(t *testing.T) {
	b := newAPIBoard(t)
	for _, c := range []struct {
		method, path string
		code         int
		allow        string
	}{
		{"POST", "/explore", 405, "GET, HEAD"},
		{"POST", "/explore/findings", 405, "GET, HEAD"},
		{"POST", "/explore/export", 405, "GET, HEAD"},
		{"POST", "/explore/changes", 405, "GET, HEAD"},
		{"GET", "/explore/import", 405, "POST"},
		{"GET", "/explore/changes/1", 405, "DELETE"},
		{"DELETE", "/explore", 405, "GET, HEAD"},
		{"PUT", "/explore/changes/1", 405, "DELETE"},
		{"GET", "/explore/changes?n=0", 400, ""},
		{"GET", "/explore/changes?n=x", 400, ""},
		{"GET", "/explore/nope", 404, ""},
		{"DELETE", "/explore/changes/0", 400, ""},
		{"DELETE", "/explore/changes/x", 400, ""},
		{"DELETE", "/explore/changes/9", 404, ""},
	} {
		code, h, body := b.raw(c.method, c.path, codex.Header(), "")
		if code != c.code || h.Get("Allow") != c.allow {
			t.Errorf("%s %s = %d, Allow %q, %s", c.method, c.path, code, h.Get("Allow"), body)
		}
	}
	// Neither of it exists on a board that doesn't.
	if code, _, _ := b.raw("DELETE", "/explore/changes/1", "", ""); code != 400 {
		t.Errorf("undo without an author: %d", code)
	}
	for _, path := range []string{"/explore", "/explore/findings", "/explore/export", "/explore/changes"} {
		resp, err := http.Get(b.base + "/api/boards/none" + path)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != 404 {
			t.Errorf("%s of no board: %d", path, resp.StatusCode)
		}
	}
	for _, err := range []error{errOf(client.New(b.base, "nope", codex).Map(context.Background(), 0)), errOf(client.New(b.base, "nope", codex).Undo(context.Background(), 1)),
		errOf(client.New(b.base, "nope", codex).Changes(context.Background(), 1)), errOf(client.New(b.base, "nope", codex).Export(context.Background())),
		errOf(client.New(b.base, "nope", codex).Import(context.Background(), []byte(`{"agora":"marks 1"}`), false, false)),
		errOf(client.New(b.base, "nope", codex).Findings(context.Background(), nil, "", 0))} {
		if post.KindOf(err) != post.NotFound {
			t.Errorf("of no board: %v", err)
		}
	}
	// The client's requests carry what they are asked for.
	b.mapped()
	ctx := context.Background()
	for _, c := range []struct {
		types []string
		role  string
		at    int64
		want  int
	}{{nil, "", 0, 2}, {[]string{"pit"}, "", 0, 1}, {[]string{"pit", "open"}, "", 0, 2}, {nil, "warn", 0, 1}, {nil, "", 1, 0}, {nil, "", 2, 1}} {
		if got, err := b.cx.Findings(ctx, c.types, c.role, c.at); err != nil || len(got) != c.want {
			t.Errorf("Findings(%v, %q, %d) = %v, %v", c.types, c.role, c.at, got, err)
		}
	}
	if m, err := b.cx.Map(ctx, 4); err != nil || m.At == nil || *m.At != 4 {
		t.Errorf("Map(4) = %+v, %v", m, err)
	}
	if _, err := b.cx.Map(ctx, 9); post.KindOf(err) != post.NotFound {
		t.Errorf("Map(9): %v", err)
	}
	if err := errOf(b.cx.Undo(ctx, 99)); post.KindOf(err) != post.NotFound {
		t.Errorf("Undo(99): %v", err)
	}
}
