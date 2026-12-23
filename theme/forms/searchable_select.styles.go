package forms

import (
	"strings"

	"github.com/Nehonix-Team/VexUI/theme"
	"github.com/govex-go/govex/pkg/styles"
)

// FilterSelectOptions performs a case-insensitive substring match against each option's
// Label, Value, Description, and Badge fields. An empty/whitespace query returns opts as-is.
func FilterSelectOptions(opts []SelectOption, query string) []SelectOption {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return opts
	}
	out := make([]SelectOption, 0, len(opts))
	for _, opt := range opts {
		if strings.Contains(strings.ToLower(opt.Label), q) ||
			strings.Contains(strings.ToLower(opt.Value), q) ||
			strings.Contains(strings.ToLower(opt.Description), q) ||
			strings.Contains(strings.ToLower(opt.Badge), q) {
			out = append(out, opt)
		}
	}
	return out
}

// FindSelectOption returns the first SelectOption matching value.
func FindSelectOption(opts []SelectOption, value string) (SelectOption, bool) {
	for _, opt := range opts {
		if opt.Value == value {
			return opt, true
		}
	}
	return SelectOption{}, false
}

// ContainsString reports whether target is present in items.
func ContainsString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

// ToggleString returns a copy of items with target removed if present, or appended if absent.
func ToggleString(items []string, target string) []string {
	if ContainsString(items, target) {
		return RemoveString(items, target)
	}
	out := make([]string, len(items), len(items)+1)
	copy(out, items)
	return append(out, target)
}

// RemoveString returns a copy of items without any occurrence of target.
func RemoveString(items []string, target string) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		if item != target {
			out = append(out, item)
		}
	}
	return out
}

// AllEnabledValues returns the Value of every non-disabled option in opts.
func AllEnabledValues(opts []SelectOption) []string {
	out := make([]string, 0, len(opts))
	for _, opt := range opts {
		if !opt.Disabled {
			out = append(out, opt.Value)
		}
	}
	return out
}

// NextEnabledIndex moves current by delta across enabled entries of opts, wrapping around.
// Returns -1 when opts has no enabled entries.
func NextEnabledIndex(opts []SelectOption, current, delta int) int {
	n := len(opts)
	if n == 0 {
		return -1
	}
	if delta == 0 {
		if current >= 0 && current < n && !opts[current].Disabled {
			return current
		}
		delta = 1
	}
	step := 1
	if delta < 0 {
		step = -1
	}
	start := current
	if start < 0 || start >= n {
		if step > 0 {
			start = -1
		} else {
			start = n
		}
	}
	idx := start
	for i := 0; i < n; i++ {
		idx = (idx + step + n) % n
		if !opts[idx].Disabled {
			return idx
		}
	}
	return -1
}

// ComboFieldWrapStyle wraps a searchable select or multi-select field.
func ComboFieldWrapStyle() styles.Style {
	t := theme.Active
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "6px",
		Width:         "100%",
		FontFamily:    t.Typography.FontSans,
		BoxSizing:     "border-box",
	}
}

// ComboLabelStyle styles the visible field label above a searchable dropdown.
func ComboLabelStyle() styles.Style {
	t := theme.Active
	return styles.Style{
		FontSize:   t.Typography.TextSM,
		FontWeight: t.Typography.WeightMedium,
		Color:      t.Light.BaseContent,
		LineHeight: "1.3",
		Dark: &styles.Style{
			Color: t.Dark.BaseContent,
		},
	}
}

// ComboAnchorStyle positions the dropdown popover relative to the trigger.
func ComboAnchorStyle(open bool) styles.Style {
	z := "auto"
	if open {
		z = "60"
	}
	return styles.Style{
		Position: "relative",
		Width:    "100%",
		ZIndex:   z,
	}
}

// ComboBackdropStyle renders a transparent click-outside catcher behind an open dropdown.
func ComboBackdropStyle() styles.Style {
	return styles.Style{
		Position: "fixed",
		Inset:    "0",
		Width:    "100vw",
		Height:   "100vh",
		Padding:  "0",
		Margin:   "0",
		Border:   "none",
		Bg:       "transparent",
		Cursor:   "default",
		ZIndex:   "45",
	}
}

