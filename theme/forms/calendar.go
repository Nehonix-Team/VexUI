package forms

import (
	"fmt"
	"sort"
	"strconv"
	"time"
)

const isoDateLayout = "2006-01-02"

// CalendarDay represents one cell inside a 6x7 (42-day) monthly calendar grid.
type CalendarDay struct {
	ISO       string
	Day       int
	InMonth   bool
	IsToday   bool
	IsWeekend bool
	Disabled  bool
	AriaLabel string
}

// CalendarEvent represents a scheduled item displayed in EventCalendar.
type CalendarEvent struct {
	Date  string // YYYY-MM-DD
	Time  string // e.g. "09:30"
	Title string
	Tag   string
	Color string // semantic token ("primary", "secondary", "accent", "success", "warning", "error") or CSS color
}

// WeekDayItem represents one day slot inside WeekCalendar's 7-day strip.
type WeekDayItem struct {
	ISO          string
	WeekdayShort string
	DayNum       int
	MonthShort   string
	IsToday      bool
	Disabled     bool
	AriaLabel    string
}

// HeatmapCell represents a single day square inside HeatmapCalendar.
type HeatmapCell struct {
	ISO     string
	Count   int
	Level   int // 0..4
	InRange bool
	Label   string
}

// HeatmapWeek represents one 7-row column inside HeatmapCalendar.
type HeatmapWeek struct {
	MonthLabel string
	Days       []HeatmapCell
}

// TodayISO returns today's UTC date formatted as YYYY-MM-DD.
func TodayISO() string {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Format(isoDateLayout)
}

// ParseISO parses a YYYY-MM-DD string in UTC without timezone drift.
func ParseISO(iso string) (time.Time, bool) {
	if len(iso) != 10 {
		return time.Time{}, false
	}
	t, err := time.Parse(isoDateLayout, iso)
	if err != nil {
		return time.Time{}, false
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), true
}

// ResolveInitialMonth returns the (year, month 1..12) of the first valid ISO candidate,
// falling back to the current UTC month.
func ResolveInitialMonth(candidates ...string) (int, int) {
	for _, c := range candidates {
		if t, ok := ParseISO(c); ok {
			return t.Year(), int(t.Month())
		}
	}
	now := time.Now().UTC()
	return now.Year(), int(now.Month())
}

// StepMonth shifts (year, month 1..12) by delta months.
func StepMonth(year, month, delta int) (int, int) {
	if month < 1 || month > 12 {
		now := time.Now().UTC()
		year, month = now.Year(), int(now.Month())
	}
	total := year*12 + (month - 1) + delta
	y := total / 12
	m := total % 12
	if m < 0 {
		m += 12
		y--
	}
	return y, m + 1
}

// MonthTitle returns the human-readable heading (e.g. "December 2026").
func MonthTitle(year, month int) string {
	if month < 1 || month > 12 {
		now := time.Now().UTC()
		year, month = now.Year(), int(now.Month())
	}
	return fmt.Sprintf("%s %d", time.Month(month).String(), year)
}

// MonthShortOptions returns SelectOption entries ("1".."12" -> "Jan".."Dec").
func MonthShortOptions() []SelectOption {
	out := make([]SelectOption, 12)
	for m := 1; m <= 12; m++ {
		out[m-1] = SelectOption{
			Value: strconv.Itoa(m),
			Label: time.Month(m).String()[:3],
		}
	}
	return out
}

// YearOptions returns SelectOption entries around centerYear (+/- span).
func YearOptions(centerYear, span int) []SelectOption {
	if span <= 0 {
		span = 5
	}
	out := make([]SelectOption, 0, span*2+1)
	for y := centerYear - span; y <= centerYear+span; y++ {
		s := strconv.Itoa(y)
		out = append(out, SelectOption{Value: s, Label: s})
	}
	return out
}

