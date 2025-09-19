package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	d "github.com/hupeyy/distributed-job-queue/internal/db"
)

func main() {
	cfg := d.Config {
		Host:     env("PG_HOST", "localhost"),
		Port:     5432,
		User:     env("PG_USER", "jobs"),
		Password: env("PG_PASSWORD", "password"),
		DBName:   env("PG_DBNAME", "jobsqueue"),
		SSLMode:  "disable",
	}

	db, err := d.Open(context.Background(), cfg)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer db.Close()

	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 1*time.Second)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			http.Error(w, "unhealthy", http.StatusServiceUnavailable)
			return
		}

		fmt.Fprintln(w, "ok")
	})

	addr := ":8080"
	log.Printf("producer up on %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" { return v }
	return def
}
