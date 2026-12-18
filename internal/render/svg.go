package render

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

// Readwise Books brand palette (matches https://readwise.io/books progress bars).
const (
	rwTrackColor  = "#9a958e" // Warm neutral track (used at 0.25 opacity for light + dark mode)
	rwBaseOrange  = "#f6ad72" // Warm peach-orange for prior progress
	rwAccentOrange = "#eb6a14" // Vibrant Readwise Books orange for latest session gain / active tip
	rwTextColor   = "#8b857e" // Muted warm gray percentage label
)

// ProgressBarSVG renders a Readwise Books-styled rounded pill progress bar SVG.
// If sessionStart is provided and < fraction, it renders the signature two-tone bar
// (warm peach-orange prior progress + vibrant orange latest-session segment), matching readwise.io/books.
func ProgressBarSVG(fraction float64, sessionStart *float64, includeLabel bool) string {
	clamped := math.Max(0, math.Min(1, fraction))
	pct := int(math.Round(clamped * 100))

	barWidth := 96.0
	barHeight := 8.0
	y := 4.0
	if !includeLabel {
		y = 1.0
	}

	totalFill := math.Round(clamped*barWidth*10) / 10
	if pct > 0 && totalFill < barHeight {
		totalFill = barHeight
	}

	// Build fill segments.
	var fills strings.Builder
	hasDelta := sessionStart != nil && *sessionStart >= 0 && *sessionStart < clamped
	if hasDelta {
		startClamped := math.Max(0, math.Min(clamped, *sessionStart))
		startX := math.Round(startClamped*barWidth*10) / 10
		deltaW := math.Round((totalFill-startX)*10) / 10
		if deltaW < barHeight {
			deltaW = barHeight
			if startX+deltaW > barWidth {
				startX = barWidth - deltaW
			}
			if totalFill < startX+deltaW {
				totalFill = startX + deltaW
			}
		}
		// Base peach-orange fill up to current progress, topped by vibrant orange latest-session pill.
		fmt.Fprintf(&fills, `  <rect x="0" y="%.0f" width="%.1f" height="%.0f" rx="4" fill="%s"/>`+"\n", y, totalFill, barHeight, rwBaseOrange)
		fmt.Fprintf(&fills, `  <rect x="%.1f" y="%.0f" width="%.1f" height="%.0f" rx="4" fill="%s"/>`+"\n", startX, y, deltaW, barHeight, rwAccentOrange)
	} else if totalFill > 0 {
		// Single-tone warm Readwise orange gradient when no session delta is available.
		fmt.Fprintf(&fills, `  <defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="0"><stop offset="0%%" stop-color="%s"/><stop offset="100%%" stop-color="%s"/></linearGradient></defs>`+"\n", rwBaseOrange, rwAccentOrange)
		fmt.Fprintf(&fills, `  <rect x="0" y="%.0f" width="%.1f" height="%.0f" rx="4" fill="url(#g)"/>`+"\n", y, totalFill, barHeight)
	}

	if !includeLabel {
		return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="96" height="10" viewBox="0 0 96 10" role="img" aria-label="%d%%">
  <rect x="0" y="1" width="96" height="8" rx="4" fill="%s" fill-opacity="0.25"/>
%s</svg>
`, pct, rwTrackColor, fills.String())
	}

	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="136" height="16" viewBox="0 0 136 16" role="img" aria-label="%d%%">
  <rect x="0" y="4" width="96" height="8" rx="4" fill="%s" fill-opacity="0.25"/>
%s  <text x="103" y="12" fill="%s" font-family="-apple-system,BlinkMacSystemFont,Segoe UI,Helvetica,Arial,sans-serif" font-size="11.5" font-weight="500">%d%%</text>
</svg>
`, pct, rwTrackColor, fills.String(), rwTextColor, pct)
}

// ProgressBadgeSVG renders a compact pill badge with a Readwise Books warm-orange bottom track.
func ProgressBadgeSVG(fraction float64) string {
	clamped := math.Max(0, math.Min(1, fraction))
	pct := int(math.Round(clamped * 100))

	totalW := 46.0
	fillW := math.Round(clamped*totalW*10) / 10
	if pct > 0 && fillW < 4 {
		fillW = 4
	}

	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="46" height="18" viewBox="0 0 46 18" role="img" aria-label="%d%%">
  <clipPath id="c"><rect width="46" height="18" rx="5"/></clipPath>
  <g clip-path="url(#c)">
    <rect width="46" height="18" fill="%s" fill-opacity="0.16"/>
    <rect x="0" y="15" width="46" height="3" fill="%s" fill-opacity="0.25"/>
    <rect x="0" y="15" width="%.1f" height="3" fill="%s"/>
  </g>
  <text x="23" y="11.5" text-anchor="middle" fill="%s" font-family="-apple-system,BlinkMacSystemFont,Segoe UI,Helvetica,Arial,sans-serif" font-size="10.5" font-weight="600">%d%%</text>
</svg>
`, pct, rwTrackColor, rwTrackColor, fillW, rwAccentOrange, rwTextColor, pct)
}

// WriteSVGFile writes an SVG string to dir/filename, creating dir if needed.
func WriteSVGFile(dir, filename, content string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	full := filepath.Join(dir, filename)
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		return "", err
	}
	return full, nil
}

// RemoveMatchingFiles removes files matching a glob pattern inside dir.
func RemoveMatchingFiles(dir, pattern string) error {
	matches, err := filepath.Glob(filepath.Join(dir, pattern))
	if err != nil {
		return err
	}
	for _, m := range matches {
		_ = os.Remove(m)
	}
	return nil
}
