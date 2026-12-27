package forms

// CheckboxOptions groups visual and accessibility options for <Checkbox />.
type CheckboxOptions struct {
	Label     string
	Hint      string
	Name      string
	Kind      string // "box", "outline", "circle", "ring", "rounded", "switch", "switch-labeled", "row", "card"
	Badge     string
	Disabled  bool
	Variant   string // "primary", "secondary", "accent", "success", "warning", "error"
	Size      string // "sm", "md", "lg"
	AriaLabel string
}

// DefaultCheckboxOptions returns sensible defaults for <Checkbox />.
func DefaultCheckboxOptions() CheckboxOptions {
	return CheckboxOptions{
		Kind:    "box",
		Variant: "primary",
		Size:    "md",
	}
}

// InputOptions groups visual, validation, and accessibility options for <Input />.
type InputOptions struct {
	Label       string
	Placeholder string
	InputType   string // "text", "email", "password", "search", "url", "number"
	Name        string
	Variant     string // "bordered", "filled", "underlined", "ghost", "pill", "floating"
	Size        string // "sm", "md", "lg"
	Status      string // "", "success", "warning", "error"
	Prefix      string
	Suffix      string
	Hint        string
	SuccessText string
	ErrorText   string
	Disabled    bool
	Required    bool
	AriaLabel   string
}

// DefaultInputOptions returns sensible defaults for <Input />.
func DefaultInputOptions() InputOptions {
	return InputOptions{
		InputType: "text",
		Variant:   "bordered",
		Size:      "md",
	}
}

// SelectOptions groups visual, placeholder, and validation options shared by
// <Select />, <SearchableSelect />, and <MultiSelect />.
type SelectOptions struct {
	Label             string
	Placeholder       string
	SearchPlaceholder string
	EmptyText         string
	Name              string
	Variant           string // "bordered", "filled", "ghost"
	Size              string // "sm", "md", "lg"
	Status            string // "", "success", "warning", "error"
	Hint              string
	ErrorText         string
	DefaultValue      string
	DefaultValues     []string
	Clearable         bool
	MaxSelections     int
	Disabled          bool
	Required          bool
	AriaLabel         string
}

// DefaultSelectOptions returns sensible defaults for select components.
func DefaultSelectOptions() SelectOptions {
	return SelectOptions{
		Placeholder:       "Select an option...",
		SearchPlaceholder: "Search options...",
		EmptyText:         "No matching options",
		Variant:           "bordered",
		Size:              "md",
		Clearable:         true,
	}
}

// CalendarOptions groups common configuration options for VexUI calendar components.
type CalendarOptions struct {
	Label       string
	Placeholder string
	Hint        string
	ErrorText   string
	MinDate     string
	MaxDate     string
	Variant     string
	Size        string
	Status      string
	MondayFirst bool
	QuickJump   bool
	MinYear     int
	MaxYear     int
	ShowToday   bool
	Markers     []string
	Months      int
	ShowPresets bool
	ShowSlots   bool
	Clearable   bool
	Disabled    bool
	AriaLabel   string
}

// DefaultCalendarOptions returns sensible defaults for calendar components.
func DefaultCalendarOptions() CalendarOptions {
	return CalendarOptions{
		Placeholder: "Select a date",
		Variant:     "default",
		Size:        "md",
		MondayFirst: true,
		MinYear:     1900,
		ShowToday:   true,
		Months:      2,
		ShowPresets: true,
		ShowSlots:   true,
		Clearable:   true,
		AriaLabel:   "Calendar",
	}
}
