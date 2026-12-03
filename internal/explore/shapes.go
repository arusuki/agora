package explore

import (
	"cmp"
	"slices"

	"github.com/zlcwwhq/agora/internal/post"
)

// pending reports whether what came of a step, or of a stage, whose last post
// is last now, isn't known yet at the post that the map looks back to.
func (g *graph) pending(last int64) bool {
	return last > g.posts[len(g.posts)-1].ID
}

func (g *graph) mapStages() []post.MapStage {
	out := []post.MapStage{}
	for _, s := range g.stages {
		m := post.MapStage{ID: s.id, Pending: g.pending(g.lastOf[s.id]), Way: ids(s.way), Beginnings: []int64{}, Steps: len(s.steps), Main: s.main}
		if s.from != nil {
			m.From = &post.StageFrom{Stage: s.from.id, Step: s.at.id}
			if s.by != nil {
				m.From.Post = &s.by.post
			}
		}
		for _, d := range g.x.Stages {
			if d.ID == s.id {
				m.Name, m.Text = d.Name, d.Text
			}
		}
		if m.Pending {
			m.Text = ""
		}
		for _, n := range s.steps {
			if n.on == nil && !n.way {
				m.Beginnings = append(m.Beginnings, n.id)
			}
		}
		out = append(out, m)
	}
	return out
}

// ids returns the ids of steps, in the order that they have.
func ids(ns []*step) []int64 {
	out := make([]int64, 0, len(ns))
	for _, n := range ns {
		out = append(out, n.id)
	}
	return out
}

func (g *graph) mapSteps() []post.MapStep {
	out := []post.MapStep{}
	for _, n := range g.steps {
		m := post.MapStep{
			ID: n.id, Thread: n.thread, Title: n.title, Named: n.named, Pending: g.pending(g.last[n.id]), Stage: n.stage.id, Types: []string{},
			Status: n.status, Posts: n.posts, Way: n.way, Joins: []int64{}, Origins: []post.Origin{}, Words: n.words,
			Relations: append([]post.Relation{}, n.relations...),
		}
		if !m.Pending {
			m.Text = g.titles[n.id].Text
		}
		m.Refs = post.RefsIn(m.Text, n.id, g.has)
		for _, k := range g.marks[n.id] {
			if isType(k) {
				m.Types = append(m.Types, k.Word)
			}
		}
		if n.on != nil {
			m.On = &n.on.id
		}
		for _, o := range n.origins {
			m.Origins = append(m.Origins, post.Origin{Step: o.id, Post: o.post, Shown: o.shown})
			if o.shown == post.ShownJoin {
				m.Joins = append(m.Joins, o.id)
			}
		}
		out = append(out, m)
	}
	return out
}

// isType reports whether a mark of a step's first post says what the step
// is.
func isType(m post.Mark) bool { return m.Key == post.KeyCat && m.Title == "" }

// findings fills the map's findings, in their order.
func (g *graph) findings(m *post.Map) {
	pos, waits := map[string]int{}, map[string]bool{}
	for i, t := range g.x.Types {
		pos[t.ID], waits[t.ID] = i, t.Role == "wait"
	}
	m.Findings, m.Waiting = []post.Finding{}, []post.Finding{}
	for _, p := range g.posts {
		n := g.home[p.ID]
		for _, k := range g.marks[p.ID] {
			if k.Key != post.KeyCat || (n != nil && n.id == p.ID && isType(k)) {
				continue
			}
			f := post.Finding{Post: p.ID, Thread: p.Thread, Type: k.Word, Name: k.Title, Text: k.Text, Refs: post.RefsIn(k.Text, p.ID, g.has), Given: k.Given}
			if f.Name == "" {
				f.Name = p.Heading
			}
			if n != nil {
				f.Step, f.Stage = &n.id, &n.stage.id
			}
			m.Findings = append(m.Findings, f)
		}
	}
	slices.SortStableFunc(m.Findings, func(a, b post.Finding) int { return cmp.Compare(pos[a.Type], pos[b.Type]) })
	for _, f := range m.Findings {
		if waits[f.Type] {
			m.Waiting = append(m.Waiting, f)
		}
	}
}

// others fills what isn't in the map's steps: posts that aren't placed or
// are left out, and marks without effect.
func (g *graph) others(m *post.Map) {
	m.Unplaced, m.Skipped, m.Idle = []post.Unplaced{}, []post.Skipped{}, []post.Mark{}
	for _, p := range g.unplaced {
		m.Unplaced = append(m.Unplaced, post.Unplaced{ID: p.ID, Thread: p.Thread, Heading: p.Heading})
	}
	for _, p := range g.skipped {
		m.Skipped = append(m.Skipped, post.Skipped{
			Unplaced: post.Unplaced{ID: p.ID, Thread: p.Thread, Heading: p.Heading},
			Text:     g.first(p.ID, post.KeySkip).Text,
		})
	}
	for _, p := range g.posts {
		for _, k := range g.marks[p.ID] {
			if g.idle(k) {
				k.Refs = post.RefsIn(k.Text, k.Post, g.has)
				m.Idle = append(m.Idle, k)
			}
		}
	}
}

// idle reports whether the map doesn't show a mark.
func (g *graph) idle(m post.Mark) bool {
	n, to := g.home[m.Post], g.home[value(m)]
	begins := n != nil && n.id == m.Post
	switch m.Key {
	case post.KeyCat, post.KeySkip:
		return false
	case post.KeyStage, post.KeyStatus:
		return !begins
	case post.KeyPart:
		return n == nil || to == nil || (begins && g.kept[m.Post] != to)
	}
	placed := m.Key == post.KeySucceed && g.by[m.Post] == value(m)
	return n == nil || to == nil || (n == to && !placed)
}
