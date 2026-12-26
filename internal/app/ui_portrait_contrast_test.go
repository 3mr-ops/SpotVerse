package app

import (
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

func contrastPortraitCover(kind string) *artwork {
	im := image.NewRGBA(image.Rect(0, 0, 320, 320))
	for y := range 320 {
		for x := range 320 {
			col := color.RGBA{246, 247, 252, 255}
			if kind == "dark" || kind == "mixed" && (y < 105 || y > 235) {
				col = color.RGBA{14, 21, 33, 255}
			}
			im.SetRGBA(x, y, col)
		}
	}
	pal := paletteOf(im)
	return &artwork{bmp: ui.NewBitmap(im), tint: pal.c1, pal: &pal}
}

func portraitTestLuma(r, g, b float64) float64 {
	linear := func(x float64) float64 {
		if x <= .04045 {
			return x / 12.92
		}
		return math.Pow((x+.055)/1.055, 2.4)
	}
	return .2126*linear(r) + .7152*linear(g) + .0722*linear(b)
}

func TestVerticalPlayerTransportContrastOnDifferentCovers(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		for _, kind := range []string{"bright", "dark", "mixed"} {
			t.Run(lang+"/"+kind, func(t *testing.T) {
				testLanguage(t, lang)
				a := portraitTestApp(lang == "ar")
				a.settings.GlassIntensity = 0
				a.settings.LyricsVisualizer = artworkGlowMode
				art := contrastPortraitCover(kind)
				title := "Night"
				if lang == "ar" {
					title = "ليل"
				}
				a.pl.Current().Name = title
				const width, height = 392, 650
				view := ui.NewTesterWith(func(c *ui.Context) {
					c.Root().Background(ui.Hex("#090c12")).TextColor(white)
					a.pal = paletteFor(c.Theme())
					a.nowPlayingPortrait(c, a.pl.Current(), art, art.tint, width, height)
				}, width, height, ui.TesterOptions{
					Dark: true, Preferences: ui.Preferences{ReduceMotion: true},
					Now: time.Unix(700, 0),
				})
				if lang == "ar" {
					view.SetDirection(ui.RightToLeft)
				}
				view.Move(width/2, 80)
				view.Frame()
				view.Advance(time.Second)
				box, ok := view.Find(title)
				if !ok || box.W < 50 || box.Y < 65 {
					t.Fatalf("the existing Vertical Player transport title isn't in the artwork: %+v", box)
				}
				// The short title aligns to the logical start. Its middle
				// area is bare and at the same height as the letters.
				x, y := int(box.X+box.W*.55), int(box.Y+box.H*.53)
				r, g, b, _ := view.Image().At(x, y).RGBA()
				luma := portraitTestLuma(float64(r)/65535, float64(g)/65535, float64(b)/65535)
				ratio := 1.05 / (luma + .05)
				t.Logf("%s hover title background at %d,%d RGB %d/%d/%d, white contrast %.2f:1", kind, x, y, r>>8, g>>8, b>>8, ratio)
				if ratio < 4.5 {
					t.Errorf("white title is not readable over its cover: %.2f:1", ratio)
				}
				for _, label := range []string{l10n.T("Playback position"), l10n.T("Volume"), l10n.T("Previous"), l10n.T("Next")} {
					r, ok := view.Find(label)
					if !ok || r.X < 0 || r.X+r.W > width+1 || r.Y < 0 || r.Y+r.H > height+1 {
						t.Fatalf("%q escaped Vertical Player: %+v", label, r)
					}
				}
				view.Move(width/2, height-60)
				view.Advance(time.Second)
				if kind == "bright" {
					r, g, b, _ := view.Image().At(x, y).RGBA()
					if portraitTestLuma(float64(r)/65535, float64(g)/65535, float64(b)/65535) < .75 {
						t.Error("hover shading stayed over the artwork after the controls hid")
					}
				}
				if view.FramePending() {
					t.Fatal("paused Vertical Player did not settle with the pointer away")
				}
			})
		}
	}
}
