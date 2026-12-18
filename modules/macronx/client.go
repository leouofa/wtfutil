package macronx

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// InboxItem represents a single item returned by GET /api/v1/inboxes.
type InboxItem struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Source    string `json:"source"`
	Summary   string `json:"summary"`
	Processed bool   `json:"processed"`
	Archived  bool   `json:"archived"`
}

// InboxCounts holds the tallied inbox item counts.
type InboxCounts struct {
	Unprocessed int
	Processed   int
	Archived    int
}

// Client communicates with the Macronx API.
type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

// NewClient creates a new Macronx API client.
func NewClient(baseURL, token string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Token:   token,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// FetchInboxCounts retrieves all inbox items and tallies unprocessed, processed, and archived counts.
func (c *Client) FetchInboxCounts() (InboxCounts, error) {
	var counts InboxCounts

	if c.BaseURL == "" {
		return counts, fmt.Errorf("MACRONX_API_URL is not set")
	}
	if c.Token == "" {
		return counts, fmt.Errorf("MACRONX_API_TOKEN is not set")
	}

	req, err := http.NewRequest(http.MethodGet, c.BaseURL+"/api/v1/inboxes", nil)
	if err != nil {
		return counts, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return counts, fmt.Errorf("fetching inboxes: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return counts, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	dec := json.NewDecoder(resp.Body)
	tok, err := dec.Token()
	if err != nil {
		return counts, fmt.Errorf("decoding response: %w", err)
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '[' {
		return counts, fmt.Errorf("decoding response: expected JSON array")
	}

	var item struct {
		Processed bool `json:"processed"`
		Archived  bool `json:"archived"`
	}
	for dec.More() {
		item.Processed = false
		item.Archived = false
		if err := dec.Decode(&item); err != nil {
			return counts, fmt.Errorf("decoding response: %w", err)
		}
		switch {
		case item.Archived:
			counts.Archived++
		case item.Processed:
			counts.Processed++
		default:
			counts.Unprocessed++
		}
	}

	return counts, nil
}
