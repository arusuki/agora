package explore

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zlcwwhq/agora/internal/post"
)

// board is a board that a test makes up.
type board struct {
	t *testing.T
	x post.Exploration
}

// newBoard returns a board with posts, each "ID" for a thread's first post or
// "ID/THREAD", and types: pit, which warns, open, which waits, and audit.
func newBoard(t *testing.T, posts string) *board {
	t.Helper()
	b := &board{t: t, x: post.Exploration{Board: "b", Types: []post.Type{
		{ID: "pit", Role: "warn"}, {ID: "open", Role: "wait"}, {ID: "audit", Role: "none"}}}}
	for f := range strings.FieldsSeq(posts) {
		var id, thread int64
		if n, _ := fmt.Sscanf(f, "%d/%d", &id, &thread); n == 1 {
			thread = id
		}
		b.x.Posts = append(b.x.Posts, post.ExploredPost{ID: id, Thread: thread, Heading: fmt.Sprintf("heading of %d", id)})
	}
	return b
}

// mark gives post id marks, as agora mark takes them, each with a title after
// a space, if it has one.
func (b *board) mark(id int64, marks ...string) *board {
	b.t.Helper()
	for _, s := range marks {
		s, title, _ := strings.Cut(s, " ")
		a, err := post.ParseMark(s, false)
		if err == nil {
			err = a.CheckOn(id)
		}
		if err != nil {
			b.t.Fatal(err)
		}
		m := post.Mark{Post: id, Mark: a.String(), Key: a.Key, Word: a.Word, Title: title}
		if a.To != 0 {
			m.To = &a.To
		}
		b.x.Marks = append(b.x.Marks, m)
	}
	return b
}

// unmark takes marks back.
func (b *board) unmark(id int64, marks ...string) *board {
	b.x.Marks = slices.DeleteFunc(b.x.Marks, func(m post.Mark) bool { return m.Post == id && slices.Contains(marks, m.Mark) })
	return b
}

// step gives posts steps' titles.
func (b *board) step(ids ...int64) *board {
	for _, id := range ids {
		b.x.Steps = append(b.x.Steps, post.Step{Post: id, Title: fmt.Sprintf("step %d", id), Text: fmt.Sprintf("came of %d", id)})
	}
	return b
}

// clear clears posts' steps.
func (b *board) clear(ids ...int64) *board {
	b.x.Steps = slices.DeleteFunc(b.x.Steps, func(s post.Step) bool { return slices.Contains(ids, s.Post) })
	return b
}

func (b *board) at(id int64) post.Map {
	b.t.Helper()
	m, err := Map(b.x, id)
	if err != nil {
		b.t.Fatal(err)
	}
	return m
}

func (b *board) now() post.Map { b.t.Helper(); return b.at(0) }

func stepOf(m post.Map, id int64) post.MapStep {
	for _, s := range m.Steps {
		if s.ID == id {
			return s
		}
	}
	return post.MapStep{}
}

// posts writes a map's steps with their posts, such as "1:1,2 3:3", and what
// isn't placed after a bar.
func posts(m post.Map) string {
	var out []string
	for _, s := range m.Steps {
		out = append(out, fmt.Sprintf("%d:%s", s.ID, join(s.Posts)))
	}
	var rest []int64
	for _, u := range m.Unplaced {
		rest = append(rest, u.ID)
	}
	s := strings.Join(out, " ")
	if len(rest) > 0 {
		s += " | " + join(rest)
	}
	return s
}

func join(ids []int64) string {
	var out []string
	for _, id := range ids {
		out = append(out, fmt.Sprint(id))
	}
	return strings.Join(out, ",")
}

// origins writes a step's origins, such as "1@2 line".
func origins(m post.Map, id int64) string {
	var out []string
	for _, o := range stepOf(m, id).Origins {
		out = append(out, fmt.Sprintf("%d@%d %s", o.Step, o.Post, o.Shown))
	}
	return strings.Join(out, ", ")
}

// words writes what a map says of a step, such as "later 3@4".
func words(m post.Map, id int64) string {
	var out []string
	for _, w := range stepOf(m, id).Words {
		s := w.Kind
		if len(w.Steps) > 0 {
			s += " " + join(w.Steps)
		}
		if w.Post != nil {
			s += fmt.Sprintf("@%d", *w.Post)
		}
		out = append(out, s)
	}
	return strings.Join(out, ", ")
}

// ways writes a map's stages with their ways, such as "a: 1,2 / 3", what
// begins off the way after the slash.
func ways(m post.Map) string {
	var out []string
	for _, s := range m.Stages {
		w := s.ID + ": " + join(s.Way)
		if len(s.Beginnings) > 0 {
			w += " / " + join(s.Beginnings)
		}
		out = append(out, w)
	}
	return strings.Join(out, "; ")
}

// tree writes what each stage goes on from, such as "a*, b<a@2#2", where *
// marks the main line, @ the step, and # the post, if it goes on by an
// origin.
func tree(m post.Map) string {
	var out []string
	for _, s := range m.Stages {
		w := s.ID
		if s.Main {
			w += "*"
		}
		if f := s.From; f != nil {
			w += fmt.Sprintf("<%s@%d", f.Stage, f.Step)
			if f.Post != nil {
				w += fmt.Sprintf("#%d", *f.Post)
			}
		}
		out = append(out, w)
	}
	return strings.Join(out, ", ")
}

func idle(m post.Map) string {
	var out []string
	for _, k := range m.Idle {
		out = append(out, fmt.Sprintf("#%d %s", k.Post, k.Mark))
	}
	return strings.Join(out, ", ")
}

func want(t *testing.T, what, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %q, want %q", what, got, want)
	}
}

