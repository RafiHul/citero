package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"strings"
	"time"

	"citero-api/migrations"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"
)

func main() {
	_ = godotenv.Load()

	if len(os.Args) < 2 {
		log.Fatalf("usage: go run ./cmd/migrate <up|up-by-one|down|down-to|redo|reset|status|version> [args...]")
	}

	command := os.Args[1]
	args := os.Args[2:]

	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required in environment or .env file")
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		log.Fatalf("failed to open database connection: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("failed to connect to PostgreSQL: %v", err)
	}

	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatalf("failed to configure goose dialect: %v", err)
	}

	runCtx, runCancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer runCancel()

	if err := goose.RunContext(runCtx, command, db, ".", args...); err != nil {
		log.Fatalf("goose %s failed: %v", command, err)
	}
}
