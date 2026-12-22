package theme

import (
	"html"
	"strings"
	"unicode"

	"github.com/newoxanamerym/GoVex/pkg/runtime"
)

var goxKeywords = map[string]bool{
	"mod": true, "from": true, "use": true, "export": true, "import": true,
	"component": true, "state": true, "derived": true, "func": true,
	"return": true, "if": true, "else": true, "for": true, "range": true,
	"switch": true, "case": true, "default": true, "true": true, "false": true,
	"nil": true, "string": true, "int": true, "bool": true, "map": true,
	"local": true,
}

var shCommands = map[string]bool{
	"govex": true, "go": true, "git": true, "cd": true, "add": true,
	"dev": true, "build": true, "check": true, "fmt": true,
}

func span(color, text string) string {
	return `<span style="color:` + color + `">` + html.EscapeString(text) + `</span>`
}

// Highlight renders HTML-escaped syntax-highlighted code for "gox" and "sh" blocks.
func Highlight(code, lang string) runtime.HTML {
	code = strings.TrimSpace(code)
	if strings.EqualFold(lang, "sh") || strings.EqualFold(lang, "bash") {
		return runtime.HTML(highlightShell(code))
	}
	return runtime.HTML(highlightGox(code))
}

func highlightShell(src string) string {
	var out strings.Builder
	lines := strings.Split(src, "\n")
	for li, line := range lines {
		if li > 0 {
			out.WriteByte('\n')
		}
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			out.WriteString(span("#64748b", line))
			continue
		}
		i := 0
		for i < len(line) {
			ch := line[i]
			if unicode.IsSpace(rune(ch)) {
				out.WriteByte(ch)
				i++
				continue
			}
			if ch == '-' {
				start := i
				for i < len(line) && !unicode.IsSpace(rune(line[i])) {
					i++
				}
				out.WriteString(span("#fcd34d", line[start:i]))
				continue
			}
			if ch == '"' || ch == '\'' {
				q := ch
				start := i
				i++
				for i < len(line) && line[i] != q {
					i++
				}
				if i < len(line) {
					i++
				}
				out.WriteString(span("#86efac", line[start:i]))
				continue
			}
			start := i
			for i < len(line) && !unicode.IsSpace(rune(line[i])) {
				i++
			}
			tok := line[start:i]
			if shCommands[tok] {
				out.WriteString(span("#c084fc", tok))
			} else if strings.Contains(tok, "/") || strings.Contains(tok, ".com") {
				out.WriteString(span("#7dd3fc", tok))
			} else {
				out.WriteString(html.EscapeString(tok))
			}
		}
	}
	return out.String()
}

func highlightGox(src string) string {
	var out strings.Builder
	n := len(src)
	i := 0
	inTag := false

	for i < n {
		ch := src[i]

		// Line comment //
		if ch == '/' && i+1 < n && src[i+1] == '/' {
			start := i
			for i < n && src[i] != '\n' {
				i++
			}
			out.WriteString(span("#64748b", src[start:i]))
			continue
		}

		// String literal "..."
		if ch == '"' {
			start := i
			i++
			for i < n {
				if src[i] == '\\' && i+1 < n {
					i += 2
					continue
				}
				if src[i] == '"' {
					i++
					break
				}
				i++
			}
			out.WriteString(span("#86efac", src[start:i]))
			continue
		}

		// JSX opening/closing tag <Tag or </Tag
		if ch == '<' && i+1 < n && (unicode.IsLetter(rune(src[i+1])) || src[i+1] == '/') {
			start := i
			i++
			if i < n && src[i] == '/' {
				i++
			}
			for i < n && (unicode.IsLetter(rune(src[i])) || unicode.IsDigit(rune(src[i])) || src[i] == '.' || src[i] == '_') {
				i++
			}
			out.WriteString(span("#7dd3fc", src[start:i]))
			inTag = true
			continue
		}

		// JSX tag close /> or >
		if inTag && ch == '/' && i+1 < n && src[i+1] == '>' {
			out.WriteString(span("#7dd3fc", "/>"))
			i += 2
			inTag = false
			continue
		}
		if inTag && ch == '>' {
			out.WriteString(span("#7dd3fc", ">"))
			i++
			inTag = false
			continue
		}

		// GoX arrow ->
		if ch == '-' && i+1 < n && src[i+1] == '>' {
			out.WriteString(span("#94a3b8", "->"))
			i += 2
			continue
		}

		// Identifier / keyword / JSX attribute
		if unicode.IsLetter(rune(ch)) || ch == '_' {
			start := i
			for i < n && (unicode.IsLetter(rune(src[i])) || unicode.IsDigit(rune(src[i])) || src[i] == '_' || (inTag && src[i] == '-')) {
				i++
			}
			word := src[start:i]
			switch {
			case inTag && i < n && src[i] == '=':
				out.WriteString(span("#fcd34d", word))
			case goxKeywords[word]:
				out.WriteString(span("#c084fc", word))
			case unicode.IsUpper(rune(word[0])):
				out.WriteString(span("#38bdf8", word))
			default:
				out.WriteString(html.EscapeString(word))
			}
			continue
		}

		// Numbers
		if unicode.IsDigit(rune(ch)) {
			start := i
			for i < n && (unicode.IsDigit(rune(src[i])) || src[i] == '.') {
				i++
			}
			out.WriteString(span("#fb923c", src[start:i]))
			continue
		}

		// Braces and punctuation
		if strings.ContainsRune("{}()=:", rune(ch)) {
			out.WriteString(span("#94a3b8", string(ch)))
			i++
			continue
		}

		out.WriteString(html.EscapeString(string(ch)))
		i++
	}

	return out.String()
}
