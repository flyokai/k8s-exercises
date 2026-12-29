// Command todo-backend stores the todos of the course project (DevOps with
// Kubernetes, exercise 2.2). They are kept in Postgres (exercise 2.8), configured by the
// PG* env variables.
//
//	GET  /todos  -> 200 [{"id":1,"content":"..."}]
//	POST /todos  <- {"content":"..."}  -> 201 {"id":1,"content":"..."}
//
// Requests and todos, rejected ones included, are logged as JSON (exercise 2.10).
//
// PORT and the longest todo accepted, MAX_TODO_LENGTH, are required env variables
// (exercise 2.6).
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"k8s-exercises/internal/pg"
)

type todo struct {
	ID      int    `json:"id"`
	Content string `json:"content"`
}

// schema creates the todos table unless it exists.
const schema = `
CREATE TABLE IF NOT EXISTS todos (
	id         int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
	content    text NOT NULL,
	created_at timestamptz NOT NULL DEFAULT now()
)`

// store keeps the todos in Postgres.
type store struct {
	db *pgxpool.Pool
}

// list returns all todos, oldest first.
func (s *store) list(ctx context.Context) ([]todo, error) {
	rows, err := s.db.Query(ctx, "SELECT id, content FROM todos ORDER BY id")
	if err != nil {
		return nil, err
	}
	// Never nil, so an empty list is encoded as [] and not null.
	return pgx.CollectRows(rows, pgx.RowToStructByPos[todo])
}

func (s *store) add(ctx context.Context, content string) (todo, error) {
	t := todo{Content: content}
	err := s.db.QueryRow(ctx, "INSERT INTO todos (content) VALUES ($1) RETURNING id", content).Scan(&t.ID)
	return t, err
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("write response", "error", err)
	}
}

// newHandler accepts todos of up to maxTodoLen characters.
func newHandler(s *store, maxTodoLen int) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /todos", func(w http.ResponseWriter, r *http.Request) {
		todos, err := s.list(r.Context())
		if err != nil {
			slog.Error("list todos", "error", err)
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, todos)
	})
	mux.HandleFunc("POST /todos", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Content string `json:"content"`
		}
		reject := func(reason string) {
			slog.Warn("todo rejected", "reason", reason,
				"length", utf8.RuneCountInString(in.Content), "content", in.Content)
			http.Error(w, reason, http.StatusBadRequest)
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&in); err != nil {
			reject("invalid JSON body")
			return
		}
		in.Content = strings.TrimSpace(in.Content)
		content := in.Content
		if content == "" {
			reject("todo is empty")
			return
		}
		if utf8.RuneCountInString(content) > maxTodoLen {
			reject(fmt.Sprintf("todo is longer than %d characters", maxTodoLen))
			return
		}
		t, err := s.add(r.Context(), content)
		if err != nil {
			slog.Error("create todo", "error", err, "content", content)
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		slog.Info("todo created", "id", t.ID, "content", t.Content)
		writeJSON(w, http.StatusCreated, t)
	})
	return logRequests(mux)
}

func main() {
	// The log package writes through this handler too.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	port := mustEnv("PORT")
	maxTodoLen := mustPositiveInt("MAX_TODO_LENGTH")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := pg.Connect(ctx, schema)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	srv := &http.Server{Addr: ":" + port, Handler: newHandler(&store{db}, maxTodoLen), ReadHeaderTimeout: 5 * time.Second}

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
