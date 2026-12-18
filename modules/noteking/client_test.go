package noteking

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchNoteSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/notes/45" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":45,"title":"Daily Tasks","body":"- [ ] Ship it","updated_at":"2026-12-17T00:00:00Z"}`))
	}))
	defer srv.Close()

	note, err := FetchNote(srv.URL+"/", 45)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if note.ID != 45 || note.Title != "Daily Tasks" || note.Body != "- [ ] Ship it" {
		t.Fatalf("unexpected note: %+v", note)
	}
}

func TestFetchNoteErrors(t *testing.T) {
	if _, err := FetchNote("", 45); err == nil {
		t.Fatal("expected error for empty remoteURL")
	}
	if _, err := FetchNote("http://localhost:3000", 0); err == nil {
		t.Fatal("expected error for invalid noteID")
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer srv.Close()

	if _, err := FetchNote(srv.URL, 45); err == nil {
		t.Fatal("expected error for 404 response")
	}
}
