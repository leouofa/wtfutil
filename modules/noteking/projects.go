package noteking

import (
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

type projectRow struct {
	name  string
	count int
}

// FormatProjects renders Standalone followed by projects sorted alphabetically
// with aligned, muted note counts suitable for tview.
func FormatProjects(stats *Stats, projects []Project) string {
	standaloneCount := 0
	if stats != nil {
		standaloneCount = stats.StandaloneNotes
	}

	sorted := make([]Project, len(projects))
	copy(sorted, projects)
	sort.Slice(sorted, func(i, j int) bool {
		li := strings.ToLower(sorted[i].Name)
		lj := strings.ToLower(sorted[j].Name)
		if li != lj {
			return li < lj
		}
		return sorted[i].Name < sorted[j].Name
	})

	rows := make([]projectRow, 0, len(sorted)+1)
	rows = append(rows, projectRow{name: "Standalone", count: standaloneCount})
	for _, p := range sorted {
		rows = append(rows, projectRow{name: p.Name, count: p.NotesCount})
	}

	maxWidth := 0
	for _, r := range rows {
		if w := utf8.RuneCountInString(r.name); w > maxWidth {
			maxWidth = w
		}
	}

	var b strings.Builder
	for i, r := range rows {
		if i > 0 {
			b.WriteByte('\n')
		}
		pad := maxWidth - utf8.RuneCountInString(r.name)
		fmt.Fprintf(&b, "%s%s  [gray](%d)[-]", escapeTview(r.name), strings.Repeat(" ", pad), r.count)
	}
	return b.String()
}
