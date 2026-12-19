package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDryRunDoesNotModifyFilesystem(t *testing.T) {
	tmp := t.TempDir()
	readme := filepath.Join(tmp, "README.md")
	assets := filepath.Join(tmp, "assets")
	if err := os.MkdirAll(assets, 0o755); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(assets, "readwise-books-card-999-light.svg")
	if err := os.WriteFile(sentinel, []byte("<svg>keep</svg>"), 0o644); err != nil {
		t.Fatal(err)
	}
	origReadme := "<!-- READWISE-BOOKS:START -->\nold\n<!-- READWISE-BOOKS:END -->\n"
	if err := os.WriteFile(readme, []byte(origReadme), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	err := run(context.Background(), config{
		mode:        "books",
		demo:        true,
		shelf:       "currently_reading",
		layout:      "readwise-cards",
		progressBar: true,
		assetsDir:   assets,
		readmePath:  readme,
		tagName:     "READWISE-BOOKS",
		dryRun:      true,
	}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("dry-run failed: %v", err)
	}
	if !strings.Contains(stdout.String(), "readwise-books-card-") {
		t.Fatalf("expected rendered output on stdout, got:\n%s", stdout.String())
	}

	// Sentinel must still exist and README must be untouched.
	if _, err := os.Stat(sentinel); err != nil {
		t.Fatalf("dry-run deleted existing asset: %v", err)
	}
	entries, _ := os.ReadDir(assets)
	if len(entries) != 1 {
		t.Fatalf("dry-run created extra files in assets dir: %d entries", len(entries))
	}
	afterReadme, _ := os.ReadFile(readme)
	if string(afterReadme) != origReadme {
		t.Fatalf("dry-run modified README")
	}
}

func TestMissingMarkersDoesNotModifyExistingAssets(t *testing.T) {
	tmp := t.TempDir()
	readme := filepath.Join(tmp, "README.md")
	assets := filepath.Join(tmp, "assets")
	if err := os.MkdirAll(assets, 0o755); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(assets, "readwise-books-card-999-light.svg")
	if err := os.WriteFile(sentinel, []byte("<svg>keep</svg>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(readme, []byte("# No markers here\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	err := run(context.Background(), config{
		mode:        "books",
		demo:        true,
		layout:      "readwise-cards",
		progressBar: true,
		assetsDir:   assets,
		readmePath:  readme,
		tagName:     "READWISE-BOOKS",
	}, &stdout, &stderr)
	if err == nil {
		t.Fatalf("expected error for missing markers")
	}
	if _, statErr := os.Stat(sentinel); statErr != nil {
		t.Fatalf("existing asset was deleted despite marker validation failure: %v", statErr)
	}
}

func TestConflictingTokensRejected(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run(context.Background(), config{
		mode:        "books",
		token:       "pat",
		publicToken: "pub",
		profileID:   "123",
		outputOnly:  true,
	}, &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "conflicting credentials") {
		t.Fatalf("expected conflicting credentials error, got %v", err)
	}
}
