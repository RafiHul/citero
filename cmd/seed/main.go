package main

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	"citero-api/internal/database"
	"citero-api/internal/seed"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required in environment or .env file")
	}

	appEnv := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	if appEnv == "" {
		appEnv = "development"
	}

	db, err := database.Connect(databaseURL, appEnv)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer func() {
		if err := database.Close(db); err != nil {
			log.Printf("failed to close database connection: %v", err)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	opts := seed.OptionsFromEnv()
	res, err := seed.Run(ctx, db, opts)
	if err != nil {
		log.Fatalf("seed failed: %v", err)
	}

	orgStatus := "already exists"
	if res.OrgCreated {
		orgStatus = "created"
	}
	userStatus := "already exists"
	if res.UserCreated {
		userStatus = "created"
	}

	log.Printf("Organization (%s): name=%q slug=%q id=%s", orgStatus, res.OrganizationName, res.OrganizationSlug, res.OrganizationID)
	log.Printf("Super Admin (%s): name=%q email=%q role=%q id=%s", userStatus, res.AdminName, res.AdminEmail, res.AdminRole, res.AdminUserID)
}
