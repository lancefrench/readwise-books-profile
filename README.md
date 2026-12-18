# readwise-books-profile

A zero-dependency **Go** CLI and Composite GitHub Action that updates your GitHub profile `README.md` from the [Readwise Books API v1](https://readwise.io/books_api) — no Node.js required.

See [`PREVIEW.md`](./PREVIEW.md) for live Markdown prototypes of all layouts and features.

## Quick Local Prototype (No Token Required)

```bash
# Preview all prototype layouts side-by-side
go run ./cmd/readwise-books-profile --mode preview

# Try a single layout with demo data
go run ./cmd/readwise-books-profile --demo --layout list --progress-bar --show-pages --output-only
go run ./cmd/readwise-books-profile --demo --mode stats --output-only
```

## Using with a Real Readwise Token

1. Provision a Readwise personal access token at <https://readwise.io/access_token> (recommended — enables progress bars, annual reading goals, and streaks).
   - Alternatively, mint a read-only public token at <https://readwise.io/books_api#public-tokens-manage> and pass `--public-token` + `--profile-id` (note: public feed omits `progress`, page counts, and daily sessions).
2. Test locally:
   ```bash
   READWISE_BOOKS_TOKEN=your_token go run ./cmd/readwise-books-profile --output-only --show-pages
   ```
3. Add `READWISE_BOOKS_TOKEN` as a secret in your profile repo (`lancefrench/lancefrench`), add `<!-- READWISE-BOOKS:START --><!-- READWISE-BOOKS:END -->` to your `README.md`, and add a workflow:

```yaml
name: Update Readwise Books
on:
  schedule:
    - cron: "0 */6 * * *"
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
          layout: list
          progress_bar: "true"
          show_pages: "true"
          sort_by: ">progress"
```
