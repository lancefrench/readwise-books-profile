package render

import (
	"context"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lancefrench/readwise-books-profile/internal/readwise"
)

func TestProgressBarAndRatings(t *testing.T) {
	if got := ProgressBar(0.68, 10); got != "▓▓▓▓▓▓▓░░░" {
		t.Fatalf("expected 7 filled blocks, got %q", got)
	}
	if got := FormatPercent(0.684); got != "68%" {
		t.Fatalf("expected 68%%, got %q", got)
	}
	if got := FormatRating(4.5); got != "4.5" {
		t.Fatalf("expected 4.5, got %q", got)
	}
	if got := FormatRating(5.0); got != "5" {
		t.Fatalf("expected 5, got %q", got)
	}
	if got := FormatRatingStars(4.5); got != "⭐⭐⭐⭐½" {
		t.Fatalf("expected ⭐⭐⭐⭐½, got %q", got)
	}
}

func TestStreakGapAndTruncation(t *testing.T) {
	_, days := readwise.DemoStats(2026)
	if got, truncated := CurrentStreakWithStatus(days); got != 8 || truncated {
		t.Fatalf("expected 8-day non-truncated streak, got %d (truncated=%v)", got, truncated)
	}

	// Out-of-order consecutive days spanning entire window => truncated == true.
	full := []readwise.DayStats{
		{Date: "2026-12-03", SessionCount: 1},
		{Date: "2026-12-01", SessionCount: 1},
		{Date: "2026-12-02", SessionCount: 1},
	}
	if got, truncated := CurrentStreakWithStatus(full); got != 3 || !truncated {
		t.Fatalf("expected 3-day truncated streak, got %d (truncated=%v)", got, truncated)
	}

	// Missing calendar date breaks streak.
	gapped := []readwise.DayStats{
		{Date: "2026-12-01", SessionCount: 1},
		{Date: "2026-12-03", SessionCount: 1},
	}
	if got, truncated := CurrentStreakWithStatus(gapped); got != 1 || truncated {
		t.Fatalf("expected 1-day streak after gap, got %d (truncated=%v)", got, truncated)
	}
}

