package post

import (
	"slices"
	"strings"
	"testing"
)

func TestParseMark(t *testing.T) {
	for _, c := range []struct {
		in   string
		bare bool
		want MarkArg
		out  string
	}{
		{"succeed:#13", false, MarkArg{"succeed", 13, "", true}, "succeed:#13"},
		{"part:7", false, MarkArg{"part", 7, "", true}, "part:#7"},
		{"informs:#41", false, MarkArg{"informs", 41, "", true}, "informs:#41"},
		{"supports:#1", false, MarkArg{"supports", 1, "", true}, "supports:#1"},
		{"reviews:#1", false, MarkArg{"reviews", 1, "", true}, "reviews:#1"},
		{"revisits:#1", false, MarkArg{"revisits", 1, "", true}, "revisits:#1"},
		{"contradicts:#1", false, MarkArg{"contradicts", 1, "", true}, "contradicts:#1"},
		{"supersedes:#1", false, MarkArg{"supersedes", 1, "", true}, "supersedes:#1"},
		{"cat:pit", false, MarkArg{"cat", 0, "pit", true}, "cat:pit"},
		// The key decides what a value is, not how it looks.
		{"cat:active", false, MarkArg{"cat", 0, "active", true}, "cat:active"},
		{"stage:mem-clock", false, MarkArg{"stage", 0, "mem-clock", true}, "stage:mem-clock"},
		{"status:paused", false, MarkArg{"status", 0, "paused", true}, "status:paused"},
		{"skip", false, MarkArg{"skip", 0, "", false}, "skip"},
		{"cat", true, MarkArg{"cat", 0, "", false}, "cat"},
		{"succeed", true, MarkArg{"succeed", 0, "", false}, "succeed"},
	} {
		got, err := ParseMark(c.in, c.bare)
		if err != nil || got != c.want || got.String() != c.out {
			t.Errorf("ParseMark(%q, %v) = %+v (%s), %v", c.in, c.bare, got, got, err)
		}
	}
	for _, c := range []struct {
		in   string
		bare bool
		err  string
	}{
		{"", false, "invalid mark"}, {"pit", false, "the keys are succeed, part"}, {"Succeed:#1", false, "invalid mark"},
		{"cat", false, "needs a value: want cat:TYPE"}, {"succeed", false, "want succeed:#13"}, {"status", false, "active | paused"},
		{"succeed:pit", false, "the value of succeed is a post"}, {"succeed:", false, "is a post"}, {"succeed:#0", false, "is a post"},
		{"part:#01", false, "is a post"}, {"succeed:#1:2", false, "is a post"}, {"informs:-1", false, "is a post"},
		{"cat:", false, "invalid type"}, {"cat:Pit", false, "invalid type"}, {"cat:#13", false, "invalid type"}, {"cat:a b", false, "invalid type"},
		{"stage:", false, "invalid stage"}, {"stage:" + strings.Repeat("a", 33), false, "invalid stage"},
		{"status:open", false, "a status is active, paused, dropped, or done"}, {"status:", false, "a status is"},
		{"skip:", false, "skip has no value"}, {"skip:#1", false, "skip has no value"},
		{"main:mem-clock", false, "invalid mark"}, {"nope", true, "invalid mark"}, {"skip:x", true, "skip has no value"},
	} {
		if _, err := ParseMark(c.in, c.bare); KindOf(err) != Invalid || !strings.Contains(err.Error(), c.err) {
			t.Errorf("ParseMark(%q, %v) = %v, want %q", c.in, c.bare, err, c.err)
		}
	}
}

func ptr(s string) *string { return &s }

