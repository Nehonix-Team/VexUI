package forms

import (
	"strings"
	"testing"
)

func TestBuildMonthGrid(t *testing.T) {
	// Leap year February 2024 starts on Thursday (offset 3 when Monday-first).
	grid := BuildMonthGrid(2024, 2, true, "2024-02-10", "2024-02-20")
	if len(grid) != 42 {
		t.Fatalf("expected 42 cells, got %d", len(grid))
	}
	inMonth := 0
	for _, d := range grid {
		if d.InMonth {
			inMonth++
		}
		if d.ISO == "2024-02-09" && !d.Disabled {
			t.Errorf("expected 2024-02-09 to be disabled by minDate")
		}
		if d.ISO == "2024-02-10" && d.Disabled {
			t.Errorf("expected 2024-02-10 to be enabled on minDate")
		}
		if d.ISO == "2024-02-21" && !d.Disabled {
			t.Errorf("expected 2024-02-21 to be disabled by maxDate")
		}
	}
	if inMonth != 29 {
		t.Fatalf("expected 29 in-month days for Feb 2024, got %d", inMonth)
	}
	if got := WeekdayHeaders(true)[0]; got != "Mo" {
		t.Errorf("expected Monday-first header Mo, got %q", got)
	}
	if got := WeekdayHeaders(false)[0]; got != "Su" {
		t.Errorf("expected Sunday-first header Su, got %q", got)
	}
}

func TestYearRangeOptions(t *testing.T) {
	opts := YearRangeOptions(0, 0, 2026, "", "2026-12-23")
	if len(opts) == 0 {
		t.Fatal("expected non-empty year options")
	}
	if opts[0].Value != "1900" {
		t.Errorf("expected default start year 1900, got %q", opts[0].Value)
	}
	if last := opts[len(opts)-1].Value; last != "2026" {
		t.Errorf("expected maxDate to clamp end year to 2026, got %q", last)
	}
	custom := YearRangeOptions(1950, 2000, 2010, "", "")
	if custom[0].Value != "1950" || custom[len(custom)-1].Value != "2010" {
		t.Errorf("expected includeYear to widen range to 1950..2010, got %s..%s", custom[0].Value, custom[len(custom)-1].Value)
	}
}

func TestDateRangeAndWeekHelpers(t *testing.T) {
	if gotY, gotM := StepMonth(2026, 12, 1); gotY != 2027 || gotM != 1 {
		t.Errorf("StepMonth(2026, 12, 1) = (%d, %d), want (2027, 1)", gotY, gotM)
	}
	if gotY, gotM := StepMonth(2026, 1, -1); gotY != 2025 || gotM != 12 {
		t.Errorf("StepMonth(2026, 1, -1) = (%d, %d), want (2025, 12)", gotY, gotM)
	}
	if !InDateRange("2026-12-23", "2026-12-20", "2026-12-25") {
		t.Errorf("expected 2026-12-23 strictly inside range")
	}
	if InDateRange("2026-12-20", "2026-12-20", "2026-12-25") {
		t.Errorf("did not expect endpoint to count as strictly inRange")
	}
	if got := DaysBetween("2026-12-20", "2026-12-25"); got != 6 {
		t.Errorf("DaysBetween = %d, want 6", got)
	}
	week := BuildWeekStrip("2026-12-23", true, "", "")
	if len(week) != 7 {
		t.Fatalf("expected 7 days in week strip, got %d", len(week))
	}
	if week[0].ISO != "2026-12-21" || week[6].ISO != "2026-12-27" {
		t.Errorf("unexpected week bounds: %s..%s", week[0].ISO, week[6].ISO)
	}
}

func TestBuildHeatmap(t *testing.T) {
	counts := SampleHeatmapCounts("2026-12-23", 12)
	weeks, total := BuildHeatmap("2026-12-23", 12, counts)
	if len(weeks) != 12 {
		t.Fatalf("expected 12 weeks, got %d", len(weeks))
	}
	if total <= 0 {
		t.Fatalf("expected positive total count, got %d", total)
	}
	for _, w := range weeks {
		if len(w.Days) != 7 {
			t.Fatalf("expected 7 rows per week, got %d", len(w.Days))
		}
		for _, c := range w.Days {
			if c.Level < 0 || c.Level > 4 {
				t.Errorf("invalid heatmap level %d for %s", c.Level, c.ISO)
			}
		}
	}
}

func TestCalendarCompiledStyles(t *testing.T) {
	_, glassCSS := CalendarSurfaceStyle("glass", "md").CompileClass()
	if !strings.Contains(glassCSS, "backdrop-filter:blur(16px)") {
		t.Errorf("expected backdrop-filter in glass calendar CSS, got:\n%s", glassCSS)
	}
	_, dayCSS := CalendarDayBtnStyle(CalendarDayVisual{Size: "md", InMonth: true, Selected: true}).CompileClass()
	if !strings.Contains(dayCSS, "forced-colors: active") || !strings.Contains(dayCSS, "tabular-nums") {
		t.Errorf("expected forced-colors and tabular-nums in day CSS, got:\n%s", dayCSS)
	}
	_, popCSS := DatePickerPopoverStyle().CompileClass()
	if !strings.Contains(popCSS, "@starting-style") {
		t.Errorf("expected @starting-style in DatePickerPopover CSS, got:\n%s", popCSS)
	}
	_, cellCSS := HeatmapCellBtnStyle(4, true, true).CompileClass()
	if !strings.Contains(cellCSS, "forced-colors: active") {
		t.Errorf("expected forced-colors in heatmap cell CSS, got:\n%s", cellCSS)
	}
}
