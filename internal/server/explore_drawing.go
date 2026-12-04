package server

import (
	"encoding/json"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/zlcwwhq/agora/internal/explore"
	"github.com/zlcwwhq/agora/internal/post"
)

// drawing is what the map's script draws: every map that it can look back
// to, worked out here, so that the script works none out. What maps have is
// kept once, in lists; of each map there is only how its own lists, of
// numbers of things in those, differ from those of the map before.
type drawing struct {
	Board string      `json:"board"`
	Types []drawnType `json:"types"`
	Posts []drawnPost `json:"posts"`
	// Stages, Steps, and Findings are all that the maps have.
	Stages   []drawnStage   `json:"stages"`
	Steps    []drawnStep    `json:"steps"`
	Findings []drawnFinding `json:"findings"`
	// Times are the maps at each post, in their order, and the one of now.
	Times []drawnTime `json:"times"`
}

// drawnType is a type of findings. Role is what it does.
type drawnType struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
	Shape string `json:"shape"`
	Role  string `json:"role"`
}

// drawnPost is a post.
type drawnPost struct {
	ID      int64  `json:"id"`
	Thread  int64  `json:"thread"`
	Heading string `json:"heading"`
	Who     string `json:"who"`
	When    string `json:"when"`
}

// drawnPiece is a piece of a sentence, a reference to the post To unless
// that is 0.
type drawnPiece struct {
	Text string `json:"t"`
	To   int64  `json:"to,omitempty"`
}

type drawnStage struct {
	ID      string       `json:"id"`
	Name    string       `json:"name"`
	Text    []drawnPiece `json:"text"`
	Pending bool         `json:"pending,omitempty"`
	// Way are its way's steps, and Off the beginnings off it.
	Way []int64 `json:"way"`
	Off []int64 `json:"off"`
	// Main is whether it is on the main line, and From what it goes on from,
	// or nil for the first stage.
	Main bool       `json:"main,omitempty"`
	From *drawnFrom `json:"from,omitempty"`
}

// drawnFrom is where a stage goes on from: a stage, at one of its steps, by
// an origin at the post At, or by none if that is 0.
type drawnFrom struct {
	Stage string `json:"stage"`
	Step  int64  `json:"step"`
	At    int64  `json:"at,omitempty"`
}

type drawnStep struct {
	ID        int64           `json:"id"`
	Title     string          `json:"title"`
	Text      []drawnPiece    `json:"text"`
	Named     bool            `json:"named,omitempty"`
	Pending   bool            `json:"pending,omitempty"`
	Types     []string        `json:"types"`
	Posts     []int64         `json:"posts"`
	Way       bool            `json:"way,omitempty"`
	On        int64           `json:"on,omitempty"`
	Joins     []int64         `json:"joins"`
	Origins   [][2]int64      `json:"origins"`
	Words     []drawnWord     `json:"words"`
	Relations []drawnRelation `json:"relations"`
}

// drawnWord is what the map says of a step: words, the steps that they
// name, and a post, or 0.
type drawnWord struct {
	Phrase string  `json:"p"`
	Steps  []int64 `json:"s,omitempty"`
	Post   int64   `json:"at,omitempty"`
}

type drawnRelation struct {
	Key  string `json:"key"`
	Post int64  `json:"post"`
	To   int64  `json:"to"`
	Step int64  `json:"step"`
}

// drawnFinding is a finding. Step is the one that it is of, or 0.
type drawnFinding struct {
	Post int64        `json:"post"`
	Type string       `json:"type"`
	Name string       `json:"name"`
	Text []drawnPiece `json:"text"`
	Step int64        `json:"step,omitempty"`
}

// drawnTime is how a map's lists differ from those of the map before, as
// splices: where, how many numbers go, and those that come. At is its post,
// or 0 for now, and Now the step that is now, or 0.
type drawnTime struct {
	At       int64   `json:"at"`
	Now      int64   `json:"now,omitempty"`
	Stages   [][]int `json:"stages,omitempty"`
	Steps    [][]int `json:"steps,omitempty"`
	Findings [][]int `json:"findings,omitempty"`
	Waiting  [][]int `json:"waiting,omitempty"`
}