func TestPostsBelongToSteps(t *testing.T) {
	for _, c := range []struct {
		what, posts string
		f           func(b *board)
		want        string
	}{
		{"no steps", "1 2/1 3", func(*board) {}, " | 1,2,3"},
		{"a step and its replies", "1 2/1 3/1", func(b *board) { b.step(1) }, "1:1,2,3"},
		{"a reply begins a step, which those that follow are in", "1 2/1 3/1 4/1", func(b *board) { b.step(1, 3) }, "1:1,2 3:3,4"},
		{"a part comes before the thread", "1 2/1 3 4/3", func(b *board) { b.step(1, 3).mark(4, "part:#2") }, "1:1,2,4 3:3"},
		{"a part to a post in no step doesn't", "1 2 3/2", func(b *board) { b.step(2).mark(3, "part:#1") }, "2:2,3 | 1"},
		{"the thread comes before succeed", "1 2 3/2", func(b *board) { b.step(1, 2).mark(3, "succeed:#1") }, "1:1 2:2,3"},
		{"succeed, the first that is in a step", "1 2 3 4/3", func(b *board) { b.step(1, 2).mark(4, "succeed:#3", "succeed:#2", "succeed:#1") }, "1:1 2:2,4 | 3"},
		{"a thread is at the step that its first post in one is in", "1 2 3 4/3 5/3", func(b *board) { b.step(1, 2).mark(4, "part:#1").mark(5, "succeed:#2") }, "1:1,4,5 2:2 | 3"},
		{"which a step of its own ends", "1 2 3 4/3 5/3 6/3", func(b *board) { b.step(1, 5).mark(4, "part:#1") }, "1:1,4 5:5,6 | 2,3"},
		{"and a later part doesn't move the thread", "1 2 3/1 4/1", func(b *board) { b.step(1, 2).mark(3, "part:#2") }, "1:1,4 2:2,3"},
		{"an unnamed root with succeed is a step", "1 2 3/2", func(b *board) { b.step(1).mark(2, "succeed:#1") }, "1:1 2:2,3"},
		{"one with a part isn't", "1 2 3/2", func(b *board) { b.step(1).mark(2, "succeed:#1", "part:#1") }, "1:1,2,3"},
		{"one with a part to a post in no step is", "1 2 3", func(b *board) { b.step(2).mark(3, "succeed:#2", "part:#1") }, "2:2 3:3 | 1"},
		{"one whose succeed's post is in no step isn't", "1 2", func(b *board) { b.mark(2, "succeed:#1") }, " | 1,2"},
		{"a reply with succeed never is", "1 2 3/2", func(b *board) { b.step(1, 2).mark(3, "succeed:#1") }, "1:1 2:2,3"},
		{"a reply alone in its thread isn't either", "1 2 3/2", func(b *board) { b.step(1).mark(3, "succeed:#1") }, "1:1,3 | 2"},
		{"stage and status make no step", "1 2", func(b *board) { b.step(1).mark(2, "stage:a", "status:active") }, "1:1 | 2"},
		{"what is left out is in no step, also with a title", "1 2 3/1", func(b *board) { b.step(1, 2).mark(2, "skip").mark(3, "skip") }, "1:1"},
		{"and nothing goes on from it", "1 2 3 4", func(b *board) { b.step(1).mark(1, "skip").mark(2, "succeed:#1").mark(3, "part:#1") }, " | 2,3,4"},
	} {
		b := newBoard(t, c.posts)
		c.f(b)
		want(t, c.what, strings.TrimSpace(posts(b.now())), strings.TrimSpace(c.want))
	}
	// The order in which posts and marks come doesn't matter, but for that
	// of a post's marks.
	b := newBoard(t, "3 1 2/1").step(1)
	want(t, "posts out of order", posts(b.now()), "1:1,2 | 3")
}

func TestStepsNames(t *testing.T) {
	b := newBoard(t, "1 2").step(1).mark(2, "succeed:#1")
	m := b.now()
	if s := stepOf(m, 1); !s.Named || s.Title != "step 1" || s.Text != "came of 1" || s.Thread != 1 {
		t.Errorf("a named step = %+v", s)
	}
	if s := stepOf(m, 2); s.Named || s.Title != "heading of 2" || s.Text != "" {
		t.Errorf("an unnamed step = %+v", s)
	}
	want(t, "words of an unnamed step", words(m, 2), "now, unnamed")
	// Naming it, and clearing the name again.
	want(t, "words of it named", words(b.step(2).now(), 2), "now")
	if got := b.clear(2).now(); !reflect.DeepEqual(got, m) {
		t.Errorf("clearing a name doesn't give the map back: %+v", got)
	}
}

func TestOrigins(t *testing.T) {
	m := newBoard(t, "1 2/1 3 4 5/4 6").step(1, 3, 4, 6).mark(4, "succeed:#3", "succeed:#2", "succeed:#1").now()
	want(t, "origins are in the order of the marks, each at the last post", origins(m, 4), "3@3 line, 1@2 leads")
	want(t, "a step without succeed, in a thread of its own", origins(m, 6), "")

	// A step with a title, without succeed and stage, goes on from where it
	// would be without the title.
	b := newBoard(t, "1 2/1 3/1 4/1 5 6/5").step(1, 3).mark(6, "part:#2").mark(5, "succeed:#2")
	m = b.now()
	want(t, "a reply with a title", origins(m, 3), "1@2 line")
	want(t, "posts", posts(m), "1:1,2,6 3:3,4 5:5")
	want(t, "a post with a part and a title", origins(b.step(6).now(), 6), "1@2 line")
	want(t, "and, in the list of what has no effect, nothing", idle(b.now()), "")
	want(t, "with a succeed, that counts instead", origins(b.mark(6, "succeed:#4").now(), 6), "3@4 line")
	want(t, "and the part has no effect", idle(b.now()), "#6 part:#2")
	m = b.unmark(6, "succeed:#4").mark(6, "stage:a").now()
	want(t, "with a stage, it goes on from nothing", origins(m, 6), "")
	want(t, "stages", ways(m), ": 1,5; a: 6")

	// A succeed to a post in no step doesn't cut it off.
	m = newBoard(t, "1 2 3/2").step(2, 3).mark(3, "succeed:#1").now()
	want(t, "a succeed to a post in no step", origins(m, 3), "2@2 line")
	want(t, "which has no effect", idle(m), "#3 succeed:#1")

	// Marks between two steps' posts, each way, make no ring.
	m = newBoard(t, "1 2 3/1 4/2 5/1").step(1, 2).mark(2, "succeed:#1").mark(3, "succeed:#2", "part:#1").mark(4, "succeed:#3").mark(5, "succeed:#4").now()
	want(t, "back and forth", origins(m, 1)+" | "+origins(m, 2), " | 1@1 line")
	want(t, "the rest is said in words", words(m, 1)+" | "+words(m, 2), "uses 2 | now, uses 1")
}

