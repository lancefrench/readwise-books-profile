package render

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/lancefrench/readwise-books-profile/internal/readwise"
)

// ProgressBar renders a Unicode progress bar for a fraction in [0, 1].
func ProgressBar(fraction float64, width int) string {
	return ProgressBarStyled(fraction, width, "blocks")
}

// ProgressBarStyled renders a Unicode progress bar in the given style ("blocks" or "line").
func ProgressBarStyled(fraction float64, width int, style string) string {
	if width <= 0 {
		width = 10
	}
	clamped := math.Max(0, math.Min(1, fraction))
	filled := int(math.Round(clamped * float64(width)))
	switch style {
	case "line":
		return strings.Repeat("━", filled) + strings.Repeat("─", width-filled)
	default:
		return strings.Repeat("▓", filled) + strings.Repeat("░", width-filled)
	}
}

// FormatPercent formats a [0, 1] fraction as an integer percentage like "68%".
func FormatPercent(fraction float64) string {
	clamped := math.Max(0, math.Min(1, fraction))
	return fmt.Sprintf("%d%%", int(math.Round(clamped*100)))
}

// FormatPages estimates current page / total pages when both progress and total pages exist.
func FormatPages(b readwise.Book) string {
	total := b.TotalPages()
	if total <= 0 {
		return ""
	}
	if b.Progress != nil {
		current := int(math.Round(math.Max(0, math.Min(1, *b.Progress)) * float64(total)))
		return fmt.Sprintf("%d/%dp", current, total)
	}
	return fmt.Sprintf("%dp", total)
}

// FormatRating formats a numeric rating cleanly (e.g. 5 -> "5", 4.5 -> "4.5", 4.25 -> "4.25").
func FormatRating(rating float64) string {
	s := fmt.Sprintf("%.2f", rating)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	return s
}

// FormatRatingStars renders a rating (0.25-5.0) as stars with an optional half-star indicator.
func FormatRatingStars(rating float64) string {
	clamped := math.Max(0, math.Min(5, rating))
	full := int(math.Floor(clamped))
	rem := clamped - float64(full)
	out := strings.Repeat("⭐", full)
	if rem >= 0.75 {
		out += "⭐"
	} else if rem >= 0.25 {
		out += "½"
	}
	return out
}

// FormatDuration formats seconds into a compact human string like "170h 14m".
func FormatDuration(seconds int) string {
	if seconds <= 0 {
		return "0m"
	}
	hours := seconds / 3600
	mins := (seconds % 3600) / 60
	if hours > 0 && mins > 0 {
		return fmt.Sprintf("%dh %dm", hours, mins)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh", hours)
	}
	return fmt.Sprintf("%dm", mins)
}

// CurrentStreak returns the number of consecutive calendar days with reading sessions ending at the latest day.
func CurrentStreak(days []readwise.DayStats) int {
	streak, _ := CurrentStreakWithStatus(days)
	return streak
}

// CurrentStreakWithStatus sorts days by Date, checks consecutive calendar dates, and reports
// whether the streak reached the very first day in the provided window (truncated == true).
func CurrentStreakWithStatus(days []readwise.DayStats) (int, bool) {
	if len(days) == 0 {
		return 0, false
	}
	sorted := make([]readwise.DayStats, len(days))
	copy(sorted, days)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].Date < sorted[j].Date
	})

	i := len(sorted) - 1
	if sorted[i].SessionCount == 0 && i > 0 && sorted[i-1].SessionCount > 0 {
		// Allow today to have 0 sessions so far if yesterday was consecutive.
		if isConsecutiveDate(sorted[i-1].Date, sorted[i].Date) {
			i--
		} else {
			return 0, false
		}
	}
	if sorted[i].SessionCount <= 0 {
		return 0, false
	}

	streak := 1
	for i > 0 {
		if sorted[i-1].SessionCount <= 0 {
			break
		}
		if !isConsecutiveDate(sorted[i-1].Date, sorted[i].Date) {
			break
		}
		streak++
		i--
	}
	truncated := i == 0 && len(sorted) > 1
	return streak, truncated
}