// drawingOf works out the drawing of a board's maps. stamp is how a page
// writes when something was.
func drawingOf(x post.Exploration, stamp func(string) string) (drawing, error) {
	d := drawing{Board: x.Board, Types: []drawnType{}, Posts: []drawnPost{}, Stages: []drawnStage{}, Steps: []drawnStep{}, Findings: []drawnFinding{}}
	for _, q := range x.Posts {
		d.Posts = append(d.Posts, drawnPost{q.ID, q.Thread, q.Heading, q.Author, stamp(q.Created)})
	}
	maps, err := mapsOf(x)
	if err != nil {
		return d, err
	}
	for _, t := range maps[len(maps)-1].Types {
		d.Types = append(d.Types, drawnType{t.ID, t.Name, t.Color, t.Shape, t.Role})
	}
	stages, steps, findings := pool[string, drawnStage]{}, pool[int64, drawnStep]{}, pool[findingKey, drawnFinding]{}
	var was [4][]int
	has := x.Has()
	for _, m := range maps {
		var is [4][]int
		for _, s := range m.Stages {
			is[0] = append(is[0], stages.index(s.ID, drawStage(s, has)))
		}
		for _, s := range m.Steps {
			is[1] = append(is[1], steps.index(s.ID, drawStep(s, has)))
		}
		for _, f := range m.Findings {
			is[2] = append(is[2], findings.index(keyOf(f), drawFinding(f)))
		}
		for _, f := range m.Waiting {
			is[3] = append(is[3], findings.index(keyOf(f), drawFinding(f)))
		}
		t := drawnTime{Stages: splices(was[0], is[0]), Steps: splices(was[1], is[1]), Findings: splices(was[2], is[2]), Waiting: splices(was[3], is[3])}
		if m.At != nil {
			t.At = *m.At
		}
		if m.Now != nil {
			t.Now = *m.Now
		}
		d.Times, was = append(d.Times, t), is
	}
	d.Stages, d.Steps, d.Findings = stages.all, steps.all, findings.all
	return d, nil
}

// mapsOf works out the board's maps at each of its posts, and the one of now.
func mapsOf(x post.Exploration) ([]post.Map, error) {
	maps := make([]post.Map, len(x.Posts)+1)
	errs := make([]error, len(maps))
	var all sync.WaitGroup
	n := runtime.GOMAXPROCS(0)
	for w := range n {
		all.Go(func() {
			for i := w; i < len(maps); i += n {
				var at int64
				if i < len(x.Posts) {
					at = x.Posts[i].ID
				}
				maps[i], errs[i] = explore.Map(x, at)
			}
		})
	}
	all.Wait()
	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}
	return maps, nil
}

func drawStage(s post.MapStage, has func(int64) bool) drawnStage {
	v := drawnStage{ID: s.ID, Name: s.Name, Text: pieces(s.Text, 0, has), Pending: s.Pending, Way: s.Way, Off: s.Beginnings, Main: s.Main}
	if f := s.From; f != nil {
		v.From = &drawnFrom{Stage: f.Stage, Step: f.Step}
		if f.Post != nil {
			v.From.At = *f.Post
		}
	}
	return v
}

func drawStep(s post.MapStep, has func(int64) bool) drawnStep {
	v := drawnStep{
		ID: s.ID, Title: s.Title, Text: pieces(s.Text, s.ID, has), Named: s.Named, Pending: s.Pending, Types: s.Types, Posts: s.Posts,
		Way: s.Way, Joins: s.Joins, Origins: [][2]int64{}, Words: []drawnWord{}, Relations: []drawnRelation{},
	}
	if s.On != nil {
		v.On = *s.On
	}
	for _, o := range s.Origins {
		v.Origins = append(v.Origins, [2]int64{o.Step, o.Post})
	}
	for _, w := range s.Words {
		v.Words = append(v.Words, drawnWord{Phrase: phrase(w), Steps: w.Steps})
		if w.Post != nil {
			v.Words[len(v.Words)-1].Post = *w.Post
		}
	}
	for _, r := range s.Relations {
		v.Relations = append(v.Relations, drawnRelation(r))
	}
	return v
}

func drawFinding(f post.Finding) drawnFinding {
	v := drawnFinding{Post: f.Post, Type: f.Type, Name: f.Name, Text: drawPieces(post.SplitRefs(f.Text, f.Refs))}
	if f.Step != nil {
		v.Step = *f.Step
	}
	return v
}

