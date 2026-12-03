package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zlcwwhq/agora/internal/post"
)

// exploreEnv is an environment with the board proj, where the post 1 and its
// replies 2 and 3, and the post 4, which has a step, and goes on from 2, are.
func exploreEnv(t *testing.T) *testEnv {
	t.Helper()
	e := newEnv(t)
	e.serve(t)
	e.vars["CODEX_THREAD_ID"] = "019a2b3c-codex"
	e.ok(t, "boards", "create", "proj")
	e.vars["AGORA_BOARD"] = "proj"
	e.ok(t, "post", "--title", "Plan", "-m", "a plan")
	e.ok(t, "reply", "1", "-m", "# Measured")
	e.ok(t, "reply", "1", "-m", "more")
	e.ok(t, "post", "--title", "Next", "-m", "next")
	e.ok(t, "types", "set", "pit", "--name", "Pits", "--role", "warn")
	e.ok(t, "types", "set", "open", "--role", "wait")
	e.ok(t, "stages", "set", "mem", "--name", "Memory", "--text", "Too little.")
	e.ok(t, "step", "1", "--title", "First", "--text", "Came of it.")
	e.ok(t, "step", "4", "--title", "Second")
	e.ok(t, "mark", "1", "stage:mem")
	e.ok(t, "mark", "4", "succeed:#2")
	e.ok(t, "mark", "2", "cat:pit", "--title", "The counter lags", "--text", "By 100 ms (#1).")
	e.ok(t, "mark", "3", "cat:open", "--title", "Which one")
	return e
}

func (e *testEnv) wantLines(t *testing.T, out string, lines ...string) {
	t.Helper()
	for _, l := range lines {
		if !strings.Contains(out, l+"\n") {
			t.Errorf("output lacks the line %q:\n%s", l, out)
		}
	}
}

func TestExploreMap(t *testing.T) {
	e := exploreEnv(t)
	out := e.ok(t, "explore")
	e.wantLines(t, out,
		"read before you start:",
		"  #2 pit “The counter lags” — By 100 ms (#1). · step #1",
		"now: #4 Second",
		"waiting:",
		"  #3 open “Which one” · step #1",
		"== Memory (2 steps) — Too little.",
		"  #1 First",
		"    Came of it.",
		"  #4 Second",
		"    - now",
	)
	if strings.Contains(out, "\n\n\n") || strings.Index(out, "read before") > strings.Index(out, "now:") || strings.Index(out, "now:") > strings.Index(out, "== Memory") {
		t.Errorf("explore:\n%s", out)
	}
	// Findings are with their step.
	if !strings.Contains(out, "    * #2 pit “The counter lags”") {
		t.Errorf("explore:\n%s", out)
	}
	var m post.Map
	e.json(t, &m, "explore")
	if m.Board != "proj" || m.Now == nil || *m.Now != 4 || len(m.Steps) != 2 || len(m.Findings) != 2 || m.At != nil || len(m.Stages) != 1 {
		t.Errorf("explore --json = %+v", m)
	}
	// What hangs below, and words, and what isn't placed or has no effect.
	e.ok(t, "post", "--title", "Loose", "-m", "x")
	e.ok(t, "post", "--title", "Side", "-m", "x")
	e.ok(t, "step", "6", "--title", "Sidestep")
	e.ok(t, "mark", "6", "succeed:#1", "informs:#4")
	e.ok(t, "mark", "3", "stage:mem")
	out = e.ok(t, "explore")
	e.wantLines(t, out, "  #6 Sidestep", "    #4 Second", "not placed:", "  #5 Loose", "marks without effect:", "  #3 stage:mem")
	// What has no step, and one that the way hasn't, is said once.
	e.ok(t, "mark", "5", "cat:pit", "--title", "Loose end")
	e.ok(t, "mark", "6", "succeed:#3")
	out = e.ok(t, "explore")
	if strings.Count(out, "#4 Second\n") != 1 || strings.Count(out, "#6 Sidestep\n") != 2 {
		// 6 is now, too.
		t.Errorf("steps aren't printed once:\n%s", out)
	}
	e.wantLines(t, out, "  #5 pit “Loose end”")
	// Looking back.
	out = e.ok(t, "explore", "--at", "#2")
	e.wantLines(t, out, "    (pending)")
	out = e.ok(t, "explore", "--at", "#3")
	e.wantLines(t, out, "the map at #3", "== Memory (1 step) — pending")
	if strings.Contains(out, "Second") || strings.Contains(out, "not placed") {
		t.Errorf("explore --at 3:\n%s", out)
	}
	e.json(t, &m, "explore", "--at", "3")
	if m.At == nil || *m.At != 3 || len(m.Steps) != 1 || m.Steps[0].Pending || !m.Stages[0].Pending {
		t.Errorf("explore --at --json = %+v", m)
	}
	e.mustFail(t, 1, "no post #99", "explore", "--at", "99")
	e.mustFail(t, 2, "invalid", "explore", "--at", "x")
	e.mustFail(t, 2, "invalid", "explore", "--at", "0")
	// A board without a step says how one comes to be.
	e.ok(t, "boards", "create", "bare")
	e.vars["AGORA_BOARD"] = "bare"
	e.ok(t, "post", "--title", "A thread", "-m", "x")
	out = e.ok(t, "explore")
	if !strings.Contains(out, "no steps: agora step ID --title TITLE begins the map") || strings.Contains(out, "not placed") {
		t.Errorf("explore without a step:\n%s", out)
	}
	e.json(t, &m, "explore")
	if len(m.Steps) != 0 || len(m.Unplaced) != 1 || m.Now != nil {
		t.Errorf("explore --json without a step = %+v", m)
	}
}

