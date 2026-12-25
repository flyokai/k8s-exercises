// Command todo-app is the course project web server (DevOps with Kubernetes).
//
// Since exercise 1.12 the page shows a random picture from Lorem Picsum. It is
// cached at IMAGE_PATH, on a persistent volume, and replaced after IMAGE_TTL
// (default 10m). POST /shutdown stops the server so the container restart can be
// tested; Kubernetes starts it again and the cached image is still there.
//
// Since exercise 1.13 the page has a todo input (at most 140 characters) and a
// send button. Since exercise 2.2 the todos live in todo-backend, reached at
// TODO_BACKEND_URL: GET / renders the list and POST /todos creates a todo.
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

const (
	defaultPort      = "3000"
	defaultImagePath = "/usr/src/app/files/image.jpg"
	defaultImageURL  = "https://picsum.photos/1200"
	defaultImageTTL  = 10 * time.Minute
	defaultTodosURL  = "http://todo-backend-svc:2345/todos"
)

// maxTodoLen is the longest todo the input accepts.
const maxTodoLen = 140

//go:embed index.html
var files embed.FS

var indexTmpl = template.Must(template.ParseFS(files, "index.html"))

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	port := getenv("PORT", defaultPort)
	ttl := defaultImageTTL
	if v := os.Getenv("IMAGE_TTL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			log.Fatalf("IMAGE_TTL: %v", err)
		}
		ttl = d
	}
	images, err := newImageCache(getenv("IMAGE_PATH", defaultImagePath), getenv("IMAGE_URL", defaultImageURL), ttl)
	if err != nil {
		log.Fatal(err)
	}

	backend := newTodoClient(getenv("TODO_BACKEND_URL", defaultTodosURL))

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
