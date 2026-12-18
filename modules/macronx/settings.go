package macronx

import (
	"os"

	"github.com/olebedev/config"
	"github.com/wtfutil/wtf/cfg"
)

const (
	defaultTitle = "Macronx"
)

// Settings defines the configuration options for the macronx module.
type Settings struct {
	*cfg.Common

	apiURL   string
	apiToken string
}

// NewSettingsFromYAML creates a new Settings instance from YAML configuration and environment variables.
func NewSettingsFromYAML(name string, ymlConfig *config.Config, globalConfig *config.Config) *Settings {
	settings := &Settings{
		Common: cfg.NewCommonSettingsFromModule(name, defaultTitle, true, ymlConfig, globalConfig),
	}

	settings.apiURL = ymlConfig.UString("apiURL", os.Getenv("MACRONX_API_URL"))
	settings.apiToken = ymlConfig.UString("apiToken", os.Getenv("MACRONX_API_TOKEN"))

	return settings
}