func TestReplaceSection(t *testing.T) {
	input := "Hello\n<!-- READWISE-BOOKS:START -->\nold\n<!-- READWISE-BOOKS:END -->\nBye\n"
	got, err := ReplaceSection(input, "READWISE-BOOKS", "- New Book")
	if err != nil {
		t.Fatalf("ReplaceSection error: %v", err)
	}
	want := "Hello\n<!-- READWISE-BOOKS:START -->\n- New Book\n<!-- READWISE-BOOKS:END -->\nBye\n"
	if got != want {
		t.Fatalf("mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestRenderLayoutsWithDemoData(t *testing.T) {
	books := readwise.DemoCurrentlyReading()

	list := RenderBooks(books, BookRenderOptions{
		Layout:        "list",
		ProgressBar:   true,
		ProgressStyle: "blocks",
		ShowPages:     true,
		SortBy:        ">progress",
	})
	if !strings.Contains(list.Markdown, "[Mastery]") || !strings.Contains(list.Markdown, "68%") {
		t.Fatalf("unexpected list output:\n%s", list.Markdown)
	}
	if !strings.Contains(list.Markdown, "- Situated: Find the People and Places That Bring Out Your Best by Angela Duckworth") {
		t.Fatalf("expected plain title fallback for nil product:\n%s", list.Markdown)
	}

	table := RenderBooks(books, BookRenderOptions{
		Layout:        "table",
		ShowCovers:    true,
		ProgressBar:   true,
		ProgressStyle: "line",
		ShowPages:     true,
	})
	if !strings.Contains(table.Markdown, "| Cover | Book | Author | Progress |") {
		t.Fatalf("unexpected table output:\n%s", table.Markdown)
	}

	covers := RenderBooks(books, BookRenderOptions{
		Layout:      "covers",
		ProgressBar: true,
	})
	if !strings.Contains(covers.Markdown, "<table><tr>") {
		t.Fatalf("unexpected covers output:\n%s", covers.Markdown)
	}
}

func TestRenderReadwiseCardsVisibilityFlags(t *testing.T) {
	books := readwise.DemoFinished() // Has Rating=5.0, Progress=1.0, PageCount=616
	res := RenderBooks(books[:1], BookRenderOptions{
		Layout:          "readwise-cards",
		SectionName:     "FINISHED",
		AssetLinkPrefix: ".github/assets",
		ProgressBar:     false,
		ShowPages:       false,
		ShowRating:      false,
	})

	light := string(res.Assets["finished-card-4815101-light.svg"])
	if light == "" {
		t.Fatalf("expected light SVG asset, got keys: %v", res.Assets)
	}
	if err := xml.Unmarshal([]byte(light), new(any)); err != nil {
		t.Fatalf("generated SVG is not valid XML: %v", err)
	}
	if strings.Contains(light, "100%") || strings.Contains(light, "Rating") || strings.Contains(light, "Pages") {
		t.Fatalf("expected progress, rating, and pages to be hidden when flags are false:\n%s", light)
	}

	// Now enable ShowRating and ShowPages and verify they appear.
	res2 := RenderBooks(books[:1], BookRenderOptions{
		Layout:          "readwise-cards",
		SectionName:     "FINISHED",
		AssetLinkPrefix: ".github/assets",
		ProgressBar:     true,
		ShowPages:       true,
		ShowRating:      true,
	})
	light2 := string(res2.Assets["finished-card-4815101-light.svg"])
	if !strings.Contains(light2, "5 / 5") || !strings.Contains(light2, "616 / 616") || !strings.Contains(light2, "100%") {
		t.Fatalf("expected rating, pages, and progress when flags are true:\n%s", light2)
	}
}

func TestPrivateBooksExcludedAtRenderBoundary(t *testing.T) {
	books := readwise.DemoCurrentlyReading()
	books[0].IsPrivate = true

	res := RenderBooks(books, BookRenderOptions{
		Layout: "list",
	})
	if strings.Contains(res.Markdown, "Mastery") {
		t.Fatalf("private book leaked into rendered output:\n%s", res.Markdown)
	}
	if !strings.Contains(res.Markdown, "Protocols") {
		t.Fatalf("expected non-private book to remain:\n%s", res.Markdown)
	}
}

func TestSyncSectionAssetsMultiSectionAndEmptyPruning(t *testing.T) {
	dir := t.TempDir()

	// Section A writes two SVGs.
	err := SyncSectionAssets(dir, "current", map[string][]byte{
		"current-card-1-light.svg": []byte("<svg/>"),
		"current-card-2-light.svg": []byte("<svg/>"),
	})
	if err != nil {
		t.Fatalf("sync section A: %v", err)
	}

	// Section B writes one SVG in the same directory — must NOT touch Section A.
	err = SyncSectionAssets(dir, "finished", map[string][]byte{
		"finished-card-9-light.svg": []byte("<svg/>"),
	})
	if err != nil {
		t.Fatalf("sync section B: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "current-card-1-light.svg")); err != nil {
		t.Fatalf("section B clobbered section A asset: %v", err)
	}

	// Section A updates with empty assets (empty shelf) — prunes ONLY section A's files.
	if err := SyncSectionAssets(dir, "current", map[string][]byte{}); err != nil {
		t.Fatalf("sync empty section A: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "current-card-1-light.svg")); !os.IsNotExist(err) {
		t.Fatalf("expected stale section A file to be removed")
	}
	if _, err := os.Stat(filepath.Join(dir, "finished-card-9-light.svg")); err != nil {
		t.Fatalf("section B asset should remain intact: %v", err)
	}
}

func TestRelativeAssetPrefixNestedReadme(t *testing.T) {
	got := RelativeAssetPrefix("docs/reading.md", ".github/readwise-assets")
	if got != "../.github/readwise-assets" {
		t.Fatalf("expected ../.github/readwise-assets, got %q", got)
	}
	gotRoot := RelativeAssetPrefix("./README.md", ".github/readwise-assets")
	if gotRoot != ".github/readwise-assets" {
		t.Fatalf("expected .github/readwise-assets, got %q", gotRoot)
	}
}

func TestCoverFetcherOversizedAndSchemeRejection(t *testing.T) {
	big := make([]byte, maxCoverBytes+10)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		if r.URL.Path == "/big" {
			_, _ = w.Write(big)
			return
		}
		_, _ = w.Write([]byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a})
	}))
	defer srv.Close()

	okURL := srv.URL + "/ok"
	bigURL := srv.URL + "/big"
	books := []readwise.Book{
		{ID: 1, Product: &readwise.Product{CoverThumbnailURL: &okURL}},
		{ID: 2, Product: &readwise.Product{CoverThumbnailURL: &bigURL}},
	}

	// Default fetcher rejects http:// URLs.
	strict := &CoverFetcher{}
	if got := strict.FetchCovers(context.Background(), books); len(got) != 0 {
		t.Fatalf("expected http URLs to be rejected by default, got %d", len(got))
	}

	// With AllowHTTP for test server, /ok succeeds and /big (>512KB) is rejected.
	testFetcher := &CoverFetcher{AllowHTTP: true}
	got := testFetcher.FetchCovers(context.Background(), books)
	if !strings.HasPrefix(got[1], "data:image/png;base64,") {
		t.Fatalf("expected data URI for book 1, got %q", got[1])
	}
	if _, exists := got[2]; exists {
		t.Fatalf("expected oversized image for book 2 to be rejected")
	}
}
