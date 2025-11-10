package realtime

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type Event struct {
	Type string      `json:"type"`
	Data interface{} `json:"data,omitempty"`
}

type client struct {
	conn   *websocket.Conn
	userID string
	send   chan Event
}

type Hub struct {
	mu         sync.RWMutex
	clients    map[string]map[*client]struct{}
	register   chan *client
	unregister chan *client
	onMessage  func(userID string, raw []byte)
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[string]map[*client]struct{}),
		register:   make(chan *client),
		unregister: make(chan *client),
	}
}

func (h *Hub) Run() {
	ping := time.NewTicker(25 * time.Second)
	defer ping.Stop()

	for {
		select {
		case c := <-h.register:
			h.mu.Lock()
			if h.clients[c.userID] == nil {
				h.clients[c.userID] = make(map[*client]struct{})
			}
			h.clients[c.userID][c] = struct{}{}
			h.mu.Unlock()

		case c := <-h.unregister:
			h.mu.Lock()
			if set := h.clients[c.userID]; set != nil {
				delete(set, c)
				if len(set) == 0 {
					delete(h.clients, c.userID)
				}
			}
			h.mu.Unlock()
			close(c.send)

		case <-ping.C:
			h.BroadcastAll(Event{Type: "ping"})
		}
	}
}

func (h *Hub) BroadcastAll(ev Event) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, set := range h.clients {
		for c := range set {
			select {
			case c.send <- ev:
			default:
			}
		}
	}
}

func (h *Hub) EmitEventToUsers(userIDs []string, ev Event) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, uid := range userIDs {
		if set, ok := h.clients[uid]; ok {
			for c := range set {
				select {
				case c.send <- ev:
				default:
				}
			}
		}
	}
}

func (h *Hub) EmitEventToUser(userID string, ev Event) {
	h.EmitEventToUsers([]string{userID}, ev)
}

func (h *Hub) EmitRawToUsers(userIDs []string, raw []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, uid := range userIDs {
		if set, ok := h.clients[uid]; ok {
			for c := range set {
				_ = c.conn.WriteMessage(websocket.TextMessage, raw)
			}
		}
	}
}

func (h *Hub) EmitToUsers(userIDs []string, payload interface{}) {
	b, _ := json.Marshal(payload)
	h.EmitRawToUsers(userIDs, b)
}

func (h *Hub) SetOnMessage(fn func(userID string, raw []byte)) {
	h.onMessage = fn
}

func (h *Hub) ServeClient(userID string, conn *websocket.Conn) {
	c := &client{conn: conn, userID: userID, send: make(chan Event, 64)}
	h.register <- c

	go func() {
		defer func() {
			h.unregister <- c
			_ = conn.Close()
		}()
		for ev := range c.send {
			_ = conn.WriteJSON(ev)
		}
	}()

	for {
		mt, raw, err := conn.ReadMessage()
		if err != nil {
			break
		}
		if (mt == websocket.TextMessage || mt == websocket.BinaryMessage) && h.onMessage != nil {
			h.onMessage(c.userID, raw)
		}
	}
}
