package render

import (
	"fmt"
	"html"
	"strings"

	"github.com/lancefrench/readwise-books-profile/internal/readwise"
)

// RenderResult is the pure output of rendering a section: Markdown plus any SVG assets to persist.
type RenderResult struct {
	Markdown string
	Assets   map[string][]byte
}

// BookRenderOptions controls how a list of books is rendered to GitHub-flavored Markdown.
type BookRenderOptions struct {
	Layout          string // "readwise-cards", "cards", "list", "table", "covers"
	Template        string // Optional custom template for "list" layout
	MaxBooks        int
	SortBy          string
	ProgressBar     bool
	ProgressStyle   string // "svg-pill", "svg-badge", "line", "blocks", "text"
	SectionName     string // Comment tag name used to namespace owned SVG filenames
	AssetLinkPrefix string // Relative URL prefix used inside Markdown/HTML image tags
	LatestSessions  map[int64]readwise.Session
	CoverDataURIs   map[int64]string
	BarWidth        int
	ShowPages       bool
	ShowRating      bool
	ShowReview      bool
	ReviewMaxLen    int
	ShowCovers      bool
	EmptyFallback   string
}

// SelectBooks filters private books, sorts according to sortBy, and truncates to maxBooks.
func SelectBooks(books []readwise.Book, sortBy string, maxBooks int) []readwise.Book {
	filtered := make([]readwise.Book, 0, len(books))
	for _, b := range books {
		if b.IsPrivate {
			continue
		}
		filtered = append(filtered, b)
	}
	if sortBy != "" {
		SortBooks(filtered, sortBy)
	}
	if maxBooks > 0 && len(filtered) > maxBooks {
		filtered = filtered[:maxBooks]
	}
	return filtered
}

// RenderBooks renders books purely into Markdown and an in-memory map of SVG assets.
// It performs no filesystem writes and no network calls.
func RenderBooks(books []readwise.Book, opts BookRenderOptions) RenderResult {
	selected := SelectBooks(books, opts.SortBy, opts.MaxBooks)
	assets := make(map[string][]byte)

	if len(selected) == 0 {
		fallback := opts.EmptyFallback
		if fallback == "" {
			fallback = "_Nothing here right now._"
		}
		return RenderResult{Markdown: fallback, Assets: assets}
	}

	if opts.BarWidth <= 0 {
		opts.BarWidth = 10
	}
	if opts.ReviewMaxLen <= 0 {
		opts.ReviewMaxLen = 120
	}
	if opts.AssetLinkPrefix == "" {
		opts.AssetLinkPrefix = ".github/readwise-assets"
	}

	var md string
	switch strings.ToLower(opts.Layout) {
	case "readwise-cards", "svg-cards":
		md = renderReadwiseSVGCards(selected, opts, assets)
	case "cards":
		md = renderCards(selected, opts, assets)
	case "table":
		md = renderTable(selected, opts, assets)
	case "covers":
		md = renderCovers(selected, opts)
	default:
		md = renderList(selected, opts, assets)
	}

	return RenderResult{Markdown: md, Assets: assets}
}

func renderList(books []readwise.Book, opts BookRenderOptions, assets map[string][]byte) string {
	lines := make([]string, 0, len(books))
	for _, b := range books {
		if opts.Template != "" {
			lines = append(lines, applyTemplate(opts.Template, b, opts))
			continue
		}
		lines = append(lines, formatDefaultListItem(b, opts, assets))
	}
	return strings.Join(lines, "\n")
}

func formatDefaultListItem(b readwise.Book, opts BookRenderOptions, assets map[string][]byte) string {
	title := formatLinkedTitle(b)
	var sb strings.Builder
	sb.WriteString("- ")
	sb.WriteString(title)
	if author := b.DisplayAuthor(); author != "" {
		sb.WriteString(" by ")
		sb.WriteString(author)
	}

	var extras []string
	if opts.ProgressBar && b.Progress != nil {
		extras = append(extras, formatProgressInline(b, opts, assets))
	}
	if opts.ShowRating && b.Rating != nil {
		extras = append(extras, fmt.Sprintf("⭐️ %s/5", FormatRating(*b.Rating)))
	}

	if len(extras) > 0 {
		sb.WriteString(" — ")
		sb.WriteString(strings.Join(extras, " · "))
	}

	if opts.ShowReview && b.Review != nil && strings.TrimSpace(*b.Review) != "" {
		sb.WriteString("\n  > ")
		sb.WriteString(Truncate(*b.Review, opts.ReviewMaxLen))
	}

	return sb.String()
}

