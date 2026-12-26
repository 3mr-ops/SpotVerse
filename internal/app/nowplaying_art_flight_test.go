package app

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"math"
	"testing"
	"time"
	"vinyl/internal/l10n"
)

func heroCenter(r ui.Rect) (float32, float32) { return r.X + r.W*.5, r.Y + r.H*.5 }
func heroDistance(a, b ui.Rect) float64 {
	x, y := heroCenter(a)
	u, v := heroCenter(b)
	return math.Hypot(float64(x-u), float64(y-v))
}

// Real button and actual visualizer layouts, including the native
// Material sheet, dark and glass identities, the etched record and the
// carousel. CD Case travels as a complete layer instead; see
// TestJewelCaseCloseGenieActualDock. Capture the visual transform of the
// bound cover, not an inferred position or the layout's final rectangle.
func TestNowPlayingSharedArtworkFlight(t *testing.T) {
	flatGenie(t)
	cases := []struct {
		name, theme, mode string
		w, h              int
	}{
		{"simple", "", "album", 1160, 740},
		{"nothing", carbonThemeID, "album", 1160, 740},
		{"material", materialDarkAppID, "", 1160, 740},
		{"material-explicit", materialDarkAppID, materialDeckMode, 1160, 740},
		{"liquid-glass", "liquid-glass", "album", 1160, 740},
		{"signal", "signal", "album", 1160, 740},
		{"pixel", pixelAppThemeID, "album", 1160, 740},
		{"pixel-deck", pixelAppThemeID, "pixel-deck", 1160, 740},
		{"y2k", y2kThemeID, "album", 1160, 740},
		{"chrome", chromeThemeID, "album", 1160, 740},
		{"paper", "studio-paper", "album", 1160, 740},
		{"midnight", "midnight", "album", 1160, 740},
		{"blue-hour", "blue-hour", "album", 1160, 740},
		{"velvet-room", "velvet-room", "album", 1160, 740},
		{"material-light", materialLightAppID, "", 1160, 740},
		{"carousel", "", coverCarouselMode, 1160, 740},
		{"wash", "", "artwork-wash", 1160, 740},
		{"portrait", "", artworkGlowMode, 1160, 740},
	}
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					a := portraitTestApp(lang == "ar")
					a.nowPlaying = false
					a.settings.Language = lang
					a.settings.AppTheme = tc.theme
					a.settings.LyricsVisualizer = tc.mode
					a.settings.GlassIntensity = 0
					a.settings.Fog = false
					a.settings.Smoke = false
					a.settings.LyricsTheme = "dark"
					a.route = route{page: pageSearch}
					blockThemeFixtureArtwork(a)
					var hero, dock ui.Rect
					v := ui.NewTesterWith(func(c *ui.Context) {
						a.view(c)
						ui.Box(c).Absolute().Top(0).Left(0).Size(1, 1).PassThrough().AccessHidden(true).Draw(func(p *ui.Painter, _ ui.Rect) {
							if el := c.Resolve(a.npHeroCover); el.Valid() {
								hero = el.Bounds()
							}
							if el := c.Resolve(a.npDockCover); el.Valid() {
								dock = el.Bounds()
							}
						})
					}, tc.w, tc.h, ui.TesterOptions{Dark: true, RefreshHz: 10, Now: time.Unix(1000, 0)})
					if lang == "ar" {
						v.SetDirection(ui.RightToLeft)
					}
					v.Frame()
					v.Advance(100 * time.Millisecond)
					v.Frame()
					start := dock
					if start.W < 1 {
						t.Fatal("wide fixture must display artwork")
					}
					click(t, v, l10n.T("Open Now Playing"))
					v.Frame()
					v.Advance(100 * time.Millisecond)
					v.Frame()
					early := hero
					if a.npMaterialFlightRect.W > 1 {
						early = a.npMaterialFlightRect
					}
					v.Advance(npSettle + 200*time.Millisecond)
					v.Frame()
					end := hero
					if early.W < 1 || end.W < 1 {
						t.Fatalf("actual hero missing early=%+v end=%+v", early, end)
					}
					total := heroDistance(start, end)
					if total > 30 && (heroDistance(early, end) > total+5 || heroDistance(early, end) < 4 || heroDistance(early, start) > total+5) {
						t.Fatalf("artwork did not travel toward actual cover: start=%+v early=%+v end=%+v", start, early, end)
					}
					if end.W > start.W+20 && early.W >= end.W-2 {
						t.Fatalf("artwork jumped directly to final size: start=%+v early=%+v end=%+v", start, early, end)
					}
					t.Logf("%s real art: dock=%+v early=%+v settled=%+v", fmt.Sprint(tc.name), start, early, end)
					v.Key(0, ui.KeyEscape)
					v.Frame()
					v.Advance(npSettle + 100*time.Millisecond)
					v.Frame()
					if a.nowPlaying {
						t.Fatal("closing after flight did not restore dock")
					}
				})
			}
		})
	}
}

func TestNowPlayingSharedArtworkReducedAndMissing(t *testing.T) {
	a := portraitTestApp(false)
	tr := a.pl.Current()
	v := ui.NewTesterWith(func(c *ui.Context) {
		if got := a.artworkFlightTransition(c, tr, ui.ElementTransition{}); got.Match != nil {
			t.Error("reduced motion created a fly match")
		}
		if a.materialArtworkFlying(c) {
			t.Error("reduced motion started material flight")
		}
	}, 400, 300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	v.Frame()
	tr.Album.PicURL = ""
	v = ui.NewTester(func(c *ui.Context) {
		if got := a.artworkFlightTransition(c, tr, ui.ElementTransition{}); got.Match != nil {
			t.Error("missing artwork created a fly match")
		}
	}, 400, 300)
	v.Frame()
}
