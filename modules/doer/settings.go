package doer

import (
	"os"
	"strings"
)

const (
	defaultTitle           = "Doer"
	defaultRefreshInterval = 300
	envRemoteURL           = "DOER_REMOTE_URL"
)

// Settings holds configuration for the Doer wtfutil module.
type Settings struct {
	Title           string
	RemoteURL       string
	RefreshInterval int
	Enabled         bool
}

// NewSettingsFromEnv creates Settings using DOER_REMOTE_URL from the environment.
func NewSettingsFromEnv() *Settings {
	return &Settings{
		Title:           defaultTitle,
		RemoteURL:       strings.TrimSpace(os.Getenv(envRemoteURL)),
		RefreshInterval: defaultRefreshInterval,
		Enabled:         true,
	}
}
