package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

func TestMaterialIdentityAcrossViews(t *testing.T) {
	for _, tc := range []struct{ theme, locale string }{
		{"material-light", "en"},
		{"material-dark", "ar"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			old := i18n.Locale()
			i18n.SetLocaleFunc(func() string { return tc.locale })
			t.Cleanup(func() { i18n.SetLocaleFunc(func() string { return old }) })
			a, tt, _ := playingApp()
			a.settings.AppTheme, a.settings.IconPack = tc.theme, "rounded"
			a.homeSections = testSections(2)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			if tc.locale == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Frame()
			if a.pal.material == nil {
				t.Fatal("app theme did not reach root")
			}
			if n := framesAt(a, tt, 12*time.Second); n > 3 {
				t.Fatalf("static material home requested %d frames", n)
			}
			saveTestFrame(t, tt, "material-home-"+tc.locale+".png")
			a.open(route{page: pageSettings})
			tt.Frame()
			if _, ok := tt.Find(l10n.T("Icon pack")); !ok {
				t.Fatal("independent icon option not accessible")
			}
			saveTestFrame(t, tt, "material-settings-"+tc.locale+".png")
			a.nowPlaying, a.npPane = true, paneLyrics
			tt.Frame()
			saveTestFrame(t, tt, "material-lyrics-"+tc.locale+".png")
			a.nowPlaying = false
			a.settings.AppTheme = ""
			tt.Frame()
			if a.pal.material != nil || a.settings.IconPack != "rounded" {
				t.Fatal("returning to standard theme changed independent icon choice")
			}
		})
	}
}
