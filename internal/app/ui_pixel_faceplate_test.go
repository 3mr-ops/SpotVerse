package app

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestPixelStandardPlayerFaceplateGeometry(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			for _, frame := range []themeGeometryFrame{
				{"tall-desktop", 1440, 1080},
				{"short-contrast", mainWindowMinWidth, mainWindowMinHeight},
			} {
				t.Run(frame.name, func(t *testing.T) {
					a := pixelFaceplateFixture(rtl)
					wide := frame.name == "tall-desktop"
					prefs := ui.Preferences{ReduceMotion: true, HighContrast: !wide}
					v := ui.NewTesterWith(a.view, frame.w, frame.h, ui.TesterOptions{Dark: true, Preferences: prefs})
					if rtl {
						v.SetDirection(ui.RightToLeft)
						v.SetTitleBar(ui.TitleBar{Height: 40, Left: 132})
					} else {
						v.SetTitleBar(ui.TitleBar{Height: 40, Right: 132})
					}
					v.Frame()
					v.Advance(time.Second)
					v.Frame()
					v.Advance(time.Second)
					v.Frame()
					read := func(role ui.Role, name string) ui.Rect {
						t.Helper()
						n, ok := v.AccessByRole(role, name)
						if !ok || n.Offscreen || n.Bounds.H < 1 || n.Bounds.W < 1 {
							t.Fatalf("no visible %q with role %v: %+v", name, role, n)
						}
						return n.Bounds
					}
					panel := read(ui.RoleGroup, l10n.T("Now Playing"))
					art := themeGeometryBounds(t, v, frame, l10n.T("Album cover"))
					title := themeGeometryBounds(t, v, frame, a.pl.Current().Name)
					seek := read(ui.RoleSlider, l10n.T("Playback position"))
					play := read(ui.RoleButton, l10n.T("Play/Pause"))
					volume := read(ui.RoleSlider, l10n.T("Volume"))
					devices := read(ui.RoleButton, l10n.T("Devices"))
					lyrics, _ := a.pl.Lyrics()
					line := read(ui.RoleButton, lyrics[1].Text)
					stem := fmt.Sprintf("pixel-faceplate-%s-%s", lang, frame.name)
					saveTestFrame(t, v, stem+".png")
					if wide {
						savePixelFaceplateCrop(t, v.Image(), panel, stem+"-column.png")
					}
					t.Logf("faceplate=%+v art=%+v title=%+v seek=%+v play=%+v volume=%+v lyrics=%+v",
						panel, art, title, seek, play, volume, line)
					if panel.Y > 190 || panel.Y+panel.H > float32(frame.h)-14 ||
						(wide && (panel.H > 660 || panel.H < 500 || panel.W < 430)) {
						t.Errorf("faceplate stretched away from its real content: %+v", panel)
					}
					contained := func(b ui.Rect) bool {
						return b.X >= panel.X+7 && b.X+b.W <= panel.X+panel.W-7 &&
							b.Y >= panel.Y+7 && b.Y+b.H <= panel.Y+panel.H-7
					}
					if !contained(art) || !contained(title) || !contained(seek) || !contained(play) ||
						!contained(volume) || !contained(devices) || max(art.W-art.H, art.H-art.W) > .25 || art.H > 361 ||
						title.Y-art.Y-art.H < 8 || title.Y-art.Y-art.H > 38 ||
						title.Y+title.H > seek.Y || seek.Y+seek.H > play.Y || play.Y+play.H > volume.Y ||
						(wide && (art.W < 335 || volume.W < 210)) || (!wide && volume.W < 165) {
						t.Errorf("overlarge, separated or clipped controls in Pixel faceplate")
					}
					if (!rtl && line.X < panel.X+panel.W) || (rtl && line.X+line.W > panel.X) ||
						!a.pixelStandardPlayer() || a.etchedDeckActive(float32(frame.w), float32(frame.h)) ||
						a.portraitShowing || a.pl.Playing() || a.pl.SongPosition() != 5*time.Second || len(a.art.busy) != 0 {
						t.Errorf("unexpected lyrics/player state: line=%+v facingRight=%t standard=%t etched=%t portrait=%t playing=%t at=%v art=%v",
							line, rtl, a.pixelStandardPlayer(), a.etchedDeckActive(float32(frame.w), float32(frame.h)),
							a.portraitShowing, a.pl.Playing(), a.pl.SongPosition(), a.art.busy)
					}
					assertPixelFaceplateArtwork(t, v.Image(), art)
				})
			}
			t.Run("literal-portrait", func(t *testing.T) {
				a := pixelFaceplateFixture(rtl)
				v := ui.NewTesterWith(a.view, 464, 956, ui.TesterOptions{
					Dark: true, Preferences: ui.Preferences{ReduceMotion: true, HighContrast: true},
				})
				if rtl {
					v.SetDirection(ui.RightToLeft)
				}
				v.Frame()
				v.Advance(time.Second)
				v.Frame()
				_, card := v.AccessByRole(ui.RoleGroup, l10n.T("Now Playing"))
				if !a.portraitShowing || card || a.pl.Playing() {
					t.Fatalf("actual 464-wide Vertical Player must stay on its original portrait layout: portrait=%t faceplate=%t playing=%t",
						a.portraitShowing, card, a.pl.Playing())
				}
			})
		})
	}
}

