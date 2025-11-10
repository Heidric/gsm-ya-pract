package postgres

import (
	"context"
	"database/sql"

	"GoldsteinSystemsMessenger/internal/model"
	"GoldsteinSystemsMessenger/internal/storage"
	"github.com/google/uuid"
	"github.com/huandu/go-sqlbuilder"
	"github.com/pkg/errors"
)

func (s *Storage) AddDirectMessage(
	ctx context.Context,
	chatID, senderID uuid.UUID,
	text string,
	file, preview, ftype *string,
) (*model.Message, error) {
	ib := sqlbuilder.NewInsertBuilder()
	ib.InsertInto("messages").
		Cols("direct_chat_id", "sender_id", "text", "file", "file_preview", "file_type").
		Values(chatID, senderID, text, file, preview, ftype).
		SQL(`RETURNING uuid, id, direct_chat_id, sender_id, text, file, file_preview, file_type, "read", read_at, created_at`)
	sqlStr, args := ib.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var m model.Message
	if err := s.db.GetConn().QueryRowxContext(ctx, sqlStr, args...).StructScan(&m); err != nil {
		return nil, errors.Wrap(err, "insert message")
	}
	return &m, nil
}

func (s *Storage) ListDirectMessages(
	ctx context.Context,
	chatID uuid.UUID,
	afterID *int64,
	limit int,
) ([]model.Message, int32, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	csb := sqlbuilder.NewSelectBuilder()
	csb.Select("COUNT(*)").From("messages").
		Where(csb.Equal("direct_chat_id", chatID))
	cSQL, cArgs := csb.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var total int32
	if err := s.db.GetConn().QueryRowxContext(ctx, cSQL, cArgs...).Scan(&total); err != nil {
		return nil, 0, errors.Wrap(err, "count messages")
	}

	sb := sqlbuilder.NewSelectBuilder()
	sb.Select(
		"uuid",
		"id",
		"direct_chat_id",
		"sender_id",
		"text",
		"file",
		"file_preview",
		"file_type",
		`"read"`,
		"read_at",
		"created_at",
	).From("messages").
		Where(sb.Equal("direct_chat_id", chatID))

	if afterID != nil && *afterID > 0 {
		sb.Where(sb.GreaterThan("id", *afterID))
	}

	sb.OrderBy("id ASC").Limit(limit)

	sqlStr, args := sb.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var items []model.Message
	if err := s.db.GetConn().SelectContext(ctx, &items, sqlStr, args...); err != nil {
		return nil, 0, errors.Wrap(err, "list messages")
	}
	return items, total, nil
}

func (s *Storage) GetLatestMessage(ctx context.Context, chatID uuid.UUID) (*model.Message, error) {
	sb := sqlbuilder.NewSelectBuilder()
	sb.Select(
		"uuid",
		"id",
		"direct_chat_id",
		"sender_id",
		"text",
		"file",
		"file_preview",
		"file_type",
		`"read"`,
		"read_at",
		"created_at",
	).From("messages").
		Where(sb.Equal("direct_chat_id", chatID))

	sb.OrderBy("id DESC")
	sb.SQL("LIMIT 1")

	query, args := sb.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var msg model.Message
	conn := s.db.GetConn()
	if err := conn.GetContext(ctx, &msg, query, args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, storage.ErrEntityNotFound
		}
		return nil, errors.Wrap(err, "get latest message")
	}

	return &msg, nil
}
