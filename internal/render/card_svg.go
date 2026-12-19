package render

import (
	"fmt"
	"html"
	"math"
	"strings"

	"github.com/lancefrench/readwise-books-profile/internal/readwise"
)

// CardTheme defines light or dark colors for the Readwise Books SVG card.
type CardTheme struct {
	Name          string
	CardBG        string
	CardBorder    string
	TitleColor    string
	MutedColor    string
	StatValue     string
	StatIconBG    string
	StatIconFG    string
	TrackColor    string
	BaseOrange    string
	AccentOrange  string
	CoverFallback string
}

// CardOptions controls which optional metadata fields are rendered on an SVG card.
type CardOptions struct {
	ShowProgress bool
	ShowPages    bool
	ShowRating   bool
}

var (
	CardThemeLight = CardTheme{
		Name:          "light",
		CardBG:        "#ffffff",
		CardBorder:    "#e7e5e4",
		TitleColor:    "#1c1917",
		MutedColor:    "#78716c",
		StatValue:     "#1c1917",
		StatIconBG:    "#fff1e6",
		StatIconFG:    "#eb6a14",
		TrackColor:    "#ece9e4",
		BaseOrange:    "#f6ad72",
		AccentOrange:  "#eb6a14",
		CoverFallback: "#f5f2ec",
	}
	CardThemeDark = CardTheme{
		Name:          "dark",
		CardBG:        "#161b22",
		CardBorder:    "#30363d",
		TitleColor:    "#f0f6fc",
		MutedColor:    "#8b949e",
		StatValue:     "#f0f6fc",
		StatIconBG:    "#2d1f14",
		StatIconFG:    "#f07422",
		TrackColor:    "#2d333b",
		BaseOrange:    "#d98a4e",
		AccentOrange:  "#f07422",
		CoverFallback: "#21262d",
	}
)

type cardStat struct {
	Icon  string // "pages", "time", "delta", "rating"
	Value string
	Label string
}

// RenderBookCardSVG renders a compact, self-contained Readwise Books-styled SVG card for a single book.
// Sized to fit cleanly on a GitHub profile README (1-up or 2-up) without burying the commit graph.
func RenderBookCardSVG(b readwise.Book, session *readwise.Session, coverDataURI string, theme CardTheme, opts CardOptions) string {
	hasProgress := opts.ShowProgress && b.Progress != nil
	width := 415
	height := 122
	if !hasProgress {
		height = 98
	}

	title := html.EscapeString(Truncate(b.DisplayTitle(), 35))
	author := html.EscapeString(Truncate(b.DisplayAuthor(), 42))

	stats := buildCardStats(b, session, opts)

	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="%s">`,
		width, height, width, height, title)
	sb.WriteString("\n  <defs>\n")
	sb.WriteString(`    <clipPath id="cover-clip"><rect x="14" y="14" width="46" height="69" rx="5"/></clipPath>` + "\n")
	sb.WriteString("  </defs>\n")

	// Outer rounded card (no table border, subtle crisp card edge).
	fmt.Fprintf(&sb, `  <rect x="0.5" y="0.5" width="%d" height="%d" rx="12" fill="%s" stroke="%s" stroke-width="1"/>`+"\n",
		width-1, height-1, theme.CardBG, theme.CardBorder)

	// Compact cover image on left (46x69, 2:3 aspect ratio).
	if coverDataURI != "" {
		fmt.Fprintf(&sb, `  <rect x="14" y="14" width="46" height="69" rx="5" fill="%s"/>`+"\n", theme.CoverFallback)
		fmt.Fprintf(&sb, `  <image x="14" y="14" width="46" height="69" href="%s" preserveAspectRatio="xMidYMid slice" clip-path="url(#cover-clip)"/>`+"\n", coverDataURI)
		sb.WriteString(`  <rect x="14" y="14" width="46" height="69" rx="5" fill="none" stroke="#000000" stroke-opacity="0.08" stroke-width="1"/>` + "\n")
	} else {
		fmt.Fprintf(&sb, `  <rect x="14" y="14" width="46" height="69" rx="5" fill="%s" stroke="%s" stroke-width="1"/>`+"\n", theme.CoverFallback, theme.CardBorder)
		fmt.Fprintf(&sb, `  <text x="37" y="54" text-anchor="middle" font-size="20">📖</text>`+"\n")
	}

	// Title (large bold) and Author (medium muted).
	fontStack := "-apple-system,BlinkMacSystemFont,Segoe UI,Helvetica,Arial,sans-serif"
	fmt.Fprintf(&sb, `  <text x="72" y="30" fill="%s" font-family="%s" font-size="15.5" font-weight="700">%s</text>`+"\n",
		theme.TitleColor, fontStack, title)
	if author != "" {
		fmt.Fprintf(&sb, `  <text x="72" y="47" fill="%s" font-family="%s" font-size="12.5" font-weight="400">%s</text>`+"\n",
			theme.MutedColor, fontStack, author)
	}

	// Stats row (up to 3 clean columns matching Readwise Books icon + bold value + muted caption).
	colX := 72
	colStep := 108
	for i, st := range stats {
		if i >= 3 {
			break
		}
		x := colX + i*colStep
		fmt.Fprintf(&sb, `  <circle cx="%d" cy="68" r="6" fill="%s"/>`+"\n", x+6, theme.StatIconBG)
		sb.WriteString(statIconPath(st.Icon, x+6, 68, theme.StatIconFG))
		fmt.Fprintf(&sb, `  <text x="%d" y="72" fill="%s" font-family="%s" font-size="12" font-weight="700">%s</text>`+"\n",
			x+16, theme.StatValue, fontStack, html.EscapeString(st.Value))
		fmt.Fprintf(&sb, `  <text x="%d" y="84" fill="%s" font-family="%s" font-size="10" font-weight="400">%s</text>`+"\n",
			x, theme.MutedColor, fontStack, html.EscapeString(st.Label))
	}

	// Full-width Readwise Books two-tone orange pill progress bar at the bottom.
	if hasProgress {
		barX := 14.0
		barY := 98.0
		barW := 348.0
		barH := 8.0

		var sessionStart *float64
		if session != nil && session.PercentAtStart != nil {
			sessionStart = session.PercentAtStart
		}
		g := ComputeProgressGeometry(*b.Progress, sessionStart, barX, barW, barH)

		fmt.Fprintf(&sb, `  <rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" rx="4" fill="%s"/>`+"\n",
			barX, barY, barW, barH, theme.TrackColor)

		if g.HasDelta {
			fmt.Fprintf(&sb, `  <rect x="%.0f" y="%.0f" width="%.1f" height="%.0f" rx="4" fill="%s"/>`+"\n",
				barX, barY, g.TotalWidth, barH, theme.BaseOrange)
			fmt.Fprintf(&sb, `  <rect x="%.1f" y="%.0f" width="%.1f" height="%.0f" rx="4" fill="%s"/>`+"\n",
				g.DeltaX, barY, g.DeltaWidth, barH, theme.AccentOrange)
		} else if g.TotalWidth > 0 {
			fmt.Fprintf(&sb, `  <rect x="%.0f" y="%.0f" width="%.1f" height="%.0f" rx="4" fill="%s"/>`+"\n",
				barX, barY, g.TotalWidth, barH, theme.AccentOrange)
		}

		fmt.Fprintf(&sb, `  <text x="401" y="106" text-anchor="end" fill="%s" font-family="%s" font-size="11.5" font-weight="500">%d%%</text>`+"\n",
			theme.MutedColor, fontStack, g.Percent)
	}

	sb.WriteString("</svg>\n")
	return sb.String()
}

