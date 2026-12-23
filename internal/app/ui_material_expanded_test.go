package app

import (
	"fmt"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func materialExpandedFixture(rtl bool) (*app, *findTestOutput) {
	a := portraitTestApp(rtl)
	a.settings.AppTheme = "material-dark"
	if !rtl {
		a.settings.AppTheme = "material-light"
	}
	a.settings.LyricsVisualizer = ""
	a.settings.Fog, a.settings.Smoke = false, false
	a.settings.LyricsLanguage = "off"
	a.nowPlaying = false
	a.route = route{page: pageHome}
	a.homeSections = testSections(1)
	a.settings.HideHomeShortcuts = true
	original := a.art.original
	for _, px := range []int{32, 48, 64, 80, 96, 120, 128, 192, 256, 320, 400, 480, 600, 640} {
		a.art.art[regularCoverRequest(original.source, px)] = original.cover
	}
	blockThemeFixtureArtwork(a)
	song := *a.pl.Current()
	song.Artists = []spotify.Artist{{Name: "Material artist"}}
	lines, _ := a.pl.Lyrics()
	a.pl.Cue([]spotify.Track{song, {ID: "test-material-queue-next", Name: "Material queue next", Duration: 180000}})
	a.pl.SetLyrics(lines)
	out := &findTestOutput{position: 5 * time.Second}
	a.pl.AttachFixtureOutput(out)
	if a.pl.Playing() {
		a.pl.TogglePlay()
	}
	return a, out
}

func materialExpandedTester(a *app, w, h int, rtl, still bool, inspect ...func(*ui.Context)) *ui.Tester {
	v := ui.NewTesterWith(func(c *ui.Context) {
		a.view(c)
		for _, look := range inspect {
			look(c)
		}
	}, w, h, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: still},
		Now:         time.Unix(1_700_000_000, 0),
	})
	caption := ui.TitleBar{Height: 40, Right: 142}
	if rtl {
		v.SetDirection(ui.RightToLeft)
		caption.Left, caption.Right = caption.Right, 0
	}
	v.SetTitleBar(caption)
	v.Frame()
	v.Advance(700 * time.Millisecond)
	v.Frame()
	return v
}

