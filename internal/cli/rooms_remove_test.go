package cli

import (
	"context"
	"strings"
	"testing"

	"github.com/zlcwwhq/agora/internal/post"
)

func TestRoomLeaveMember(t *testing.T) {
	poisonProcessEnv(t)
	e := newEnv(t)
	e.serve(t)
	ctx := context.Background()
	e.ok(t, "rooms", "create", "dev", "--as", "human/alice")
	for _, session := range []string{"95d3e5c1-1111", "95d3e5c1-2222"} {
		if _, err := e.roomClient(post.Identity{Harness: "claude-code", Session: session, Node: "laptop"}).Join(ctx, "dev", post.JoinRequest{}); err != nil {
			t.Fatal(err)
		}
	}
	// A member whose join runs.
	e.vars["CODEX_THREAD_ID"] = "019a2b3c-0000"
	j := e.join(t, "", false, "dev", "--name", "ops", "--deliver", "print")
	eventually(t, "joined", func() bool { return strings.Contains(j.err.String(), "joined room dev") })
	members := func() []string {
		var ms []post.Member
		e.json(t, &ms, "room", "who", "dev")
		var out []string
		for _, m := range ms {
			out = append(out, m.Harness+"/"+m.Name)
		}
		return out
	}

	// Only people may; a --member that isn't one is incorrect usage, and is
	// only for leave.
	e.mustFail(t, 1, "only people (human/...) remove a room's members", "room", "leave", "dev", "--member", "claude-code/95d3e5c1-1111")
	e.mustFail(t, 2, "invalid --member", "room", "leave", "dev", "--member", "ops", "--as", "human/alice")
	e.mustFail(t, 2, "invalid --member", "room", "leave", "dev", "--member", "", "--as", "human/alice")
	e.mustFail(t, 2, "--member isn't for agora room who", "room", "who", "dev", "--member", "codex/ops")
	e.mustFail(t, 1, "room dev has no member codex/nope", "room", "leave", "dev", "--member", "codex/nope", "--as", "human/alice")
	e.mustFail(t, 1, "agora rooms lists its rooms", "room", "leave", "nope", "--member", "codex/ops", "--as", "human/alice")
	// A start of several members names none of them.
	e.mustFail(t, 1, "claude-code/95d3e5c1 starts several members of room dev, claude-code/95d3e5c1-1111, claude-code/95d3e5c1-2222",
		"room", "leave", "dev", "--member", "claude-code/95d3e5c1", "--as", "human/alice")
	if got := members(); len(got) != 3 {
		t.Fatalf("members after refusals = %v", got)
	}

	// A person removes a member, whoever carries it: its join stops.
	if out := e.ok(t, "room", "leave", "dev", "--member", "codex/ops", "--as", "human/alice"); out != "removed codex/ops from room dev, with its cursor; it was carried by codex/019a2b3c@testbox\n" {
		t.Errorf("room leave --member = %q", out)
	}
	if code := j.exit(t); code != 1 || !strings.Contains(j.err.String(), "stopped delivering to codex/ops in room dev") || !strings.Contains(j.err.String(), "carries no member of room dev") {
		t.Errorf("join of the removed member exited %d: %s", code, j.err.String())
	}
	// A start of one member's session names it, as agora room who shows it.
	var m post.Member
	e.json(t, &m, "room", "leave", "dev", "--member", "claude-code/95d3e5c1-2", "--as", "human/alice")
	if m.Member != "claude-code/95d3e5c1" || m.Name != "95d3e5c1-2222" {
		t.Errorf("room leave --member a start = %+v", m)
	}
	if got := members(); len(got) != 1 || got[0] != "claude-code/95d3e5c1-1111" {
		t.Errorf("members after removing = %v", got)
	}
	// Its carrier is no member: what it says is its own, and @all reaches
	// the members that stay.
	var said post.Message
	e.json(t, &said, "room", "say", "dev", "-m", "@all still here?")
	if said.Author != "codex/019a2b3c@testbox" || said.Session != "019a2b3c-0000" {
		t.Errorf("the removed member's carrier says as %s", said.Author)
	}
	u, err := e.roomClient(post.Identity{Harness: "claude-code", Session: "95d3e5c1-1111", Node: "laptop"}).RoomUnread(ctx, "dev", post.RoomUnreadRequest{})
	if err != nil || len(u.Messages) != 1 || u.Messages[0].ID != said.ID {
		t.Errorf("unread of the member that stays = %+v, %v", u, err)
	}
	e.mustFail(t, 1, "carries no member of room dev", "room", "leave", "dev")
}