func buildCardStats(b readwise.Book, session *readwise.Session, opts CardOptions) []cardStat {
	var stats []cardStat

	// Prioritize rating first when explicitly requested so it is never crowded out.
	if opts.ShowRating && b.Rating != nil {
		stats = append(stats, cardStat{Icon: "rating", Value: fmt.Sprintf("%s / 5", FormatRating(*b.Rating)), Label: "Rating"})
	}

	if opts.ShowPages {
		if total := b.TotalPages(); total > 0 {
			if opts.ShowProgress && b.Progress != nil {
				cur := int(math.Round(math.Max(0, math.Min(1, *b.Progress)) * float64(total)))
				stats = append(stats, cardStat{Icon: "pages", Value: fmt.Sprintf("%d / %d", cur, total), Label: "Pages"})
			} else {
				stats = append(stats, cardStat{Icon: "pages", Value: fmt.Sprintf("%d", total), Label: "Pages"})
			}
		}
	}

	if session != nil && session.TotalTimeSeconds != nil && *session.TotalTimeSeconds > 0 {
		stats = append(stats, cardStat{Icon: "time", Value: FormatDuration(*session.TotalTimeSeconds), Label: "Last session"})
	} else if b.StartedReadingAt != nil {
		stats = append(stats, cardStat{Icon: "time", Value: b.StartedReadingAt.Format("Jan 2"), Label: "Started"})
	}

	if opts.ShowProgress && session != nil && session.PercentAtStart != nil && session.PercentAtEnd != nil {
		delta := int(math.Round((*session.PercentAtEnd - *session.PercentAtStart) * 100))
		if delta > 0 {
			stats = append(stats, cardStat{Icon: "delta", Value: fmt.Sprintf("+%d%%", delta), Label: "Progress"})
		}
	}

	return stats
}

func statIconPath(icon string, cx, cy int, color string) string {
	switch icon {
	case "time":
		return fmt.Sprintf(`  <path d="M%d %d v3.5 l2.5 1.5" fill="none" stroke="%s" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"/>`+"\n",
			cx, cy-3, color)
	case "delta":
		return fmt.Sprintf(`  <path d="M%d %d l3 -3 l3 3 M%d %d v6" fill="none" stroke="%s" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"/>`+"\n",
			cx-3, cy, cx, cy-3, color)
	case "rating":
		return fmt.Sprintf(`  <circle cx="%d" cy="%d" r="2.6" fill="%s"/>`+"\n", cx, cy, color)
	default: // "pages"
		return fmt.Sprintf(`  <rect x="%d" y="%.1f" width="5.5" height="7" rx="1" fill="none" stroke="%s" stroke-width="1.3"/>`+"\n",
			cx-3, float64(cy)-3.5, color)
	}
}