// ComboTriggerStyle styles the clickable trigger shell of SearchableSelect and MultiSelect.
func ComboTriggerStyle(variant, size, status string, open, disabled bool) styles.Style {
	t := theme.Active

	minH, pad, fontSize := "40px", "7px 10px 7px 12px", t.Typography.TextSM
	switch size {
	case "sm":
		minH, pad, fontSize = "32px", "4px 8px 4px 10px", t.Typography.TextXS
	case "lg":
		minH, pad, fontSize = "48px", "10px 12px 10px 14px", t.Typography.TextLG
	}

	borderL, borderD := t.Light.Border, t.Dark.Border
	focusL, focusD := styles.Var("vx-primary", t.Light.Primary), styles.Var("vx-primary", t.Dark.Primary)
	ringL, ringD := "rgba(37, 99, 235, 0.22)", "rgba(59, 130, 246, 0.30)"
	switch status {
	case "success":
		borderL, borderD, focusL, focusD = t.Light.Success, t.Dark.Success, t.Light.Success, t.Dark.Success
		ringL, ringD = "rgba(22, 163, 74, 0.22)", "rgba(34, 197, 94, 0.30)"
	case "warning":
		borderL, borderD, focusL, focusD = t.Light.Warning, t.Dark.Warning, t.Light.Warning, t.Dark.Warning
		ringL, ringD = "rgba(217, 119, 6, 0.22)", "rgba(245, 158, 11, 0.30)"
	case "error":
		borderL, borderD, focusL, focusD = t.Light.Error, t.Dark.Error, t.Light.Error, t.Dark.Error
		ringL, ringD = "rgba(220, 38, 38, 0.22)", "rgba(239, 68, 68, 0.32)"
	}

	bgL, bgD := t.Light.Base100, t.Dark.Base100
	border, darkBorder := "1px solid "+borderL, "1px solid "+borderD
	switch variant {
	case "filled":
		bgL, bgD = t.Light.Base200, t.Dark.Base200
		if status == "" {
			border, darkBorder = "1px solid transparent", "1px solid transparent"
		}
	case "ghost":
		bgL, bgD = "transparent", "transparent"
		if status == "" {
			border, darkBorder = "1px solid transparent", "1px solid transparent"
		}
	}

	shadowL, shadowD := "none", "none"
	if open {
		border = "1px solid " + focusL
		darkBorder = "1px solid " + focusD
		shadowL = "0 0 0 3px " + ringL
		shadowD = "0 0 0 3px " + ringD
	}

	opacity, cursor := "1", "pointer"
	if disabled {
		opacity, cursor = "0.55", "not-allowed"
	}

	return styles.Style{
		Position:       "relative",
		ZIndex:         "46",
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "8px",
		Width:          "100%",
		MinHeight:      minH,
		BoxSizing:      "border-box",
		Padding:        pad,
		Bg:             bgL,
		Color:          t.Light.BaseContent,
		Border:         border,
		Radius:         t.Radius.Field,
		Shadow:         shadowL,
		FontFamily:     t.Typography.FontSans,
		FontSize:       fontSize,
		LineHeight:     "1.35",
		TextAlign:      "left",
		Cursor:         cursor,
		Opacity:        opacity,
		Outline:        "none",
		ThemeDefs:      theme.AllThemeDefs,
		MotionSafe: &styles.Style{
			Transition: "border-color 0.15s ease, box-shadow 0.15s ease, background-color 0.15s ease",
		},
		Hover: &styles.Style{
			BorderColor: focusL,
		},
		FocusVisible: &styles.Style{
			BorderColor: focusL,
			Shadow:      "0 0 0 3px " + ringL,
		},
		ForcedColors: &styles.Style{
			FocusVisible: &styles.Style{
				Outline:       "2px solid CanvasText",
				OutlineOffset: "2px",
			},
		},
		Dark: &styles.Style{
			Bg:     bgD,
			Color:  t.Dark.BaseContent,
			Border: darkBorder,
			Shadow: shadowD,
			Hover: &styles.Style{
				BorderColor: focusD,
			},
			FocusVisible: &styles.Style{
				BorderColor: focusD,
				Shadow:      "0 0 0 3px " + ringD,
			},
		},
	}
}

