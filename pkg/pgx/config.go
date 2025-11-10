package pgx

import (
	"time"
)

const (
	defaultDSN                = "postgres://db:db@localhost:15432/db"
	defaultOptions            = "connect_timeout=10&sslmode=disable"
	defaultQueueWorkerTimeout = 1 * time.Second
	defaultTimeout            = 10 * time.Second

	defaultMaxIdleConnections   = 10
	defaultMaxOpenedConnections = 30
	defaultMaxConnLifetime      = time.Second * 10
)

type Config struct {
	DSN                   string
	MaxConnectionLifetime time.Duration `envconfig:"optional"`
	MaxIdleConnections    int           `envconfig:"optional"`
	MaxOpenedConnections  int           `envconfig:"optional"`
	Options               string        `envconfig:"optional"`
	QueueWorkerTimeout    time.Duration `envconfig:"optional"`
	StartQueueWorker      bool          `envconfig:"optional"`
	StartWatcher          bool          `envconfig:"optional"`
	Timeout               time.Duration `envconfig:"optional"`
}

func (c *Config) SetDefault() *Config {
	cfgCopy := *c

	if cfgCopy.DSN == "" {
		cfgCopy.DSN = cfgCopy.ComposeDSN(defaultDSN)
	}

	if cfgCopy.MaxConnectionLifetime == 0 {
		cfgCopy.MaxConnectionLifetime = defaultMaxConnLifetime
	}

	if cfgCopy.MaxIdleConnections == 0 {
		cfgCopy.MaxIdleConnections = defaultMaxIdleConnections
	}

	if cfgCopy.MaxOpenedConnections == 0 {
		cfgCopy.MaxOpenedConnections = defaultMaxOpenedConnections
	}

	if cfgCopy.Options == "" {
		cfgCopy.Options = defaultOptions
	}

	if cfgCopy.QueueWorkerTimeout == 0 {
		cfgCopy.QueueWorkerTimeout = defaultQueueWorkerTimeout
	}

	if cfgCopy.Timeout == 0 {
		cfgCopy.Timeout = defaultTimeout
	}

	return &cfgCopy
}

func (c *Config) ComposeDSN(value string) string {
	dsn := value
	if c.Options != "" {
		dsn += "?" + c.Options
	}

	return dsn
}
