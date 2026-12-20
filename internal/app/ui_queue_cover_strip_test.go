package app

import (
	"image"
	"image/color"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestQueueCoverStripBoundAndOrder(t *testing.T) {
	tracks := []spotify.Track{{ID: "zero"}, {ID: "second", UID: "one"}, {ID: "second", UID: "two"}, {ID: "third"}, {ID: "fourth"}, {ID: "fifth"}}
	order := []int{2, 0, 4, 1, -1, 3, 5}
	items, n := queueCoverItems(tracks, order, 1)
	if n != 3 || items[0].track.ID != "fourth" || items[1].key.uid != "one" || items[2].track.ID != "third" || items[2].number != 4 {
		t.Fatalf("invalid exact-order upcoming queue: %+v", items)
	}
	if _, n := queueCoverItems(tracks, order, -1); n != 0 {
		t.Fatal("guessed a current position")
	}
	if _, n := queueCoverItems(tracks, order, len(order)-1); n != 0 {
		t.Fatal("included prior songs")
	}
}

func solidQueueFixtureArt() *artwork {
	p := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := range 32 {
		for x := range 32 {
			p.SetRGBA(x, y, color.RGBA{R: 25, G: 180, B: 185, A: 255})
		}
	}
	return &artwork{bmp: ui.NewBitmap(p)}
}

func TestQueueCoverStripUI(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.nowPlaying, a.npPane = true, paneQueue
			art := solidQueueFixtureArt()
			tracks := []spotify.Track{
				{ID: "current", Name: "Now playing fixture"},
				{ID: "first", UID: "first", Name: "First track", Album: spotify.Album{Name: "First release", PicURL: "fixture:cover-one"}, Artists: []spotify.Artist{{Name: "Paper Harbor"}}, Duration: 215000},
				{ID: "second", UID: "second", Name: "Second track", Album: spotify.Album{Name: "Second release", PicURL: "fixture:cover-two"}, Artists: []spotify.Artist{{Name: "Second artist"}}, Duration: 136000},
				{ID: "third", UID: "third", Name: "Third track", Album: spotify.Album{Name: "Third release", PicURL: "fixture:cover-three"}, Artists: []spotify.Artist{{Name: "Night Arcade"}}, Duration: 125000},
				{ID: "fourth", Name: "Fourth track"}, {ID: "never", Name: "Beyond the cover limit"},
			}
			if lang == "ar" {
				tracks[1].Name = "المقطع الأول"
				tracks[1].Album.Name = "الإصدار الأول"
			}
			for _, tr := range tracks {
				if tr.Album.PicURL != "" {
					a.art.art[regularCoverRequest(tr.Album.PicURL, 64)] = art
				}
			}
			a.pl.Cue(tracks)
			before, _ := a.pl.PlayOrder()
			before = append([]int(nil), before...)
			const w, h = 417, 414
			globalSpace := 0
			v := ui.NewTester(func(c *ui.Context) {
				c.Root().Background(ui.Hex("#15131d")).TextColor(white)
				a.pal = paletteFor(c.Theme())
				root := ui.Column(c).Fill()
				if !a.queueCoverHasFocus(c) {
					root.OnShortcut(0, ui.KeySpace, func() { globalSpace++ })
				}
				root.Children(func() { a.queuePane(c) })
			}, w, h)
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			v.Frame()
			if a.queueCovers.open || !v.HasText("Now playing fixture") || v.HasText("First release") {
				t.Fatal("strip replaced default queue editor")
			}
			click(t, v, l10n.T("Cover Strip"))
			// Once in the read-only strip, a missing cache entry never queues a fetch.
			delete(a.art.art, regularCoverRequest(tracks[2].Album.PicURL, 64))
			v.Frame()
			firstLabel := "1. " + tracks[1].Name
			secondLabel := "2. Second track"
			thirdLabel := "3. Third track"
			first, fok := v.Find(firstLabel)
			last, lok := v.Find("4. Fourth track")
			if !fok || !lok || first.X < 0 || last.X+last.W > w || first.Y >= last.Y || v.HasText("Beyond the cover limit") {
				t.Fatalf("strip bounds/order/cap: %+v %+v", first, last)
			}
			if !v.HasText("Paper Harbor") || !v.HasText("Second artist") || !v.HasText("Night Arcade") {
				t.Fatal("missing real track details")
			}
			acc, ok := v.AccessByRole(ui.RoleOption, firstLabel)
			if !ok || !acc.Selected || acc.Description != "Paper Harbor" {
				t.Fatal("first item does not expose selected state")
			}
			b := v.Image().Bounds()
			img := v.Image()
			x, y := int(first.X+62), int(first.Y+first.H*.5)
			if lang == "ar" {
				x = int(first.X + first.W - 62)
			}
			if !image.Pt(x, y).In(b) {
				t.Fatalf("fixture cover was outside frame")
			}
			r, g, bb, _ := img.At(x, y).RGBA()
			if !(g > r+20000 && bb > r+20000) || len(a.art.busy) != 0 {
				t.Fatalf("resident cover not used or missing art fetched: %d %d %d busy=%d", r, g, bb, len(a.art.busy))
			}
			saveTestFrame(t, v, "astra-queue-cover-strip-"+lang+".png")
			click(t, v, secondLabel)
			secondChoice, ok := v.AccessByRole(ui.RoleOption, secondLabel)
			if !ok || !secondChoice.Selected || a.pl.Current().ID != "current" {
				t.Fatal("inspect changed actual player or showed stale metadata")
			}
			v.Key(0, ui.KeyDown)
			v.Frame()
			if !v.Focused(thirdLabel) {
				t.Fatal("keyboard didn't follow the queue in reading order")
			}
			v.Key(0, ui.KeySpace)
			v.Frame()
			thirdChoice, ok := v.AccessByRole(ui.RoleOption, thirdLabel)
			if !ok || !thirdChoice.Selected || thirdChoice.Description != "Night Arcade" || a.pl.Current().ID != "current" || a.pl.Playing() || globalSpace != 0 {
				t.Fatal("keyboard inspection played or failed to select")
			}
			v.Advance(300 * time.Millisecond)
			if v.FramePending() {
				t.Fatal("cover strip schedules idle frames")
			}
			order, at := a.pl.PlayOrder()
			if !reflect.DeepEqual(before, order) || at != 0 || a.pl.CanUndoQueueMove() {
				t.Fatal("strip edited actual queue")
			}
			v.SetSize(305, 325)
			v.Frame()
			first, _ = v.Find(firstLabel)
			last, _ = v.Find("4. Fourth track")
			if first.W < 38 || last.W < 38 || first.X+first.W > 305 || last.X+last.W > 305 {
				t.Fatalf("narrow rows clip: %+v %+v", first, last)
			}
			// An actual queue change is reflected without a timer or action.
			a.pl.Cue([]spotify.Track{tracks[0], tracks[4]})
			v.Frame()
			if !v.HasText("Fourth track") || v.HasText("Night Arcade") {
				t.Fatal("strip didn't follow the new queue")
			}
			a.pl.Cue([]spotify.Track{tracks[0]})
			v.Frame()
			if !v.HasText(l10n.T("No tracks up next")) {
				t.Fatal("empty queue kept stale entries")
			}
			a.pl.Cue(tracks)
			v.Frame()
			// Returning to the real list doesn't reuse the visual strip as a new editor.
			a.art.art[regularCoverRequest(tracks[2].Album.PicURL, 64)] = art
			click(t, v, thirdLabel)
			click(t, v, l10n.T("Show track in queue"))
			if a.queueCovers.open || a.queueAt != 0 || a.pl.Playing() || a.pl.Current().ID != "current" {
				t.Fatal("show in queue opened playback instead of the real List")
			}
			v.SetSize(305, 166)
			v.Frame()
			visible, ok := v.AccessByRole(ui.RoleButton, "Third track")
			if !ok || visible.Bounds.H <= 0 || visible.Bounds.Y >= 166 {
				t.Fatalf("exact requested track was not revealed: %+v", visible)
			}
			v.SetSize(305, 325)
			v.Frame()
			click(t, v, l10n.T("Cover Strip"))
			click(t, v, l10n.T("Show queue list"))
			if a.queueCovers.open || a.queueList.Reorder == nil || !v.HasText("Now playing fixture") {
				t.Fatal("did not return to original queue controls")
			}
		})
	}
}
