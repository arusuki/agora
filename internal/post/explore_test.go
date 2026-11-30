package post

import (
	"fmt"
	"strings"
	"testing"
)

func TestHeading(t *testing.T) {
	long := strings.Repeat("é", 80)
	for _, c := range []struct{ title, body, want string }{
		{"Title", "# body", "Title"},
		{"", "plain", "plain"},
		{"", "  \n\n plain \nsecond", "plain"},
		{"", "# Heading", "Heading"},
		{"", "###### Deep", "Deep"},
		{"", "> quoted", "quoted"},
		{"", "> > # twice", "twice"},
		{"", "- a list", "a list"},
		{"", "* another", "another"},
		{"", "+ one more", "one more"},
		{"", "#hashtag", "#hashtag"},
		{"", "####### too deep", "####### too deep"},
		{"", "-dash", "-dash"},
		{"", "#12 says", "#12 says"},
		{"", "1. an ordered list", "1. an ordered list"},
		{"", ">quoted", ">quoted"},
		{"", "#no space", "#no space"},
		{"", "#\n\n>\nthen this", "then this"},
		{"", long, long},
		{"", long + "é", strings.Repeat("é", 79) + "…"},
		{"", "# " + long + "é", strings.Repeat("é", 79) + "…"},
		{"", "", "#5"},
		{"", " \n\t\n", "#5"},
		{"", "# \n- \n> \n", "#5"},
	} {
		if got := Heading(5, c.title, c.body); got != c.want {
			t.Errorf("Heading(%q, %q) = %q, want %q", c.title, c.body, got, c.want)
		}
	}
}

func TestRefsIn(t *testing.T) {
	has := func(id int64) bool { return id < 5 }
	if got := fmt.Sprint(RefsIn("see #3, #1, #9, `#2`, and #3", 1, has)); got != "[3]" {
		t.Errorf("RefsIn = %s", got)
	}
	if got := RefsIn("none", 1, has); got == nil || len(got) != 0 {
		t.Errorf("RefsIn = %v", got)
	}
}

func TestCheckRole(t *testing.T) {
	for _, r := range Roles {
		if err := CheckRole(r); err != nil {
			t.Errorf("CheckRole(%q): %v", r, err)
		}
	}
	for _, r := range []string{"", "Warn", "nope"} {
		if err := CheckRole(r); KindOf(err) != Invalid {
			t.Errorf("CheckRole(%q) = %v", r, err)
		}
	}
}

func TestCounts(t *testing.T) {
	for want, d := range map[string]Document{
		"nothing":                              NewDocument(),
		"1 type":                               {Types: make([]DocType, 1)},
		"2 types and 1 step":                   {Types: make([]DocType, 2), Steps: make([]DocStep, 1)},
		"1 type, 1 stage, 3 steps, and 1 mark": {Types: make([]DocType, 1), Stages: make([]DocStage, 1), Steps: make([]DocStep, 3), Marks: make([]DocMark, 1)},
		"2 stages, 1 step, and 2 marks":        {Stages: make([]DocStage, 2), Steps: make([]DocStep, 1), Marks: make([]DocMark, 2)},
	} {
		if got := d.Counts(); got != want {
			t.Errorf("Counts = %q, want %q", got, want)
		}
	}
	if got := (Made{Types: 1, Marks: 2}).Counts(); got != "1 type and 2 marks" {
		t.Errorf("Made.Counts = %q", got)
	}
	if got := (Made{Types: 1, Stages: 2, Steps: 3, Marks: 4}).Things(); got != 10 {
		t.Errorf("Things = %d", got)
	}
}

// record is a board of posts 1 to n, with what doc has, and had.
func record(n int64, now, gone Document) DocRecord {
	return DocRecord{Board: "b", Has: func(id int64) bool { return id >= 1 && id <= n }, Now: now, Gone: gone}
}

func mark(post int64, m string) DocMark { return DocMark{Post: post, Mark: m} }

