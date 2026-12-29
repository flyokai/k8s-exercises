package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// newServer redirects /random to each article in turn and accepts todos of up
// to 60 characters, which it appends to the returned slice.
func newServer(t *testing.T, articles ...string) (*httptest.Server, *[]string) {
	t.Helper()
	var created []string
	next := 0
	mux := http.NewServeMux()
	mux.HandleFunc("GET /random", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", articles[next%len(articles)])
		w.WriteHeader(http.StatusFound)
		next++
	})
	mux.HandleFunc("POST /todos", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Content string }
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			t.Error(err)
		}
		if len(in.Content) > 60 {
			http.Error(w, "todo is too long", http.StatusBadRequest)
			return
		}
		created = append(created, in.Content)
		w.WriteHeader(http.StatusCreated)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, &created
}

func TestRemindSkipsRejectedArticle(t *testing.T) {
	long := "https://example.org/wiki/" + strings.Repeat("a", 60)
	srv, created := newServer(t, long, "https://example.org/wiki/Go")
	if err := remind(t.Context(), srv.URL+"/random", srv.URL+"/todos"); err != nil {
		t.Fatal(err)
	}
	if len(*created) != 1 || (*created)[0] != "Read https://example.org/wiki/Go" {
		t.Errorf("created %q", *created)
	}
}

func TestRemindGivesUp(t *testing.T) {
	srv, created := newServer(t, "https://example.org/wiki/"+strings.Repeat("a", 60))
	err := remind(t.Context(), srv.URL+"/random", srv.URL+"/todos")
	if !errors.Is(err, errRejected) || len(*created) != 0 {
		t.Errorf("err = %v, created %q", err, *created)
	}
}

func TestRandomArticleNeedsRedirect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()
	if got, err := randomArticle(t.Context(), srv.URL); err == nil {
		t.Errorf("got %q, want an error", got)
	}
}
