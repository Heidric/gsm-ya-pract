package server

import (
	"encoding/json"
	"net/http"
	"sync"

	libjwt "GoldsteinSystemsMessenger/internal/lib/jwt"
	"GoldsteinSystemsMessenger/internal/realtime"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type wsFrame struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type wsJoin struct {
	RoomID string `json:"roomId"`
}

type wsOffer struct {
	To     string `json:"to"`
	SDP    string `json:"sdp"`
	RoomID string `json:"roomId"`
}

type wsAnswer struct {
	To     string `json:"to"`
	SDP    string `json:"sdp"`
	RoomID string `json:"roomId"`
}

type wsICE struct {
	To        string `json:"to"`
	Candidate string `json:"candidate"`
	RoomID    string `json:"roomId"`
}

type wsEnd struct {
	To     string `json:"to"`
	RoomID string `json:"roomId"`
}

type wsDecline struct {
	To     string `json:"to"`
	RoomID string `json:"roomId"`
}

var wsRouterOnce sync.Once

func (s *Server) wsHandler(hub *realtime.Hub) http.HandlerFunc {
	wsRouterOnce.Do(func() {
		hub.SetOnMessage(func(userID string, raw []byte) {
			s.routeWS(hub, userID, raw)
		})
	})

	return func(w http.ResponseWriter, r *http.Request) {
		tok := r.URL.Query().Get("access")
		if tok == "" {
			http.Error(w, "missing token", http.StatusUnauthorized)
			return
		}
		claims, err := libjwt.Verify(tok)
		if err != nil || claims.Subject == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}

		hub.ServeClient(claims.Subject, conn)
	}
}

func (s *Server) routeWS(hub *realtime.Hub, fromUser string, raw []byte) {
	var fr wsFrame
	if err := json.Unmarshal(raw, &fr); err != nil {
		log.Printf("[ws] bad json: %v", err)
		return
	}
	if fr.Type == "" {
		return
	}

	switch fr.Type {

	case "voice.join":
		var p wsJoin
		if err := json.Unmarshal(fr.Data, &p); err != nil {
			log.Printf("[ws] join decode: %v", err)
			return
		}

	case "voice.offer":
		var p wsOffer
		if err := json.Unmarshal(fr.Data, &p); err != nil {
			log.Printf("[ws] offer decode: %v", err)
			return
		}
		hub.EmitEventToUser(p.To, realtime.Event{
			Type: "voice.offer",
			Data: map[string]interface{}{
				"from":   fromUser,
				"sdp":    p.SDP,
				"roomId": p.RoomID,
			},
		})

	case "voice.answer":
		var p wsAnswer
		if err := json.Unmarshal(fr.Data, &p); err != nil {
			log.Printf("[ws] answer decode: %v", err)
			return
		}
		hub.EmitEventToUser(p.To, realtime.Event{
			Type: "voice.answer",
			Data: map[string]interface{}{
				"from":   fromUser,
				"sdp":    p.SDP,
				"roomId": p.RoomID,
			},
		})

	case "voice.ice":
		var p wsICE
		if err := json.Unmarshal(fr.Data, &p); err != nil {
			log.Printf("[ws] ice decode: %v", err)
			return
		}
		hub.EmitEventToUser(p.To, realtime.Event{
			Type: "voice.ice",
			Data: map[string]interface{}{
				"from":      fromUser,
				"candidate": p.Candidate,
				"roomId":    p.RoomID,
			},
		})

	case "voice.end":
		var p wsEnd
		if err := json.Unmarshal(fr.Data, &p); err != nil {
			log.Printf("[ws] end decode: %v", err)
			return
		}
		hub.EmitEventToUser(p.To, realtime.Event{
			Type: "voice.end",
			Data: map[string]interface{}{
				"from":   fromUser,
				"roomId": p.RoomID,
			},
		})

	case "voice.decline":
		var p wsDecline
		if err := json.Unmarshal(fr.Data, &p); err != nil {
			log.Printf("[ws] decline decode: %v", err)
			return
		}
		hub.EmitEventToUser(p.To, realtime.Event{
			Type: "voice.decline",
			Data: map[string]interface{}{
				"from":   fromUser,
				"roomId": p.RoomID,
			},
		})

	default:
		// NOP
	}
}
