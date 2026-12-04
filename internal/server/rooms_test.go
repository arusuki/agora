package server

import (
	"context"
	"net"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zlcwwhq/agora/internal/client"
	"github.com/zlcwwhq/agora/internal/post"
	"github.com/zlcwwhq/agora/internal/store"
	"github.com/zlcwwhq/agora/internal/testdir"
)

var ops2 = post.Identity{Harness: "codex", Session: "019b4d5e-2222", Node: "desk"}

func TestAPIRooms(t *testing.T) {
	base, _ := start(t, post.Identity{})
	ctx := context.Background()
	al := client.New(base, "", alice)
	author := map[string]string{"Agora-Author": alice.Header()}

	// Creating, with a nonce, and listing.
	status, _, data := nameAPI(t, "POST", base+"/api/rooms", `{"id": "dev", "title": "Dev", "nonce": "n1"}`, author)
	if status != 201 || !strings.Contains(data, `"creator":"human/alice@laptop"`) || !strings.Contains(data, `"last_activity":""`) {
		t.Errorf("create: %d %s", status, data)
	}
	if status, _, data := nameAPI(t, "POST", base+"/api/rooms", `{"id": "dev", "title": "Dev", "nonce": "n1"}`, author); status != 200 {
		t.Errorf("create again: %d %s", status, data)
	}
	for _, c := range []struct {
		method, path, body string
		headers            map[string]string
		status             int
	}{
		{"POST", "/api/rooms", `{"id": "dev"}`, author, 409},
		{"POST", "/api/rooms", `{"id": "Dev"}`, author, 400},
		{"POST", "/api/rooms", `{"id": "x"}`, nil, 400},
		{"POST", "/api/rooms", `{"id": "x"}`, map[string]string{"Agora-Author": "all/x@laptop"}, 400},
		{"GET", "/api/rooms/dev/messages", "", map[string]string{"Agora-Author": "all/x@laptop"}, 400},
		{"GET", "/api/rooms/dev/messages", "", map[string]string{"Agora-Author": alice.Header(), "Agora-Model": "a b"}, 400},
		{"GET", "/api/rooms/Dev/messages", "", nil, 400},
		{"GET", "/api/rooms/nope/messages", "", nil, 404},
		{"GET", "/api/rooms/nope/members", "", nil, 404},
		{"GET", "/api/rooms/dev/messages?n=0", "", nil, 400},
		{"GET", "/api/rooms/dev/messages?after=-1", "", nil, 400},
		{"GET", "/api/rooms/dev/messages?after=x", "", nil, 400},
		{"GET", "/api/rooms/dev/messages?after=0&n=2", "", nil, 200},
		{"PUT", "/api/rooms/dev/member", "{}", author, 405},
		{"GET", "/api/rooms/dev/unread", "", author, 405},
		{"PATCH", "/api/rooms", "{}", author, 405},
		{"POST", "/api/rooms/dev/messages", `{"body": "x"}`, nil, 400},
		{"POST", "/api/rooms/dev/messages", `{"body": " "}`, author, 400},
		{"POST", "/api/rooms/dev/seen", `{"upto": 0}`, author, 404},
		{"POST", "/api/rooms/dev/unread", `{"wait": 601}`, author, 400},
		{"DELETE", "/api/rooms/dev/member", "", author, 404},
		{"POST", "/api/rooms/dev/member", `{"name": "bob"}`, author, 400},
		{"GET", "/api/rooms/dev/nothing", "", nil, 404},
	} {
		if status, _, data := nameAPI(t, c.method, base+c.path, c.body, c.headers); status != c.status {
			t.Errorf("%s %s %s: %d %s, want %d", c.method, c.path, c.body, status, data, c.status)
		}
	}
	rs, err := al.Rooms(ctx)
	if err != nil || len(rs) != 1 || rs[0].ID != "dev" || rs[0].Title != "Dev" {
		t.Errorf("Rooms = %+v, %v", rs, err)
	}
	if r, err := al.CreateRoom(ctx, post.NewRoom{ID: "b"}); err != nil || r.ID != "b" || r.Title != "b" {
		t.Errorf("CreateRoom = %+v, %v", r, err)
	}

	// Saying, as anyone, and the log.
	m, err := al.Say(ctx, "dev", post.NewMessage{Body: "@all hello"})
	if err != nil || m.ID != 1 || m.Author != "human/alice@laptop" || !slices.Equal(m.Mentions, []string{"all"}) {
		t.Errorf("Say = %+v, %v", m, err)
	}
	if status, _, data := nameAPI(t, "POST", base+"/api/rooms/dev/messages", `{"body": "once", "nonce": "k"}`, author); status != 201 {
		t.Errorf("say with a nonce: %d %s", status, data)
	}
	if status, _, data := nameAPI(t, "POST", base+"/api/rooms/dev/messages", `{"body": "once", "nonce": "k"}`, author); status != 200 || !strings.Contains(data, `"id":2`) {
		t.Errorf("say again: %d %s", status, data)
	}
	zero := int64(0)
	if ms, err := al.Messages(ctx, "dev", post.LogQuery{N: 1, After: &zero}); err != nil || len(ms) != 1 || ms[0].ID != 1 {
		t.Errorf("Messages after 0 = %+v, %v", ms, err)
	}
	if ms, err := al.Messages(ctx, "dev", post.LogQuery{}); err != nil || len(ms) != 2 || ms[1].ID != 2 {
		t.Errorf("Messages = %+v, %v", ms, err)
	}
	_, err = al.Messages(ctx, "nope", post.LogQuery{})
	if post.KindOf(err) != post.NotFound || !strings.Contains(err.Error(), "agora rooms") {
		t.Errorf("Messages of a room that doesn't exist = %v", err)
	}
}