// ComboTriggerBtnStyle styles the primary clickable trigger button inside a trigger shell.
func ComboTriggerBtnStyle(disabled bool) styles.Style {
	cursor := "pointer"
	if disabled {
		cursor = "not-allowed"
	}
	return styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		Flex:           "1",
		MinWidth:       "0",
		Padding:        "0",
		Margin:         "0",
		Border:         "none",
		Bg:             "transparent",
		Color:          "inherit",
		FontFamily:     "inherit",
		FontSize:       "inherit",
		LineHeight:     "inherit",
		TextAlign:      "left",
		Cursor:         cursor,
		Outline:        "none",
		Gap:            "6px",
		JustifyContent: "flex-start",
	}
}

// ComboTriggerValueStyle styles the displayed selection text or placeholder.
func ComboTriggerValueStyle(isPlaceholder bool) styles.Style {
	t := theme.Active
	if isPlaceholder {
		return styles.Style{
			Color:        t.Light.BaseMuted,
			Overflow:     "hidden",
			TextOverflow: "ellipsis",
			WhiteSpace:   "nowrap",
			Dark:         &styles.Style{Color: t.Dark.BaseMuted},
		}
	}
	return styles.Style{
		Color:        t.Light.BaseContent,
		FontWeight:   t.Typography.WeightMedium,
		Overflow:     "hidden",
		TextOverflow: "ellipsis",
		WhiteSpace:   "nowrap",
		Dark:         &styles.Style{Color: t.Dark.BaseContent},
	}
}

// ComboTrailingStyle aligns clear and chevron controls at the right edge of the trigger.
func ComboTrailingStyle() styles.Style {
	return styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "4px",
		FlexShrink: "0",
	}
}

// ComboClearBtnStyle styles the compact clear button inside the trigger or search header.
func ComboClearBtnStyle() styles.Style {
	t := theme.Active
	return styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Width:          "22px",
		Height:         "22px",
		Padding:        "0",
		Border:         "none",
		Radius:         t.Radius.Selector,
		Bg:             "transparent",
		Color:          t.Light.BaseMuted,
		Cursor:         "pointer",
		FlexShrink:     "0",
		MotionSafe: &styles.Style{
			Transition: "background-color 0.14s ease, color 0.14s ease",
		},
		Hover: &styles.Style{
			Bg:    t.Light.Base200,
			Color: t.Light.BaseContent,
		},
		FocusVisible: &styles.Style{
			Outline:       "2px solid " + styles.Var("vx-primary", t.Light.Primary),
			OutlineOffset: "1px",
		},
		Dark: &styles.Style{
			Color: t.Dark.BaseMuted,
			Hover: &styles.Style{
				Bg:    t.Dark.Base200,
				Color: t.Dark.BaseContent,
			},
		},
	}
}

// ComboChevronStyle styles the rotating dropdown indicator icon.
func ComboChevronStyle(open bool) styles.Style {
	t := theme.Active
	transform := "rotate(0deg)"
	colorL, colorD := t.Light.BaseMuted, t.Dark.BaseMuted
	if open {
		transform = "rotate(180deg)"
		colorL = styles.Var("vx-primary", t.Light.Primary)
		colorD = styles.Var("vx-primary", t.Dark.Primary)
	}
	return styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Width:          "22px",
		Height:         "22px",
		Padding:        "0",
		Border:         "none",
		Bg:             "transparent",
		Color:          colorL,
		Cursor:         "pointer",
		Transform:      transform,
		MotionSafe: &styles.Style{
			Transition: "transform 0.18s cubic-bezier(0.16, 1, 0.3, 1), color 0.15s ease",
		},
		Dark: &styles.Style{Color: colorD},
	}
}

