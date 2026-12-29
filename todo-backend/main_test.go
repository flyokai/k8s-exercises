package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Rejected todos never reach the database, so the store has none.
func TestRejectedTodosAreLogged(t *testing.T) {
	long := strings.Repeat("ä", 141)
	tests := []struct {
		name, body, content, reason string
	}{
		{"too long", `{"content":"` + long + `"}`, long, "todo is longer than 140 characters"},
		{"blank", `{"content":"  "}`, "", "todo is empty"},
		{"not JSON", `content=x`, "", "invalid JSON body"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			old := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
			t.Cleanup(func() { slog.SetDefault(old) })

			w := httptest.NewRecorder()
			newHandler(&store{}, 140).ServeHTTP(w, httptest.NewRequest("POST", "/todos", strings.NewReader(tt.body)))
			if w.Code != http.StatusBadRequest || strings.TrimSpace(w.Body.String()) != tt.reason {
				t.Errorf("got %d %q", w.Code, w.Body)
			}

			dec := json.NewDecoder(&logs)
			var rejected struct{ Level, Msg, Reason, Content string }
			var request struct {
				Msg, Method, Path string
				Status            int
			}
			if err := dec.Decode(&rejected); err != nil {
				t.Fatal(err)
			}
			if err := dec.Decode(&request); err != nil {
				t.Fatal(err)
			}
			if rejected.Level != "WARN" || rejected.Msg != "todo rejected" || rejected.Reason != tt.reason || rejected.Content != tt.content {
				t.Errorf("rejection logged as %+v", rejected)
			}
			if request.Msg != "request" || request.Method != "POST" || request.Path != "/todos" || request.Status != 400 {
				t.Errorf("request logged as %+v", request)
			}
		})
	}
}