// The default Material surface and the separately selected Material
// visualizer deliberately have different layout and motion contracts.
func TestMaterialExpandedAppPlayer(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			for _, dims := range [][2]int{{1280, 800}, {mainWindowMinWidth, mainWindowMinHeight}} {
				t.Run(fmt.Sprint(dims[0]), func(t *testing.T) {
					w, h := float32(dims[0]), float32(dims[1])
					a, out := materialExpandedFixture(rtl)
					var dockCover ui.Rect
					v := materialExpandedTester(a, dims[0], dims[1], rtl, true, func(c *ui.Context) {
						if !a.nowPlaying && c.Resolve(a.npDockCover).Valid() {
							dockCover = a.npDockCover.Bounds(c)
						}
					})
					high := rtl && dims[0] == mainWindowMinWidth
					if high {
						v.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: true})
						v.SetScale(1.5)
						v.Frame()
					}
					start := a.route
					name := a.pl.Current().Name
					lines, ok := a.pl.Lyrics()
					if !ok || len(lines) < 2 {
						t.Fatal("expected a loaded synthetic lyric fixture")
					}
					active := lines[1].Text
					rect := func(label string) ui.Rect {
						t.Helper()
						r, ok := v.Find(label)
						if !ok || r.W <= 1 || r.H <= 1 || r.X < -1 || r.Y < -1 || r.X+r.W > w+1 || r.Y+r.H > h+1 {
							t.Fatalf("%q is not visible inside the expanded window: %+v", label, r)
						}
						return r
					}
					access := func(label string, role ui.Role) ui.AccessInfo {
						t.Helper()
						el, ok := v.AccessByRole(role, label)
						if !ok || !el.Focusable || el.Offscreen {
							t.Fatalf("%q is not an available keyboard target: %+v", label, el)
						}
						return el
					}
					// Click the actual bound artwork, not the separate Lyrics button
					// or the track text beside it. The current line must show at once.
					if dockCover.W <= 0 || dockCover.H <= 0 {
						t.Fatal("actual dock artwork has no layout")
					}
					trackID, playhead, playing := a.pl.Current().ID, out.position, a.pl.Playing()
					v.ClickAt(dockCover.X+dockCover.W/2, dockCover.Y+dockCover.H/2)
					v.Frame()
					v.Advance(600 * time.Millisecond)
					v.Frame()
					lyricsLabel := l10n.T("Lyrics")
					if !a.nowPlaying || a.npPane != paneLyrics || !a.materialExpandedActive(w, h) || !v.HasText(active) ||
						a.pl.Current().ID != trackID || out.position != playhead || a.pl.Playing() != playing {
						t.Fatal("dock artwork did not open the current live lyrics without changing playback")
					}
					dockLyricsCover := rect(l10n.T("Album cover"))
					line := rect(active)
					if !access(lyricsLabel, ui.RoleToggleButton).Checked || line.Y+line.H > dockLyricsCover.Y+1 {
						t.Fatalf("direct lyric entry did not reserve space for the active line: %+v / %+v", line, dockLyricsCover)
					}
					// The cover-only sheet remains a deliberate action in the player.
					click(t, v, lyricsLabel)
					v.Frame()
					v.Advance(600 * time.Millisecond)
					v.Frame()
					if a.npPane != paneMaterialCover || v.HasText(active) || access(lyricsLabel, ui.RoleToggleButton).Checked ||
						a.pl.Current().ID != trackID || out.position != playhead || a.pl.Playing() != playing {
						t.Fatal("explicit Lyrics toggle did not retain the cover-only view")
					}
					cover := rect(l10n.T("Album cover"))
					if dockLyricsCover.W > cover.W-26 {
						t.Fatalf("cover-only view did not enlarge the artwork: %+v / %+v", dockLyricsCover, cover)
					}
					title := rect(name)
					seek := access(l10n.T("Playback position"), ui.RoleSlider).Bounds
					volume := access(l10n.T("Volume"), ui.RoleSlider).Bounds
					play := access(l10n.T("Play/Pause"), ui.RoleButton).Bounds
					prev := access(l10n.T("Previous"), ui.RoleButton).Bounds
					next := access(l10n.T("Next"), ui.RoleButton).Bounds
					close := access(l10n.T("Close Now Playing"), ui.RoleButton).Bounds
					full := access(l10n.T("Full screen"), ui.RoleButton).Bounds
					if cover.Y < h*.38 || cover.W < cover.H-.5 || cover.W > cover.H+.5 || cover.Y+cover.H > seek.Y+1 ||
						title.Y+title.H > seek.Y+1 || seek.W < w*.76 || seek.Y+seek.H > play.Y+1 ||
						volume.Y < seek.Y+seek.H || prev.X+prev.W > play.X || play.X+play.W > next.X ||
						(!rtl && (cover.X+cover.W > title.X+1 || full.X+full.W > w-142)) ||
						(rtl && (title.X+title.W > cover.X+1 || full.X < 142)) || close.Y > 46 {
						t.Fatalf("unsafe expanded geometry: cover=%+v title=%+v seek=%+v play=%+v volume=%+v close=%+v full=%+v",
							cover, title, seek, play, volume, close, full)
					}
					if high {
						r1, g1, b1, _ := v.Image().At(2, 100).RGBA()
						r2, g2, b2, _ := v.Image().At(2, 350).RGBA()
						if r1 != r2 || g1 != g2 || b1 != b2 || max(r1, g1, b1) > 40*257 {
							t.Fatal("high contrast brought through the colored background wash")
						}
						saveTestFrame(t, v, "material-expanded-cover-ar-high-contrast.png")
					}
					saveTestFrame(t, v, fmt.Sprintf("material-expanded-cover-%s-%d.png", lang, dims[0]))
					label := l10n.T("Lyrics")
					for i := 0; i < 32 && !v.Focused(label); i++ {
						v.Key(0, ui.KeyTab)
						v.Frame()
					}
					if !v.Focused(label) {
						t.Fatal("could not reach the lyrics toggle by keyboard")
					}
					v.Key(0, ui.KeyEnter)
					v.Frame()
					v.Advance(600 * time.Millisecond)
					v.Frame()
					lyricCover := rect(l10n.T("Album cover"))
					line = rect(active)
					if a.npPane != paneLyrics || !access(label, ui.RoleToggleButton).Checked ||
						lyricCover.W > cover.W-26 || line.Y+line.H > lyricCover.Y+1 {
						t.Fatalf("lyrics did not get their own space above a smaller cover: %+v / %+v", line, lyricCover)
					}
					saveTestFrame(t, v, fmt.Sprintf("material-expanded-lyrics-%s-%d.png", lang, dims[0]))
					click(t, v, l10n.T("Queue"))
					if a.npPane != paneQueue || !access(l10n.T("Queue"), ui.RoleToggleButton).Checked ||
						v.HasText(active) || !v.HasText("Material queue next") {
						t.Fatal("could not switch from lyrics to the real queue")
					}
					click(t, v, l10n.T("Queue"))
					if a.npPane != paneMaterialCover || v.HasText("Material queue next") || a.pl.Playing() {
						t.Fatal("closing Queue altered playback or kept the queue visible")
					}
					click(t, v, l10n.T("Play/Pause"))
					if !a.pl.Playing() {
						t.Fatal("the expanded transport did not reach the existing player")
					}
					click(t, v, l10n.T("Play/Pause"))
					v.ClickAt(seek.X+seek.W*.4, seek.Y+seek.H*.5)
					v.Frame()
					if a.pl.Playing() || out.position < 67*time.Second || out.position > 77*time.Second {
						t.Fatalf("screen-wide scrub moved elsewhere or resumed playback: %v", out.position)
					}
					v.ClickAt(volume.X+volume.W*.72, volume.Y+volume.H*.5)
					v.Frame()
					if a.volume < .64 || a.volume > .8 {
						t.Fatalf("volume did not follow its visible slider: %f", a.volume)
					}
					v.Move(w*.5, h*.35)
					v.Advance(time.Second)
					v.Frame()
					if n := framesAt(a, v, 30*time.Second); n != 0 {
						t.Fatalf("closed lyrics still requested %d idle frames", n)
					}
					v.Key(0, ui.KeyEscape)
					v.Frame()
					if a.nowPlaying || a.route != start || !v.HasText(l10n.T("Open Now Playing")) || len(a.art.busy) != 0 {
						t.Fatalf("close did not return to its existing route: %+v, art work=%v", a.route, a.art.busy)
					}
				})
			}
		})
	}
}