func TestMarkRequest(t *testing.T) {
	args, title, text, err := MarkRequest{Marks: []string{"succeed:#1", "succeed:1", "succeed:#2", "part:#1", "part:#1"}}.Args()
	if err != nil || len(args) != 3 || title != nil || text != nil {
		t.Errorf("Args = %v, %v, %v, %v", args, title, text, err)
	}
	long := strings.Repeat("显", 40)
	_, title, text, err = MarkRequest{Marks: []string{"cat:pit"}, Title: ptr(" " + long + "\n"), Text: ptr(strings.Repeat("x", 280))}.Args()
	if err != nil || *title != long || len(*text) != 280 {
		t.Errorf("Args at the limits = %v, %v, %v", title, text, err)
	}
	if _, _, text, err = (MarkRequest{Marks: []string{"skip"}, Text: ptr("only a notice")}).Args(); err != nil || *text != "only a notice" {
		t.Errorf("skip with a sentence = %v, %v", text, err)
	}
	// Taking back names a mark by its key alone, its value, and its title,
	// an empty one included.
	if _, title, _, err = (MarkRequest{Marks: []string{"cat"}, Title: ptr(""), Undo: true}).Args(); err != nil || title == nil || *title != "" {
		t.Errorf("undo with an empty title = %v, %v", title, err)
	}
	if args, _, _, err := (MarkRequest{Marks: []string{"part:#1", "part:#2", "status"}, Undo: true}).Args(); err != nil || len(args) != 3 {
		t.Errorf("undo = %v, %v", args, err)
	}
	for _, c := range []struct {
		r   MarkRequest
		err string
	}{
		{MarkRequest{}, "no mark"},
		{MarkRequest{Marks: []string{"succeed:#1", "nope"}}, "invalid mark"},
		{MarkRequest{Marks: []string{"part:#1", "part:#2"}}, "at most one part"},
		{MarkRequest{Marks: []string{"stage:a", "stage:b"}}, "at most one stage"},
		{MarkRequest{Marks: []string{"status:done", "status:active"}}, "at most one status"},
		{MarkRequest{Marks: []string{"succeed:#1"}, Title: ptr("x")}, "only a single cat mark has a title"},
		{MarkRequest{Marks: []string{"succeed:#1"}, Title: ptr("")}, "only a single cat mark has a title"},
		{MarkRequest{Marks: []string{"cat:a", "cat:b"}, Title: ptr("x")}, "only a single cat"},
		{MarkRequest{Marks: []string{"skip"}, Title: ptr("x")}, "only a single cat"},
		{MarkRequest{Marks: []string{"succeed:#1"}, Text: ptr("x")}, "only a single cat or skip mark has a sentence"},
		{MarkRequest{Marks: []string{"cat:a", "cat:b"}, Text: ptr("x")}, "has a sentence"},
		{MarkRequest{Marks: []string{"cat:a"}, Text: ptr("x"), Undo: true}, "doesn't name a mark"},
		{MarkRequest{Marks: []string{"cat:a"}, Title: ptr(long + "存")}, "has 41 characters, more than 40"},
		{MarkRequest{Marks: []string{"cat:a"}, Title: ptr("a\nb")}, "a single line"},
		{MarkRequest{Marks: []string{"cat:a"}, Title: ptr("a\u2028b")}, "a single line"},
		{MarkRequest{Marks: []string{"cat:a"}, Title: ptr("a\u2029b")}, "a single line"},
		{MarkRequest{Marks: []string{"cat:a"}, Title: ptr("a\x1bb")}, "control characters"},
		{MarkRequest{Marks: []string{"cat:a"}, Title: ptr("\xff")}, "UTF-8"},
		{MarkRequest{Marks: []string{"cat:a"}, Text: ptr(strings.Repeat("x", 281))}, "has 281 characters, more than 280"},
		{MarkRequest{Marks: []string{"cat"}}, "needs a value"},
	} {
		if _, _, _, err := c.r.Args(); KindOf(err) != Invalid || !strings.Contains(err.Error(), c.err) {
			t.Errorf("Args(%+v) = %v, want %q", c.r, err, c.err)
		}
	}
}

func TestMarkCheckOn(t *testing.T) {
	for _, c := range []struct {
		mark string
		ok   bool
	}{
		{"succeed:#12", true}, {"succeed:#13", false}, {"succeed:#14", false},
		{"part:#12", true}, {"part:#13", false}, {"part:#14", false},
		{"informs:#14", true}, {"informs:#12", true}, {"informs:#13", false}, {"reviews:#13", false},
		{"cat:pit", true}, {"skip", true},
	} {
		m, err := ParseMark(c.mark, false)
		if err != nil {
			t.Fatal(err)
		}
		if err := m.CheckOn(13); (err == nil) != c.ok || (err != nil && KindOf(err) != Invalid) {
			t.Errorf("%s on #13: %v", c.mark, err)
		}
	}
}

