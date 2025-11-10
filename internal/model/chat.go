package model

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

type Chat struct {
	ID        uuid.UUID `db:"id"         json:"id"`
	User1ID   uuid.UUID `db:"user1_id"   json:"user1Id"`
	User2ID   uuid.UUID `db:"user2_id"   json:"user2Id"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
}

type CreateDirectDTO struct {
	PeerID string `json:"peerId"`
}

func (d CreateDirectDTO) Validate() map[string]string {
	errs := map[string]string{}

	if strings.TrimSpace(d.PeerID) == "" {
		errs["peerId"] = ErrEmptyField
	} else if _, err := uuid.Parse(d.PeerID); err != nil {
		errs["peerId"] = ErrInvalidField
	}

	return errs
}

type SendMessageDTO struct {
	Text        string  `json:"text"`
	File        *string `json:"file"`
	FilePreview *string `json:"filePreview"`
	FileType    *string `json:"fileType"`
}

func (d SendMessageDTO) Validate() map[string]string {
	errs := map[string]string{}

	if strings.TrimSpace(d.Text) == "" && d.File == nil {
		errs["text"] = ErrEmptyField
	}

	if len(d.Text) > 4096 {
		errs["text"] = ErrInvalidField
	}

	if d.File != nil && d.FileType != nil {
		switch *d.FileType {
		case "image/png", "image/jpeg", "image/webp", "audio/ogg", "audio/mpeg", "application/octet-stream":
			// ok
		default:
			errs["fileType"] = ErrInvalidField
		}
	}

	return errs
}

type ChatsListResponse struct {
	Chats []Chat `json:"chats"`
	Total int32  `json:"total"`
}

type ChatMessagesResponse struct {
	Messages []Message `json:"messages"`
	Total    int32     `json:"total"`
}
