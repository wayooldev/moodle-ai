package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/wayooldev/moodle-ai/apps/api/internal/campusapi"
	"github.com/wayooldev/moodle-ai/apps/api/internal/config"
	"github.com/wayooldev/moodle-ai/apps/api/internal/db"
)

func main() {
	if err := run(); err != nil {
		log.Printf("api: %v", err)
		os.Exit(1)
	}
}

func run() error {
	config.LoadDotEnv(".env", "apps/api/.env")
	env, err := config.LoadAPIEnv()
	if err != nil {
		return err
	}
	if env.SentryDSN != "" {
		_ = sentry.Init(sentry.ClientOptions{Dsn: env.SentryDSN})
		defer sentry.Flush(2 * time.Second)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	store, err := db.Connect(ctx, env.DatabaseURL)
	if err != nil {
		return err
	}
	defer store.Close()
	log.Printf("moodle-ai api listening on :%d", env.Port)
	return campusapi.Listen(env, store)
}
