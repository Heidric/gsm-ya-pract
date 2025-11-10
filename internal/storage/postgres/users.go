package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"GoldsteinSystemsMessenger/internal/model"
	"GoldsteinSystemsMessenger/internal/storage"
	"github.com/huandu/go-sqlbuilder"
	"github.com/pkg/errors"
	"golang.org/x/crypto/bcrypt"
)

func (s *Storage) CreateUser(ctx context.Context, login, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 0)
	if err != nil {
		return errors.Wrap(err, "hash")
	}

	cb := sqlbuilder.NewInsertBuilder()

	cb.InsertInto(`"users"`).
		Cols("login", "email", "name", "avatar", "password_hash").
		Values(login, login+"@goldsteinSystems.net", "", "", string(hash)).
		SQL("RETURNING id")

	query, args := cb.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var userId string
	conn := s.db.GetConn()
	err = conn.GetContext(ctx, &userId, query, args...)
	if err != nil {
		return errors.Wrap(err, "create user")
	}

	return nil
}

func (s *Storage) GetUserByLogin(ctx context.Context, login string) (*model.User, error) {
	sb := sqlbuilder.NewSelectBuilder()
	sb.Select("id", "login", "name", "avatar", "password_hash").
		From(`"users"`).
		Where(sb.Equal("login", login))

	query, args := sb.BuildWithFlavor(sqlbuilder.PostgreSQL)
	var user model.User
	conn := s.db.GetConn()
	if err := conn.GetContext(ctx, &user, query, args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, storage.ErrEntityNotFound
		}
		return nil, errors.Wrap(err, "get user by login")
	}

	return &user, nil
}

func (s *Storage) GetUserByID(ctx context.Context, ID string) (*model.User, error) {
	sb := sqlbuilder.NewSelectBuilder()
	sb.Select("id", "login", "name", "avatar").
		From(`"users"`).
		Where(sb.Equal("id", ID))

	query, args := sb.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var user model.User
	conn := s.db.GetConn()
	if err := conn.GetContext(ctx, &user, query, args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, storage.ErrEntityNotFound
		}
		return nil, errors.Wrap(err, "get user by id")
	}

	return &user, nil
}

func (s *Storage) SetNewPassword(ctx context.Context, userID string, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return errors.Wrap(err, "hash")
	}

	ub := sqlbuilder.NewUpdateBuilder()
	ub.Update(`"users"`).
		Set(ub.Assign("password_hash", string(hash))).
		Where(ub.Equal("id", userID))

	query, args := ub.BuildWithFlavor(sqlbuilder.PostgreSQL)

	conn := s.db.GetConn()
	if _, err := conn.ExecContext(ctx, query, args...); err != nil {
		return errors.Wrap(err, "set new password")
	}
	return nil
}

func (s *Storage) ListUsers(ctx context.Context, name string) ([]*model.User, int32, error) {
	sb := sqlbuilder.NewSelectBuilder()
	sb.Select("id", "login", "name", "avatar").
		From(`"users"`)

	countSb := sqlbuilder.NewSelectBuilder()
	countSb.Select("count(*)").
		From(`"users"`)

	if name != "" {
		sb.Where(sb.ILike("name", fmt.Sprintf("%%%s%%", name)))
		countSb.Where(countSb.ILike("name", fmt.Sprintf("%%%s%%", name)))
	}

	query, args := sb.BuildWithFlavor(sqlbuilder.PostgreSQL)
	countQuery, countArgs := countSb.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var users []*model.User
	conn := s.db.GetConn()
	if err := conn.SelectContext(ctx, &users, query, args...); err != nil {
		return nil, 0, errors.Wrap(err, "list users")
	}

	var count int32
	if err := conn.GetContext(ctx, &count, countQuery, countArgs...); err != nil {
		return nil, 0, errors.Wrap(err, "count users")
	}

	return users, count, nil
}

func (s *Storage) UpdateUser(ctx context.Context, userID string, data *model.UpdateUserDTO) (*model.User, error) {
	ub := sqlbuilder.NewUpdateBuilder()
	ub.Update(`"users"`).
		Set(ub.Assign("name", data.Name)).
		Where(ub.Equal("id", userID)).
		SQL("RETURNING id, email, name, role")

	query, args := ub.BuildWithFlavor(sqlbuilder.PostgreSQL)

	var user model.User
	conn := s.db.GetConn()
	if err := conn.GetContext(ctx, &user, query, args...); err != nil {
		return nil, errors.Wrap(err, "update user")
	}
	return &user, nil
}

func (s *Storage) SetUserAvatar(ctx context.Context, userID string, avatar string) error {
	ub := sqlbuilder.NewUpdateBuilder()
	ub.Update(`"users"`).
		Set(ub.Assign("avatar", avatar)).
		Where(ub.Equal("id", userID))

	query, args := ub.BuildWithFlavor(sqlbuilder.PostgreSQL)

	conn := s.db.GetConn()
	if _, err := conn.ExecContext(ctx, query, args...); err != nil {
		return errors.Wrap(err, "set avatar")
	}
	return nil
}

func (s *Storage) DeleteAvatar(ctx context.Context, userID string) error {
	ub := sqlbuilder.NewUpdateBuilder()
	ub.Update(`"users"`).
		Set("avatar = null").
		Where(ub.Equal("id", userID))

	query, args := ub.BuildWithFlavor(sqlbuilder.PostgreSQL)

	conn := s.db.GetConn()
	if _, err := conn.ExecContext(ctx, query, args...); err != nil {
		return errors.Wrap(err, "delete avatar")
	}
	return nil
}

func (s *Storage) DeleteUser(ctx context.Context, userID string) error {
	db := sqlbuilder.NewDeleteBuilder()
	db.DeleteFrom(`"users"`).
		Where(db.Equal("id", userID))

	query, args := db.BuildWithFlavor(sqlbuilder.PostgreSQL)

	conn := s.db.GetConn()
	if _, err := conn.ExecContext(ctx, query, args...); err != nil {
		return errors.Wrap(err, "delete user")
	}
	return nil
}

func (s *Storage) SetUserPassword(ctx context.Context, userID string, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return errors.Wrap(err, "hash")
	}

	ub := sqlbuilder.NewUpdateBuilder()
	ub.Update(`"users"`).
		Set(ub.Assign("password_hash", string(hash))).
		Where(ub.Equal("id", userID))

	query, args := ub.BuildWithFlavor(sqlbuilder.PostgreSQL)

	conn := s.db.GetConn()
	if _, err := conn.ExecContext(ctx, query, args...); err != nil {
		return errors.Wrap(err, "set user password")
	}
	return nil
}
