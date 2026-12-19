package app

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestPaperHomeARealSpread(t *testing.T) {
	for _, tc := range []struct {
		lang  string
		width int
	}{{"en", 1350}, {"ar", 720}} {
		t.Run(tc.lang, func(t *testing.T) {
			testLanguage(t, tc.lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.AppTheme = "studio-paper"
			a.settings.Language = tc.lang
			a.route = route{page: pageHome}
			name := "Late Night Pressing"
			if tc.lang == "ar" {
				name = "\u0639\u0644\u0649 \u0647\u062f\u0648\u0621 Side A"
			}
			const cover = "https://example.invalid/synthetic-paper-jacket"
			pl := spotify.Playlist{ID: "spotify:album:studio-paper", Name: name, CoverURL: cover}
			pl.Creator.Nickname = "Aster Trio"
			a.playlists[pl.ID] = &pl
			a.homeSections = testSections(2)
			a.homeSections[0].Title = "From the shelves"
			a.homeSections[0].Items[0].List = &pl
			img := image.NewRGBA(image.Rect(0, 0, 180, 180))
			for y := 0; y < 180; y++ {
				for x := 0; x < 180; x++ {
					col := color.RGBA{31, 38, 33, 255}
					if y > 55 && y < 115 && x > 12 && x < 168 && (x+y)/16%2 == 0 {
						col = color.RGBA{203, 158, 92, 255}
					}
					img.SetRGBA(x, y, col)
				}
			}
			for _, px := range []int{56, 64, 160, 300, 640} {
				a.art.art[regularCoverRequest(cover, px)] = &artwork{bmp: ui.NewBitmap(img), used: time.Now()}
			}
			for len(a.art.sem) < cap(a.art.sem) {
				a.art.sem <- struct{}{} // Fixture must never make a real art request.
			}
			v := ui.NewTester(a.view, tc.width, 1150)
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			if tc.lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			v.Advance(time.Second)
			v.Frame()
			hero, ok := v.Find(l10n.T("Record room"))
			shelf, shelfOK := v.Find("From the shelves")
			if !ok || !shelfOK || shelf.Y <= hero.Y || !v.HasText(l10n.T("Cover Wall")) || !v.HasText(name) {
				t.Fatal("masthead, collection, navigation or shelf missing")
			}
			if len(a.art.busy) != 0 || a.pl.Current() != nil {
				t.Fatalf("display initiated a cover request (%v) or playback (%v)", a.art.busy, a.pl.Current())
			}
			saveTestFrame(t, v, "paper-home-spread-"+tc.lang+".png")
			h := ui.NewTester(func(c *ui.Context) { a.paperHome(c) }, tc.width, 780)
			if tc.lang == "ar" {
				h.SetDirection(ui.RightToLeft)
			}
			h.Frame()
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyEnter)
			h.Frame()
			if a.next == nil || a.next.playlist != pl.ID || a.pl.Current() != nil {
				t.Fatal("keyboard did not open the featured collection without playback")
			}
			a.next = nil
			a.settings.AppTheme = ""
			v.Frame()
			if v.HasText(l10n.T("Record room")) {
				t.Fatal("default identity inherited Paper composition")
			}
		})
	}
}
