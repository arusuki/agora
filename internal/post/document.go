package post

import (
	"fmt"
	"strings"
)

// DocumentKind is what a document's agora says that it is.
const DocumentKind = "marks 1"

// Document holds a board's types, stages, steps, and marks, as api/
// explore.md's Export and import says.
type Document struct {
	Agora  string     `json:"agora,omitempty"`
	Types  []DocType  `json:"types"`
	Stages []DocStage `json:"stages"`
	Steps  []DocStep  `json:"steps"`
	Marks  []DocMark  `json:"marks"`
}

// DocType is a type in a document. A nil field has its default.
type DocType struct {
	ID    string  `json:"id"`
	Name  *string `json:"name,omitempty"`
	Text  *string `json:"text,omitempty"`
	Color *string `json:"color,omitempty"`
	Shape *string `json:"shape,omitempty"`
	Role  *string `json:"role,omitempty"`
}

// DocStage is a stage in a document.
type DocStage struct {
	ID   string  `json:"id"`
	Name *string `json:"name,omitempty"`
	Text *string `json:"text,omitempty"`
}

// DocStep is a post's step in a document.
type DocStep struct {
	Post  int64  `json:"post"`
	Title string `json:"title"`
	Text  string `json:"text,omitempty"`
}

// DocMark is a post's mark in a document.
type DocMark struct {
	Post  int64  `json:"post"`
	Mark  string `json:"mark"`
	Title string `json:"title,omitempty"`
	Text  string `json:"text,omitempty"`
}

// NewDocument returns a document without anything in it.
func NewDocument() Document {
	return Document{Types: []DocType{}, Stages: []DocStage{}, Steps: []DocStep{}, Marks: []DocMark{}}
}

// Export returns the document of what x holds.
func (x Exploration) Export() Document {
	d := NewDocument()
	d.Agora = DocumentKind
	for _, t := range x.Types {
		d.Types = append(d.Types, docType(t.ID, Def{t.Name, t.Color, t.Shape, t.Role, t.Text}))
	}
	for _, s := range x.Stages {
		d.Stages = append(d.Stages, docStage(s.ID, Def{Name: s.Name, Text: s.Text}))
	}
	for _, s := range x.Steps {
		d.Steps = append(d.Steps, DocStep{Post: s.Post, Title: s.Title, Text: s.Text})
	}
	for _, m := range x.Marks {
		d.Marks = append(d.Marks, DocMark{Post: m.Post, Mark: m.Mark, Title: m.Title, Text: m.Text})
	}
	return d
}

func docType(id string, d Def) DocType {
	return DocType{ID: id, Name: &d.Name, Text: unlessEmpty(d.Text), Color: &d.Color, Shape: &d.Shape, Role: &d.Role}
}

func docStage(id string, d Def) DocStage {
	return DocStage{ID: id, Name: &d.Name, Text: unlessEmpty(d.Text)}
}

func unlessEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// ImportRequest asks to import a document.
type ImportRequest struct {
	Document Document `json:"document"`
	Check    bool     `json:"check,omitempty"`
	Again    bool     `json:"again,omitempty"`
}

// Imported is what an import did, or would do, as api/explore.md's
// <imported> shape.
type Imported struct {
	Change   *Change  `json:"change"`
	Added    Document `json:"added"`
	Kept     Document `json:"kept"`
	Withheld Document `json:"withheld"`
	// Same is the number of things that the board has as the document does.
	Same int `json:"same"`
}

// Made is a change that can be taken back, as api/explore.md's <made> shape.
type Made struct {
	Change Change `json:"change"`
	Types  int    `json:"types"`
	Stages int    `json:"stages"`
	Steps  int    `json:"steps"`
	Marks  int    `json:"marks"`
}

// Things is the number of things that the change gave and the board has.
func (m Made) Things() int { return m.Types + m.Stages + m.Steps + m.Marks }

// Undone is what taking a change back did, as api/explore.md's <undone>
// shape.
type Undone struct {
	Change *Change  `json:"change"`
	Undid  Change   `json:"undid"`
	Ended  Document `json:"ended"`
	Kept   Document `json:"kept"`
}

// DocRecord is what a board has, and had, of what a document may have.
type DocRecord struct {
	Board string
	Has   func(post int64) bool
	// Now is what the board has, as an export.
	Now Document
	// Gone is what ended, whether or not the board has it again.
	Gone Document
}

// Plan is what an import of a document into a board adds, keeps, and
// withholds. Defs and Args are what Added holds, checked, in its order.
type Plan struct {
	Imported
	Types, Stages []Def
	Marks         []MarkArg
}

