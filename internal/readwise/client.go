package readwise

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const DefaultBaseURL = "https://readwise.io/books/api/v1"

// AuthMode determines whether the client calls the private API or the public feed.
type AuthMode int

const (
	AuthPersonalToken AuthMode = iota
	AuthPublicToken
)

// Client talks to the Readwise Books API v1.
type Client struct {
	baseURL    string
	httpClient *http.Client
	authMode   AuthMode
	token      string
	profileID  string
	maxRetries int
}

// ClientOption customizes a Client.
type ClientOption func(*Client)

// WithBaseURL overrides the API base URL (primarily for tests).
func WithBaseURL(raw string) ClientOption {
	return func(c *Client) {
		c.baseURL = strings.TrimRight(raw, "/")
	}
}

// WithHTTPClient sets a custom http.Client.
func WithHTTPClient(hc *http.Client) ClientOption {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// NewPersonalClient creates a client authenticated with a Readwise personal access token.
func NewPersonalClient(token string, opts ...ClientOption) *Client {
	c := &Client{
		baseURL:    DefaultBaseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		authMode:   AuthPersonalToken,
		token:      token,
		maxRetries: 3,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// NewPublicClient creates a client authenticated with a Readwise Books public feed token.
func NewPublicClient(profileID, publicToken string, opts ...ClientOption) *Client {
	c := &Client{
		baseURL:    DefaultBaseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		authMode:   AuthPublicToken,
		token:      publicToken,
		profileID:  profileID,
		maxRetries: 3,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// ListBooksOptions configures a ListBooks request.
type ListBooksOptions struct {
	Status         string
	ListID         string
	IncludePrivate bool
	Order          string
	Year           int // Public feed only; filters on finished_reading_at.
	Limit          int // Max total books to return (0 = all).
}

// ListBooks fetches books using cursor pagination until exhausted or Limit is reached.
func (c *Client) ListBooks(ctx context.Context, opts ListBooksOptions) ([]Book, error) {
	q := url.Values{}
	if opts.Status != "" {
		q.Set("status", opts.Status)
	}
	if opts.Order != "" {
		q.Set("order", opts.Order)
	}

	pageSize := 100
	if opts.Limit > 0 && opts.Limit < pageSize {
		pageSize = opts.Limit
	}
	q.Set("limit", strconv.Itoa(pageSize))

	var endpoint string
	switch c.authMode {
	case AuthPersonalToken:
		if !opts.IncludePrivate {
			q.Set("is_private", "false")
		}
		if opts.ListID != "" {
			q.Set("list_id", opts.ListID)
		}
		endpoint = fmt.Sprintf("%s/books?%s", c.baseURL, q.Encode())
	case AuthPublicToken:
		if c.profileID == "" {
			return nil, errors.New("profile_id is required for public token mode")
		}
		if opts.Year > 0 {
			q.Set("year", strconv.Itoa(opts.Year))
		}
		endpoint = fmt.Sprintf("%s/public/%s/books?%s", c.baseURL, url.PathEscape(c.profileID), q.Encode())
	default:
		return nil, fmt.Errorf("unsupported auth mode: %d", c.authMode)
	}

	var all []Book
	nextURL := endpoint
	for nextURL != "" {
		var page BookListResponse
		if err := c.getJSON(ctx, nextURL, &page); err != nil {
			return nil, err
		}
		all = append(all, page.Results...)
		if opts.Limit > 0 && len(all) >= opts.Limit {
			all = all[:opts.Limit]
			break
		}
		if page.Next == nil || *page.Next == "" {
			break
		}
		nextURL = *page.Next
	}
	return all, nil
}

// GetStatsSummary fetches reading summary totals for a year (or all_time when year == 0).
func (c *Client) GetStatsSummary(ctx context.Context, year int) (StatsSummary, error) {
	q := url.Values{}
	var endpoint string

	switch c.authMode {
	case AuthPersonalToken:
		if year > 0 {
			q.Set("period", "year")
			q.Set("year", strconv.Itoa(year))
		} else {
			q.Set("period", "all_time")
		}
		endpoint = fmt.Sprintf("%s/stats/summary?%s", c.baseURL, q.Encode())
	case AuthPublicToken:
		if c.profileID == "" {
			return StatsSummary{}, errors.New("profile_id is required for public token mode")
		}
		if year > 0 {
			q.Set("year", strconv.Itoa(year))
		}
		endpoint = fmt.Sprintf("%s/public/%s/stats", c.baseURL, url.PathEscape(c.profileID))
		if encoded := q.Encode(); encoded != "" {
			endpoint += "?" + encoded
		}
	default:
		return StatsSummary{}, fmt.Errorf("unsupported auth mode: %d", c.authMode)
	}

	var summary StatsSummary
	if err := c.getJSON(ctx, endpoint, &summary); err != nil {
		return StatsSummary{}, err
	}
	return summary, nil
}

// GetSessionsByDay fetches daily reading totals between from and to (inclusive, YYYY-MM-DD).
// Only available with a personal access token.
func (c *Client) GetSessionsByDay(ctx context.Context, from, to string) ([]DayStats, error) {
	if c.authMode != AuthPersonalToken {
		return nil, errors.New("sessions-by-day requires a personal access token")
	}
	q := url.Values{}
	q.Set("from", from)
	q.Set("to", to)
	endpoint := fmt.Sprintf("%s/stats/sessions-by-day?%s", c.baseURL, q.Encode())

	var resp SessionsByDayResponse
	if err := c.getJSON(ctx, endpoint, &resp); err != nil {
		return nil, err
	}
	return resp.Results, nil
}

// LatestSessionByBook returns the most recent session per book ID (personal token only).
// Follows cursor pagination until every requested book ID has a session or pages are exhausted.
func (c *Client) LatestSessionByBook(ctx context.Context, bookIDs []int64) (map[int64]Session, error) {
	if c.authMode != AuthPersonalToken {
		return nil, errors.New("sessions require a personal access token")
	}
	out := make(map[int64]Session, len(bookIDs))
	if len(bookIDs) == 0 {
		return out, nil
	}

	wanted := make(map[int64]struct{}, len(bookIDs))
	parts := make([]string, 0, len(bookIDs))
	for _, id := range bookIDs {
		if _, dup := wanted[id]; dup {
			continue
		}
		wanted[id] = struct{}{}
		parts = append(parts, strconv.FormatInt(id, 10))
	}

	q := url.Values{}
	q.Set("book_ids", strings.Join(parts, ","))
	q.Set("order", "-started_at")
	q.Set("limit", "100")

	nextURL := fmt.Sprintf("%s/sessions?%s", c.baseURL, q.Encode())
	for nextURL != "" && len(out) < len(wanted) {
		var resp SessionListResponse
		if err := c.getJSON(ctx, nextURL, &resp); err != nil {
			return nil, err
		}
		for _, s := range resp.Results {
			if _, ok := wanted[s.BookID]; !ok {
				continue
			}
			if _, exists := out[s.BookID]; !exists {
				out[s.BookID] = s
			}
		}
		if resp.Next == nil || *resp.Next == "" {
			break
		}
		nextURL = *resp.Next
	}
	return out, nil
}

func (c *Client) getJSON(ctx context.Context, rawURL string, dst any) error {
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
		if err != nil {
			return fmt.Errorf("build request: %w", err)
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "readwise-books-profile/0.1")

		switch c.authMode {
		case AuthPersonalToken:
			req.Header.Set("Authorization", "Token "+c.token)
		case AuthPublicToken:
			req.Header.Set("Books-Public-Token", c.token)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("http get %s: %w", rawURL, err)
		}

		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return fmt.Errorf("read response body: %w", readErr)
		}

		if resp.StatusCode == http.StatusTooManyRequests && attempt < c.maxRetries {
			wait := parseRetryAfter(resp.Header.Get("Retry-After"))
			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
			continue
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			var apiErr APIErrorResponse
			if json.Unmarshal(body, &apiErr) == nil && apiErr.Error.Message != "" {
				return fmt.Errorf("readwise api %d (%s): %s", resp.StatusCode, apiErr.Error.Code, apiErr.Error.Message)
			}
			return fmt.Errorf("readwise api %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
		}

		if err := json.Unmarshal(body, dst); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
		return nil
	}
	return errors.New("readwise api: exceeded max retries")
}

func parseRetryAfter(val string) time.Duration {
	if secs, err := strconv.Atoi(strings.TrimSpace(val)); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	return 2 * time.Second
}
