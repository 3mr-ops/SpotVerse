package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

func TestLiquidChromeAccessibilityAndGeometry(t *testing.T) {
	for _, lang := range []string{"en", "ar", "ja"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			a := portraitTestApp(rtl)
			a.settings.Language = lang
			a.settings.AppTheme = chromeThemeID
			a.homeSections = matrixProofShelves(a, rtl)
			a.route = route{page: pageHome}
			a.nowPlaying = false
			r := ui.NewTester(a.view, 1440, 880)
			if rtl {
				r.SetDirection(ui.RightToLeft)
			}
			r.SetPreferences(ui.Preferences{ReduceMotion: true})
			stable := func() { r.Frame(); r.Advance(300 * time.Millisecond); r.Frame() }
			stable()
			if !a.chromeActive() || a.carbonActive() {
				t.Fatal("Chrome theme is not isolated")
			}
			must := func(role ui.Role, label string) {
				t.Helper()
				e, ok := r.AccessByRole(role, l10n.T(label))
				if !ok || e.Bounds.W <= 2 || e.Bounds.H <= 2 {
					t.Fatalf("missing interactive surface: %q %+v", label, e)
				}
			}
			must(ui.RoleHeading, "Your shortcuts")
			saveTestFrame(t, r, "liquid-chrome-home-"+lang+".png")
			a.nowPlaying = true
			a.npPane = paneLyrics
			r.Move(620, 22)
			stable()
			if !a.chromePlayerActive(1440, 880) {
				t.Fatal("chrome player was not selected")
			}
			must(ui.RoleSlider, "Playback position")
			must(ui.RoleSlider, "Volume")
			must(ui.RoleButton, "Play/Pause")
			saveTestFrame(t, r, "liquid-chrome-reader-"+lang+".png")
			r.SetSize(730, 790)
			r.SetPreferences(ui.Preferences{HighContrast: true, ReduceMotion: true})
			stable()
			must(ui.RoleButton, "Play/Pause")
			must(ui.RoleSlider, "Playback position")
		})
	}
}
