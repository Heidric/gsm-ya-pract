package postgres

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type fakeConn struct{ db *sqlx.DB }

func (f *fakeConn) GetConn() *sqlx.DB { return f.db }

func newMockStorage(t *testing.T) (*Storage, sqlmock.Sqlmock, func()) {
	t.Helper()
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	db := sqlx.NewDb(raw, "postgres")
	st := &Storage{db: &fakeConn{db: db}}
	cleanup := func() { _ = db.Close() }
	return st, mock, cleanup
}

func canon(a, b uuid.UUID) (uuid.UUID, uuid.UUID) {
	if a.String() <= b.String() {
		return a, b
	}
	return b, a
}

func Test_CreateOrGetDirectChat_InsertPath(t *testing.T) {
	st, mock, done := newMockStorage(t)
	defer done()

	uuid1, uuid2 := uuid.New(), uuid.New()
	u1, u2 := canon(uuid1, uuid2)
	newID := uuid.New()

	mock.ExpectQuery(regexp.QuoteMeta(
		`INSERT INTO direct_chats (user1_id, user2_id) VALUES ($1, $2) RETURNING id`,
	)).WithArgs(u1, u2).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(newID))

	got, err := st.CreateOrGetDirectChat(context.Background(), u1, u2)
	if err != nil {
		t.Fatalf("CreateOrGetDirectChat: %v", err)
	}
	if got != newID {
		t.Fatalf("id mismatch: got %v want %v", got, newID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("mock: %v", err)
	}
}

func Test_CreateOrGetDirectChat_DuplicateKeyRace_SelectAfter(t *testing.T) {
	st, mock, done := newMockStorage(t)
	defer done()

	uuid1, uuid2 := uuid.New(), uuid.New()
	u1, u2 := canon(uuid1, uuid2)
	existing := uuid.New()

	mock.ExpectQuery(regexp.QuoteMeta(
		`INSERT INTO direct_chats (user1_id, user2_id) VALUES ($1, $2) RETURNING id`,
	)).WithArgs(u1, u2).
		WillReturnError(errors.New("duplicate key value violates unique constraint"))

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT id FROM direct_chats WHERE user1_id = $1 AND user2_id = $2 LIMIT $3`,
	)).WithArgs(u1, u2, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(existing))

	got, err := st.CreateOrGetDirectChat(context.Background(), u1, u2)
	if err != nil {
		t.Fatalf("CreateOrGetDirectChat: %v", err)
	}
	if got != existing {
		t.Fatalf("id mismatch: got %v want %v", got, existing)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("mock: %v", err)
	}
}

func Test_ListDirectChats_OK(t *testing.T) {
	st, mock, done := newMockStorage(t)
	defer done()

	me := uuid.New()
	limit, offset := 50, 0

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT COUNT(*) FROM direct_chats WHERE (user1_id = $1 OR user2_id = $2)`,
	)).WithArgs(me, me).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(2)))

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "user1_id", "user2_id", "created_at"}).
		AddRow(uuid.New(), me, uuid.New(), now).
		AddRow(uuid.New(), uuid.New(), me, now.Add(-time.Minute))

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT id, user1_id, user2_id, created_at FROM direct_chats WHERE (user1_id = $1 OR user2_id = $2) ORDER BY created_at DESC LIMIT $3 OFFSET $4`,
	)).WithArgs(me, me, limit, offset).
		WillReturnRows(rows)

	items, total, err := st.ListDirectChats(context.Background(), me, limit, offset)
	if err != nil {
		t.Fatalf("ListDirectChats: %v", err)
	}
	if total != 2 {
		t.Fatalf("total: got %d want %d", total, 2)
	}
	if len(items) != 2 {
		t.Fatalf("items len: got %d want %d", len(items), 2)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("mock: %v", err)
	}
}

func Test_IsMemberOfDirectChat_True(t *testing.T) {
	st, mock, done := newMockStorage(t)
	defer done()
	chat, me := uuid.New(), uuid.New()

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT 1 FROM direct_chats WHERE id = $1 AND (user1_id = $2 OR user2_id = $3) LIMIT $4`,
	)).WithArgs(chat, me, me, 1).
		WillReturnRows(sqlmock.NewRows([]string{"one"}).AddRow(1))

	ok, err := st.IsMemberOfDirectChat(context.Background(), chat, me)
	if err != nil {
		t.Fatalf("IsMemberOfDirectChat: %v", err)
	}
	if !ok {
		t.Fatalf("expected true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("mock: %v", err)
	}
}

