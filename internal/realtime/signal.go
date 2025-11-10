package realtime

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
)

type SignalDeps interface {
	IsMemberOfDirectChat(ctx context.Context, chatID, me uuid.UUID) (bool, error)
	GetDirectChatParticipants(ctx context.Context, chatID uuid.UUID) (uuid.UUID, uuid.UUID, error)
	IsMutualContacts(ctx context.Context, u1, u2 uuid.UUID) (bool, error)
}

type inbound struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type joinPayload struct {
	ChatID string `json:"chatId"`
}

type sdpPayload struct {
	ChatID string `json:"chatId"`
	SDP    string `json:"sdp"`
}

type icePayload struct {
	ChatID        string  `json:"chatId"`
	Candidate     string  `json:"candidate"`
	SdpMid        *string `json:"sdpMid,omitempty"`
	SdpMLineIndex *int    `json:"sdpMLineIndex,omitempty"`
}

func BindSignalHandlers(h *Hub, deps SignalDeps) {
	h.SetOnMessage(func(userID string, raw []byte) {
		var env inbound
		if err := json.Unmarshal(raw, &env); err != nil || env.Type == "" {
			return
		}

		switch env.Type {
		case "voice.join":
			var p joinPayload
			if json.Unmarshal(env.Data, &p) != nil {
				return
			}
			chatUUID, err := uuid.Parse(p.ChatID)
			if err != nil {
				return
			}
			meUUID, err := uuid.Parse(userID)
			if err != nil {
				return
			}
			ok, err := deps.IsMemberOfDirectChat(context.Background(), chatUUID, meUUID)
			if err != nil || !ok {
				return
			}
			u1, u2, err := deps.GetDirectChatParticipants(context.Background(), chatUUID)
			if err != nil {
				return
			}
			peer := pickPeer(meUUID, u1, u2)
			if peer == uuid.Nil {
				return
			}
			h.EmitToUsers([]string{peer.String()}, Event{
				Type: "voice.peer.joined",
				Data: json.RawMessage(raw),
			})

		case "voice.offer":
			var p sdpPayload
			if json.Unmarshal(env.Data, &p) != nil {
				return
			}
			relaySDP(h, deps, userID, "voice.offer", env.Data)

		case "voice.answer":
			var p sdpPayload
			if json.Unmarshal(env.Data, &p) != nil {
				return
			}
			relaySDP(h, deps, userID, "voice.answer", env.Data)

		case "voice.ice":
			var p icePayload
			if json.Unmarshal(env.Data, &p) != nil {
				return
			}
			relaySDP(h, deps, userID, "voice.ice", env.Data)
		}
	})
}

func relaySDP(h *Hub, deps SignalDeps, fromUserID, event string, raw json.RawMessage) {
	var probe struct {
		ChatID string `json:"chatId"`
	}
	if json.Unmarshal(raw, &probe) != nil {
		return
	}
	chatUUID, err := uuid.Parse(probe.ChatID)
	if err != nil {
		return
	}
	meUUID, err := uuid.Parse(fromUserID)
	if err != nil {
		return
	}
	ok, err := deps.IsMemberOfDirectChat(context.Background(), chatUUID, meUUID)
	if err != nil || !ok {
		return
	}
	u1, u2, err := deps.GetDirectChatParticipants(context.Background(), chatUUID)
	if err != nil {
		return
	}
	peer := pickPeer(meUUID, u1, u2)
	if peer == uuid.Nil {
		return
	}

	out := Event{Type: event, Data: raw}
	h.EmitToUsers([]string{peer.String()}, out)
}

func pickPeer(me, u1, u2 uuid.UUID) uuid.UUID {
	if me == u1 {
		return u2
	}
	if me == u2 {
		return u1
	}
	return uuid.Nil
}
