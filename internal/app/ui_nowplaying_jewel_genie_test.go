package app

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

// Click the real dock, close with Escape, and reverse motion in both
// directions from the visible progress. The complete CD used to bypass
// the shared layer Genie in both directions.
func TestJewelCaseCloseGenieActualDock(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		for _, theme := range []string{"", carbonThemeID, materialDarkAppID} {
			t.Run(lang+"/"+theme, func(t *testing.T) {
				testLanguage(t, lang)
				a := portraitTestApp(lang == "ar")
				a.nowPlaying, a.npOpen = false, false
				a.npPane = paneQueue
				a.settings.Language = lang
				a.settings.AppTheme, a.settings.LyricsVisualizer = theme, jewelCaseMode
				a.settings.GlassIntensity, a.settings.Fog, a.settings.Smoke = 0, false, false
				a.settings.LyricsTheme = "dark"
				if theme == materialDarkAppID {
					// A preference for videos isn't an actual visible video; an
					// audio-only Jewel view should still open and close normally.
					a.pl.VideoNext()
					if !a.pl.VideoOn() || a.pl.ShowsVideo() {
						t.Fatal("fixture must prefer video while playing audio only")
					}
				}
				a.route = route{page: pageSettings}
				source := a.pl.Current().Album.PicURL
				pix := image.NewRGBA(image.Rect(0, 0, 480, 480))
				draw.Draw(pix, pix.Bounds(), image.NewUniform(color.RGBA{248, 6, 249, 255}), image.Point{}, draw.Src)
				art := &artwork{bmp: ui.NewBitmap(pix), tint: ui.RGB(100, 110, 120)}
				a.art.original = activeOriginalArt{source: source, cover: art, finished: true}
				for _, size := range []int{48, 64, 96, 128, 192, 256, 320, 400, 480, 600, 640} {
					a.art.art[regularCoverRequest(source, size)] = art
				}
				blockThemeFixtureArtwork(a)
				prefs := ui.Preferences{}
				var dock, hero ui.Rect
				var heroValid bool
				v := ui.NewTesterWith(func(c *ui.Context) {
					a.view(c)
					ui.Box(c).Absolute().Top(0).Left(0).Size(1, 1).PassThrough().AccessHidden(true).Draw(func(p *ui.Painter, _ ui.Rect) {
						dock = ui.Rect{}
						if d := c.Resolve(a.npDockCover); d.Valid() {
							dock = d.Bounds()
						}
						heroValid = false
						if d := c.Resolve(a.npHeroCover); d.Valid() {
							hero = d.LayoutBounds()
							heroValid = true
						}
					})
				}, 1160, 740, ui.TesterOptions{Dark: true, RefreshHz: 6, Now: time.Unix(1000, 0), Preferences: prefs})
				if lang == "ar" {
					v.SetDirection(ui.RightToLeft)
				}
				v.Frame()
				v.Advance(100 * time.Millisecond)
				v.Frame()
				if dock.W < 10 || dock.H < 10 {
					t.Fatal("fixture must have a real dock thumbnail")
				}
				destination := dock
				paintCount := 0
				var progress float32
				var target ui.Rect
				original, onCPU := genieDraw, genieOnCPU
				genieOnCPU = true
				// Capture the real accelerated-path destination. Draw the same
				// scaled image as the production software fallback to keep this
				// multi-theme renderer regression inexpensive. Other shader tests
				// separately verify the true Genie warp/fade primitive.
				genieDraw = func(p *ui.Painter, box ui.Rect, content *ui.Bitmap, _ ui.Point, amount float32, anchor ui.Rect) {
					paintCount++
					progress, target = amount, anchor
					scaled := ui.Rect{X: lerp(box.X, anchor.X, amount), Y: lerp(box.Y, anchor.Y, amount), W: lerp(box.W, anchor.W, amount), H: lerp(box.H, anchor.H, amount)}
					p.ImageRegion(content, ui.Rect{}, scaled, ui.ImageOptions{Tint: white.Alpha(1 - easeOutCubic(max(0, (amount-.65)/.35)))})
				}
				t.Cleanup(func() { genieDraw, genieOnCPU = original, onCPU })
				open := l10n.T("Open Now Playing")
				click(t, v, open)
				v.Frame()
				if !a.nowPlaying || !heroValid {
					t.Fatal("actual CD did not open")
				}
				// The exact closed endpoint doesn't paint, but the next
				// frame must animate the whole case from the real cover.
				if a.genieAmount(v.Now()) != 1 {
					t.Fatal("CD open did not start at the actual dock")
				}
				assertDock := func() {
					t.Helper()
					if target.W < 1 || math.Abs(float64(target.X-destination.X))+math.Abs(float64(target.Y-destination.Y))+math.Abs(float64(target.W-destination.W))+math.Abs(float64(target.H-destination.H)) > 5 {
						t.Fatalf("Genie targeted %+v, actual dock %+v", target, destination)
					}
				}
				v.Advance(genieTime / 2)
				v.Frame()
				if paintCount == 0 || progress < .25 || progress > .75 {
					t.Fatalf("opening did not progress from the dock: paints=%d amount=%v", paintCount, progress)
				}
				assertDock()
				openHero := hero
				caseBox, ok := v.Find(l10n.T("CD case"))
				if !ok {
					t.Fatal("actual physical case missing during open")
				}
				saveTestFrame(t, v, "jewel-genie-open-mid-"+lang+"-"+theme+".png")
				opening := progress
				v.Key(0, ui.KeyEscape)
				v.Frame()
				if a.nowPlaying || math.Abs(float64(a.genieAmount(v.Now())-opening)) > .06 {
					t.Fatal("closing a partly opened case snapped its layer")
				}
				if hero != openHero {
					t.Fatal("closing relaid out the physical disc")
				}
				assertDock()
				v.Advance(genieTime / 4)
				v.Frame()
				if got := a.genieAmount(v.Now()); got <= opening || got >= 1 {
					t.Fatalf("closing did not reverse toward dock: %v", got)
				}
				midway := a.genieAmount(v.Now())
				click(t, v, open)
				v.Frame()
				if !a.nowPlaying || math.Abs(float64(a.genieAmount(v.Now())-midway)) > .06 {
					t.Fatal("reversing mid-close snapped the case")
				}
				v.Advance(genieTime / 4)
				v.Frame()
				if got := a.genieAmount(v.Now()); got >= midway || got <= 0 {
					t.Fatalf("reopened case did not reverse toward open: %v", got)
				}
				v.Advance(npSettle + 50*time.Millisecond)
				v.Frame()
				reopened, ok := v.Find(l10n.T("CD case"))
				if !heroValid || !ok || reopened != caseBox || a.genieAmount(v.Now()) != 0 {
					t.Fatalf("reopen changed actual physical case: before=%+v after=%+v heroValid=%v amount=%v", caseBox, reopened, heroValid, a.genieAmount(v.Now()))
				}
				// Finish the actual close; the stage is removed and only the real
				// dock marker remains. No late flying copy or child art ghost.
				v.Key(0, ui.KeyEscape)
				v.Frame()
				if math.Abs(float64(progress)) > .02 {
					t.Fatal("a settled CD case did not close from its open pose")
				}
				assertDock()
				v.Advance(genieTime / 2)
				v.Frame()
				if progress < .25 || progress > .75 {
					t.Fatalf("closing did not shrink progressively: %v", progress)
				}
				assertDock()
				saveTestFrame(t, v, "jewel-genie-close-mid-"+lang+"-"+theme+".png")
				v.Advance(npSettle + nowPlayingArtworkFlight.Duration + 100*time.Millisecond)
				v.Frame()
				if heroValid || a.nowPlaying || a.genieAmount(v.Now()) != 1 {
					t.Fatal("settled close retained CD content")
				}
				oldPaints := paintCount
				v.Advance(100 * time.Millisecond)
				v.Frame()
				if paintCount != oldPaints {
					t.Fatal("closed case kept painting a genie")
				}
				img := v.Image()
				inside, outside := 0, 0
				markerBounds := image.Rectangle{}
				for y := 0; y < img.Bounds().Max.Y; y++ {
					for x := 0; x < img.Bounds().Max.X; x++ {
						p := img.RGBAAt(x, y)
						if p.R > 243 && p.G < 15 && p.B > 243 {
							markerBounds = markerBounds.Union(image.Rect(x, y, x+1, y+1))
							if float32(x) >= destination.X-2 && float32(x) <= destination.X+destination.W+2 && float32(y) >= destination.Y-2 && float32(y) <= destination.Y+destination.H+2 {
								inside++
							} else {
								outside++
							}
						}
					}
				}
				saveTestFrame(t, v, "jewel-genie-close-rest-"+lang+"-"+theme+".png")
				if inside < 200 || outside > 20 {
					t.Fatalf("dock artwork lost or duplicate flight remained: inside=%d outside=%d marker=%v dock=%+v expected=%+v", inside, outside, markerBounds, dock, destination)
				}
				v.SetPreferences(ui.Preferences{ReduceMotion: true})
				v.Frame()
				oldPaints = paintCount
				click(t, v, open)
				v.Frame()
				v.Key(0, ui.KeyEscape)
				v.Frame()
				if a.nowPlaying || a.genieAmount(v.Now()) != 1 || paintCount != oldPaints || heroValid {
					t.Fatal("reduced motion created a closing animation")
				}
			})
		}
	}
}