// The representative pixels are outside both rails and below the fixed
// title strip. The moving edge must be full width, not a cover-origin warp.
func TestMaterialExpandedReversesFromDock(t *testing.T) {
	testLanguage(t, "en")
	const w, h = 1180, 760
	a, _ := materialExpandedFixture(false)
	v := materialExpandedTester(a, w, h, false, false)
	initial := v.Image()
	base := image.NewRGBA(initial.Bounds())
	copy(base.Pix, initial.Pix)
	changeEdge := func(img image.Image, x int) int {
		for y := 55; y < h-playerBarHeight-4; y++ {
			aR, aG, aB, _ := base.At(x, y).RGBA()
			bR, bG, bB, _ := img.At(x, y).RGBA()
			if aR>>8 != bR>>8 || aG>>8 != bG>>8 || aB>>8 != bB>>8 {
				return y
			}
		}
		return h
	}
	saveTestFrame(t, v, "material-expanded-motion-rest.png")
	click(t, v, l10n.T("Open Now Playing"))
	if !v.FramePending() {
		t.Fatal("the ordinary Material entry snapped instead of rising from the dock")
	}
	v.Advance(155 * time.Millisecond)
	v.Frame()
	left, right := changeEdge(v.Image(), 2), changeEdge(v.Image(), w-3)
	if left <= 55 || left >= h-playerBarHeight-4 || right != left {
		t.Fatalf("the intermediate sheet is not full-width or following the bottom edge: %d / %d", left, right)
	}
	saveTestFrame(t, v, "material-expanded-motion-mid.png")
	a.nowPlaying = false
	v.Frame()
	if y := changeEdge(v.Image(), w-3); y < right-3 || y > right+3 {
		t.Fatalf("reversing course jumped from y=%d to y=%d", right, y)
	}
	v.Advance(110 * time.Millisecond)
	v.Frame()
	retreat := changeEdge(v.Image(), w-3)
	a.nowPlaying = true
	v.Frame()
	if y := changeEdge(v.Image(), w-3); y < retreat-3 || y > retreat+3 {
		t.Fatalf("reopening mid-close jumped from y=%d to y=%d", retreat, y)
	}
	v.Advance(time.Second)
	v.Frame()
	if changeEdge(v.Image(), w-3) != 55 || !v.HasText(l10n.T("Album cover")) {
		t.Fatal("the reversal did not settle into the expanded sheet")
	}
	saveTestFrame(t, v, "material-expanded-motion-settled.png")
}