// marks writes marks as "POST MARK|TITLE|TEXT".
func marksOf(ms []DocMark) string {
	var out []string
	for _, m := range ms {
		s := fmt.Sprintf("%d %s", m.Post, m.Mark)
		if m.Title != "" || m.Text != "" {
			s += "|" + m.Title
		}
		if m.Text != "" {
			s += "|" + m.Text
		}
		out = append(out, s)
	}
	return strings.Join(out, ", ")
}

func TestPlan(t *testing.T) {
	types := Document{Agora: DocumentKind, Types: []DocType{{ID: "pit"}}}
	now := func() Document {
		d := NewDocument()
		d.Types = append(d.Types, DocType{ID: "pit", Name: new("Pits")})
		d.Stages = append(d.Stages, DocStage{ID: "mem"})
		d.Steps = append(d.Steps, DocStep{Post: 1, Title: "First"})
		d.Marks = append(d.Marks, mark(2, "part:#1"), mark(3, "cat:pit"), DocMark{Post: 3, Mark: "cat:pit", Title: "A", Text: "x"}, mark(4, "status:done"))
		return d
	}
	gone := func() Document {
		d := NewDocument()
		d.Types = append(d.Types, DocType{ID: "old"})
		d.Steps = append(d.Steps, DocStep{Post: 2, Title: "Was"})
		d.Marks = append(d.Marks, mark(2, "status:done"), mark(1, "skip"), mark(3, "cat:old"), mark(2, "part:#1"))
		return d
	}
	for _, c := range []struct {
		what string
		doc  Document
		// What the plan has, types, steps, and marks, and how many are the same.
		added, kept, withheld string
		same                  int
	}{
		{"an empty document", Document{}, "", "", "", 0},
		{"types", types, "", "pit", "", 0},
		{"a type with another name is kept", Document{Types: []DocType{{ID: "pit", Name: new("P")}}}, "", "pit", "", 0},
		{"a type the board has as the document does", Document{Types: []DocType{{ID: "pit", Name: new("Pits"), Color: new("gray")}}}, "", "", "", 1},
		{"a type that it had", Document{Types: []DocType{{ID: "old"}}}, "", "", "old", 0},
		{"a new type", Document{Types: []DocType{{ID: "new"}}}, "new", "", "", 0},
		{"a stage", Document{Stages: []DocStage{{ID: "mem", Text: new("x")}, {ID: "n2"}}}, "n2", "mem", "", 0},
		{"a step of the post", Document{Steps: []DocStep{{Post: 1, Title: "First"}, {Post: 3, Title: "T"}}}, "3", "", "", 1},
		{"a step of another title", Document{Steps: []DocStep{{Post: 1, Title: "Second"}}}, "", "1", "", 0},
		{"a step that the board had, and another of the post", Document{Steps: []DocStep{{Post: 2, Title: "Was"}, {Post: 2, Title: "Again"}}}, "", "2", "2", 0},
		{"the same mark", Document{Marks: []DocMark{mark(2, "part:#1"), mark(3, "cat:pit"), mark(4, "status:done")}}, "", "", "", 3},
		{"the same mark with another sentence", Document{Marks: []DocMark{{Post: 3, Mark: "cat:pit", Title: "A", Text: "y"}}}, "", "3 cat:pit|A|y", "", 0},
		{"another title is another mark", Document{Marks: []DocMark{{Post: 3, Mark: "cat:pit", Title: "B", Text: "y"}}}, "3 cat:pit|B|y", "", "", 0},
		{"a post has one part", Document{Marks: []DocMark{mark(2, "part:#1"), mark(4, "part:#2")}}, "4 part:#2", "", "", 1},
		{"another part is kept", Document{Marks: []DocMark{mark(4, "part:#3")}}, "4 part:#3", "", "", 0},
		{"another status is kept", Document{Marks: []DocMark{mark(4, "status:active")}}, "", "4 status:active", "", 0},
		{"a mark that it had", Document{Marks: []DocMark{mark(1, "skip")}}, "", "", "1 skip", 0},
		{"one that it had of a word it has now", Document{Marks: []DocMark{mark(3, "cat:old"), mark(2, "succeed:#1")}}, "2 succeed:#1", "", "3 cat:old", 0},
		{"a mark it had and one that the post has is kept", Document{Marks: []DocMark{mark(2, "status:done")}}, "", "", "2 status:done", 0},
		{"mark of a type that is added", Document{Types: []DocType{{ID: "new"}}, Marks: []DocMark{mark(1, "cat:new")}}, "new, 1 cat:new", "", "", 0},
		{"mark of a stage it has", Document{Marks: []DocMark{mark(1, "stage:mem")}}, "1 stage:mem", "", "", 0},
		{"the same twice", Document{Marks: []DocMark{mark(3, "succeed:#1"), mark(3, "succeed:#1"), {Post: 3, Mark: "cat:pit", Title: "A", Text: "x"}, {Post: 3, Mark: "cat:pit", Title: "A", Text: "x"}}}, "3 succeed:#1", "", "", 1},
		{"contradictory statuses", Document{Marks: []DocMark{mark(1, "status:active"), mark(1, "status:done")}}, "1 status:active", "1 status:done", "", 0},
		{"contradictory titles of a type", Document{Types: []DocType{{ID: "new"}, {ID: "new", Name: new("N")}}}, "new", "new", "", 0},
		{"contradictory with a withheld one", Document{Marks: []DocMark{mark(1, "skip"), {Post: 1, Mark: "skip", Text: "y"}}}, "", "1 skip||y", "1 skip", 0},
	} {
		c.doc.Agora = DocumentKind
		p, err := record(5, now(), gone()).Plan(ImportRequest{Document: c.doc})
		if err != nil {
			t.Errorf("%s: %v", c.what, err)
			continue
		}
		got := func(d Document) string {
			var out []string
			for _, t := range d.Types {
				out = append(out, t.ID)
			}
			for _, s := range d.Stages {
				out = append(out, s.ID)
			}
			for _, s := range d.Steps {
				out = append(out, fmt.Sprint(s.Post))
			}
			if m := marksOf(d.Marks); m != "" {
				out = append(out, m)
			}
			return strings.Join(out, ", ")
		}
		if a, k, w := got(p.Added), got(p.Kept), got(p.Withheld); a != c.added || k != c.kept || w != c.withheld || p.Same != c.same {
			t.Errorf("%s: added %q, kept %q, withheld %q, same %d; want %q, %q, %q, %d", c.what, a, k, w, p.Same, c.added, c.kept, c.withheld, c.same)
		}
		if len(p.Types) != len(p.Added.Types) || len(p.Stages) != len(p.Added.Stages) || len(p.Marks) != len(p.Added.Marks) || p.Change != nil {
			t.Errorf("%s: %d types, %d stages, and %d marks to add for %+v", c.what, len(p.Types), len(p.Stages), len(p.Marks), p.Added)
		}
	}
}