func TestOriginsSaidAlready(t *testing.T) {
	b := newBoard(t, "1 2/1 3 4").step(1, 3, 4).mark(3, "succeed:#2").mark(4, "succeed:#3", "succeed:#2")
	m := b.now()
	want(t, "left at the same post", origins(m, 4), "3@3 line, 1@2 said")
	want(t, "is said nowhere", words(m, 1), "")
	m = newBoard(t, "1 2/1 3 4").step(1, 3, 4).mark(3, "succeed:#2").mark(4, "succeed:#3", "succeed:#1").now()
	want(t, "left at a later post", origins(m, 4), "3@3 line, 1@1 said")
	// One that left it earlier doesn't know what came after.
	m = newBoard(t, "1 2/1 3 4").step(1, 3, 4).mark(3, "succeed:#1").mark(4, "succeed:#3", "succeed:#2").now()
	want(t, "left at an earlier post", origins(m, 4), "3@3 line, 1@2 later")
	want(t, "is said in words", words(m, 4), "now, later 1@2")
	// The way may have several steps, and go through another stage.
	m = newBoard(t, "1 2 3 4").step(1, 2, 3, 4).mark(2, "succeed:#1", "stage:a").mark(3, "succeed:#2").mark(4, "succeed:#1", "succeed:#3").now()
	want(t, "a way of several steps", origins(m, 4), "1@1 said, 3@3 leads")
	want(t, "the stage is that of the first origin, also one said already", stepOf(m, 4).Stage, "")
}

func TestStages(t *testing.T) {
	b := newBoard(t, "1 2 3 4 5 6").step(1, 2, 3, 4, 5, 6).mark(2, "stage:b").mark(3, "succeed:#1").mark(4, "stage:a").mark(5, "succeed:#3")
	b.x.Stages = []post.Stage{{ID: "a", Name: "Stage A", Text: "came of a"}, {ID: "b", Name: "Stage B"}, {ID: "c"}}
	m := b.now()
	want(t, "stages, in the order in which they began", ways(m), ": 1,3,5; b: 2; a: 6 / 4")
	var got []string
	for _, s := range m.Steps {
		got = append(got, s.Stage)
	}
	want(t, "steps' stages", strings.Join(got, ","), ",b,,a,,a")
	if s := m.Stages[2]; s.Name != "Stage A" || s.Text != "came of a" || s.Steps != 2 || s.Pending {
		t.Errorf("a stage = %+v", s)
	}
	if s := m.Stages[0]; s.ID != "" || s.Name != "" || s.Steps != 3 {
		t.Errorf("the stage without a name = %+v", s)
	}
	// stage and status count on a step's first post only, and not once its
	// title is cleared.
	m = newBoard(t, "1 2/1 3").step(1).mark(1, "stage:a", "status:dropped").mark(2, "stage:b", "status:paused").mark(3, "stage:b", "status:active").now()
	want(t, "stages", ways(m), "a: 1")
	want(t, "status", stepOf(m, 1).Status, "dropped")
	want(t, "marks without effect", idle(m), "#2 stage:b, #2 status:paused, #3 stage:b, #3 status:active")
	m = newBoard(t, "1 2/1").step(1).mark(2, "stage:b").now()
	want(t, "a reply with a stage", posts(m)+" "+ways(m), "1:1,2 : 1")
	if len(newBoard(t, "").now().Stages) != 0 || newBoard(t, "1").now().Now != nil {
		t.Error("a board without steps has stages, or a now")
	}
}

func TestLines(t *testing.T) {
	// 5 comes from 2 and 4, where 4 came from 2: it hangs on 4.
	m := newBoard(t, "1 2 3/2 4 5").step(1, 2, 4, 5).mark(2, "succeed:#1").mark(4, "succeed:#2").mark(5, "succeed:#3", "succeed:#4").now()
	want(t, "the one that the other comes from isn't a candidate", origins(m, 5), "2@3 later, 4@4 line")
	// Of two that don't come from each other, the first mark's.
	b := newBoard(t, "1 2 3 4").step(1, 2, 3, 4).mark(4, "succeed:#3", "succeed:#2")
	want(t, "two candidates", origins(b.now(), 4), "3@3 line, 2@2 leads")
	want(t, "what it leads to", words(b.now(), 2), "anew, leads 4")
	// One of another stage isn't a candidate.
	m = newBoard(t, "1 2 3").step(1, 2, 3).mark(1, "stage:a").mark(2, "stage:b").mark(3, "succeed:#1", "succeed:#2", "stage:b").now()
	want(t, "an origin of another stage", origins(m, 3), "1@1 leads, 2@2 line")
}

func TestJoins(t *testing.T) {
	// 1 - 2 - 3 - 6 is the way; 4 and 5 part from 2's side branch 8.
	base := func() *board {
		return newBoard(t, "1 2 3 4 5 6 7").step(1, 2, 3, 4, 5, 6, 7).
			mark(2, "succeed:#1").mark(3, "succeed:#1").mark(4, "succeed:#3").mark(5, "succeed:#3").
			mark(6, "succeed:#4", "succeed:#5").mark(7, "succeed:#2", "status:active")
	}
	m := base().now()
	want(t, "way", ways(m), ": 1,2,7")
	want(t, "ends that part at one step come together", origins(m, 6), "4@4 line, 5@5 join")
	want(t, "joins", join(stepOf(m, 6).Joins), "5")
	want(t, "and aren't said in words", words(m, 5)+words(m, 6), "")
	for what, b := range map[string]*board{
		"the other isn't an end":        base().mark(7, "succeed:#5"),
		"on the way":                    base().unmark(7, "status:active").mark(6, "status:active"),
		"the one it hangs on is":        base().unmark(7, "status:active").mark(4, "status:active").mark(6, "status:paused"),
		"the other is":                  base().unmark(7, "status:active").mark(5, "status:active").mark(6, "status:paused"),
		"they hang on different steps":  base().unmark(5, "succeed:#3").mark(5, "succeed:#2"),
		"they hang on none":             base().unmark(4, "succeed:#3").unmark(5, "succeed:#3"),
		"the step it hangs on does so ": base().unmark(4, "succeed:#3").mark(4, "stage:z"),
	} {
		if what == "the other isn't an end" {
			b.unmark(7, "succeed:#5")
			b.x.Posts = append(b.x.Posts, post.ExploredPost{ID: 8, Thread: 8})
			b.step(8).mark(8, "succeed:#5")
		}
		if got := stepOf(b.now(), 6).Joins; len(got) != 0 {
			t.Errorf("%s: 6 joins %v", what, got)
		}
	}
	// Each on its own: 5 is an end, and 8, which 9 hangs on, isn't.
	b := base()
	for _, id := range []int64{8, 9, 10} {
		b.x.Posts = append(b.x.Posts, post.ExploredPost{ID: id, Thread: id})
	}
	m = b.step(8, 9, 10).mark(8, "succeed:#3").mark(9, "succeed:#8").mark(10, "succeed:#4", "succeed:#5", "succeed:#8").now()
	want(t, "each on its own", origins(m, 10), "4@4 line, 5@5 join, 8@8 leads")
}

