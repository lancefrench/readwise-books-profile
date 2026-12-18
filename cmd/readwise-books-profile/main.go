package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/lancefrench/readwise-books-profile/internal/readwise"
	"github.com/lancefrench/readwise-books-profile/internal/render"
)

func main() {
	var (
		mode          = flag.String("mode", envOr("INPUT_MODE", "books"), "mode: books, stats, or preview")
		demo          = flag.Bool("demo", envBool("INPUT_DEMO", false), "use built-in demo data (no Readwise token required)")
		token         = flag.String("token", firstEnv("READWISE_BOOKS_TOKEN", "INPUT_TOKEN"), "Readwise personal access token")
		publicToken   = flag.String("public-token", firstEnv("READWISE_BOOKS_PUBLIC_TOKEN", "INPUT_PUBLIC_TOKEN"), "Readwise Books public feed token")
		profileID     = flag.String("profile-id", firstEnv("READWISE_BOOKS_PROFILE_ID", "INPUT_PROFILE_ID"), "Readwise Books profile ID (required with --public-token)")
		shelf         = flag.String("shelf", envOr("INPUT_SHELF", readwise.ShelfCurrentlyReading), "shelf: currently_reading, finished, want_to_read, paused, did_not_finish, interested")
		listID        = flag.String("list-id", envOr("INPUT_LIST_ID", ""), "optional custom list ID (personal token only)")
		maxBooks      = flag.Int("max", envInt("INPUT_MAX_BOOKS", 10), "maximum number of books to display")
		layout        = flag.String("layout", envOr("INPUT_LAYOUT", "readwise-cards"), "books layout: readwise-cards, cards, list, table, or covers")
		template      = flag.String("template", envOr("INPUT_TEMPLATE", ""), "custom Markdown template for list layout")
		sortBy        = flag.String("sort", envOr("INPUT_SORT_BY", ""), "sort fields, e.g. '>progress,<title' or '>finished_reading_at'")
		progressBar   = flag.Bool("progress-bar", envBool("INPUT_PROGRESS_BAR", true), "show reading progress bars (personal token)")
		progressStyle = flag.String("progress-style", envOr("INPUT_PROGRESS_STYLE", "svg-pill"), "progress bar style: svg-pill, svg-badge, line, blocks, text")
		assetsDir     = flag.String("assets-dir", envOr("INPUT_ASSETS_DIR", ".github/readwise-assets"), "directory for generated SVG progress bar assets")
		barWidth      = flag.Int("bar-width", envInt("INPUT_BAR_WIDTH", 10), "width of Unicode progress bars")
		showPages     = flag.Bool("show-pages", envBool("INPUT_SHOW_PAGES", false), "show estimated current/total pages next to progress bar")
		showRating    = flag.Bool("show-rating", envBool("INPUT_SHOW_RATING", false), "show personal star rating")
		showReview    = flag.Bool("show-review", envBool("INPUT_SHOW_REVIEW", false), "show truncated personal review")
		showCovers    = flag.Bool("show-covers", envBool("INPUT_SHOW_COVERS", true), "show cover thumbnails in table layout")
		showSparkline = flag.Bool("show-sparkline", envBool("INPUT_SHOW_SPARKLINE", true), "show 14-day reading sparkline in stats mode")
		sparkDays     = flag.Int("sparkline-days", envInt("INPUT_SPARKLINE_DAYS", 14), "number of days in sparkline")
		year          = flag.Int("year", envInt("INPUT_YEAR", time.Now().Year()), "year for stats mode (0 = all_time)")
		readmePath    = flag.String("readme", envOr("INPUT_README_FILE_PATH", "./README.md"), "path to Markdown file to update")
		tagName       = flag.String("tag", envOr("INPUT_COMMENT_TAG_NAME", "READWISE-BOOKS"), "comment tag name (<!-- TAG:START -->)")
		outputOnly    = flag.Bool("output-only", envBool("INPUT_OUTPUT_ONLY", false), "print rendered Markdown to stdout without editing any file")
		dryRun        = flag.Bool("dry-run", envBool("INPUT_DRY_RUN", false), "alias for --output-only")
	)
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	var output string
	var err error

	switch strings.ToLower(*mode) {
	case "preview":
		output = buildPreviewMarkdown(*year)
	case "books":
		var books []readwise.Book
		var latestSessions map[int64]readwise.Session
		if *demo {
			if *shelf == readwise.ShelfFinished {
				books = readwise.DemoFinished()
			} else {
				books = readwise.DemoCurrentlyReading()
				latestSessions = readwise.DemoLatestSessions()
			}
		} else {
			client, cerr := newClient(*token, *publicToken, *profileID)
			if cerr != nil {
				fatalf("%v", cerr)
			}
			books, err = client.ListBooks(ctx, readwise.ListBooksOptions{
				Status: *shelf,
				ListID: *listID,
				Order:  defaultAPIOrder(*shelf, *publicToken != ""),
				Limit:  0,
			})
			if err != nil {
				fatalf("fetch books: %v", err)
			}
			wantSessions := *token != "" && *progressBar && len(books) > 0 &&
				(strings.EqualFold(*progressStyle, "svg-pill") || strings.EqualFold(*layout, "readwise-cards") || strings.EqualFold(*layout, "svg-cards"))
			if wantSessions {
				ids := make([]int64, 0, len(books))
				for _, b := range books {
					if b.Progress != nil {
						ids = append(ids, b.ID)
					}
				}
				if len(ids) > 0 {
					if sessions, serr := client.LatestSessionByBook(ctx, ids); serr == nil {
						latestSessions = sessions
					}
				}
			}
		}
		output = render.RenderBooks(books, render.BookRenderOptions{
			Layout:         *layout,
			Template:       *template,
			MaxBooks:       *maxBooks,
			SortBy:         *sortBy,
			ProgressBar:    *progressBar,
			ProgressStyle:  *progressStyle,
			AssetsDir:      *assetsDir,
			LatestSessions: latestSessions,
			BarWidth:       *barWidth,
			ShowPages:      *showPages,
			ShowRating:     *showRating,
			ShowReview:     *showReview,
			ShowCovers:     *showCovers,
		})
	case "stats":
		var summary readwise.StatsSummary
		var days []readwise.DayStats
		if *demo {
			summary, days = readwise.DemoStats(*year)
		} else {
			client, cerr := newClient(*token, *publicToken, *profileID)
			if cerr != nil {
				fatalf("%v", cerr)
			}
			summary, err = client.GetStatsSummary(ctx, *year)
			if err != nil {
				fatalf("fetch stats summary: %v", err)
			}
			if *token != "" {
				now := time.Now().UTC()
				from := now.AddDate(0, 0, -max(*sparkDays, 30)).Format("2006-01-02")
				to := now.Format("2006-01-02")
				days, err = client.GetSessionsByDay(ctx, from, to)
				if err != nil {
					fatalf("fetch sessions by day: %v", err)
				}
			}
		}
		output = render.RenderStats(summary, days, render.StatsRenderOptions{
			BarWidth:      *barWidth,
			ShowSparkline: *showSparkline,
			SparklineDays: *sparkDays,
		})
	default:
		fatalf("unknown --mode %q (expected books, stats, or preview)", *mode)
	}

	if *outputOnly || *dryRun || strings.EqualFold(*mode, "preview") {
		fmt.Println(output)
		return
	}

	raw, err := os.ReadFile(*readmePath)
	if err != nil {
		fatalf("read %s: %v", *readmePath, err)
	}
	updated, err := render.ReplaceSection(string(raw), *tagName, output)
	if err != nil {
		fatalf("update %s: %v", *readmePath, err)
	}
	if updated == string(raw) {
		fmt.Fprintf(os.Stderr, "no changes for tag %s in %s\n", *tagName, *readmePath)
		return
	}
	if err := os.WriteFile(*readmePath, []byte(updated), 0o644); err != nil {
		fatalf("write %s: %v", *readmePath, err)
	}
	fmt.Fprintf(os.Stderr, "updated tag %s in %s\n", *tagName, *readmePath)
}

