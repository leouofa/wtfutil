package doer

import (
	"context"
	"os"
	"strings"

	"github.com/olebedev/config"
	"github.com/rivo/tview"
	"github.com/wtfutil/wtf/cfg"
	"github.com/wtfutil/wtf/view"
)

// WtfSettings wraps cfg.Common with Doer-specific configuration.
type WtfSettings struct {
	*cfg.Common
	RemoteURL string
}

// NewSettingsFromYAML creates WtfSettings from wtfutil's YAML config and DOER_REMOTE_URL.
func NewSettingsFromYAML(name string, ymlConfig *config.Config, globalConfig *config.Config) *WtfSettings {
	common := cfg.NewCommonSettingsFromModule(name, defaultTitle, true, ymlConfig, globalConfig)
	remoteURL := strings.TrimSpace(os.Getenv(envRemoteURL))
	if remoteURL == "" {
		remoteURL = strings.TrimSpace(ymlConfig.UString("remoteURL", ""))
	}
	return &WtfSettings{
		Common:    common,
		RemoteURL: remoteURL,
	}
}

// WtfWidget is the wtfutil TextWidget wrapper for the Doer module.
type WtfWidget struct {
	view.TextWidget
	doer     *Widget
	settings *WtfSettings
}

// NewWtfWidget creates a new wtfutil Doer widget.
func NewWtfWidget(tviewApp *tview.Application, redrawChan chan bool, settings *WtfSettings) *WtfWidget {
	widget := &WtfWidget{
		TextWidget: view.NewTextWidget(tviewApp, redrawChan, nil, settings.Common),
		doer: NewWidget(&Settings{
			Title:           settings.Title,
			RemoteURL:       settings.RemoteURL,
			RefreshInterval: int(settings.RefreshInterval.Seconds()),
			Enabled:         settings.Enabled,
		}),
		settings: settings,
	}
	return widget
}

// Refresh fetches the latest Doer todo summary and redraws the widget.
func (w *WtfWidget) Refresh() {
	content := w.doer.Content(context.Background())
	w.Redraw(func() (string, string, bool) {
		return w.CommonSettings().Title, content, false
	})
}