func TestTheWayToNow(t *testing.T) {
	chain := func() *board {
		return newBoard(t, "1 2 3 4 5").step(1, 2, 3, 4, 5).mark(2, "succeed:#1").mark(3, "succeed:#2").mark(4, "succeed:#2").mark(5, "succeed:#4")
	}
	for _, c := range []struct {
		what string
		f    func(b *board)
		way  string
		now  int64
	}{
		{"without status, to the last step", func(*board) {}, ": 1,2,4,5", 5},
		{"active", func(b *board) { b.mark(3, "status:active") }, ": 1,2,3", 3},
		{"to the newest that comes from what is active", func(b *board) { b.mark(2, "status:active") }, ": 1,2,4,5", 5},
		{"the latest active one counts", func(b *board) { b.mark(1, "status:active").mark(3, "status:active") }, ": 1,2,3", 3},
		{"paused ones don't end it", func(b *board) { b.mark(2, "status:active").mark(5, "status:paused") }, ": 1,2,4", 4},
		{"nor dropped ones", func(b *board) { b.mark(2, "status:active").mark(5, "status:dropped") }, ": 1,2,4", 4},
		{"nor those that are done", func(b *board) { b.mark(4, "status:active").mark(5, "status:done") }, ": 1,2,4", 4},
		{"if none is active, they do, and nothing is now", func(b *board) { b.mark(5, "status:paused") }, ": 1,2,4,5", 0},
		{"also one that is done", func(b *board) { b.mark(5, "status:done") }, ": 1,2,4,5", 0},
		{"or dropped", func(b *board) { b.mark(5, "status:dropped") }, ": 1,2,4,5", 0},
	} {
		b := chain()
		c.f(b)
		m := b.now()
		want(t, c.what, ways(m), c.way)
		var now int64
		if m.Now != nil {
			now = *m.Now
		}
		if now != c.now {
			t.Errorf("%s: now = %d, want %d", c.what, now, c.now)
		}
		said := 0
		for _, s := range m.Steps {
			for _, w := range s.Words {
				if w.Kind == post.WordNow {
					said++
				}
			}
			if s.Way != strings.Contains(","+strings.TrimPrefix(c.way, ": ")+",", fmt.Sprintf(",%d,", s.ID)) {
				t.Errorf("%s: step %d: way = %v", c.what, s.ID, s.Way)
			}
		}
		if said != map[bool]int{true: 1, false: 0}[c.now != 0] {
			t.Errorf("%s: %d steps are now", c.what, said)
		}
	}
	want(t, "words of a paused step", words(chain().mark(3, "status:paused").now(), 3), "paused")
	want(t, "of a dropped one", words(chain().mark(3, "status:dropped").now(), 3), "dropped")
	want(t, "active and done are said nowhere", words(chain().mark(3, "status:done").mark(5, "status:active").now(), 3), "")

	// From stage to stage, through what the first step of the way goes on
	// from in the stage before.
	b := newBoard(t, "1 2 3 4 5 6").step(1, 2, 3, 4, 5, 6).mark(1, "stage:a").mark(2, "succeed:#1").mark(3, "succeed:#1").
		mark(4, "stage:b", "succeed:#2").mark(5, "succeed:#4").mark(6, "succeed:#4")
	m := b.now()
	want(t, "the exit", ways(m), "a: 1,2; b: 4,6")
	want(t, "is shown by the main line", origins(m, 4), "2@2 way")
	want(t, "and at the step that goes on from it", words(m, 4), "from 2")
	want(t, "not at the exit", words(m, 2), "")
	want(t, "others are said in words", words(b.mark(5, "succeed:#3").now(), 3), "leads 5")
	// Without an exit, a stage ends as the last one does.
	m = newBoard(t, "1 2 3 4").step(1, 2, 3, 4).mark(1, "stage:a").mark(2, "succeed:#1", "status:active").mark(3, "succeed:#1").mark(4, "stage:b").now()
	want(t, "without an exit", ways(m), "a: 1,2; b: 4")
	// An origin of a stage further back is what the stage goes on from, and
	// the stage between them forks.
	m = newBoard(t, "1 2 3").step(1, 2, 3).mark(1, "stage:a").mark(2, "stage:b").mark(3, "stage:c", "succeed:#1").now()
	want(t, "an origin two stages back", ways(m)+" | "+tree(m)+" | "+words(m, 1)+" | "+words(m, 3), "a: 1; b: 2; c: 3 | a*, b<a@1, c*<a@1#1 |  | from 1, now")
	// What isn't the next stage's first step is said at the exit, too.
	m = newBoard(t, "1 2 3").step(1, 2, 3).mark(1, "stage:a").mark(2, "stage:b", "succeed:#1").mark(3, "succeed:#2", "stage:b").now()
	want(t, "the next stage's first step alone", words(m, 1), "")
	m = newBoard(t, "1 2/1 3 4").step(1, 3, 4).mark(1, "stage:a").mark(3, "stage:b", "succeed:#1").mark(4, "stage:b", "succeed:#3", "succeed:#2").now()
	want(t, "another step of the next stage's way", ways(m)+" | "+words(m, 1), "a: 1; b: 3,4 | leads 4")
}

