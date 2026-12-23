package theme

import "strings"

// PropDoc describes a single component prop row displayed in PropsTable on doc pages.
type PropDoc struct {
	Name        string
	Type        string
	Default     string
	Description string
}

// Prop builds a PropDoc entry concisely for documentation pages.
func Prop(name, typ, def, desc string) PropDoc {
	return PropDoc{
		Name:        name,
		Type:        typ,
		Default:     def,
		Description: desc,
	}
}

// SplitPropNames splits grouped prop names like "prefix / suffix" into individual
// trimmed identifiers so each can be rendered in its own code badge.
func SplitPropNames(name string) []string {
	parts := strings.Split(name, "/")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 && strings.TrimSpace(name) != "" {
		return []string{strings.TrimSpace(name)}
	}
	return out
}