// YearRangeOptions returns ascending SelectOption entries spanning from minYear
// (default 1900, ideal for birth dates) to maxYear (default current year + 20),
// clamped to optional minISO/maxISO date bounds and guaranteed to contain includeYear.
func YearRangeOptions(minYear, maxYear, includeYear int, minISO, maxISO string) []SelectOption {
	if minYear <= 0 {
		minYear = 1900
	}
	if maxYear <= 0 {
		maxYear = time.Now().UTC().Year() + 20
	}
	if t, ok := ParseISO(minISO); ok && t.Year() > minYear {
		minYear = t.Year()
	}
	if t, ok := ParseISO(maxISO); ok && t.Year() < maxYear {
		maxYear = t.Year()
	}
	if minYear > maxYear {
		minYear, maxYear = maxYear, minYear
	}
	if includeYear > 0 {
		if includeYear < minYear {
			minYear = includeYear
		}
		if includeYear > maxYear {
			maxYear = includeYear
		}
	}
	out := make([]SelectOption, 0, maxYear-minYear+1)
	for y := minYear; y <= maxYear; y++ {
		s := strconv.Itoa(y)
		out = append(out, SelectOption{Value: s, Label: s})
	}
	return out
}

// WeekdayHeaders returns 2-letter weekday headers starting Monday or Sunday.
func WeekdayHeaders(mondayFirst bool) []string {
	if mondayFirst {
		return []string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"}
	}
	return []string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"}
}

func isDisabledByBounds(iso, minISO, maxISO string) bool {
	if minISO != "" && iso < minISO {
		return true
	}
	if maxISO != "" && iso > maxISO {
		return true
	}
	return false
}

// BuildMonthGrid builds a fixed 42-cell (6x7) grid for (year, month 1..12) so calendar
// heights never jump between 4-, 5-, and 6-week months.
func BuildMonthGrid(year, month int, mondayFirst bool, minISO, maxISO string) []CalendarDay {
	if month < 1 || month > 12 {
		now := time.Now().UTC()
		year, month = now.Year(), int(now.Month())
	}
	first := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	offset := int(first.Weekday()) // Sunday=0 .. Saturday=6
	if mondayFirst {
		offset = (offset + 6) % 7 // Monday=0 .. Sunday=6
	}
	start := first.AddDate(0, 0, -offset)
	today := TodayISO()

	days := make([]CalendarDay, 42)
	for i := 0; i < 42; i++ {
		d := start.AddDate(0, 0, i)
		iso := d.Format(isoDateLayout)
		wd := d.Weekday()
		days[i] = CalendarDay{
			ISO:       iso,
			Day:       d.Day(),
			InMonth:   int(d.Month()) == month && d.Year() == year,
			IsToday:   iso == today,
			IsWeekend: wd == time.Saturday || wd == time.Sunday,
			Disabled:  isDisabledByBounds(iso, minISO, maxISO),
			AriaLabel: d.Format("Monday, January 2, 2006"),
		}
	}
	return days
}

// FormatHumanDate formats an ISO date as "Dec 23, 2026".
func FormatHumanDate(iso string) string {
	t, ok := ParseISO(iso)
	if !ok {
		return ""
	}
	return t.Format("Jan 2, 2006")
}

// FormatLongDate formats an ISO date as "Wednesday, Dec 23".
func FormatLongDate(iso string) string {
	t, ok := ParseISO(iso)
	if !ok {
		return ""
	}
	return t.Format("Monday, Jan 2")
}

// OrderRange returns (start, end) sorted lexicographically for valid ISO dates.
func OrderRange(a, b string) (string, string) {
	if a == "" {
		return b, ""
	}
	if b == "" {
		return a, ""
	}
	if a <= b {
		return a, b
	}
	return b, a
}

// InDateRange reports whether iso lies strictly between startISO and endISO.
func InDateRange(iso, startISO, endISO string) bool {
	if startISO == "" || endISO == "" || iso == "" {
		return false
	}
	lo, hi := OrderRange(startISO, endISO)
	return iso > lo && iso < hi
}

// DaysBetween returns the inclusive day count between startISO and endISO (0 if incomplete).
func DaysBetween(startISO, endISO string) int {
	a, okA := ParseISO(startISO)
	b, okB := ParseISO(endISO)
	if !okA || !okB {
		return 0
	}
	if b.Before(a) {
		a, b = b, a
	}
	return int(b.Sub(a).Hours()/24) + 1
}

// AddDaysISO shifts a YYYY-MM-DD date by days.
func AddDaysISO(baseISO string, days int) string {
	t, ok := ParseISO(baseISO)
	if !ok {
		t, _ = ParseISO(TodayISO())
	}
	return t.AddDate(0, 0, days).Format(isoDateLayout)
}

// MonthBoundsISO returns the first and last YYYY-MM-DD date of (year, month 1..12).
func MonthBoundsISO(year, month int) (string, string) {
	first := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	last := first.AddDate(0, 1, -1)
	return first.Format(isoDateLayout), last.Format(isoDateLayout)
}

