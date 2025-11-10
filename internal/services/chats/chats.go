package chats

import (
	"context"
	"io"
	"time"

	"GoldsteinSystemsMessenger/internal/logger"
	"GoldsteinSystemsMessenger/internal/model"
	"GoldsteinSystemsMessenger/internal/realtime"
	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

var log zerolog.Logger

var (
	ErrBadIDs       = errors.New("bad ids")
	ErrSelfDirect   = errors.New("self-direct not allowed")
	ErrForbidden    = errors.New("forbidden")
	ErrEmptyMessage = errors.New("empty message")
	ErrChatNotFound = errors.New("chat not found")
)

type ChatsStorage interface {
	CreateOrGetDirectChat(ctx context.Context, u1, u2 uuid.UUID) (uuid.UUID, error)
	ListDirectChats(ctx context.Context, me uuid.UUID, limit, offset int) ([]model.Chat, int32, error)
	IsMemberOfDirectChat(ctx context.Context, chatID, me uuid.UUID) (bool, error)

	AddDirectMessage(ctx context.Context, chatID, senderID uuid.UUID, text string, file, preview, ftype *string) (*model.Message, error)
	ListDirectMessages(ctx context.Context, chatID uuid.UUID, afterID *int64, limit int) ([]model.Message, int32, error)
	GetLatestMessage(ctx context.Context, chatID uuid.UUID) (*model.Message, error)
	GetDirectChatParticipants(ctx context.Context, chatID uuid.UUID) (uuid.UUID, uuid.UUID, error)
	IsMutualContacts(ctx context.Context, u1, u2 uuid.UUID) (bool, error)
}

type Chats struct {
	storage  ChatsStorage
	notifier realtime.Notifier
}

func New(storage ChatsStorage) *Chats {
	var base zerolog.Logger
	if logger.Log != nil {
		base = logger.Log.With().Str("name", "chats-service").Logger()
	} else {
		base = zerolog.New(io.Discard).With().Str("name", "chats-service").Logger()
	}
	log = base
	return &Chats{storage: storage}
}

func (c *Chats) CreateDirect(ctx context.Context, me, peer uuid.UUID) (uuid.UUID, error) {
	if me == uuid.Nil || peer == uuid.Nil {
		return uuid.Nil, ErrBadIDs
	}
	if me == peer {
		return uuid.Nil, ErrSelfDirect
	}
	mutual, err := c.storage.IsMutualContacts(ctx, me, peer)
	if err != nil {
		return uuid.Nil, errors.Wrap(err, "check mutual contacts")
	}
	if !mutual {
		return uuid.Nil, ErrForbidden
	}
	id, err := c.storage.CreateOrGetDirectChat(ctx, me, peer)
	if err != nil {
		return uuid.Nil, errors.Wrap(err, "create direct")
	}
	return id, nil
}

func (c *Chats) ListMyDirect(ctx context.Context, me uuid.UUID, limit, offset int) (model.ChatsListResponse, error) {
	if me == uuid.Nil {
		return model.ChatsListResponse{
			Chats: make([]model.Chat, 0),
			Total: 0,
		}, ErrBadIDs
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	items, total, err := c.storage.ListDirectChats(ctx, me, limit, offset)
	if err != nil {
		return model.ChatsListResponse{
			Chats: make([]model.Chat, 0),
			Total: 0,
		}, errors.Wrap(err, "list direct")
	}
	return model.ChatsListResponse{
		Chats: items,
		Total: total,
	}, nil
}

func (c *Chats) SendDirectMessage(ctx context.Context, me, chatID uuid.UUID, dto model.SendMessageDTO) (*model.Message, error) {
	if me == uuid.Nil || chatID == uuid.Nil {
		return nil, ErrBadIDs
	}
	if dto.Text == "" && dto.File == nil {
		return nil, ErrEmptyMessage
	}

	ok, err := c.storage.IsMemberOfDirectChat(ctx, chatID, me)
	if err != nil {
		return nil, errors.Wrap(err, "membership check")
	}
	if !ok {
		return nil, ErrForbidden
	}

	u1, u2, err := c.storage.GetDirectChatParticipants(ctx, chatID)
	if err != nil {
		return nil, errors.Wrap(err, "participants")
	}
	peer := u1
	if peer == me {
		peer = u2
	}
	mutual, err := c.storage.IsMutualContacts(ctx, me, peer)
	if err != nil {
		return nil, errors.Wrap(err, "check mutual contacts")
	}
	if !mutual {
		return nil, ErrForbidden
	}

	msg, err := c.storage.AddDirectMessage(ctx, chatID, me, dto.Text, dto.File, dto.FilePreview, dto.FileType)
	if err != nil {
		return nil, errors.Wrap(err, "add message")
	}

	if c.notifier != nil {
		if u1, u2, err := c.storage.GetDirectChatParticipants(ctx, chatID); err == nil {
			c.notifier.SendMessageNew(ctx, []uuid.UUID{u1, u2}, msg)
		}
	}

	return msg, nil
}

func (c *Chats) ListDirectMessages(ctx context.Context, me, chatID uuid.UUID, afterID *int64, limit int) (model.ChatMessagesResponse, error) {
	if me == uuid.Nil || chatID == uuid.Nil {
		return model.ChatMessagesResponse{
			Messages: make([]model.Message, 0),
			Total:    0,
		}, ErrBadIDs
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	ok, err := c.storage.IsMemberOfDirectChat(ctx, chatID, me)
	if err != nil {
		return model.ChatMessagesResponse{
			Messages: make([]model.Message, 0),
			Total:    0,
		}, errors.Wrap(err, "membership check")
	}
	if !ok {
		return model.ChatMessagesResponse{
			Messages: make([]model.Message, 0),
			Total:    0,
		}, ErrForbidden
	}
	items, total, err := c.storage.ListDirectMessages(ctx, chatID, afterID, limit)
	if err != nil {
		return model.ChatMessagesResponse{
			Messages: make([]model.Message, 0),
			Total:    0,
		}, errors.Wrap(err, "list messages")
	}
	return model.ChatMessagesResponse{
		Messages: items,
		Total:    total,
	}, nil
}

func (c *Chats) GetLatestMessage(ctx context.Context, me, chatID uuid.UUID) (*model.Message, error) {
	if me == uuid.Nil || chatID == uuid.Nil {
		return nil, ErrBadIDs
	}
	ok, err := c.storage.IsMemberOfDirectChat(ctx, chatID, me)
	if err != nil {
		return nil, errors.Wrap(err, "membership check")
	}
	if !ok {
		return nil, ErrForbidden
	}
	msg, err := c.storage.GetLatestMessage(ctx, chatID)
	if err != nil {
		return nil, errors.Wrap(err, "get latest message")
	}
	return msg, nil
}

func (c *Chats) TouchChatActivity(_ context.Context, _ uuid.UUID, _ time.Time) { /* NOP for now */ }

func (c *Chats) SetNotifier(n realtime.Notifier) { c.notifier = n }

func (c *Chats) IsMemberOfDirectChat(ctx context.Context, chatID, me uuid.UUID) (bool, error) {
	return c.storage.IsMemberOfDirectChat(ctx, chatID, me)
}

func (c *Chats) GetDirectChatParticipants(ctx context.Context, chatID uuid.UUID) (uuid.UUID, uuid.UUID, error) {
	return c.storage.GetDirectChatParticipants(ctx, chatID)
}

func (c *Chats) IsMutualContacts(ctx context.Context, u1, u2 uuid.UUID) (bool, error) {
	return c.storage.IsMutualContacts(ctx, u1, u2)
}
