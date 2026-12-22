package theme

// Palette defines the semantic color tokens for a VexUI theme mode.
type Palette struct {
	Base100          string
	Base200          string
	Base300          string
	BaseContent      string
	BaseMuted        string
	Border           string
	Primary          string
	PrimaryHover     string
	PrimaryContent   string
	Secondary        string
	SecondaryHover   string
	SecondaryContent string
	Accent           string
	AccentHover      string
	AccentContent    string
	Info             string
	InfoContent      string
	Success          string
	SuccessContent   string
	Warning          string
	WarningContent   string
	Error            string
	ErrorHover       string
	ErrorContent     string
	FocusRing        string
}

// Spacing holds the core spacing scale tokens.
type Spacing struct {
	XS string
	SM string
	MD string
	LG string
	XL string
}

// Radius holds border-radius tokens inspired by daisyUI's semantic slots.
type Radius struct {
	Box      string
	Field    string
	Selector string
	Pill     string
}

// Typography holds core font family, size, and weight tokens.
type Typography struct {
	FontSans     string
	TextXS       string
	TextSM       string
	TextMD       string
	TextLG       string
	WeightNormal string
	WeightMedium string
	WeightBold   string
}

// Shadow holds elevation tokens.
type Shadow struct {
	None string
	SM   string
	MD   string
	LG   string
}

// LightPalette provides the default accessible light-mode palette.
var LightPalette = Palette{
	Base100:          "#ffffff",
	Base200:          "#f8fafc",
	Base300:          "#e2e8f0",
	BaseContent:      "#0f172a",
	BaseMuted:        "#475569",
	Border:           "#cbd5e1",
	Primary:          "#2563eb",
	PrimaryHover:     "#1d4ed8",
	PrimaryContent:   "#ffffff",
	Secondary:        "#7c3aed",
	SecondaryHover:   "#6d28d9",
	SecondaryContent: "#ffffff",
	Accent:           "#0d9488",
	AccentHover:      "#0f766e",
	AccentContent:    "#ffffff",
	Info:             "#0284c7",
	InfoContent:      "#ffffff",
	Success:          "#16a34a",
	SuccessContent:   "#ffffff",
	Warning:          "#d97706",
	WarningContent:   "#ffffff",
	Error:            "#dc2626",
	ErrorHover:       "#b91c1c",
	ErrorContent:     "#ffffff",
	FocusRing:        "rgba(37, 99, 235, 0.35)",
}

// DarkPalette provides the default accessible dark-mode palette (body.dark).
var DarkPalette = Palette{
	Base100:          "#0f172a",
	Base200:          "#1e293b",
	Base300:          "#334155",
	BaseContent:      "#f8fafc",
	BaseMuted:        "#94a3b8",
	Border:           "#475569",
	Primary:          "#3b82f6",
	PrimaryHover:     "#60a5fa",
	PrimaryContent:   "#ffffff",
	Secondary:        "#8b5cf6",
	SecondaryHover:   "#a78bfa",
	SecondaryContent: "#ffffff",
	Accent:           "#14b8a6",
	AccentHover:      "#2dd4bf",
	AccentContent:    "#042f2e",
	Info:             "#38bdf8",
	InfoContent:      "#082f49",
	Success:          "#22c55e",
	SuccessContent:   "#052e16",
	Warning:          "#f59e0b",
	WarningContent:   "#451a03",
	Error:            "#ef4444",
	ErrorHover:       "#f87171",
	ErrorContent:     "#ffffff",
	FocusRing:        "rgba(96, 165, 250, 0.45)",
}

// DefaultSpacing is the default VexUI spacing scale.
var DefaultSpacing = Spacing{
	XS: "4px",
	SM: "8px",
	MD: "12px",
	LG: "16px",
	XL: "24px",
}

// DefaultRadius is the default VexUI border-radius scale.
var DefaultRadius = Radius{
	Box:      "12px",
	Field:    "8px",
	Selector: "6px",
	Pill:     "9999px",
}

// DefaultTypography is the default VexUI typography scale.
var DefaultTypography = Typography{
	FontSans:     "system-ui, -apple-system, BlinkMacSystemFont, \"Segoe UI\", Roboto, sans-serif",
	TextXS:       "0.75rem",
	TextSM:       "0.875rem",
	TextMD:       "0.9375rem",
	TextLG:       "1.0625rem",
	WeightNormal: "400",
	WeightMedium: "500",
	WeightBold:   "600",
}

// DefaultShadow is the default VexUI elevation scale.
var DefaultShadow = Shadow{
	None: "none",
	SM:   "0 1px 2px rgba(15, 23, 42, 0.06)",
	MD:   "0 4px 12px rgba(15, 23, 42, 0.08)",
	LG:   "0 10px 28px rgba(15, 23, 42, 0.12)",
}
