//go:build windows && (amd64 || arm64) && !mygo_nowebview

package windows

import "testing"

func TestRenamedWebViewKeepsPrivateProfile(t *testing.T) {
	root := `C:\private-profile-fixture`
	want := webViewDataFolder(root, "Legacy QA", "")
	if got := webViewDataFolder(root, "Renamed QA", "Legacy QA"); got != want {
		t.Fatalf("profile path changed: %q, want %q", got, want)
	}
	if webViewDataFolder(root, "Renamed QA", "") == want {
		t.Fatal("default data path did not follow display name")
	}
}
