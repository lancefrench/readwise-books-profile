# Readwise Books Profile Workflow

Automatically update your GitHub profile `README.md` with what you're currently reading (or recently finished) from the [Readwise Books API v1](https://readwise.io/books_api) — written in pure **Go** with zero third-party or Node.js dependencies.

<a href="https://readwise.io/books/9780670024964/"><picture><source media="(prefers-color-scheme: dark)" srcset="assets/preview/preview-card-4815162-dark.svg"><img alt="Mastery by Robert Greene" src="assets/preview/preview-card-4815162-light.svg" width="415"></picture></a>
<a href="https://readwise.io/books/9781668032152/"><picture><source media="(prefers-color-scheme: dark)" srcset="assets/preview/preview-card-4815163-dark.svg"><img alt="Protocols by Andrew D. Huberman" src="assets/preview/preview-card-4815163-light.svg" width="415"></picture></a>

See [`PREVIEW.md`](./PREVIEW.md) for all layouts (Readwise-style SVG cards, borderless covers, Markdown table, classic list, recently finished, and annual reading stats).

## Why?

GitHub profile reading lists used to rely on Goodreads (such as [`zwacky/goodreads-profile-workflow`](https://github.com/zwacky/goodreads-profile-workflow)), but **Goodreads deprecated its public developer API on December 8, 2020** — stopping new developer keys, retiring legacy endpoints, and eventually redirecting `goodreads.com/api` to their homepage (see the [Goodreads Developers API Deprecation thread](https://www.goodreads.com/topic/show/21788520-api-deprecation)).

With [Readwise Books](https://readwise.io/books) exposing a clean REST API (including reading progress, book covers, and session deltas), this action brings automated "what I'm reading" profile updates back — with automatic GitHub Light & Dark mode.

## Readwise API Compatibility

- **Target API:** [Readwise Books API v1](https://readwise.io/books_api) (`https://readwise.io/books/api/v1`) — currently marked **Experimental** by Readwise and subject to upstream changes without notice.
- **Verified:** December 2026
- **Endpoints used:**
  - Personal access token mode: `GET /books`, `GET /sessions`, `GET /stats/summary`, `GET /stats/sessions-by-day`
  - Public feed token mode: `GET /public/{profile_id}/books`, `GET /public/{profile_id}/stats`
- **Versioning:** Releases stay in `v0.x` while Readwise Books API v1 remains experimental. Pin a specific release tag (e.g. `@v0.1.0`) in your workflow for stability.

---

## How to use

1. Go to your GitHub profile repository (e.g. `<username>/<username>`).
2. Add a reading section to your **README.md** with `<!-- READWISE-BOOKS:START -->` and `<!-- READWISE-BOOKS:END -->` comment markers. The workflow will replace everything between those comments:

   ```markdown
   ### 📚 I'm currently reading
   <!-- READWISE-BOOKS:START -->
   <!-- READWISE-BOOKS:END -->
   ```

3. Get your Readwise access token from <https://readwise.io/access_token> and save it in your repository under **Settings → Secrets and variables → Actions → New repository secret** named `READWISE_BOOKS_TOKEN`.
   - *Optional read-only alternative:* You can mint a [Readwise Books public token](https://readwise.io/books_api#public-tokens-manage) and pass `public_token` + `profile_id` instead of `token` (note that the public feed does not include reading progress bars, page counts, or daily sessions).
   - Private books are **excluded by default** (`is_private=false`).

4. Create a file named `.github/workflows/readwise-books.yml` with the following contents:

   ```yaml
   name: Update Readwise Books
   on:
     schedule:
       # Run every 4 hours
       - cron: "0 */4 * * *"
     # Allow running manually from the Actions tab
     workflow_dispatch:

   permissions:
     contents: write

   jobs:
     update-readme:
       name: Update README with Readwise Books
       runs-on: ubuntu-latest
       steps:
         - uses: actions/checkout@v4
         - uses: lancefrench/readwise-books-profile@v0.1.0
           with:
             token: ${{ secrets.READWISE_BOOKS_TOKEN }}
             shelf: currently_reading
             layout: readwise-cards
             progress_bar: "true"
             show_pages: "true"
             sort_by: ">progress"
             max_books: "6"
   ```

5. Commit and wait for the schedule to run — or trigger it immediately from your repository's **Actions → Update Readwise Books → Run workflow**.

---

## Inputs

All inputs can be configured under `steps[*].with` in your workflow YAML:

| Option | Default Value | Description | Required |
| --- | --- | --- | --- |
| `token` | `""` | Readwise personal access token from `readwise.io/access_token`. Recommended — enables progress bars, session deltas, page counts, goals, and streaks. | Yes *(unless using `public_token`)* |
| `public_token` | `""` | Readwise Books read-only public feed token. Alternative to `token` (no progress bars or daily sessions). | No |
| `profile_id` | `""` | Your Readwise Books `profile_id` (required when using `public_token`). | No |
| `mode` | `"books"` | `"books"` to render a shelf/list, or `"stats"` to render your annual reading goal, hours read, streak, and sparkline. | No |
| `shelf` | `"currently_reading"` | Shelf to fetch: `currently_reading`, `finished`, `want_to_read`, `paused`, `did_not_finish`, or `interested`. | No |
| `list_id` | `""` | Optional custom Readwise Books list ID (personal token only). | No |
| `max_books` | `"10"` | Maximum number of books to display. | No |
| `layout` | `"readwise-cards"` | Rendering layout: `readwise-cards` (compact light/dark SVG cards), `cards` (borderless HTML cover + pill bar), `list`, `table`, or `covers`. | No |
| `template` | `""` | Custom Markdown template for `list` layout. **Supported variables:** `$title`, `$title_link`, `$url`, `$author`, `$published_year`, `$my_rating`, `$my_rating_stars`, `$progress_bar`, `$progress_pct`, `$pages`, `$review`, `$cover_url`. | No |
| `sort_by` | `""` | Comma-separated sort fields prefixed with `>` (descending) or `<` (ascending), e.g. `">progress,<title"` or `">finished_reading_at"`. **Supported fields:** `progress`, `rating`, `started_reading_at`, `finished_reading_at`, `created`, `updated`, `title`, `author`. | No |
| `progress_bar` | `"true"` | Show reading progress bars (requires `token`). | No |
| `progress_style` | `"svg-pill"` | Progress bar style for `list`/`table`/`cards` layouts: `svg-pill`, `svg-badge`, `line`, `blocks`, or `text`. | No |
| `assets_dir` | `".github/readwise-assets"` | Directory in your repo where generated SVG cards/progress bars are saved (stale `card-*.svg` files are pruned automatically). | No |
| `show_pages` | `"false"` | Show estimated current/total pages next to progress. | No |
| `show_rating` | `"false"` | Show your personal star rating (`0.25`–`5`). | No |
| `show_review` | `"false"` | Show a truncated snippet of your personal review. | No |
| `show_covers` | `"true"` | Show cover thumbnails in `table` layout. | No |
| `show_sparkline` | `"true"` | Show a 14-day reading activity sparkline in `stats` mode. | No |
| `readme_file_path` | `"./README.md"` | Path to the Markdown file to update. | No |
| `comment_tag_name` | `"READWISE-BOOKS"` | Overrides the comment marker name (`<!-- TAG:START -->` / `<!-- TAG:END -->`) so you can run multiple sections in one README. | No |
| `commit_changes` | `"true"` | Automatically commit and push changes when the README or SVG assets change. | No |
| `commit_message` | `"Update reading list from Readwise Books"` | Commit message used when `commit_changes` is `"true"`. | No |

---

## Multiple sections in one README

Use `comment_tag_name` to run the action multiple times in the same job (set `commit_changes: "false"` on earlier steps and `"true"` on the last step):

```yaml
- uses: lancefrench/readwise-books-profile@v0.1.0
  with:
    token: ${{ secrets.READWISE_BOOKS_TOKEN }}
    shelf: currently_reading
    layout: readwise-cards
    comment_tag_name: "READWISE-CURRENT"
    commit_changes: "false"

- uses: lancefrench/readwise-books-profile@v0.1.0
  with:
    token: ${{ secrets.READWISE_BOOKS_TOKEN }}
    shelf: finished
    layout: list
    show_rating: "true"
    sort_by: ">finished_reading_at"
    max_books: "5"
    comment_tag_name: "READWISE-FINISHED"
    commit_changes: "true"
```

---

## Running locally (CLI & Demo mode)

No token is required to preview layouts locally:

```bash
# Preview all layouts side-by-side with mock data
go run ./cmd/readwise-books-profile --mode preview

# Test against your real Readwise Books library without modifying any file
READWISE_BOOKS_TOKEN=your_token go run ./cmd/readwise-books-profile --layout list --show-pages --output-only
```
