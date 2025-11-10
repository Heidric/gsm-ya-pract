package messages

import (
	"context"

	"GoldsteinSystemsMessenger/internal/logger"
	"GoldsteinSystemsMessenger/internal/model"
	"GoldsteinSystemsMessenger/internal/storage"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

var log zerolog.Logger

var (
	ErrChatNotFound    = errors.New("chat not found")
	ErrMessageNotFound = errors.New("message not found")
)

type MessagesStorage interface {
	GetChatByID(ctx context.Context, chatID string) (*model.Chat, error)
	GetMessageByID(ctx context.Context, chatID string) (*model.Message, error)
	ListMessages(ctx context.Context, chatID string, lastMessage int) ([]*model.Message, int, error)
	SendMessage(ctx context.Context, chatID, text, file, fileType string) (string, error)
	MarkMessageAsRead(ctx context.Context, messageID string) error
}

type Messages struct {
	storage MessagesStorage
}

func NewMessages(storage MessagesStorage) *Messages {
	log = *logger.Log
	log = log.With().Str("name", "messages-service").Logger()

	return &Messages{storage: storage}
}

func (u *Messages) ListMessages(ctx context.Context, chatID string, lastMessage int) (*model.ListMessagesResponse, error) {
	_, err := u.storage.GetChatByID(ctx, chatID)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrEntityNotFound):
			return nil, ErrChatNotFound
		default:
			return nil, errors.Wrap(err, "get chat by id")
		}
	}

	messages, unreadCount, err := u.storage.ListMessages(ctx, chatID, lastMessage)
	if err != nil {
		return nil, errors.Wrap(err, "get messages")
	}

	var messagesList []*model.Message
	for _, m := range messages {
		messagesList = append(messagesList, &model.Message{
			UUID:        m.UUID,
			ID:          m.ID,
			SenderID:    m.SenderID,
			Text:        m.Text,
			File:        m.File,
			FilePreview: m.FilePreview,
			FileType:    m.FileType,
			Read:        m.Read,
			ReadAt:      m.ReadAt,
		})
	}

	if len(messagesList) == 0 {
		messagesList = make([]*model.Message, 0)
	}

	return &model.ListMessagesResponse{
		Items:       messagesList,
		UnreadCount: int32(unreadCount),
	}, nil
}

func (u *Messages) SendMessage(ctx context.Context, chatID string, text string, file string, fileType string) (*string, error) {
	_, err := u.storage.GetChatByID(ctx, chatID)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrEntityNotFound):
			return nil, ErrChatNotFound
		default:
			return nil, errors.Wrap(err, "get chat by id")
		}
	}

	id, err := u.storage.SendMessage(ctx, chatID, text, file, fileType)
	if err != nil {
		return nil, errors.Wrap(err, "send message")
	}

	return &id, nil
}

func (u *Messages) MarkMessageAsRead(ctx context.Context, messageID string) error {
	_, err := u.storage.GetMessageByID(ctx, messageID)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrEntityNotFound):
			return ErrMessageNotFound
		default:
			return errors.Wrap(err, "get message by id")
		}
	}

	if err := u.storage.MarkMessageAsRead(ctx, messageID); err != nil {
		return errors.Wrap(err, "mark message as read")
	}

	return nil
}
