package postgres

import (
	"context"
	"database/sql"

	"GoldsteinSystemsMessenger/internal/model"
	"github.com/google/uuid"
	"github.com/huandu/go-sqlbuilder"
	"github.com/pkg/errors"
)

func (s *Storage) AddContact(ctx context.Context, me, peer uuid.UUID) error {
	ib := sqlbuilder.NewInsertBuilder()
	ib.InsertInto("contacts").
		Cols("user_id", "contact_id").
		Values(me, peer)
	sqlStr, args := ib.BuildWithFlavor(sqlbuilder.PostgreSQL)

	if _, err := s.db.GetConn().ExecContext(ctx, sqlStr, args...); err != nil {
		return nil
	}
	return nil
}

func (s *Storage) RemoveContact(ctx context.Context, me, peer uuid.UUID) error {
	deleteBuilder := sqlbuilder.NewDeleteBuilder()
	deleteBuilder.DeleteFrom("contacts").
		Where(deleteBuilder.Equal("user_id", me), deleteBuilder.Equal("contact_id", peer))
	sqlStr, args := deleteBuilder.BuildWithFlavor(sqlbuilder.PostgreSQL)
	_, err := s.db.GetConn().ExecContext(ctx, sqlStr, args...)
	return err
}

func (s *Storage) IsMutualContacts(ctx context.Context, a, b uuid.UUID) (bool, error) {
	sb := sqlbuilder.NewSelectBuilder()
	sb.Select("1").
		From("contacts c1").
		Join("contacts c2", "c2.user_id = c1.contact_id AND c2.contact_id = c1.user_id").
		Where(
			sb.Equal("c1.user_id", a),
			sb.Equal("c1.contact_id", b),
		).
		Limit(1)

	sqlStr, args := sb.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var one int
	if err := s.db.GetConn().QueryRowxContext(ctx, sqlStr, args...).Scan(&one); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, errors.Wrap(err, "is mutual contacts")
	}
	return true, nil
}

func (s *Storage) ListMutualContacts(ctx context.Context, me uuid.UUID, limit, offset int) ([]model.User, int32, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	cb := sqlbuilder.NewSelectBuilder()
	cb.Select("COUNT(*)").
		From("users u").
		Join("contacts c1", "c1.contact_id = u.id").
		Join("contacts c2", "c2.user_id = u.id AND c2.contact_id = c1.user_id").
		Where(
			cb.Equal("c1.user_id", me),
			cb.Equal("c2.contact_id", me),
		)

	cSQL, cArgs := cb.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var total int32
	if err := s.db.GetConn().QueryRowxContext(ctx, cSQL, cArgs...).Scan(&total); err != nil {
		return nil, 0, errors.Wrap(err, "count mutual contacts")
	}

	sb := sqlbuilder.NewSelectBuilder()
	sb.Select("u.id", "u.login", "u.name", "u.avatar").
		From("users u").
		Join("contacts c1", "c1.contact_id = u.id").
		Join("contacts c2", "c2.user_id = u.id AND c2.contact_id = c1.user_id").
		Where(
			sb.Equal("c1.user_id", me),
			sb.Equal("c2.contact_id", me),
		).
		OrderBy("u.created_at DESC").
		Limit(limit).Offset(offset)

	sqlStr, args := sb.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var items []model.User
	if err := s.db.GetConn().SelectContext(ctx, &items, sqlStr, args...); err != nil {
		return nil, 0, errors.Wrap(err, "list mutual contacts")
	}
	return items, total, nil
}

func (s *Storage) ListInboundContactRequests(ctx context.Context, me uuid.UUID, limit, offset int) ([]model.User, int32, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	cb := sqlbuilder.NewSelectBuilder()
	cb.Select("COUNT(*)").
		From("users u").
		Join("contacts c_in", "c_in.user_id = u.id").
		JoinWithOption("LEFT", "contacts c_out", "c_out.user_id = c_in.contact_id AND c_out.contact_id = c_in.user_id").
		Where(
			cb.Equal("c_in.contact_id", me),
			cb.IsNull("c_out.user_id"),
		)

	cSQL, cArgs := cb.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var total int32
	if err := s.db.GetConn().QueryRowxContext(ctx, cSQL, cArgs...).Scan(&total); err != nil {
		return nil, 0, errors.Wrap(err, "count inbound requests")
	}

	sb := sqlbuilder.NewSelectBuilder()
	sb.Select("u.id", "u.login", "u.name", "u.avatar").
		From("users u").
		Join("contacts c_in", "c_in.user_id = u.id").
		JoinWithOption("LEFT", "contacts c_out", "c_out.user_id = c_in.contact_id AND c_out.contact_id = c_in.user_id").
		Where(
			sb.Equal("c_in.contact_id", me),
			sb.IsNull("c_out.user_id"),
		).
		OrderBy("u.id DESC").
		Limit(limit).Offset(offset)

	sqlStr, args := sb.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var items []model.User
	if err := s.db.GetConn().SelectContext(ctx, &items, sqlStr, args...); err != nil {
		return nil, 0, errors.Wrap(err, "list inbound requests")
	}
	return items, total, nil
}

func (s *Storage) ListOutboundContactRequests(ctx context.Context, me uuid.UUID, limit, offset int) ([]model.User, int32, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	cb := sqlbuilder.NewSelectBuilder()
	cb.Select("COUNT(*)").
		From("users u").
		Join("contacts c_out", "c_out.contact_id = u.id").
		JoinWithOption("LEFT", "contacts c_in", "c_in.user_id = u.id AND c_in.contact_id = c_out.user_id").
		Where(
			cb.Equal("c_out.user_id", me),
			cb.IsNull("c_in.user_id"),
		)

	cSQL, cArgs := cb.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var total int32
	if err := s.db.GetConn().QueryRowxContext(ctx, cSQL, cArgs...).Scan(&total); err != nil {
		return nil, 0, errors.Wrap(err, "count outbound requests")
	}

	// Page
	sb := sqlbuilder.NewSelectBuilder()
	sb.Select("u.id", "u.login", "u.name", "u.avatar").
		From("users u").
		Join("contacts c_out", "c_out.contact_id = u.id").
		JoinWithOption("LEFT", "contacts c_in", "c_in.user_id = u.id AND c_in.contact_id = c_out.user_id").
		Where(
			sb.Equal("c_out.user_id", me),
			sb.IsNull("c_in.user_id"),
		).
		OrderBy("u.id DESC").
		Limit(limit).Offset(offset)

	sqlStr, args := sb.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var items []model.User
	if err := s.db.GetConn().SelectContext(ctx, &items, sqlStr, args...); err != nil {
		return nil, 0, errors.Wrap(err, "list outbound requests")
	}
	return items, total, nil
}
