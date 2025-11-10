package postgres

import (
	"context"
	"database/sql"
	"strings"

	"GoldsteinSystemsMessenger/internal/model"
	"github.com/google/uuid"
	"github.com/huandu/go-sqlbuilder"
	"github.com/jackc/pgconn"
	"github.com/pkg/errors"
)

func (s *Storage) CreateOrGetDirectChat(ctx context.Context, u1, u2 uuid.UUID) (uuid.UUID, error) {
	as, bs := u1.String(), u2.String()
	if strings.Compare(as, bs) > 0 {
		u1, u2 = u2, u1
	}

	ib := sqlbuilder.NewInsertBuilder()
	ib.InsertInto("direct_chats").
		Cols("user1_id", "user2_id").
		Values(u1, u2).
		SQL("RETURNING id")
	insSQL, insArgs := ib.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var id uuid.UUID
	if err := s.db.GetConn().QueryRowxContext(ctx, insSQL, insArgs...).Scan(&id); err == nil {
		return id, nil
	} else {
		var pgErr *pgconn.PgError
		dup := errors.As(err, &pgErr) && pgErr.Code == "23505" || strings.Contains(err.Error(), "duplicate key")
		if !dup {
			return uuid.Nil, errors.Wrap(err, "create direct_chat")
		}

		sb := sqlbuilder.NewSelectBuilder()
		sb.Select("id").
			From("direct_chats").
			Where(
				sb.Equal("user1_id", u1),
				sb.Equal("user2_id", u2),
			).
			Limit(1)
		selSQL, selArgs := sb.BuildWithFlavor(sqlbuilder.PostgreSQL)

		if selErr := s.db.GetConn().QueryRowxContext(ctx, selSQL, selArgs...).Scan(&id); selErr != nil {
			return uuid.Nil, errors.Wrap(selErr, "select direct_chat after duplicate")
		}
		return id, nil
	}
}

func (s *Storage) ListDirectChats(ctx context.Context, me uuid.UUID, limit, offset int) ([]model.Chat, int32, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	csb := sqlbuilder.NewSelectBuilder()
	csb.Select("COUNT(*)").
		From("direct_chats").
		Where(csb.Or(csb.Equal("user1_id", me), csb.Equal("user2_id", me)))
	cSQL, cArgs := csb.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var total int32
	if err := s.db.GetConn().QueryRowxContext(ctx, cSQL, cArgs...).Scan(&total); err != nil {
		return nil, 0, errors.Wrap(err, "count direct_chats")
	}

	sb := sqlbuilder.NewSelectBuilder()
	sb.Select("id", "user1_id", "user2_id", "created_at").
		From("direct_chats").
		Where(sb.Or(sb.Equal("user1_id", me), sb.Equal("user2_id", me))).
		OrderBy("created_at DESC").
		Limit(limit).Offset(offset)
	sqlStr, args := sb.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var items []model.Chat
	if err := s.db.GetConn().SelectContext(ctx, &items, sqlStr, args...); err != nil {
		return nil, 0, errors.Wrap(err, "list direct_chats")
	}
	return items, total, nil
}

func (s *Storage) IsMemberOfDirectChat(ctx context.Context, chatID, me uuid.UUID) (bool, error) {
	sb := sqlbuilder.NewSelectBuilder()
	sb.Select("1").
		From("direct_chats").
		Where(
			sb.Equal("id", chatID),
			sb.Or(sb.Equal("user1_id", me), sb.Equal("user2_id", me)),
		).
		Limit(1)
	sqlStr, args := sb.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var one int
	if err := s.db.GetConn().QueryRowxContext(ctx, sqlStr, args...).Scan(&one); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, errors.Wrap(err, "is member")
	}
	return true, nil
}

func (s *Storage) GetDirectChatParticipants(ctx context.Context, chatID uuid.UUID) (uuid.UUID, uuid.UUID, error) {
	sb := sqlbuilder.NewSelectBuilder()
	sb.Select("user1_id", "user2_id").
		From("direct_chats").
		Where(sb.Equal("id", chatID)).
		Limit(1)
	sqlStr, args := sb.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var u1, u2 uuid.UUID
	if err := s.db.GetConn().QueryRowxContext(ctx, sqlStr, args...).Scan(&u1, &u2); err != nil {
		return uuid.Nil, uuid.Nil, errors.Wrap(err, "get participants")
	}
	return u1, u2, nil
}
