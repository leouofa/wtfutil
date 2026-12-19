package noteking

import (
	"regexp"
	"strings"
)

var (
	boldRe       = regexp.MustCompile(`\*\*(.+?)\*\*`)
	inlineCodeRe = regexp.MustCompile("`([^`]+)`")
)

// escapeTview escapes square brackets in plain text so tview does not treat them as style tags.
func escapeTview(s string) string {
	return strings.ReplaceAll(s, "[", "[[]")
}

// formatInline applies inline markdown formatting (bold, inline code) after escaping tview brackets.
func formatInline(s string) string {
	escaped := escapeTview(s)
	if strings.ContainsRune(escaped, '`') {
		escaped = inlineCodeRe.ReplaceAllString(escaped, "[yellow]$1[-]")
	}
	if strings.Contains(escaped, "**") {
		escaped = boldRe.ReplaceAllString(escaped, "[::b]$1[::-]")
	}
	return escaped
}

// FormatMarkdown converts markdown text (including checkboxes, headings, bullets, bold, and inline code)
// into tview-formatted text.
func FormatMarkdown(body string) string {
	var b strings.Builder
	b.Grow(len(body) + 64)

	inCodeBlock := false
	first := true
	rest := body
	for {
		var line string
		idx := strings.IndexByte(rest, '\n')
		if idx >= 0 {
			line = rest[:idx]
			rest = rest[idx+1:]
		} else {
			line = rest
		}
		if len(line) > 0 && line[len(line)-1] == '\r' {
			line = line[:len(line)-1]
		}

		if !first {
			b.WriteByte('\n')
		}
		first = false
		b.WriteByte(' ')

		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "```") {
			inCodeBlock = !inCodeBlock
			b.WriteString("[gray]---[-]")
		} else if inCodeBlock {
			b.WriteString("[yellow]  ")
			b.WriteString(escapeTview(line))
			b.WriteString("[-]")
		} else if strings.HasPrefix(trimmed, "### ") {
			b.WriteString("[aqua::b]")
			b.WriteString(escapeTview(strings.TrimPrefix(trimmed, "### ")))
			b.WriteString("[-::-]")
		} else if strings.HasPrefix(trimmed, "## ") {
			b.WriteString("[cyan::b]")
			b.WriteString(escapeTview(strings.TrimPrefix(trimmed, "## ")))
			b.WriteString("[-::-]")
		} else if strings.HasPrefix(trimmed, "# ") {
			b.WriteString("[white::b]")
			b.WriteString(escapeTview(strings.TrimPrefix(trimmed, "# ")))
			b.WriteString("[-::-]")
		} else {
			// Checkboxes (preserve leading indentation)
			indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
			switch {
			case strings.HasPrefix(trimmed, "- [x] ") || strings.HasPrefix(trimmed, "- [X] ") ||
				strings.HasPrefix(trimmed, "* [x] ") || strings.HasPrefix(trimmed, "* [X] "):
				b.WriteString(indent)
				b.WriteString("[green][✓][] ")
				b.WriteString(formatInline(trimmed[6:]))
			case strings.HasPrefix(trimmed, "- [ ] ") || strings.HasPrefix(trimmed, "* [ ] "):
				b.WriteString(indent)
				b.WriteString("[red][ ][] ")
				b.WriteString(formatInline(trimmed[6:]))
			case strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* "):
				b.WriteString(indent)
				b.WriteString("[white]•[-] ")
				b.WriteString(formatInline(trimmed[2:]))
			default:
				b.WriteString(formatInline(line))
			}
		}

		if idx < 0 {
			break
		}
	}

	return b.String()
}
