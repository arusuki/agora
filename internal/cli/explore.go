package cli

import (
	"flag"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/zlcwwhq/agora/internal/post"
)

// maxDocument is the most bytes of a document that import reads.
const maxDocument = 1 << 20

// exploreOpts are the flags of explore that no other command has.
type exploreOpts struct {
	at           string
	check, again bool
}

const exploreArgs = "[--at ID] | findings [TYPE]... [--role ROLE] [--at ID] | export | import FILE [--check] [--again] | changes [-n N] | undo CHANGE"

var exploreCommand = command{
	name: "explore", args: exploreArgs,
	summary: "show the board's map: what it found, and what goes on from what; or its findings, export or import its marks, or take a change back",
	run:     runExplore, positional: -2,
	flags: func(fs *flag.FlagSet, o *opts) {
		fs.StringVar(&o.at, "at", "", "the map at the post `ID`, with the posts up to it alone")
		fs.StringVar(&o.role, "role", "", "only the findings of types with this `role`: warn, keep, wait, or none")
		fs.BoolVar(&o.check, "check", false, "say what the import would do, and write nothing")
		fs.BoolVar(&o.again, "again", false, "add also what the board had and has no more")
		fs.IntVar(&o.limit, "n", post.DefaultLimit, "at most `N` changes")
	},
}

// exploreForms are the forms of explore, each with the flags that it takes,
// the number of its arguments, -1 for any number, and what runs it.
var exploreForms = map[string]struct {
	flags []string
	args  int
	run   func(c *ctx, args []string) error
}{
	"":         {[]string{"at"}, 0, (*ctx).exploreMap},
	"findings": {[]string{"at", "role"}, -1, (*ctx).exploreFindings},
	"export":   {nil, 0, (*ctx).exploreExport},
	"import":   {[]string{"check", "again"}, 1, (*ctx).exploreImport},
	"changes":  {[]string{"n"}, 0, (*ctx).exploreChanges},
	"undo":     {nil, 1, (*ctx).exploreUndo},
}

func runExplore(c *ctx, args []string) error {
	name := ""
	if len(args) > 0 {
		name, args = args[0], args[1:]
	}
	form, ok := exploreForms[name]
	if !ok || (form.args >= 0 && len(args) != form.args) {
		return usagef("usage: agora explore %s; see agora explore -h", exploreArgs)
	}
	for _, f := range []string{"at", "role", "check", "again", "n"} {
		if c.o.set[f] && !slices.Contains(form.flags, f) {
			return usagef("%s isn't for agora explore %s", dashes(f), name)
		}
	}
	return form.run(c, args)
}

// dashes is a flag as it is written.
func dashes(name string) string {
	if len(name) == 1 {
		return "-" + name
	}
	return "--" + name
}

// at returns the post that --at names, or 0.
func (c *ctx) at() (int64, error) {
	if !c.o.set["at"] {
		return 0, nil
	}
	return c.id(c.o.at)
}

func (c *ctx) exploreMap([]string) error {
	at, err := c.at()
	if err != nil {
		return err
	}
	cl, err := c.client(false)
	if err != nil {
		return err
	}
	m, err := cl.Map(c.ctx(), at)
	if err != nil {
		return err
	}
	if c.o.json {
		return c.printJSON(m)
	}
	c.printMap(m)
	return nil
}

func (c *ctx) exploreFindings(types []string) error {
	for _, t := range types {
		if err := post.CheckDefID("type", t); err != nil {
			return usageError{err.Error()}
		}
	}
	if c.o.set["role"] {
		if err := post.CheckRole(c.o.role); err != nil {
			return usageError{err.Error()}
		}
	}
	at, err := c.at()
	if err != nil {
		return err
	}
	cl, err := c.client(false)
	if err != nil {
		return err
	}
	fs, err := cl.Findings(c.ctx(), types, c.o.role, at)
	if err != nil {
		return err
	}
	if c.o.json {
		return c.printJSON(fs)
	}
	if len(fs) == 0 {
		c.printf("no findings\n")
	}
	for _, f := range fs {
		c.printf("%s\n", findingLine(f))
	}
	return nil
}

func (c *ctx) exploreExport([]string) error {
	cl, err := c.client(false)
	if err != nil {
		return err
	}
	d, err := cl.Export(c.ctx())
	if err != nil {
		return err
	}
	return c.printJSON(d)
}

