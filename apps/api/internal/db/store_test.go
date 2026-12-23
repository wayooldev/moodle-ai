package db

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestStoreSkipWithoutDatabase(t *testing.T) {
	url := os.Getenv("DATABASE_URL_TEST")
	if url == "" {
		t.Skip("DATABASE_URL_TEST absent — store integration skipped")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	store, err := Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	clerkID := "user_test_moodle_ai"
	id, err := store.EnsureUser(ctx, clerkID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if id == "" {
		t.Fatal("expected user id")
	}
	got, err := store.UserIDByClerk(ctx, clerkID)
	if err != nil {
		t.Fatal(err)
	}
	if got != id {
		t.Fatalf("lookup %s != %s", got, id)
	}
}
