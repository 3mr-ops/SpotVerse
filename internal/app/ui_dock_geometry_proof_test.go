//go:build spotverse_dock_proof

package app

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// Opt-in only: go test -tags spotverse_dock_proof ./internal/app -run '^TestCarbonPixelDockProof$' -v -count=1.
// Set NM_FRAMES to an existing proof directory to keep the paired PNGs.
func TestCarbonPixelDockProof(t *testing.T) {
	profile := t.TempDir()
	t.Setenv("APPDATA", profile)
	t.Setenv("LOCALAPPDATA", profile)
	t.Setenv("XDG_CONFIG_HOME", profile)
	previousClient := spotify.Client
	var requests atomic.Int32
	spotify.Client = &http.Client{Transport: folderCoverTransport(func(*http.Request) (*http.Response, error) {
		requests.Add(1)
		return nil, fmt.Errorf("no network in the dock geometry proof")
	})}
	t.Cleanup(func() {
		spotify.Client = previousClient
		if count := requests.Load(); count != 0 {
			t.Errorf("dock proof attempted %d network requests", count)
		}
	})

	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			for _, screen := range []themeGeometryFrame{
				{"roomy", 1440, 820},
				{"tight", mainWindowMinWidth, 720},
			} {
				t.Run(screen.name, func(t *testing.T) {
					a := newDockProofApp(lang, rtl)
					a.settings.AppTheme = carbonThemeID
					v := dockProofTester(a, screen.w, screen.h, rtl)
					var carbonPlay ui.Rect
					for _, theme := range []struct{ id, stem string }{
						{carbonThemeID, "carbon"},
						{pixelAppThemeID, "pixel"},
					} {
						// Same player, cached cover, width and title in both frames.
						// Change only the isolated in-memory setting. No settings save.
						a.settings.AppTheme = theme.id
						dockProofSettle(v)
						saveTestFrame(t, v, fmt.Sprintf("dock-proof-%s-%s-%s.png", theme.stem, screen.name, lang))
						img := v.Image()
						scale := float32(img.Bounds().Dy()) / float32(screen.h)
						bottom := img.Bounds()
						bottom.Min.Y = bottom.Max.Y - int(scale*float32(playerBarHeight)+.5)
						cover := dockProofArtwork(img, bottom)
						t.Logf("%s same-size footer cover_pixels=%v rendered_scale=%.3f", theme.stem, cover, scale)
						if screen.name == "roomy" && cover.Empty() {
							t.Errorf("%s roomy frame did not render the cached diagnostic cover", theme.stem)
						}
						if screen.name == "tight" && !cover.Empty() {
							t.Errorf("%s changed compact cover visibility: %v", theme.stem, cover)
						}
						var play, seek ui.Rect
						for _, name := range []string{"Open Now Playing", "Like", "Previous", "Play/Pause", "Next", "Playback position", "Volume"} {
							box := themeGeometryBounds(t, v, screen, l10n.T(name))
							t.Logf("%s %q %+v", theme.stem, name, box)
							switch name {
							case "Play/Pause":
								play = box
							case "Playback position":
								seek = box
							}
						}
						if theme.id == carbonThemeID {
							carbonPlay = play
						} else if screen.name == "tight" {
							// drawSeek paints a 4-DIP idle line centered in its real slider hitbox.
							gapPixels := (seek.Y + (seek.H-4)/2 - play.Y - play.H) * scale
							dx := play.X + play.W/2 - carbonPlay.X - carbonPlay.W/2
							dy := play.Y + play.H/2 - carbonPlay.Y - carbonPlay.H/2
							t.Logf("%s compact idle rail gap=%.2f physical px, play center delta=(%.2f,%.2f) DIP", theme.stem, gapPixels, dx, dy)
							if gapPixels < 5 || dx < -.25 || dx > .25 || dy < -1 || dy > 1 {
								t.Errorf("compact Pixel keys need rail clearance without drifting from the paired center")
							}
						}
						if a.pl.Playing() || a.pl.Current() == nil || a.pl.Current().Name != themeGeometryTitle || len(a.art.busy) != 0 {
							t.Fatalf("%s changed the fixture track/playback or requested artwork", theme.stem)
						}
					}
				})
			}
			t.Run("pixel-now-playing", func(t *testing.T) {
				a := newDockProofApp(lang, rtl)
				a.settings.AppTheme = pixelAppThemeID
				a.nowPlaying, a.npPane = true, paneLyrics
				screen := themeGeometryFrame{"player", 1440, 1080}
				v := dockProofTester(a, screen.w, screen.h, rtl)
				dockProofSettle(v)
				saveTestFrame(t, v, "dock-proof-pixel-now-playing-"+lang+".png")
				cover := themeGeometryBounds(t, v, screen, l10n.T("Album cover"))
				seek := themeGeometrySlider(t, v, screen, l10n.T("Playback position"))
				t.Logf("pixel standard cover=%+v seek=%+v nominal_column=440 nominal_inner=422", cover, seek)
				if !a.pixelStandardPlayer() || a.pl.Playing() || len(a.art.busy) != 0 {
					t.Fatal("proof must show the normal Pixel app-theme player with cached art and no playback")
				}
			})
		})
	}
}

func newDockProofApp(lang string, rtl bool) *app {
	a := portraitTestApp(rtl)
	a.settings.Language = lang
	a.settings.SidebarWidth = 280
	a.settings.Fog, a.settings.Smoke = false, false
	a.settings.GlassIntensity = 0
	a.settings.LyricsTheme, a.settings.LyricsLanguage = "dark", "off"
	a.nowPlaying = false
	a.route = route{page: pageSettings}
	track := a.pl.Current()
	track.Name = themeGeometryTitle
	track.Artists = []spotify.Artist{{Name: "ليلى · The Night Quartet"}}
	// A diagnostic-only color unlikely to match any palette, to measure real
	// cover pixels without inserting accessibility labels or layout nodes.
	img := image.NewRGBA(image.Rect(0, 0, 96, 96))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{248, 6, 249, 255}), image.Point{}, draw.Src)
	cover := &artwork{bmp: ui.NewBitmap(img), tint: ui.RGB(100, 110, 120)}
	a.art.original.cover = cover
	for size := 1; size <= 640; size++ {
		a.art.art[regularCoverRequest(track.Album.PicURL, size)] = cover
	}
	blockThemeFixtureArtwork(a)
	return a
}

func dockProofTester(a *app, w, h int, rtl bool) *ui.Tester {
	v := ui.NewTesterWith(a.view, w, h, ui.TesterOptions{
		Dark: true, Preferences: ui.Preferences{ReduceMotion: true}, Now: time.Unix(1_700_000_000, 0),
	})
	v.SetScale(1.25)
	caption := ui.TitleBar{Height: 40, Right: 132}
	if rtl {
		v.SetDirection(ui.RightToLeft)
		caption.Left, caption.Right = caption.Right, 0
	}
	v.SetTitleBar(caption)
	return v
}

func dockProofSettle(v *ui.Tester) {
	v.Frame()
	v.Advance(time.Second)
	v.Frame()
}

// Returned rect uses physical PNG pixels, not logical hitbox coordinates.
func dockProofArtwork(img image.Image, crop image.Rectangle) image.Rectangle {
	var found image.Rectangle
	for y := crop.Min.Y; y < crop.Max.Y; y++ {
		for x := crop.Min.X; x < crop.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r>>8 > 243 && g>>8 < 15 && b>>8 > 243 {
				found = found.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return found
}
