// Command todo-reminder creates one todo, "Read <URL>", with a random Wikipedia
// article and exits (DevOps with Kubernetes, exercise 2.9). A CronJob runs it
// every hour.
//
// RANDOM_ARTICLE_URL answers with a redirect to the article, and
// TODO_BACKEND_URL is the /todos endpoint of todo-backend. Both are required.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const (
	requestTimeout = 15 * time.Second
	// maxAttempts is how many articles to try: a long URL can exceed the
	// backend's limit on the length of a todo.
	maxAttempts = 5
	// Wikimedia rejects requests without a descriptive User-Agent.
	userAgent = "todo-reminder/1.0 (Go; course exercise)"
)

// errRejected means todo-backend refused the todo as invalid.
var errRejected = errors.New("rejected by todo-backend")

var client = &http.Client{
	Timeout: requestTimeout,
	// The redirect itself is the answer, so don't follow it.
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("env variable %s is not set", key)
	}
	return v
}

// randomArticle returns the URL that randomURL redirects to.
func randomArticle(ctx context.Context, randomURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, randomURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 300 || resp.StatusCode > 399 {
		return "", fmt.Errorf("GET %s: %s, want a redirect", randomURL, resp.Status)
	}
	loc, err := resp.Location() // resolves a relative Location header
	if err != nil {
		return "", fmt.Errorf("GET %s: %w", randomURL, err)
	}
	return loc.String(), nil
}

func createTodo(ctx context.Context, todosURL, content string) error {
	body, err := json.Marshal(map[string]string{"content": content})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, todosURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusCreated:
		return nil
	case http.StatusBadRequest:
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 256))
		return fmt.Errorf("%w: %s", errRejected, strings.TrimSpace(string(msg)))
	default:
		return fmt.Errorf("POST %s: %s", todosURL, resp.Status)
	}
}

// remind creates the todo, trying another article if the backend rejects one.
func remind(ctx context.Context, randomURL, todosURL string) error {
	var err error
	for range maxAttempts {
		var article string
		if article, err = randomArticle(ctx, randomURL); err != nil {
			return err
		}
		content := "Read " + article
		if err = createTodo(ctx, todosURL, content); err == nil {
			log.Printf("Created todo: %s", content)
			return nil
		}
		if !errors.Is(err, errRejected) {
			return err
		}
		log.Printf("%q: %v", content, err)
	}
	return err
}

func main() {
	randomURL, todosURL := mustEnv("RANDOM_ARTICLE_URL"), mustEnv("TODO_BACKEND_URL")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// A non-zero exit makes the Job retry.
	if err := remind(ctx, randomURL, todosURL); err != nil {
		log.Fatal(err)
	}
}