func formatProgressInline(b readwise.Book, opts BookRenderOptions, assets map[string][]byte) string {
	frac := *b.Progress
	pct := FormatPercent(frac)
	pctInt := strings.TrimSuffix(pct, "%")
	style := strings.ToLower(strings.TrimSpace(opts.ProgressStyle))
	if style == "" {
		style = "line"
	}

	slug := SectionSlug(opts.SectionName)
	linkPrefix := strings.TrimRight(opts.AssetLinkPrefix, "/")

	var bar string
	switch style {
	case "svg-pill":
		var sessionStart *float64
		if s, ok := opts.LatestSessions[b.ID]; ok && s.PercentAtStart != nil {
			sessionStart = s.PercentAtStart
		}
		filename := fmt.Sprintf("%s-progress-%d.svg", slug, b.ID)
		assets[filename] = []byte(ProgressBarSVG(frac, sessionStart, true))
		bar = fmt.Sprintf(`<img src="%s/%s" alt="%s" align="absmiddle" />`, linkPrefix, filename, pct)
	case "svg-badge":
		filename := fmt.Sprintf("%s-badge-%s.svg", slug, pctInt)
		assets[filename] = []byte(ProgressBadgeSVG(frac))
		bar = fmt.Sprintf(`<img src="%s/%s" alt="%s" align="absmiddle" />`, linkPrefix, filename, pct)
	case "text":
		bar = pct
	case "blocks":
		bar = fmt.Sprintf("`%s` %s", ProgressBarStyled(frac, opts.BarWidth, "blocks"), pct)
	default: // "line"
		bar = fmt.Sprintf("%s %s", ProgressBarStyled(frac, opts.BarWidth, "line"), pct)
	}

	if opts.ShowPages {
		if pages := FormatPages(b); pages != "" {
			bar += fmt.Sprintf(" (%s)", pages)
		}
	}
	return bar
}

func applyTemplate(tmpl string, b readwise.Book, opts BookRenderOptions) string {
	progressBar := ""
	progressPct := ""
	if b.Progress != nil {
		progressBar = ProgressBar(*b.Progress, opts.BarWidth)
		progressPct = FormatPercent(*b.Progress)
	}
	myRating := ""
	myRatingStars := ""
	if b.Rating != nil {
		myRating = FormatRating(*b.Rating)
		myRatingStars = FormatRatingStars(*b.Rating)
	}
	review := ""
	if b.Review != nil {
		review = Truncate(*b.Review, opts.ReviewMaxLen)
	}

	replacer := strings.NewReplacer(
		"$title_link", formatLinkedTitle(b),
		"$title", b.DisplayTitle(),
		"$url", b.DisplayURL(),
		"$author", b.DisplayAuthor(),
		"$published_year", b.PublishedYear(),
		"$my_rating_stars", myRatingStars,
		"$my_rating", myRating,
		"$progress_bar", progressBar,
		"$progress_pct", progressPct,
		"$pages", FormatPages(b),
		"$review", review,
		"$cover_url", b.DisplayCoverURL(),
	)
	return replacer.Replace(tmpl)
}

func renderTable(books []readwise.Book, opts BookRenderOptions, assets map[string][]byte) string {
	var headers []string
	var aligns []string

	if opts.ShowCovers {
		headers = append(headers, "Cover")
		aligns = append(aligns, ":---:")
	}
	headers = append(headers, "Book", "Author")
	aligns = append(aligns, ":---", ":---")

	if opts.ProgressBar {
		headers = append(headers, "Progress")
		aligns = append(aligns, ":---")
	}
	if opts.ShowRating {
		headers = append(headers, "Rating")
		aligns = append(aligns, ":---:")
	}

	var sb strings.Builder
	sb.WriteString("| " + strings.Join(headers, " | ") + " |\n")
	sb.WriteString("| " + strings.Join(aligns, " | ") + " |\n")

	for _, b := range books {
		var cols []string
		if opts.ShowCovers {
			if cover := b.DisplayCoverURL(); cover != "" {
				cols = append(cols, fmt.Sprintf(`<img src="%s" alt="%s" width="48" />`, html.EscapeString(cover), html.EscapeString(b.DisplayTitle())))
			} else {
				cols = append(cols, "📖")
			}
		}

		titleCell := escapePipe(formatLinkedTitle(b))
		if opts.ShowReview && b.Review != nil && strings.TrimSpace(*b.Review) != "" {
			titleCell += "<br/><sub>" + escapePipe(Truncate(*b.Review, opts.ReviewMaxLen)) + "</sub>"
		}
		cols = append(cols, titleCell)
		cols = append(cols, escapePipe(b.DisplayAuthor()))

		if opts.ProgressBar {
			if b.Progress != nil {
				cols = append(cols, formatProgressInline(b, opts, assets))
			} else {
				cols = append(cols, "—")
			}
		}

		if opts.ShowRating {
			if b.Rating != nil {
				cols = append(cols, fmt.Sprintf("⭐️ %s/5", FormatRating(*b.Rating)))
			} else {
				cols = append(cols, "—")
			}
		}

		sb.WriteString("| " + strings.Join(cols, " | ") + " |\n")
	}

	return strings.TrimRight(sb.String(), "\n")
}

