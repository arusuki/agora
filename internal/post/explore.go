package post

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Exploration is what a board's map follows from, as api/explore.md says.
type Exploration struct {
	Board string
	// Posts are the board's, in the order of their ids.
	Posts []ExploredPost
	// Types and Stages are the board's, in their order.
	Types  []Type
	Stages []Stage
	// Steps and Marks are those that posts have, by post, those of a post
	// in their order. Their Refs aren't filled.
	Steps []Step
	Marks []Mark
}

// ExploredPost is a post as a map needs it.
type ExploredPost struct {
	ID, Thread      int64
	Heading         string
	Author, Created string
}

// Has returns what says whether the board has a post.
func (x Exploration) Has() func(id int64) bool {
	has := make(map[int64]bool, len(x.Posts))
	for _, p := range x.Posts {
		has[p.ID] = true
	}
	return func(id int64) bool { return has[id] }
}

// RefsIn returns the posts that a sentence of post id refers to, of those
// that has says there are.
func RefsIn(text string, id int64, has func(int64) bool) []int64 {
	out := []int64{}
	for _, r := range Refs(text) {
		if r != id && has(r) {
			out = append(out, r)
		}
	}
	return out
}

// maxHeading is the most characters of a post's heading.
const maxHeading = 80

// Heading returns the heading of post id, as api/explore.md defines it.
// title is empty unless the post is a thread's first.
func Heading(id int64, title, body string) string {
	if title != "" {
		return title
	}
	for l := range strings.Lines(body) {
		l = strings.TrimSpace(l)
		for {
			rest, ok := withoutSign(l)
			if !ok {
				break
			}
			l = rest
		}
		if l == "" {
			continue
		}
		if utf8.RuneCountInString(l) > maxHeading {
			l = string([]rune(l)[:maxHeading-1]) + "…"
		}
		return l
	}
	return fmt.Sprintf("#%d", id)
}

// withoutSign returns s without the sign of a heading, a quote, or a list
// that it begins with, and the whitespace after that, if it begins with one.
func withoutSign(s string) (string, bool) {
	n := len(s) - len(strings.TrimLeft(s, "#"))
	if n == 0 && s != "" && strings.ContainsRune(">*+-", rune(s[0])) {
		n = 1
	}
	if n == 0 || n > 6 {
		return s, false
	}
	rest := strings.TrimLeftFunc(s[n:], unicode.IsSpace)
	return rest, rest == "" || len(rest) < len(s)-n
}

// Map is a board's map, as api/explore.md's <map> shape.
type Map struct {
	Board string `json:"board"`
	// At is the post that it looks back to, or nil.
	At       *int64     `json:"at"`
	Types    []Type     `json:"types"`
	Stages   []MapStage `json:"stages"`
	Steps    []MapStep  `json:"steps"`
	Now      *int64     `json:"now"`
	Findings []Finding  `json:"findings"`
	Waiting  []Finding  `json:"waiting"`
	Unplaced []Unplaced `json:"unplaced"`
	Skipped  []Skipped  `json:"skipped"`
	Idle     []Mark     `json:"idle"`
}

// MapStage is a stage of a map's main line, as its <map stage> shape.
type MapStage struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Text       string  `json:"text"`
	Pending    bool    `json:"pending"`
	Way        []int64 `json:"way"`
	Beginnings []int64 `json:"beginnings"`
	Steps      int     `json:"steps"`
	// Main is whether it is on the main line, and From the stage that it
	// goes on from, or nil for the first.
	Main bool       `json:"main"`
	From *StageFrom `json:"from"`
}

// StageFrom is where a stage goes on from: a stage, at one of its steps, and
// the post by which it does, or nil if it only began after that stage.
type StageFrom struct {
	Stage string `json:"stage"`
	Step  int64  `json:"step"`
	Post  *int64 `json:"post"`
}

