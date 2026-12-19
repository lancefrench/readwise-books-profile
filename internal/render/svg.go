package render

import (
	"fmt"
	"math"
	"strings"
)

// Readwise Books brand palette (matches https://readwise.io/books progress bars).
const (
	rwTrackColor   = "#9a958e" // Warm neutral track (used at 0.25 opacity for light + dark mode)
	rwBaseOrange   = "#f6ad72" // Warm peach-orange for prior progress
	rwAccentOrange = "#eb6a14" // Vibrant Readwise Books orange for latest session gain / active tip
	rwTextColor    = "#8b857e" // Muted warm gray percentage label
)

// ProgressGeometry holds pure pixel geometry for a single- or two-tone progress pill.
type ProgressGeometry struct {
	Percent    int
	TotalWidth float64
	HasDelta   bool
	DeltaX     float64
	DeltaWidth float64
}

// ComputeProgressGeometry calculates pill bar fill widths without extending past the true endpoint.
func ComputeProgressGeometry(fraction float64, sessionStart *float64, barX, barWidth, barHeight float64) ProgressGeometry {
	clamped := math.Max(0, math.Min(1, fraction))
	pct := int(math.Round(clamped * 100))

	totalFill := math.Round(clamped*barWidth*10) / 10
	if pct > 0 && totalFill < barHeight {
		totalFill = barHeight
	}

	g := ProgressGeometry{
		Percent:    pct,
		TotalWidth: totalFill,
	}

	if sessionStart != nil && *sessionStart >= 0 && *sessionStart < clamped {
		startClamped := math.Max(0, math.Min(clamped, *sessionStart))
		endX := barX + totalFill
		deltaStartX := math.Round((barX+startClamped*barWidth)*10) / 10
		deltaW := math.Round((endX-deltaStartX)*10) / 10
		if deltaW < barHeight {
			deltaW = math.Min(barHeight, totalFill)
			deltaStartX = math.Round((endX-deltaW)*10) / 10
		}
		if deltaW > 0 {
			g.HasDelta = true
			g.DeltaX = deltaStartX
			g.DeltaWidth = deltaW
		}
	}

	return g
}

// ProgressBarSVG renders a Readwise Books-styled rounded pill progress bar SVG.
// If sessionStart is provided and < fraction, it renders the signature two-tone bar
// (warm peach-orange prior progress + vibrant orange latest-session segment), matching readwise.io/books.
func ProgressBarSVG(fraction float64, sessionStart *float64, includeLabel bool) string {
	barWidth := 96.0
	barHeight := 8.0
	y := 4.0
	if !includeLabel {
		y = 1.0
	}

	g := ComputeProgressGeometry(fraction, sessionStart, 0, barWidth, barHeight)

	var fills strings.Builder
	if g.HasDelta {
		fmt.Fprintf(&fills, `  <rect x="0" y="%.0f" width="%.1f" height="%.0f" rx="4" fill="%s"/>`+"\n", y, g.TotalWidth, barHeight, rwBaseOrange)
		fmt.Fprintf(&fills, `  <rect x="%.1f" y="%.0f" width="%.1f" height="%.0f" rx="4" fill="%s"/>`+"\n", g.DeltaX, y, g.DeltaWidth, barHeight, rwAccentOrange)
	} else if g.TotalWidth > 0 {
		fmt.Fprintf(&fills, `  <defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="0"><stop offset="0%%" stop-color="%s"/><stop offset="100%%" stop-color="%s"/></linearGradient></defs>`+"\n", rwBaseOrange, rwAccentOrange)
		fmt.Fprintf(&fills, `  <rect x="0" y="%.0f" width="%.1f" height="%.0f" rx="4" fill="url(#g)"/>`+"\n", y, g.TotalWidth, barHeight)
	}

	if !includeLabel {
		return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="96" height="10" viewBox="0 0 96 10" role="img" aria-label="%d%%">
  <rect x="0" y="1" width="96" height="8" rx="4" fill="%s" fill-opacity="0.25"/>
%s</svg>
`, g.Percent, rwTrackColor, fills.String())
	}

	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="136" height="16" viewBox="0 0 136 16" role="img" aria-label="%d%%">
  <rect x="0" y="4" width="96" height="8" rx="4" fill="%s" fill-opacity="0.25"/>
%s  <text x="103" y="12" fill="%s" font-family="-apple-system,BlinkMacSystemFont,Segoe UI,Helvetica,Arial,sans-serif" font-size="11.5" font-weight="500">%d%%</text>
</svg>
`, g.Percent, rwTrackColor, fills.String(), rwTextColor, g.Percent)
}

// ProgressBadgeSVG renders a compact pill badge with a Readwise Books warm-orange bottom track.
func ProgressBadgeSVG(fraction float64) string {
	g := ComputeProgressGeometry(fraction, nil, 0, 46.0, 4.0)

	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="46" height="18" viewBox="0 0 46 18" role="img" aria-label="%d%%">
  <clipPath id="c"><rect width="46" height="18" rx="5"/></clipPath>
  <g clip-path="url(#c)">
    <rect width="46" height="18" fill="%s" fill-opacity="0.16"/>
    <rect x="0" y="15" width="46" height="3" fill="%s" fill-opacity="0.25"/>
    <rect x="0" y="15" width="%.1f" height="3" fill="%s"/>
  </g>
  <text x="23" y="11.5" text-anchor="middle" fill="%s" font-family="-apple-system,BlinkMacSystemFont,Segoe UI,Helvetica,Arial,sans-serif" font-size="10.5" font-weight="600">%d%%</text>
</svg>
`, g.Percent, rwTrackColor, rwTrackColor, g.TotalWidth, rwAccentOrange, rwTextColor, g.Percent)
}