func renderReadwiseSVGCards(books []readwise.Book, opts BookRenderOptions, assets map[string][]byte) string {
	slug := SectionSlug(opts.SectionName)
	linkPrefix := strings.TrimRight(opts.AssetLinkPrefix, "/")
	cardOpts := CardOptions{
		ShowProgress: opts.ProgressBar,
		ShowPages:    opts.ShowPages,
		ShowRating:   opts.ShowRating,
	}

	items := make([]string, 0, len(books))
	for _, b := range books {
		var sess *readwise.Session
		if s, ok := opts.LatestSessions[b.ID]; ok {
			sc := s
			sess = &sc
		}
		coverData := opts.CoverDataURIs[b.ID]

		lightFile := fmt.Sprintf("%s-card-%d-light.svg", slug, b.ID)
		darkFile := fmt.Sprintf("%s-card-%d-dark.svg", slug, b.ID)
		assets[lightFile] = []byte(RenderBookCardSVG(b, sess, coverData, CardThemeLight, cardOpts))
		assets[darkFile] = []byte(RenderBookCardSVG(b, sess, coverData, CardThemeDark, cardOpts))

		alt := html.EscapeString(b.DisplayTitle())
		if author := b.DisplayAuthor(); author != "" {
			alt = html.EscapeString(b.DisplayTitle() + " by " + author)
		}

		pic := fmt.Sprintf(`<picture><source media="(prefers-color-scheme: dark)" srcset="%s/%s"><img alt="%s" src="%s/%s" width="415"></picture>`,
			linkPrefix, darkFile, alt, linkPrefix, lightFile)

		if storeURL := b.DisplayURL(); storeURL != "" {
			items = append(items, fmt.Sprintf(`<a href="%s">%s</a>`, html.EscapeString(storeURL), pic))
		} else {
			items = append(items, pic)
		}
	}
	return strings.Join(items, "\n")
}

func renderCards(books []readwise.Book, opts BookRenderOptions, assets map[string][]byte) string {
	blocks := make([]string, 0, len(books))
	for _, b := range books {
		cover := b.DisplayCoverURL()
		titleEsc := html.EscapeString(b.DisplayTitle())
		storeURL := b.DisplayURL()

		var sb strings.Builder
		sb.WriteString("<p>\n")
		if cover != "" {
			img := fmt.Sprintf(`<img src="%s" alt="%s" width="42" align="left" />`, html.EscapeString(cover), titleEsc)
			if storeURL != "" {
				sb.WriteString(fmt.Sprintf(`  <a href="%s">%s</a>`, html.EscapeString(storeURL), img))
			} else {
				sb.WriteString("  " + img)
			}
			sb.WriteString("\n")
		}

		sb.WriteString("  ")
		if storeURL != "" {
			sb.WriteString(fmt.Sprintf(`<a href="%s"><b>%s</b></a>`, html.EscapeString(storeURL), titleEsc))
		} else {
			sb.WriteString(fmt.Sprintf(`<b>%s</b>`, titleEsc))
		}
		if author := b.DisplayAuthor(); author != "" {
			sb.WriteString(fmt.Sprintf(` <sub>by %s</sub>`, html.EscapeString(author)))
		}

		var meta []string
		if opts.ProgressBar && b.Progress != nil {
			meta = append(meta, formatProgressInline(b, opts, assets))
		}
		if opts.ShowRating && b.Rating != nil {
			meta = append(meta, fmt.Sprintf("⭐️ %s/5", FormatRating(*b.Rating)))
		}
		if len(meta) > 0 {
			sb.WriteString("<br/>\n  ")
			sb.WriteString(strings.Join(meta, " · "))
		}
		if opts.ShowReview && b.Review != nil && strings.TrimSpace(*b.Review) != "" {
			sb.WriteString("<br/>\n  <sub>")
			sb.WriteString(html.EscapeString(Truncate(*b.Review, opts.ReviewMaxLen)))
			sb.WriteString("</sub>")
		}
		sb.WriteString("\n</p>")
		if cover != "" {
			sb.WriteString("\n<br clear=\"left\"/>")
		}
		blocks = append(blocks, sb.String())
	}
	return strings.Join(blocks, "\n\n")
}

