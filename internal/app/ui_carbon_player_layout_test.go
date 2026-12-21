package app

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

func TestNothingFolioUsesCompactArtColumnAndReadableLyrics(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := portraitTestApp(lang == "ar")
			a.settings.AppTheme = carbonThemeID
			a.settings.Language = lang
			a.settings.LyricsVisualizer = "album"
			a.npPane = paneLyrics
			v := ui.NewTesterWith(a.view, 1920, 1000, ui.TesterOptions{Dark: true, Preferences: ui.Preferences{ReduceMotion: true}})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			for _, dims := range [][2]int{{1920, 1000}, {880, 610}} {
				v.SetSize(dims[0], dims[1])
				v.Frame()
				v.Advance(750 * time.Millisecond)
				v.Frame()
				art, ok := v.Find(l10n.T("Album cover"))
				lyrics, present := v.AccessByRole(ui.RoleHeading, l10n.T("Lyrics"))
				if !ok || !present || art.W < 130 || art.Y < lyrics.Bounds.Y-16 || art.Y > lyrics.Bounds.Y+82 ||
					(art.X > float32(dims[0])/2) != (lang == "en") {
					t.Fatalf("cover should occupy a compact group at inline-end near the lyrics heading %v: art=%+v lyrics=%+v", dims, art, lyrics.Bounds)
				}
				for _, label := range []string{"Full-screen lyrics", "Playback position", "Volume"} {
					if bounds, found := v.Find(l10n.T(label)); !found || bounds.Y < 0 || bounds.Y+bounds.H > float32(dims[1])+1 {
						t.Fatalf("missing or clipped %q at %v: %+v", label, dims, bounds)
					}
				}
				if dims[0] == 1920 {
					saveTestFrame(t, v, "nothing-lyrics-folio-"+lang+".png")
				}
			}
		})
	}
}

func TestNothingFolioColorCrossesTheColumnWithoutAHardEdge(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		a := portraitTestApp(rtl)
		a.pal = a.themePalette(carbonThemeID, true)
		bed := a.pal.identity.nowPlaying
		art := a.art.original.cover
		art.tint = ui.Hex("#FF5076")
		art.pal = nil
		v := ui.NewTesterWith(func(c *ui.Context) {
			c.Root().Background(bed)
			a.carbonFolioColor(c, art, 400, 372)
		}, 1100, 650, ui.TesterOptions{Dark: true})
		if rtl {
			v.SetDirection(ui.RightToLeft)
		}
		v.Frame()
		at := func(x, y int) color.RGBA {
			if rtl {
				x = 1099 - x
			}
			return v.Image().RGBAAt(x, y)
		}
		base, seam, highlight := at(420, 191), at(700, 191), at(876, 191)
		if seam.R <= base.R+1 || highlight.R <= seam.R+12 {
			t.Fatalf("no visible bleed beyond the old column in RTL=%t: %v / %v / %v", rtl, base, seam, highlight)
		}
		img := v.Image()
		for x := 690; x < 710; x++ {
			if d := int(at(x, 191).R) - int(at(x+1, 191).R); d < -3 || d > 3 {
				t.Fatalf("hard edge at %d: %v / %v", x, at(x, 191), at(x+1, 191))
			}
		}
		if img.Bounds().Empty() {
			t.Fatal("missing paint")
		}
		v.SetPreferences(ui.Preferences{ReduceTransparency: true})
		v.Frame()
		if got := at(876, 191); got != base {
			t.Fatalf("Reduce Transparency retained the tint: %v", got)
		}
	}
}