func TestPlanAgain(t *testing.T) {
	gone := NewDocument()
	gone.Types = append(gone.Types, DocType{ID: "old"})
	gone.Marks = append(gone.Marks, mark(1, "skip"), DocMark{Post: 3, Mark: "cat:old", Title: "A"})
	doc := Document{Agora: DocumentKind, Types: []DocType{{ID: "old"}}, Marks: []DocMark{mark(1, "skip"), {Post: 3, Mark: "cat:old", Title: "A"}}}
	p, err := record(5, NewDocument(), gone).Plan(ImportRequest{Document: doc, Again: true})
	if err != nil || marksOf(p.Added.Marks) != "1 skip, 3 cat:old|A" || len(p.Added.Types) != 1 || !p.Withheld.Empty() {
		t.Errorf("with again: %+v, %v", p.Imported, err)
	}
	// Without it, a mark of what was withheld needs what it isn't given.
	_, err = record(5, NewDocument(), gone).Plan(ImportRequest{Document: Document{Agora: DocumentKind, Types: []DocType{{ID: "old"}}, Marks: []DocMark{{Post: 3, Mark: "cat:old", Title: "B"}}}})
	if KindOf(err) != Invalid || !strings.Contains(fmt.Sprint(err), `the mark "cat:old" of #3: neither the board nor what is imported has the type "old"`) {
		t.Errorf("a mark of a type that is withheld: %v", err)
	}
}

