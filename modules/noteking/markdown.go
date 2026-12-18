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
	escaped = inlineCodeRe.ReplaceAllString(escaped, "[yellow]$1[-]")
	escaped = boldRe.ReplaceAllString(escaped, "[::b]$1[::-]")
	return escaped
}

// FormatMarkdown converts markdown text (including checkboxes, headings, bullets, bold, and inline code)
// into tview-formatted text.
func FormatMarkdown(body string) string {
	lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	out := make([]string, 0, len(lines))

	inCodeBlock := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "```") {
			inCodeBlock = !inCodeBlock
			if inCodeBlock {
				out = append(out, "[gray]---[-]")
			} else {
				out = append(out, "[gray]---[-]")
			}
			continue
		}

		if inCodeBlock {
			out = append(out, "[yellow]  "+escapeTview(line)+"[-]")
			continue
		}

		// Headings
		if strings.HasPrefix(trimmed, "### ") {
			out = append(out, "[aqua::b]"+escapeTview(strings.TrimPrefix(trimmed, "### "))+"[-::-]")
			continue
		}
		if strings.HasPrefix(trimmed, "## ") {
			out = append(out, "[cyan::b]"+escapeTview(strings.TrimPrefix(trimmed, "## "))+"[-::-]")
			continue
		}
		if strings.HasPrefix(trimmed, "# ") {
			out = append(out, "[white::b]"+escapeTview(strings.TrimPrefix(trimmed, "# "))+"[-::-]")
			continue
		}

		// Checkboxes (preserve leading indentation)
		indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
		switch {
		case strings.HasPrefix(trimmed, "- [x] ") || strings.HasPrefix(trimmed, "- [X] ") ||
			strings.HasPrefix(trimmed, "* [x] ") || strings.HasPrefix(trimmed, "* [X] "):
			text := trimmed[6:]
			out = append(out, indent+"[green][✓][] "+formatInline(text))
			continue
		case strings.HasPrefix(trimmed, "- [ ] ") || strings.HasPrefix(trimmed, "* [ ] "):
			text := trimmed[6:]
			out = append(out, indent+"[red][ ][] "+formatInline(text))
			continue
		case strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* "):
			text := trimmed[2:]
			out = append(out, indent+"[white]•[-] "+formatInline(text))
			continue
		}

		out = append(out, formatInline(line))
	}

	for i, l := range out {
		out[i] = " " + l
	}

	return strings.Join(out, "\n")
}
