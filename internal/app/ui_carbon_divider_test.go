package app

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

// A thin horizontal rule has a local vertical contrast peak. Count the
// fraction of a scanline that consists of that one-pixel feature rather
// than a broad panel background or artwork glow.
func folioRuleCoverage(img *image.RGBA, y, x1, x2 int) float64 {
	if y <= 0 || y+1 >= img.Bounds().Dy() || x2 <= x1 {
		return 0
	}
	hits := 0
	for x := x1; x < x2; x++ {
		c := img.RGBAAt(x, y)
		above := img.RGBAAt(x, y-1)
		below := img.RGBAAt(x, y+1)
		if int(c.R) > int(above.R)+12 && int(c.R) > int(below.R)+12 && int(c.G) > int(above.G)+12 && int(c.G) > int(below.G)+12 && int(c.B) > int(above.B)+12 && int(c.B) > int(below.B)+12 {
			hits++
		}
	}
	return float64(hits) / float64(x2-x1)
}

func TestNothingFolioHeaderHasNoCrossColumnRule(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := portraitTestApp(lang == "ar")
			a.settings.AppTheme = carbonThemeID
			a.settings.Language = lang
			a.settings.LyricsVisualizer = "album"
			a.npPane = paneLyrics
			a.settings.Fog = false
			a.settings.Smoke = false
			a.settings.GlassIntensity = 0
			blockThemeFixtureArtwork(a)
			v := ui.NewTesterWith(a.view, 1440, 880, ui.TesterOptions{Dark: true, Preferences: ui.Preferences{ReduceMotion: true}})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			v.Advance(npSettle + 200*time.Millisecond)
			v.Frame()
			art, ok := v.Find(l10n.T("Album cover"))
			title, titleOK := v.AccessByRole(ui.RoleHeading, a.pl.Current().Name)
			reader, readerOK := v.AccessByRole(ui.RoleHeading, l10n.T("Lyrics"))
			if !ok || !titleOK || !readerOK {
				t.Fatalf("actual folio cover/headings absent: %t %t %t", ok, titleOK, readerOK)
			}
			img := v.Image()
			w := img.Bounds().Dx()
			maxFull := 0.0
			fullY := 0
			for y := int(title.Bounds.Y+title.Bounds.H) + 1; y < int(reader.Bounds.Y); y++ {
				if score := folioRuleCoverage(img, y, int(.06*float64(w)), int(.94*float64(w))); score > maxFull {
					maxFull, fullY = score, y
				}
			}
			if maxFull > .8 {
				t.Fatalf("unwanted across-cover header rule at y=%d coverage=%.2f", fullY, maxFull)
			}
			// The separate reader retains its local divider below its tools row;
			// sample inside the lyric column, never within the album sleeve.
			left, right := int(.06*float64(w)), int(art.X)-25
			if lang == "ar" {
				left, right = int(art.X+art.W)+25, int(.94*float64(w))
			}
			maxPanel := 0.0
			panelY := 0
			for y := int(reader.Bounds.Y + reader.Bounds.H); y < int(reader.Bounds.Y+reader.Bounds.H)+42; y++ {
				if score := folioRuleCoverage(img, y, left, right); score > maxPanel {
					maxPanel, panelY = score, y
				}
			}
			t.Logf("header max horizontal rule coverage %.2f (y=%d); local reader %.2f (y=%d)", maxFull, fullY, maxPanel, panelY)
			if maxPanel < .8 {
				t.Fatal("wanted local reader separator disappeared")
			}
			if art.Y < reader.Bounds.Y-16 || art.Y > reader.Bounds.Y+82 {
				t.Fatal("cover spacing no longer aligned to reader")
			}
		})
	}
}