func newClient(token, publicToken, profileID string) (*readwise.Client, error) {
	if token != "" {
		return readwise.NewPersonalClient(token), nil
	}
	if publicToken != "" {
		if profileID == "" {
			return nil, fmt.Errorf("--profile-id is required when using --public-token")
		}
		return readwise.NewPublicClient(profileID, publicToken), nil
	}
	return nil, fmt.Errorf("missing credentials: set --token (READWISE_BOOKS_TOKEN), --public-token + --profile-id, or pass --demo")
}

func defaultAPIOrder(shelf string, isPublic bool) string {
	if shelf == readwise.ShelfFinished {
		return "-finished_reading_at"
	}
	if isPublic {
		return "-started_reading_at"
	}
	return "-created"
}

func buildPreviewMarkdown(year int) string {
	current := readwise.DemoCurrentlyReading()
	sessions := readwise.DemoLatestSessions()
	finished := readwise.DemoFinished()
	summary, days := readwise.DemoStats(year)

	var sb strings.Builder
	sb.WriteString("# Readwise Books Profile — Progress Bar Styles Preview\n\n")
	sb.WriteString("Generated by `go run ./cmd/readwise-books-profile --mode preview`. Styled after [readwise.io/books](https://readwise.io/books) (warm peach-orange prior progress + vibrant orange latest-session segment).\n\n")

	sb.WriteString("## Option 1: Readwise Books Native-Style SVG Cards (`readwise-cards`) — Recommended\n\n")
	sb.WriteString("Compact 415px rounded cards (2-up on desktop so they don't bury your commit graph), automatic GitHub light & dark mode, embedded cover, large title, medium author, reading stats, and full-width two-tone Readwise orange pill bar.\n\n")
	sb.WriteString(render.RenderBooks(current, render.BookRenderOptions{
		Layout:         "readwise-cards",
		ProgressBar:    true,
		AssetsDir:      "assets/preview",
		LatestSessions: sessions,
		ShowPages:      true,
		SortBy:         ">progress",
	}))
	sb.WriteString("\n\n")

	sb.WriteString("## Option 2: Borderless HTML Cover + Pill Bar (`cards`)\n\n")
	sb.WriteString(render.RenderBooks(current, render.BookRenderOptions{
		Layout:         "cards",
		ProgressBar:    true,
		ProgressStyle:  "svg-pill",
		AssetsDir:      "assets/preview",
		LatestSessions: sessions,
		ShowPages:      true,
		SortBy:         ">progress",
	}))
	sb.WriteString("\n\n")

	sb.WriteString("## Option 2: Markdown Table (Cover + Two-Tone Progress Bar)\n\n")
	sb.WriteString(render.RenderBooks(current, render.BookRenderOptions{
		Layout:         "table",
		ShowCovers:     true,
		ProgressBar:    true,
		ProgressStyle:  "svg-pill",
		AssetsDir:      "assets/preview",
		LatestSessions: sessions,
		ShowPages:      true,
		SortBy:         ">progress",
	}))
	sb.WriteString("\n\n")

	sb.WriteString("## Option 3: Classic List + Two-Tone Progress Bar (No Covers)\n\n")
	sb.WriteString(render.RenderBooks(current, render.BookRenderOptions{
		Layout:         "list",
		ProgressBar:    true,
		ProgressStyle:  "svg-pill",
		AssetsDir:      "assets/preview",
		LatestSessions: sessions,
		ShowPages:      true,
		SortBy:         ">progress",
	}))
	sb.WriteString("\n\n")

	sb.WriteString("## Style B: Compact Readwise Orange Badge (`svg-badge`)\n\n")
	sb.WriteString(render.RenderBooks(current, render.BookRenderOptions{
		Layout:        "list",
		ProgressBar:   true,
		ProgressStyle: "svg-badge",
		AssetsDir:     "assets/preview",
		ShowPages:     true,
		SortBy:        ">progress",
	}))
	sb.WriteString("\n\n")

	sb.WriteString("## Style C: Clean Line Unicode (`line`, zero image files)\n\n")
	sb.WriteString(render.RenderBooks(current, render.BookRenderOptions{
		Layout:        "list",
		ProgressBar:   true,
		ProgressStyle: "line",
		ShowPages:     true,
		SortBy:        ">progress",
	}))
	sb.WriteString("\n\n")

	sb.WriteString("## Style D: Minimal Text Only (`text`, zero image files)\n\n")
	sb.WriteString(render.RenderBooks(current, render.BookRenderOptions{
		Layout:        "list",
		ProgressBar:   true,
		ProgressStyle: "text",
		ShowPages:     true,
		SortBy:        ">progress",
	}))
	sb.WriteString("\n\n")

	sb.WriteString("---\n\n")
	sb.WriteString("## Bonus: Recently Finished + Annual Stats\n\n")
	sb.WriteString(render.RenderBooks(finished, render.BookRenderOptions{
		Layout:     "list",
		ShowRating: true,
		ShowReview: true,
		SortBy:     ">finished_reading_at",
	}))
	sb.WriteString("\n\n")
	sb.WriteString(render.RenderStats(summary, days, render.StatsRenderOptions{
		BarWidth:      10,
		ShowSparkline: true,
		SparklineDays: 14,
	}))
	sb.WriteString("\n")
	return sb.String()
}

func firstEnv(keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return ""
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func envInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}
