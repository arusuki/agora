package store

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/zlcwwhq/agora/internal/post"
)

// doc is a document with two types, a stage, two steps, and four marks, for
// a board of 6 posts.
func doc() post.Document {
	return post.Document{
		Agora:  post.DocumentKind,
		Types:  []post.DocType{{ID: "pit", Name: new("Pits"), Color: new("red"), Role: new("warn")}, {ID: "gain"}},
		Stages: []post.DocStage{{ID: "mem", Text: new("Too little.")}},
		Steps:  []post.DocStep{{Post: 1, Title: "First"}, {Post: 3, Title: "Second", Text: "See #2."}},
		Marks: []post.DocMark{
			{Post: 1, Mark: "stage:mem"}, {Post: 2, Mark: "part:#1"}, {Post: 2, Mark: "cat:pit", Title: "Lag", Text: "By 100 ms."}, {Post: 4, Mark: "skip"},
		},
	}
}

func (m marker) imported(req post.ImportRequest) post.Imported {
	m.t.Helper()
	return must[post.Imported](m.t)(m.s.Import(context.Background(), m.who, "b", req))
}

func exported(t *testing.T, s *Store, board string) post.Document {
	t.Helper()
	return must[post.Exploration](t)(s.Explore(context.Background(), board)).Export()
}

// written counts every row that marking writes.
func written(t *testing.T, s *Store) string {
	t.Helper()
	out := ""
	for _, table := range []string{"changes", "marks", "steps", "types", "stages"} {
		out += fmt.Sprintf("%s %d ", table, count(t, s, "SELECT count(*) FROM "+table))
	}
	return out
}