func TestPlanRefuses(t *testing.T) {
	p := func(d Document, more ...DocMark) (Plan, error) {
		d.Agora = DocumentKind
		d.Marks = append(d.Marks, more...)
		return record(5, NewDocument(), NewDocument()).Plan(ImportRequest{Document: d})
	}
	for _, c := range []struct {
		what string
		doc  Document
		want string
	}{
		{"a key", Document{Marks: []DocMark{mark(1, "nope:#1")}}, `the mark "nope:#1" of #1: invalid mark`},
		{"a key alone", Document{Marks: []DocMark{mark(2, "succeed")}}, `the mark "succeed" of #2: the mark succeed needs a value`},
		{"a later post", Document{Marks: []DocMark{mark(2, "succeed:#2")}}, `the mark "succeed:#2" of #2: #2 can't succeed:#2: succeed points to an earlier post`},
		{"a part of a later post", Document{Marks: []DocMark{mark(2, "part:#3")}}, `points to an earlier post`},
		{"itself", Document{Marks: []DocMark{mark(2, "informs:#2")}}, `points to another post`},
		{"a post of the board", Document{Marks: []DocMark{mark(6, "skip")}}, `the mark "skip" of #6: no post #6`},
		{"a value of the board", Document{Marks: []DocMark{mark(5, "informs:#6")}}, `no post #6`},
		{"a type", Document{Marks: []DocMark{mark(1, "cat:nope")}}, `the mark "cat:nope" of #1: neither the board nor what is imported has the type "nope"`},
		{"a stage", Document{Marks: []DocMark{mark(1, "stage:nope")}}, `has the stage "nope"`},
		{"a title of another mark", Document{Marks: []DocMark{{Post: 1, Mark: "status:done", Title: "T"}}}, `only a single cat mark has a title`},
		{"a title", Document{Marks: []DocMark{{Post: 1, Mark: "cat:pit", Title: strings.Repeat("x", 41)}}}, `the mark's title has 41 characters, more than 40`},
		{"a sentence", Document{Marks: []DocMark{{Post: 1, Mark: "cat:pit", Text: "a\nb"}}}, `the mark's sentence must be a single line`},
		{"a status", Document{Marks: []DocMark{mark(1, "status:going")}}, `a status is active, paused, dropped, or done`},
		{"a step without a title", Document{Steps: []DocStep{{Post: 1}}}, `the step of #1: the step's title is empty`},
		{"a step's title", Document{Steps: []DocStep{{Post: 1, Title: strings.Repeat("x", 41)}}}, `the step of #1: the step's title has 41 characters`},
		{"a step's sentence", Document{Steps: []DocStep{{Post: 1, Title: "T", Text: "a\nb"}}}, `the step's sentence must be a single line`},
		{"a step's post", Document{Steps: []DocStep{{Post: 9, Title: "T"}}}, `the step of #9: no post #9`},
		{"a type's id", Document{Types: []DocType{{ID: "Bad!"}}}, `the type "Bad!": invalid type`},
		{"a type's color", Document{Types: []DocType{{ID: "pit", Color: new("pink")}}}, `the type "pit": invalid color "pink"`},
		{"a type's name", Document{Types: []DocType{{ID: "pit", Name: new("")}}}, `the type "pit": the type's name is empty`},
		{"a stage's id", Document{Stages: []DocStage{{ID: ""}}}, `the stage "": invalid stage`},
		{"a stage's name", Document{Stages: []DocStage{{ID: "mem", Name: new("a\nb")}}}, `the stage "mem": the stage's name must be a single line`},
	} {
		_, err := p(c.doc)
		if KindOf(err) != Invalid || !strings.Contains(fmt.Sprint(err), c.want) {
			t.Errorf("%s: %v", c.what, err)
		}
		// Also when what is wrong would be kept or withheld, and whatever
		// comes first, and not only what is wrong.
		d := c.doc
		d.Agora = DocumentKind
		_, err = record(5, NewDocument(), NewDocument()).Plan(ImportRequest{Document: Document{Agora: DocumentKind, Types: []DocType{{ID: "one"}}, Stages: d.Stages, Steps: d.Steps, Marks: append([]DocMark{mark(1, "skip")}, d.Marks...)}})
		if c.what != "a type's id" && c.what != "a type's color" && c.what != "a type's name" && KindOf(err) != Invalid {
			t.Errorf("%s after others: %v", c.what, err)
		}
	}
	// It is refused whatever it holds besides, and the first such thing is
	// what the error names.
	_, err := p(Document{Types: []DocType{{ID: "Bad"}}}, mark(9, "skip"))
	if !strings.Contains(fmt.Sprint(err), `the type "Bad"`) {
		t.Errorf("the first of two: %v", err)
	}
	for _, bad := range []string{"", "marks 2", "Marks 1"} {
		if _, err := record(5, NewDocument(), NewDocument()).Plan(ImportRequest{Document: Document{Agora: bad}}); KindOf(err) != Invalid || !strings.Contains(fmt.Sprint(err), "marks 1") {
			t.Errorf("agora %q: %v", bad, err)
		}
	}
	// A mark may be refused although its value isn't asked for: it has one.
	if _, err := p(Document{}, mark(3, "cat:pit")); KindOf(err) != Invalid {
		t.Errorf("a type that the board lacks: %v", err)
	}
	if got := marksOf(must(t)(p(Document{Types: []DocType{{ID: "pit"}}}, mark(3, "cat:pit"))).Added.Marks); got != "3 cat:pit" {
		t.Errorf("a type that comes with it: %q", got)
	}
}