// findingKey tells a map's findings apart.
type findingKey struct {
	post       int64
	typ, title string
}

func keyOf(f post.Finding) findingKey { return findingKey{f.Post, f.Type, f.Name} }

func pieces(text string, id int64, has func(int64) bool) []drawnPiece {
	return drawPieces(post.SplitRefs(text, post.RefsIn(text, id, has)))
}

func drawPieces(ps []post.RefPiece) []drawnPiece {
	out := []drawnPiece{}
	for _, p := range ps {
		out = append(out, drawnPiece(p))
	}
	return out
}

// pool is a list of things of the maps, each once while it stays as it is.
type pool[K comparable, V any] struct {
	all  []V
	last map[K]int
}

// index returns the number of the thing v, whose key is k, and adds it
// unless it is as it was in the maps before.
func (p *pool[K, V]) index(k K, v V) int {
	if i, ok := p.last[k]; ok && reflect.DeepEqual(p.all[i], v) {
		return i
	}
	if p.last == nil {
		p.last = map[K]int{}
	}
	p.all = append(p.all, v)
	p.last[k] = len(p.all) - 1
	return len(p.all) - 1
}

// splices returns what makes the list was into is, from its end to its
// beginning, so that each splice's place is the one in was.
func splices(was, is []int) [][]int {
	in, out := map[int]bool{}, map[int]bool{}
	for _, i := range is {
		in[i] = true
	}
	for _, i := range was {
		out[i] = true
	}
	both := func(l []int, of map[int]bool) []int {
		return slices.DeleteFunc(slices.Clone(l), func(i int) bool { return !of[i] })
	}
	if !slices.Equal(both(was, in), both(is, out)) {
		// What stays changed its order.
		return [][]int{append([]int{0, len(was)}, is...)}
	}
	var all [][]int
	for a, b := 0, 0; a < len(was) || b < len(is); {
		if a < len(was) && b < len(is) && was[a] == is[b] {
			a, b = a+1, b+1
			continue
		}
		s := []int{a, 0}
		for ; a < len(was) && !in[was[a]]; a++ {
			s[1]++
		}
		for ; b < len(is) && !out[is[b]]; b++ {
			s = append(s, is[b])
		}
		all = append(all, s)
	}
	slices.Reverse(all)
	return all
}

// drawView is what the map's page has for its script.
type drawView struct {
	// Nonce is the random value of the answer, which lets the script run.
	Nonce string
	Data  json.RawMessage
	// At, Types, and Q are what the page was asked for: the post that it
	// looks back to, or 0, the types that it shows alone, and the words.
	At    int64
	Types []string
	Q     string
}

// Asked is what the page was asked for, as the script reads it.
func (v drawView) Asked() any {
	types := v.Types
	if types == nil {
		types = []string{}
	}
	return map[string]any{"at": v.At, "types": types, "q": v.Q}
}

// policyFor is the Content-Security-Policy of a page that only the script
// with this random value runs on, and that sends no requests.
func policyFor(nonce string) string {
	return "default-src 'none'; script-src 'nonce-" + nonce + "'; " + strings.TrimPrefix(security, "default-src 'none'; ")
}

// maxDrawings is the most boards whose drawings are kept.
const maxDrawings = 32

// drawings keeps the boards' drawings, since a map per post takes a while,
// until what they follow from changes.
type drawings struct {
	mu   sync.Mutex
	kept map[string]keptDrawing
}

type keptDrawing struct {
	of   post.Exploration
	data json.RawMessage
}

// get returns the drawing of x.
func (d *drawings) get(x post.Exploration, stamp func(string) string) (json.RawMessage, error) {
	d.mu.Lock()
	k, ok := d.kept[x.Board]
	d.mu.Unlock()
	if ok && reflect.DeepEqual(k.of, x) {
		return k.data, nil
	}
	v, err := drawingOf(x, stamp)
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.kept == nil {
		d.kept = map[string]keptDrawing{}
	}
	if _, ok := d.kept[x.Board]; !ok && len(d.kept) >= maxDrawings {
		for b := range d.kept {
			delete(d.kept, b)
			break
		}
	}
	d.kept[x.Board] = keptDrawing{x, data}
	return data, nil
}