func TestExplore(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	if x, err := s.Explore(ctx, "b"); err != nil || len(x.Posts) != 0 || x.Posts == nil || len(x.Types)+len(x.Stages)+len(x.Steps)+len(x.Marks) != 0 || x.Board != "b" {
		t.Errorf("an empty board = %+v, %v", x, err)
	}
	if _, err := s.Explore(ctx, "nope"); post.KindOf(err) != post.NotFound {
		t.Errorf("Explore of no board: %v", err)
	}
	newBoard2(t, s, "other")
	if _, _, err := s.Post(ctx, codex, "other", post.NewThread{Title: "Elsewhere", Body: "x"}); err != nil {
		t.Fatal(err)
	}
	root := newThread(t, s, codex, "A title", "body")
	r := reply(t, s, claude, root, "## A heading\n\ntext")
	long := reply(t, s, codex, root, "> "+strings.Repeat("x", 90))
	m := marker{t, s, codex}
	m.typ("pit", "gain")
	if _, _, err := s.SetStage(ctx, codex, "b", "mem", post.StageChange{Name: ptr("Memory")}); err != nil {
		t.Fatal(err)
	}
	m.give(r, "succeed:#1")
	m.give(root, "stage:mem")
	m.say(r, "cat:gain", "Faster", "See #1.")
	if _, err := s.SetStep(ctx, claude, "b", r, post.StepChange{Title: ptr("Go"), Text: ptr("On.")}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Delete(ctx, post.Identity{Harness: "human", Session: "alice", Node: "n"}, "b", long); err != nil {
		t.Fatal(err)
	}
	x := must[post.Exploration](t)(s.Explore(ctx, "b"))
	want := []string{"1/1 A title codex/019a2b3c@gpu", "2/1 A heading claude-code/95d3e5c1@laptop"}
	for i, p := range x.Posts {
		if got := fmt.Sprintf("%d/%d %s %s", p.ID, p.Thread, p.Heading, p.Author); i >= len(want) || got != want[i] || p.Created == "" {
			t.Errorf("post %d = %q %q", i, got, p.Created)
		}
	}
	var marks []string
	for _, k := range x.Marks {
		marks = append(marks, fmt.Sprintf("%d %s", k.Post, k.Mark))
	}
	if got := strings.Join(marks, ", "); len(x.Posts) != 2 || got != "1 stage:mem, 2 succeed:#1, 2 cat:gain" || x.Marks[1].To == nil || *x.Marks[1].To != 1 || x.Marks[2].Title != "Faster" {
		t.Errorf("%d posts, marks %s", len(x.Posts), got)
	}
	if len(x.Types) != 2 || x.Types[0].ID != "pit" || x.Types[1].Marks != 1 || len(x.Stages) != 1 || x.Stages[0].Name != "Memory" || len(x.Steps) != 1 || x.Steps[0].Title != "Go" || x.Steps[0].Text != "On." {
		t.Errorf("types %+v, stages %+v, steps %+v", x.Types, x.Stages, x.Steps)
	}
	// It is what the board has now.
	if _, err := s.ClearStep(ctx, codex, "b", r); err != nil {
		t.Fatal(err)
	}
	m.undo(r, "cat:gain", "succeed:#1")
	x = must[post.Exploration](t)(s.Explore(ctx, "b"))
	if len(x.Steps) != 0 || len(x.Marks) != 1 {
		t.Errorf("after taking back: %+v", x)
	}
}

// newBoard2 makes the board b2.
func newBoard2(t *testing.T, s *Store, id string) {
	t.Helper()
	if _, _, err := s.CreateBoard(context.Background(), codex, post.NewBoard{ID: id}); err != nil {
		t.Fatal(err)
	}
}

func TestImport(t *testing.T) {
	s, m := markBoard(t, 6)
	before := written(t, s)
	// A check writes nothing, and says the same.
	check := m.imported(post.ImportRequest{Document: doc(), Check: true})
	if check.Change != nil || check.Added.Counts() != "2 types, 1 stage, 2 steps, and 4 marks" || written(t, s) != before {
		t.Errorf("check = %+v, %s", check, written(t, s))
	}
	got := m.imported(post.ImportRequest{Document: doc()})
	if got.Change == nil || got.Change.ID != 1 || got.Change.Author != "codex/019a2b3c@gpu" || got.Same != 0 || !got.Kept.Empty() || !got.Withheld.Empty() {
		t.Errorf("import = %+v", got)
	}
	if !reflect.DeepEqual(got.Added, check.Added) || !reflect.DeepEqual(got.Kept, check.Kept) {
		t.Errorf("import added %+v, the check %+v", got.Added, check.Added)
	}
	if n := count(t, s, "SELECT count(*) FROM changes"); n != 1 {
		t.Errorf("%d changes, want one", n)
	}
	wantMarks(t, must[post.Show](t)(s.Show(context.Background(), "b", 1)).Posts[1].Marks, "part:#1", "cat:pit|Lag|By 100 ms.")
	if d := exported(t, s, "b"); d.Agora != post.DocumentKind || len(d.Types) != 2 || len(d.Marks) != 4 || d.Marks[0].Mark != "stage:mem" || d.Marks[1].Post != 2 {
		t.Errorf("exported %+v", d)
	}
	// What all that gave is its change's.
	for _, table := range []string{"types", "stages", "steps", "marks"} {
		if n := count(t, s, "SELECT count(*) FROM "+table+" WHERE given = 1 AND ended IS NULL"); n == 0 {
			t.Errorf("no %s of the change", table)
		}
	}
	// Types are in their order, after the ones that the board has.
	d := exported(t, s, "b")
	m.imported(post.ImportRequest{Document: post.Document{Agora: post.DocumentKind, Types: []post.DocType{{ID: "alpha"}, {ID: "beta"}}}})
	if d = exported(t, s, "b"); len(d.Types) != 4 || d.Types[2].ID != "alpha" || d.Types[3].ID != "beta" || *d.Types[3].Shape != "circle" {
		t.Errorf("types = %+v", d.Types)
	}
}

func TestImportTwice(t *testing.T) {
	s, m := markBoard(t, 6)
	m.imported(post.ImportRequest{Document: doc()})
	// Again, it changes nothing.
	before := written(t, s)
	again := m.imported(post.ImportRequest{Document: doc()})
	if again.Change != nil || again.Added.Counts() != "nothing" || again.Same != 9 || !again.Kept.Empty() || !again.Withheld.Empty() || written(t, s) != before {
		t.Errorf("import again = %+v, %s", again, written(t, s))
	}
	// In another order, it says the same.
	mixed := doc()
	mixed.Marks[0], mixed.Marks[3] = mixed.Marks[3], mixed.Marks[0]
	if got := m.imported(post.ImportRequest{Document: mixed}); got.Same != 9 || got.Change != nil {
		t.Errorf("import in another order = %+v", got)
	}
	// Elsewhere, with the same posts, its export is the same.
	newBoard2(t, s, "c")
	for range 6 {
		if _, _, err := s.Post(context.Background(), codex, "c", post.NewThread{Title: "T"}); err != nil {
			t.Fatal(err)
		}
	}
	first := exported(t, s, "b")
	if _, err := s.Import(context.Background(), codex, "c", post.ImportRequest{Document: first}); err != nil {
		t.Fatal(err)
	}
	if got := exported(t, s, "c"); !reflect.DeepEqual(got, first) {
		t.Errorf("exported %+v, want %+v", got, first)
	}
}

func TestImportWithholdsWhatWasTakenBack(t *testing.T) {
	s, m := markBoard(t, 6)
	m.imported(post.ImportRequest{Document: doc()})
	ctx := context.Background()
	m.undo(1, "stage:mem")
	if _, err := s.ClearStep(ctx, claude, "b", 3); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RemoveType(ctx, claude, "b", "gain"); err != nil {
		t.Fatal(err)
	}
	// What somebody took back stays so.
	got := m.imported(post.ImportRequest{Document: doc()})
	if got.Change != nil || got.Added.Counts() != "nothing" || len(got.Withheld.Marks) != 1 || got.Withheld.Marks[0].Mark != "stage:mem" || len(got.Withheld.Steps) != 1 ||
		len(got.Withheld.Types) != 1 || got.Same != 6 {
		t.Errorf("import = %+v", got)
	}
}

func TestImportKeepsWhatTheBoardHas(t *testing.T) {
	s, m := markBoard(t, 6)
	ctx := context.Background()
	m.typ("pit")
	m.give(2, "part:#1")
	m.give(4, "status:done")
	if _, err := s.SetStep(ctx, claude, "b", 1, post.StepChange{Title: ptr("Mine"), Text: ptr("Yes")}); err != nil {
		t.Fatal(err)
	}
	m.say(2, "cat:pit", "Lag", "Other sentence.")
	got := m.imported(post.ImportRequest{Document: doc()})
	// The type pit is there with other fields, the step of 1 has another title.
	if len(got.Kept.Types) != 1 || *got.Kept.Types[0].Name != "Pits" || len(got.Kept.Steps) != 1 || got.Kept.Steps[0].Title != "First" {
		t.Errorf("kept %+v", got.Kept)
	}
	wantKept := []string{"cat:pit|Lag|By 100 ms."}
	if n := len(got.Kept.Marks); n != 1 || got.Kept.Marks[0].Text != "By 100 ms." {
		t.Errorf("kept marks %+v, want %v", got.Kept.Marks, wantKept)
	}
	if got.Same != 1 {
		t.Errorf("same %d, want 1: part of 2", got.Same)
	}
	if d := exported(t, s, "b"); d.Marks[2].Text != "Other sentence." || *d.Types[0].Color != "gray" || d.Steps[0].Title != "Mine" {
		t.Errorf("the board has %+v", d)
	}
	// What the board had has none of it, so it is added.
	if len(got.Added.Types) != 1 || len(got.Added.Marks) != 2 || len(got.Added.Steps) != 1 || len(got.Added.Stages) != 1 {
		t.Errorf("added %+v", got.Added)
	}
}

func TestImportAgain(t *testing.T) {
	s, m := markBoard(t, 6)
	first := m.imported(post.ImportRequest{Document: doc()})
	u := must[post.Undone](t)(s.Undo(context.Background(), codex, "b", first.Change.ID))
	if u.Change == nil || u.Ended.Counts() != "2 types, 1 stage, 2 steps, and 4 marks" {
		t.Fatalf("undone %+v", u)
	}
	// A second time, everything was there and is withheld, until it is said
	// that it should be added.
	again := m.imported(post.ImportRequest{Document: doc()})
	if again.Change != nil || again.Withheld.Counts() != "2 types, 1 stage, 2 steps, and 4 marks" {
		t.Errorf("import of what was taken back = %+v", again)
	}
	now := m.imported(post.ImportRequest{Document: doc(), Again: true})
	if now.Change == nil || now.Added.Counts() != "2 types, 1 stage, 2 steps, and 4 marks" || !now.Withheld.Empty() {
		t.Errorf("import with again = %+v", now)
	}
	if d := exported(t, s, "b"); len(d.Marks) != 4 || len(d.Types) != 2 {
		t.Errorf("the board has %+v", d)
	}
}

func TestImportRefuses(t *testing.T) {
	s, m := markBoard(t, 6)
	ctx := context.Background()
	m.typ("other")
	before := written(t, s)
	for _, c := range []struct {
		what string
		doc  post.Document
		want string
	}{
		{"a post that the board lacks, after good ones", func() post.Document {
			d := doc()
			d.Marks = append(d.Marks, post.DocMark{Post: 9, Mark: "skip"})
			return d
		}(), "no post #9"},
		{"a type that the board lacks", post.Document{Agora: post.DocumentKind, Marks: []post.DocMark{{Post: 2, Mark: "skip"}, {Post: 1, Mark: "cat:nope"}}}, `has the type "nope"`},
		{"a key", post.Document{Agora: post.DocumentKind, Marks: []post.DocMark{{Post: 2, Mark: "skip"}, {Post: 1, Mark: "nope:#1"}}}, "invalid mark"},
		{"another kind of document", post.Document{Agora: "marks 2"}, "agora can import"},
	} {
		for _, check := range []bool{false, true} {
			_, err := s.Import(ctx, m.who, "b", post.ImportRequest{Document: c.doc, Check: check})
			if post.KindOf(err) != post.Invalid || !strings.Contains(fmt.Sprint(err), c.want) {
				t.Errorf("%s, check %v: %v", c.what, check, err)
			}
		}
	}
	if got := written(t, s); got != before {
		t.Errorf("after refusals, %s, before %s", got, before)
	}
	// A read-only identity may not write, nor does one without a board.
	if _, err := s.Import(ctx, codex, "nope", post.ImportRequest{Document: doc()}); post.KindOf(err) != post.NotFound {
		t.Errorf("import on no board: %v", err)
	}
	// Posts of another board aren't the board's.
	newBoard2(t, s, "c")
	if _, err := s.Import(ctx, codex, "c", post.ImportRequest{Document: doc()}); post.KindOf(err) != post.Invalid || !strings.Contains(fmt.Sprint(err), "no post #1") {
		t.Errorf("import on a board without the posts: %v", err)
	}
	if got := written(t, s); got != before {
		t.Errorf("%s, before %s", got, before)
	}
}

func TestChangesAndUndo(t *testing.T) {
	s, m := markBoard(t, 6)
	ctx := context.Background()
	m.typ("pit")
	m.typ("gain")
	imp := m.imported(post.ImportRequest{Document: doc()}).Change.ID
	m.give(5, "cat:pit")
	changes := func(n, least int) []post.Made { return must[[]post.Made](t)(s.Changes(ctx, "b", n, least)) }
	list := changes(20, 1)
	if len(list) != 4 || list[0].Change.ID != 4 || list[1].Change.ID != imp || list[1].Counts() != "1 stage, 2 steps, and 4 marks" || list[1].Change.Author != "codex/019a2b3c@gpu" ||
		list[0].Marks != 1 || list[0].Things() != 1 || list[3].Types != 1 || list[1].Types != 0 {
		t.Errorf("changes = %+v", list)
	}
	if got := changes(20, 2); len(got) != 1 || got[0].Change.ID != imp {
		t.Errorf("changes with at least 2 = %+v", got)
	}
	if got := changes(1, 1); len(got) != 1 || got[0].Change.ID != 4 {
		t.Errorf("changes 1 = %+v", got)
	}

	// Changes that ended something can't be taken back, and aren't listed.
	if _, _, err := s.SetType(ctx, codex, "b", "pit", post.TypeChange{Name: ptr("P")}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		what string
		id   int64
	}{{"a changed type", 5}} {
		if _, err := s.Undo(ctx, codex, "b", c.id); post.KindOf(err) != post.Conflict || !strings.Contains(fmt.Sprint(err), "can't be taken back") {
			t.Errorf("%s: %v", c.what, err)
		}
	}
	for _, c := range []int64{0, 99, -1} {
		if _, err := s.Undo(ctx, codex, "b", c); post.KindOf(err) != post.NotFound {
			t.Errorf("Undo(%d): %v", c, err)
		}
	}
	newBoard2(t, s, "c")
	if _, err := s.Undo(ctx, codex, "c", imp); post.KindOf(err) != post.NotFound {
		t.Errorf("a change of another board: %v", err)
	}
	if got := len(changes(20, 1)); got != 3 {
		// The type's first definition was replaced, so nothing of change 1 is
		// left.
		t.Errorf("%d changes, want 3", got)
	}

	// Taking the import back: marks and steps end, types and stages unless a
	// mark has them.
	m.give(6, "cat:gain")
	m.give(6, "stage:mem")
	before := exported(t, s, "b")
	u := must[post.Undone](t)(s.Undo(ctx, claude, "b", imp))
	if u.Change == nil || u.Undid.ID != imp || u.Change.ID == imp || u.Change.Author != "claude-code/95d3e5c1@laptop" ||
		u.Ended.Counts() != "2 steps and 4 marks" || len(u.Kept.Stages) != 1 || u.Kept.Stages[0].ID != "mem" || len(u.Kept.Types) != 0 {
		t.Errorf("undone %+v", u)
	}
	if u.Ended.Agora != "" || u.Kept.Agora != "" {
		t.Errorf("undone documents have agora: %+v", u)
	}
	after := exported(t, s, "b")
	if len(after.Stages) != 1 || len(after.Steps) != 0 || len(after.Marks) != 3 {
		t.Errorf("after undoing: %+v, before %+v", after, before)
	}
	// A change gives nothing more once it was taken back, and taking a
	// change back ended something, so it can't be taken back.
	if u2 := must[post.Undone](t)(s.Undo(ctx, claude, "b", imp)); u2.Change != nil || !u2.Ended.Empty() {
		t.Errorf("undone twice = %+v", u2)
	}
	if _, err := s.Undo(ctx, claude, "b", u.Change.ID); post.KindOf(err) != post.Conflict {
		t.Errorf("undoing an undo: %v", err)
	}
	// What was changed since stays as it was left.
	m.imported(post.ImportRequest{Document: post.Document{Agora: post.DocumentKind, Steps: []post.DocStep{{Post: 2, Title: "Mine"}, {Post: 6, Title: "Other"}}}})
	last := changes(20, 1)[0]
	if _, err := s.SetStep(ctx, claude, "b", 2, post.StepChange{Title: ptr("Renamed")}); err != nil {
		t.Fatal(err)
	}
	u = must[post.Undone](t)(s.Undo(ctx, codex, "b", last.Change.ID))
	if u.Ended.Counts() != "1 step" || u.Ended.Steps[0].Post != 6 {
		t.Errorf("undone %+v", u)
	}
	if got := exported(t, s, "b"); len(got.Steps) != 1 || got.Steps[0].Title != "Renamed" {
		t.Errorf("after undoing: %+v", got.Steps)
	}
}

func TestUndoKeepsTypesOfRemainingMarks(t *testing.T) {
	s, m := markBoard(t, 6)
	ctx := context.Background()
	a := m.imported(post.ImportRequest{Document: post.Document{Agora: post.DocumentKind, Types: []post.DocType{{ID: "pit"}, {ID: "gain"}}, Marks: []post.DocMark{{Post: 1, Mark: "cat:gain"}}}}).Change.ID
	m.give(5, "cat:pit")
	u := must[post.Undone](t)(s.Undo(ctx, codex, "b", a))
	if len(u.Kept.Types) != 1 || u.Kept.Types[0].ID != "pit" || len(u.Ended.Types) != 1 || u.Ended.Types[0].ID != "gain" || len(u.Ended.Marks) != 1 {
		t.Errorf("undone %+v", u)
	}
	if d := exported(t, s, "b"); len(d.Types) != 1 || len(d.Marks) != 1 {
		t.Errorf("left %+v", d)
	}
	// Once the mark is gone, the rest can be taken back.
	m.undo(5, "cat:pit")
	u = must[post.Undone](t)(s.Undo(ctx, codex, "b", a))
	if u.Change == nil || len(u.Ended.Types) != 1 || len(u.Kept.Types) != 0 {
		t.Errorf("undone %+v", u)
	}
}

func TestChangesThatEndedSomethingCantBeTakenBack(t *testing.T) {
	s, m := markBoard(t, 6)
	ctx := context.Background()
	last := func() int64 { return int64(count(t, s, "SELECT max(id) FROM changes")) }
	give := func(f func() error) int64 {
		t.Helper()
		if err := f(); err != nil {
			t.Fatal(err)
		}
		return last()
	}
	step := func(title string) func() error {
		return func() error {
			_, err := s.SetStep(ctx, codex, "b", 5, post.StepChange{Title: ptr(title)})
			return err
		}
	}
	stage := func(name string) func() error {
		return func() error {
			_, _, err := s.SetStage(ctx, codex, "b", "two", post.StageChange{Name: ptr(name)})
			return err
		}
	}
	status := func(value string) func() error {
		return func() error { m.give(6, "status:"+value); return nil }
	}
	typ := func(name string) func() error {
		return func() error {
			_, _, err := s.SetType(ctx, codex, "b", "pit", post.TypeChange{Name: ptr(name)})
			return err
		}
	}
	var can []int64
	for _, f := range []func() error{step("One"), stage("Two"), status("paused"), typ("Pits")} {
		can = append(can, give(f))
	}
	var ended []int64
	for _, c := range []struct {
		what string
		f    func() error
	}{
		{"a renamed step", step("Two")},
		{"a renamed stage", stage("Second")},
		{"a replaced mark", status("done")},
		{"a changed type", typ("P")},
		{"a cleared step", func() error { _, err := s.ClearStep(ctx, codex, "b", 5); return err }},
		{"a mark that was taken back", func() error { m.undo(6, "status"); return nil }},
		{"a removed type", func() error { _, err := s.RemoveType(ctx, codex, "b", "pit"); return err }},
		{"a removed stage", func() error { _, err := s.RemoveStage(ctx, codex, "b", "two"); return err }},
	} {
		id := give(c.f)
		ended = append(ended, id)
		if _, err := s.Undo(ctx, codex, "b", id); post.KindOf(err) != post.Conflict || !strings.Contains(fmt.Sprint(err), "can't be taken back") {
			t.Errorf("%s: %v", c.what, err)
		}
		for _, l := range must[[]post.Made](t)(s.Changes(ctx, "b", 100, 1)) {
			if l.Change.ID == id {
				t.Errorf("%s is listed", c.what)
			}
		}
	}
	// What they did stays on record as they left it.
	for _, id := range can {
		if u := must[post.Undone](t)(s.Undo(ctx, codex, "b", id)); u.Change != nil {
			t.Errorf("change %d had something left: %+v", id, u)
		}
	}
	if n := count(t, s, "SELECT count(*) FROM marks WHERE ended IN (SELECT id FROM changes)"); n != 2 || len(ended) != 8 {
		t.Errorf("%d marks ended, want 2", n)
	}
}

// A mark that somebody took back, and then the import of it, keeps the change
// that ended it.
func TestUndoLeavesWhatEnded(t *testing.T) {
	s, m := markBoard(t, 6)
	ctx := context.Background()
	imp := m.imported(post.ImportRequest{Document: doc()}).Change.ID
	m.undo(2, "cat:pit")
	taken := int64(count(t, s, "SELECT max(id) FROM changes"))
	u := must[post.Undone](t)(s.Undo(ctx, codex, "b", imp))
	if len(u.Ended.Marks) != 3 {
		t.Errorf("ended %+v", u.Ended.Marks)
	}
	if n := count(t, s, "SELECT count(*) FROM marks WHERE key = 'cat' AND ended = ?", taken); n != 1 {
		t.Error("the mark that was taken back before is now the undo's")
	}
}
