package main

import (
	"fmt"
	"strings"
)

// GraficoSVG is deterministic: same demo plan, same bytes.
func GraficoSVG(p Plan) string {
	type bar struct {
		label string
		value float64
		max   float64
		color string
		unit  string
	}
	bars := []bar{
		{"Load score", float64(p.LoadScore), 100, "#c4b5fd", "/100"},
		{"Projected score", float64(p.ProjectedScore), 100, "#7dd3fc", "/100"},
		{"Delegable hours", p.DelegableHours, 20, "#f0abfc", "h"},
		{"Relief hours", p.ReliefHours, 20, "#86efac", "h"},
		{"Network hours", p.NetworkHours, 20, "#fda4af", "h"},
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="760" height="360" viewBox="0 0 760 360">` + "\n")
	b.WriteString(`<rect width="760" height="360" rx="28" fill="#171126"/>` + "\n")
	// soft cloud layers
	b.WriteString(`<g fill="#2a1f4d" opacity="0.85"><ellipse cx="130" cy="52" rx="120" ry="34"/><ellipse cx="620" cy="330" rx="170" ry="40"/><ellipse cx="700" cy="48" rx="90" ry="26"/></g>` + "\n")
	b.WriteString(`<text x="36" y="52" font-family="sans-serif" font-size="24" font-weight="700" fill="#ede9fe">ARA 1168 — Caregiver Support</text>` + "\n")
	b.WriteString(fmt.Sprintf(`<text x="36" y="78" font-family="sans-serif" font-size="14" fill="#c4b5fd">Demo week · band %s · coverage %.1f%% of delegable hours</text>`+"\n", p.Band, p.CoveragePct))
	y := 116
	for _, bar := range bars {
		w := int(bar.value / bar.max * 400)
		if w > 400 {
			w = 400
		}
		b.WriteString(fmt.Sprintf(`<text x="36" y="%d" font-family="sans-serif" font-size="14" fill="#ddd6fe">%s</text>`+"\n", y+16, bar.label))
		b.WriteString(fmt.Sprintf(`<rect x="210" y="%d" width="400" height="22" rx="11" fill="#2e2452"/>`+"\n", y))
		b.WriteString(fmt.Sprintf(`<rect x="210" y="%d" width="%d" height="22" rx="11" fill="%s"/>`+"\n", y, w, bar.color))
		b.WriteString(fmt.Sprintf(`<text x="624" y="%d" font-family="sans-serif" font-size="14" fill="#ede9fe">%.1f%s</text>`+"\n", y+16, bar.value, bar.unit))
		y += 44
	}
	b.WriteString(`<text x="36" y="342" font-family="sans-serif" font-size="12" fill="#a78bfa">Planning aid only — does not replace health or psychosocial professionals.</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
