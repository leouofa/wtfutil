package macronx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchInboxCounts_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/inboxes" {
			t.Fatalf("expected path /api/v1/inboxes, got %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Fatalf("expected Bearer test-token, got %s", r.Header.Get("Authorization"))
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{"id": 1, "processed": false, "archived": false},
			{"id": 2, "processed": false, "archived": false},
			{"id": 3, "processed": true,  "archived": false},
			{"id": 4, "processed": true,  "archived": true},
			{"id": 5, "processed": false, "archived": true}
		]`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-token")
	counts, err := client.FetchInboxCounts()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if counts.Unprocessed != 2 {
		t.Errorf("expected 2 unprocessed, got %d", counts.Unprocessed)
	}
	if counts.Processed != 1 {
		t.Errorf("expected 1 processed, got %d", counts.Processed)
	}
	if counts.Archived != 2 {
		t.Errorf("expected 2 archived, got %d", counts.Archived)
	}
}

func TestFetchInboxCounts_MissingEnv(t *testing.T) {
	if _, err := NewClient("", "token").FetchInboxCounts(); err == nil {
		t.Error("expected error when BaseURL is empty")
	}
	if _, err := NewClient("https://example.com", "").FetchInboxCounts(); err == nil {
		t.Error("expected error when Token is empty")
	}
}

func TestFetchInboxCounts_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	}))
	defer server.Close()

	client := NewClient(server.URL, "bad-token")
	if _, err := client.FetchInboxCounts(); err == nil {
		t.Error("expected error on 401 response")
	}
}

func TestFetchInboxCounts_InvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`not-json`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-token")
	if _, err := client.FetchInboxCounts(); err == nil {
		t.Error("expected error on invalid JSON")
	}
}

func BenchmarkFetchInboxCounts(b *testing.B) {
	item := `{"id":1,"name":"Inbox Item","source":"email","summary":"Long summary text that would otherwise be allocated as a string on every poll","processed":true,"archived":false}`
	payload := []byte("[" + strings.Repeat(item+",", 999) + item + "]")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(payload)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-token")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := client.FetchInboxCounts(); err != nil {
			b.Fatal(err)
		}
	}
}
