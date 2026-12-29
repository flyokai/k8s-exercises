// Command todo-backend stores the todos of the course project (DevOps with
// Kubernetes, exercise 2.2). They are kept in memory, so they are lost when the
// pod restarts.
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
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
)

type todo struct {
	ID      int    `json:"id"`
	Content string `json:"content"`
}

// store is an in-memory todo list, oldest first.
type store struct {
	mu    sync.RWMutex
	todos []todo
}

func (s *store) list() []todo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	// Never nil, so an empty list is encoded as [] and not null.
	return append([]todo{}, s.todos...)
}

func (s *store) add(content string) todo {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := todo{ID: len(s.todos) + 1, Content: content}
	s.todos = append(s.todos, t)
	return t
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
		writeJSON(w, http.StatusOK, s.list())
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
		t := s.add(content)
		log.Printf("Created todo %d", t.ID)
		writeJSON(w, http.StatusCreated, t)
	})
	return mux
}

func main() {
	port := mustEnv("PORT")
	maxTodoLen := mustPositiveInt("MAX_TODO_LENGTH")
	srv := &http.Server{Addr: ":" + port, Handler: newHandler(&store{}, maxTodoLen), ReadHeaderTimeout: 5 * time.Second}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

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
