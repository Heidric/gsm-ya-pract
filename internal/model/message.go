package model

import (
	"time"

	"github.com/google/uuid"
)

type Message struct {
	UUID        uuid.UUID  `db:"uuid"           json:"uuid"`
	ID          int64      `db:"id"             json:"id"`
	ChatID      uuid.UUID  `db:"direct_chat_id" json:"chatId"`
	SenderID    uuid.UUID  `db:"sender_id"      json:"senderId"`
	Text        string     `db:"text"           json:"text"`
	File        *string    `db:"file"           json:"file,omitempty"`
	FilePreview *string    `db:"file_preview"   json:"filePreview,omitempty"`
	FileType    *string    `db:"file_type"      json:"fileType,omitempty"`
	Read        bool       `db:"read"           json:"read"`
	ReadAt      *time.Time `db:"read_at"        json:"readAt,omitempty"`
	CreatedAt   time.Time  `db:"created_at"     json:"createdAt"`
}

type ListMessagesDTO struct {
	Validator

	LastMessage int `json:"lastMessage"`
}

func (dto *ListMessagesDTO) Validate() map[string]string {
	err := make(map[string]string)

	if dto.LastMessage < 0 {
		err["lastMessage"] = ErrInvalidField
	}

	return err
}

type ListMessagesResponse struct {
	Items       []*Message `json:"items"`
	UnreadCount int32      `json:"unreadCount"`
}
