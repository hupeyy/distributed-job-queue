package db_test

import (
	"context"
	"os"
	"testing"

	d "github.com/hupeyy/distributed-job-queue/internal/db"
)

func TestOpenPostgres(t *testing.T) {
	if os.Getenv("CI_SKIP_DB") == "1" {
		t.Skip("Skipping DB tests")
	}

	cfg := d.Config {
		Host:     "localhost",
		Port:     5433,
		User:     "jobs",
		Password: "password",
		DBName:   "jobsqueue",
		SSLMode:  "disable",
	}

	db, err := d.Open(context.Background(), cfg)
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}

	defer db.Close()
}