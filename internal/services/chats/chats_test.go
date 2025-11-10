package chats

import (
	"context"
	"errors"
	"testing"
	"time"

	"GoldsteinSystemsMessenger/internal/model"
	"github.com/google/uuid"
)

type fakeStorage struct {
	createOrGetDirectChat     func(ctx context.Context, u1, u2 uuid.UUID) (uuid.UUID, error)
	listDirectChats           func(ctx context.Context, me uuid.UUID, limit, offset int) ([]model.Chat, int32, error)
	isMemberOfDirectChat      func(ctx context.Context, chatID, me uuid.UUID) (bool, error)
	addDirectMessage          func(ctx context.Context, chatID, senderID uuid.UUID, text string, file, preview, ftype *string) (*model.Message, error)
	listDirectMessages        func(ctx context.Context, chatID uuid.UUID, afterID *int64, limit int) ([]model.Message, int32, error)
	getLatestMessage          func(ctx context.Context, chatID uuid.UUID) (*model.Message, error)
	getDirectChatParticipants func(ctx context.Context, chatID uuid.UUID) (uuid.UUID, uuid.UUID, error)
	isMutualContacts          func(ctx context.Context, u1, u2 uuid.UUID) (bool, error)
}

func (f *fakeStorage) IsMutualContacts(ctx context.Context, u1, u2 uuid.UUID) (bool, error) {
	if f.isMutualContacts != nil {
		return f.isMutualContacts(ctx, u1, u2)
	}
	return false, errors.New("not implemented")
}

func (f *fakeStorage) CreateOrGetDirectChat(ctx context.Context, u1, u2 uuid.UUID) (uuid.UUID, error) {
	if f.createOrGetDirectChat != nil {
		return f.createOrGetDirectChat(ctx, u1, u2)
	}
	return uuid.Nil, errors.New("not implemented")
}
func (f *fakeStorage) ListDirectChats(ctx context.Context, me uuid.UUID, limit, offset int) ([]model.Chat, int32, error) {
	if f.listDirectChats != nil {
		return f.listDirectChats(ctx, me, limit, offset)
	}
	return nil, 0, errors.New("not implemented")
}
func (f *fakeStorage) IsMemberOfDirectChat(ctx context.Context, chatID, me uuid.UUID) (bool, error) {
	if f.isMemberOfDirectChat != nil {
		return f.isMemberOfDirectChat(ctx, chatID, me)
	}
	return false, errors.New("not implemented")
}
func (f *fakeStorage) AddDirectMessage(ctx context.Context, chatID, senderID uuid.UUID, text string, file, preview, ftype *string) (*model.Message, error) {
	if f.addDirectMessage != nil {
		return f.addDirectMessage(ctx, chatID, senderID, text, file, preview, ftype)
	}
	return nil, errors.New("not implemented")
}
func (f *fakeStorage) ListDirectMessages(ctx context.Context, chatID uuid.UUID, afterID *int64, limit int) ([]model.Message, int32, error) {
	if f.listDirectMessages != nil {
		return f.listDirectMessages(ctx, chatID, afterID, limit)
	}
	return nil, 0, errors.New("not implemented")
}
func (f *fakeStorage) GetLatestMessage(ctx context.Context, chatId uuid.UUID) (*model.Message, error) {
	if f.getLatestMessage != nil {
		return f.getLatestMessage(ctx, chatId)
	}
	return nil, errors.New("not implemented")
}

func (f *fakeStorage) GetDirectChatParticipants(ctx context.Context, chatID uuid.UUID) (uuid.UUID, uuid.UUID, error) {
	if f.getDirectChatParticipants != nil {
		return f.getDirectChatParticipants(ctx, chatID)
	}
	return uuid.Nil, uuid.Nil, errors.New("not implemented")
}

func TestCreateDirect_HappyPath(t *testing.T) {
	me, peer, want := uuid.New(), uuid.New(), uuid.New()
	svc := New(&fakeStorage{
		createOrGetDirectChat: func(_ context.Context, u1, u2 uuid.UUID) (uuid.UUID, error) {
			if u1 != me || u2 != peer {
				t.Fatalf("args mismatch: %v %v", u1, u2)
			}
			return want, nil
		},
	})
	got, err := svc.CreateDirect(context.Background(), me, peer)
	if err != nil {
		t.Fatalf("CreateDirect error: %v", err)
	}
	if got != want {
		t.Fatalf("id mismatch: got %v want %v", got, want)
	}
}

