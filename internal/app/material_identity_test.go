package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

func TestPersonalizedIdentityAcrossViews(t *testing.T) {
	for _, tc := range []struct{ theme, locale string }{
		{"material-light", "en"},
		{"material-dark", "ar"},
		{"midnight", "en"},
		{"studio-paper", "en"},
		{"studio-paper", "ar"},
		{"signal", "ar"},
	} {
		t.Run(tc.theme+"_"+tc.locale, func(t *testing.T) {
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
			if a.pal.identity == nil {
				t.Fatal("app theme did not reach root")
			}
			if n := framesAt(a, tt, 12*time.Second); n > 3 {
				t.Fatalf("static themed home requested %d frames", n)
			}
			saveTestFrame(t, tt, "identity-home-"+tc.theme+"-"+tc.locale+".png")
			a.open(route{page: pageSettings})
			tt.Frame()
			if _, ok := tt.Find(l10n.T("Icon pack")); !ok {
				t.Fatal("independent icon option not accessible")
			}
			saveTestFrame(t, tt, "identity-settings-"+tc.theme+"-"+tc.locale+".png")
			a.nowPlaying, a.npPane = true, paneLyrics
			tt.Frame()
			saveTestFrame(t, tt, "identity-lyrics-"+tc.theme+"-"+tc.locale+".png")
			a.nowPlaying = false
			a.settings.AppTheme = ""
			tt.Frame()
			if a.pal.identity != nil || a.settings.IconPack != "rounded" {
				t.Fatal("returning to standard theme changed independent icon choice")
			}
		})
	}
}
