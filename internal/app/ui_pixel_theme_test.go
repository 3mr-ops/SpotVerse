package app

import (
	"fmt"
	"net/http"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestPixelAppThemeIdentityAndContrast(t *testing.T) {
	a := newTestApp()
	a.settings.AppTheme = pixelAppThemeID
	tm := selectedAppTheme(pixelAppThemeID)
	if tm == nil || !slices.ContainsFunc(selectableAppThemes, func(theme appColorTheme) bool { return theme.id == pixelAppThemeID }) {
		t.Fatal("Pixel Deck is not a selectable app theme")
	}
	p := tm.colors()
	a.pal = p
	if !a.pixelThemeActive() || p.identity.instrument || p.identity.liquidGlass || p.identity.poster || p.identity.editorial || a.materialTheme() {
		t.Fatal("Pixel Deck inherited another full renderer")
	}
	if render, _ := themeSketchFor(pixelAppThemeID); render != pixelThemeSketch {
		t.Fatal("theme comparison uses the generic sketch")
	}
	for _, bed := range []ui.Color{p.bg, p.sidebar, p.identity.raised, p.identity.nowPlaying} {
		if paletteContrast(p.text, bed) < 7 || paletteContrast(p.muted, bed) < 4.5 {
			t.Fatal("instrument panels have insufficient text contrast")
		}
	}
	if paletteContrast(p.identity.onSelected, p.identity.selected) < 7 {
		t.Fatal("selected instrument key is unreadable")
	}
}

func TestPixelAppThemeRealRoutes(t *testing.T) {
	previous := spotify.Client
	var unexpectedHTTP atomic.Int32
	blocked := make(chan string, 16)
	spotify.Client = &http.Client{Transport: folderCoverTransport(func(req *http.Request) (*http.Response, error) {
		select {
		case blocked <- req.Method + " " + req.URL.Host + req.URL.Path:
		default:
		}
		unexpectedHTTP.Add(1)
		return nil, fmt.Errorf("no network in Pixel app theme proof")
	})}
	t.Cleanup(func() {
		spotify.Client = previous
		if calls := unexpectedHTTP.Load(); calls != 0 {
			for len(blocked) != 0 {
				t.Log(<-blocked)
			}
			t.Errorf("%d nonfixture network calls", calls)
		}
	})
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			fakePlaylistFolderPaths(t)
			rtl := lang == "ar"
			const wide, tall = 1260, 800
			a := portraitTestApp(rtl)
			a.nowPlaying = false
			a.settings.Language, a.settings.IconPack = lang, "rounded"
			a.settings.Fog, a.settings.Smoke, a.settings.HideHomeShortcuts = false, false, true
			a.settings.GlassIntensity = 0
			a.settings.LyricsLanguage, a.settings.LyricsTheme = "off", "dark"
			a.profile.Nickname = "Listener"
			if rtl {
				a.profile.Nickname = "\u0645\u0633\u062a\u0645\u0639"
			}
			a.homeSections = matrixProofShelves(a, rtl)
			art := a.art.original
			for i := 1; i <= 640; i++ {
				a.art.art[regularCoverRequest(art.source, i)] = art.cover
			}
			const uri = "spotify:playlist:PixelAppThemeFixture"
			catalog, nextName := "Sampler archive", "Next in the set"
			if rtl {
				catalog, nextName = "\u0623\u0631\u0634\u064a\u0641 \u0627\u0644\u062a\u0633\u062c\u064a\u0644\u0627\u062a", "\u0627\u0644\u0623\u063a\u0646\u064a\u0629 \u0627\u0644\u062a\u0627\u0644\u064a\u0629"
			}
			tr := *a.pl.Current()
			tr.Artists = []spotify.Artist{{Name: a.profile.Nickname}}
			lines, _ := a.pl.Lyrics()
			next := spotify.Track{ID: "pixel-theme-next", Name: nextName, Duration: 161000, Album: spotify.Album{PicURL: art.source}}
			const songAt = 5 * time.Second
			a.pl.Cue([]spotify.Track{tr, next})
			out := &findTestOutput{position: songAt}
			a.pl.AttachFixtureOutput(out)
			a.pl.TogglePlay() // The fixture attach represents an already-playing output.
			a.pl.SetLyrics(lines)
			a.pl.Seek(songAt)
			collection := spotify.Playlist{ID: uri, Name: catalog, CoverURL: art.source, Tracks: []spotify.Track{tr, next}}
			a.mine = []spotify.Playlist{collection}
			a.setCachedPlaylist(uri, &collection)
			a.route = route{page: pageSettings}
			v := ui.NewTesterWith(a.view, wide, tall, ui.TesterOptions{
				Dark: true, Preferences: ui.Preferences{ReduceMotion: true}, Now: time.Unix(1_700_000_000, 0),
			})
			if rtl {
				v.SetTitleBar(ui.TitleBar{Height: 40, Left: 132})
				v.SetDirection(ui.RightToLeft)
			} else {
				v.SetTitleBar(ui.TitleBar{Height: 40, Right: 132})
			}
			bounds := func(role ui.Role, name string) ui.AccessInfo {
				t.Helper()
				el, ok := v.AccessByRole(role, name)
				if !ok || el.Offscreen || el.Bounds.W < 2 || el.Bounds.H < 2 {
					t.Fatalf("missing visible accessible %q: %+v", name, el)
				}
				return el
			}
			settle(v)
			click(t, v, l10n.T("Standard colors"))
			settle(v)
			click(t, v, l10n.T("Pixel Deck"))
			settle(v)
			if !a.pixelThemeActive() || a.settings.IconPack != "rounded" || a.settings.LyricsVisualizer != "album" {
				t.Fatal("selecting the app theme changed an independent setting")
			}
			saveTestFrame(t, v, "pixel-app-settings-"+lang+".png")
			click(t, v, l10n.T("Made for you"))
			settle(v)
			nav := bounds(ui.RoleButton, l10n.T("Made for you"))
			if nav.Current != ui.CurrentPage || !nav.Focusable || v.HasText(l10n.T("Pixel Deck")) {
				t.Fatal("Pixel theme printed its name or lost active navigation semantics")
			}
			feedName := a.homeSections[0].Title
			first := a.homeSections[0].Items[0].List.Name
			feedPos, ok := v.Find(feedName)
			item := bounds(ui.RoleButton, first)
			if !ok || item.Bounds.Y <= feedPos.Y {
				t.Fatal("Home lost the actual shelf or its first item")
			}
			saveTestFrame(t, v, "pixel-app-home-"+lang+".png")
			pixel := matrixProofImage(v)
			for _, other := range []string{dotMatrixTheme, carbonThemeID} {
				a.settings.AppTheme = other
				settle(v)
				gray := matrixProofImage(v)
				if pixel.Bounds() != gray.Bounds() || slices.Equal(pixel.Pix, gray.Pix) {
					t.Fatal("Pixel and another theme use indistinguishable grayscale layout", other)
				}
				saveMatrixGrayProof(t, "pixel-app-vs-"+other+"-"+lang+".png", pixel, gray)
			}
			a.settings.AppTheme = pixelAppThemeID
			v.SetSize(735, 850)
			v.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: true})
			settle(v)
			compactNav := bounds(ui.RoleButton, l10n.T("Made for you"))
			if compactNav.Current != ui.CurrentPage {
				t.Fatal("high contrast lost the active pixel destination")
			}
			bounds(ui.RoleButton, l10n.T("Play/Pause"))
			click(t, v, catalog)
			settle(v)
			if a.route.page != pagePlaylist || a.route.playlist != uri {
				t.Fatal("the actual native library row no longer opens its collection")
			}
			bounds(ui.RoleHeading, catalog)
			bounds(ui.RoleButton, l10n.T("Enlarge cover art"))
			if !v.HasText(nextName) {
				t.Fatal("compact cartridge displaced real track rows")
			}
			saveTestFrame(t, v, "pixel-app-compact-collection-"+lang+".png")
			click(t, v, l10n.T("Settings"))
			settle(v)
			if tab := bounds(ui.RoleTab, l10n.T("Appearance")); !tab.Selected || !tab.Focusable {
				t.Fatal("compact Settings no longer exposes the active native tab")
			}
			saveTestFrame(t, v, "pixel-app-compact-settings-"+lang+".png")
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			v.SetSize(wide, tall)
			a.nowPlaying, a.npPane = true, paneLyrics
			// Closing Now Playing intentionally releases its one original.
			// Supply the same decoded fixture before reopening it.
			a.art.original = art
			v.Move(wide/2, 18)
			settle(v)
			sung := lines[1].Text
			nowLyric := func() {
				t.Helper()
				if a.pl.SongPosition() != songAt || a.lyricAt != 1 {
					t.Fatalf("theme changed the real lyric clock: %v / %d", a.pl.SongPosition(), a.lyricAt)
				}
				bounds(ui.RoleButton, sung)
			}
			nowLyric()
			bounds(ui.RoleButton, l10n.T("Play/Pause"))
			bounds(ui.RoleSlider, l10n.T("Playback position"))
			bounds(ui.RoleSlider, l10n.T("Volume"))
			if !a.pixelStandardPlayer() || a.etchedDeckActive(wide, tall) || a.pl.Playing() {
				t.Fatal("the app theme replaced the independent renderer or started playback")
			}
			saveTestFrame(t, v, "pixel-app-player-"+lang+".png")
			click(t, v, l10n.T("Play/Pause"))
			settle(v)
			if !a.pl.Playing() || out.playCalls != 1 {
				t.Fatal("hardware-styled key did not invoke the real play control")
			}
			click(t, v, l10n.T("Play/Pause"))
			v.Move(wide/2, 18)
			settle(v)
			for _, reduce := range []bool{false, true} {
				v.SetPreferences(ui.Preferences{ReduceMotion: reduce})
				settle(v)
				if frames := framesAt(a, v, songAt); frames != 0 {
					t.Fatalf("paused Pixel theme asked for %d unneeded frames (reduced=%t)", frames, reduce)
				}
			}
			click(t, v, l10n.T("List"))
			settle(v)
			bounds(ui.RoleButton, nextName)
			if a.npPane != paneQueue {
				t.Fatal("Pixel frame did not preserve the queue tab")
			}
			click(t, v, lyricsName(a.pl.Current()))
			v.Move(wide/2, 20)
			settle(v)
			click(t, v, l10n.T("Visualizer"))
			settle(v)
			click(t, v, l10n.T("Pixel Deck"))
			settle(v)
			if !a.etchedDeckActive(wide, tall) || a.pixelStandardPlayer() ||
				a.settings.AppTheme != pixelAppThemeID || a.settings.IconPack != "rounded" {
				t.Fatal("choosing the identically named visualizer modified app theme or pack")
			}
			nowLyric()
			if len(a.art.busy) != 0 {
				t.Fatal("preview route started an unexpected artwork loader")
			}
			v.SetSize(550, 740)
			settle(v)
			if !a.portraitShowing || a.settings.LyricsVisualizer != etchedDeckMode {
				t.Fatal("theme or visualizer replaced automatic Vertical Player behavior")
			}
		})
	}
}

