package realtime_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/karlf/project-mcp-tracker/internal/realtime"
)

func runHub(t *testing.T) (*realtime.Hub, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	hub := realtime.NewHub()
	go hub.Run(ctx)
	// Give the hub goroutine time to start its select loop.
	time.Sleep(5 * time.Millisecond)
	return hub, cancel
}

func TestHub_BroadcastToSingleSubscriber(t *testing.T) {
	hub, cancel := runHub(t)
	defer cancel()

	pid := uuid.New()
	ch := make(chan realtime.Event, 4)
	hub.Subscribe(pid, ch)
	time.Sleep(5 * time.Millisecond)

	e := realtime.Event{Event: "tasks.insert", ID: uuid.New(), ProjectID: pid}
	hub.Broadcast(e)

	select {
	case got := <-ch:
		assert.Equal(t, e, got)
	case <-time.After(200 * time.Millisecond):
		t.Fatal("timed out waiting for event")
	}
}

func TestHub_BroadcastFiltersByProject(t *testing.T) {
	hub, cancel := runHub(t)
	defer cancel()

	pid1, pid2 := uuid.New(), uuid.New()
	ch1 := make(chan realtime.Event, 4)
	ch2 := make(chan realtime.Event, 4)
	hub.Subscribe(pid1, ch1)
	hub.Subscribe(pid2, ch2)
	time.Sleep(5 * time.Millisecond)

	e := realtime.Event{Event: "tasks.update", ID: uuid.New(), ProjectID: pid1}
	hub.Broadcast(e)

	select {
	case got := <-ch1:
		assert.Equal(t, e, got)
	case <-time.After(200 * time.Millisecond):
		t.Fatal("timed out waiting for ch1 event")
	}

	select {
	case <-ch2:
		t.Fatal("ch2 should not have received event for pid1")
	case <-time.After(50 * time.Millisecond):
		// expected: no event
	}
}

func TestHub_BroadcastMultipleSubscribersSameProject(t *testing.T) {
	hub, cancel := runHub(t)
	defer cancel()

	pid := uuid.New()
	ch1 := make(chan realtime.Event, 4)
	ch2 := make(chan realtime.Event, 4)
	hub.Subscribe(pid, ch1)
	hub.Subscribe(pid, ch2)
	time.Sleep(5 * time.Millisecond)

	e := realtime.Event{Event: "epics.insert", ID: uuid.New(), ProjectID: pid}
	hub.Broadcast(e)

	for _, ch := range []chan realtime.Event{ch1, ch2} {
		select {
		case got := <-ch:
			assert.Equal(t, e, got)
		case <-time.After(200 * time.Millisecond):
			t.Fatal("timed out waiting for event")
		}
	}
}

func TestHub_Unsubscribe(t *testing.T) {
	hub, cancel := runHub(t)
	defer cancel()

	pid := uuid.New()
	ch := make(chan realtime.Event, 4)
	hub.Subscribe(pid, ch)
	time.Sleep(5 * time.Millisecond)
	hub.Unsubscribe(ch)
	time.Sleep(5 * time.Millisecond)

	hub.Broadcast(realtime.Event{Event: "tasks.update", ID: uuid.New(), ProjectID: pid})

	select {
	case <-ch:
		t.Fatal("unsubscribed channel should not receive events")
	case <-time.After(50 * time.Millisecond):
		// expected
	}
}

func TestHub_BroadcastNoSubscribers(t *testing.T) {
	hub, cancel := runHub(t)
	defer cancel()

	// Must not panic or block.
	require.NotPanics(t, func() {
		hub.Broadcast(realtime.Event{Event: "tasks.update", ID: uuid.New(), ProjectID: uuid.New()})
		time.Sleep(20 * time.Millisecond)
	})
}
