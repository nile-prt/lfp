package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"lfp/services"
	"lfp/store"
)

func main() {
	db, err := store.Init("database.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	runner := NewRunner(
		Hook{
			Name:     "heartbeat",
			Interval: 30 * time.Second,
			Fn: func(ctx context.Context) error {
				return db.PingContext(ctx)
			},
		},
	)
	runner.Start(context.Background())
	defer runner.Stop()

	svc := services.New(db)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", svc.Health)

	log.Println("listening on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
