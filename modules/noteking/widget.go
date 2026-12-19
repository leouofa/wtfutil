
package noteking

import (
	"fmt"

	"github.com/rivo/tview"
	"github.com/wtfutil/wtf/view"
)

// Widget displays a single noteking note in wtfutil.
type Widget struct {
	view.TextWidget

	settings *Settings
}

// NewWidget creates a new instance of the noteking widget.
func NewWidget(tviewApp *tview.Application, redrawChan chan bool, pages *tview.Pages, settings *Settings) *Widget {
	widget := Widget{
		TextWidget: view.NewTextWidget(tviewApp, redrawChan, pages, settings.Common),
		settings:   settings,
	}

	widget.View.SetScrollable(true)
	widget.View.SetWrap(true)
	widget.View.SetWordWrap(true)

	return &widget
}

// Refresh fetches data from noteking and updates the widget display.
func (widget *Widget) Refresh() {
	if widget.settings.Mode == "projects" {
		widget.refreshProjects()
		return
	}

	note, err := FetchNote(widget.settings.RemoteURL, widget.settings.NoteID)
	if err != nil {
		widget.Redraw(func() (string, string, bool) {
			return widget.CommonSettings().Title, fmt.Sprintf("[red]Error:[-] %s", escapeTview(err.Error())), true
		})
		return
	}

	title := widget.CommonSettings().Title
	if note.Title != "" {
		title = note.Title
	}

	content := FormatMarkdown(note.Body)
	widget.Redraw(func() (string, string, bool) {
		return title, content, true
	})
}

func (widget *Widget) refreshProjects() {
	stats, err := FetchStats(widget.settings.RemoteURL)
	if err != nil {
		widget.Redraw(func() (string, string, bool) {
			return widget.CommonSettings().Title, fmt.Sprintf("[red]Error:[-] %s", escapeTview(err.Error())), true
		})
		return
	}

	projects, err := FetchProjects(widget.settings.RemoteURL)
	if err != nil {
		widget.Redraw(func() (string, string, bool) {
			return widget.CommonSettings().Title, fmt.Sprintf("[red]Error:[-] %s", escapeTview(err.Error())), true
		})
		return
	}

	title := widget.CommonSettings().Title
	if title == "" {
		title = "Projects"
	}

	content := FormatProjects(stats, projects)
	widget.Redraw(func() (string, string, bool) {
		return title, content, true
	})
}
