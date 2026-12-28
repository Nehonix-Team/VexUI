package charts_test

import (
	"strings"
	"testing"

	"github.com/Nehonix-Team/VexUI/charts"
)

func TestLinePathAndAreaPath(t *testing.T) {
	vals := []float64{0, 50, 100}
	d := charts.LinePath(vals, 10, 10, 100, 100, 100)
	if !strings.HasPrefix(d, "M 10.00 110.00") {
		t.Fatalf("unexpected start point: %q", d)
	}
	if !strings.Contains(d, "L 110.00 10.00") {
		t.Fatalf("unexpected end point: %q", d)
	}
	area := charts.AreaPath(vals, 10, 10, 100, 100, 100)
	if !strings.HasSuffix(area, "Z") {
		t.Fatalf("expected closed area path, got %q", area)
	}
}

func TestComputeDonutSegments(t *testing.T) {
	segs, total := charts.ComputeDonutSegments([]charts.DonutSlice{
		{Label: "A", Value: 25},
		{Label: "B", Value: 75},
	}, 40)
	if total != 100 {
		t.Fatalf("expected total 100, got %v", total)
	}
	if len(segs) != 2 {
		t.Fatalf("expected 2 segments, got %d", len(segs))
	}
	if segs[0].Percent != 25 || segs[1].Percent != 75 {
		t.Fatalf("unexpected percents: %v, %v", segs[0].Percent, segs[1].Percent)
	}
}

func TestFormatNumber(t *testing.T) {
	cases := map[float64]string{
		0:       "0",
		95:      "95",
		1000:    "1 000",
		417300:  "417 300",
		480000:  "480 000",
		-12500:  "-12 500",
		1234567: "1 234 567",
	}
	for in, want := range cases {
		if got := charts.FormatNumber(in); got != want {
			t.Fatalf("FormatNumber(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestYAxisPad(t *testing.T) {
	small := charts.YAxisPad(50, nil)
	if small < 40 {
		t.Fatalf("expected min pad >= 40, got %v", small)
	}
	large := charts.YAxisPad(480000, nil)
	if large <= small {
		t.Fatalf("expected larger pad for 480000 (%v) > 50 (%v)", large, small)
	}
}
