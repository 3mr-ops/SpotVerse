package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestMidnightDeskHomeResponsive(t *testing.T) {
	for _, tc := range []struct {
		lang  string
		width int
		wide  bool
	}{{"en", 1350, true}, {"ar", 1350, true}, {"ar", 780, false}} {
		t.Run(tc.lang+map[bool]string{true: "-wide", false: "-narrow"}[tc.wide], func(t *testing.T) {
			testLanguage(t, tc.lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language = tc.lang
			a.settings.AppTheme = "midnight"
			a.route = route{page: pageHome}
			a.homeSections = testSections(1)
			a.homeSections[0].Title = "Synthetic shelf"
			a.played = []spotify.Track{statsSong("LeadTrack", "Evening side A", "singer", "record"), statsSong("OtherTrack", "Evening side B", "singer", "record")}
			v := ui.NewTester(a.view, tc.width, 1160)
			if tc.lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			v.Frame()
			v.Advance(time.Second)
			v.Frame()
			shortcuts, ok := v.Find(l10n.T("Your shortcuts"))
			recent, ok2 := v.Find(l10n.T("Recently played") + " \u00b7 " + l10n.T("Songs"))
			if !ok || !ok2 || !v.HasText("Evening side A") || !v.HasText("Synthetic shelf") || !v.HasText(l10n.T("Cover Wall")) || a.pl.Current() != nil {
				t.Fatal("desk composition, existing Home routes, or playback state missing")
			}
			if tc.wide {
				if max(shortcuts.Y-recent.Y, recent.Y-shortcuts.Y) > 24 || (tc.lang == "ar" && shortcuts.X <= recent.X) || (tc.lang == "en" && recent.X <= shortcuts.X) {
					t.Fatalf("wrong pane order: %v / %v", shortcuts, recent)
				}
			} else if recent.Y <= shortcuts.Y+24 {
				t.Fatalf("desk must stack at narrow width: %v / %v", shortcuts, recent)
			}
			if n := framesAt(a, v, 12*time.Second); n > 3 {
				t.Fatalf("static desk requested %d frames", n)
			}
			saveTestFrame(t, v, "midnight-desk-"+tc.lang+map[bool]string{true: "-wide", false: "-narrow"}[tc.wide]+".png")
			a.settings.AppTheme = ""
			v.Frame()
			if v.HasText(l10n.T("Your shortcuts")) || !v.HasText("Synthetic shelf") {
				t.Fatal("default composition accidentally changed")
			}
		})
	}
}