func TestStageTree(t *testing.T) {
	// a: 1, 2; b goes on from 2 and is active at 4; then 5 takes up 1 again
	// in a stage of its own.
	base := func() *board {
		return newBoard(t, "1 2 3 4 5").step(1, 2, 3, 4, 5).mark(1, "stage:a").mark(2, "succeed:#1").
			mark(3, "stage:b", "succeed:#2").mark(4, "succeed:#3", "status:active").mark(5, "stage:c", "succeed:#1")
	}
	m := base().now()
	want(t, "a fork", ways(m)+" | "+tree(m), "a: 1,2; b: 3,4; c: 5 | a*, b*<a@2#2, c<a@1#1")
	want(t, "now stays with what is active", fmt.Sprint(*m.Now), "4")
	want(t, "the line to a fork shows its origin", origins(m, 5)+" | "+words(m, 1)+" | "+words(m, 5), "1@1 way |  | from 1")
	want(t, "what is done there isn't said", words(m, 4), "now")

	// The main line goes to the newest active step; what was the main line
	// forks, and its end is also being done.
	m = base().mark(5, "status:active").now()
	want(t, "to the newest active", ways(m)+" | "+tree(m), "a: 1; b: 3,4; c: 5 | a*, b<a@2#2, c*<a@1#1")
	want(t, "now", fmt.Sprint(*m.Now)+" | "+words(m, 4)+" | "+words(m, 5), "5 | active | from 1, now")
	if stepOf(m, 2).Way || !stepOf(m, 3).Way {
		t.Errorf("way: 2 is %v, 3 is %v", stepOf(m, 2).Way, stepOf(m, 3).Way)
	}
	want(t, "a fork that has nothing active says nothing of it", words(base().unmark(4, "status:active").mark(5, "status:active").now(), 4), "")
	m = base().unmark(4, "status:active").mark(4, "status:paused").mark(3, "status:active").mark(5, "status:active").now()
	want(t, "at the end of its way, before what is paused", words(m, 3)+" | "+words(m, 4), "from 2, active | paused")

	// A stage that goes on from none of an earlier one follows the stage
	// that began just before it, at that one's end, by no origin.
	m = newBoard(t, "1 2 3 4").step(1, 2, 3, 4).mark(1, "stage:a").mark(2, "succeed:#1").mark(3, "stage:b").mark(4, "stage:c", "succeed:#3").now()
	want(t, "one after the other", ways(m)+" | "+tree(m), "a: 1,2; b: 3; c: 4 | a*, b*<a@2, c*<b@3#3")
	// Only stages that began earlier count, so no ring: b begins with 1, a
	// with 2, which goes on from 1, and b's way with 3, which goes on from 2.
	m = newBoard(t, "1 2 3").step(1, 2, 3).mark(1, "stage:b").mark(2, "stage:a", "succeed:#1").mark(3, "stage:b", "succeed:#2", "status:active").now()
	want(t, "no ring", ways(m)+" | "+tree(m)+" | "+words(m, 3), "b: 3 / 1; a: 2 | b*, a<b@1#1 | from 2, now")
	// The empty map has no stages, and a map of one stage has it alone.
	m = newBoard(t, "1 2").step(1, 2).mark(2, "succeed:#1").now()
	want(t, "one stage", tree(m), "*")
}

func TestWords(t *testing.T) {
	m := newBoard(t, "1 2 3 4 5 6/5").step(1, 2, 3, 4, 5).mark(1, "stage:a").mark(2, "succeed:#1").mark(3, "stage:a", "informs:#4", "informs:#2", "informs:#1").
		mark(5, "stage:b", "succeed:#2", "succeed:#1").mark(6, "succeed:#4", "succeed:#1").now()
	want(t, "ways", ways(m), "a: 1,2 / 3,4; b: 5")
	want(t, "a beginning says what it informs", words(m, 3), "anew 1,2,4")
	want(t, "another just begins", words(m, 4), "anew")
	want(t, "a post amid a step that goes on from others", words(m, 5), "from 2, now, uses 1,4")
	m = newBoard(t, "1 2 3").step(1, 2, 3).mark(1, "stage:a").mark(2, "stage:b").mark(3, "stage:c", "succeed:#2", "succeed:#1").now()
	want(t, "from, in the order of the origins", words(m, 3), "from 2,1, now")
	// Several it also goes on from are in the order of their ids.
	m = newBoard(t, "1 2 3 4/1 5/2 6").step(1, 2, 3, 6).mark(2, "succeed:#1").mark(3, "succeed:#2").mark(6, "succeed:#3", "succeed:#5", "succeed:#4").now()
	want(t, "also goes on from", words(m, 6), "now, later 1@4, later 2@5")
	for kind, phrase := range map[string]string{"from": "goes on from", "anew": "begins anew", "paused": "paused", "dropped": "dropped", "now": "now",
		"unnamed": "not named yet", "later": "also goes on from", "uses": "also uses", "leads": "also leads to", "active": "also being done"} {
		want(t, kind, post.MapWord{Kind: kind}.Phrase(), phrase)
	}
}

func TestRelations(t *testing.T) {
	m := newBoard(t, "1 2/1 3 4/3 5").step(1, 3).mark(2, "supports:#4", "reviews:#1", "contradicts:#5").mark(3, "supersedes:#1").mark(4, "revisits:#2", "informs:#1").now()
	want(t, "relations", fmt.Sprint(stepOf(m, 1).Relations, stepOf(m, 3).Relations), "[{supports 2 4 3}] [{supersedes 3 1 1} {revisits 4 2 1} {informs 4 1 1}]")
	want(t, "within a step, or to none, they have no effect", idle(m), "#2 reviews:#1, #2 contradicts:#5")
}

func TestMarksWithoutEffect(t *testing.T) {
	m := newBoard(t, "1 2/1 3 4/3 5 6/5").step(1).
		mark(2, "succeed:#1", "part:#1", "cat:pit").                                      // the part puts it where it is
		mark(3, "succeed:#2", "part:#1", "informs:#1").                                   // a part of a root
		mark(4, "succeed:#3", "supports:#3").                                             // in the thread's step
		mark(5, "informs:#1", "cat:pit", "skip").                                         // left out
		mark(6, "informs:#1", "succeed:#1", "supports:#1", "stage:a", "reviews:#5").now() // placed by its succeed
	want(t, "posts", posts(m), "1:1,2,3,4,6")
	want(t, "idle", idle(m), "#2 succeed:#1, #3 succeed:#2, #3 informs:#1, #4 succeed:#3, #4 supports:#3, #5 informs:#1, #6 informs:#1, #6 supports:#1, #6 stage:a, #6 reviews:#5")
	// A relation isn't taken for the succeed that placed the post.
	m = newBoard(t, "1 2 3/2").step(1).mark(3, "succeed:#1", "informs:#1").now()
	want(t, "idle", posts(m)+" "+idle(m), "1:1,3 | 2 #3 informs:#1")
	want(t, "a part of a post in no step", idle(newBoard(t, "1 2 3/2").step(2).mark(3, "part:#1").now()), "#3 part:#1")
	want(t, "a part of a step", idle(newBoard(t, "1 2").step(1, 2).mark(2, "part:#1").now()), "")
	want(t, "of one that goes on from elsewhere", idle(newBoard(t, "1 2 3").step(1, 2, 3).mark(3, "part:#1", "succeed:#2").now()), "#3 part:#1")
	want(t, "said already, it has one", idle(newBoard(t, "1 2 3").step(1, 2, 3).mark(2, "succeed:#1").mark(3, "succeed:#2", "succeed:#1").now()), "")
}