func (c *ctx) exploreImport(args []string) error {
	data, err := c.readFile(args[0], "agora explore import needs a file, or - for standard input", maxDocument)
	if err != nil {
		return err
	}
	switch {
	case len(data) > maxDocument:
		return fmt.Errorf("%s is larger than 1 MiB", args[0])
	case !utf8.Valid(data):
		return fmt.Errorf("%s isn't valid UTF-8", args[0])
	}
	cl, err := c.client(true)
	if err != nil {
		return err
	}
	done, err := cl.Import(c.ctx(), data, c.o.check, c.o.again)
	if err != nil {
		return err
	}
	if c.o.json {
		return c.printJSON(done)
	}
	verb := "added"
	if c.o.check {
		verb = "would add"
	}
	if done.Change != nil {
		c.printf("%s %s, as change %d\n", verb, done.Added.Counts(), done.Change.ID)
	} else {
		c.printf("%s %s\n", verb, done.Added.Counts())
	}
	c.printThings("kept as the board has it, instead of", done.Kept)
	c.printThings("withheld, as the board had it and has it no more; --again adds it", done.Withheld)
	if done.Same > 0 {
		c.printf("the board has %s as the document does\n", plural(done.Same, "thing", "things"))
	}
	return nil
}

// printThings prints what a document has, each on a line, below a heading,
// unless it has nothing.
func (c *ctx) printThings(heading string, d post.Document) {
	if d.Empty() {
		return
	}
	c.printf("%s:\n", heading)
	for _, t := range d.Types {
		c.printf("  type %s\n", t.ID)
	}
	for _, s := range d.Stages {
		c.printf("  stage %s\n", s.ID)
	}
	for _, s := range d.Steps {
		c.printf("  step of #%d: %s\n", s.Post, s.Title)
	}
	for _, m := range d.Marks {
		c.printf("  mark of #%d: %s\n", m.Post, said(m.Mark, m.Title, ""))
	}
}

func (c *ctx) exploreChanges([]string) error {
	if c.o.limit < 1 {
		return usagef("-n must be at least 1")
	}
	cl, err := c.client(false)
	if err != nil {
		return err
	}
	made, err := cl.Changes(c.ctx(), c.o.limit)
	if err != nil {
		return err
	}
	if c.o.json {
		return c.printJSON(made)
	}
	if len(made) == 0 {
		c.printf("no changes that can be taken back\n")
	}
	for _, m := range made {
		c.printRow(strconv.FormatInt(m.Change.ID, 10), m.Counts(), m.Change, nil)
	}
	return nil
}

func (c *ctx) exploreUndo(args []string) error {
	id, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil || id < 1 {
		return usagef("invalid change %q: want the number of a change, as agora explore changes lists them", args[0])
	}
	cl, err := c.client(true)
	if err != nil {
		return err
	}
	u, err := cl.Undo(c.ctx(), id)
	if err != nil {
		return err
	}
	if c.o.json {
		return c.printJSON(u)
	}
	if u.Change == nil {
		c.printf("change %d has nothing left to take back\n", u.Undid.ID)
	} else {
		c.printf("took change %d back, as change %d: %s\n", u.Undid.ID, u.Change.ID, u.Ended.Counts())
	}
	c.printThings("kept, as a mark has them", u.Kept)
	return nil
}

// printMap prints the map as text.
func (c *ctx) printMap(m post.Map) {
	g := mapPrinter{c: c, m: m, steps: map[int64]post.MapStep{}, below: map[int64][]int64{}, names: map[string]string{}, found: map[int64][]post.Finding{}}
	for _, t := range m.Types {
		g.names[t.ID] = t.Name
	}
	for _, s := range m.Steps {
		g.steps[s.ID] = s
		if s.On != nil && !s.Way {
			g.below[*s.On] = append(g.below[*s.On], s.ID)
		}
	}
	for _, f := range m.Findings {
		if f.Step != nil {
			g.found[*f.Step] = append(g.found[*f.Step], f)
		}
	}
	g.print()
}

// mapPrinter prints a map.
type mapPrinter struct {
	c     *ctx
	m     post.Map
	steps map[int64]post.MapStep
	below map[int64][]int64
	// names are the types' names.
	names map[string]string
	found map[int64][]post.Finding
}

