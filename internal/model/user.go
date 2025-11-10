package model

import (
	"database/sql"
	"strings"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID       uuid.UUID `db:"id" json:"id"`
	Login    string    `db:"login" json:"login"`
	Name     string    `db:"name" json:"name,omitempty"`
	Avatar   string    `db:"avatar" json:"avatar,omitempty"`
	Password string    `db:"password_hash" json:"-"`
}

type Session struct {
	SID         uuid.UUID      `db:"sid"`
	UserID      uuid.UUID      `db:"user_id"`
	RefreshHash []byte         `db:"refresh_hash"`
	UserAgent   string         `db:"user_agent"`
	IP          sql.NullString `db:"ip"`
	CreatedAt   time.Time      `db:"created_at"`
	LastSeenAt  time.Time      `db:"last_seen_at"`
	ExpiresAt   time.Time      `db:"expires_at"`
	RevokedAt   sql.NullTime   `db:"revoked_at"`
}

type ListUsersDTO struct {
	Validator

	Name string `json:"name"`
}

type UpdateUserDTO struct {
	Validator

	Name string `json:"name"`
}

type SetUserAvatarDTO struct {
	Validator

	Avatar string `json:"avatar"`
}

type SetUserPasswordDTO struct {
	Validator

	Password string `json:"password"`
}

func (dto *ListUsersDTO) Validate() map[string]string {
	err := make(map[string]string)

	if dto.Name != "" && (len(dto.Name) < 3 || len(dto.Name) > 100) {
		err["name"] = ErrInvalidField
	}

	return err
}

func (dto *UpdateUserDTO) Validate() map[string]string {
	err := make(map[string]string)
	if strings.TrimSpace(dto.Name) == "" {
		err["name"] = ErrEmptyField
	}

	return err
}

func (dto *SetUserAvatarDTO) Validate() map[string]string {
	err := make(map[string]string)
	if strings.TrimSpace(dto.Avatar) == "" {
		err["avatar"] = ErrEmptyField
	}
	if len(dto.Avatar) > 5*1024*1024 {
		err["avatar"] = ErrInvalidField
	}

	return err
}

func (dto *SetUserPasswordDTO) Validate() map[string]string {
	err := make(map[string]string)
	if strings.TrimSpace(dto.Password) == "" {
		err["password"] = ErrEmptyField
	}

	return err
}

type ListUsersResponse struct {
	Items []*User `json:"items"`
	Count int32   `json:"count"`
}

type UpdateUserResponse struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Avatar string `json:"avatar"`
}
