// Command todo-backend stores the todos of the course project (DevOps with
// Kubernetes, exercise 2.2). They are kept in Postgres (exercise 2.8), configured by the
// PG* env variables.
//
//	GET  /todos  -> 200 [{"id":1,"content":"..."}]
//	POST /todos  <- {"content":"..."}  -> 201 {"id":1,"content":"..."}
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
		log.Printf("write response: %v", err)
	}
}

// newHandler accepts todos of up to maxTodoLen characters.
func newHandler(s *store, maxTodoLen int) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /todos", func(w http.ResponseWriter, r *http.Request) {
		todos, err := s.list(r.Context())
		if err != nil {
			log.Printf("list todos: %v", err)
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, todos)
	})
	mux.HandleFunc("POST /todos", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Content string `json:"content"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&in); err != nil {
			http.Error(w, "invalid JSON body", http.StatusBadRequest)
			return
		}
		content := strings.TrimSpace(in.Content)
		if content == "" {
			http.Error(w, "todo is empty", http.StatusBadRequest)
			return
		}
		if utf8.RuneCountInString(content) > maxTodoLen {
			http.Error(w, fmt.Sprintf("todo is longer than %d characters", maxTodoLen), http.StatusBadRequest)
			return
		}
		t, err := s.add(r.Context(), content)
		if err != nil {
			log.Printf("create todo: %v", err)
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		log.Printf("Created todo %d", t.ID)
		writeJSON(w, http.StatusCreated, t)
	})
	return mux
}

func main() {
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
