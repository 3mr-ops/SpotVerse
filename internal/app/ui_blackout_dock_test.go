package app

import (
	"github.com/egoist/mygo/ui"
	"testing"
	"vinyl/internal/l10n"
)

// The Blackout play button used to almost touch the progress track.
func TestBlackoutDockSeparatesTransportFromSeek(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := playerBarTestApp(playerBarCase{})
			a.settings.AppTheme = carbonThemeID
			a.settings.Language = lang
			a.route = route{page: pageHome}
			a.nowPlaying = false
			r := ui.NewTester(a.view, 1760, 900)
			if lang == "ar" {
				r.SetDirection(ui.RightToLeft)
			}
			r.SetPreferences(ui.Preferences{ReduceMotion: true})
			for _, w := range []int{1760, 1280, 920} {
				r.SetSize(w, 900)
				r.Frame()
				play, ok := r.AccessByRole(ui.RoleButton, l10n.T("Play/Pause"))
				if !ok {
					t.Fatal("play control missing")
				}
				rail, ok := r.AccessByRole(ui.RoleSlider, l10n.T("Playback position"))
				if !ok {
					t.Fatal("seek control missing")
				}
				if gap := rail.Bounds.Y - (play.Bounds.Y + play.Bounds.H); gap < 5 {
					t.Fatalf("width %d leaves %.1f DIP between play and seek", w, gap)
				}
				if center := rail.Bounds.X + rail.Bounds.W*.5; center < float32(w)/2-12 || center > float32(w)/2+12 {
					t.Fatalf("width %d scrubber center is %.1f", w, center)
				}
			}
			saveTestFrame(t, r, "blackout-dock-room-"+lang+".png")
		})
	}
}
