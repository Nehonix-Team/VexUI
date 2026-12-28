// Package charts provides pure-Go data types and SVG geometry helpers for
// VexUI's server-rendered chart components (zero JS dependencies).
//
// It is intentionally isolated from the rest of VexUI so it can stay modular
// today or be extracted into a standalone repository in the future.
package charts

import (
	"fmt"
	"math"
	"strings"
)

// DefaultPalette provides accessible, high-contrast series colors that work on
// both light and dark backgrounds.
var DefaultPalette = []string{
	"#2563eb", // Blue
	"#06b6d4", // Cyan
	"#7c3aed", // Violet
	"#10b981", // Emerald
	"#f59e0b", // Amber
	"#f43f5e", // Rose
}

// ColorAt returns the palette color at index i, wrapping around cleanly.
func ColorAt(i int) string {
	if len(DefaultPalette) == 0 {
		return "#2563eb"
	}
	if i < 0 {
		i = 0
	}
	return DefaultPalette[i%len(DefaultPalette)]
}

// Point represents a single labeled numeric datum (used by BarChart and Sparkline).
type Point struct {
	Label string
	Value float64
}

// Series represents one named data series (used by LineChart).
type Series struct {
	Name   string
	Color  string
	Values []float64
}

// DonutSlice represents a single segment in a DonutChart.
type DonutSlice struct {
	Label string
	Value float64
	Color string
}

// DonutSegment is a computed SVG stroke-dasharray segment for a DonutChart.
type DonutSegment struct {
	Label     string
	Value     float64
	Percent   float64
	Color     string
	DashArray string
	Offset    string
}

// MaxValue returns the maximum value across a slice of values (minimum 1 if empty/non-positive).
func MaxValue(values []float64) float64 {
	maxV := 0.0
	for _, v := range values {
		if v > maxV {
			maxV = v
		}
	}
	if maxV <= 0 {
		return 1
	}
	return maxV
}

// MaxSeriesValue returns the maximum value across multiple series.
func MaxSeriesValue(series []Series) float64 {
	maxV := 0.0
	for _, s := range series {
		for _, v := range s.Values {
			if v > maxV {
				maxV = v
			}
		}
	}
	if maxV <= 0 {
		return 1
	}
	return maxV
}

// LinePath computes an SVG polyline `d` attribute for values mapped into [0,w] x [0,h].
func LinePath(values []float64, padL, padT, innerW, innerH, maxV float64) string {
	if len(values) == 0 || maxV <= 0 {
		return ""
	}
	var b strings.Builder
	step := 0.0
	if len(values) > 1 {
		step = innerW / float64(len(values)-1)
	}
	for i, v := range values {
		x := padL + float64(i)*step
		y := padT + innerH - (v/maxV)*innerH
		if i == 0 {
			fmt.Fprintf(&b, "M %.2f %.2f", x, y)
		} else {
			fmt.Fprintf(&b, " L %.2f %.2f", x, y)
		}
	}
	return b.String()
}

// AreaPath computes a closed SVG area `d` attribute under a line path.
func AreaPath(values []float64, padL, padT, innerW, innerH, maxV float64) string {
	line := LinePath(values, padL, padT, innerW, innerH, maxV)
	if line == "" {
		return ""
	}
	step := 0.0
	if len(values) > 1 {
		step = innerW / float64(len(values)-1)
	}
	lastX := padL + float64(len(values)-1)*step
	baseY := padT + innerH
	return fmt.Sprintf("%s L %.2f %.2f L %.2f %.2f Z", line, lastX, baseY, padL, baseY)
}

// ComputeDonutSegments converts raw slices into SVG circle stroke-dasharray segments.
func ComputeDonutSegments(slices []DonutSlice, radius float64) ([]DonutSegment, float64) {
	total := 0.0
	for _, s := range slices {
		if s.Value > 0 {
			total += s.Value
		}
	}
	if total <= 0 {
		return nil, 0
	}
	circ := 2 * math.Pi * radius
	segs := make([]DonutSegment, 0, len(slices))
	accum := 0.0
	for i, s := range slices {
		if s.Value <= 0 {
			continue
		}
		frac := s.Value / total
		segLen := frac * circ
		col := s.Color
		if col == "" {
			col = ColorAt(i)
		}
		segs = append(segs, DonutSegment{
			Label:     s.Label,
			Value:     s.Value,
			Percent:   frac * 100,
			Color:     col,
			DashArray: fmt.Sprintf("%.2f %.2f", segLen, circ-segLen),
			Offset:    fmt.Sprintf("%.2f", -accum),
		})
		accum += segLen
	}
	return segs, total
}

// FormatNumber formats a numeric value with space thousands separators
// (e.g. 417300 -> "417 300", -12500 -> "-12 500").
func FormatNumber(v float64) string {
	rounded := math.Round(v)
	neg := rounded < 0
	if neg {
		rounded = -rounded
	}
	digits := fmt.Sprintf("%.0f", rounded)
	n := len(digits)
	if n <= 3 {
		if neg {
			return "-" + digits
		}
		return digits
	}
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	rem := n % 3
	if rem > 0 {
		b.WriteString(digits[:rem])
		b.WriteByte(' ')
	}
	for i := rem; i < n; i += 3 {
		if i > rem {
			b.WriteByte(' ')
		}
		b.WriteString(digits[i : i+3])
	}
	return b.String()
}

// YAxisPad computes a safe left SVG padding based on the formatted width of maxV
// so large tick labels (e.g. 480 000) are never clipped on the left.
func YAxisPad(maxV float64, formatValue func(float64) string) float64 {
	if formatValue == nil {
		formatValue = FormatNumber
	}
	s := formatValue(maxV)
	pad := float64(len(s))*6.5 + 16.0
	if pad < 40.0 {
		return 40.0
	}
	return pad
}
