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

var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

// FetchNote retrieves a single note by ID from an unauthenticated noteking instance.
func FetchNote(remoteURL string, noteID int) (*Note, error) {
	base := strings.TrimRight(strings.TrimSpace(remoteURL), "/")
	if base == "" {
		return nil, fmt.Errorf("NOTEKING_REMOTE_URL is not set")
	}
	if noteID <= 0 {
		return nil, fmt.Errorf("invalid noteId: %d", noteID)
	}

	url := fmt.Sprintf("%s/api/v1/notes/%d", base, noteID)
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("requesting %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("noteking API returned %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var note Note
	if err := json.NewDecoder(resp.Body).Decode(&note); err != nil {
		return nil, fmt.Errorf("decoding note JSON: %w", err)
	}

	return &note, nil
}
