package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

func TestCarbonHybridHomeAndAppearance(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			a := portraitTestApp(rtl)
			a.settings.AppTheme = carbonThemeID
			a.settings.Language = lang
			a.homeSections = matrixProofShelves(a, rtl)
			a.route = route{page: pageHome}
			a.nowPlaying = false
			r := ui.NewTester(a.view, 1440, 880)
			if rtl {
				r.SetDirection(ui.RightToLeft)
			}
			r.SetPreferences(ui.Preferences{ReduceMotion: true})
			r.Frame()
			click(t, r, l10n.T("Broadcast Grid"))
			r.Frame()
			r.Advance(300 * time.Millisecond)
			r.Frame()
			if a.settings.CarbonHome != carbonGridHome {
				t.Fatal("Home selector did not change layout")
			}
			if !r.HasText(l10n.T("Your library")) {
				t.Fatal("wide Broadcast Grid lost its library module")
			}
			saveTestFrame(t, r, fmt.Sprintf("carbon-grid-home-%s.png", lang))
			r.SetSize(730, 790)
			r.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: true})
			r.Frame()
			if _, ok := r.AccessByRole(ui.RoleButton, l10n.T("Blackout")); !ok {
				t.Fatal("compact layout lost its switch")
			}
			click(t, r, l10n.T("Blackout"))
			r.Frame()
			if a.settings.CarbonHome != "" {
				t.Fatal("Blackout is not independently selectable")
			}
			r.SetSize(1440, 880)
			r.SetPreferences(ui.Preferences{ReduceMotion: true})
			r.Frame()
			saveTestFrame(t, r, fmt.Sprintf("carbon-blackout-home-%s.png", lang))
			a.nowPlaying = true
			a.npPane = paneLyrics
			r.Frame()
			click(t, r, l10n.T("Full-screen lyrics"))
			r.Frame()
			if !a.carbonFocusActive(a.pl.Current()) {
				t.Fatal("Lyrics was not made full screen")
			}
			if _, ok := r.AccessByRole(ui.RoleSlider, l10n.T("Playback position")); !ok {
				t.Fatal("focus mode lost real seek control")
			}
			saveTestFrame(t, r, fmt.Sprintf("carbon-full-lyrics-%s.png", lang))
			click(t, r, l10n.T("Exit full screen"))
			r.Frame()
			if a.lyricsFull || a.npPane != paneLyrics || !a.nowPlaying {
				t.Fatal("exit did not return to the same reader")
			}
		})
	}
}

func TestCarbonPresetsAndThemeIndependence(t *testing.T) {
	a := newTestApp()
	a.settings.AppTheme = carbonThemeID
	a.settings.CarbonHome = carbonGridHome
	other := themeColorSet{Primary: "#564C80"}
	a.settings.ThemeColors = map[string]themeColorSet{materialLightAppID: other}
	a.pal = a.themePalette(carbonThemeID, true)
	r := ui.NewTester(func(c *ui.Context) {
		a.pal = a.themePalette(carbonThemeID, true)
		a.carbonPalettePresets(c)
	}, 850, 200)
	seen := map[ui.Color]bool{}
	for _, opt := range carbonPresets {
		r.Frame()
		click(t, r, l10n.T(opt.name))
		r.Frame()
		p := a.pal
		for _, bed := range []ui.Color{p.bg, p.sidebar, p.identity.raised, p.identity.nowPlaying} {
			if paletteContrast(p.text, bed) < 7 || paletteContrast(p.accent, bed) < 4.5 {
				t.Fatalf("unreadable palette %s", opt.name)
			}
		}
		if seen[p.accent] {
			t.Fatalf("duplicate accent %s", opt.name)
		}
		seen[p.accent] = true
		if a.settings.CarbonHome != carbonGridHome || a.settings.ThemeColors[materialLightAppID] != other || a.settings.ThemeColors[carbonThemeID] != opt.colors {
			t.Fatalf("unscoped preset %s", opt.name)
		}
	}
}
