package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

// The actual Home Recently Played row must put an Arabic track title next
// to the same cover edge as its Latin artist, not drift toward the album.
func TestHomeRecentTrackTitleAndArtistShareCoverEdge(t *testing.T) {
	for _, test := range []struct{ lang, title string }{{"en", "لوجي"}, {"en", "English control"}, {"ar", "لوجي"}} {
		t.Run(test.lang+"-"+test.title, func(t *testing.T) {
			testLanguage(t, test.lang)
			a := newTestApp()
			a.pal.text = ui.Hex("#111111")
			a.pal.muted = ui.Hex("#154bd3")
			a.played = []spotify.Track{{
				ID: "fixture", Name: test.title,
				Artists: []spotify.Artist{{ID: "fixture-artist", Name: "Karim Osama"}},
				Album:   spotify.Album{Name: "Separate album column"},
			}}
			view := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(720).Height(140).Background(ui.Hex("#ffffff")).TextColor(a.pal.text).Children(func() { a.homeRecentTracks(c) })
			}, 720, 140)
			if test.lang == "ar" {
				view.SetDirection(ui.RightToLeft)
			}
			view.Frame()
			button, ok := view.AccessByRole(ui.RoleButton, test.title)
			if !ok {
				t.Fatal("missing row button")
			}
			r := button.Bounds
			from, to := int(r.X)+38, int(r.X+r.W)
			if test.lang == "ar" {
				from, to = int(r.X), int(r.X+r.W)-38
			}
			im := view.Image()
			tLeft, tRight, aLeft, aRight := to, from, to, from
			for y := int(r.Y); y < int(r.Y+r.H); y++ {
				for x := from; x < to; x++ {
					p := im.RGBAAt(x, y)
					if p.R < 100 && p.G < 100 && p.B < 100 {
						tLeft, tRight = min(tLeft, x), max(tRight, x)
					}
					if p.B > 145 && int(p.B) > int(p.R)+45 && p.G < 140 {
						aLeft, aRight = min(aLeft, x), max(aRight, x)
					}
				}
			}
			if tLeft >= tRight || aLeft >= aRight {
				t.Fatalf("missing title/artist glyphs: title=%d–%d artist=%d–%d", tLeft, tRight, aLeft, aRight)
			}
			if test.lang == "ar" {
				if tRight < to-5 || aRight < to-5 || max(tRight-aRight, aRight-tRight) > 3 {
					t.Fatalf("RTL title drifted from artist/cover edge: title=%d artist=%d expected right=%d", tRight, aRight, to)
				}
			} else if tLeft > from+5 || aLeft > from+5 || max(tLeft-aLeft, aLeft-tLeft) > 3 {
				t.Fatalf("LTR title drifted from artist/cover edge: title=%d artist=%d expected left=%d", tLeft, aLeft, from)
			}
			if !view.HasText("Separate album column") {
				t.Fatal("album column disappeared")
			}
		})
	}
}
