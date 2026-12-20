package app

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// The wall reuses existing collections, dedupes them and caps rendered assets.
func TestCoverWallBoundsAndDeduplication(t *testing.T) {
	a := newTestApp()
	a.settings.HideHomeShortcuts = true
	a.homeSections = testSections(4)
	for _, s := range a.homeSections {
		for _, it := range s.Items {
			it.List.CoverURL = "synthetic://wall"
		}
	}
	a.homeSections[1].Items[0] = a.homeSections[0].Items[0]
	a.settings.HiddenHomeShelves = []string{a.homeSections[0].URI}
	got := a.coverWallItems()
	if len(got) != coverWallLimit {
		t.Fatalf("got %d covers", len(got))
	}
	seen := map[string]bool{}
	for _, it := range got {
		if seen[it.ID()] || it.ID() == a.homeSections[0].Items[1].ID() {
			t.Fatalf("duplicated or hidden cover %q", it.ID())
		}
		seen[it.ID()] = true
	}
}

// Opting into the wall never loads a facet or plays music; covers open the right page.
func TestCoverWallNavigation(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings.HideHomeShortcuts = true
			a.homeSections = testSections(2)
			for s, section := range a.homeSections {
				for i, it := range section.Items {
					name := fmt.Sprintf("Sample record %d", s*6+i+1)
					if lang == "ar" {
						name = fmt.Sprintf("\u0623\u0644\u0628\u0648\u0645 \u062a\u062c\u0631\u064a\u0628\u064a %d", s*6+i+1)
					}
					it.List.Name = name
					it.List.Artists = []spotify.Artist{{Name: fmt.Sprintf("Real artist %d", s*6+i+1)}}
					url := fmt.Sprintf("synthetic://coverwall/%d-%d", s, i)
					it.List.CoverURL = url
					img := image.NewRGBA(image.Rect(0, 0, 180, 180))
					draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{R: uint8(90 + i*22), G: uint8(95 + s*93), B: uint8(170 - i*16), A: 255}), image.Point{}, draw.Src)
					draw.Draw(img, image.Rect(30, 30, 120, 120), image.NewUniform(color.RGBA{R: 235, G: uint8(180 - i*16), B: 210, A: 255}), image.Point{}, draw.Src)
					art := &artwork{bmp: ui.NewBitmap(img)}
					for _, tier := range [...]int{48, 64, 96, 128, 192, 240, 256, 320, 400, 480, 600, 640} {
						a.art.art[regularCoverRequest(url, tier)] = art
					}
				}
			}
			const width, height = 1000, 715
			tt := ui.NewTester(func(c *ui.Context) {
				a.pal = paletteFor(c.Theme())
				a.homePage(c)
			}, width, height)
			if lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: lang == "ar"})
			tt.Frame()
			if err := tt.Click(l10n.T("Cover Wall")); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if a.homeFacet != coverWallFacet || a.loading["home:"+coverWallFacet] || a.next != nil || a.pl.Playing() {
				t.Fatal("opening the wall routed, played, or requested another Home facet")
			}
			first := a.homeSections[0].Items[0]
			left, existLeft := tt.Find(itemName(&first))
			second := a.homeSections[0].Items[1]
			right, existRight := tt.Find(itemName(&second))
			if !existLeft || !existRight || left.Y >= right.Y || left.W <= right.W {
				t.Fatalf("editorial spread or following row missing: first=%+v second=%+v", left, right)
			}

			third := a.homeSections[0].Items[2]
			thirdBounds, thirdFound := tt.Find(itemName(&third))
			if !thirdFound || (right.X < thirdBounds.X) != (lang == "en") {
				t.Fatal("cover browsing order was not mirrored")
			}
			if !tt.HasText("Real artist 1") || !tt.HasText("Real artist 2") {
				t.Fatal("missing collection artist credits")
			}
			tt.Move(right.X+right.W/2, right.Y+right.H/2)
			tt.Frame()
			afterHover, _ := tt.Find(itemName(&second))
			if afterHover != right {
				t.Fatal("hover reflowed the cover")
			}
			saveTestFrame(t, tt, "cover-wall-"+lang+".png")
			if lang == "ar" {
				for i := 0; i < 10 && !tt.Focused(itemName(&first)); i++ {
					tt.Key(0, ui.KeyTab)
				}
				if !tt.Focused(itemName(&first)) {
					t.Fatal("keyboard focus did not reach the hero cover")
				}
				tt.Key(0, ui.KeyEnter)
			} else if err := tt.Click(itemName(&first)); err != nil {
				t.Fatal(err)
			}
			if a.next == nil || a.next.playlist != first.ID() || a.pl.Playing() {
				t.Fatal("wall cover didn't open the right page, or started playback")
			}
			a.next = nil
			if err := tt.Click(l10n.T("Next covers")); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if a.coverWallPage != 1 || a.pl.Playing() || tt.HasText(itemName(&second)) {
				t.Fatal("paging didn't advance the visible-only shelf")
			}
			fifth := a.homeSections[0].Items[5]
			if !tt.HasText(itemName(&fifth)) {
				t.Fatal("later real covers not reachable")
			}
			if err := tt.Click(l10n.T("Previous covers")); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if a.coverWallPage != 0 || !tt.HasText(itemName(&second)) {
				t.Fatal("did not return to first batch")
			}
			if err := tt.Click(l10n.T("All")); err != nil {
				t.Fatal(err)
			}
			if a.homeFacet != "" {
				t.Fatal("could not return to the ordinary Home")
			}
		})
	}
}
