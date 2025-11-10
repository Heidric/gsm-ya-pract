package postgres

import (
	"context"
	"io"

	"GoldsteinSystemsMessenger/internal/logger"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog"
)

var log zerolog.Logger

type DBConn interface {
	GetConn() *sqlx.DB
}

type Storage struct {
	db DBConn
}

func New(ctx context.Context, db DBConn) *Storage {
	if logger.Log != nil {
		log = *logger.Log
		log = log.With().Str("name", "storage").Logger()
	} else {
		log = zerolog.New(io.Discard)
	}
	return &Storage{db: db}
}
