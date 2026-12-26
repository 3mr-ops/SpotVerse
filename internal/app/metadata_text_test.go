package app

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

// Metadata text shares the same physical edge; mixed Arabic/Latin titles
// and Latin artist names still have their original independent bidi order.
func TestAlbumMetadataSharesPhysicalEdge(t *testing.T) {
	const title = "ليالي القاهرة (Live 2026) - الجزء 2"
	const artist = "Example Artist"
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			v := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(350).Height(114).Padding(12).Background(ui.Hex("#ffffff")).Gap(7).Children(func() {
					for i, label := range []string{title, artist} {
						ui.Row(c.Key(i)).Height(36).AlignItems(ui.Center).FillWidth().Children(func() {
							metadataText(c, label).FontSize(18).TextColor(ui.Hex("#000000")).SingleLine()
						})
					}
				})
			}, 350, 114)
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			im := v.Image()
			edges := func(y0, y1 int) (int, int) {
				left, right := 350, -1
				for y := y0; y < y1; y++ {
					for x := 0; x < 350; x++ {
						p := im.RGBAAt(x, y)
						if p.A > 127 && p.R < 150 && p.G < 150 && p.B < 150 {
							if x < left {
								left = x
							}
							if x > right {
								right = x
							}
						}
					}
				}
				return left, right
			}
			tl, tr := edges(12, 48)
			al, ar := edges(55, 91)
			if tr <= tl || ar <= al {
				t.Fatalf("missing rendered glyphs: title %d–%d artist %d–%d", tl, tr, al, ar)
			}
			if lang == "ar" {
				if tr < 329 || ar < 329 || max(tr-ar, ar-tr) > 3 {
					t.Fatalf("Arabic metadata right edges differ: title %d artist %d", tr, ar)
				}
			} else if tl > 22 || al > 22 || max(tl-al, al-tl) > 3 {
				t.Fatalf("English metadata left edges differ: title %d artist %d", tl, al)
			}
			if !v.HasText(title) || !v.HasText(artist) {
				t.Fatal("original metadata strings changed")
			}
		})
	}
}