func TestAPIRoomMembers(t *testing.T) {
	base, st := start(t, post.Identity{})
	ctx := context.Background()
	if _, _, err := st.CreateRoom(ctx, alice, post.NewRoom{ID: "dev"}); err != nil {
		t.Fatal(err)
	}
	a, b, al := client.New(base, "", codex), client.New(base, "", ops2), client.New(base, "", alice)
	headers := func(who post.Identity, carrier string) map[string]string {
		h := map[string]string{"Agora-Author": who.Header()}
		if carrier != "" {
			h["Agora-Carrier"] = carrier
		}
		return h
	}
	if status, _, data := nameAPI(t, "POST", base+"/api/rooms/dev/member", `{"name": "ops"}`, headers(codex, "")); status != 201 || !strings.Contains(data, `"member":"codex/ops"`) {
		t.Fatalf("join: %d %s", status, data)
	}
	if status, _, data := nameAPI(t, "POST", base+"/api/rooms/dev/member", `{"name": "ops"}`, headers(codex, "")); status != 200 {
		t.Errorf("join again: %d %s", status, data)
	}
	if status, _, data := nameAPI(t, "POST", base+"/api/rooms/dev/member", `{"name": "other"}`, headers(codex, "")); status != 400 {
		t.Errorf("join as another: %d %s", status, data)
	}
	if _, err := al.Join(ctx, "dev", post.JoinRequest{}); err != nil {
		t.Fatal(err)
	}

	// A request that names the member acts as it from its carrier's
	// session, and only reads from another.
	asOps := post.Identity{Harness: "codex", Session: "ops", Node: "gpu"}
	if status, _, data := nameAPI(t, "POST", base+"/api/rooms/dev/messages", `{"body": "x"}`, headers(asOps, "codex/"+ops2.Session)); status != 403 {
		t.Errorf("say as a member from another session: %d %s", status, data)
	}
	if status, _, data := nameAPI(t, "POST", base+"/api/rooms/dev/messages", `{"body": "@human hi"}`, headers(asOps, "codex/"+codex.Session)); status != 201 ||
		!strings.Contains(data, `"author":"codex/ops@gpu"`) || !strings.Contains(data, `"carrier":"codex/019a2b3c@gpu"`) {
		t.Errorf("say as the member from its carrier's session: %d %s", status, data)
	}
	if status, _, data := nameAPI(t, "GET", base+"/api/rooms/dev/members", "", headers(asOps, "")); status != 200 {
		t.Errorf("read as a member from another session: %d %s", status, data)
	}

	// Unread, seen.
	u, err := al.RoomUnread(ctx, "dev", post.RoomUnreadRequest{})
	if err != nil || u.Member != "human/alice" || len(u.Messages) != 1 || u.Upto != 1 {
		t.Fatalf("RoomUnread = %+v, %v", u, err)
	}
	if m, err := al.Seen(ctx, "dev", u.Upto); err != nil || m.Cursor != 1 {
		t.Errorf("Seen = %+v, %v", m, err)
	}
	for _, body := range []string{`{}`, `{"upto": -1}`, `{"upto": 2}`} {
		if status, _, data := nameAPI(t, "POST", base+"/api/rooms/dev/seen", body, headers(alice, "")); status != 400 {
			t.Errorf("seen %s: %d %s", body, status, data)
		}
	}

	// A takeover: the earlier carrier gets 409, naming who took it, and its
	// responses carry Agora-Displaced until it joins again.
	if _, err := b.Join(ctx, "dev", post.JoinRequest{Name: "ops"}); err != nil {
		t.Fatal(err)
	}
	status, h, data := nameAPI(t, "POST", base+"/api/rooms/dev/unread", `{}`, headers(codex, ""))
	if status != 409 || !strings.Contains(data, "codex/019b4d5e@desk") || h.Get("Agora-Displaced") != "codex/ops" {
		t.Errorf("unread of the earlier carrier: %d %v %s", status, h, data)
	}
	if status, h, _ := nameAPI(t, "GET", base+"/api/rooms/dev/messages", "", headers(codex, "")); status != 200 || h.Get("Agora-Displaced") != "codex/ops" {
		t.Errorf("log of the earlier carrier: %d %v", status, h)
	}
	if status, h, _ := nameAPI(t, "GET", base+"/api/rooms", "", headers(codex, "")); status != 200 || h.Get("Agora-Displaced") != "" {
		t.Errorf("the rooms, which are no room's: %d %v", status, h)
	}
	if _, err := a.Leave(ctx, "dev"); post.KindOf(err) != post.Conflict || a.Displaced != "codex/ops" {
		t.Errorf("Leave of the earlier carrier = %v, displaced %q", err, a.Displaced)
	}
	status, h, data = nameAPI(t, "POST", base+"/api/rooms/dev/member", `{"name": "ops"}`, headers(codex, ""))
	if status != 200 || h.Get("Agora-Displaced") != "" {
		t.Errorf("taking it back: %d %v %s", status, h, data)
	}
	if status, h, _ := nameAPI(t, "POST", base+"/api/rooms/dev/unread", `{}`, headers(codex, "")); status != 200 || h.Get("Agora-Displaced") != "" {
		t.Errorf("unread after taking it back: %d %v", status, h)
	}
	ms, err := al.Members(ctx, "dev")
	if err != nil || len(ms) != 2 || ms[0].Member != "codex/ops" || ms[0].Carrier != "codex/019a2b3c@gpu" || !ms[0].Present || ms[1].Member != "human/alice" {
		t.Errorf("Members = %+v, %v", ms, err)
	}
	if m, err := a.Leave(ctx, "dev"); err != nil || m.Member != "codex/ops" {
		t.Errorf("Leave = %+v, %v", m, err)
	}
	if _, err := a.Leave(ctx, "dev"); post.KindOf(err) != post.NotFound {
		t.Errorf("Leave again = %v", err)
	}
}

