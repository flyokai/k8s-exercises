// Command todo-app is the course project web server (DevOps with Kubernetes).
//
// Since exercise 1.12 the page shows a random picture from IMAGE_URL. It is
// cached at IMAGE_PATH, on a persistent volume, and replaced after IMAGE_TTL.
// POST /shutdown stops the server so the container restart can be tested;
// Kubernetes starts it again and the cached image is still there.
//
// Since exercise 1.13 the page has a todo input (at most MAX_TODO_LENGTH
// characters) and a send button. Since exercise 2.2 the todos live in
// todo-backend, reached at TODO_BACKEND_URL: GET / renders the list and
// POST /todos creates a todo.
//
// All configuration comes from env variables, which are required (exercise 2.6).
package main

import (
	"context"
	"embed"
	"errors"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

//go:embed index.html
var files embed.FS

var indexTmpl = template.Must(template.ParseFS(files, "index.html"))

func main() {
	port := mustEnv("PORT")
	ttl, err := time.ParseDuration(mustEnv("IMAGE_TTL"))
	if err != nil {
		log.Fatalf("IMAGE_TTL: %v", err)
	}
	maxTodoLen := mustPositiveInt("MAX_TODO_LENGTH") // longest todo the input accepts
	backend := newTodoClient(mustEnv("TODO_BACKEND_URL"))
	images, err := newImageCache(mustEnv("IMAGE_PATH"), mustEnv("IMAGE_URL"), ttl)
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		// Without the backend the page still works, with a notice instead of the list.
		todos, err := backend.list(r.Context())
		if err != nil {
			log.Printf("list todos: %v", err)
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		data := struct {
			Todos       []todo
			Unavailable bool
			MaxLen      int
		}{todos, err != nil, maxTodoLen}
		if err := indexTmpl.Execute(w, data); err != nil {
			log.Printf("render index: %v", err)
		}
	})
	mux.HandleFunc("POST /todos", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}
		err := backend.create(r.Context(), r.PostForm.Get("content"))
		var rejected *rejectedError
		switch {
		case errors.As(err, &rejected):
			http.Error(w, rejected.msg, http.StatusBadRequest)
		case err != nil:
			log.Printf("create todo: %v", err)
			http.Error(w, "cannot save the todo", http.StatusBadGateway)
		default:
			// See Other: the browser loads the page with GET, so a reload does not post again.
			http.Redirect(w, r, "/", http.StatusSeeOther)
		}
	})
	mux.Handle("GET /image", images)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	// Test hook (exercise 1.12): exit as if the container had crashed.
	mux.HandleFunc("POST /shutdown", func(w http.ResponseWriter, r *http.Request) {
		log.Print("Shutdown requested")
		w.WriteHeader(http.StatusAccepted)
		stop()
	})

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()
	log.Printf("Server started in port %s", port)

	select {
	case err := <-errCh:
		log.Fatalf("server error: %v", err)
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("shutdown: %v", err)
	}
	log.Print("Server stopped")
}
