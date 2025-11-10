package config

import (
	"GoldsteinSystemsMessenger/pkg/log"
	"GoldsteinSystemsMessenger/pkg/pgx"
	"github.com/joho/godotenv"
	"github.com/vrischmann/envconfig"
)

type Config struct {
	Logger        *log.Config
	DB            *pgx.Config
	ServerAddress string
}

func NewConfig() (*Config, error) {
	c := &Config{
		Logger: &log.Config{},
		DB:     &pgx.Config{},
	}

	_ = godotenv.Load()

	if err := envconfig.Init(c); err != nil {
		return nil, err
	}

	c.DB.SetDefault()
	c.Logger.SetDefault()

	return c, nil
}
