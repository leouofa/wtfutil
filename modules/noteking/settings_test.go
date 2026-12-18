package noteking

import "testing"

func TestResolveRemoteURL(t *testing.T) {
	t.Setenv("NOTEKING_REMOTE_URL", "http://env.example.com:3000")

	if got := ResolveRemoteURL(""); got != "http://env.example.com:3000" {
		t.Fatalf("expected env URL, got %q", got)
	}
	if got := ResolveRemoteURL("http://config.example.com"); got != "http://config.example.com" {
		t.Fatalf("expected config override URL, got %q", got)
	}
}
