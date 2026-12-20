package app

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

type themeGeometryFrame struct {
	name string
	w, h int
}

var themeGeometryFrames = []themeGeometryFrame{
	{"wide", 1280, 790},
	{"minimum", mainWindowMinWidth, 620},
}

const themeGeometryTitle = "ليلة على الرصيف القديم في آخر المدينة · Midnight in Motion (Deluxe Edition)"

func themeGeometryTester(a *app, screen themeGeometryFrame, rtl bool) *ui.Tester {
	prefs := ui.Preferences{ReduceMotion: true}
	inset := ui.TitleBar{Height: 40, Right: 142}
	if rtl {
		inset.Left, inset.Right = inset.Right, 0
		prefs.TextScale = 1.5
	}
	v := ui.NewTesterWith(a.view, screen.w, screen.h, ui.TesterOptions{Preferences: prefs})
	v.SetScale(1.5)
	if rtl {
		v.SetDirection(ui.RightToLeft)
	}
	v.SetTitleBar(inset)
	v.Frame()
	return v
}

// Request guards make these full window tests self-contained even on a cache miss.
func blockThemeFixtureArtwork(a *app) {
	for len(a.art.sem) < cap(a.art.sem) {
		a.art.sem <- struct{}{}
	}
}

func themeGeometryBounds(t *testing.T, v *ui.Tester, screen themeGeometryFrame, label string) ui.Rect {
	t.Helper()
	r, ok := v.Find(label)
	if !ok || r.W <= 0 || r.H <= 0 || r.X < -.5 || r.Y < -.5 || r.X+r.W > float32(screen.w)+.5 || r.Y+r.H > float32(screen.h)+.5 {
		t.Errorf("%s is not wholly usable in %dx%d: %+v (found %v)", label, screen.w, screen.h, r, ok)
	}
	return r
}

// Compare geometry of the actual layouts at the same two supported logical
// window sizes. Device DPI and Arabic text preference are synthetic, so the
// fixture neither reads desktop settings nor needs real playback or artwork.
func TestPreviewThemeGeometry(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			for _, screen := range themeGeometryFrames {
				t.Run(screen.name, func(t *testing.T) {
					t.Run("studio-paper", func(t *testing.T) { testPaperThemeGeometry(t, screen, rtl, lang) })
					t.Run("material", func(t *testing.T) { testMaterialThemeGeometry(t, screen, rtl, lang) })
					t.Run("signal", func(t *testing.T) { testSignalThemeGeometry(t, screen, rtl, lang) })
				})
			}
		})
	}
}

func testPaperThemeGeometry(t *testing.T, screen themeGeometryFrame, rtl bool, lang string) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.AppTheme = "studio-paper"
	a.settings.SidebarWidth = 280
	a.route = route{page: pageHome}
	pl := spotify.Playlist{ID: "spotify:album:fixture-paper-geometry", Name: themeGeometryTitle}
	pl.Creator.Nickname = "ليلى · The Night Quartet"
	a.playlists[pl.ID] = &pl
	a.homeSections = testSections(1)
	a.homeSections[0].Title = "Fixture paper collection"
	a.homeSections[0].Items[0].List = &pl
	blockThemeFixtureArtwork(a)
	v := themeGeometryTester(a, screen, rtl)
	saveTestFrame(t, v, fmt.Sprintf("theme-geometry-paper-%s-%s.png", lang, screen.name))
	masthead := themeGeometryBounds(t, v, screen, l10n.T("Record room"))
	title := themeGeometryBounds(t, v, screen, themeGeometryTitle)
	action := themeGeometryBounds(t, v, screen, l10n.T("Open release")+": "+themeGeometryTitle)
	if !(masthead.Y+masthead.H <= title.Y && title.Y+title.H <= action.Y) {
		t.Fatalf("masthead, title and action are not separated: %+v %+v %+v", masthead, title, action)
	}
	if len(a.art.busy) != 0 || a.pl.Current() != nil {
		t.Fatalf("opening Home started artwork or playback: %v %v", a.art.busy, a.pl.Current())
	}
	if action.Y+action.H > float32(screen.h-playerBarHeight) {
		t.Fatalf("Open release is clipped by the player bar: button bottom %.1f, page bottom %d", action.Y+action.H, screen.h-playerBarHeight)
	}
	t.Logf("paper masthead=%+v title=%+v action=%+v", masthead, title, action)
}

