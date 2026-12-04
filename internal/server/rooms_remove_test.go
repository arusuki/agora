package server

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/zlcwwhq/agora/internal/client"
	"github.com/zlcwwhq/agora/internal/post"
)

// memberNames returns the members of room dev.
func memberNames(t *testing.T, s Store) []string {
	t.Helper()
	ms, err := s.Members(context.Background(), "dev")
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, m := range ms {
		out = append(out, m.Harness+"/"+m.Name)
	}
	return out
}

func TestAPIRemoveMember(t *testing.T) {
	base, st := start(t, post.Identity{})
	ctx := context.Background()
	if _, _, err := st.CreateRoom(ctx, alice, post.NewRoom{ID: "dev"}); err != nil {
		t.Fatal(err)
	}
	cx, cl, al := client.New(base, "", codex), client.New(base, "", claude), client.New(base, "", alice)
	if _, err := cx.Join(ctx, "dev", post.JoinRequest{Name: "ops"}); err != nil {
		t.Fatal(err)
	}
	if _, err := cl.Join(ctx, "dev", post.JoinRequest{}); err != nil {
		t.Fatal(err)
	}
	as := func(who post.Identity) map[string]string { return map[string]string{"Agora-Author": who.Header()} }
	for _, c := range []struct {
		method, path string
		headers      map[string]string
		status       int
	}{
		// Only people, whatever the member.
		{"DELETE", "/api/rooms/dev/members/codex/ops", as(codex), 403},
		{"DELETE", "/api/rooms/dev/members/codex/ops", as(claude), 403},
		{"DELETE", "/api/rooms/dev/members/codex/nope", as(claude), 403},
		{"DELETE", "/api/rooms/dev/members/codex/ops", nil, 400},
		{"DELETE", "/api/rooms/dev/members/codex/ops", map[string]string{"Agora-Author": "all/x@laptop"}, 400},
		{"DELETE", "/api/rooms/dev/members/codex/nope", as(alice), 404},
		{"DELETE", "/api/rooms/dev/members/codex/op", as(alice), 404},
		{"DELETE", "/api/rooms/nope/members/codex/ops", as(alice), 404},
		{"DELETE", "/api/rooms/dev/members/Codex/ops", as(alice), 400},
		{"DELETE", "/api/rooms/dev/members/codex/o%20p", as(alice), 400},
		{"DELETE", "/api/rooms/Dev/members/codex/ops", as(alice), 400},
		{"GET", "/api/rooms/dev/members/codex/ops", as(alice), 405},
		{"POST", "/api/rooms/dev/members/codex/ops", as(alice), 405},
	} {
		if status, h, data := nameAPI(t, c.method, base+c.path, "", c.headers); status != c.status || status == 405 && h.Get("Allow") != "DELETE" {
			t.Errorf("%s %s as %v: %d %v %s, want %d", c.method, c.path, c.headers, status, h, data, c.status)
		}
	}
	if got := memberNames(t, st); !slices.Equal(got, []string{"codex/ops", "claude-code/95d3e5c1-1111"}) {
		t.Fatalf("members after refusals = %v", got)
	}

	// A person removes any member, whoever carries it, a session's in full.
	m, err := al.RemoveMember(ctx, "dev", post.MemberKey{Harness: "codex", Name: "ops"})
	if err != nil || m.Member != "codex/ops" || m.Carrier != "codex/019a2b3c@gpu" {
		t.Errorf("RemoveMember = %+v, %v", m, err)
	}
	if m, err := al.RemoveMember(ctx, "dev", post.MemberKey{Harness: "claude-code", Name: claude.Session}); err != nil || m.Name != claude.Session {
		t.Errorf("RemoveMember of a session's member = %+v, %v", m, err)
	}
	if got := memberNames(t, st); len(got) != 0 {
		t.Errorf("members after removing = %v", got)
	}
	// Its carrier carries none: 404, without Agora-Displaced.
	status, h, data := nameAPI(t, "POST", base+"/api/rooms/dev/unread", `{}`, as(codex))
	if status != 404 || h.Get("Agora-Displaced") != "" || !strings.Contains(data, "carries no member of room dev") {
		t.Errorf("unread of a removed member's carrier: %d %v %s", status, h, data)
	}
	if _, err := al.RemoveMember(ctx, "dev", post.MemberKey{Harness: "codex", Name: "ops"}); post.KindOf(err) != post.NotFound {
		t.Errorf("RemoveMember again = %v", err)
	}
}

func TestRemoveMemberForm(t *testing.T) {
	s := serveRooms(t, alice, 0)
	s.chat()
	s.join(claude, "")
	r := s.get("/r/dev")
	expect(t, scriptless(r), 200, `<form class="remove-member" action="/r/dev/members/remove" method="post">`,
		`<input type="hidden" name="member" value="codex/ops">`,
		// A session's member in full, though the list shortens it.
		`<input type="hidden" name="member" value="claude-code/95d3e5c1-1111">`, `<span class="sub">/95d3e5c1</span>`)
	if n := strings.Count(r.body, `class="remove-member"`); n != 2 {
		t.Errorf("%d forms remove members", n)
	}

	// From another origin, or none, it removes nothing.
	for _, origin := range []string{"http://evil.example", ""} {
		expect(t, s.send(http.MethodPost, "/r/dev/members/remove", origin, url.Values{"member": {"codex/ops"}}), 403)
	}
	for member, status := range map[string]int{"codex/nope": 404, "codex/op": 404, "Codex/ops": 400, "codex": 400, "": 400} {
		expect(t, s.post("/r/dev/members/remove", url.Values{"member": {member}}), status, `href="/rooms">See every room</a>`)
	}
	expect(t, s.post("/r/nope/members/remove", url.Values{"member": {"codex/ops"}}), 404)
	expect(t, s.post("/r/Dev/members/remove", url.Values{"member": {"codex/ops"}}), 400)
	if r := s.get("/r/dev/members/remove"); r.status != 405 || r.header.Get("Allow") != "POST" {
		t.Errorf("GET = %d, Allow %q", r.status, r.header.Get("Allow"))
	}
	if got := memberNames(t, s.store); !slices.Equal(got, []string{"codex/ops", "claude-code/95d3e5c1-1111"}) {
		t.Fatalf("members after refusals = %v", got)
	}

	// As the person, it removes the member and leads back to the room.
	location(t, s.post("/r/dev/members/remove", url.Values{"member": {"codex/ops"}}), 303, "/r/dev")
	if got := memberNames(t, s.store); !slices.Equal(got, []string{"claude-code/95d3e5c1-1111"}) {
		t.Errorf("members after removing = %v", got)
	}
	expect(t, scriptless(s.get("/r/dev")), 200, "1 member, ", `value="claude-code/95d3e5c1-1111"`)
	lacks(t, s.get("/r/dev"), `value="codex/ops"`)

	// Without a person, the page only reads: no forms, and 405.
	s = serveRooms(t, post.Identity{}, 0)
	s.chat()
	lacks(t, s.get("/r/dev"), "remove-member", `name="member"`)
	for _, method := range []string{http.MethodPost, http.MethodGet} {
		expect(t, s.send(method, "/r/dev/members/remove", s.base, url.Values{"member": {"codex/ops"}}), 405)
	}
	if got := memberNames(t, s.store); !slices.Equal(got, []string{"codex/ops"}) {
		t.Errorf("members after a read-only page's POST = %v", got)
	}
}