// At zero elapsed not even the first segment is lit; at half a 121px
// rail, only the contiguous six cells before 50% are lit. No fake levels.
func TestPixelAppSeekUsesActualElapsed(t *testing.T) {
	bed, ink := ui.Hex("#213246"), ui.Hex("#A3DDD3")
	v := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Children(func() {
			ui.Box(c).Size(121, 13).Draw(func(p *ui.Painter, r ui.Rect) { drawPixelSeek(p, r, 0, bed, ink, 4) })
			ui.Box(c).Size(121, 13).Draw(func(p *ui.Painter, r ui.Rect) { drawPixelSeek(p, r, .5, bed, ink, 4) })
		})
	}, 123, 32)
	v.Frame()
	gray := matrixProofImage(v)
	firstInk, secondInk := 0, 0

	// Color tolerance is unnecessary in an aligned solid fill: the sample
	// is at the centerline and the gray conversion used for both is equal.
	inkValue := gray.GrayAt(3, 19).Y
	baseline := gray.GrayAt(3, 6).Y
	if inkValue <= baseline {
		t.Fatal("half-duration rail did not light")
	}
	for x := range 121 {
		if gray.GrayAt(x, 6).Y == inkValue {
			firstInk++
		}
		if gray.GrayAt(x, 19).Y == inkValue {
			secondInk++
		}
	}
	if firstInk != 0 || secondInk < 43 || secondInk > 54 {
		t.Fatalf("untruthful elapsed cells: %d / %d", firstInk, secondInk)
	}
}
