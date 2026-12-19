
package noteking

import (
	"github.com/olebedev/config"
	"github.com/wtfutil/wtf/cfg"
)

// Settings defines the configuration properties for the noteking module.
type Settings struct {
	*cfg.Common

	NoteID    int    `help:"The ID of the noteking note to display."`
	Mode      string `help:"Widget mode: 'note' (default) or 'projects'."`
	RemoteURL string `help:"Optional override for NOTEKING_REMOTE_URL."`
}

// NewSettingsFromYAML creates a new Settings instance from wtfutil's config.yml.
func NewSettingsFromYAML(name string, ymlConfig *config.Config, globalConfig *config.Config) *Settings {
	settings := Settings{
		Common: cfg.NewCommonSettingsFromModule(name, defaultTitle, true, ymlConfig, globalConfig),
		NoteID: ymlConfig.UInt("noteId", 0),
		Mode:   ymlConfig.UString("mode", "note"),
	}

	settings.RemoteURL = ResolveRemoteURL(ymlConfig.UString("remoteUrl", ""))

	return &settings
}
