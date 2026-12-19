# readwise-books-profile

A zero-dependency **Go** CLI and Composite GitHub Action that updates your GitHub profile `README.md` from the [Readwise Books API v1](https://readwise.io/books_api) — no Node.js required.

## Why?

GitHub profile reading lists used to rely on Goodreads (e.g. [`zwacky/goodreads-profile-workflow`](https://github.com/zwacky/goodreads-profile-workflow)), but **Goodreads deprecated its public developer API on December 8, 2020** — stopping new developer keys, retiring legacy endpoints, and eventually redirecting `goodreads.com/api` to their homepage (see the [Goodreads Developers API Deprecation thread](https://www.goodreads.com/topic/show/21788520-api-deprecation)).

With [Readwise Books](https://readwise.io/books) exposing a clean REST API (including reading progress, book covers, and session deltas), this project brings automated "what I'm reading" profile updates back — styled after Readwise Books cards with automatic GitHub Light & Dark mode, built as a single zero-dependency Go binary.

See [`PREVIEW.md`](./PREVIEW.md) for live Markdown prototypes of all layouts and features.

## Quick Local Prototype (No Token Required)

```bash
# Preview all prototype layouts side-by-side
go run ./cmd/readwise-books-profile --mode preview

# Try a single layout with demo data
go run ./cmd/readwise-books-profile --demo --layout readwise-cards --output-only
go run ./cmd/readwise-books-profile --demo --mode stats --output-only
```

## Using with a Real Readwise Token

1. Provision a Readwise personal access token at <https://readwise.io/access_token> (recommended — enables progress bars, session deltas, annual reading goals, and streaks).
   - Alternatively, mint a read-only public token at <https://readwise.io/books_api#public-tokens-manage> and pass `--public-token` + `--profile-id` (note: the public feed omits `progress`, page counts, and daily sessions).
2. Test locally:
   ```bash
   READWISE_BOOKS_TOKEN=your_token go run ./cmd/readwise-books-profile --output-only --show-pages
   ```
3. Add `READWISE_BOOKS_TOKEN` as a secret in your profile repo, add `<!-- READWISE-BOOKS:START --><!-- READWISE-BOOKS:END -->` to your `README.md`, and add a workflow:

```yaml
name: Update Readwise Books
on:
  schedule:
    - cron: "0 */4 * * *"
  workflow_dispatch:

permissions:
  contents: write

jobs:
  update-readme:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: lancefrench/readwise-books-profile@main
        with:
          token: ${{ secrets.READWISE_BOOKS_TOKEN }}
          shelf: currently_reading
          layout: readwise-cards
          progress_bar: "true"
          show_pages: "true"
          sort_by: ">progress"
          max_books: "6"
          comment_tag_name: "READWISE-BOOKS"
          assets_dir: ".github/readwise-assets"
```
