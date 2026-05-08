package realtime_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/karlf/project-mcp-tracker/internal/realtime"
)

func newTestServer(t *testing.T) (*httptest.Server, *realtime.Hub, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	hub := realtime.NewHub()
	go hub.Run(ctx)
	time.Sleep(5 * time.Millisecond)
	srv := httptest.NewServer(realtime.NewWebSocketHandler(hub))
	t.Cleanup(srv.Close)
	return srv, hub, cancel
}

func wsURL(srv *httptest.Server, projectID uuid.UUID) string {
	return "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/v1/ws?project_id=" + projectID.String()
}

func TestWebSocketHandler_ReceivesEvent(t *testing.T) {
	srv, hub, cancel := newTestServer(t)
	defer cancel()

	pid := uuid.New()
	conn, _, err := websocket.DefaultDialer.Dial(wsURL(srv, pid), nil)
	require.NoError(t, err)
	defer conn.Close()

	// Give hub time to register the subscription.
	time.Sleep(20 * time.Millisecond)

	e := realtime.Event{Event: "tasks.insert", ID: uuid.New(), ProjectID: pid}
	hub.Broadcast(e)

	conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	_, msg, err := conn.ReadMessage()
	require.NoError(t, err)

	var got realtime.Event
	require.NoError(t, json.Unmarshal(msg, &got))
	assert.Equal(t, e, got)
}

func TestWebSocketHandler_InvalidProjectID(t *testing.T) {
	srv, _, cancel := newTestServer(t)
	defer cancel()

	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/v1/ws?project_id=not-a-uuid"
	_, resp, err := websocket.DefaultDialer.Dial(url, nil)
	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestWebSocketHandler_ClientDisconnect(t *testing.T) {
	srv, hub, cancel := newTestServer(t)
	defer cancel()

	pid := uuid.New()
	conn, _, err := websocket.DefaultDialer.Dial(wsURL(srv, pid), nil)
	require.NoError(t, err)

	time.Sleep(20 * time.Millisecond)
	conn.Close()
	time.Sleep(50 * time.Millisecond)

	// Broadcasting after disconnect must not panic or block.
	require.NotPanics(t, func() {
		hub.Broadcast(realtime.Event{Event: "tasks.update", ID: uuid.New(), ProjectID: pid})
		time.Sleep(20 * time.Millisecond)
	})
}
