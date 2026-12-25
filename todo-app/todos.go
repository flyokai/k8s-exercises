package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type todo struct {
	ID      int    `json:"id"`
	Content string `json:"content"`
}

// todoClient talks to todo-backend; url is its /todos endpoint.
type todoClient struct {
	url  string
	http *http.Client
}

func newTodoClient(url string) *todoClient {
	return &todoClient{url: url, http: &http.Client{Timeout: 5 * time.Second}}
}

// rejectedError is a todo that todo-backend refused as invalid.
type rejectedError struct{ msg string }

func (e *rejectedError) Error() string { return e.msg }

func (c *todoClient) list(ctx context.Context) ([]todo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", c.url, resp.Status)
	}
	var todos []todo
	if err := json.NewDecoder(resp.Body).Decode(&todos); err != nil {
		return nil, fmt.Errorf("GET %s: %w", c.url, err)
	}
	return todos, nil
}

func (c *todoClient) create(ctx context.Context, content string) error {
	body, err := json.Marshal(map[string]string{"content": content})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusCreated:
		return nil
	case http.StatusBadRequest:
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 256))
		return &rejectedError{strings.TrimSpace(string(msg))}
	default:
		return fmt.Errorf("POST %s: %s", c.url, resp.Status)
	}
}
