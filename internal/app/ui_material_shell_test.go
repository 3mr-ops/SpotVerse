package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func clickMaterialRailButton(t *testing.T, v *ui.Tester, label string, w int, rail float32, rtl bool) {
	t.Helper()
	for _, node := range v.AccessAll() {
		r := node.Bounds
		if node.Role == ui.RoleButton && node.Name == label && node.Focusable && !node.Offscreen &&
			(!rtl && r.X+r.W <= rail+1 || rtl && r.X >= float32(w)-rail-1) {
			v.ClickAt(r.X+r.W/2, r.Y+r.H/2)
			v.Frame()
			return
		}
	}
	t.Fatalf("%q is not an accessible, visible Material rail button", label)
}

func TestMaterialCommandShell(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			const w, h = 1280, 680
			const id = "spotify:playlist:fixture"
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.AppTheme = "material-dark"
			a.settings.HideHomeShortcuts = true
			a.route = route{page: pageHome}
			pl := spotify.Playlist{ID: id, Name: "Fixture collection"}
			a.mine, a.playlists[id] = []spotify.Playlist{pl}, &pl
			a.profile.Nickname = "Listener"
			makeView := func(width int) *ui.Tester {
				v := ui.NewTesterWith(a.view, width, h, ui.TesterOptions{
					Preferences: ui.Preferences{ReduceMotion: true},
				})
				v.SetTitleBar(ui.TitleBar{Height: 40, Right: 142})
				if rtl {
					v.SetDirection(ui.RightToLeft)
					v.SetTitleBar(ui.TitleBar{Height: 40, Left: 142})
				}
				v.Frame()
				return v
			}
			wide := makeView(w)
			if !a.materialShell() || !wide.HasText(l10n.T("Vynero")) {
				t.Fatal("the desktop Material title row is missing")
			}
			saveTestFrame(t, wide, "material-shell-wide-"+lang+".png")
			home, ok := wide.AccessByRole(ui.RoleButton, l10n.T("Made for you"))
			stats, found := wide.Find(l10n.T("Listening stats"))
			settings, settingsOK := wide.Find(l10n.T("Settings"))
			search, searchOK := wide.Find(l10n.T("Search"))
			if !ok || !found || !settingsOK || !searchOK || home.Current != ui.CurrentPage ||
				stats.Y < home.Bounds.Y+home.Bounds.H || home.Bounds.Y < search.Y+search.H ||
				(rtl && home.Bounds.X < w-a.sidebarSize()) || (!rtl && home.Bounds.X+home.Bounds.W > a.sidebarSize()) {
				t.Fatalf("navigation is not a mirrored vertical rail: Home %+v, Stats %+v, Search %+v", home.Bounds, stats, search)
			}
			if rtl && settings.X < 142 || !rtl && settings.X+settings.W > w-142 {
				t.Fatalf("Settings overlaps native caption controls: %+v", settings)
			}
			for i := 0; i < 32 && !wide.Focused(l10n.T("Listening stats")); i++ {
				wide.Key(0, ui.KeyTab)
				wide.Frame()
			}
			if !wide.Focused(l10n.T("Listening stats")) {
				t.Fatal("Stats is missing from wide keyboard order")
			}
			wide.Key(0, ui.KeySpace)
			wide.Frame()
			if a.route.page != pageStats {
				t.Fatalf("focused rail Space did not open Stats: %v", a.route)
			}
			click(t, wide, l10n.T("Back"))
			if a.route.page != pageHome {
				t.Fatal("back did not return Home")
			}
			clickMaterialRailButton(t, wide, pl.Name, w, a.sidebarSize(), rtl)
			if a.route.page != pagePlaylist || a.route.playlist != id {
				t.Fatalf("persistent Library action changed: %+v", a.route)
			}
			click(t, wide, l10n.T("Settings"))
			if a.route.page != pageSettings {
				t.Fatal("settings unavailable")
			}
			a.route = route{page: pageHome}
			a.settings.AppTheme = "material-light"
			wide.SetSize(materialShellMinWidth, h)
			wide.Frame()
			if !a.materialShell() || wide.HasText(l10n.T("Collapse sidebar")) {
				t.Fatal("the desktop rail lost its responsive breakpoint")
			}
			wide.SetSize(materialShellMinWidth-1, h)
			wide.Frame()
			if a.materialShell() || !wide.HasText(pl.Name) {
				t.Fatal("compact navigation or Library did not survive the breakpoint")
			}
			wide.SetSize(w, h)
			wide.Frame()
			narrow := makeView(mainWindowMinWidth)
			if a.materialShell() || narrow.HasText(l10n.T("Vynero")) || !narrow.HasText(pl.Name) {
				t.Fatal("the shortest desktop width did not retain the compact sidebar")
			}
			saveTestFrame(t, narrow, "material-shell-narrow-"+lang+".png")
			a.settings.AppTheme = "studio-paper"
			wide.Frame()
			if a.materialShell() || !wide.HasText(pl.Name) {
				t.Fatal("theme switch did not restore standard shell")
			}
			saveTestFrame(t, wide, "material-shell-standard-wide-"+lang+".png")
		})
	}
}