func pixelFaceplateFixture(rtl bool) *app {
	a := portraitTestApp(rtl)
	a.settings.AppTheme, a.settings.IconPack = pixelAppThemeID, pinpointIconPack
	a.settings.LyricsVisualizer = "album"
	a.settings.Fog, a.settings.Smoke = false, false
	a.settings.LyricsTheme, a.settings.LyricsLanguage = "dark", "off"
	a.settings.GlassIntensity = 0
	a.profile.Nickname = "Synthetic listener"
	a.connect = &connectState{client: &spotify.Connect{ID: "fixture"}}
	a.npPane = paneLyrics
	tr := a.pl.Current()
	tr.Name = "One Night · Synthetic cover test"
	if rtl {
		tr.Name = "ليلة على الرصيف القديم · Synthetic"
	}
	tr.Artists = []spotify.Artist{{Name: "Synthetic artist"}}
	a.pl.AttachFixtureOutput(&findTestOutput{position: 5 * time.Second})
	if a.pl.Playing() {
		a.pl.TogglePlay()
	}
	a.volume = .35
	img := image.NewRGBA(image.Rect(0, 0, 240, 160))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{219, 108, 65, 255}), image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(0, 0, 23, 160), image.NewUniform(color.RGBA{48, 233, 92, 255}), image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(217, 0, 240, 160), image.NewUniform(color.RGBA{40, 138, 248, 255}), image.Point{}, draw.Src)
	cover := &artwork{bmp: ui.NewBitmap(img), tint: ui.RGB(155, 94, 72)}
	a.art.original.cover = cover
	for size := 1; size <= 640; size++ {
		a.art.art[regularCoverRequest(tr.Album.PicURL, size)] = cover
	}
	blockThemeFixtureArtwork(a)
	return a
}

func assertPixelFaceplateArtwork(t *testing.T, img image.Image, art ui.Rect) {
	t.Helper()
	sample := func(dx, dy float32) (uint32, uint32, uint32) {
		r, g, b, _ := img.At(int(art.X+art.W*dx), int(art.Y+art.H*dy)).RGBA()
		return r >> 8, g >> 8, b >> 8
	}
	lr, lg, lb := sample(.045, .5)
	rr, rg, rb := sample(.955, .5)
	tr, tg, tb := sample(.5, .08)
	if lr > 85 || lg < 190 || lb > 140 || rr > 85 || rg > 170 || rb < 200 ||
		(tr > 160 && tg > 75 && tb < 110) {
		t.Errorf("original side bands or containment gutter lost: left %d/%d/%d, right %d/%d/%d, top %d/%d/%d", lr, lg, lb, rr, rg, rb, tr, tg, tb)
	}
}

// Match the narrow screenshot of a desktop column without mistaking it for
// the app's separate phone-width view, or touching the user's original image.
func savePixelFaceplateCrop(t *testing.T, img *image.RGBA, panel ui.Rect, name string) {
	t.Helper()
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		return
	}
	crop := image.Rect(int(panel.X)-12, 0, int(panel.X+panel.W)+12, 956).Intersect(img.Bounds())
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img.SubImage(crop)); err != nil {
		t.Fatal(err)
	}
}
