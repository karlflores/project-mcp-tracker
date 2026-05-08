package realtime

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type notifyPayload struct {
	Table     string `json:"table"`
	Action    string `json:"action"`
	ID        string `json:"id"`
	ProjectID string `json:"project_id"`
}

// Notifier listens on the Postgres "tracker_events" channel and forwards
// parsed notifications to the Hub.
type Notifier struct {
	connStr string
	hub     *Hub
}

func NewNotifier(connStr string, hub *Hub) *Notifier {
	return &Notifier{connStr: connStr, hub: hub}
}

// Run acquires a dedicated pgx connection (not from pool), issues LISTEN, and
// loops until ctx is cancelled. The dedicated connection is required because
// pgxpool connections cannot be held for the lifetime of a LISTEN session.
func (n *Notifier) Run(ctx context.Context) error {
	conn, err := pgx.Connect(ctx, n.connStr)
	if err != nil {
		return fmt.Errorf("realtime/notifier: connect: %w", err)
	}
	defer conn.Close(context.Background())

	if _, err := conn.Exec(ctx, "LISTEN tracker_events"); err != nil {
		return fmt.Errorf("realtime/notifier: LISTEN: %w", err)
	}

	slog.Info("realtime notifier listening", "channel", "tracker_events")

	for {
		notification, err := conn.WaitForNotification(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("realtime/notifier: WaitForNotification: %w", err)
		}

		var p notifyPayload
		if err := json.Unmarshal([]byte(notification.Payload), &p); err != nil {
			slog.Warn("realtime/notifier: bad payload", "payload", notification.Payload, "err", err)
			continue
		}

		id, err := uuid.Parse(p.ID)
		if err != nil {
			slog.Warn("realtime/notifier: bad id", "id", p.ID)
			continue
		}
		projectID, err := uuid.Parse(p.ProjectID)
		if err != nil {
			slog.Warn("realtime/notifier: bad project_id", "project_id", p.ProjectID)
			continue
		}

		n.hub.Broadcast(Event{
			Event:     p.Table + "." + p.Action,
			ID:        id,
			ProjectID: projectID,
		})
	}
}