// ComboPopoverStyle styles the floating searchable dropdown surface.
func ComboPopoverStyle() styles.Style {
	t := theme.Active
	return styles.Style{
		Position:        "absolute",
		Top:             "calc(100% + 6px)",
		Left:            "0",
		Right:           "0",
		ZIndex:          "50",
		Display:         "flex",
		FlexDirection:   "column",
		Bg:              t.Light.Base100,
		Color:           t.Light.BaseContent,
		Border:          "1px solid " + t.Light.Base300,
		Radius:          "12px",
		Shadow:          "0 18px 40px -10px rgba(15, 23, 42, 0.16), 0 4px 12px -2px rgba(15, 23, 42, 0.06)",
		Overflow:        "hidden",
		BoxSizing:       "border-box",
		TransformOrigin: "top center",
		MotionSafe: &styles.Style{
			Transition: "opacity 0.16s cubic-bezier(0.16, 1, 0.3, 1), transform 0.16s cubic-bezier(0.16, 1, 0.3, 1)",
		},
		Starting: &styles.Style{
			Opacity:   "0",
			Transform: "translateY(-6px) scale(0.98)",
		},
		Exit: &styles.Style{
			Opacity:   "0",
			Transform: "translateY(-4px) scale(0.98)",
		},
		Dark: &styles.Style{
			Bg:     "#111827",
			Color:  t.Dark.BaseContent,
			Border: "1px solid #1e293b",
			Shadow: "0 22px 46px -10px rgba(0, 0, 0, 0.58), 0 4px 14px rgba(0, 0, 0, 0.36)",
		},
	}
}

// ComboSearchHeaderStyle lays out the search bar pinned at the top of the popover.
func ComboSearchHeaderStyle() styles.Style {
	t := theme.Active
	return styles.Style{
		Display:      "flex",
		AlignItems:   "center",
		Gap:          "8px",
		Padding:      "8px 10px",
		BorderBottom: "1px solid " + t.Light.Base300,
		Bg:           t.Light.Base200,
		Color:        t.Light.BaseMuted,
		Dark: &styles.Style{
			BorderBottom: "1px solid #1e293b",
			Bg:           "#0b1220",
			Color:        t.Dark.BaseMuted,
		},
	}
}

// ComboSearchInputStyle styles the inline search input inside the dropdown popover.
func ComboSearchInputStyle() styles.Style {
	t := theme.Active
	return styles.Style{
		Flex:       "1",
		MinWidth:   "0",
		Padding:    "4px 2px",
		Border:     "none",
		Outline:    "none",
		Bg:         "transparent",
		Color:      t.Light.BaseContent,
		FontFamily: t.Typography.FontSans,
		FontSize:   t.Typography.TextSM,
		LineHeight: "1.35",
		Dark: &styles.Style{
			Color: t.Dark.BaseContent,
		},
	}
}

// ComboListStyle styles the scrollable options container inside the dropdown.
func ComboListStyle() styles.Style {
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "2px",
		Padding:       "6px",
		MaxHeight:     "236px",
		OverflowY:     "auto",
		BoxSizing:     "border-box",
		Extra: map[string]string{
			"scrollbar-width":     "thin",
			"scrollbar-color":     "#94a3b8 transparent",
			"overscroll-behavior": "contain",
		},
	}
}

