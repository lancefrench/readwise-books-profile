package readwise

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestListBooksPersonalPaginationAndPrivacy(t *testing.T) {
	var calls atomic.Int32
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		if got := r.Header.Get("Authorization"); got != "Token secret-pat" {
			t.Fatalf("expected Authorization header, got %q", got)
		}
		if r.URL.Path != "/books" {
			t.Fatalf("unexpected path %q", r.URL.Path)
		}
		if r.URL.Query().Get("is_private") != "false" {
			t.Fatalf("expected is_private=false, got %q", r.URL.Query().Get("is_private"))
		}

		w.Header().Set("Content-Type", "application/json")
		if n == 1 {
			next := srv.URL + "/books?is_private=false&cursor=page2"
			_ = json.NewEncoder(w).Encode(BookListResponse{
				Results: []Book{{ID: 1, Title: ptr("Book One"), Status: ShelfCurrentlyReading}},
				Next:    &next,
			})
			return
		}
		_ = json.NewEncoder(w).Encode(BookListResponse{
			Results: []Book{{ID: 2, Title: ptr("Book Two"), Status: ShelfCurrentlyReading}},
			Next:    nil,
		})
	}))
	defer srv.Close()

	client := NewPersonalClient("secret-pat", WithBaseURL(srv.URL))
	books, err := client.ListBooks(context.Background(), ListBooksOptions{
		Status: ShelfCurrentlyReading,
	})
	if err != nil {
		t.Fatalf("ListBooks error: %v", err)
	}
	if len(books) != 2 {
		t.Fatalf("expected 2 books, got %d", len(books))
	}
	if books[0].DisplayTitle() != "Book One" || books[1].DisplayTitle() != "Book Two" {
		t.Fatalf("unexpected titles: %+v", books)
	}
}

func TestListBooksPublicTokenHeader(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Books-Public-Token"); got != "bwpub_abc" {
			t.Fatalf("expected Books-Public-Token header, got %q", got)
		}
		if got := r.Header.Get("Authorization"); got != "" {
			t.Fatalf("did not expect Authorization header on public feed, got %q", got)
		}
		if r.URL.Path != "/public/4815/books" {
			t.Fatalf("unexpected path %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(BookListResponse{
			Results: []Book{{ID: 99, Title: ptr("Public Book"), Status: ShelfFinished}},
		})
	}))
	defer srv.Close()

	client := NewPublicClient("4815", "bwpub_abc", WithBaseURL(srv.URL))
	books, err := client.ListBooks(context.Background(), ListBooksOptions{
		Status: ShelfFinished,
		Year:   2026,
	})
	if err != nil {
		t.Fatalf("ListBooks error: %v", err)
	}
	if len(books) != 1 || books[0].ID != 99 {
		t.Fatalf("unexpected books: %+v", books)
	}
}

func TestRateLimitRetry(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"code":"rate_limited","message":"slow down"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(StatsSummary{
			Period:        "year",
			BooksFinished: 12,
		})
	}))
	defer srv.Close()

	client := NewPersonalClient("secret", WithBaseURL(srv.URL))
	summary, err := client.GetStatsSummary(context.Background(), 2026)
	if err != nil {
		t.Fatalf("GetStatsSummary error: %v", err)
	}
	if summary.BooksFinished != 12 {
		t.Fatalf("expected 12 books finished, got %d", summary.BooksFinished)
	}
	if attempts.Load() != 2 {
		t.Fatalf("expected 2 attempts, got %d", attempts.Load())
	}
}
