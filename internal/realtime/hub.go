package realtime

import (
	"context"

	"github.com/google/uuid"
)

// Event is a minimal wire message sent to WebSocket clients.
type Event struct {
	Event     string    `json:"event"`
	ID        uuid.UUID `json:"id"`
	ProjectID uuid.UUID `json:"project_id"`
}

type subscription struct {
	projectID uuid.UUID
	ch        chan Event
}

// Hub maintains the set of active WebSocket connections and broadcasts events
// to subscribers filtered by project_id.
type Hub struct {
	register   chan subscription
	unregister chan chan Event
	broadcast  chan Event
}

func NewHub() *Hub {
	return &Hub{
		register:   make(chan subscription, 16),
		unregister: make(chan chan Event, 16),
		broadcast:  make(chan Event, 64),
	}
}

// Subscribe registers ch to receive events for projectID.
func (h *Hub) Subscribe(projectID uuid.UUID, ch chan Event) {
	h.register <- subscription{projectID: projectID, ch: ch}
}

// Unsubscribe removes ch from the hub.
func (h *Hub) Unsubscribe(ch chan Event) {
	h.unregister <- ch
}

// Broadcast sends an event to all subscribers for the event's project_id.
func (h *Hub) Broadcast(e Event) {
	h.broadcast <- e
}

// Run processes registrations, unregistrations, and broadcasts until ctx is cancelled.
func (h *Hub) Run(ctx context.Context) {
	clients := make(map[chan Event]uuid.UUID)
	for {
		select {
		case <-ctx.Done():
			return
		case sub := <-h.register:
			clients[sub.ch] = sub.projectID
		case ch := <-h.unregister:
			delete(clients, ch)
		case e := <-h.broadcast:
			for ch, pid := range clients {
				if pid == e.ProjectID {
					select {
					case ch <- e:
					default:
						// slow client — drop the message rather than block the hub
					}
				}
			}
		}
	}
}
