package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/ozinkovskyi/acme-notifications-svc/internal/dispatch"
	"github.com/ozinkovskyi/acme-notifications-svc/internal/queue"
	"github.com/ozinkovskyi/acme-notifications-svc/internal/templates"
)

func main() {
	// Load templates from disk at boot. Failure here is fatal — running
	// without templates means we can't dispatch anything meaningful.
	if err := templates.LoadAll("internal/templates"); err != nil {
		log.Fatalf("template load failed: %v", err)
	}

	q := queue.New()
	go consumeLoop(q)

	r := mux.NewRouter()
	r.HandleFunc("/notifications/send", dispatch.SendHandler(q)).Methods("POST")
	r.HandleFunc("/templates", templates.ListHandler).Methods("GET")
	r.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}).Methods("GET")

	addr := ":4004"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}

	srv := &http.Server{Addr: addr, Handler: r, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		log.Printf("acme-notifications-svc listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	<-sigCh
	log.Println("shutdown signal received — draining queue")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
	q.Drain(ctx)
	log.Println("clean exit")
}

func consumeLoop(q *queue.Queue) {
	for msg := range q.Consume() {
		if err := dispatch.Dispatch(msg); err != nil {
			log.Printf("dispatch failed: %v (msg %s)", err, msg.ID)
			q.Retry(msg)
		}
	}
}
