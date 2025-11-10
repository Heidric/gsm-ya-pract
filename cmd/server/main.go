package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"GoldsteinSystemsMessenger/internal/config"
	"GoldsteinSystemsMessenger/internal/lib/jwt"
	"GoldsteinSystemsMessenger/internal/logger"
	"GoldsteinSystemsMessenger/internal/migrations"
	"GoldsteinSystemsMessenger/internal/server"
	"GoldsteinSystemsMessenger/internal/services/auth"
	"GoldsteinSystemsMessenger/internal/services/chats"
	"GoldsteinSystemsMessenger/internal/services/contacts"
	"GoldsteinSystemsMessenger/internal/services/users"
	"GoldsteinSystemsMessenger/internal/storage/postgres"
	"GoldsteinSystemsMessenger/pkg/pgx"
	"golang.org/x/sync/errgroup"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	runner, ctx := errgroup.WithContext(ctx)

	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatal(err, "Load config")
	}

	lg, err := logger.Initialize(cfg.Logger)
	if err != nil {
		log.Fatal(err, "Init logger")
	}
	ctx = lg.Zerolog().WithContext(ctx)

	jwtCfg, err := jwt.NewConfig()
	if err != nil {
		log.Fatal(err, "Init JWT config")
	}
	jwt.Initialize(jwtCfg)

	db, err := pgx.NewPostgres(ctx, cfg.DB)
	if err != nil {
		log.Fatal(err, "Init db")
	}
	if err := db.Start(ctx, runner); err != nil {
		log.Fatal(err, "Start db")
	}
	if err := migrations.Up(ctx, db.GetConn().DB); err != nil {
		logger.Log.Fatal().Err(err).Msg("db migrations failed")
	}
	if ver, err := migrations.Version(ctx, db.GetConn().DB); err == nil {
		logger.Log.Info().Int64("db_migration_version", ver).Msg("migrations applied")
	}

	storage := postgres.New(ctx, db)

	authServ := auth.New(storage)
	usersServ := users.New(storage)
	chatsServ := chats.New(storage)
	contactsServ := contacts.New(storage)

	srv := server.NewServer(cfg.ServerAddress, authServ, usersServ, chatsServ, contactsServ)
	if err := srv.Run(ctx, runner); err != nil {
		logger.Log.Fatal().Err(err).Msg("http server bootstrap failed")
	}

	runner.Go(func() error {
		<-ctx.Done()

		if err := db.Shutdown(ctx); err != nil {
			lg.Zerolog().Error().Err(err).Msg("Shutdown db")
			return err
		}
		return srv.Shutdown(ctx)
	})

	runner.Wait()
}
