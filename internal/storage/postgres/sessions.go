package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"time"

	"GoldsteinSystemsMessenger/internal/model"
	"GoldsteinSystemsMessenger/internal/storage"
	"github.com/google/uuid"
	"github.com/huandu/go-sqlbuilder"
	"github.com/pkg/errors"
)

func sha256Bytes(b []byte) []byte {
	h := sha256.Sum256(b)
	return h[:]
}

func sha256Hex(s string) []byte {
	h := sha256.Sum256([]byte(s))
	out := make([]byte, hex.EncodedLen(len(h)))
	hex.Encode(out, h[:])
	return out
}

func (s *Storage) CreateSession(ctx context.Context, session *model.Session, refreshToken, ip string) error {
	cb := sqlbuilder.NewInsertBuilder()

	ipParam := sql.NullString{Valid: false}
	if ip != "" {
		ipParam = sql.NullString{String: ip, Valid: true}
	}

	cb.InsertInto("sessions")
	cb.Cols("sid", "user_id", "refresh_hash", "user_agent", "ip", "expires_at")
	cb.Values(
		session.SID,
		session.UserID,
		sha256Hex(refreshToken),
		session.UserAgent,
		ipParam,
		session.ExpiresAt,
	)

	query, args := cb.BuildWithFlavor(sqlbuilder.PostgreSQL)

	conn := s.db.GetConn()
	if _, err := conn.ExecContext(ctx, query, args...); err != nil {
		return errors.Wrap(err, "create session")
	}
	return nil
}

func (s *Storage) DeleteSessionsByUserID(ctx context.Context, userID string) error {
	db := sqlbuilder.NewDeleteBuilder()
	db.DeleteFrom("sessions").Where(db.Equal("user_id", userID))

	query, args := db.BuildWithFlavor(sqlbuilder.PostgreSQL)
	conn := s.db.GetConn()
	if _, err := conn.ExecContext(ctx, query, args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return errors.Wrap(err, "delete session by user id")
	}

	return nil
}

func (s *Storage) GetSessionById(ctx context.Context, SID string) (*model.Session, error) {
	sb := sqlbuilder.NewSelectBuilder()
	sb.Select("sid", "user_id", "refresh_hash", "user_agent", "ip", "last_seen_at", "expires_at").
		From("sessions").
		Where(sb.Equal("sid", SID))

	query, args := sb.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var session model.Session
	conn := s.db.GetConn()
	if err := conn.GetContext(ctx, &session, query, args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, storage.ErrEntityNotFound
		}
		return nil, errors.Wrap(err, "get session by sid")
	}

	return &session, nil
}

func (s *Storage) GetSessionByRToken(ctx context.Context, rToken string) (*model.Session, error) {
	sb := sqlbuilder.NewSelectBuilder()
	sb.Select("sid", "user_id", "refresh_hash", "user_agent", "ip", "last_seen_at", "expires_at").
		From("sessions").
		Where(sb.Equal("refresh_hash", sha256Hex(rToken)))

	query, args := sb.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var session model.Session
	conn := s.db.GetConn()
	if err := conn.GetContext(ctx, &session, query, args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, storage.ErrEntityNotFound
		}
		return nil, errors.Wrap(err, "get session by refresh token")
	}

	if session.ExpiresAt.Before(time.Now()) {
		db := sqlbuilder.NewDeleteBuilder()
		db.DeleteFrom("sessions").Where(db.Equal("refresh_token", rToken))

		query, args = db.BuildWithFlavor(sqlbuilder.PostgreSQL)
		if _, err := conn.ExecContext(ctx, query, args...); err != nil {
			return nil, errors.Wrap(err, "delete expired session")
		}

		return nil, storage.ErrEntityNotFound
	}

	return &session, nil
}

func (s *Storage) TouchSession(ctx context.Context, SID uuid.UUID) error {
	ub := sqlbuilder.NewUpdateBuilder()
	ub.Update("sessions")
	ub.Set(
		ub.Assign("last_seen_at", sqlbuilder.Raw("now()")),
	)
	ub.Where(
		ub.Equal("sid", SID),
		ub.IsNull("revoked_at"),
	)
	sqlStr, args := ub.BuildWithFlavor(sqlbuilder.PostgreSQL)

	_, err := s.db.GetConn().ExecContext(ctx, sqlStr, args...)
	return errors.Wrap(err, "touch session")
}

func (s *Storage) RotateRefreshToken(ctx context.Context, SID uuid.UUID, oldToken, newToken string) error {
	tx, err := s.db.GetConn().BeginTxx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return errors.Wrap(err, "begin tx")
	}
	defer func() { _ = tx.Rollback() }()

	sb := sqlbuilder.NewSelectBuilder()
	sb.Select("refresh_hash").
		From("sessions").
		Where(
			sb.Equal("sid", SID),
			sb.IsNull("revoked_at"),
		)
	selSQL, selArgs := sb.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var cur []byte
	if err := tx.QueryRowxContext(ctx, selSQL, selArgs...).Scan(&cur); err != nil {
		return errors.Wrap(err, "select refresh_hash")
	}

	if !bytes.Equal(cur, sha256Hex(oldToken)) {
		return errors.New("refresh mismatch")
	}

	ub := sqlbuilder.NewUpdateBuilder()
	ub.Update("sessions")
	ub.Set(ub.Assign("refresh_hash", sha256Hex(newToken)))
	ub.Where(ub.Equal("sid", SID))
	updSQL, updArgs := ub.BuildWithFlavor(sqlbuilder.PostgreSQL)

	if _, err := tx.ExecContext(ctx, updSQL, updArgs...); err != nil {
		return errors.Wrap(err, "update hash")
	}

	return errors.Wrap(tx.Commit(), "commit")
}
