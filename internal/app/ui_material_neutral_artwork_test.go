package app

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

func TestMaterialLyricsNeutralArtworkBlur(t *testing.T) {
	solid := image.NewRGBA(image.Rect(0, 0, 112, 112))
	for y := 0; y < 112; y++ {
		for x := 0; x < 112; x++ {
			solid.SetRGBA(x, y, color.RGBA{128, 76, 164, 255})
		}
	}
	blur := blurImageSaturation(solid, 1)
	got := blur.RGBAAt(24, 24)
	if absInt(int(got.R)-128) > 1 || absInt(int(got.G)-76) > 1 || absInt(int(got.B)-164) > 1 {
		t.Fatalf("neutral blur changed a uniform cover color: %v", got)
	}
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			a, _ := materialExpandedFixture(rtl)
			a.nowPlaying = true
			a.npPane = paneLyrics
			a.art.original.cover.matrixSource = solid
			a.art.original.cover.neutralBackdrop = nil
			v := materialExpandedTester(a, 1280, 800, rtl, true)
			if a.art.original.cover.neutralBackdrop == nil {
				t.Fatal("neutral art was not cached")
			}
			cache := a.art.original.cover.neutralBackdrop
			saveTestFrame(t, v, "material-neutral-"+lang+".png")
			before := v.Image().RGBAAt(640, 45)
			v.Advance(100 * time.Millisecond)
			v.Frame()
			if a.art.original.cover.neutralBackdrop != cache {
				t.Fatal("recomputed cached lyrics backdrop")
			}
			v.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true})
			v.Frame()
			after := v.Image().RGBAAt(640, 45)
			if before == after {
				t.Fatal("reduced transparency failed to suppress neutral artwork backdrop")
			}
			if _, ok := v.AccessByRole(ui.RoleButton, l10n.T("Play/Pause")); !ok {
				t.Fatal("backdrop obscured playback controls")
			}
		})
	}
}
func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
