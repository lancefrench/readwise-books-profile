package render

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
)

// ProgressBarSVG renders a sleek, dark-and-light-mode-friendly rounded pill progress bar SVG.
// When includeLabel is true, the percentage is rendered inline inside the SVG for crisp vertical alignment.
func ProgressBarSVG(fraction float64, includeLabel bool) string {
	clamped := math.Max(0, math.Min(1, fraction))
	pct := int(math.Round(clamped * 100))

	// Pick a clean accent color that reads well on both GitHub light and dark themes.
	fillColor := "#2f81f7" // GitHub blue
	if pct >= 80 {
		fillColor = "#2da44e" // GitHub green when nearly done
	}

	barWidth := 84.0
	barHeight := 8.0
	fillWidth := math.Round(clamped*barWidth*10) / 10
	if pct > 0 && fillWidth < barHeight {
		fillWidth = barHeight // Keep rounded pill shape at small percentages.
	}

	if !includeLabel {
		return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="84" height="10" viewBox="0 0 84 10" role="img" aria-label="%d%%">
  <rect x="0" y="1" width="84" height="8" rx="4" fill="#8b949e" fill-opacity="0.25"/>
  <rect x="0" y="1" width="%.1f" height="8" rx="4" fill="%s"/>
</svg>
`, pct, fillWidth, fillColor)
	}

	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="124" height="16" viewBox="0 0 124 16" role="img" aria-label="%d%%">
  <rect x="0" y="4" width="84" height="8" rx="4" fill="#8b949e" fill-opacity="0.25"/>
  <rect x="0" y="4" width="%.1f" height="8" rx="4" fill="%s"/>
  <text x="90" y="12" fill="#8b949e" font-family="-apple-system,BlinkMacSystemFont,Segoe UI,Helvetica,Arial,sans-serif" font-size="11" font-weight="600">%d%%</text>
</svg>
`, pct, fillWidth, fillColor, pct)
}

// ProgressBadgeSVG renders a compact pill badge with an integrated bottom progress track.
func ProgressBadgeSVG(fraction float64) string {
	clamped := math.Max(0, math.Min(1, fraction))
	pct := int(math.Round(clamped * 100))

	fillColor := "#2f81f7"
	if pct >= 80 {
		fillColor = "#2da44e"
	}

	totalW := 46.0
	fillW := math.Round(clamped*totalW*10) / 10
	if pct > 0 && fillW < 4 {
		fillW = 4
	}

	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="46" height="18" viewBox="0 0 46 18" role="img" aria-label="%d%%">
  <clipPath id="c"><rect width="46" height="18" rx="5"/></clipPath>
  <g clip-path="url(#c)">
    <rect width="46" height="18" fill="#8b949e" fill-opacity="0.16"/>
    <rect x="0" y="15" width="46" height="3" fill="#8b949e" fill-opacity="0.25"/>
    <rect x="0" y="15" width="%.1f" height="3" fill="%s"/>
  </g>
  <text x="23" y="11.5" text-anchor="middle" fill="#8b949e" font-family="-apple-system,BlinkMacSystemFont,Segoe UI,Helvetica,Arial,sans-serif" font-size="10.5" font-weight="600">%d%%</text>
</svg>
`, pct, fillW, fillColor, pct)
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