func TestCreateDirect_Validation(t *testing.T) {
	svc := New(&fakeStorage{})
	if _, err := svc.CreateDirect(context.Background(), uuid.Nil, uuid.New()); err == nil {
		t.Fatal("expected error for bad ids")
	}
	x := uuid.New()
	if _, err := svc.CreateDirect(context.Background(), x, x); err == nil {
		t.Fatal("expected error for self-direct")
	}
}

func TestListMyDirect_NormalizesPaging_AndWrapsResponse(t *testing.T) {
	me := uuid.New()
	expected := []model.Chat{{ID: uuid.New(), User1ID: me, User2ID: uuid.New(), CreatedAt: time.Now()}}
	total := int32(42)
	called := false

	svc := New(&fakeStorage{
		listDirectChats: func(_ context.Context, m uuid.UUID, limit, offset int) ([]model.Chat, int32, error) {
			called = true
			if m != me {
				t.Fatalf("me mismatch")
			}
			if limit != 50 || offset != 0 {
				t.Fatalf("expected limit=50 offset=0, got %d %d", limit, offset)
			}
			return expected, total, nil
		},
	})
	res, err := svc.ListMyDirect(context.Background(), me, -5, -10)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !called {
		t.Fatal("storage not called")
	}
	if len(res.Chats) != len(expected) || res.Total != total {
		t.Fatalf("wrapped response mismatch: %+v", res)
	}
}

func TestSendDirectMessage_HappyPath(t *testing.T) {
	me, chat := uuid.New(), uuid.New()
	now := time.Now()
	svc := New(&fakeStorage{
		isMemberOfDirectChat: func(_ context.Context, c, m uuid.UUID) (bool, error) {
			if c != chat || m != me {
				t.Fatalf("membership args mismatch")
			}
			return true, nil
		},
		addDirectMessage: func(_ context.Context, c, s uuid.UUID, text string, _, _, _ *string) (*model.Message, error) {
			if c != chat || s != me || text != "hello" {
				t.Fatalf("add args mismatch")
			}
			return &model.Message{UUID: uuid.New(), ID: 1, ChatID: c, SenderID: s, Text: text, CreatedAt: now}, nil
		},
	})
	dto := model.SendMessageDTO{Text: "hello"}
	msg, err := svc.SendDirectMessage(context.Background(), me, chat, dto)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if msg.ChatID != chat || msg.SenderID != me || msg.Text != "hello" {
		t.Fatalf("unexpected message: %+v", msg)
	}
}

func TestSendDirectMessage_Empty(t *testing.T) {
	me, chat := uuid.New(), uuid.New()
	svc := New(&fakeStorage{
		isMemberOfDirectChat: func(context.Context, uuid.UUID, uuid.UUID) (bool, error) { return true, nil },
	})
	dto := model.SendMessageDTO{}
	if _, err := svc.SendDirectMessage(context.Background(), me, chat, dto); err == nil {
		t.Fatal("expected empty message error")
	}
}

func TestSendDirectMessage_Forbidden(t *testing.T) {
	me, chat := uuid.New(), uuid.New()
	svc := New(&fakeStorage{
		isMemberOfDirectChat: func(context.Context, uuid.UUID, uuid.UUID) (bool, error) { return false, nil },
	})
	dto := model.SendMessageDTO{Text: "yo"}
	if _, err := svc.SendDirectMessage(context.Background(), me, chat, dto); err == nil {
		t.Fatal("expected forbidden error")
	}
}

func TestListDirectMessages_NormalizesLimit_AndWrapsResponse(t *testing.T) {
	me, chat := uuid.New(), uuid.New()
	items := []model.Message{{UUID: uuid.New(), ID: 10, ChatID: chat, SenderID: me, Text: "m1", CreatedAt: time.Now()}}
	total := int32(100)
	called := false

	svc := New(&fakeStorage{
		isMemberOfDirectChat: func(context.Context, uuid.UUID, uuid.UUID) (bool, error) { return true, nil },
		listDirectMessages: func(_ context.Context, c uuid.UUID, afterID *int64, limit int) ([]model.Message, int32, error) {
			called = true
			if c != chat {
				t.Fatalf("chat mismatch")
			}
			if afterID != nil {
				t.Fatalf("expected nil afterID")
			}
			if limit != 50 {
				t.Fatalf("expected limit=50, got %d", limit)
			}
			return items, total, nil
		},
	})
	res, err := svc.ListDirectMessages(context.Background(), me, chat, nil, -1)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !called {
		t.Fatal("storage not called")
	}
	if len(res.Messages) != len(items) || res.Total != total {
		t.Fatalf("wrapped response mismatch: %+v", res)
	}
}