func TestExploreWords(t *testing.T) {
	e := exploreEnv(t)
	e.ok(t, "mark", "4", "succeed", "--undo")
	e.ok(t, "mark", "4", "succeed:#1")
	e.ok(t, "post", "--title", "Third", "-m", "x")
	e.ok(t, "step", "5", "--title", "Third step")
	e.ok(t, "mark", "5", "succeed:#4", "succeed:#2", "informs:#1")
	e.wantLines(t, e.ok(t, "explore"), "    - now", "    - also goes on from #1 First at #2")
}

func TestExploreFindings(t *testing.T) {
	e := exploreEnv(t)
	e.wantLines(t, e.ok(t, "explore", "findings"), "#2 pit “The counter lags” — By 100 ms (#1). · step #1", "#3 open “Which one” · step #1")
	if out := e.ok(t, "explore", "findings", "open"); strings.Contains(out, "counter") || !strings.Contains(out, "Which one") {
		t.Errorf("findings open:\n%s", out)
	}
	var fs []post.Finding
	e.json(t, &fs, "explore", "findings", "--role", "warn")
	if len(fs) != 1 || fs[0].Post != 2 || fs[0].Refs[0] != 1 || fs[0].Given.Author == "" {
		t.Errorf("findings --role warn = %+v", fs)
	}
	e.json(t, &fs, "explore", "findings", "pit", "open")
	if len(fs) != 2 {
		t.Errorf("findings pit open = %+v", fs)
	}
	e.json(t, &fs, "explore", "findings", "--at", "1")
	if fs == nil || len(fs) != 0 {
		t.Errorf("findings --at 1 = %+v", fs)
	}
	e.json(t, &fs, "explore", "findings", "pit", "--at", "2")
	if len(fs) != 1 {
		t.Errorf("findings --at 2 = %+v", fs)
	}
	if out := e.ok(t, "explore", "findings", "open", "--role", "warn"); !strings.Contains(out, "no findings") {
		t.Errorf("findings of a role:\n%s", out)
	}
	e.mustFail(t, 1, `no type "nope"`, "explore", "findings", "nope")
	e.mustFail(t, 2, "invalid type", "explore", "findings", "Pit")
	e.mustFail(t, 2, "invalid role", "explore", "findings", "--role", "loud")
	e.mustFail(t, 1, "no post #99", "explore", "findings", "--at", "99")
}

func TestExploreForms(t *testing.T) {
	e := exploreEnv(t)
	for _, args := range [][]string{
		{"explore", "nope"}, {"explore", "export", "extra"}, {"explore", "import"}, {"explore", "import", "a", "b"}, {"explore", "changes", "1"},
		{"explore", "undo"}, {"explore", "undo", "1", "2"}, {"explore", "--role", "warn"}, {"explore", "findings", "--check"}, {"explore", "export", "--at", "1"},
		{"explore", "import", "x", "--role", "warn"}, {"explore", "changes", "--again"}, {"explore", "undo", "1", "-n", "3"}, {"explore", "--again"},
		{"explore", "undo", "x"}, {"explore", "undo", "0"}, {"explore", "changes", "-n", "0"}, {"explore", "--check"},
	} {
		e.mustFail(t, 2, "", args...)
	}
	e.mustFail(t, 2, "--role isn't for agora explore", "explore", "--role", "warn")
	e.mustFail(t, 2, "-n isn't for agora explore undo", "explore", "undo", "1", "-n", "3")
	// Without a board, or a server, they fail as other commands do.
	e.vars["AGORA_BOARD"] = "none"
	for _, args := range [][]string{{"explore"}, {"explore", "findings"}, {"explore", "export"}, {"explore", "changes"}, {"explore", "undo", "1"}} {
		e.mustFail(t, 1, "no board", args...)
	}
}