func must(t *testing.T) func(Plan, error) Plan {
	return func(p Plan, err error) Plan {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
}

func TestExport(t *testing.T) {
	x := Exploration{Types: []Type{{ID: "pit", Name: "Pits", Color: "red", Shape: "circle", Role: "warn", Text: "x"}, {ID: "gain", Name: "Gains", Color: "gray", Shape: "square", Role: "none"}},
		Stages: []Stage{{ID: "mem", Name: "Memory", Text: "T"}, {ID: "two", Name: "Two"}},
		Steps:  []Step{{Post: 1, Title: "A"}, {Post: 2, Title: "B", Text: "t"}},
		Marks:  []Mark{{Post: 1, Mark: "skip", Text: "x"}, {Post: 3, Mark: "cat:pit", Title: "A"}}}
	d := x.Export()
	if d.Agora != DocumentKind || len(d.Types) != 2 || *d.Types[0].Text != "x" || d.Types[1].Text != nil || *d.Types[0].Name != "Pits" || *d.Types[0].Color != "red" ||
		*d.Types[1].Shape != "square" || *d.Types[1].Role != "none" || *d.Stages[0].Text != "T" || d.Stages[1].Text != nil ||
		d.Steps[1] != (DocStep{2, "B", "t"}) || d.Steps[0].Text != "" || d.Marks[0] != (DocMark{1, "skip", "", "x"}) || d.Marks[1].Title != "A" {
		t.Errorf("Export = %+v", d)
	}
	// What an export says, an import takes and adds as it is.
	p, err := record(5, NewDocument(), NewDocument()).Plan(ImportRequest{Document: d})
	if err != nil || len(p.Added.Types) != 2 || len(p.Added.Stages) != 2 || len(p.Added.Steps) != 2 || marksOf(p.Added.Marks) != "1 skip||x, 3 cat:pit|A" {
		t.Errorf("Plan of an export = %+v, %v", p, err)
	}
	// Emptiness is nowhere null.
	e := Exploration{}.Export()
	if e.Types == nil || e.Stages == nil || e.Steps == nil || e.Marks == nil || !e.Empty() || d.Empty() {
		t.Errorf("Export of nothing = %+v", e)
	}
}