func TestMaterialExpandedGateLeavesExplicitModesAlone(t *testing.T) {
	a, _ := materialExpandedFixture(false)
	if !a.materialExpandedActive(880, 580) || a.materialExpandedActive(670, 580) {
		t.Fatal("normal desktop and automatic Vertical Player must use separate layouts")
	}
	a.settings.LyricsVisualizer = materialDeckMode
	if a.materialExpandedActive(1280, 800) || !a.materialPlayerActive(1280, 800) ||
		a.defaultNowPlayingPane() != paneLyrics {
		t.Fatal("the explicit Material visualizer cannot be replaced by the implicit sheet")
	}
	a.settings.LyricsVisualizer = ""
	a.npPane = paneStage
	a.settings.LyricsStage = true
	if a.materialExpandedActive(1280, 800) || a.defaultNowPlayingPane() != paneStage {
		t.Fatal("Stage stopped taking precedence")
	}
	a.npPane, a.settings.LyricsStage = paneLyrics, false
	a.settings.AppTheme = "studio-paper"
	if a.materialExpandedActive(1280, 800) {
		t.Fatal("the implicit Material sheet leaked into another theme")
	}
}

func TestMaterialDefaultVisualizerKeepsCurrentLyrics(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			a, _ := materialExpandedFixture(rtl)
			v := materialExpandedTester(a, 1280, 800, rtl, true)
			click(t, v, l10n.T("Open Now Playing"))
			before := a.pl.Current().ID
			lines, ok := a.pl.Lyrics()
			if !ok || len(lines) < 2 {
				t.Fatal("missing fixture lyrics")
			}
			if a.npPane != paneLyrics || !v.HasText(lines[1].Text) {
				t.Fatal("dock did not open existing lyrics")
			}
			click(t, v, l10n.T("Lyrics"))
			v.Frame()
			if a.npPane != paneMaterialCover || v.HasText(lines[1].Text) {
				t.Fatal("could not intentionally enter the cover-only sheet")
			}
			// Explicitly reselecting the default visualizer in cover-only also
			// opens lyrics without asking for a different track.
			a.chooseVisualizer("album")
			v.Frame()
			v.Advance(time.Second)
			v.Frame()
			if a.npPane != paneLyrics || !v.HasText(lines[1].Text) || a.pl.Current().ID != before {
				t.Fatal("default visualizer did not present the already loaded lyrics")
			}
			// Switch into an explicit visualizer and back with a stale scroll
			// from the previous geometry; keep the same song and playing status.
			a.chooseVisualizer(materialDeckMode)
			v.Frame()
			v.Advance(600 * time.Millisecond)
			v.Frame()
			a.lyricScroll.Y = 9000
			a.lyricAt = 1
			a.chooseVisualizer("album")
			v.Frame()
			v.Advance(time.Second)
			v.Frame()
			if a.npPane != paneLyrics || a.pl.Current().ID != before || a.lyricScroll.Y > 1000 || !v.HasText(lines[1].Text) {
				t.Fatalf("default return lost lyrics or scroll: %d / %v", a.npPane, a.lyricScroll.Y)
			}
		})
	}
}

func TestMaterialDockEntryPreservesExplicitLyricsView(t *testing.T) {
	for _, tc := range []struct {
		mode  string
		stage bool
		want  int
	}{
		{"", true, paneStage},
		{materialDeckMode, false, paneLyrics},
	} {
		a, _ := materialExpandedFixture(false)
		a.settings.LyricsVisualizer = tc.mode
		a.settings.LyricsStage = tc.stage
		v := materialExpandedTester(a, 1280, 800, false, true)
		id := a.pl.Current().ID
		click(t, v, l10n.T("Open Now Playing"))
		v.Frame()
		if !a.nowPlaying || a.npPane != tc.want || a.pl.Current().ID != id || a.materialExpandedActive(1280, 800) {
			t.Fatalf("explicit Stage or visualizer choice changed on dock entry: %v / %d", tc, a.npPane)
		}
	}
}
