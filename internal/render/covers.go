package render

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/lancefrench/readwise-books-profile/internal/readwise"
)

const (
	maxCoverBytes   = 512 * 1024
	coverWorkers    = 4
	coverReqTimeout = 10 * time.Second
)

// CoverFetcher downloads book cover thumbnails as base64 data URIs for self-contained SVGs.
type CoverFetcher struct {
	HTTPClient *http.Client
	AllowHTTP  bool // For local httptest servers only; defaults to HTTPS-only.
}

// FetchCovers downloads cover images for books concurrently using ctx.
// Failures are non-fatal: missing or invalid covers are omitted so cards fall back cleanly.
func (f *CoverFetcher) FetchCovers(ctx context.Context, books []readwise.Book) map[int64]string {
	out := make(map[int64]string, len(books))
	if len(books) == 0 {
		return out
	}

	hc := f.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: coverReqTimeout}
	}

	type job struct {
		bookID int64
		rawURL string
	}
	jobs := make(chan job)
	var mu sync.Mutex
	var wg sync.WaitGroup

	workers := min(coverWorkers, len(books))
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				if uri := f.fetchOne(ctx, hc, j.rawURL); uri != "" {
					mu.Lock()
					out[j.bookID] = uri
					mu.Unlock()
				}
			}
		}()
	}

	for _, b := range books {
		u := b.DisplayCoverURL()
		if u == "" {
			continue
		}
		select {
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return out
		case jobs <- job{bookID: b.ID, rawURL: u}:
		}
	}
	close(jobs)
	wg.Wait()
	return out
}

func (f *CoverFetcher) fetchOne(ctx context.Context, hc *http.Client, rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Host == "" {
		return ""
	}
	if parsed.Scheme != "https" && !(f.AllowHTTP && parsed.Scheme == "http") {
		return ""
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "readwise-books-profile/0.1")

	resp, err := hc.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}

	// Read maxCoverBytes+1 to detect and reject oversized/truncated images.
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxCoverBytes+1))
	if err != nil || len(data) == 0 || len(data) > maxCoverBytes {
		return ""
	}

	ct := resp.Header.Get("Content-Type")
	if ct == "" {
		ct = http.DetectContentType(data)
	}
	if semi := strings.Index(ct, ";"); semi != -1 {
		ct = strings.TrimSpace(ct[:semi])
	}
	switch ct {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
	default:
		return ""
	}
	return fmt.Sprintf("data:%s;base64,%s", ct, base64.StdEncoding.EncodeToString(data))
}
