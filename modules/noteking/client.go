package noteking

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Note represents a note returned by the noteking /api/v1/notes/:id endpoint.
type Note struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	UpdatedAt string `json:"updated_at"`
}

// Stats represents summary statistics returned by /api/v1/stats.
type Stats struct {
	TotalNotes       int `json:"total_notes"`
	StandaloneNotes  int `json:"standalone_notes"`
	PinnedNotes      int `json:"pinned_notes"`
	TotalProjects    int `json:"total_projects"`
	TotalAttachments int `json:"total_attachments"`
}

// Project represents a project returned by /api/v1/projects.
type Project struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	NotesCount  int    `json:"notes_count"`
}

type paginatedProjects struct {
	Projects []Project `json:"projects"`
}

var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

func normalizeBaseURL(remoteURL string) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(remoteURL), "/")
	if base == "" {
		return "", fmt.Errorf("NOTEKING_REMOTE_URL is not set")
	}
	return base, nil
}

func getJSON(url string, dst any) error {
	resp, err := httpClient.Get(url)
	if err != nil {
		return fmt.Errorf("requesting %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("noteking API returned %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		return fmt.Errorf("decoding JSON from %s: %w", url, err)
	}
	return nil
}

// FetchNote retrieves a single note by ID from an unauthenticated noteking instance.
func FetchNote(remoteURL string, noteID int) (*Note, error) {
	base, err := normalizeBaseURL(remoteURL)
	if err != nil {
		return nil, err
	}
	if noteID <= 0 {
		return nil, fmt.Errorf("invalid noteId: %d", noteID)
	}

	var note Note
	url := fmt.Sprintf("%s/api/v1/notes/%d", base, noteID)
	if err := getJSON(url, &note); err != nil {
		return nil, err
	}
	return &note, nil
}

// FetchStats retrieves summary counts (including standalone_notes) from /api/v1/stats.
func FetchStats(remoteURL string) (*Stats, error) {
	base, err := normalizeBaseURL(remoteURL)
	if err != nil {
		return nil, err
	}

	var stats Stats
	url := fmt.Sprintf("%s/api/v1/stats", base)
	if err := getJSON(url, &stats); err != nil {
		return nil, err
	}
	return &stats, nil
}

// FetchProjects retrieves projects and their note counts from /api/v1/projects.
func FetchProjects(remoteURL string) ([]Project, error) {
	base, err := normalizeBaseURL(remoteURL)
	if err != nil {
		return nil, err
	}

	var res paginatedProjects
	url := fmt.Sprintf("%s/api/v1/projects?limit=100", base)
	if err := getJSON(url, &res); err != nil {
		return nil, err
	}
	return res.Projects, nil
}
