package noteking

import (
	"os"
	"strings"
)

const defaultTitle = "Noteking"

// ResolveRemoteURL returns configOverride if non-empty, otherwise falls back to NOTEKING_REMOTE_URL.
func ResolveRemoteURL(configOverride string) string {
	if v := strings.TrimSpace(configOverride); v != "" {
		return v
	}
	return strings.TrimSpace(os.Getenv("NOTEKING_REMOTE_URL"))
}
