package doer

import (
	"context"
	"fmt"
	"strings"
)

// Widget manages fetching and rendering Doer todo counts for wtfutil.
type Widget struct {
	settings *Settings
	client   *Client
}

// NewWidget creates a new Doer widget with the given settings.
func NewWidget(settings *Settings) *Widget {
	if settings == nil {
		settings = NewSettingsFromEnv()
	}
	return &Widget{
		settings: settings,
		client:   NewClient(settings.RemoteURL),
	}
}

// Title returns the widget title.
func (w *Widget) Title() string {
	if w.settings.Title != "" {
		return w.settings.Title
	}
	return defaultTitle
}

// Content fetches the latest summary from Doer and returns formatted tview text.
func (w *Widget) Content(ctx context.Context) string {
	summary, err := w.client.FetchSummary(ctx)
	if err != nil {
		return RenderError(err)
	}
	return RenderSummary(summary)
}

// RenderSummary formats the aggregated todo counts and per-list breakdown
// using tview color tags for wtfutil.
func RenderSummary(summary *Summary) string {
	if summary == nil {
		return "[yellow]No data[white]\n"
	}

	var b strings.Builder
	b.Grow(64 + len(summary.Lists)*48)
	fmt.Fprintf(&b, " [white]Total:[white] [green]%d done[white] / [yellow]%d not done[white] (%d total)\n",
		summary.TotalDone, summary.TotalNotDone, summary.Total)

	if len(summary.Lists) == 0 {
		b.WriteString("\n [gray]No todo lists found[white]\n")
		return b.String()
	}

	b.WriteString("\n")
	for _, list := range summary.Lists {
		done, _, total := list.Counts()
		title := list.Title
		if title == "" {
			title = fmt.Sprintf("List #%d", list.ID)
		}
		fmt.Fprintf(&b, " [aqua]%s[white]: %d/%d done\n", title, done, total)
	}

	return b.String()
}

// RenderError formats an error message for display inside the wtfutil widget.
func RenderError(err error) string {
	return fmt.Sprintf("[red]Error:[white] %v\n", err)
}
