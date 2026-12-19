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

func TestFetchStatsSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/stats" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total_notes":7,"standalone_notes":2,"pinned_notes":1,"total_projects":3,"total_attachments":0}`))
	}))
	defer srv.Close()

	stats, err := FetchStats(srv.URL + "/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stats.StandaloneNotes != 2 || stats.TotalProjects != 3 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}

func TestFetchProjectsSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/projects" || r.URL.Query().Get("limit") != "100" {
			t.Fatalf("unexpected request: %s", r.URL.String())
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"projects":[{"id":1,"name":"AI","notes_count":1},{"id":2,"name":"Research","notes_count":5}],"meta":{}}`))
	}))
	defer srv.Close()

	projects, err := FetchProjects(srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(projects) != 2 || projects[0].Name != "AI" || projects[1].NotesCount != 5 {
		t.Fatalf("unexpected projects: %+v", projects)
	}
}

func TestFetchStatsAndProjectsErrors(t *testing.T) {
	if _, err := FetchStats(""); err == nil {
		t.Fatal("expected error for empty remoteURL in FetchStats")
	}
	if _, err := FetchProjects(""); err == nil {
		t.Fatal("expected error for empty remoteURL in FetchProjects")
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()

	if _, err := FetchStats(srv.URL); err == nil {
		t.Fatal("expected error for 500 response in FetchStats")
	}
	if _, err := FetchProjects(srv.URL); err == nil {
		t.Fatal("expected error for 500 response in FetchProjects")
	}
}
