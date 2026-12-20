package app

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestCarbonPaletteAndSelectorIsolation(t *testing.T) {
	a := newTestApp()
	if !slices.ContainsFunc(selectableAppThemes, func(theme appColorTheme) bool { return theme.id == carbonThemeID }) {
		t.Fatal("Carbon is not an app theme")
	}
	a.settings.AppTheme = carbonThemeID
	a.settings.ThemeColors = map[string]themeColorSet{carbonThemeID: {Primary: "#FFA87A", Secondary: "#5BB499"}}
	for _, override := range []bool{false, true} {
		p := selectedAppTheme(carbonThemeID).colors()
		if override {
			p = a.themePalette(carbonThemeID, true)
		}
		a.pal = p
		if !a.carbonActive() || p.identity.instrument || p.identity.liquidGlass || p.identity.poster || p.identity.editorial || a.materialTheme() {
			t.Fatal("Carbon inherited another theme's renderer")
		}
		for _, bed := range []ui.Color{p.bg, p.sidebar, p.identity.raised} {
			if paletteContrast(p.text, bed) < 4.5 {
				t.Fatal("Carbon has unreadable body contrast")
			}
		}
		if paletteContrast(p.identity.onSelected, p.identity.selected) < 4.5 {
			t.Fatal("Carbon selected label has unreadable contrast")
		}
	}
}