func TestFindings(t *testing.T) {
	b := newBoard(t, "1 2/1 3 4 5").step(1, 3).mark(1, "cat:audit", "cat:pit Lag", "cat:open").mark(2, "cat:audit", "cat:open Wait", "cat:pit A", "cat:pit B").
		mark(4, "cat:pit").mark(5, "skip", "cat:open Left")
	m := b.now()
	write := func(fs []post.Finding) string {
		var out []string
		for _, f := range fs {
			s := fmt.Sprintf("%s #%d %q", f.Type, f.Post, f.Name)
			if f.Step != nil {
				s += fmt.Sprintf(" of %d", *f.Step)
			}
			out = append(out, s)
		}
		return strings.Join(out, ", ")
	}
	want(t, "types of a step", strings.Join(stepOf(m, 1).Types, ","), "audit,open")
	want(t, "findings", write(m.Findings), `pit #1 "Lag" of 1, pit #2 "A" of 1, pit #2 "B" of 1, pit #4 "heading of 4", open #2 "Wait" of 1, open #5 "Left", audit #2 "heading of 2" of 1`)
	want(t, "waiting", write(m.Waiting), `open #2 "Wait" of 1, open #5 "Left"`)
	get := func(types []string, role string) string {
		fs, err := m.FindingsOf(types, role)
		if err != nil {
			t.Fatal(err)
		}
		return write(fs)
	}
	want(t, "of a type", get([]string{"audit"}, ""), `audit #2 "heading of 2" of 1`)
	want(t, "of several", get([]string{"open", "audit"}, ""), `open #2 "Wait" of 1, open #5 "Left", audit #2 "heading of 2" of 1`)
	want(t, "of a role", get(nil, "warn"), `pit #1 "Lag" of 1, pit #2 "A" of 1, pit #2 "B" of 1, pit #4 "heading of 4"`)
	want(t, "of a type and another role", get([]string{"pit"}, "wait"), "")
	if _, err := m.FindingsOf([]string{"nope"}, ""); post.KindOf(err) != post.NotFound {
		t.Errorf("findings of a type that the board lacks: %v", err)
	}
	if f := m.Findings[0]; *f.Stage != "" || f.Thread != 1 || m.Findings[3].Stage != nil {
		t.Errorf("findings = %+v", m.Findings)
	}
}

func TestSentencesRefer(t *testing.T) {
	b := newBoard(t, "1 2 3").step(1)
	b.x.Steps[0].Text = "See #2, #1, #9, and #3."
	b.mark(2, "cat:pit X", "skip").mark(3, "informs:#1")
	b.x.Marks[0].Text = "Of #3 and #2"
	b.x.Marks[1].Text = "only a notice (#1)"
	m := b.now()
	want(t, "a step's", join(stepOf(m, 1).Refs), "2,3")
	want(t, "a finding's", m.Findings[0].Text+" "+join(m.Findings[0].Refs), "Of #3 and #2 3")
	want(t, "left out", fmt.Sprint(m.Skipped), "[{{2 2 heading of 2} only a notice (#1)}]")
	want(t, "not placed", fmt.Sprint(m.Unplaced), "[{3 3 heading of 3}]")
	// They are those that exist now, also when it looks back.
	want(t, "looking back", join(b.at(2).Findings[0].Refs), "3")
}

func TestLookingBack(t *testing.T) {
	b := newBoard(t, "1 2/1 4 5/4 7 8/1").step(1, 4, 7).mark(1, "stage:a", "informs:#4", "cat:pit").mark(4, "succeed:#2", "cat:open Wait").mark(5, "informs:#8").mark(7, "stage:b", "succeed:#5")
	b.x.Stages = []post.Stage{{ID: "a", Name: "Stage A", Text: "came of a"}, {ID: "b", Name: "Stage B", Text: "came of b"}}
	for _, c := range []struct {
		at                  int64
		posts, ways, now    string
		step1, stageA, idle string
	}{
		{1, "1:1", "a: 1", "1", "", "", ""},
		{2, "1:1,2", "a: 1", "1", "", "", ""},
		{4, "1:1,2 4:4", "a: 1,4", "4", "", "", ""},
		{5, "1:1,2 4:4,5", "a: 1,4", "4", "", "", ""},
		{7, "1:1,2 4:4,5 7:7", "a: 1,4; b: 7", "7", "", "", ""},
		{8, "1:1,2,8 4:4,5 7:7", "a: 1,4; b: 7", "7", "came of 1", "came of a", ""},
	} {
		m := b.at(c.at)
		what := fmt.Sprintf("at %d: ", c.at)
		if m.At == nil || *m.At != c.at || m.Now == nil {
			t.Fatalf("%s%+v", what, m)
		}
		want(t, what+"posts", posts(m), c.posts)
		want(t, what+"ways", ways(m), c.ways)
		want(t, what+"now", fmt.Sprint(*m.Now), c.now)
		want(t, what+"idle", idle(m), c.idle)
		s := stepOf(m, 1)
		want(t, what+"step 1", s.Text, c.step1)
		want(t, what+"stage a", m.Stages[0].Text, c.stageA)
		if s.Pending != (c.step1 == "") || m.Stages[0].Pending != (c.stageA == "") || m.Stages[0].Name != "Stage A" {
			t.Errorf("%spending: %v, %+v", what, s.Pending, m.Stages[0])
		}
	}
	// A step whose last post is there says what came of it.
	if s := stepOf(b.at(7), 4); s.Pending || s.Text != "came of 4" {
		t.Errorf("step 4 at 7 = %+v", s)
	}
	// Marks are those of now, on the posts of then.
	if m := b.at(4); len(m.Waiting) != 1 || len(m.Types) != 3 {
		t.Errorf("at 4: %+v", m)
	}
	if m := b.now(); m.At != nil || m.Stages[0].Pending || stepOf(m, 1).Pending {
		t.Errorf("now = %+v", m)
	}
	if _, err := Map(b.x, 3); post.KindOf(err) != post.NotFound {
		t.Errorf("at a post that doesn't exist: %v", err)
	}
}