func TestStepChange(t *testing.T) {
	title, text, err := StepChange{Title: ptr(" Can it be set? ")}.Apply("", "")
	if err != nil || title != "Can it be set?" || text != "" {
		t.Errorf("a new step = %q, %q, %v", title, text, err)
	}
	if title, text, err = (StepChange{Text: ptr("Yes")}).Apply("T", "old"); err != nil || title != "T" || text != "Yes" {
		t.Errorf("a new sentence = %q, %q, %v", title, text, err)
	}
	if title, text, err = (StepChange{Title: ptr("N")}).Apply("T", "old"); err != nil || title != "N" || text != "old" {
		t.Errorf("a new title = %q, %q, %v", title, text, err)
	}
	if _, text, err = (StepChange{Text: ptr("")}).Apply("T", "old"); err != nil || text != "" {
		t.Errorf("no sentence = %q, %v", text, err)
	}
	for _, c := range []struct {
		c     StepChange
		title string
		err   string
	}{
		{StepChange{}, "T", "nothing to set"},
		{StepChange{Text: ptr("x")}, "", "a step needs a title"},
		{StepChange{Title: ptr("  ")}, "T", "the step's title is empty"},
		{StepChange{Title: ptr(strings.Repeat("x", 41))}, "", "more than 40"},
		{StepChange{Text: ptr(strings.Repeat("x", 281))}, "T", "more than 280"},
	} {
		if _, _, err := c.c.Apply(c.title, ""); KindOf(err) != Invalid || !strings.Contains(err.Error(), c.err) {
			t.Errorf("Apply(%+v) = %v, want %q", c.c, err, c.err)
		}
	}
}

func TestDefinitions(t *testing.T) {
	d, err := TypeChange{}.Apply(NewType("pit"))
	if err != nil || d != (Def{"pit", "gray", "circle", "none", ""}) {
		t.Errorf("a new type = %+v, %v", d, err)
	}
	d, err = TypeChange{Name: ptr("坑"), Color: ptr("red"), Shape: ptr("diamond"), Role: ptr("warn"), Text: ptr("Read first.")}.Apply(d)
	if err != nil || d != (Def{"坑", "red", "diamond", "warn", "Read first."}) {
		t.Errorf("a changed type = %+v, %v", d, err)
	}
	if d, err = (TypeChange{Text: ptr("")}).Apply(d); err != nil || d != (Def{"坑", "red", "diamond", "warn", ""}) {
		t.Errorf("a type without its sentence = %+v, %v", d, err)
	}
	for _, c := range []TypeChange{{Color: ptr("blue")}, {Color: ptr("")}, {Shape: ptr("star")}, {Role: ptr("")}, {Name: ptr(" ")},
		{Name: ptr(strings.Repeat("x", 41))}, {Text: ptr(strings.Repeat("x", 281))}} {
		if _, err := c.Apply(d); KindOf(err) != Invalid {
			t.Errorf("Apply(%+v) = %v", c, err)
		}
	}
	s, err := StageChange{Text: ptr("Yes, but too little.")}.Apply(Def{Name: "mem-clock"})
	if err != nil || s != (Def{Name: "mem-clock", Text: "Yes, but too little."}) {
		t.Errorf("a stage = %+v, %v", s, err)
	}
	if _, err := (StageChange{Name: ptr("")}).Apply(s); KindOf(err) != Invalid {
		t.Errorf("a stage without a name: %v", err)
	}
	for id, ok := range map[string]bool{"pit": true, "a": true, "a-1": true, "": false, "Pit": false, "1a": false, strings.Repeat("a", 33): false, "a_b": false} {
		if err := CheckDefID("type", id); (err == nil) != ok {
			t.Errorf("CheckDefID(%q) = %v", id, err)
		}
	}
}

func TestSplitRefs(t *testing.T) {
	for _, c := range []struct {
		in   string
		refs []int64
		want []RefPiece
	}{
		{"", nil, nil},
		{"plain", []int64{1}, []RefPiece{{"plain", 0}}},
		{"#15", []int64{15}, []RefPiece{{"#15", 15}}},
		{"见#15的讨论 (#4, #99)", []int64{15, 4}, []RefPiece{{"见", 0}, {"#15", 15}, {"的讨论 (", 0}, {"#4", 4}, {", #99)", 0}}},
		{"`#4` and page#4 and #4", []int64{4}, []RefPiece{{"`#4` and page#4 and ", 0}, {"#4", 4}}},
		{"#4#4 #4", []int64{4}, []RefPiece{{"#4", 4}, {"#4 ", 0}, {"#4", 4}}},
	} {
		got := SplitRefs(c.in, c.refs)
		if !slices.Equal(got, c.want) {
			t.Errorf("SplitRefs(%q) = %v, want %v", c.in, got, c.want)
		}
		var whole strings.Builder
		for _, p := range got {
			whole.WriteString(p.Text)
		}
		if whole.String() != c.in {
			t.Errorf("SplitRefs(%q) loses text: %q", c.in, whole.String())
		}
	}
}
