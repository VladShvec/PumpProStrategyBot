package main

import (
	"context"
	"errors"
	"log"
	"os"

	"pumpstrategy/internal/platform/config"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/pgx"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx := contextBackground()

	pool, err := pgxpool.New(ctx, cfg.PostgresDSN())
	if err != nil {
		log.Fatalf("pgxpool: %v", err)
	}
	defer pool.Close()

	driver, err := pgx.WithInstance(pool, &pgx.Config{})
	if err != nil {
		log.Fatalf("migrate driver: %v", err)
	}

	// file:// путь внутри контейнера
	m, err := migrate.NewWithDatabaseInstance(
		"file://migrations",
		"postgres", driver,
	)
	if err != nil {
		log.Fatalf("migrate init: %v", err)
	}

	cmd := "up"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}

	switch cmd {
	case "up":
		err = m.Up()
		if err != nil && !errors.Is(err, migrate.ErrNoChange) {
			log.Fatalf("migrate up: %v", err)
		}
		log.Println("migrations: up OK")

	case "down":
		steps := 1
		err = m.Steps(-steps)
		if err != nil && !errors.Is(err, migrate.ErrNoChange) {
			log.Fatalf("migrate down: %v", err)
		}
		log.Println("migrations: down OK")

	default:
		log.Fatalf("unknown command: %s (use: up|down)", cmd)
	}
}

// чтобы не тянуть лишнее — минимально
func contextBackground() context.Context {
	return context.Background()
}