func (g mapPrinter) print() {
	c := g.c
	if g.m.At != nil {
		c.printf("the map at #%d\n\n", *g.m.At)
	}
	var warn []post.Finding
	roles := map[string]string{}
	for _, t := range g.m.Types {
		roles[t.ID] = t.Role
	}
	for _, f := range g.m.Findings {
		if roles[f.Type] == "warn" {
			warn = append(warn, f)
		}
	}
	g.findings("read before you start", warn)
	if g.m.Now != nil {
		c.printf("now: #%d %s\n\n", *g.m.Now, g.steps[*g.m.Now].Title)
	} else if len(g.m.Steps) > 0 {
		c.printf("now: nothing\n\n")
	}
	g.findings("waiting", g.m.Waiting)
	if len(g.m.Steps) == 0 {
		c.printf("no steps: agora step ID --title TITLE begins the map\n")
	}
	for _, s := range g.m.Stages {
		if s.Main {
			g.stage(s)
		}
	}
	var rest []string
	for _, u := range g.m.Unplaced {
		rest = append(rest, fmt.Sprintf("#%d %s", u.ID, u.Heading))
	}
	if len(g.m.Steps) > 0 {
		c.printBlock("not placed", rest)
	}
	var idle []string
	for _, k := range g.m.Idle {
		idle = append(idle, fmt.Sprintf("#%d %s", k.Post, said(k.Mark, k.Title, "")))
	}
	c.printBlock("marks without effect", idle)
}

// printBlock prints lines below a heading, unless there are none.
func (c *ctx) printBlock(heading string, lines []string) {
	if len(lines) == 0 {
		return
	}
	c.printf("%s:\n", heading)
	for _, l := range lines {
		c.printf("  %s\n", l)
	}
}

// findings prints findings below a heading, unless there are none.
func (g mapPrinter) findings(heading string, fs []post.Finding) {
	if len(fs) == 0 {
		return
	}
	g.c.printf("%s:\n", heading)
	for _, f := range fs {
		g.c.printf("  %s\n", findingLine(f))
	}
	g.c.printf("\n")
}

// stageName is what the map calls a stage.
func stageName(s post.MapStage) string {
	switch {
	case s.Name != "":
		return s.Name
	case s.ID != "":
		return s.ID
	}
	return "without a stage"
}

// stage prints a stage, then the stages that fork off it.
func (g mapPrinter) stage(s post.MapStage) {
	name := stageName(s)
	text := s.Text
	if s.Pending {
		text = "pending"
	}
	g.c.printf("%s\n", said(fmt.Sprintf("== %s (%s)", name, plural(s.Steps, "step", "steps")), "", text))
	if f := s.From; !s.Main {
		for _, p := range g.m.Stages {
			if p.ID == f.Stage {
				g.c.printf("  forks off %s at #%d %s\n", stageName(p), f.Step, g.steps[f.Step].Title)
			}
		}
	}
	for _, id := range s.Way {
		g.step(id, 1)
	}
	for _, id := range s.Beginnings {
		g.c.printf("  off the main line:\n")
		g.step(id, 2)
	}
	g.c.printf("\n")
	for _, f := range g.m.Stages {
		if !f.Main && f.From.Stage == s.ID {
			g.stage(f)
		}
	}
}

// step prints a step at depth, with what hangs on it.
func (g mapPrinter) step(id int64, depth int) {
	s := g.steps[id]
	pad := strings.Repeat("  ", depth)
	what := fmt.Sprintf("#%d %s", s.ID, s.Title)
	for _, t := range s.Types {
		what += " [" + g.name(t) + "]"
	}
	g.c.printf("%s%s\n", pad, what)
	if text := s.Text; s.Pending {
		g.c.printf("%s  (pending)\n", pad)
	} else if text != "" {
		g.c.printf("%s  %s\n", pad, text)
	}
	for _, w := range s.Words {
		g.c.printf("%s  - %s\n", pad, g.word(w))
	}
	for _, f := range g.found[id] {
		g.c.printf("%s  * %s\n", pad, findingLine(f))
	}
	for _, n := range g.below[id] {
		g.step(n, depth+1)
	}
}

func (g mapPrinter) name(t string) string {
	if n := g.names[t]; n != "" {
		return n
	}
	return t
}

// word is what the map says of a step.
func (g mapPrinter) word(w post.MapWord) string {
	s := w.Phrase()
	if w.Kind == post.WordAnew && len(w.Steps) > 0 {
		s += ", and informs"
	}
	for i, id := range w.Steps {
		if i > 0 {
			s += ","
		}
		s += fmt.Sprintf(" #%d %s", id, g.steps[id].Title)
	}
	if w.Post != nil {
		s += fmt.Sprintf(" at #%d", *w.Post)
	}
	return s
}

// findingLine is a finding as a list shows it.
func findingLine(f post.Finding) string {
	s := fmt.Sprintf("#%d %s", f.Post, said(f.Type, f.Name, f.Text))
	if f.Step != nil {
		s += fmt.Sprintf(" · step #%d", *f.Step)
	}
	return s
}