// docItem is a thing of a document, checked.
type docItem struct {
	kind string
	doc  Document // holding it alone
	// id says which things of a kind are the same, and one, unless it is
	// empty, which a post can't have with it.
	id, one string
	// value is all of it, so that equal ones are equal.
	value string
	def   Def
	arg   MarkArg
}

// The kinds of a document's things, which are its lists' names.
const (
	docTypes  = "types"
	docStages = "stages"
	docSteps  = "steps"
	docMarks  = "marks"
)

func typeItem(id string, d Def) docItem {
	i := docItem{kind: docTypes, id: id, value: fmt.Sprintf("%q", d), def: d, doc: NewDocument()}
	i.doc.Types = append(i.doc.Types, docType(id, d))
	return i
}

func stageItem(id string, d Def) docItem {
	i := docItem{kind: docStages, id: id, value: fmt.Sprintf("%q", d), def: d, doc: NewDocument()}
	i.doc.Stages = append(i.doc.Stages, docStage(id, d))
	return i
}

func stepItem(s DocStep) docItem {
	i := docItem{kind: docSteps, id: fmt.Sprint(s.Post), value: fmt.Sprintf("%q", []string{s.Title, s.Text}), doc: NewDocument()}
	i.doc.Steps = append(i.doc.Steps, s)
	return i
}

func markItem(m DocMark, arg MarkArg) docItem {
	m.Mark = arg.String()
	i := docItem{kind: docMarks, id: fmt.Sprintf("%d %s %s", m.Post, m.Mark, m.Title), value: fmt.Sprintf("%q", []string{m.Mark, m.Title, m.Text}), arg: arg, doc: NewDocument()}
	if KeySingle(arg.Key) {
		i.one = fmt.Sprintf("%d %s", m.Post, arg.Key)
	}
	i.doc.Marks = append(i.doc.Marks, m)
	return i
}

// items returns the things of d, in its order, each as the commands that set
// such things would take it, or an error that names the first that isn't. A
// nil has is for a document that a board gave, whose posts it may lack by
// now.
func (d Document) items(board string, has func(int64) bool) ([]docItem, error) {
	var out []docItem
	of := func(format string, args ...any) func(error) error {
		what := fmt.Sprintf(format, args...)
		return func(err error) error { return Errorf(Invalid, "%s: %v", what, err) }
	}
	exists := func(id int64) error {
		if has != nil && !has(id) {
			return NoPost(board, id)
		}
		return nil
	}
	for _, t := range d.Types {
		fail := of("the type %q", t.ID)
		def, err := TypeChange{Name: t.Name, Color: t.Color, Shape: t.Shape, Role: t.Role, Text: t.Text}.Apply(NewType(t.ID))
		if err == nil {
			err = CheckDefID("type", t.ID)
		}
		if err != nil {
			return nil, fail(err)
		}
		out = append(out, typeItem(t.ID, def))
	}
	for _, s := range d.Stages {
		fail := of("the stage %q", s.ID)
		def, err := StageChange{Name: s.Name, Text: s.Text}.Apply(Def{Name: s.ID})
		if err == nil {
			err = CheckDefID("stage", s.ID)
		}
		if err != nil {
			return nil, fail(err)
		}
		out = append(out, stageItem(s.ID, def))
	}
	for _, s := range d.Steps {
		fail := of("the step of #%d", s.Post)
		title, text, err := StepChange{Title: &s.Title, Text: &s.Text}.Apply("", "")
		if err == nil {
			err = exists(s.Post)
		}
		if err != nil {
			return nil, fail(err)
		}
		out = append(out, stepItem(DocStep{Post: s.Post, Title: title, Text: text}))
	}
	for _, m := range d.Marks {
		fail := of("the mark %q of #%d", m.Mark, m.Post)
		args, title, text, err := MarkRequest{Marks: []string{m.Mark}, Title: unlessEmpty(m.Title), Text: unlessEmpty(m.Text)}.Args()
		if err == nil {
			err = exists(m.Post)
		}
		if err == nil {
			err = args[0].CheckOn(m.Post)
		}
		if err == nil && args[0].To != 0 {
			err = exists(args[0].To)
		}
		if err != nil {
			return nil, fail(err)
		}
		m := DocMark{Post: m.Post}
		if title != nil {
			m.Title = *title
		}
		if text != nil {
			m.Text = *text
		}
		out = append(out, markItem(m, args[0]))
	}
	return out, nil
}

