package ninjacrm

import (
	"os"

	"github.com/olebedev/config"
	"github.com/wtfutil/wtf/cfg"
)

const (
	defaultFocusable = false
	defaultTitle     = "NinjaCRM"
)

// Settings defines the configuration properties for this module.
type Settings struct {
	*cfg.Common

	endpoint  string
	remoteURL string
}

// NewSettingsFromYAML creates a new settings instance from a YAML config block.
func NewSettingsFromYAML(name string, ymlConfig *config.Config, globalConfig *config.Config) *Settings {
	settings := Settings{
		Common: cfg.NewCommonSettingsFromModule(name, defaultTitle, defaultFocusable, ymlConfig, globalConfig),

		endpoint:  ymlConfig.UString("endpoint", DefaultEndpoint),
		remoteURL: os.Getenv("NINJACRM_REMOTE_URL"),
	}

	return &settings
}
