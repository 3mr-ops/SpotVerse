package app

import (
	"fmt"
	"image"
	"image/color"
	"maps"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/spotify"
)

func homeArtworkFixture() []*artwork {
	var out []*artwork
	for i, ink := range []color.RGBA{{220, 62, 44, 255}, {40, 138, 225, 255}, {226, 225, 200, 255}} {
		im := image.NewRGBA(image.Rect(0, 0, 52, 52))
		for y := range 52 {
			for x := range 52 {
				col := ink
				if y > 35 && x > i*4 {
					col = color.RGBA{ink.R / 3, ink.G / 3, ink.B / 3, 255}
				}
				im.SetRGBA(x, y, col)
			}
		}
		out = append(out, &artwork{bmp: ui.NewBitmap(im)})
	}
	return out
}

func TestHomeArtPrioritizesViewportOnADenseFeed(t *testing.T) {
	for _, tc := range []struct {
		lang string
		w, h int
	}{
		{"en", 720, 585},
		{"en", 1320, 700},
		{"ar", 880, 585},
		{"ar", 1320, 700},
	} {
		t.Run(fmt.Sprintf("%s/%dx%d", tc.lang, tc.w, tc.h), func(t *testing.T) {
			testLanguage(t, tc.lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.GlassIntensity, a.settings.HideHomeShortcuts = 0, true
			a.folders.account, a.folders.loaded = a.profile.UserID, true
			const sections, cards = 12, 14
			covers := homeArtworkFixture()
			for si := range sections {
				s := spotify.HomeSection{URI: fmt.Sprintf("fixture-sh:%d", si), Title: fmt.Sprintf("Shelf %02d", si), Total: cards}
				for ci := range cards {
					url := fmt.Sprintf("test-art://shelf%02d/card%02d", si, ci) // unsupported URL scheme; never reaches a server
					p := &spotify.Playlist{ID: fmt.Sprintf("spotify:playlist:s%d-c%d", si, ci), Name: fmt.Sprintf("Collection %02d–%02d", si, ci), CoverURL: url}
					if tc.lang == "ar" {
						p.Name = fmt.Sprintf("مجموعة %02d–%02d", si, ci)
					}
					s.Items = append(s.Items, spotify.HomeItem{List: p})
					if si < 3 || si >= sections-3 && si < sections-1 {
						for _, px := range [...]int{48, 64, 96, 128, 160, 192, 240, 256, 320, 400, 480, 600, 640} {
							a.art.art[regularCoverRequest(url, px)] = covers[(si+ci)%len(covers)]
						}
					}
				}
				a.homeSections = append(a.homeSections, s)
			}
			v := ui.NewTesterWith(func(c *ui.Context) {
				a.pal = paletteFor(c.Theme())
				ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
					ui.Box(c).Width(a.sidebarSize()).Shrink(0)
					ui.Column(c).Grow(1).MinWidth(0).Children(func() { a.homePage(c) })
				})
			}, tc.w, tc.h, ui.TesterOptions{Dark: true, Preferences: ui.Preferences{ReduceMotion: true}})
			if tc.lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			v.Frame()
			initial := maps.Clone(a.art.busy)
			t.Logf("%dx%d, %d loaded cards; cold art requests before scrolling: %d", tc.w, tc.h, sections*cards, len(initial))
			if len(initial) != 0 {
				t.Errorf("below-the-fold cold thumbnails competed with the visible shelves: %v", initial)
			}
			resetRequests := func() {
				// newTestApp's Post discards load completions. Acknowledge only
				// the fixture's queued synthetic work between observed views.
				for key := range a.art.busy {
					delete(a.art.busy, key)
					<-a.art.sem
				}
			}
			resetRequests()
			if a.pageScroll.MaxY < 2*float32(tc.h) {
				t.Fatalf("fixture was not a scrollable large Home: %v", a.pageScroll.MaxY)
			}
			v.Scroll(float32(tc.w)/2, 200, 0, a.pageScroll.MaxY+20)
			v.Frame()
			v.Frame()
			if a.pageScroll.Y < a.pageScroll.MaxY-1 {
				t.Fatalf("vertical wheel did not reach the bottom: %v/%v", a.pageScroll.Y, a.pageScroll.MaxY)
			}
			last := a.homeSections[sections-1].Items[0].List
			late := ""
			for k := range a.art.busy {
				if strings.HasPrefix(k, last.CoverURL+"#") {
					late = k
				}
			}
			t.Logf("late visible shelf started %d total cold requests", len(a.art.busy))
			if late == "" {
				t.Fatal("lower shelf did not request the now visible artwork")
			}
			a.art.art[late] = covers[1]
			v.Frame()
			card, ok := v.AccessByRole(ui.RoleButton, last.Name)
			if !ok || card.Bounds.Y < 0 || card.Bounds.Y+60 > float32(tc.h) {
				t.Fatalf("scroll target missing from visible Home: %+v", card.Bounds)
			}
			r, g, b, _ := v.Image().At(int(card.Bounds.X+card.Bounds.W*.5), int(card.Bounds.Y+card.Bounds.W*.37)).RGBA()
			if b < 40000 || r > 24000 || g < 25000 {
				t.Fatalf("unexpected cover pixels %d/%d/%d after cached artwork arrived", r, g, b)
			}
			if err := v.Click(last.Name); err != nil || a.next == nil || a.next.playlist != last.ID || a.pl.Current() != nil {
				t.Fatalf("late cover didn't open exact playlist without playing: %v / %+v", err, a.next)
			}
			a.next = nil
			resetRequests()
			a.chooseFacet(coverWallFacet)
			v.Frame()
			v.Frame()
			if a.homeFacet != "" || a.pageScroll.Y > 1 || a.loading["home:"+coverWallFacet] ||
				!v.HasText(a.homeSections[0].Items[0].List.Name) {
				t.Fatal("a stale Cover Wall choice did not return to the top of ordinary Home")
			}
		})
	}
}
