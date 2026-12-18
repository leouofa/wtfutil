package macronx

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/wtfutil/wtf/view"
)

// Widget represents the wtfutil widget for Macronx inbox counts.
type Widget struct {
	view.TextWidget

	client   *Client
	settings *Settings
	counts   InboxCounts
	err      error
}

// NewWidget creates and initializes a new Macronx widget.
func NewWidget(tviewApp *tview.Application, redrawChan chan bool, pages *tview.Pages, settings *Settings) *Widget {
	widget := &Widget{
		TextWidget: view.NewTextWidget(tviewApp, redrawChan, pages, settings.Common),
		client:     NewClient(settings.apiURL, settings.apiToken),
		settings:   settings,
	}

	widget.initializeKeyboardControls()

	return widget
}

// Refresh fetches the latest inbox counts from the Macronx API and redraws the widget.
func (widget *Widget) Refresh() {
	counts, err := widget.client.FetchInboxCounts()
	widget.counts = counts
	widget.err = err

	widget.display()
}

func (widget *Widget) display() {
	widget.Redraw(func() (string, string, bool) {
		title := widget.CommonSettings().Title

		if widget.err != nil {
			return title, fmt.Sprintf("[red]Error: %v[white]", widget.err), false
		}

		content := fmt.Sprintf(
			" [yellow]Unprocessed:[white] %d\n [green]Processed:[white]   %d\n [gray]Archived:[white]    %d",
			widget.counts.Unprocessed,
			widget.counts.Processed,
			widget.counts.Archived,
		)

		return title, content, false
	})
}

func (widget *Widget) initializeKeyboardControls() {
	widget.SetKeyboardChar("r", widget.Refresh, "Refresh widget")
	widget.View.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Rune() == 'r' {
			widget.Refresh()
			return nil
		}
		return event
	})
}