// StartOfWeekISO returns the first day of the week containing iso.
func StartOfWeekISO(iso string, mondayFirst bool) string {
	t, ok := ParseISO(iso)
	if !ok {
		t, _ = ParseISO(TodayISO())
	}
	offset := int(t.Weekday())
	if mondayFirst {
		offset = (offset + 6) % 7
	}
	return t.AddDate(0, 0, -offset).Format(isoDateLayout)
}

// BuildWeekStrip returns 7 consecutive days covering the week containing anchorISO.
func BuildWeekStrip(anchorISO string, mondayFirst bool, minISO, maxISO string) []WeekDayItem {
	startISO := StartOfWeekISO(anchorISO, mondayFirst)
	start, _ := ParseISO(startISO)
	today := TodayISO()
	items := make([]WeekDayItem, 7)
	for i := 0; i < 7; i++ {
		d := start.AddDate(0, 0, i)
		iso := d.Format(isoDateLayout)
		items[i] = WeekDayItem{
			ISO:          iso,
			WeekdayShort: d.Format("Mon"),
			DayNum:       d.Day(),
			MonthShort:   d.Format("Jan"),
			IsToday:      iso == today,
			Disabled:     isDisabledByBounds(iso, minISO, maxISO),
			AriaLabel:    d.Format("Monday, January 2, 2006"),
		}
	}
	return items
}

// WeekRangeTitle returns a compact label for a 7-day strip (e.g. "Dec 21 – Dec 27, 2026").
func WeekRangeTitle(days []WeekDayItem) string {
	if len(days) == 0 {
		return ""
	}
	first, okF := ParseISO(days[0].ISO)
	last, okL := ParseISO(days[len(days)-1].ISO)
	if !okF || !okL {
		return ""
	}
	if first.Year() != last.Year() {
		return fmt.Sprintf("%s – %s", first.Format("Jan 2, 2006"), last.Format("Jan 2, 2006"))
	}
	if first.Month() == last.Month() {
		return fmt.Sprintf("%s %d – %d, %d", first.Format("Jan"), first.Day(), last.Day(), last.Year())
	}
	return fmt.Sprintf("%s – %s, %d", first.Format("Jan 2"), last.Format("Jan 2"), last.Year())
}

// DefaultTimeSlots returns balanced scheduling slots for WeekCalendar.
func DefaultTimeSlots() []string {
	return []string{"09:00", "10:30", "13:00", "14:30", "16:00", "17:30"}
}

// HasMarker reports whether iso exists in markers.
func HasMarker(markers []string, iso string) bool {
	for _, m := range markers {
		if m == iso {
			return true
		}
	}
	return false
}

// ResolveEventColor maps semantic VexUI color tokens to accessible CSS colors.
func ResolveEventColor(c string) string {
	switch c {
	case "", "primary":
		return "#2563eb"
	case "secondary":
		return "#7c3aed"
	case "accent":
		return "#0d9488"
	case "info":
		return "#0284c7"
	case "success":
		return "#16a34a"
	case "warning":
		return "#d97706"
	case "error":
		return "#dc2626"
	default:
		return c
	}
}

// EventsForDate filters events matching iso and returns them ordered by Time.
func EventsForDate(events []CalendarEvent, iso string) []CalendarEvent {
	var out []CalendarEvent
	for _, ev := range events {
		if ev.Date == iso {
			out = append(out, ev)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Time < out[j].Time
	})
	return out
}

// EventColorsForDate returns up to maxDots resolved CSS colors for a day's events.
func EventColorsForDate(events []CalendarEvent, iso string, maxDots int) []string {
	if maxDots <= 0 {
		maxDots = 3
	}
	var out []string
	for _, ev := range events {
		if ev.Date != iso {
			continue
		}
		out = append(out, ResolveEventColor(ev.Color))
		if len(out) >= maxDots {
			break
		}
	}
	return out
}

func heatmapLevel(count, maxCount int) int {
	if count <= 0 || maxCount <= 0 {
		return 0
	}
	ratio := float64(count) / float64(maxCount)
	switch {
	case ratio <= 0.25:
		return 1
	case ratio <= 0.50:
		return 2
	case ratio <= 0.75:
		return 3
	default:
		return 4
	}
}

