package api

import (
	"net/http"
	"strings"
	"sync"

	"github.com/gorilla/websocket"
)

type WSMessage struct {
	StepName  string `json:"step_name"`
	EventType string `json:"event_type"`
	Payload   string `json:"payload,omitempty"`
}

type Hub struct {
	mu          sync.RWMutex
	subscribers map[string][]chan WSMessage
}

func NewHub() *Hub {
	return &Hub{
		subscribers: make(map[string][]chan WSMessage),
	}
}

func (h *Hub) Subscribe(projectID string) chan WSMessage {
	h.mu.Lock()
	defer h.mu.Unlock()

	ch := make(chan WSMessage, 100)
	h.subscribers[projectID] = append(h.subscribers[projectID], ch)
	return ch
}

func (h *Hub) Unsubscribe(projectID string, ch chan WSMessage) {
	h.mu.Lock()
	defer h.mu.Unlock()

	subscribers := h.subscribers[projectID]
	for i, sub := range subscribers {
		if sub != ch {
			continue
		}
		h.subscribers[projectID] = append(subscribers[:i], subscribers[i+1:]...)
		close(ch)
		break
	}
}

func (h *Hub) Broadcast(projectID string, msg WSMessage) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, ch := range h.subscribers[projectID] {
		select {
		case ch <- msg:
		default:
		}
	}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func (h *Hub) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/ws/v1/stream/")
	projectID := strings.Split(path, "/")[0]
	if projectID == "" {
		http.Error(w, "missing project_id", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	ch := h.Subscribe(projectID)
	defer h.Unsubscribe(projectID, ch)

	for msg := range ch {
		if err := conn.WriteJSON(msg); err != nil {
			break
		}
	}
}
