package doer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// ErrMissingRemoteURL is returned when DOER_REMOTE_URL is not configured.
var ErrMissingRemoteURL = errors.New("DOER_REMOTE_URL is not set")

// TodoItem represents an individual checklist item within a todo list.
type TodoItem struct {
	Done bool `json:"done"`
}

// TodoList represents a single Doer todo list returned by GET /api/v1/todo_lists.
type TodoList struct {
	ID         int        `json:"id"`
	Title      string     `json:"title"`
	Body       string     `json:"body"`
	DoneCount  int        `json:"done_count"`
	TotalCount int        `json:"total_count"`
	Items      []TodoItem `json:"items,omitempty"`
}

// Counts returns the (done, notDone, total) counts for this list.
// If TotalCount is 0, it computes counts from Items or Markdown checkboxes in Body.
func (l TodoList) Counts() (done, notDone, total int) {
	done = l.DoneCount
	total = l.TotalCount
	if total == 0 && len(l.Items) > 0 {
		total = len(l.Items)
		done = 0
		for _, item := range l.Items {
			if item.Done {
				done++
			}
		}
	} else if total == 0 && l.Body != "" {
		done, notDone, total = countMarkdownCheckboxes(l.Body)
		return done, notDone, total
	}
	notDone = total - done
	if notDone < 0 {
		notDone = 0
	}
	return done, notDone, total
}

func countMarkdownCheckboxes(body string) (done, notDone, total int) {
	for len(body) > 0 {
		var line string
		if idx := strings.IndexByte(body, '\n'); idx >= 0 {
			line = body[:idx]
			body = body[idx+1:]
		} else {
			line = body
			body = ""
		}
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "- [x] "), strings.HasPrefix(trimmed, "- [X] "),
			strings.HasPrefix(trimmed, "* [x] "), strings.HasPrefix(trimmed, "* [X] "),
			trimmed == "- [x]", trimmed == "- [X]", trimmed == "* [x]", trimmed == "* [X]":
			done++
			total++
		case strings.HasPrefix(trimmed, "- [ ] "), strings.HasPrefix(trimmed, "* [ ] "),
			trimmed == "- [ ]", trimmed == "* [ ]":
			notDone++
			total++
		}
	}
	return done, notDone, total
}

// Summary holds aggregated todo counts across all Doer lists.
type Summary struct {
	TotalDone    int
	TotalNotDone int
	Total        int
	Lists        []TodoList
}

// Client fetches todo list data from an unauthenticated Doer instance.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient creates a Doer API client for the given base URL.
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// FetchSummary retrieves all todo lists from GET /todo_lists.json and
// aggregates total done vs. not-done counts.
func (c *Client) FetchSummary(ctx context.Context) (*Summary, error) {
	if c.baseURL == "" {
		return nil, ErrMissingRemoteURL
	}

	endpoint := c.baseURL + "/api/v1/todo_lists"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request %s: %w", endpoint, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d from %s", resp.StatusCode, endpoint)
	}

	var payload struct {
		TodoLists []TodoList `json:"todo_lists"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	lists := payload.TodoLists

	summary := &Summary{
		Lists: lists,
	}
	for i := range lists {
		done, notDone, total := lists[i].Counts()
		lists[i].DoneCount = done
		lists[i].TotalCount = total
		summary.TotalDone += done
		summary.TotalNotDone += notDone
		summary.Total += total
	}

	return summary, nil
}
