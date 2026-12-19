package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/lancefrench/readwise-books-profile/internal/readwise"
	"github.com/lancefrench/readwise-books-profile/internal/render"
)

const readwiseAPIVersion = "Readwise Books API v1 (Experimental)"

// Set at build time via -ldflags "-X main.version=v0.1.0".
var version = "dev"

type config struct {
	mode          string
	demo          bool
	token         string
	publicToken   string
	profileID     string
	shelf         string
	listID        string
	maxBooks      int
	layout        string
	template      string
	sortBy        string
	progressBar   bool
	progressStyle string
	assetsDir     string
	barWidth      int
	showPages     bool
	showRating    bool
	showReview    bool
	showCovers    bool
	showSparkline bool
	sparkDays     int
	year          int
	readmePath    string
	tagName       string
	outputOnly    bool
	dryRun        bool
}

func main() {
	var cfg config
	flag.StringVar(&cfg.mode, "mode", envOr("INPUT_MODE", "books"), "mode: books, stats, or preview")
	flag.BoolVar(&cfg.demo, "demo", envBool("INPUT_DEMO", false), "use built-in demo data (no Readwise token required)")
	flag.StringVar(&cfg.token, "token", firstEnv("READWISE_BOOKS_TOKEN", "INPUT_TOKEN"), "Readwise personal access token")
	flag.StringVar(&cfg.publicToken, "public-token", firstEnv("READWISE_BOOKS_PUBLIC_TOKEN", "INPUT_PUBLIC_TOKEN"), "Readwise Books public feed token")
	flag.StringVar(&cfg.profileID, "profile-id", firstEnv("READWISE_BOOKS_PROFILE_ID", "INPUT_PROFILE_ID"), "Readwise Books profile ID (required with --public-token)")
	flag.StringVar(&cfg.shelf, "shelf", envOr("INPUT_SHELF", readwise.ShelfCurrentlyReading), "shelf: currently_reading, finished, want_to_read, paused, did_not_finish, interested")
	flag.StringVar(&cfg.listID, "list-id", envOr("INPUT_LIST_ID", ""), "optional custom list ID (personal token only)")
	flag.IntVar(&cfg.maxBooks, "max", envInt("INPUT_MAX_BOOKS", 10), "maximum number of books to display")
	flag.StringVar(&cfg.layout, "layout", envOr("INPUT_LAYOUT", "readwise-cards"), "books layout: readwise-cards, cards, list, table, or covers")
	flag.StringVar(&cfg.template, "template", envOr("INPUT_TEMPLATE", ""), "custom Markdown template for list layout")
	flag.StringVar(&cfg.sortBy, "sort", envOr("INPUT_SORT_BY", ""), "sort fields, e.g. '>progress,<title' or '>finished_reading_at'")
	flag.BoolVar(&cfg.progressBar, "progress-bar", envBool("INPUT_PROGRESS_BAR", true), "show reading progress bars (personal token)")
	flag.StringVar(&cfg.progressStyle, "progress-style", envOr("INPUT_PROGRESS_STYLE", "svg-pill"), "progress bar style: svg-pill, svg-badge, line, blocks, text")
	flag.StringVar(&cfg.assetsDir, "assets-dir", envOr("INPUT_ASSETS_DIR", ".github/readwise-assets"), "directory for generated SVG progress bar assets")
	flag.IntVar(&cfg.barWidth, "bar-width", envInt("INPUT_BAR_WIDTH", 10), "width of Unicode progress bars")
	flag.BoolVar(&cfg.showPages, "show-pages", envBool("INPUT_SHOW_PAGES", false), "show estimated current/total pages next to progress bar")
	flag.BoolVar(&cfg.showRating, "show-rating", envBool("INPUT_SHOW_RATING", false), "show personal star rating")
	flag.BoolVar(&cfg.showReview, "show-review", envBool("INPUT_SHOW_REVIEW", false), "show truncated personal review")
	flag.BoolVar(&cfg.showCovers, "show-covers", envBool("INPUT_SHOW_COVERS", true), "show cover thumbnails in table layout")
	flag.BoolVar(&cfg.showSparkline, "show-sparkline", envBool("INPUT_SHOW_SPARKLINE", true), "show 14-day reading sparkline in stats mode")
	flag.IntVar(&cfg.sparkDays, "sparkline-days", envInt("INPUT_SPARKLINE_DAYS", 14), "number of days in sparkline")
	flag.IntVar(&cfg.year, "year", envInt("INPUT_YEAR", time.Now().Year()), "year for stats mode (0 = all_time)")
	flag.StringVar(&cfg.readmePath, "readme", envOr("INPUT_README_FILE_PATH", "./README.md"), "path to Markdown file to update")
	flag.StringVar(&cfg.tagName, "tag", envOr("INPUT_COMMENT_TAG_NAME", "READWISE-BOOKS"), "comment tag name (<!-- TAG:START -->)")
	flag.BoolVar(&cfg.outputOnly, "output-only", envBool("INPUT_OUTPUT_ONLY", false), "print rendered Markdown to stdout without editing any file")
	flag.BoolVar(&cfg.dryRun, "dry-run", envBool("INPUT_DRY_RUN", false), "alias for --output-only")
	showVersion := flag.Bool("version", false, "print version and supported Readwise Books API version")
	flag.Parse()

	if *showVersion {
		fmt.Printf("readwise-books-profile %s (%s)\n", version, readwiseAPIVersion)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if err := run(ctx, cfg, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cfg config, stdout, stderr io.Writer) error {
	mode := strings.ToLower(strings.TrimSpace(cfg.mode))
	isReadOnly := cfg.outputOnly || cfg.dryRun

	if mode == "preview" {
		md, assets := buildPreview(ctx, cfg.year, "assets/preview")
		if !isReadOnly {
			if err := render.SyncSectionAssets("assets/preview", "preview", assets); err != nil {
				return fmt.Errorf("write preview assets: %w", err)
			}
		}
		_, err := fmt.Fprintln(stdout, md)
		return err
	}

	// Validate target README and markers BEFORE doing any writes or pruning (H4).
	var rawReadme string
	if !isReadOnly {
		b, err := os.ReadFile(cfg.readmePath)
		if err != nil {
			return fmt.Errorf("read %s: %w", cfg.readmePath, err)
		}
		rawReadme = string(b)
		if _, err := render.ReplaceSection(rawReadme, cfg.tagName, ""); err != nil {
			return fmt.Errorf("validate markers in %s: %w", cfg.readmePath, err)
		}
	}

	var result render.RenderResult

	switch mode {
	case "books":
		var books []readwise.Book
		var latestSessions map[int64]readwise.Session
		var err error

		if cfg.demo {
			if cfg.shelf == readwise.ShelfFinished {
				books = readwise.DemoFinished()
			} else {
				books = readwise.DemoCurrentlyReading()
				latestSessions = readwise.DemoLatestSessions()
			}
			books = render.SelectBooks(books, cfg.sortBy, cfg.maxBooks)
		} else {
			client, authMode, cerr := newClient(cfg.token, cfg.publicToken, cfg.profileID)
			if cerr != nil {
				return cerr
			}
			// Only cap API fetch when no client-side sort is requested (M3).
			apiLimit := 0
			if strings.TrimSpace(cfg.sortBy) == "" && cfg.maxBooks > 0 {
				apiLimit = cfg.maxBooks
			}
			books, err = client.ListBooks(ctx, readwise.ListBooksOptions{
				Status: cfg.shelf,
				ListID: cfg.listID,
				Order:  defaultAPIOrder(cfg.shelf, authMode),
				Limit:  apiLimit,
			})
			if err != nil {
				return fmt.Errorf("fetch books: %w", err)
			}
			// Select displayed books BEFORE fetching sessions and covers (M3).
			books = render.SelectBooks(books, cfg.sortBy, cfg.maxBooks)

			layoutLower := strings.ToLower(cfg.layout)
			wantSessions := authMode == readwise.AuthPersonalToken && cfg.progressBar && len(books) > 0 &&
				(strings.EqualFold(cfg.progressStyle, "svg-pill") || layoutLower == "readwise-cards" || layoutLower == "svg-cards")
			if wantSessions {
				ids := make([]int64, 0, len(books))
				for _, b := range books {
					if b.Progress != nil {
						ids = append(ids, b.ID)
					}
				}
				if len(ids) > 0 {
					sessions, serr := client.LatestSessionByBook(ctx, ids)
					if serr != nil {
						fmt.Fprintf(stderr, "warning: could not fetch latest sessions (falling back to single-tone progress): %v\n", serr)
					} else {
						latestSessions = sessions
					}
				}
			}
		}

		var coverURIs map[int64]string
		layoutLower := strings.ToLower(cfg.layout)
		if (layoutLower == "readwise-cards" || layoutLower == "svg-cards") && len(books) > 0 {
			fetcher := &render.CoverFetcher{}
			coverURIs = fetcher.FetchCovers(ctx, books)
		}

		linkPrefix := render.RelativeAssetPrefix(cfg.readmePath, cfg.assetsDir)
		result = render.RenderBooks(books, render.BookRenderOptions{
			Layout:          cfg.layout,
			Template:        cfg.template,
			MaxBooks:        cfg.maxBooks,
			SortBy:          cfg.sortBy,
			ProgressBar:     cfg.progressBar,
			ProgressStyle:   cfg.progressStyle,
			SectionName:     cfg.tagName,
			AssetLinkPrefix: linkPrefix,
			LatestSessions:  latestSessions,
			CoverDataURIs:   coverURIs,
			BarWidth:        cfg.barWidth,
			ShowPages:       cfg.showPages,
			ShowRating:      cfg.showRating,
			ShowReview:      cfg.showReview,
			ShowCovers:      cfg.showCovers,
		})

	case "stats":
		var summary readwise.StatsSummary
		var days []readwise.DayStats
		var err error

		if cfg.demo {
			summary, days = readwise.DemoStats(cfg.year)
		} else {
			client, authMode, cerr := newClient(cfg.token, cfg.publicToken, cfg.profileID)
			if cerr != nil {
				return cerr
			}
			summary, err = client.GetStatsSummary(ctx, cfg.year)
			if err != nil {
				return fmt.Errorf("fetch stats summary: %w", err)
			}
			if authMode == readwise.AuthPersonalToken {
				// Fetch a full 365-day window (1 API call) so streaks aren't truncated at 31 days (M8).
				now := time.Now().UTC()
				from := now.AddDate(0, 0, -364).Format("2006-01-02")
				to := now.Format("2006-01-02")
				days, err = client.GetSessionsByDay(ctx, from, to)
				if err != nil {
					return fmt.Errorf("fetch sessions by day: %w", err)
				}
			}
		}
		result = render.RenderResult{
			Markdown: render.RenderStats(summary, days, render.StatsRenderOptions{
				BarWidth:      cfg.barWidth,
				ShowSparkline: cfg.showSparkline,
				SparklineDays: cfg.sparkDays,
			}),
		}

	default:
		return fmt.Errorf("unknown --mode %q (expected books, stats, or preview)", cfg.mode)
	}

	// Strictly read-only in --dry-run / --output-only mode (H1).
	if isReadOnly {
		_, err := fmt.Fprintln(stdout, result.Markdown)
		return err
	}

	// Compute updated README before mutating disk.
	updated, err := render.ReplaceSection(rawReadme, cfg.tagName, result.Markdown)
	if err != nil {
		return fmt.Errorf("update %s: %w", cfg.readmePath, err)
	}

	// Persist section-owned SVG assets (and prune stale assets owned by this section).
	if mode == "books" {
		slug := render.SectionSlug(cfg.tagName)
		if err := render.SyncSectionAssets(cfg.assetsDir, slug, result.Assets); err != nil {
			return fmt.Errorf("sync assets in %s: %w", cfg.assetsDir, err)
		}
	}

	if updated == rawReadme {
		fmt.Fprintf(stderr, "no changes for tag %s in %s\n", cfg.tagName, cfg.readmePath)
		return nil
	}
	if err := render.WriteFileAtomic(cfg.readmePath, []byte(updated), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", cfg.readmePath, err)
	}
	fmt.Fprintf(stderr, "updated tag %s in %s\n", cfg.tagName, cfg.readmePath)
	return nil
}

func newClient(token, publicToken, profileID string) (*readwise.Client, readwise.AuthMode, error) {
	if token != "" && publicToken != "" {
		return nil, 0, errors.New("conflicting credentials: specify either --token (personal) or --public-token (public feed), not both")
	}
	if token != "" {
		return readwise.NewPersonalClient(token), readwise.AuthPersonalToken, nil
	}
	if publicToken != "" {
		if profileID == "" {
			return nil, 0, errors.New("--profile-id is required when using --public-token")
		}
		return readwise.NewPublicClient(profileID, publicToken), readwise.AuthPublicToken, nil
	}
	return nil, 0, errors.New("missing credentials: set --token (READWISE_BOOKS_TOKEN), --public-token + --profile-id, or pass --demo")
}

func defaultAPIOrder(shelf string, authMode readwise.AuthMode) string {
	if shelf == readwise.ShelfFinished {
		return "-finished_reading_at"
	}
	if authMode == readwise.AuthPublicToken {
		return "-started_reading_at"
	}
	return "-created"
}

func buildPreview(ctx context.Context, year int, assetsDir string) (string, map[string][]byte) {
	current := readwise.DemoCurrentlyReading()
	sessions := readwise.DemoLatestSessions()
	finished := readwise.DemoFinished()
	summary, days := readwise.DemoStats(year)

	fetcher := &render.CoverFetcher{}
	coverURIs := fetcher.FetchCovers(ctx, current)

	allAssets := make(map[string][]byte)
	mergeAssets := func(res render.RenderResult) string {
		for k, v := range res.Assets {
			allAssets[k] = v
		}
		return res.Markdown
	}

	var sb strings.Builder
	sb.WriteString("# Readwise Books Profile — Prototype Preview\n\n")
	sb.WriteString("Generated by `go run ./cmd/readwise-books-profile --mode preview`. Styled after [readwise.io/books](https://readwise.io/books) (warm peach-orange prior progress + vibrant orange latest-session segment).\n\n")

	sb.WriteString("## Option 1: Readwise Books Native-Style SVG Cards (`readwise-cards`) — Recommended\n\n")
	sb.WriteString("Compact 415px rounded cards (2-up on desktop so they don't bury your commit graph), automatic GitHub light & dark mode, embedded cover, large title, medium author, reading stats, and full-width two-tone Readwise orange pill bar.\n\n")
	sb.WriteString(mergeAssets(render.RenderBooks(current, render.BookRenderOptions{
		Layout:          "readwise-cards",
		ProgressBar:     true,
		SectionName:     "preview",
		AssetLinkPrefix: assetsDir,
		LatestSessions:  sessions,
		CoverDataURIs:   coverURIs,
		ShowPages:       true,
		SortBy:          ">progress",
	})))
	sb.WriteString("\n\n")

	sb.WriteString("## Option 2: Borderless HTML Cover + Pill Bar (`cards`)\n\n")
	sb.WriteString(mergeAssets(render.RenderBooks(current, render.BookRenderOptions{
		Layout:          "cards",
		ProgressBar:     true,
		ProgressStyle:   "svg-pill",
		SectionName:     "preview",
		AssetLinkPrefix: assetsDir,
		LatestSessions:  sessions,
		ShowPages:       true,
		SortBy:          ">progress",
	})))
	sb.WriteString("\n\n")

	sb.WriteString("## Option 3: Markdown Table (Cover + Two-Tone Progress Bar)\n\n")
	sb.WriteString(mergeAssets(render.RenderBooks(current, render.BookRenderOptions{
		Layout:          "table",
		ShowCovers:      true,
		ProgressBar:     true,
		ProgressStyle:   "svg-pill",
		SectionName:     "preview",
		AssetLinkPrefix: assetsDir,
		LatestSessions:  sessions,
		ShowPages:       true,
		SortBy:          ">progress",
	})))
	sb.WriteString("\n\n")

	sb.WriteString("## Option 4: Classic List + Two-Tone Progress Bar (No Covers)\n\n")
	sb.WriteString(mergeAssets(render.RenderBooks(current, render.BookRenderOptions{
		Layout:          "list",
		ProgressBar:     true,
		ProgressStyle:   "svg-pill",
		SectionName:     "preview",
		AssetLinkPrefix: assetsDir,
		LatestSessions:  sessions,
		ShowPages:       true,
		SortBy:          ">progress",
	})))
	sb.WriteString("\n\n")

	sb.WriteString("## Option 5: Compact Readwise Orange Badge (`svg-badge`)\n\n")
	sb.WriteString(mergeAssets(render.RenderBooks(current, render.BookRenderOptions{
		Layout:          "list",
		ProgressBar:     true,
		ProgressStyle:   "svg-badge",
		SectionName:     "preview",
		AssetLinkPrefix: assetsDir,
		ShowPages:       true,
		SortBy:          ">progress",
	})))
	sb.WriteString("\n\n")

	sb.WriteString("## Option 6: Clean Line Unicode (`line`, zero image files)\n\n")
	sb.WriteString(mergeAssets(render.RenderBooks(current, render.BookRenderOptions{
		Layout:        "list",
		ProgressBar:   true,
		ProgressStyle: "line",
		ShowPages:     true,
		SortBy:        ">progress",
	})))
	sb.WriteString("\n\n")

	sb.WriteString("## Option 7: Minimal Text Only (`text`, zero image files)\n\n")
	sb.WriteString(mergeAssets(render.RenderBooks(current, render.BookRenderOptions{
		Layout:        "list",
		ProgressBar:   true,
		ProgressStyle: "text",
		ShowPages:     true,
		SortBy:        ">progress",
	})))
	sb.WriteString("\n\n")

	sb.WriteString("---\n\n")
	sb.WriteString("## Bonus: Recently Finished + Annual Stats\n\n")
	sb.WriteString(mergeAssets(render.RenderBooks(finished, render.BookRenderOptions{
		Layout:     "list",
		ShowRating: true,
		ShowReview: true,
		SortBy:     ">finished_reading_at",
	})))
	sb.WriteString("\n\n")
	sb.WriteString(render.RenderStats(summary, days, render.StatsRenderOptions{
		BarWidth:      10,
		ShowSparkline: true,
		SparklineDays: 14,
	}))
	sb.WriteString("\n")
	return sb.String(), allAssets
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