// ComboOptionStyle styles each selectable option button inside the popover.
func ComboOptionStyle(selected, active, disabled bool) styles.Style {
	t := theme.Active
	primaryL := styles.Var("vx-primary", t.Light.Primary)
	primaryD := styles.Var("vx-primary", t.Dark.Primary)

	bgL, bgD := "transparent", "transparent"
	colorL, colorD := t.Light.BaseContent, t.Dark.BaseContent
	weight := t.Typography.WeightNormal

	if active && !disabled {
		bgL, bgD = "#f1f5f9", "#1e293b"
	}
	if selected {
		bgL = "color-mix(in srgb, " + primaryL + " 11%, transparent)"
		bgD = "color-mix(in srgb, " + primaryD + " 20%, transparent)"
		colorL = primaryL
		colorD = "#93c5fd"
		weight = t.Typography.WeightBold
	}

	opacity, cursor := "1", "pointer"
	if disabled {
		opacity, cursor = "0.45", "not-allowed"
		colorL, colorD = t.Light.BaseMuted, t.Dark.BaseMuted
	}

	return styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "10px",
		Width:          "100%",
		Padding:        "8px 10px",
		Border:         "none",
		Radius:         "8px",
		Bg:             bgL,
		Color:          colorL,
		FontFamily:     t.Typography.FontSans,
		FontSize:       t.Typography.TextSM,
		FontWeight:     weight,
		LineHeight:     "1.35",
		TextAlign:      "left",
		Cursor:         cursor,
		Opacity:        opacity,
		BoxSizing:      "border-box",
		Outline:        "none",
		MotionSafe: &styles.Style{
			Transition: "background-color 0.12s ease, color 0.12s ease",
		},
		Hover: &styles.Style{
			Bg: func() string {
				if disabled {
					return "transparent"
				}
				if selected {
					return "color-mix(in srgb, " + primaryL + " 15%, transparent)"
				}
				return "#f1f5f9"
			}(),
		},
		FocusVisible: &styles.Style{
			Outline:       "2px solid " + primaryL,
			OutlineOffset: "-2px",
		},
		ForcedColors: &styles.Style{
			FocusVisible: &styles.Style{
				Outline: "2px solid CanvasText",
			},
		},
		Dark: &styles.Style{
			Bg:    bgD,
			Color: colorD,
			Hover: &styles.Style{
				Bg: func() string {
					if disabled {
						return "transparent"
					}
					if selected {
						return "color-mix(in srgb, " + primaryD + " 26%, transparent)"
					}
					return "#1e293b"
				}(),
			},
		},
	}
}

// ComboOptionMainStyle stacks option label, badge, and description.
func ComboOptionMainStyle() styles.Style {
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "2px",
		MinWidth:      "0",
		Flex:          "1",
	}
}

// ComboOptionRowStyle aligns the option label and optional badge on one line.
func ComboOptionRowStyle() styles.Style {
	return styles.Style{
		Display:    "flex",
		AlignItems: "center",
		Gap:        "8px",
		MinWidth:   "0",
	}
}

// ComboOptionLabelStyle styles the primary option label.
func ComboOptionLabelStyle() styles.Style {
	return styles.Style{
		Overflow:     "hidden",
		TextOverflow: "ellipsis",
		WhiteSpace:   "nowrap",
	}
}

// ComboOptionDescStyle styles secondary description text beneath an option label.
func ComboOptionDescStyle() styles.Style {
	t := theme.Active
	return styles.Style{
		FontSize:     t.Typography.TextXS,
		FontWeight:   t.Typography.WeightNormal,
		Color:        t.Light.BaseMuted,
		Overflow:     "hidden",
		TextOverflow: "ellipsis",
		WhiteSpace:   "nowrap",
		Dark:         &styles.Style{Color: t.Dark.BaseMuted},
	}
}

// ComboOptionBadgeStyle styles an optional compact metadata tag beside an option label.
func ComboOptionBadgeStyle() styles.Style {
	t := theme.Active
	return styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Padding:    "1px 6px",
		Radius:     t.Radius.Pill,
		Bg:         t.Light.Base200,
		Border:     "1px solid " + t.Light.Base300,
		Color:      t.Light.BaseMuted,
		FontSize:   "0.6875rem",
		FontWeight: t.Typography.WeightMedium,
		LineHeight: "1.35",
		FlexShrink: "0",
		Dark: &styles.Style{
			Bg:     "#1e293b",
			Border: "1px solid #334155",
			Color:  t.Dark.BaseMuted,
		},
	}
}

// ComboCheckWrapStyle holds the selected checkmark icon.
func ComboCheckWrapStyle(selected bool) styles.Style {
	t := theme.Active
	opacity := "0"
	if selected {
		opacity = "1"
	}
	return styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		FlexShrink: "0",
		Opacity:    opacity,
		Color:      styles.Var("vx-primary", t.Light.Primary),
		Dark:       &styles.Style{Color: "#93c5fd"},
	}
}

// ComboEmptyStyle styles the no-results empty state inside the dropdown.
func ComboEmptyStyle() styles.Style {
	t := theme.Active
	return styles.Style{
		Padding:    "22px 12px",
		TextAlign:  "center",
		FontSize:   t.Typography.TextSM,
		Color:      t.Light.BaseMuted,
		LineHeight: "1.4",
		Dark:       &styles.Style{Color: t.Dark.BaseMuted},
	}
}

