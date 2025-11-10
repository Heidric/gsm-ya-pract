package postgres

import (
	"context"

	"github.com/jmoiron/sqlx"
)

type ConnProvider interface {
	GetConn() *sqlx.DB
}

func NewStorage(_ context.Context, db ConnProvider) *Storage {
	return &Storage{db: db}
}
