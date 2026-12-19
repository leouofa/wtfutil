package ninjacrm

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/rivo/tview"
	"github.com/wtfutil/wtf/view"
)

const categoryCacheTTL = 5 * time.Minute

// Widget is the container for NinjaCRM lead summary data.
type Widget struct {
	view.TextWidget

	settings *Settings

	categoryCacheMu sync.Mutex
	categoryCache   map[int]string
	categoryCacheAt time.Time
}

// NewWidget creates a new instance of the NinjaCRM widget.
func NewWidget(tviewApp *tview.Application, redrawChan chan bool, pages *tview.Pages, settings *Settings) *Widget {
	widget := &Widget{
		TextWidget: view.NewTextWidget(tviewApp, redrawChan, pages, settings.Common),

		settings: settings,
	}

	return widget
}

// Refresh fetches leads from NinjaCRM and updates the widget display.
func (widget *Widget) Refresh() {
	if widget.Disabled() {
		return
	}

	categoryNames, cacheFresh := widget.cachedCategories()

	var (
		leads     []Lead
		leadsErr  error
		fetched   map[int]string
		fetchErr  error
		fetchCats = !cacheFresh
	)

	if fetchCats {
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			leads, leadsErr = FetchLeads(widget.settings.remoteURL, widget.settings.endpoint)
		}()
		go func() {
			defer wg.Done()
			fetched, fetchErr = FetchCategories(widget.settings.remoteURL)
		}()
		wg.Wait()

		if fetchErr == nil {
			categoryNames = fetched
			widget.setCachedCategories(fetched)
		}
	} else {
		leads, leadsErr = FetchLeads(widget.settings.remoteURL, widget.settings.endpoint)
	}

	if leadsErr != nil {
		widget.Redraw(func() (string, string, bool) {
			return widget.CommonSettings().Title, fmt.Sprintf("[red]Error:[white] %v", leadsErr), false
		})
		return
	}

	summaries, total := SummarizeLeads(leads, categoryNames)
	content := formatSummaries(summaries, total)

	widget.Redraw(func() (string, string, bool) {
		return widget.CommonSettings().Title, content, false
	})
}

func (widget *Widget) cachedCategories() (map[int]string, bool) {
	widget.categoryCacheMu.Lock()
	defer widget.categoryCacheMu.Unlock()

	if widget.categoryCache != nil && time.Since(widget.categoryCacheAt) < categoryCacheTTL {
		return widget.categoryCache, true
	}
	return widget.categoryCache, false
}

func (widget *Widget) setCachedCategories(names map[int]string) {
	widget.categoryCacheMu.Lock()
	defer widget.categoryCacheMu.Unlock()

	widget.categoryCache = names
	widget.categoryCacheAt = time.Now()
}

func formatSummaries(summaries []CategorySummary, total int) string {
	var b strings.Builder

	fmt.Fprintf(&b, "[yellow]Total Leads:[white] %d\n", total)
	if len(summaries) == 0 {
		b.WriteString("\nNo leads found.\n")
		return b.String()
	}

	for _, cat := range summaries {
		fmt.Fprintf(&b, "\n[green]%s[white] (%d)\n", cat.Category, cat.Total)
		for i, s := range cat.Stages {
			branch := "├─"
			if i == len(cat.Stages)-1 {
				branch = "└─"
			}
			fmt.Fprintf(&b, "  %s %s: [cyan]%d[white]\n", branch, s.Stage, s.Count)
		}
	}

	return b.String()
}