// random returns a board of random posts, marks, and steps.
func random(t *testing.T, seed uint64) *board {
	r := rand.New(rand.NewPCG(seed, 1))
	b := newBoard(t, "")
	n := []int{5, 20, 60, 150}[r.IntN(4)]
	dense := []float64{.1, .3, .7}[r.IntN(3)]
	chance := func(p float64) bool { return r.Float64() < p }
	var ids, roots []int64
	for i := range n {
		id := int64(i*2 + 1 + r.IntN(2))
		thread := id
		if len(roots) > 0 && !chance(.25) {
			thread = roots[r.IntN(len(roots))]
		} else {
			roots = append(roots, id)
		}
		b.x.Posts = append(b.x.Posts, post.ExploredPost{ID: id, Thread: thread, Heading: "h"})
		ids = append(ids, id)
	}
	keys := []string{"informs", "supports", "reviews", "revisits", "contradicts", "supersedes"}
	for i, id := range ids {
		before := ids[max(0, i-10):i]
		earlier := func() int64 { return before[r.IntN(len(before))] }
		have := map[string]bool{}
		give := func(p float64, f func() string) {
			if !chance(p) {
				return
			}
			if m := f(); !have[m] {
				have[m] = true
				b.mark(id, m)
			}
		}
		if chance(dense * .6) {
			b.step(id)
		}
		if len(before) > 0 {
			for range r.IntN(4) {
				give(dense, func() string { return fmt.Sprintf("succeed:#%d", earlier()) })
			}
			give(dense*.4, func() string { return fmt.Sprintf("part:#%d", earlier()) })
			give(dense, func() string { return fmt.Sprintf("%s:#%d", keys[r.IntN(6)], earlier()) })
		}
		give(.06, func() string { return "stage:" + []string{"a", "b", "c"}[r.IntN(3)] })
		give(.15, func() string { return "status:" + post.Statuses[r.IntN(4)] })
		give(.04, func() string { return "skip" })
		give(dense, func() string { return []string{"cat:pit", "cat:pit T", "cat:open U"}[r.IntN(3)] })
	}
	return b
}

// What api/explore.md says of every map holds for random ones.
func TestRandomMaps(t *testing.T) {
	forks, byOrigin, alsoDone := 0, 0, 0
	for seed := range uint64(150) {
		b := random(t, seed)
		m := b.now()
		fail := func(format string, args ...any) {
			t.Helper()
			t.Errorf("seed %d: %s", seed, fmt.Sprintf(format, args...))
		}

		// Every post is in one step, not placed, or left out.
		seen := map[int64]int{}
		for _, s := range m.Steps {
			for _, p := range s.Posts {
				seen[p]++
			}
			if s.Posts[0] != s.ID || !slices.IsSorted(s.Posts) {
				fail("step %d's posts: %v", s.ID, s.Posts)
			}
		}
		for _, u := range m.Unplaced {
			seen[u.ID]++
		}
		for _, u := range m.Skipped {
			seen[u.ID]++
		}
		for _, p := range b.x.Posts {
			if seen[p.ID] != 1 {
				fail("#%d is %d times on the map", p.ID, seen[p.ID])
			}
		}

		// Every step is reached once, along the lines, from a way's first
		// step or a beginning, without a ring.
		roots := map[int64]bool{}
		for _, st := range m.Stages {
			if len(st.Way) == 0 {
				fail("stage %q has no way", st.ID)
			}
			roots[st.Way[0]] = true
			for i, id := range st.Way[1:] {
				if on := stepOf(m, id).On; on == nil || *on != st.Way[i] {
					fail("stage %q's way is broken: %v", st.ID, st.Way)
				}
			}
			for _, id := range st.Beginnings {
				roots[id] = true
			}
		}
		for _, s := range m.Steps {
			n := s
			for k := 0; n.On != nil; k++ {
				if k > len(m.Steps) {
					fail("step %d is in a ring", s.ID)
					break
				}
				n = stepOf(m, *n.On)
			}
			if !roots[n.ID] {
				fail("step %d hangs on %d, which is nowhere", s.ID, n.ID)
			}
			// Every remaining origin is shown as it says, once.
			for _, o := range s.Origins {
				if o.Step >= s.ID {
					fail("step %d has the origin %d", s.ID, o.Step)
				}
				leads := slices.ContainsFunc(stepOf(m, o.Step).Words, func(w post.MapWord) bool { return w.Kind == post.WordLeads && slices.Contains(w.Steps, s.ID) })
				later := slices.ContainsFunc(s.Words, func(w post.MapWord) bool {
					return w.Kind == post.WordLater && slices.Equal(w.Steps, []int64{o.Step}) && *w.Post == o.Post
				})
				first := slices.ContainsFunc(m.Stages, func(st post.MapStage) bool { return st.Way[0] == s.ID })
				for how, is := range map[string]bool{post.ShownLine: s.On != nil && *s.On == o.Step, post.ShownJoin: slices.Contains(s.Joins, o.Step),
					post.ShownLeads: leads, post.ShownLater: later} {
					if is != (o.Shown == how) {
						fail("step %d's origin %d, shown as %s: %s is %v", s.ID, o.Step, o.Shown, how, is)
					}
				}
				if o.Shown == post.ShownWay && !first {
					fail("step %d isn't the first of a way", s.ID)
				}
			}
		}

		// The stages make a tree from the first, each going on from one
		// that began earlier; the main line is one path in it, from the
		// first to the stage of the last active step, else of the last.
		index := map[string]int{}
		for i, st := range m.Stages {
			index[st.ID] = i
		}
		end := len(m.Stages) - 1
		for _, s := range m.Steps {
			if s.Status == "active" {
				end = index[s.Stage]
			}
		}
		for i, st := range m.Stages {
			f := st.From
			if (i == 0) != (f == nil) {
				fail("stage %q goes on from %+v", st.ID, f)
				continue
			}
			if f == nil {
				continue
			}
			p, ok := index[f.Stage]
			if !ok || p >= i || stepOf(m, f.Step).Stage != f.Stage {
				fail("stage %q goes on from %+v", st.ID, f)
				continue
			}
			from := m.Stages[p]
			if f.Post == nil && f.Step != from.Way[len(from.Way)-1] {
				fail("stage %q goes on from %q by none, not at its end", st.ID, f.Stage)
			}
			if f.Post != nil && !slices.Contains(stepOf(m, st.Way[0]).Origins, post.Origin{Step: f.Step, Post: *f.Post, Shown: post.ShownWay}) {
				fail("stage %q goes on from %+v, which its way's first step doesn't show", st.ID, f)
			}
			if st.Main && (!from.Main || f.Step != from.Way[len(from.Way)-1]) {
				fail("main stage %q goes on from %q at %d, which isn't its exit", st.ID, f.Stage, f.Step)
			}
		}
		path := map[int]bool{}
		for i := end; len(m.Stages) > 0 && !path[i]; {
			path[i] = true
			if m.Stages[i].From == nil {
				break
			}
			i = index[m.Stages[i].From.Stage]
		}
		for i, st := range m.Stages {
			if st.Main != path[i] {
				fail("stage %q: main is %v, on the way to the main line's end %v", st.ID, st.Main, path[i])
			}
			if !st.Main {
				forks++
				if st.From.Post != nil {
					byOrigin++
				}
			}
			last := stepOf(m, st.Way[len(st.Way)-1])
			active := slices.ContainsFunc(m.Steps, func(s post.MapStep) bool { return s.Stage == st.ID && s.Status == "active" })
			for _, s := range m.Steps {
				says := slices.ContainsFunc(s.Words, func(w post.MapWord) bool { return w.Kind == post.WordActive })
				if s.Stage == st.ID && says != (!st.Main && active && s.ID == last.ID) {
					fail("step %d of stage %q says also being done: %v", s.ID, st.ID, says)
				}
				if says && s.Stage == st.ID {
					alsoDone++
				}
			}
			if i == end && (m.Now == nil) != (last.Status == "paused" || last.Status == "dropped" || last.Status == "done") || m.Now != nil && i == end && *m.Now != last.ID {
				fail("now is %v, the main line ends at %d", m.Now, last.ID)
			}
		}

		// The same input gives the same map, whatever order posts' marks
		// come in.
		if again := b.now(); !reflect.DeepEqual(again, m) {
			fail("another run gives another map")
		}
		r := rand.New(rand.NewPCG(seed, 2))
		other := &board{t: t, x: b.x}
		byPost := map[int64][]post.Mark{}
		for _, k := range b.x.Marks {
			byPost[k.Post] = append(byPost[k.Post], k)
		}
		other.x.Posts, other.x.Marks, other.x.Steps = slices.Clone(b.x.Posts), nil, slices.Clone(b.x.Steps)
		r.Shuffle(len(other.x.Posts), func(i, j int) { other.x.Posts[i], other.x.Posts[j] = other.x.Posts[j], other.x.Posts[i] })
		for _, p := range other.x.Posts {
			other.x.Marks = append(other.x.Marks, byPost[p.ID]...)
		}
		slices.Reverse(other.x.Steps)
		if got := other.now(); !reflect.DeepEqual(got, m) {
			fail("another order gives another map")
		}

		// A mark without effect can go without one.
		for _, k := range m.Idle[:min(len(m.Idle), 8)] {
			less := &board{t: t, x: b.x}
			less.x.Marks = slices.DeleteFunc(slices.Clone(b.x.Marks), func(o post.Mark) bool { return o.Post == k.Post && o.Mark == k.Mark && o.Title == k.Title })
			got := less.now()
			got.Idle = m.Idle
			if !reflect.DeepEqual(got, m) {
				fail("without #%d %s, the map differs", k.Post, k.Mark)
				break
			}
		}

		// Looking back, steps are what they are now, as far as they go.
		if len(b.x.Posts) == 0 {
			continue
		}
		back := b.at(b.x.Posts[r.IntN(len(b.x.Posts))].ID)
		for _, s := range back.Steps {
			n := stepOf(m, s.ID)
			if s.Named != n.Named || s.Stage != n.Stage || len(s.Posts) > len(n.Posts) || !slices.Equal(s.Posts, n.Posts[:len(s.Posts)]) || !reflect.DeepEqual(s.On, n.On) || len(s.Origins) != len(n.Origins) {
				fail("step %d at #%d = %+v, now %+v", s.ID, *back.At, s, n)
			}
		}
		if j, err := json.Marshal(back); err != nil || strings.Contains(string(j), ":null,\"types\"") || strings.Contains(string(j), `"steps":null`) ||
			strings.Contains(string(j), `"words":null`) || strings.Contains(string(j), `"posts":null`) || strings.Contains(string(j), `"relations":null`) {
			fail("a list is null: %s %v", j, err)
		}
	}
	if forks < 20 || byOrigin < 5 || alsoDone < 5 {
		t.Errorf("the boards have %d forks, %d by an origin, %d also being done", forks, byOrigin, alsoDone)
	}
}

