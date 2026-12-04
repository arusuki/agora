package server

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zlcwwhq/agora/internal/post"
)

// countingStore counts the times that the server reads a room's messages
// with Messages.
type countingStore struct {
	readingStore
	reads *atomic.Int64
}

func (c countingStore) Messages(ctx context.Context, room string, q post.LogQuery) ([]post.Message, error) {
	c.reads.Add(1)
	return c.readingStore.Messages(ctx, room, q)
}

func TestRoomMessagesHeldWithoutLooking(t *testing.T) {
	st := openRooms(t, nil)
	reads := &atomic.Int64{}
	s := serveStore(t, st, countingStore{readingStore: readingStore{Store: st, t: t}, reads: reads}, alice, 0)
	s.chat()
	// While nothing is said, a held request doesn't read the room again and
	// again.
	held := s.getAsync("/r/dev/messages?after=3")
	time.Sleep(1500 * time.Millisecond)
	select {
	case r := <-held:
		t.Fatalf("the request wasn't held: %d %q", r.status, r.body)
	default:
	}
	if n := reads.Load(); n > 2 {
		t.Errorf("a held request read the room's messages %d times in 1.5 s while nothing was said", n)
	}
	// What is said wakes it at once.
	said := time.Now()
	id := s.say(claude, "", "", "arrived")
	select {
	case r := <-held:
		if r.status != 200 || !strings.Contains(r.body, fmt.Sprintf(`<li id="%d" class="msg"`, id)) || strings.Count(r.body, "<li ") != 1 {
			t.Errorf("the held request answered %d %q", r.status, r.body)
		}
		if d := time.Since(said); d > time.Second {
			t.Errorf("the held request answered %v after the message", d)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the held request didn't answer when a message arrived")
	}
}