// add adds what o has to d.
func (d *Document) add(o Document) {
	d.Types = append(d.Types, o.Types...)
	d.Stages = append(d.Stages, o.Stages...)
	d.Steps = append(d.Steps, o.Steps...)
	d.Marks = append(d.Marks, o.Marks...)
}

// Plan returns what an import of req into the board of r does, as api/
// explore.md's Export and import says, or an error of kind Invalid for a
// document that is refused.
func (r DocRecord) Plan(req ImportRequest) (Plan, error) {
	p := Plan{Imported: Imported{Added: NewDocument(), Kept: NewDocument(), Withheld: NewDocument()}}
	if req.Document.Agora != DocumentKind {
		return p, Errorf(Invalid, "the document isn't one that agora can import: its agora is %q, not %q", req.Document.Agora, DocumentKind)
	}
	items, err := req.Document.items(r.Board, r.Has)
	if err != nil {
		return p, err
	}
	now, err := r.Now.items(r.Board, nil)
	if err != nil {
		return p, err
	}
	gone, err := r.Gone.items(r.Board, nil)
	if err != nil {
		return p, err
	}
	type key struct{ kind, id string }
	// has are the things that the board has, or that the document says, by
	// what makes them the same, and by what a post has one of; defs are the
	// types and stages that the board has or is given, was what ended, and
	// said what the document said.
	has, was, defs, said := map[key]string{}, map[key]bool{}, map[key]bool{}, map[key]bool{}
	take := func(i docItem) {
		has[key{i.kind, i.id}] = i.value
		if i.one != "" {
			has[key{i.kind, i.one}] = i.value
		}
	}
	for _, i := range now {
		take(i)
		defs[key{i.kind, i.id}] = true
	}
	for _, i := range gone {
		was[key{i.kind, i.id}] = true
	}
	for _, i := range items {
		once := key{i.kind, i.id + " " + i.value}
		if said[once] {
			continue
		}
		said[once] = true
		k := key{i.kind, i.id}
		value, ok := has[k]
		if !ok && i.one != "" {
			value, ok = has[key{i.kind, i.one}]
		}
		switch {
		case ok && value == i.value:
			p.Same++
		case ok:
			p.Kept.add(i.doc)
		case was[k] && !req.Again:
			take(i)
			p.Withheld.add(i.doc)
		default:
			if err := needed(i, func(kind string) bool { return defs[key{kind, i.arg.Word}] }); err != nil {
				return p, err
			}
			take(i)
			defs[k] = true
			p.Added.add(i.doc)
			switch i.kind {
			case docTypes:
				p.Types = append(p.Types, i.def)
			case docStages:
				p.Stages = append(p.Stages, i.def)
			case docMarks:
				p.Marks = append(p.Marks, i.arg)
			}
		}
	}
	return p, nil
}

// needed returns an error if i is a mark whose type or stage isn't there,
// which has says, given the list that it is in.
func needed(i docItem, has func(kind string) bool) error {
	for _, n := range []struct{ key, kind, noun string }{{KeyCat, docTypes, "type"}, {KeyStage, docStages, "stage"}} {
		if i.kind == docMarks && i.arg.Key == n.key && !has(n.kind) {
			return Errorf(Invalid, "the mark %q of #%d: neither the board nor what is imported has the %s %q", i.arg, i.doc.Marks[0].Post, n.noun, i.arg.Word)
		}
	}
	return nil
}

// Empty reports whether the document has nothing in it.
func (d Document) Empty() bool {
	return len(d.Types)+len(d.Stages)+len(d.Steps)+len(d.Marks) == 0
}

// Counts says how many of each thing the document has, such as 2 steps and 1
// mark.
func (d Document) Counts() string {
	return counts(len(d.Types), len(d.Stages), len(d.Steps), len(d.Marks))
}

// Counts says how many of each thing the change gave and the board has.
func (m Made) Counts() string { return counts(m.Types, m.Stages, m.Steps, m.Marks) }

func counts(types, stages, steps, marks int) string {
	var out []string
	for _, c := range []struct {
		n    int
		noun string
	}{{types, "type"}, {stages, "stage"}, {steps, "step"}, {marks, "mark"}} {
		switch c.n {
		case 0:
		case 1:
			out = append(out, "1 "+c.noun)
		default:
			out = append(out, fmt.Sprintf("%d %ss", c.n, c.noun))
		}
	}
	switch n := len(out); n {
	case 0:
		return "nothing"
	case 1, 2:
		return strings.Join(out, " and ")
	default:
		return strings.Join(out[:n-1], ", ") + ", and " + out[n-1]
	}
}
