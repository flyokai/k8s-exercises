// Command ping-pong answers GET /pingpong with "pong N", where N counts the
// requests answered before this one, starting at 0 (DevOps with Kubernetes,
// exercise 1.9), and GET /pings with the number of pongs so far, which
// log-output reads over HTTP (exercise 2.1). GET / answers 200 for the health
// check of GKE's load balancer (exercise 3.2).
// The count is kept in Postgres (exercise 2.7), configured by the PG* env variables.
// Port comes from PORT (default 3000).
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"k8s-exercises/internal/pg"
)

// schema creates the counter, a table with a single row, unless it exists.
const schema = `
CREATE TABLE IF NOT EXISTS pingpong (
	id    int PRIMARY KEY CHECK (id = 1),
	count bigint NOT NULL
);
INSERT INTO pingpong (id, count) VALUES (1, 0) ON CONFLICT DO NOTHING;`

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := pg.Connect(ctx, schema)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	mux := http.NewServeMux()
	// The Ingress forwards the path unchanged, so the app serves /pingpong itself.
	mux.HandleFunc("GET /pingpong", func(w http.ResponseWriter, r *http.Request) {
		var n int64
		// One statement, so concurrent requests never get the same number.
		err := db.QueryRow(r.Context(), "UPDATE pingpong SET count = count + 1 RETURNING count - 1").Scan(&n)
		if err != nil {
			log.Printf("increase count: %v", err)
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "pong %d\n", n)
	})
	// GKE's load balancer only sends traffic to a Service that answers 200 here,
	// whatever path the Ingress maps to it. It must not increase the count.
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "ok")
	})
	// Not routed by the Ingress: used inside the cluster by log-output.
	mux.HandleFunc("GET /pings", func(w http.ResponseWriter, r *http.Request) {
		var n int64
		if err := db.QueryRow(r.Context(), "SELECT count FROM pingpong").Scan(&n); err != nil {
			log.Printf("read count: %v", err)
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "%d\n", n)
	})
	srv := &http.Server{Addr: ":" + port, Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	log.Printf("Server started in port %s", port)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