// MapStep is a step of a map, as its <map step> shape.
type MapStep struct {
	ID        int64      `json:"id"`
	Thread    int64      `json:"thread"`
	Title     string     `json:"title"`
	Text      string     `json:"text"`
	Refs      []int64    `json:"refs"`
	Named     bool       `json:"named"`
	Pending   bool       `json:"pending"`
	Stage     string     `json:"stage"`
	Types     []string   `json:"types"`
	Status    string     `json:"status"`
	Posts     []int64    `json:"posts"`
	Way       bool       `json:"way"`
	On        *int64     `json:"on"`
	Joins     []int64    `json:"joins"`
	Origins   []Origin   `json:"origins"`
	Words     []MapWord  `json:"words"`
	Relations []Relation `json:"relations"`
}

// Origin is a step that another goes on from, at a post.
type Origin struct {
	Step  int64  `json:"step"`
	Post  int64  `json:"post"`
	Shown string `json:"shown"`
}

// How a map shows an origin.
const (
	ShownLine  = "line"
	ShownJoin  = "join"
	ShownWay   = "way"
	ShownLater = "later"
	ShownLeads = "leads"
	ShownSaid  = "said"
)

// MapWord is what a map says of a step in words.
type MapWord struct {
	Kind  string  `json:"kind"`
	Steps []int64 `json:"steps"`
	Post  *int64  `json:"post"`
}

// The kinds of a map's words.
const (
	WordFrom    = "from"
	WordAnew    = "anew"
	WordPaused  = "paused"
	WordDropped = "dropped"
	WordNow     = "now"
	WordUnnamed = "unnamed"
	WordLater   = "later"
	WordUses    = "uses"
	WordLeads   = "leads"
	WordActive  = "active"
)

// Phrase returns the kind's words, as api/explore.md lists them.
func (w MapWord) Phrase() string {
	switch w.Kind {
	case WordFrom:
		return "goes on from"
	case WordAnew:
		return "begins anew"
	case WordUnnamed:
		return "not named yet"
	case WordLater:
		return "also goes on from"
	case WordUses:
		return "also uses"
	case WordLeads:
		return "also leads to"
	case WordActive:
		return "also being done"
	}
	return w.Kind
}

// Relation is a mark between two steps that moves nothing on the map.
type Relation struct {
	Key  string `json:"key"`
	Post int64  `json:"post"`
	To   int64  `json:"to"`
	Step int64  `json:"step"`
}

// Finding is what a cat mark says that a post holds, as the <finding> shape.
type Finding struct {
	Post   int64   `json:"post"`
	Thread int64   `json:"thread"`
	Type   string  `json:"type"`
	Name   string  `json:"name"`
	Text   string  `json:"text"`
	Refs   []int64 `json:"refs"`
	// Step and Stage are nil for one of a post that is in no step.
	Step  *int64  `json:"step"`
	Stage *string `json:"stage"`
	Given Change  `json:"given"`
}

// Unplaced is a post that is in no step.
type Unplaced struct {
	ID      int64  `json:"id"`
	Thread  int64  `json:"thread"`
	Heading string `json:"heading"`
}

// Skipped is a post that a map leaves out, with the reason, if it has one.
type Skipped struct {
	Unplaced
	Text string `json:"text"`
}

// CheckRole returns an error of kind Invalid unless s is a type's role.
func CheckRole(s string) error { return TypeChange{Role: &s}.Check() }

// FindingsOf returns the map's findings of types, or of every type if there
// are none, and, unless role is empty, only those of types with that role. A
// type that the board lacks is an error of kind NotFound.
func (m Map) FindingsOf(types []string, role string) ([]Finding, error) {
	roles := map[string]string{}
	for _, t := range m.Types {
		roles[t.ID] = t.Role
	}
	for _, t := range types {
		if _, ok := roles[t]; !ok {
			return nil, NoType(NotFound, m.Board, t)
		}
	}
	out := []Finding{}
	for _, f := range m.Findings {
		if (len(types) == 0 || slices.Contains(types, f.Type)) && (role == "" || roles[f.Type] == role) {
			out = append(out, f)
		}
	}
	return out, nil
}
