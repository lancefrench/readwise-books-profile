package render

import (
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

func TestStreakAndSparkline(t *testing.T) {
	_, days := readwise.DemoStats(2026)
	if got := CurrentStreak(days); got != 8 {
		t.Fatalf("expected 8-day streak, got %d", got)
	}
	spark := Sparkline(days, 14)
	if len([]rune(spark)) != 14 {
		t.Fatalf("expected 14 runes in sparkline, got %d (%q)", len([]rune(spark)), spark)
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
		Layout:      "list",
		ProgressBar: true,
		ShowPages:   true,
		SortBy:      ">progress",
	})
	if !strings.Contains(list, "[Mastery]") || !strings.Contains(list, "68%") {
		t.Fatalf("unexpected list output:\n%s", list)
	}
	// Verify unmatched product (Situated) renders without broken link.
	if !strings.Contains(list, "- Situated: Find the People and Places That Bring Out Your Best by Angela Duckworth") {
		t.Fatalf("expected plain title fallback for nil product:\n%s", list)
	}

	table := RenderBooks(books, BookRenderOptions{
		Layout:      "table",
		ShowCovers:  true,
		ProgressBar: true,
		ShowPages:   true,
	})
	if !strings.Contains(table, "| Cover | Book | Author | Progress |") {
		t.Fatalf("unexpected table output:\n%s", table)
	}

	covers := RenderBooks(books, BookRenderOptions{
		Layout:      "covers",
		ProgressBar: true,
	})
	if !strings.Contains(covers, "<table><tr>") {
		t.Fatalf("unexpected covers output:\n%s", covers)
	}
}
