package noteking

import (
	"strings"
	"testing"
)

func TestFormatMarkdown(t *testing.T) {
	input := strings.Join([]string{
		"# Main Title",
		"## Section",
		"- [ ] Todo item with **bold** and `code`",
		"- [x] Done item",
		"- Bullet [bracket]",
	}, "\n")

	got := FormatMarkdown(input)

	checks := []string{
		" [white::b]Main Title[-::-]",
		" [cyan::b]Section[-::-]",
		" [red][ ][] Todo item with [::b]bold[::-] and [yellow]code[-]",
		" [green][✓][] Done item",
		" [white]•[-] Bullet [[]bracket]",
	}

	for _, want := range checks {
		if !strings.Contains(got, want) {
			t.Errorf("expected output to contain %q, got:\n%s", want, got)
		}
	}
}

func BenchmarkFormatMarkdown(b *testing.B) {
	input := strings.Repeat(strings.Join([]string{
		"# Main Title",
		"## Section",
		"### Subsection",
		"Plain paragraph line without any special formatting.",
		"- [ ] Todo item with **bold** and `code`",
		"- [x] Done item",
		"- Bullet [bracket]",
		"```go",
		"func main() { fmt.Println(\"hello\") }",
		"```",
	}, "\n")+"\n", 10)

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = FormatMarkdown(input)
	}
}