func testMaterialThemeGeometry(t *testing.T, screen themeGeometryFrame, rtl bool, lang string) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.AppTheme = "material-dark"
	a.settings.HideHomeShortcuts = true
	a.route = route{page: pageHome}
	a.searched = "fixture"
	a.homeSections = testSections(1)
	a.homeSections[0].Title = "Fixture radio"
	a.mine = []spotify.Playlist{{ID: "spotify:playlist:fixture-geometry", Name: "Fixture collection"}}
	blockThemeFixtureArtwork(a)
	v := themeGeometryTester(a, screen, rtl)
	saveTestFrame(t, v, fmt.Sprintf("theme-geometry-material-%s-%s.png", lang, screen.name))
	home := themeGeometryBounds(t, v, screen, l10n.T("Made for you"))
	stats := themeGeometryBounds(t, v, screen, l10n.T("Listening stats"))
	settings := themeGeometryBounds(t, v, screen, l10n.T("Settings"))
	if a.materialShell() != (screen.name == "wide") {
		t.Fatal("Material desktop breakpoint did not follow the supported window size")
	}
	if home.Y+home.H > stats.Y {
		t.Fatalf("sidebar destinations overlap: home=%+v stats=%+v", home, stats)
	}
	if a.materialShell() {
		search := themeGeometryBounds(t, v, screen, l10n.T("Search"))
		searchResults := themeGeometryBounds(t, v, screen, l10n.T("Search results"))
		play := themeGeometryBounds(t, v, screen, l10n.T("Play/Pause"))
		if (rtl && settings.X < 142) || (!rtl && settings.X+settings.W > float32(screen.w)-142) ||
			search.Y+search.H > home.Y || searchResults.Y < stats.Y+stats.H ||
			(rtl && home.X < float32(screen.w)-a.sidebarSize()) || (!rtl && home.X+home.W > a.sidebarSize()) {
			t.Fatalf("Material rail and caption-safe title row overlap or fail to mirror: home=%+v search=%+v settings=%+v", home, search, settings)
		}
		center := play.X + play.W/2 - float32(screen.w)/2
		if center < -1 || center > 1 {
			t.Fatalf("transport does not center on the full frame at fractional scale: %+v", play)
		}
	}
}

func testSignalThemeGeometry(t *testing.T, screen themeGeometryFrame, rtl bool, lang string) {
	a := portraitTestApp(rtl)
	a.settings.AppTheme = "signal"
	a.settings.LyricsTheme = "dark"
	a.settings.LyricsLanguage = "off"
	a.settings.Fog = false
	a.settings.GlassIntensity = 0
	a.npPane = paneLyrics
	a.pl.Current().Album.ID = "spotify:album:fixture-signal-geometry"
	a.pl.Current().Name = themeGeometryTitle
	blockThemeFixtureArtwork(a)
	v := themeGeometryTester(a, screen, rtl)
	if screen.name == "vertical" {
		v.Move(float32(screen.w)/2, 120)
	}
	saveTestFrame(t, v, fmt.Sprintf("theme-geometry-signal-%s-%s.png", lang, screen.name))
	line := "Somewhere the night meets the blue"
	if rtl {
		line = "هنا يلتقي الليل بالأزرق"
	}
	words := themeGeometryBounds(t, v, screen, line)
	var cover ui.Rect
	if screen.name != "vertical" {
		cover = themeGeometryBounds(t, v, screen, l10n.T("Album cover"))
	}
	position := themeGeometrySlider(t, v, screen, l10n.T("Playback position"))
	volume := themeGeometrySlider(t, v, screen, l10n.T("Volume"))
	isWide := a.signalNowPlaying(float32(screen.w), float32(screen.h))
	if isWide != (screen.name == "wide") || a.portraitShowing != (screen.name == "vertical") {
		t.Fatal("Signal did not switch between the listening desk, classic layout and vertical player at their expected sizes")
	}
	if isWide {
		if (!rtl && words.X+words.W > cover.X) || (rtl && cover.X+cover.W > words.X) || position.Y <= cover.Y+cover.H ||
			volume.Y < position.Y+position.H {
			t.Fatalf("Signal deck overlaps: cover=%+v lyrics=%+v scrub=%+v volume=%+v", cover, words, position, volume)
		}
	}
	t.Logf("signal wide=%t lyrics=%+v cover=%+v position=%+v volume=%+v", isWide, words, cover, position, volume)
	if screen.name == "vertical" && volume.Y+volume.H > words.Y {
		t.Fatalf("vertical volume overlaps the active lyric: %+v %+v", volume, words)
	}
	if len(a.art.busy) > 0 {
		t.Fatalf("geometry fixture started real artwork work: %v", a.art.busy)
	}
}

func themeGeometrySlider(t *testing.T, v *ui.Tester, screen themeGeometryFrame, label string) ui.Rect {
	t.Helper()
	var bounds ui.Rect
	// Full-window Now Playing is rendered above the standard footer. The last
	// real slider is in that foreground, rather than a footer or mute button.
	for _, n := range v.AccessAll() {
		if n.Role == ui.RoleSlider && n.Name == label && !n.Offscreen {
			bounds = n.Bounds
		}
	}
	if bounds.W <= 0 || bounds.H <= 0 || bounds.X < -.5 || bounds.Y < -.5 ||
		bounds.X+bounds.W > float32(screen.w)+.5 || bounds.Y+bounds.H > float32(screen.h)+.5 {
		t.Errorf("Now Playing slider %q is not usable: %+v", label, bounds)
	}
	return bounds
}

func TestSignalVerticalThemeGeometry(t *testing.T) {
	testLanguage(t, "ar")
	testSignalThemeGeometry(t, themeGeometryFrame{"vertical", 660, 720}, true, "ar")
}

func TestPaperThemeGeometryAtMinimumHeight(t *testing.T) {
	testLanguage(t, "ar")
	testPaperThemeGeometry(t, themeGeometryFrame{"shortest", mainWindowMinWidth, mainWindowMinHeight}, true, "ar")
}
