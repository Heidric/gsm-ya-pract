package users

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
	ErrUserNotFound    = errors.New("user not found")
	ErrCannotBeDeleted = errors.New("cannot be deleted")
)

type UsersStorage interface {
	ListUsers(ctx context.Context, name string) ([]*model.User, int32, error)
	GetUserByLogin(ctx context.Context, login string) (*model.User, error)
	GetUserByID(ctx context.Context, id string) (*model.User, error)
	UpdateUser(ctx context.Context, userID string, user *model.UpdateUserDTO) (*model.User, error)
	SetUserAvatar(ctx context.Context, userID string, avatar string) error
	DeleteAvatar(ctx context.Context, userID string) error
	DeleteUser(ctx context.Context, userID string) error
	SetUserPassword(ctx context.Context, userID string, password string) error
}

type Users struct {
	storage UsersStorage
}

func New(storage UsersStorage) *Users {
	log = *logger.Log
	log = log.With().Str("name", "users-service").Logger()

	return &Users{storage: storage}
}

func (u *Users) ListUsers(ctx context.Context, name string) (*model.ListUsersResponse, error) {
	users, count, err := u.storage.ListUsers(ctx, name)
	if err != nil {
		return nil, errors.Wrap(err, "get users")
	}

	var usersList []*model.User
	for _, u := range users {
		usersList = append(usersList, &model.User{
			ID:     u.ID,
			Login:  u.Login,
			Name:   u.Name,
			Avatar: u.Avatar,
		})
	}

	if len(usersList) == 0 {
		usersList = make([]*model.User, 0)
	}

	return &model.ListUsersResponse{
		Items: usersList,
		Count: count,
	}, nil
}

func (u *Users) GetUserByID(ctx context.Context, id string) (*model.User, error) {
	user, err := u.storage.GetUserByID(ctx, id)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrEntityNotFound):
			return nil, ErrUserNotFound
		default:
			return nil, errors.Wrap(err, "get user by id")
		}
	}

	var name string
	if user.Name != "" {
		name = user.Name
	} else {
		name = user.Login
	}

	return &model.User{
		ID:     user.ID,
		Name:   name,
		Avatar: user.Avatar,
	}, nil
}

func (u *Users) UpdateUser(ctx context.Context, userID string, data *model.UpdateUserDTO) (*model.UpdateUserResponse, error) {
	_, err := u.storage.GetUserByID(ctx, userID)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrEntityNotFound):
			return nil, ErrUserNotFound
		default:
			return nil, errors.Wrap(err, "get user by id")
		}
	}

	res, err := u.storage.UpdateUser(ctx, userID, data)
	if err != nil {
		return nil, errors.Wrap(err, "update user")
	}

	return &model.UpdateUserResponse{
		ID:   res.ID.String(),
		Name: res.Name,
	}, nil
}

func (u *Users) SetUserAvatar(ctx context.Context, userID string, avatar string) error {
	_, err := u.storage.GetUserByID(ctx, userID)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrEntityNotFound):
			return ErrUserNotFound
		default:
			return errors.Wrap(err, "get user by id")
		}
	}

	if err := u.storage.SetUserAvatar(ctx, userID, avatar); err != nil {
		return errors.Wrap(err, "set user avatar")
	}

	return nil
}

func (u *Users) DeleteUserAvatar(ctx context.Context, userID string) error {
	_, err := u.storage.GetUserByID(ctx, userID)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrEntityNotFound):
			return ErrUserNotFound
		default:
			return errors.Wrap(err, "get user by id")
		}
	}

	if err := u.storage.DeleteAvatar(ctx, userID); err != nil {
		return errors.Wrap(err, "delete user avatar")
	}

	return nil
}

func (u *Users) DeleteUser(ctx context.Context, userID string) error {
	_, err := u.storage.GetUserByID(ctx, userID)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrEntityNotFound):
			return ErrUserNotFound
		default:
			return errors.Wrap(err, "get user by id")
		}
	}

	if err := u.storage.DeleteUser(ctx, userID); err != nil {
		return errors.Wrap(err, "delete user")
	}

	return nil
}

func (u *Users) SetUserPassword(ctx context.Context, userID string, password string) error {
	_, err := u.storage.GetUserByID(ctx, userID)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrEntityNotFound):
			return ErrUserNotFound
		default:
			return errors.Wrap(err, "get user by id")
		}
	}

	if err := u.storage.SetUserPassword(ctx, userID, password); err != nil {
		return errors.Wrap(err, "set user password")
	}

	return nil
}
