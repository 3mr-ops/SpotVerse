package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

// A medium-length song title gets room in the player with the sidebar expanded.
func TestBottomPlayerTitleAtCompactWidth(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.SidebarWidth = 246
	a.connect = &connectState{}
	a.pl.Cue([]spotify.Track{{ID: "test", Name: "Flashout Freestyle", Duration: 180000}})
	for _, width := range []int{1160, 1320, 1600} {
		view := ui.NewTester(a.view, width, 850)
		view.Frame()
		title, ok := view.Find("Flashout Freestyle")
		if !ok || title.W < 118 {
			t.Fatalf("at %d px the bottom player clipped the title to a %g px box", width, title.W)
		}
	}
}