func TestMaterialDesktopDockSpansRail(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			for _, w := range []int{mainWindowMinWidth, 1280} {
				t.Run(fmt.Sprint(w), func(t *testing.T) {
					const h = 710
					a := newTestApp()
					a.settings = defaultSettings()
					a.settings.AppTheme, a.settings.Language = "material-dark", lang
					a.settings.HideHomeShortcuts = true
					a.route = route{page: pageHome}
					a.pl.Cue([]spotify.Track{{ID: "desktop-dock", Name: themeGeometryTitle, Duration: 180000}})
					output := &findTestOutput{position: 25 * time.Second}
					a.pl.AttachFixtureOutput(output)
					v := ui.NewTesterWith(a.view, w, h, ui.TesterOptions{
						Preferences: ui.Preferences{ReduceMotion: true},
					})
					v.SetScale(1.5)
					if rtl {
						v.SetDirection(ui.RightToLeft)
					}
					v.Frame()
					r := func(label string, role ui.Role) ui.Rect {
						t.Helper()
						button, n := ui.Rect{}, 0
						for _, node := range v.AccessAll() {
							if node.Role == role && node.Name == l10n.T(label) && !node.Offscreen && node.Focusable {
								button, n = node.Bounds, n+1
							}
						}
						if n != 1 || button.W < 2 || button.H < 2 || button.Y < h-playerBarHeight ||
							button.X < -1 || button.X+button.W > float32(w)+1 {
							t.Fatalf("expected one in-bounds %s target, got %d: %+v", label, n, button)
						}
						return button
					}
					info := r("Open Now Playing", ui.RoleButton)
					volume := r("Volume", ui.RoleButton)
					play := r("Play/Pause", ui.RoleButton)
					shuffle := r("Shuffle", ui.RoleButton)
					prev := r("Previous", ui.RoleButton)
					next := r("Next", ui.RoleButton)
					repeat := r("Repeat", ui.RoleButton)
					scrub := r("Playback position", ui.RoleSlider)
					axis := play.X + play.W/2 - float32(w)/2
					if axis < -1 || axis > 1 || shuffle.X+shuffle.W > prev.X || prev.X+prev.W > play.X ||
						play.X+play.W > next.X || next.X+next.W > repeat.X || scrub.Y <= play.Y ||
						(!rtl && (info.X > 40 || volume.X < float32(w)-60)) ||
						(rtl && (info.X+info.W < float32(w)-40 || volume.X > 32)) {
						t.Fatalf("misaligned or duplicated dock: play=%+v title=%+v volume=%+v seek=%+v", play, info, volume, scrub)
					}
					click(t, v, l10n.T("Volume"))
					if !a.volumeOpen {
						t.Fatal("existing volume popup did not open")
					}
					if slider, ok := v.AccessByRole(ui.RoleSlider, l10n.T("Volume")); !ok || !slider.Focusable {
						t.Fatalf("volume did not retain the accessible slider: %+v", slider)
					}
					v.Key(0, ui.KeyEscape)
					v.Frame()
					if a.volumeOpen {
						t.Fatal("Escape did not dismiss volume")
					}
					saveTestFrame(t, v, fmt.Sprintf("material-shell-dock-%s-%d.png", lang, w))
				})
			}
		})
	}
}
