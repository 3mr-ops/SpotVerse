package app

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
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
			if rtl {
				a.homeSections[0].Title = "\u0628\u0639\u062f \u0645\u0646\u062a\u0635\u0641 \u0627\u0644\u0644\u064a\u0644"
				for i, name := range []string{
					"\u0625\u0634\u0627\u0631\u0627\u062a \u0647\u0627\u062f\u0626\u0629",
					"\u0637\u0631\u0642 \u0627\u0644\u0644\u064a\u0644",
					"\u062c\u0647\u062f \u0646\u0627\u0639\u0645",
					"\u0648\u0635\u0648\u0644 \u0645\u062a\u0623\u062e\u0631",
					"\u0623\u0648\u0644 \u0636\u0648\u0621",
				} {
					a.homeSections[0].Items[i].List.Name = name
				}
			}
			a.setLibraryMine([]spotify.Playlist{*a.homeSections[0].Items[0].List, *a.homeSections[0].Items[1].List, *a.homeSections[0].Items[2].List})
			a.route = route{page: pageHome}
			a.nowPlaying = false
			r := ui.NewTester(a.view, 1440, 880)
			if rtl {
				r.SetDirection(ui.RightToLeft)
			}
			r.SetPreferences(ui.Preferences{ReduceMotion: true})
			r.Frame()
			selector := l10n.T("Home layout")
			a.settings.path = filepath.Join(t.TempDir(), "settings.json")
			style, shown := r.AccessByRole(ui.RoleMenuButton, selector)
			edit, editable := r.AccessByRole(ui.RoleButton, l10n.T("Edit Home"))
			if !shown || style.Description != l10n.T("Blackout") || !editable || edit.Bounds.H < 32 || !a.blackoutShell() {
				t.Fatalf("main controls are not keyboard/accessibility-ready: %+v / %+v", style, edit)
			}
			click(t, r, selector)
			radio, radioFound := r.AccessByRole(ui.RoleMenuItemRadio, l10n.T("Blackout"))
			if !radioFound || !radio.Checked {
				t.Fatalf("layout menu did not mark the active layout: %+v", radio)
			}
			if err := r.ChooseMenuItem(l10n.T("Broadcast Grid")); err != nil {
				t.Fatal(err)
			}
			r.Frame()
			r.Advance(300 * time.Millisecond)
			r.Frame()
			if a.settings.CarbonHome != carbonGridHome || !a.blackoutShell() || a.sidebarSize() != 0 {
				t.Fatal("Home selector did not keep the same Nothing shell")
			}
			updated, available := r.AccessByRole(ui.RoleMenuButton, selector)
			if !available || updated.Description != l10n.T("Broadcast Grid") || style.Bounds.Y != updated.Bounds.Y {
				t.Fatalf("layout selector moved or did not report the chosen style: %+v / %+v", style, updated)
			}
			quick, qShown := r.AccessByRole(ui.RoleHeading, l10n.T("Quick picks"))
			library, lShown := r.AccessByRole(ui.RoleHeading, l10n.T("Playlist folders"))
			if !qShown || !lShown || quick.Offscreen || library.Offscreen || absWidget(quick.Bounds.Y-library.Bounds.Y) > 3 ||
				(quick.Bounds.X < library.Bounds.X) == rtl {
				t.Fatalf("wide Broadcast Grid lost its aligned, mirrored modules: %+v / %+v", quick, library)
			}
			saveTestFrame(t, r, fmt.Sprintf("carbon-grid-home-%s.png", lang))

			click(t, r, l10n.T("Edit Home"))
			if !a.homeLayout.editing {
				t.Fatal("new Edit Home button did not open the inline editor")
			}
			r.Key(0, ui.KeyEscape)
			r.Frame()
			if a.homeLayout.editing || a.settings.CarbonHome != carbonGridHome {
				t.Fatal("canceling Home edits changed the active layout")
			}

			r.SetSize(730, 790)
			r.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: true})
			r.Frame()
			if menu, ok := r.AccessByRole(ui.RoleMenuButton, selector); !ok || menu.Offscreen ||
				menu.Bounds.X < 0 || menu.Bounds.X+menu.Bounds.W > 730 || menu.Description != l10n.T("Broadcast Grid") {
				t.Fatalf("compact layout lost its menu or bounds: %+v", menu)
			}
			saveTestFrame(t, r, fmt.Sprintf("carbon-grid-compact-%s.png", lang))
			click(t, r, selector)
			if err := r.ChooseMenuItem(l10n.T("Blackout")); err != nil {
				t.Fatal(err)
			}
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
