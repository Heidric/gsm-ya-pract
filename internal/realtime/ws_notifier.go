package realtime

import (
	"context"
	"encoding/json"

	"GoldsteinSystemsMessenger/internal/model"
	"github.com/google/uuid"
)

type Notifier interface {
	SendMessageNew(ctx context.Context, recipients []uuid.UUID, m *model.Message)
}

type EventEnvelope struct {
	Type string         `json:"type"`
	Data *model.Message `json:"data,omitempty"`
}

type WSNotifier struct {
	Hub *Hub
}

func (n WSNotifier) SendMessageNew(_ context.Context, recipients []uuid.UUID, m *model.Message) {
	if n.Hub == nil || m == nil {
		return
	}
	ev := EventEnvelope{Type: "message.new", Data: m}

	ids := make([]string, 0, len(recipients))
	for _, r := range recipients {
		ids = append(ids, r.String())
	}
	b, _ := json.Marshal(ev)
	n.Hub.EmitRawToUsers(ids, b)
}