func Test_IsMemberOfDirectChat_False(t *testing.T) {
	st, mock, done := newMockStorage(t)
	defer done()
	chat, me := uuid.New(), uuid.New()

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT 1 FROM direct_chats WHERE id = $1 AND (user1_id = $2 OR user2_id = $3) LIMIT $4`,
	)).WithArgs(chat, me, me, 1).
		WillReturnRows(sqlmock.NewRows([]string{"one"}))

	ok, err := st.IsMemberOfDirectChat(context.Background(), chat, me)
	if err != nil {
		t.Fatalf("IsMemberOfDirectChat: %v", err)
	}
	if ok {
		t.Fatalf("expected false")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("mock: %v", err)
	}
}

func Test_AddDirectMessage_TextOnly(t *testing.T) {
	st, mock, done := newMockStorage(t)
	defer done()

	chatID := uuid.New()
	senderID := uuid.New()
	now := time.Now()

	insertRe := regexp.QuoteMeta(
		`INSERT INTO messages (direct_chat_id, sender_id, text, file, file_preview, file_type) 
		 VALUES ($1, $2, $3, $4, $5, $6) 
		 RETURNING uuid, id, direct_chat_id, sender_id, text, file, file_preview, file_type, "read", read_at, created_at`,
	)

	rows := sqlmock.NewRows([]string{
		"uuid", "id", "direct_chat_id", "sender_id", "text",
		"file", "file_preview", "file_type", "read", "read_at", "created_at",
	}).AddRow(uuid.New(), int64(1), chatID, senderID, "ping",
		nil, nil, nil, false, nil, now)

	mock.ExpectQuery(insertRe).
		WithArgs(chatID, senderID, "ping", nil, nil, nil).
		WillReturnRows(rows)

	msg, err := st.AddDirectMessage(context.Background(), chatID, senderID, "ping", nil, nil, nil)
	if err != nil {
		t.Fatalf("AddDirectMessage error: %v", err)
	}
	if msg.ChatID != chatID || msg.SenderID != senderID || msg.Text != "ping" {
		t.Fatalf("message mismatch: %+v", msg)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("mock: %v", err)
	}
}

func Test_ListDirectMessages_NoAfter(t *testing.T) {
	st, mock, done := newMockStorage(t)
	defer done()

	chatID := uuid.New()
	limit := 50
	now := time.Now()

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT COUNT(*) FROM messages WHERE direct_chat_id = $1`,
	)).WithArgs(chatID).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(2)))

	selectRe := regexp.QuoteMeta(
		`SELECT uuid, id, direct_chat_id, sender_id, text, file, file_preview, file_type, "read", read_at, created_at 
		 FROM messages 
		 WHERE direct_chat_id = $1 
		 ORDER BY id ASC 
		 LIMIT $2`,
	)

	rows := sqlmock.NewRows([]string{
		"uuid", "id", "direct_chat_id", "sender_id", "text",
		"file", "file_preview", "file_type", "read", "read_at", "created_at",
	}).
		AddRow(uuid.New(), int64(10), chatID, uuid.New(), "m1", nil, nil, nil, false, nil, now).
		AddRow(uuid.New(), int64(11), chatID, uuid.New(), "m2", nil, nil, nil, false, nil, now.Add(time.Second))

	mock.ExpectQuery(selectRe).
		WithArgs(chatID, limit).
		WillReturnRows(rows)

	items, total, err := st.ListDirectMessages(context.Background(), chatID, nil, limit)
	if err != nil {
		t.Fatalf("ListDirectMessages error: %v", err)
	}
	if total != 2 || len(items) != 2 {
		t.Fatalf("mismatch total/items: total=%d len=%d", total, len(items))
	}
	if items[0].ID >= items[1].ID {
		t.Fatalf("not sorted ascending by id: %d >= %d", items[0].ID, items[1].ID)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("mock: %v", err)
	}
}

func Test_ListDirectMessages_WithAfter(t *testing.T) {
	st, mock, done := newMockStorage(t)
	defer done()

	chatID := uuid.New()
	after := int64(100)
	limit := 20
	now := time.Now()

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT COUNT(*) FROM messages WHERE direct_chat_id = $1`,
	)).WithArgs(chatID).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(5)))

	selectRe := regexp.QuoteMeta(
		`SELECT uuid, id, direct_chat_id, sender_id, text, file, file_preview, file_type, "read", read_at, created_at 
		 FROM messages 
		 WHERE direct_chat_id = $1 AND id > $2 
		 ORDER BY id ASC 
		 LIMIT $3`,
	)

	rows := sqlmock.NewRows([]string{
		"uuid", "id", "direct_chat_id", "sender_id", "text",
		"file", "file_preview", "file_type", "read", "read_at", "created_at",
	}).
		AddRow(uuid.New(), int64(101), chatID, uuid.New(), "m101", nil, nil, nil, false, nil, now).
		AddRow(uuid.New(), int64(102), chatID, uuid.New(), "m102", nil, nil, nil, false, nil, now.Add(time.Second))

	mock.ExpectQuery(selectRe).
		WithArgs(chatID, after, limit).
		WillReturnRows(rows)

	items, total, err := st.ListDirectMessages(context.Background(), chatID, &after, limit)
	if err != nil {
		t.Fatalf("ListDirectMessages error: %v", err)
	}
	if total != 5 || len(items) != 2 {
		t.Fatalf("mismatch total/items: total=%d len=%d", total, len(items))
	}
	for _, it := range items {
		if it.ID <= after {
			t.Fatalf("after filter violated: got id=%d after=%d", it.ID, after)
		}
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("mock: %v", err)
	}
}
