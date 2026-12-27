package charts

import (
	"fmt"
	"math"
	"strings"
)

// ScatterPoint represents a single (X, Y, R) bubble/scatter datum.
type ScatterPoint struct {
	X     float64
	Y     float64
	R     float64 // Optional radius (defaults to 5)
	Label string
	Color string
}

// RadarPolygonPoints computes the SVG `points` attribute for a radar series.
func RadarPolygonPoints(values []float64, cx, cy, maxR, maxV float64) string {
	n := len(values)
	if n == 0 || maxV <= 0 {
		return ""
	}
	var b strings.Builder
	for i, v := range values {
		ang := -math.Pi/2 + (2*math.Pi*float64(i))/float64(n)
		r := (v / maxV) * maxR
		if r < 0 {
			r = 0
		}
		if r > maxR {
			r = maxR
		}
		x := cx + math.Cos(ang)*r
		y := cy + math.Sin(ang)*r
		if i > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(&b, "%.2f,%.2f", x, y)
	}
	return b.String()
}

// RadarRingPoints computes a concentric regular polygon ring for RadarChart.
func RadarRingPoints(axes int, cx, cy, r float64) string {
	if axes < 3 {
		return ""
	}
	vals := make([]float64, axes)
	for i := range vals {
		vals[i] = r
	}
	return RadarPolygonPoints(vals, cx, cy, r, r)
}

// RadarAxisPoint returns the (x, y) coordinates of an axis endpoint on a radar chart.
func RadarAxisPoint(index, total int, cx, cy, r float64) (float64, float64) {
	if total <= 0 {
		return cx, cy
	}
	ang := -math.Pi/2 + (2*math.Pi*float64(index))/float64(total)
	return cx + math.Cos(ang)*r, cy + math.Sin(ang)*r
}

// GaugeArcPath builds a semi-circular SVG arc from angle 180deg (left) sweeping by pct (0..100).
func GaugeArcPath(cx, cy, r, pct float64) string {
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	startX := cx - r
	startY := cy
	ang := math.Pi * (1 - pct/100.0)
	endX := cx + math.Cos(ang)*r
	endY := cy - math.Sin(ang)*r
	return fmt.Sprintf("M %.2f %.2f A %.2f %.2f 0 0 1 %.2f %.2f", startX, startY, r, r, endX, endY)
}

// MaxStackedValue computes the maximum column sum across stacked series.
func MaxStackedValue(series []Series, count int) float64 {
	maxV := 0.0
	for col := 0; col < count; col++ {
		sum := 0.0
		for _, s := range series {
			if col < len(s.Values) && s.Values[col] > 0 {
				sum += s.Values[col]
			}
		}
		if sum > maxV {
			maxV = sum
		}
	}
	if maxV <= 0 {
		return 1
	}
	return maxV
}

// ScatterBounds returns (maxX, maxY) for scatter points (minimum 1 each).
func ScatterBounds(pts []ScatterPoint) (float64, float64) {
	mx, my := 0.0, 0.0
	for _, p := range pts {
		if p.X > mx {
			mx = p.X
		}
		if p.Y > my {
			my = p.Y
		}
	}
	if mx <= 0 {
		mx = 1
	}
	if my <= 0 {
		my = 1
	}
	return mx, my
}