func renderCovers(books []readwise.Book, opts BookRenderOptions) string {
	var sb strings.Builder
	sb.WriteString("<table><tr>\n")
	for _, b := range books {
		sb.WriteString(`  <td align="center" valign="top" width="160">`)
		cover := b.DisplayCoverURL()
		titleEsc := html.EscapeString(b.DisplayTitle())
		storeURL := b.DisplayURL()

		var imgHTML string
		if cover != "" {
			imgHTML = fmt.Sprintf(`<img src="%s" alt="%s" width="100" /><br/>`, html.EscapeString(cover), titleEsc)
		} else {
			imgHTML = `<div style="height:140px;line-height:140px;font-size:40px;">📖</div>`
		}

		if storeURL != "" {
			sb.WriteString(fmt.Sprintf(`<a href="%s">%s<b>%s</b></a>`, html.EscapeString(storeURL), imgHTML, titleEsc))
		} else {
			sb.WriteString(fmt.Sprintf(`%s<b>%s</b>`, imgHTML, titleEsc))
		}

		if author := b.DisplayAuthor(); author != "" {
			sb.WriteString(fmt.Sprintf(`<br/><sub>%s</sub>`, html.EscapeString(author)))
		}
		if opts.ProgressBar && b.Progress != nil {
			sb.WriteString(fmt.Sprintf(`<br/><code>%s</code> %s`, ProgressBar(*b.Progress, opts.BarWidth), FormatPercent(*b.Progress)))
		}
		if opts.ShowRating && b.Rating != nil {
			sb.WriteString(fmt.Sprintf(`<br/>⭐️ %s/5`, FormatRating(*b.Rating)))
		}
		sb.WriteString("</td>\n")
	}
	sb.WriteString("</tr></table>")
	return sb.String()
}

// StatsRenderOptions controls how the reading stats banner is rendered.
type StatsRenderOptions struct {
	BarWidth      int
	ShowSparkline bool
	SparklineDays int
}

// RenderStats renders a compact reading stats summary with optional goal bar, streak, and sparkline.
func RenderStats(summary readwise.StatsSummary, days []readwise.DayStats, opts StatsRenderOptions) string {
	if opts.BarWidth <= 0 {
		opts.BarWidth = 10
	}
	if opts.SparklineDays <= 0 {
		opts.SparklineDays = 14
	}

	var lines []string

	label := "All-Time Reading"
	if summary.Year != nil {
		label = fmt.Sprintf("%d Reading Goal", *summary.Year)
	}

	if summary.TargetBooksRead != nil && *summary.TargetBooksRead > 0 {
		frac := float64(summary.BooksFinished) / float64(*summary.TargetBooksRead)
		lines = append(lines, fmt.Sprintf("**%s:** `%s` %d/%d books (%s)",
			label,
			ProgressBar(frac, opts.BarWidth),
			summary.BooksFinished,
			*summary.TargetBooksRead,
			FormatPercent(frac),
		))
	} else {
		lines = append(lines, fmt.Sprintf("**%s:** %d books finished", label, summary.BooksFinished))
	}

	var metrics []string
	if summary.TotalTimeSeconds > 0 {
		metrics = append(metrics, fmt.Sprintf("⏱️ %s read", FormatDuration(summary.TotalTimeSeconds)))
	}
	if summary.ReadingDays > 0 {
		metrics = append(metrics, fmt.Sprintf("📅 %d reading days", summary.ReadingDays))
	}
	if streak, truncated := CurrentStreakWithStatus(days); streak > 0 {
		suffix := ""
		if truncated {
			suffix = "+"
		}
		metrics = append(metrics, fmt.Sprintf("🔥 %d%s-day streak", streak, suffix))
	}
	if opts.ShowSparkline && len(days) > 0 {
		metrics = append(metrics, fmt.Sprintf("Last %dd: `%s`", min(opts.SparklineDays, len(days)), Sparkline(days, opts.SparklineDays)))
	}

	if len(metrics) > 0 {
		lines = append(lines, strings.Join(metrics, " · "))
	}

	return strings.Join(lines, "  \n")
}

func formatLinkedTitle(b readwise.Book) string {
	title := b.DisplayTitle()
	if u := b.DisplayURL(); u != "" {
		return fmt.Sprintf("[%s](%s)", title, u)
	}
	return title
}

func escapePipe(s string) string {
	return strings.ReplaceAll(s, "|", `\|`)
}
