package app

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"runtime"
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/spotify"
)

// The Recents/layout control belongs at the reading start, not the trailing edge.
func TestSidebarRecentsFollowsReadingDirection(t *testing.T) {
	testLanguage(t, "en")
	for _, rtl := range []bool{false, true} {
		a := newTestApp()
		v := ui.NewTester(a.sidebarLibraryControls, 270, 130)
		if rtl {
			v.SetDirection(ui.RightToLeft)
		}
		v.Frame()
		recent, r := v.Find("Library layout")
		search, s := v.Find("Search your library")
		if !r || !s {
			t.Fatalf("missing library controls: %v %v", r, s)
		}
		if rtl && recent.X <= search.X || !rtl && recent.X >= search.X {
			t.Fatalf("RTL=%v, Recents at %v and search at %v", rtl, recent.X, search.X)
		}
	}
}

// Appearance controls remain directly usable while Sidebar items are visible.
func TestSettingsSidebarToggleWithoutOpeningAGroup(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	v := settingsTester(a, settingsAppearance)
	sw, ok := v.AccessByRole(ui.RoleSwitch, "Daily picks")
	if !ok {
		t.Fatal("sidebar switch required opening a nested group")
	}
	v.ClickAt(sw.Bounds.X+sw.Bounds.W/2, sw.Bounds.Y+sw.Bounds.H/2)
	v.Frame()
	if len(a.settings.HiddenSidebar) != 1 || a.settings.HiddenSidebar[0] != "daily" {
		t.Fatalf("side bar switch did not change the setting: %v", a.settings.HiddenSidebar)
	}
}

// Appearance and Sidebar Items share a row only when both controls can fit.
func TestSettingsAppearanceColumnsAdaptToWindow(t *testing.T) {
	testLanguage(t, "en")
	for _, tc := range []struct {
		width  int
		paired bool
	}{{1680, true}, {1100, false}} {
		a := newTestApp()
		a.settings = defaultSettings()
		a.route = route{page: pageSettings}
		v := ui.NewTester(a.view, tc.width, 1600)
		v.Frame()
		v.Frame()
		theme, ok := v.Find("App theme")
		item, itemOK := v.AccessByRole(ui.RoleSwitch, "Daily picks")
		if !ok || !itemOK {
			t.Fatalf("%d: appearance or sidebar control missing", tc.width)
		}
		if sideBySide := item.Bounds.X > theme.X+350 && item.Bounds.Y < theme.Y+150; sideBySide != tc.paired {
			t.Fatalf("%d: theme at %v and sidebar at %v, want paired=%v", tc.width, theme, item.Bounds, tc.paired)
		}
		if tc.paired {
			saveTestFrame(t, v, "settings-two-columns.png")
		}
		if _, ok := v.Find("Glass preview"); !ok {
			t.Fatalf("%d: no glass sample", tc.width)
		}
	}
}

func TestSettingsAccountSystemFrame(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	a.route = route{page: pageSettings}
	a.settingsSection = settingsSystem
	v := ui.NewTester(a.view, 1440, 1000)
	v.Frame()
	if v.HasText("Advanced") {
		t.Fatal("standalone Advanced card still shown")
	}
	if _, ok := v.Find("Network proxy settings"); !ok {
		t.Fatal("proxy disclosure missing from System settings")
	}
	saveTestFrame(t, v, "settings-account-system.png")
	click(t, v, "Network proxy settings")
	saveTestFrame(t, v, "settings-account-system-proxy.png")
}

// Each tab places short sections on the same grid, stacks them on a narrow
// window, and mirrors the columns in an RTL layout.
func TestSettingsEveryTabUsesResponsiveColumns(t *testing.T) {
	testLanguage(t, "en")
	tabs := []struct {
		section              settingsSection
		subtab               int
		first, second, frame string
	}{
		{settingsAppearance, 0, "Glass", "Experimental", "appearance"},
		{settingsLyrics, 0, "Preferred lyrics provider", "Hide when paused", "lyrics"},
		{settingsAudio, 0, "Playback", "Quit when closing the window", "playback"},
		{settingsSystem, 0, "Account", "System settings", "system"},
	}
	if runtime.GOOS == "windows" {
		tabs = append(tabs, struct {
			section              settingsSection
			subtab               int
			first, second, frame string
		}{settingsTaskbar, 0, "Color palette", "Widget layout", "taskbar-style"})
		tabs = append(tabs, struct {
			section              settingsSection
			subtab               int
			first, second, frame string
		}{settingsTaskbar, 1, "Monitor", "Visibility", "taskbar-placement"})
	}
	for _, tab := range tabs {
		t.Run(tab.frame, func(t *testing.T) {
			for _, viewport := range []struct {
				width int
				rtl   bool
			}{{1680, false}, {1100, false}, {1680, true}} {
				a := newTestApp()
				a.settings = defaultSettings()
				a.route = route{page: pageSettings}
				a.settingsSection, a.taskbarTab = tab.section, tab.subtab
				tt := ui.NewTester(a.view, viewport.width, 1600)
				if viewport.rtl {
					tt.SetDirection(ui.RightToLeft)
				}
				tt.Frame()
				first, aok := tt.Find(tab.first)
				second, bok := tt.Find(tab.second)
				if !aok || !bok {
					t.Fatalf("missing settings for %+v: %q, %q", viewport, tab.first, tab.second)
				}
				paired := first.X+first.W+20 < second.X || second.X+second.W+20 < first.X
				aligned := second.Y < first.Y+125 && first.Y < second.Y+125
				if viewport.width > 1200 && (!paired || !aligned || (second.X < first.X) != viewport.rtl) {
					t.Fatalf("wrong column alignment for %+v: first %v second %v", viewport, first, second)
				}
				if viewport.width < 1200 && (second.Y <= first.Y || paired && aligned) {
					t.Fatalf("cards did not stack for %+v: first %v second %v", viewport, first, second)
				}
				if viewport.width > 1200 && !viewport.rtl {
					saveTestFrame(t, tt, "settings-"+tab.frame+"-wide.png")
				}
			}
		})
	}
}