// ComboChipsWrapStyle wraps selected tag chips inside a MultiSelect trigger.
func ComboChipsWrapStyle() styles.Style {
	return styles.Style{
		Display:    "flex",
		FlexWrap:   "wrap",
		AlignItems: "center",
		Gap:        "5px",
		Flex:       "1",
		MinWidth:   "0",
	}
}

// ComboChipStyle styles a single selected value pill in MultiSelect.
func ComboChipStyle() styles.Style {
	t := theme.Active
	primaryL := styles.Var("vx-primary", t.Light.Primary)
	primaryD := styles.Var("vx-primary", t.Dark.Primary)
	return styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "4px",
		Padding:    "2px 6px 2px 8px",
		Radius:     t.Radius.Selector,
		Bg:         "color-mix(in srgb, " + primaryL + " 12%, transparent)",
		Border:     "1px solid color-mix(in srgb, " + primaryL + " 24%, transparent)",
		Color:      primaryL,
		FontSize:   t.Typography.TextXS,
		FontWeight: t.Typography.WeightMedium,
		LineHeight: "1.35",
		MaxWidth:   "180px",
		MotionSafe: &styles.Style{
			Transition: "opacity 0.14s ease, transform 0.14s ease",
		},
		Starting: &styles.Style{
			Opacity:   "0",
			Transform: "scale(0.9)",
		},
		Dark: &styles.Style{
			Bg:     "color-mix(in srgb, " + primaryD + " 22%, transparent)",
			Border: "1px solid color-mix(in srgb, " + primaryD + " 38%, transparent)",
			Color:  "#93c5fd",
		},
	}
}

// ComboChipLabelStyle truncates long chip labels safely.
func ComboChipLabelStyle() styles.Style {
	return styles.Style{
		Overflow:     "hidden",
		TextOverflow: "ellipsis",
		WhiteSpace:   "nowrap",
	}
}

// ComboChipRemoveStyle styles the inline dismiss button on a MultiSelect chip.
func ComboChipRemoveStyle() styles.Style {
	return styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Width:          "16px",
		Height:         "16px",
		Padding:        "0",
		Border:         "none",
		Radius:         "4px",
		Bg:             "transparent",
		Color:          "inherit",
		Cursor:         "pointer",
		Opacity:        "0.75",
		Hover:          &styles.Style{Opacity: "1", Bg: "rgba(37, 99, 235, 0.16)"},
	}
}

// ComboFooterStyle lays out summary count and bulk actions at the bottom of MultiSelect.
func ComboFooterStyle() styles.Style {
	t := theme.Active
	return styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "8px",
		Padding:        "8px 10px",
		BorderTop:      "1px solid " + t.Light.Base300,
		Bg:             t.Light.Base200,
		Dark: &styles.Style{
			BorderTop: "1px solid #1e293b",
			Bg:        "#0b1220",
		},
	}
}

// ComboFooterMetaStyle styles the selection counter in the MultiSelect footer.
func ComboFooterMetaStyle() styles.Style {
	t := theme.Active
	return styles.Style{
		FontSize:           t.Typography.TextXS,
		Color:              t.Light.BaseMuted,
		FontVariantNumeric: "tabular-nums",
		Dark:               &styles.Style{Color: t.Dark.BaseMuted},
	}
}

// ComboFooterActionsStyle groups footer action links.
func ComboFooterActionsStyle() styles.Style {
	return styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "8px",
	}
}

// ComboFooterBtnStyle styles footer text actions ("Select all", "Clear").
func ComboFooterBtnStyle() styles.Style {
	t := theme.Active
	return styles.Style{
		Padding:    "3px 6px",
		Border:     "none",
		Radius:     "5px",
		Bg:         "transparent",
		Color:      styles.Var("vx-primary", t.Light.Primary),
		FontFamily: t.Typography.FontSans,
		FontSize:   t.Typography.TextXS,
		FontWeight: t.Typography.WeightMedium,
		Cursor:     "pointer",
		Hover:      &styles.Style{Bg: "color-mix(in srgb, " + styles.Var("vx-primary", t.Light.Primary) + " 10%, transparent)"},
		Dark: &styles.Style{
			Color: "#93c5fd",
		},
	}
}