func TestAPIRoomWait(t *testing.T) {
	base, st := start(t, post.Identity{})
	ctx := context.Background()
	if _, _, err := st.CreateRoom(ctx, alice, post.NewRoom{ID: "dev"}); err != nil {
		t.Fatal(err)
	}
	cx, al := client.New(base, "", codex), client.New(base, "", alice)
	if _, err := cx.Join(ctx, "dev", post.JoinRequest{Name: "ops"}); err != nil {
		t.Fatal(err)
	}
	type result struct {
		u   post.RoomUnread
		err error
	}
	got := make(chan result, 1)
	go func() {
		u, err := cx.RoomUnread(ctx, "dev", post.RoomUnreadRequest{Wait: 30})
		got <- result{u, err}
	}()
	waiting := false
	for range 500 {
		if ms, err := al.Members(ctx, "dev"); err == nil && ms[0].Waiting {
			waiting = true
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !waiting {
		t.Fatal("the member never waited")
	}
	if _, err := al.Say(ctx, "dev", post.NewMessage{Body: "chatter"}); err != nil {
		t.Fatal(err)
	}
	if _, err := al.Say(ctx, "dev", post.NewMessage{Body: "@codex/ops look"}); err != nil {
		t.Fatal(err)
	}
	select {
	case r := <-got:
		if r.err != nil || len(r.u.Messages) != 1 || r.u.Messages[0].ID != 2 || len(r.u.Earlier) != 1 || r.u.Upto != 2 {
			t.Errorf("held = %+v, %v", r.u, r.err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the held request didn't answer")
	}
	// It marked nothing.
	if u, err := cx.RoomUnread(ctx, "dev", post.RoomUnreadRequest{}); err != nil || len(u.Messages) != 1 || u.Cursor != 0 {
		t.Errorf("unread after the held request = %+v, %v", u, err)
	}
}

func TestShutdownAnswersRoomWaits(t *testing.T) {
	st, err := store.Open(filepath.Join(testdir.New(t), "board.db"), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if _, _, err := st.CreateRoom(context.Background(), alice, post.NewRoom{ID: "dev"}); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Run(ctx, ln, Options{Store: st, Version: "test", Logf: t.Logf}) }()
	cl := client.New("http://"+ln.Addr().String(), "", codex)
	if _, err := cl.Join(context.Background(), "dev", post.JoinRequest{}); err != nil {
		t.Fatal(err)
	}
	got := make(chan post.RoomUnread, 1)
	go func() {
		u, err := cl.RoomUnread(context.Background(), "dev", post.RoomUnreadRequest{Wait: 600})
		if err != nil {
			t.Errorf("the request that waited = %v", err)
		}
		got <- u
	}()
	time.Sleep(200 * time.Millisecond)
	stopped := time.Now()
	cancel()
	select {
	case err := <-done:
		if err != nil || time.Since(stopped) > 3*time.Second {
			t.Errorf("Run = %v after %v", err, time.Since(stopped))
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the server kept running for a request that waits")
	}
	if u := <-got; len(u.Messages) != 0 {
		t.Errorf("the request that waited = %+v", u)
	}
}