// The rendered glass preview changes for intermediate values, not just
// when the slider crosses zero.
func TestSettingsGlassPreviewRendersIntermediateStrengths(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.pal = palette{bg: ui.Hex("#17191F"), text: ui.Hex("#EEEEEE"), accent: ui.Hex("#FF386C")}
	v := ui.NewTester(a.settingsGlassPreview, 420, 120)
	var pixels [3][]byte
	for i, strength := range []float64{0, .5, 1} {
		a.settings.GlassIntensity = strength
		v.Frame()
		if v.HasText("Without glass") || !v.HasText("Current intensity") {
			t.Fatal("preview no longer shows one current state")
		}
		im := v.Image()
		// Compare inside the lens, so a change to the border alone
		// cannot masquerade as real material strength.
		for y := 24; y < 70; y++ {
			from, to := im.PixOffset(45, y), im.PixOffset(375, y)
			pixels[i] = append(pixels[i], im.Pix[from:to]...)
		}
		saveTestFrame(t, v, fmt.Sprintf("settings-glass-%d.png", int(strength*100)))
	}
	if bytes.Equal(pixels[0], pixels[1]) || bytes.Equal(pixels[1], pixels[2]) || bytes.Equal(pixels[0], pixels[2]) {
		t.Fatal("glass rendered an identical image at different slider values")
	}
}

func TestSettingsGlassSliderActuallyChangesStrength(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	v := settingsTester(a, settingsAppearance)
	slider, ok := v.AccessByRole(ui.RoleSlider, "Glass intensity")
	if !ok {
		t.Fatal("glass intensity slider missing")
	}
	r := slider.Bounds
	v.ClickAt(r.X+r.W*.5, r.Y+r.H*.5)
	v.Frame()
	if got := a.settings.GlassIntensity; got < .4 || got > .6 {
		t.Fatalf("slider midpoint set %v, want about 0.5", got)
	}
}

// An empty legacy visualizer setting uses Album cover rather than exposing
// a second Off option. The user can still switch away and back.
func TestVisualizerHasOneAlbumCoverOption(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	tt := ui.NewTester(a.visualizerSelector, 500, 450)
	tt.Frame()
	click(t, tt, "Visualizer")
	if tt.HasText("Visualizer off") {
		t.Fatal("duplicate Off choice is still present")
	}
	click(t, tt, "Spectrum")
	if got := a.settings.LyricsVisualizer; got != "bars" {
		t.Fatalf("Spectrum set %q", got)
	}
	click(t, tt, "Visualizer")
	click(t, tt, "Album cover")
	if got := a.settings.LyricsVisualizer; got != "album" {
		t.Fatalf("Album cover set %q", got)
	}
}

// The real cover is sampled when loaded; a different rendered image isn't
// manufactured by painting the palette without using the current album.
func TestSettingsGlassPreviewUsesCurrentAlbumCover(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.GlassIntensity = .5
	a.pal = palette{bg: ui.Hex("#17191F"), text: ui.Hex("#EEEEEE"), accent: ui.Hex("#FF386C")}
	v := ui.NewTester(a.settingsGlassPreview, 420, 120)
	v.Frame()
	fallback := bytes.Clone(v.Image().Pix)
	const url = "preview-album-fixture"
	pix := image.NewRGBA(image.Rect(0, 0, 96, 96))
	for y := 0; y < 96; y++ {
		for x := 0; x < 96; x++ {
			var c color.RGBA
			if x+y < 100 {
				c = color.RGBA{24, 210, 160, 255}
			} else {
				c = color.RGBA{250, 126, 60, 255}
			}
			pix.SetRGBA(x, y, c)
		}
	}
	a.art.art[spotify.Sized(url, artPixels(300, 1))] = &artwork{bmp: ui.NewBitmap(pix), used: a.art.now()}
	a.pl.Cue([]spotify.Track{{ID: "track", Album: spotify.Album{PicURL: url}}})
	v.Frame()
	if bytes.Equal(fallback, v.Image().Pix) {
		t.Fatal("cover preview did not use the loaded album")
	}
	saveTestFrame(t, v, "settings-glass-current-album.png")
}