// Naming a post amid a step keeps it on from that step, and clearing the name
// gives the map back.
func TestNamingRandomPosts(t *testing.T) {
	tried := 0
	for seed := range uint64(150) {
		b := random(t, seed)
		m := b.now()
		for _, s := range m.Steps {
			for i, id := range s.Posts[1:] {
				if slices.ContainsFunc(b.x.Marks, func(k post.Mark) bool { return k.Post == id && (k.Key == "succeed" || k.Key == "stage") }) {
					continue
				}
				tried++
				got := b.step(id).now()
				want(t, fmt.Sprintf("seed %d: #%d named", seed, id), strings.Fields(origins(got, id) + " ?")[0], fmt.Sprintf("%d@%d", s.ID, s.Posts[i]))
				if !reflect.DeepEqual(b.clear(id).now(), m) {
					t.Errorf("seed %d: #%d named and cleared gives another map", seed, id)
				}
				break
			}
		}
	}
	if tried < 300 {
		t.Errorf("only %d posts were named", tried)
	}
}

func BenchmarkMap(b *testing.B) {
	// 1000 posts with 1000 marks, in threads of about 7, half of the steps
	// with a title of their own.
	r := rand.New(rand.NewPCG(1, 1))
	x := post.Exploration{Board: "b"}
	var root int64
	for id := int64(1); id <= 1000; id++ {
		if root == 0 || r.IntN(7) == 0 {
			root = id
		}
		x.Posts = append(x.Posts, post.ExploredPost{ID: id, Thread: root, Heading: "heading"})
		if id == 1 || (id == root && r.IntN(2) == 0) {
			x.Steps = append(x.Steps, post.Step{Post: id, Title: "step"})
		}
	}
	for i := range 1000 {
		id := int64(i + 1)
		m := post.Mark{Post: id, Key: "cat", Word: "pit", Title: "T", Text: "See #1 and #2."}
		if id > 1 && i%2 == 0 {
			to := max(1, id-1-r.Int64N(20))
			m = post.Mark{Post: id, Key: "succeed", To: &to}
		}
		x.Marks = append(x.Marks, m)
	}
	m, err := Map(x, 0)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportMetric(float64(len(m.Steps)), "steps")
	for b.Loop() {
		if _, err := Map(x, 0); err != nil {
			b.Fatal(err)
		}
	}
}