// BuildHeatmap builds a weeksCount-column (7 days per column, Monday top) activity grid
// ending at endISO, returning the weeks slice and total activity count.
func BuildHeatmap(endISO string, weeksCount int, counts map[string]int) ([]HeatmapWeek, int) {
	if weeksCount <= 0 {
		weeksCount = 16
	}
	end, ok := ParseISO(endISO)
	if !ok {
		end, _ = ParseISO(TodayISO())
	}
	// Align end of final column to Sunday so every column has 7 rows (Mon..Sun).
	endOffset := (7 - int(end.Weekday())) % 7 // Sun->0, Mon->6, ..., Sat->1
	lastSun := end.AddDate(0, 0, endOffset)
	startMon := lastSun.AddDate(0, 0, -(weeksCount*7 - 1))

	maxCount := 0
	total := 0
	for d := startMon; !d.After(end); d = d.AddDate(0, 0, 1) {
		c := counts[d.Format(isoDateLayout)]
		if c > maxCount {
			maxCount = c
		}
		total += c
	}

	weeks := make([]HeatmapWeek, weeksCount)
	prevMonth := time.Month(0)
	for w := 0; w < weeksCount; w++ {
		weekStart := startMon.AddDate(0, 0, w*7)
		monthLabel := ""
		if weekStart.Month() != prevMonth {
			monthLabel = weekStart.Format("Jan")
			prevMonth = weekStart.Month()
		}
		days := make([]HeatmapCell, 7)
		for r := 0; r < 7; r++ {
			d := weekStart.AddDate(0, 0, r)
			iso := d.Format(isoDateLayout)
			inRange := !d.After(end)
			c := 0
			lvl := 0
			if inRange {
				c = counts[iso]
				lvl = heatmapLevel(c, maxCount)
			}
			days[r] = HeatmapCell{
				ISO:     iso,
				Count:   c,
				Level:   lvl,
				InRange: inRange,
				Label:   d.Format("Jan 2, 2006"),
			}
		}
		weeks[w] = HeatmapWeek{
			MonthLabel: monthLabel,
			Days:       days,
		}
	}
	return weeks, total
}

// SampleCalendarEvents returns deterministic sample events for showcasing EventCalendar.
func SampleCalendarEvents(year, month int) []CalendarEvent {
	mk := func(day int) string {
		first := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
		lastDay := first.AddDate(0, 1, -1).Day()
		if day > lastDay {
			day = lastDay
		}
		return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC).Format(isoDateLayout)
	}
	today := TodayISO()
	return []CalendarEvent{
		{Date: today, Time: "09:30", Title: "Design system sync", Tag: "Team", Color: "primary"},
		{Date: today, Time: "14:00", Title: "Calendar API review", Tag: "Engineering", Color: "secondary"},
		{Date: today, Time: "16:30", Title: "Release readiness check", Tag: "Ops", Color: "success"},
		{Date: mk(4), Time: "10:00", Title: "Sprint kickoff", Tag: "Planning", Color: "primary"},
		{Date: mk(9), Time: "11:00", Title: "Accessibility audit", Tag: "A11y", Color: "accent"},
		{Date: mk(9), Time: "15:00", Title: "Typography polish", Tag: "Design", Color: "warning"},
		{Date: mk(14), Time: "13:30", Title: "Customer interview", Tag: "Research", Color: "secondary"},
		{Date: mk(18), Time: "09:00", Title: "Security triage", Tag: "Security", Color: "error"},
		{Date: mk(26), Time: "15:30", Title: "Monthly demo day", Tag: "All-hands", Color: "success"},
	}
}

// SampleHeatmapCounts returns deterministic activity counts for showcasing HeatmapCalendar.
func SampleHeatmapCounts(endISO string, weeks int) map[string]int {
	if weeks <= 0 {
		weeks = 18
	}
	end, ok := ParseISO(endISO)
	if !ok {
		end, _ = ParseISO(TodayISO())
	}
	out := make(map[string]int, weeks*7)
	for i := 0; i < weeks*7; i++ {
		d := end.AddDate(0, 0, -i)
		seed := (d.YearDay()*37 + int(d.Weekday())*13 + i*7) % 19
		var count int
		switch {
		case seed < 6:
			count = 0
		case seed < 10:
			count = 2
		case seed < 14:
			count = 5
		case seed < 17:
			count = 8
		default:
			count = 12
		}
		if d.Weekday() == time.Sunday && count > 4 {
			count /= 2
		}
		out[d.Format(isoDateLayout)] = count
	}
	return out
}