func TestExploreImportAndUndo(t *testing.T) {
	e := exploreEnv(t)
	doc := e.ok(t, "explore", "export")
	if !strings.HasPrefix(doc, "{\n  \"agora\": \"marks 1\"") || !strings.Contains(doc, `"mark": "succeed:#2"`) || strings.Contains(doc, `"given"`) {
		t.Errorf("export:\n%s", doc)
	}
	if got := e.ok(t, "explore", "export", "--json"); got != doc {
		t.Errorf("export --json:\n%s", got)
	}
	path := filepath.Join(e.dir, "marks.json")
	if err := os.WriteFile(path, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	// The board that gave it has all of it.
	if out := e.ok(t, "explore", "import", "marks.json"); !strings.Contains(out, "added nothing") || !strings.Contains(out, "the board has 9 things as the document does") {
		t.Errorf("import of what it has:\n%s", out)
	}
	// Another has it once it is imported, and a check writes nothing.
	e.ok(t, "boards", "create", "copy")
	e.vars["AGORA_BOARD"] = "copy"
	for range 4 {
		e.ok(t, "post", "--title", "T", "-m", "x")
	}
	e.ok(t, "reply", "1", "-m", "x")
	if out := e.ok(t, "explore", "import", "marks.json", "--check"); !strings.Contains(out, "would add 2 types, 1 stage, 2 steps, and 4 marks\n") {
		t.Errorf("import --check:\n%s", out)
	}
	if out := e.ok(t, "marks"); !strings.Contains(out, "no marks") {
		t.Errorf("after a check, marks:\n%s", out)
	}
}

// in runs a command with what stdin gives.
func (e *testEnv) in(t *testing.T, stdin string, args ...string) (string, string, int) {
	t.Helper()
	var out, errb bytes.Buffer
	code := Run(e.env(args, strings.NewReader(stdin), &out, &errb))
	return out.String(), errb.String(), code
}

func TestExploreImport(t *testing.T) {
	e := exploreEnv(t)
	doc := `{"agora": "marks 1", "types": [{"id": "gain"}], "marks": [{"post": 1, "mark": "cat:gain", "title": "Faster"}, {"post": 4, "mark": "status:active"}, {"post": 2, "mark": "cat:pit", "title": "The counter lags", "text": "Other."}]}`
	path := filepath.Join(e.dir, "marks.json")
	if err := os.WriteFile(path, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	out := e.ok(t, "explore", "import", "marks.json", "--check")
	e.wantLines(t, out, "would add 1 type and 2 marks", "kept as the board has it, instead of:", "  mark of #2: cat:pit “The counter lags”")
	if strings.Contains(e.ok(t, "types"), "gain ") {
		t.Error("a check wrote")
	}
	// From standard input.
	var imp post.Imported
	got, errb, code := e.in(t, doc, "explore", "import", "-", "--json")
	if code != 0 || !strings.Contains(got, `"change": {`) || strings.Contains(got, `"agora"`) {
		t.Errorf("import -: %d %s %s", code, got, errb)
	}
	e.json(t, &imp, "explore", "import", "marks.json")
	if imp.Change != nil || imp.Same != 3 || len(imp.Kept.Marks) != 1 {
		t.Errorf("import again = %+v", imp)
	}
	out = e.ok(t, "explore", "import", "marks.json")
	e.wantLines(t, out, "added nothing", "the board has 3 things as the document does")

	// The change can be taken back, and what it gave is gone.
	var made []post.Made
	e.json(t, &made, "explore", "changes", "-n", "1")
	if len(made) != 1 || made[0].Counts() != "1 type and 2 marks" || !strings.HasPrefix(made[0].Change.Author, "codex/019a2b3c@testbox") {
		t.Errorf("changes = %+v", made)
	}
	id := strconv.FormatInt(made[0].Change.ID, 10)
	e.wantLines(t, e.ok(t, "explore", "changes", "-n", "1"), id+strings.Repeat(" ", 8-len(id))+"1 type and 2 marks")
	out = e.ok(t, "explore", "undo", id, "--as", "human/alice")
	if !strings.Contains(out, "took change "+id+" back, as change ") || !strings.Contains(out, ": 1 type and 2 marks\n") {
		t.Errorf("undo:\n%s", out)
	}
	if out := e.ok(t, "explore", "undo", id); !strings.Contains(out, "change "+id+" has nothing left to take back") {
		t.Errorf("undo again:\n%s", out)
	}
	if out := e.ok(t, "explore", "import", "marks.json"); !strings.Contains(out, "withheld, as the board had it and has it no more; --again adds it:\n  type gain\n") || !strings.Contains(out, "  mark of #1: cat:gain “Faster”\n") {
		t.Errorf("import of what was taken back:\n%s", out)
	}
	var again post.Imported
	e.json(t, &again, "explore", "import", "marks.json", "--again")
	if again.Change == nil || again.Added.Counts() != "1 type and 2 marks" {
		t.Errorf("import --again = %+v", again)
	}
	e.mustFail(t, 1, "has no change 99", "explore", "undo", "99")
	e.mustFail(t, 1, "can't be taken back", "explore", "undo", strconv.FormatInt(undoneChange(t, e), 10))

	// What is refused, and leaves the board as it was.
	e.mustFail(t, 1, "no such file", "explore", "import", "none.json")
	e.mustFail(t, 2, "needs a file", "explore", "import", "")
	for _, c := range []struct{ doc, want string }{
		{"{", "isn't JSON"},
		{"", "isn't JSON"},
		{"[]", "invalid JSON"},
		{`{"agora": "marks 2"}`, "marks 1"},
		{`{"agora": "marks 1", "marks": [{"post": 99, "mark": "skip"}]}`, "no post #99"},
		{`{"agora": "marks 1", "extra": 1}`, "unknown field"},
		{"{\"agora\": \"marks 1\", \"x\": \"\xff\"}", "isn't valid UTF-8"},
		{`{"agora": "marks 1", "marks": [` + strings.Repeat(" ", 1<<20) + `]}`, "larger than 1 MiB"},
	} {
		if _, errb, code := e.in(t, c.doc, "explore", "import", "-"); code != 1 || !strings.Contains(errb, c.want) {
			t.Errorf("import of %.40q: %d, %s", c.doc, code, errb)
		}
	}
	var list []post.Made
	e.json(t, &list, "explore", "changes", "-n", "100")
	if !slices.ContainsFunc(list, func(m post.Made) bool { return m.Counts() == "1 type and 2 marks" }) {
		t.Errorf("changes = %+v", list)
	}
}

// undoneChange is the change with which somebody took another back.
func undoneChange(t *testing.T, e *testEnv) int64 {
	t.Helper()
	var ms []post.Mark
	e.json(t, &ms, "marks", "--all")
	var last int64
	for _, m := range ms {
		if m.Ended != nil {
			last = max(last, m.Ended.ID)
		}
	}
	return last
}

func TestExploreForks(t *testing.T) {
	e := exploreEnv(t)
	e.ok(t, "stages", "set", "side", "--name", "Aside")
	e.ok(t, "stages", "set", "more", "--name", "Further")
	e.ok(t, "mark", "4", "status:active")
	e.ok(t, "post", "--title", "Back to it", "-m", "x")
	e.ok(t, "post", "--title", "Then", "-m", "x")
	e.ok(t, "step", "5", "--title", "Back")
	e.ok(t, "step", "6", "--title", "Then")
	e.ok(t, "mark", "5", "stage:side", "succeed:#1", "status:active")
	e.ok(t, "mark", "6", "stage:more", "succeed:#4")
	// The newest active step is 5, so the main line is Memory, then Aside;
	// Further forks off Memory at #4, and is printed after it, before Aside.
	out := e.ok(t, "explore")
	e.wantLines(t, out, "now: #5 Back", "== Further (1 step)", "  forks off Memory at #4 Second", "== Aside (1 step)")
	order := func(out string) bool {
		i, j, k := strings.Index(out, "== Memory"), strings.Index(out, "== Further"), strings.Index(out, "== Aside")
		return i < j && j < k && strings.Count(out, "forks off") == 1
	}
	if !order(out) {
		t.Errorf("explore:\n%s", out)
	}
	// With 6 active, what was the main line forks, and is also being done.
	e.ok(t, "mark", "6", "status:active")
	out = e.ok(t, "explore")
	e.wantLines(t, out, "now: #6 Then", "== Aside (1 step)", "  forks off Memory at #1 First", "  #5 Back", "    - also being done", "== Further (1 step)")
	if i, j, k := strings.Index(out, "== Memory"), strings.Index(out, "== Aside"), strings.Index(out, "== Further"); !(i < j && j < k) || strings.Count(out, "forks off") != 1 {
		t.Errorf("explore:\n%s", out)
	}
}
