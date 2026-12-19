package render

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// SectionSlug converts a comment tag name (e.g. "READWISE-BOOKS") into a safe filename prefix ("readwise-books").
func SectionSlug(tagName string) string {
	var sb strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(tagName)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			sb.WriteRune(r)
			lastDash = false
		} else if !lastDash && sb.Len() > 0 {
			sb.WriteByte('-')
			lastDash = true
		}
	}
	out := strings.TrimRight(sb.String(), "-")
	if out == "" {
		return "readwise-books"
	}
	return out
}

// RelativeAssetPrefix computes the forward-slash URL prefix from readmePath's directory to assetsDir.
func RelativeAssetPrefix(readmePath, assetsDir string) string {
	if assetsDir == "" {
		assetsDir = ".github/readwise-assets"
	}
	if readmePath == "" {
		return strings.TrimRight(filepath.ToSlash(filepath.Clean(assetsDir)), "/")
	}
	readmeDir := filepath.Dir(filepath.Clean(readmePath))
	rel, err := filepath.Rel(readmeDir, filepath.Clean(assetsDir))
	if err != nil {
		return strings.TrimRight(filepath.ToSlash(filepath.Clean(assetsDir)), "/")
	}
	return strings.TrimRight(filepath.ToSlash(rel), "/")
}

// WriteFileAtomic writes data to path via a temporary file in the same directory and renames it into place.
func WriteFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create dir %s: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp file in %s: %w", dir, err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp file for %s: %w", path, err)
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod temp file for %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file for %s: %w", path, err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("rename %s -> %s: %w", tmpName, path, err)
	}
	cleanup = false
	return nil
}

// SyncSectionAssets writes all expected assets for a section and removes stale assets owned by that section.
// Assets belonging to other sections (different slug prefix) are never touched.
func SyncSectionAssets(dir, sectionSlug string, assets map[string][]byte) error {
	if len(assets) > 0 {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create assets dir %s: %w", dir, err)
		}
	}

	for name, content := range assets {
		full := filepath.Join(dir, name)
		if err := WriteFileAtomic(full, content, 0o644); err != nil {
			return fmt.Errorf("write asset %s: %w", name, err)
		}
	}

	// Prune only stale SVG files owned by this section (prefix: "<sectionSlug>-").
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read assets dir %s: %w", dir, err)
	}
	prefix := sectionSlug + "-"
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, ".svg") {
			continue
		}
		if _, keep := assets[name]; keep {
			continue
		}
		full := filepath.Join(dir, name)
		if err := os.Remove(full); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("remove stale asset %s: %w", name, err)
		}
	}
	return nil
}
