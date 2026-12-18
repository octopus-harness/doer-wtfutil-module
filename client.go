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

// TodoList represents a single Doer todo list returned by GET /todo_lists.json.
type TodoList struct {
	ID         int        `json:"id"`
	Title      string     `json:"title"`
	DoneCount  int        `json:"done_count"`
	TotalCount int        `json:"total_count"`
	Items      []TodoItem `json:"items,omitempty"`
}

// Counts returns the (done, notDone, total) counts for this list.
// If TotalCount is 0 and Items are present, it computes counts from Items.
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
	}
	notDone = total - done
	if notDone < 0 {
		notDone = 0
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

	endpoint := c.baseURL + "/todo_lists.json"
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

	var lists []TodoList
	if err := json.NewDecoder(resp.Body).Decode(&lists); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	summary := &Summary{
		Lists: lists,
	}
	for _, list := range lists {
		done, notDone, total := list.Counts()
		summary.TotalDone += done
		summary.TotalNotDone += notDone
		summary.Total += total
	}

	return summary, nil
}