// Actual app routes with the same fixture in both themes. Proof frames are
// taken after the UI settles and use generated art, never listener content.
func TestCarbonRealAppProof(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			const w, h = 1280, 850
			rtl := lang == "ar"
			a := portraitTestApp(rtl)
			a.nowPlaying = false
			a.settings.AppTheme, a.settings.Language = "", lang
			a.settings.Fog, a.settings.Smoke = false, false
			a.settings.LyricsLanguage = "off"
			a.profile.Nickname = "Listener"
			if rtl {
				a.profile.Nickname = "مستمع"
			}
			a.homeSections = matrixProofShelves(a, rtl)
			const uri = "spotify:playlist:CarbonFixture"
			collection := "After the rain"
			nextName := "A slower walk"
			if rtl {
				collection, nextName = "بعد المطر", "خطوات أهدأ"
			}
			art := a.art.original
			for i := 1; i <= 640; i++ {
				a.art.art[regularCoverRequest(art.source, i)] = art.cover
			}
			tr := *a.pl.Current()
			tr.Artists = []spotify.Artist{{Name: a.profile.Nickname}}
			next := spotify.Track{ID: "carbon-up-next", Name: nextName, Duration: 173000, Album: spotify.Album{PicURL: art.source}}
			a.pl.Cue([]spotify.Track{tr, next})
			out := &findTestOutput{position: 5 * time.Second}
			a.pl.AttachFixtureOutput(out)
			a.pl.TogglePlay()
			list := spotify.Playlist{ID: uri, Name: collection, CoverURL: art.source, Tracks: []spotify.Track{tr, next}}
			a.mine = []spotify.Playlist{list}
			a.setCachedPlaylist(uri, &list)
			a.route = route{page: pageSettings}
			var windowFont string
			v := ui.NewTester(func(c *ui.Context) {
				a.view(c)
				windowFont = c.Theme().Font
			}, w, h)
			v.SetTitleBar(ui.TitleBar{Height: 40, Right: 132})
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			if rtl {
				v.SetDirection(ui.RightToLeft)
			}
			stable := func() { v.Frame(); v.Advance(time.Second); v.Frame() }
			must := func(role ui.Role, name string) ui.AccessInfo {
				t.Helper()
				el, ok := v.AccessByRole(role, name)
				if !ok || el.Bounds.W < 2 || el.Bounds.H < 2 {
					t.Fatalf("missing accessible %q: %+v", name, el)
				}
				return el
			}
			stable()
			click(t, v, l10n.T("Standard colors"))
			stable()
			click(t, v, l10n.T("Carbon"))
			stable()
			if windowFont != a.mainWindowTypeface() || windowFont == appFont() {
				t.Fatalf("selecting Carbon did not reflow the actual settings into the distinct interface face: %q", windowFont)
			}
			if !a.carbonActive() || a.settings.IconPack != "" || a.settings.LyricsVisualizer != "album" {
				t.Fatal("choosing Carbon changed a separate visualizer or icon setting")
			}
			saveTestFrame(t, v, "carbon-settings-"+lang+".png")
			click(t, v, l10n.T("Made for you"))
			stable()
			home := must(ui.RoleButton, l10n.T("Made for you"))
			if home.Current != ui.CurrentPage || !home.Focusable || v.HasText(l10n.T("Carbon")) {
				t.Fatal("Carbon printed its style name or lost semantic navigation")
			}
			head := must(ui.RoleHeading, l10n.T("Your shortcuts"))
			firstFeed := a.homeSections[0].Title
			feed, ok := v.Find(firstFeed)
			if !ok || head.Bounds.Y >= feed.Y {
				t.Fatal("Carbon replaced or re-ordered the default Home blocks")
			}
			saveTestFrame(t, v, "carbon-home-"+lang+".png")
			carbon := matrixProofImage(v)
			a.settings.AppTheme = dotMatrixTheme
			stable()
			if windowFont != appFont() {
				t.Fatalf("switching to Dot Matrix inherited Carbon typography: %q", windowFont)
			}
			matrix := matrixProofImage(v)
			if slices.Equal(carbon.Pix, matrix.Pix) {
				t.Fatal("Carbon and Matrix rendered the same grayscale surface")
			}
			saveMatrixGrayProof(t, "carbon-vs-dot-matrix-home-"+lang+".png", carbon, matrix)
			a.settings.AppTheme = carbonThemeID
			stable()
			layout := a.homeLayoutState()
			layout.saved.Order = []string{homeFeedPrefix + a.homeSections[0].URI, homeShortcutsID}
			stable()
			head = must(ui.RoleHeading, l10n.T("Your shortcuts"))
			feed, ok = v.Find(firstFeed)
			if !ok || head.Bounds.Y <= feed.Y {
				t.Fatal("Carbon overrode a saved Home block order")
			}
			layout.saved.setShown(homeShortcutsID, false)
			stable()
			if _, ok := v.AccessByRole(ui.RoleHeading, l10n.T("Your shortcuts")); ok {
				t.Fatal("Carbon drew a hidden Home block")
			}
			layout.saved = defaultHomeLayout()
			v.SetSize(760, 850)
			stable()
			v.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: true})
			stable()
			home = must(ui.RoleButton, l10n.T("Made for you"))
			if home.Current != ui.CurrentPage {
				t.Fatal("high contrast lost the active rail destination")
			}
			must(ui.RoleHeading, l10n.T("Your shortcuts"))
			saveTestFrame(t, v, "carbon-compact-high-contrast-home-"+lang+".png")
			button := must(ui.RoleButton, collection)
			b := button.Bounds
			v.ClickAt(b.X+b.W/2, b.Y+b.H/2)
			stable()
			if a.route.page != pagePlaylist || a.route.playlist != uri {
				t.Fatal("the Carbon shortcut or library row did not open the real collection")
			}
			must(ui.RoleHeading, collection)
			must(ui.RoleButton, l10n.T("Enlarge cover art"))
			if !v.HasText(nextName) {
				t.Fatal("the compact collection lost its real tracks")
			}
			saveTestFrame(t, v, "carbon-compact-library-"+lang+".png")
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			v.SetSize(w, h)
			stable()
			saveTestFrame(t, v, "carbon-library-"+lang+".png")
			v.SetSize(760, 850)
			v.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: true})
			stable()
			click(t, v, l10n.T("Settings"))
			stable()
			tab := must(ui.RoleTab, l10n.T("Appearance"))
			if !tab.Focusable || !tab.Selected {
				t.Fatal("compact Carbon Settings did not keep usable tabs")
			}
			saveTestFrame(t, v, "carbon-compact-high-contrast-settings-"+lang+".png")
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			v.SetSize(w, h)
			a.nowPlaying, a.npPane = true, paneLyrics
			v.Move(w*.49, 80)
			stable()
			if !a.carbonPlayerActive(w, h) || a.carbonKeepsNativePlayerFont(w) {
				t.Fatal("the default player did not follow Carbon")
			}
			must(ui.RoleButton, l10n.T("Play/Pause"))
			must(ui.RoleSlider, l10n.T("Volume"))
			must(ui.RoleSlider, l10n.T("Playback position"))
			if _, visible := v.AccessByRole(ui.RoleStatus, l10n.T("Now Playing")); visible {
				t.Fatal("Carbon reported playback while paused")
			}
			saveTestFrame(t, v, "carbon-lyrics-"+lang+".png")
			v.SetSize(880, 610)
			stable()
			for _, name := range []string{"Play/Pause", "Playback position", "Volume"} {
				box, ok := v.Find(l10n.T(name))
				if !ok || box.Y+box.H > 611 || box.X+box.W > 881 {
					t.Fatalf("compact player lost %s: %+v", name, box)
				}
			}
			saveTestFrame(t, v, "carbon-compact-lyrics-"+lang+".png")
			v.SetSize(w, h)
			stable()
			click(t, v, l10n.T("Play/Pause"))
			stable()
			if !a.pl.Playing() || out.playCalls != 1 {
				t.Fatal("Carbon play did not operate the original player output")
			}
			must(ui.RoleStatus, l10n.T("Now Playing"))
			click(t, v, l10n.T("Play/Pause"))
			for _, reduced := range []bool{true, false} {
				v.SetPreferences(ui.Preferences{ReduceMotion: reduced})
				stable()
				if n := framesAt(a, v, 5*time.Second); n != 0 {
					t.Fatalf("Carbon created %d/60 extra idle frames, reduce motion %t", n, reduced)
				}
			}
			click(t, v, l10n.T("List"))
			stable()
			if a.npPane != paneQueue {
				t.Fatal("Carbon lost its accessible queue tab")
			}
			must(ui.RoleButton, nextName)
			saveTestFrame(t, v, "carbon-queue-"+lang+".png")
			a.settings.LyricsVisualizer = materialDeckMode
			stable()
			if a.carbonPlayerActive(w, h) || !a.materialPlayerActive(w, h) || a.settings.AppTheme != carbonThemeID || !a.carbonKeepsNativePlayerFont(w) {
				t.Fatal("the standalone visualizer lost priority or changed theme")
			}
			a.settings.LyricsVisualizer = "album"
			stable()
			// Only the Lyrics tab can enter Vertical. Queue intentionally
			// keeps the landscape arrangement even at this width.
			click(t, v, lyricsName(a.pl.Current()))
			v.SetSize(560, 740)
			stable()
			if a.carbonPlayerActive(560, 740) || !a.portraitShowing || !a.carbonKeepsNativePlayerFont(560) {
				t.Fatal("Carbon displaced automatic Vertical Player")
			}
		})
	}
}
