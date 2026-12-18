package render

import (
	"fmt"
	"html"
	"strings"

	"github.com/lancefrench/readwise-books-profile/internal/readwise"
)

// BookRenderOptions controls how a list of books is rendered to GitHub-flavored Markdown.
type BookRenderOptions struct {
	Layout        string // "list" (default), "table", "covers"
	Template      string // Optional custom template for "list" layout
	MaxBooks      int
	SortBy        string
	ProgressBar    bool
	ProgressStyle  string // "svg-pill", "svg-badge", "line", "blocks", "text"
	AssetsDir      string // Directory where SVG assets are written (relative to repo root)
	LatestSessions map[int64]readwise.Session
	BarWidth       int
	ShowPages     bool
	ShowRating    bool
	ShowReview    bool
	ReviewMaxLen  int
	ShowCovers    bool
	EmptyFallback string
}

// RenderBooks renders books according to opts.
func RenderBooks(books []readwise.Book, opts BookRenderOptions) string {
	copied := make([]readwise.Book, len(books))
	copy(copied, books)

	if opts.SortBy != "" {
		SortBooks(copied, opts.SortBy)
	}
	if opts.MaxBooks > 0 && len(copied) > opts.MaxBooks {
		copied = copied[:opts.MaxBooks]
	}

	if len(copied) == 0 {
		if opts.EmptyFallback != "" {
			return opts.EmptyFallback
		}
		return "_Nothing here right now._"
	}

	if opts.BarWidth <= 0 {
		opts.BarWidth = 10
	}
	if opts.ReviewMaxLen <= 0 {
		opts.ReviewMaxLen = 120
	}

	switch strings.ToLower(opts.Layout) {
	case "readwise-cards", "svg-cards":
		return renderReadwiseSVGCards(copied, opts)
	case "cards":
		return renderCards(copied, opts)
	case "table":
		return renderTable(copied, opts)
	case "covers":
		return renderCovers(copied, opts)
	default:
		return renderList(copied, opts)
	}
}

func renderList(books []readwise.Book, opts BookRenderOptions) string {
	lines := make([]string, 0, len(books))
	for _, b := range books {
		if opts.Template != "" {
			lines = append(lines, applyTemplate(opts.Template, b, opts))
			continue
		}
		lines = append(lines, formatDefaultListItem(b, opts))
	}
	return strings.Join(lines, "\n")
}

func formatDefaultListItem(b readwise.Book, opts BookRenderOptions) string {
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
		extras = append(extras, formatProgressInline(b, opts))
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

func formatProgressInline(b readwise.Book, opts BookRenderOptions) string {
	frac := *b.Progress
	pct := FormatPercent(frac)
	pctInt := strings.TrimSuffix(pct, "%")
	style := strings.ToLower(strings.TrimSpace(opts.ProgressStyle))
	if style == "" {
		style = "line"
	}

	var bar string
	switch style {
	case "svg-pill":
		dir := opts.AssetsDir
		if dir == "" {
			dir = ".github/readwise-assets"
		}
		var sessionStart *float64
		if s, ok := opts.LatestSessions[b.ID]; ok && s.PercentAtStart != nil {
			sessionStart = s.PercentAtStart
		}
		filename := fmt.Sprintf("progress-%d.svg", b.ID)
		_, _ = WriteSVGFile(dir, filename, ProgressBarSVG(frac, sessionStart, true))
		bar = fmt.Sprintf(`<img src="%s/%s" alt="%s" align="absmiddle" />`, strings.TrimRight(dir, "/"), filename, pct)
	case "svg-badge":
		dir := opts.AssetsDir
		if dir == "" {
			dir = ".github/readwise-assets"
		}
		filename := fmt.Sprintf("progress-badge-%s.svg", pctInt)
		_, _ = WriteSVGFile(dir, filename, ProgressBadgeSVG(frac))
		bar = fmt.Sprintf(`<img src="%s/%s" alt="%s" align="absmiddle" />`, strings.TrimRight(dir, "/"), filename, pct)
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

func renderTable(books []readwise.Book, opts BookRenderOptions) string {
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
				cols = append(cols, formatProgressInline(b, opts))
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

func renderReadwiseSVGCards(books []readwise.Book, opts BookRenderOptions) string {
	dir := opts.AssetsDir
	if dir == "" {
		dir = ".github/readwise-assets"
	}
	dirClean := strings.TrimRight(dir, "/")

	// Remove stale card SVGs from previous runs so finished/removed books don't linger.
	_ = RemoveMatchingFiles(dir, "card-*.svg")

	items := make([]string, 0, len(books))
	for _, b := range books {
		var sess *readwise.Session
		if s, ok := opts.LatestSessions[b.ID]; ok {
			sc := s
			sess = &sc
		}
		coverData := FetchCoverDataURI(b.DisplayCoverURL())

		lightFile := fmt.Sprintf("card-%d-light.svg", b.ID)
		darkFile := fmt.Sprintf("card-%d-dark.svg", b.ID)
		_, _ = WriteSVGFile(dir, lightFile, RenderBookCardSVG(b, sess, coverData, CardThemeLight))
		_, _ = WriteSVGFile(dir, darkFile, RenderBookCardSVG(b, sess, coverData, CardThemeDark))

		alt := html.EscapeString(b.DisplayTitle())
		if author := b.DisplayAuthor(); author != "" {
			alt = html.EscapeString(b.DisplayTitle() + " by " + author)
		}

		pic := fmt.Sprintf(`<picture><source media="(prefers-color-scheme: dark)" srcset="%s/%s"><img alt="%s" src="%s/%s" width="415"></picture>`,
			dirClean, darkFile, alt, dirClean, lightFile)

		if storeURL := b.DisplayURL(); storeURL != "" {
			items = append(items, fmt.Sprintf(`<a href="%s">%s</a>`, html.EscapeString(storeURL), pic))
		} else {
			items = append(items, pic)
		}
	}
	return strings.Join(items, "\n")
}

func renderCards(books []readwise.Book, opts BookRenderOptions) string {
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
			meta = append(meta, formatProgressInline(b, opts))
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
	if streak := CurrentStreak(days); streak > 0 {
		metrics = append(metrics, fmt.Sprintf("🔥 %d-day streak", streak))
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