func isConsecutiveDate(prevDate, nextDate string) bool {
	p, err1 := time.Parse("2006-01-02", prevDate)
	n, err2 := time.Parse("2006-01-02", nextDate)
	if err1 != nil || err2 != nil {
		return true
	}
	return p.AddDate(0, 0, 1).Equal(n)
}

// Sparkline renders daily reading time as a Unicode sparkline (e.g. "▃·▅▂··▄▆▃▅█▆▃▅").
func Sparkline(days []readwise.DayStats, maxDays int) string {
	if len(days) == 0 {
		return ""
	}
	slice := days
	if maxDays > 0 && len(slice) > maxDays {
		slice = slice[len(slice)-maxDays:]
	}

	maxSec := 0
	for _, d := range slice {
		if d.TotalTimeSeconds > maxSec {
			maxSec = d.TotalTimeSeconds
		}
	}

	blocks := []rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}
	var b strings.Builder
	for _, d := range slice {
		if d.TotalTimeSeconds <= 0 || maxSec == 0 {
			b.WriteRune('·')
			continue
		}
		idx := int(math.Round(float64(d.TotalTimeSeconds) / float64(maxSec) * float64(len(blocks)-1)))
		if idx < 0 {
			idx = 0
		}
		if idx >= len(blocks) {
			idx = len(blocks) - 1
		}
		b.WriteRune(blocks[idx])
	}
	return b.String()
}

// Truncate shortens text to maxLen runes, appending "…" if truncated.
func Truncate(s string, maxLen int) string {
	s = strings.Join(strings.Fields(s), " ")
	runes := []rune(s)
	if maxLen <= 0 || len(runes) <= maxLen {
		return s
	}
	return strings.TrimSpace(string(runes[:maxLen-1])) + "…"
}

// SortBooks sorts a slice of books in-place using comma-separated directives like ">progress,<title".
// Prefix ">" means descending (default), "<" means ascending.
func SortBooks(books []readwise.Book, spec string) {
	spec = strings.TrimSpace(spec)
	if spec == "" || len(books) <= 1 {
		return
	}
	parts := strings.Split(spec, ",")
	type rule struct {
		field string
		desc  bool
	}
	var rules []rule
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		desc := true
		switch p[0] {
		case '>':
			desc = true
			p = p[1:]
		case '<':
			desc = false
			p = p[1:]
		}
		rules = append(rules, rule{field: strings.ToLower(strings.TrimSpace(p)), desc: desc})
	}
	if len(rules) == 0 {
		return
	}

	sort.SliceStable(books, func(i, j int) bool {
		for _, r := range rules {
			cmp := compareBooks(books[i], books[j], r.field)
			if cmp != 0 {
				if r.desc {
					return cmp > 0
				}
				return cmp < 0
			}
		}
		return false
	})
}

func compareBooks(a, b readwise.Book, field string) int {
	switch field {
	case "title":
		return strings.Compare(strings.ToLower(a.DisplayTitle()), strings.ToLower(b.DisplayTitle()))
	case "author":
		return strings.Compare(strings.ToLower(a.DisplayAuthor()), strings.ToLower(b.DisplayAuthor()))
	case "progress":
		return compareFloatPtr(a.Progress, b.Progress)
	case "rating", "user_rating":
		return compareFloatPtr(a.Rating, b.Rating)
	case "started_reading_at":
		return compareTimePtr(a.StartedReadingAt, b.StartedReadingAt)
	case "finished_reading_at", "user_read_at":
		return compareTimePtr(a.FinishedReadingAt, b.FinishedReadingAt)
	case "created", "user_date_added":
		return compareTimePtr(a.Created, b.Created)
	case "updated":
		return compareTimePtr(a.Updated, b.Updated)
	default:
		return 0
	}
}

func compareFloatPtr(a, b *float64) int {
	av := -1.0
	if a != nil {
		av = *a
	}
	bv := -1.0
	if b != nil {
		bv = *b
	}
	if av < bv {
		return -1
	}
	if av > bv {
		return 1
	}
	return 0
}

func compareTimePtr(a, b *time.Time) int {
	var av, bv int64
	if a != nil {
		av = a.UnixNano()
	}
	if b != nil {
		bv = b.UnixNano()
	}
	if av < bv {
		return -1
	}
	if av > bv {
		return 1
	}
	return 0
}
