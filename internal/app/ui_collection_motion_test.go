package app

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestCollectionFlightCurve(t *testing.T) {
	last := float32(0)
	for i := 0; i <= 1000; i++ {
		v := collectionFlightEase(float32(i) / 1000)
		if v < last || v < 0 || v > 1 {
			t.Fatalf("motion curve overshot or reversed at %d: %g after %g", i, v, last)
		}
		last = v
	}
	if collectionFlightEase(0) != 0 || last != 1 ||
		collectionFlightEase(.001) > .0001 || 1-collectionFlightEase(.999) > .0001 {
		t.Fatal("position and velocity should settle at both ends")
	}
}

var flightInk = color.RGBA{R: 242, G: 19, B: 191, A: 255}

func collectionFlightFixture(t *testing.T, rtl, reduced, cold bool) (*app, *ui.Tester, *spotify.Playlist) {
	t.Helper()
	lang := "en"
	if rtl {
		lang = "ar"
	}
	testLanguage(t, lang)
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.Language, a.settings.GlassIntensity, a.settings.HideHomeShortcuts = lang, 0, true
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	a.profile = &spotify.Profile{UserID: "test-collection-flight"}
	fakePlaylistFolderPaths(t)
	collection := &spotify.Playlist{ID: "spotify:album:collection-flight", Name: "Artwork transition album", CoverURL: "synthetic:collection-flight", Tracks: []spotify.Track{{ID: "flight-track", Name: "A fixture track", Duration: 200000}}}
	a.homeSections = testSections(1)
	a.homeSections[0].Items[2] = spotify.HomeItem{List: collection}
	im := image.NewRGBA(image.Rect(0, 0, 192, 192))
	draw.Draw(im, im.Bounds(), image.NewUniform(flightInk), image.Point{}, draw.Src)
	art := &artwork{bmp: ui.NewBitmap(im), tint: ui.RGB(flightInk.R, flightInk.G, flightInk.B)}
	for _, px := range []int{32, 48, 64, 80, 96, 120, 128, 160, 192, 200, 240, 256, 320, 400, 480, 600, 640} {
		a.art.art[regularCoverRequest(collection.Cover(), px)] = art
	}
	blockThemeFixtureArtwork(a)
	if cold {
		// Hold an existing request in flight without making a network request.
		a.loadingPl[collection.ID] = true
	} else {
		a.playlists[collection.ID] = collection
	}
	v := ui.NewTesterWith(a.view, 1440, 820, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: reduced},
		Now:         time.Unix(1_700_000_000, 0),
	})
	if rtl {
		v.SetDirection(ui.RightToLeft)
	}
	v.Frame()
	v.Advance(600 * time.Millisecond)
	v.Frame()
	return a, v, collection
}

// Find the exact opaque synthetic artwork pixels, not the surrounding
// palette, card, heading or selection state.
func collectionFlightInkBounds(v *ui.Tester) image.Rectangle {
	img := v.Image()
	var result image.Rectangle
	for y := 0; y < img.Bounds().Dy(); y += 2 {
		for x := 0; x < img.Bounds().Dx(); x += 2 {
			p := img.RGBAAt(x, y)
			if p.R == flightInk.R && p.G == flightInk.G && p.B == flightInk.B {
				result = result.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return result
}

func collectionClickArt(t *testing.T, v *ui.Tester) image.Rectangle {
	t.Helper()
	from := collectionFlightInkBounds(v)
	if from.Dx() < 60 || from.Dy() < 60 {
		t.Fatalf("source art isn't ready: %v", from)
	}
	v.ClickAt(float32(from.Min.X+from.Dx()/2), float32(from.Min.Y+from.Dy()/2))
	v.Frame()
	return from
}

// Exercise the real Home card and playlist route, including the actual
// renderer's move (the same native match used in the desktop app).
func TestCollectionFlightHomeToAlbum(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprint(rtl), func(t *testing.T) {
			a, v, pl := collectionFlightFixture(t, rtl, false, false)
			from := collectionClickArt(t, v)
			target := route{page: pagePlaylist, playlist: pl.ID}
			if a.route != target || a.collectionMotion == nil || a.collectionMotion.started.IsZero() {
				t.Fatalf("click didn't start album flight: %+v / %+v", a.route, a.collectionMotion)
			}
			v.Frame() // first destination build, before the flight has advanced
			first := collectionFlightInkBounds(v)
			saveTestFrame(t, v, fmt.Sprintf("collection-first-%v.png", rtl))
			v.Advance(190 * time.Millisecond)
			v.Frame()
			mid := collectionFlightInkBounds(v)
			saveTestFrame(t, v, fmt.Sprintf("collection-mid-%v.png", rtl))
			v.Advance(400 * time.Millisecond)
			v.Frame()
			end := collectionFlightInkBounds(v)
			saveTestFrame(t, v, fmt.Sprintf("collection-end-%v.png", rtl))
			cover, ok := v.Find(l10n.T("Enlarge cover art"))
			t.Logf("source=%v first=%v mid=%v end=%v cover=%+v", from, first, mid, end, cover)
			if !ok || end.Dx() < 180 || end.Dy() < 180 || mid.Empty() || first.Empty() {
				t.Fatal("artwork disappeared or did not settle in the actual header")
			}
			if first.Min.X < from.Min.X-6 || first.Min.X > from.Min.X+6 ||
				first.Min.Y < from.Min.Y-6 || first.Min.Y > from.Min.Y+6 {
				t.Fatal("first destination frame did not originate from clicked tile")
			}
			left, right := min(from.Min.X, end.Min.X), max(from.Min.X, end.Min.X)
			if mid.Min.X <= left || mid.Min.X >= right {
				t.Fatal("mid-flight painting did not interpolate between visible origins")
			}
			if !collectionMotionInside(ui.Rect{X: float32(mid.Min.X), Y: float32(mid.Min.Y), W: float32(mid.Dx()), H: float32(mid.Dy())}, a.collectionViewport) {
				t.Fatal("shared artwork escaped the main content area")
			}
			if a.pl.Current() != nil {
				t.Fatal("navigation changed playback")
			}
			a.back()
			v.Frame()
			if a.route.page != pageHome || a.collectionMotion != nil {
				t.Fatal("return navigation kept a stale match")
			}
		})
	}
}

func TestCollectionFlightReducedMotionAndColdFallback(t *testing.T) {
	t.Run("reduced motion", func(t *testing.T) {
		a, v, _ := collectionFlightFixture(t, false, true, false)
		collectionClickArt(t, v)
		if a.route.page != pagePlaylist || a.collectionMotion != nil {
			t.Fatal("reduced motion must open immediately without a shared match")
		}
	})
	t.Run("bounded cold response", func(t *testing.T) {
		a, v, pl := collectionFlightFixture(t, false, false, true)
		collectionClickArt(t, v)
		if a.route.page != pageHome || a.collectionMotion == nil {
			t.Fatal("first click didn't reserve the selected source")
		}
		v.Advance(collectionFlightLoadWait + time.Millisecond)
		v.Frame()
		if a.route.playlist != pl.ID || a.collectionMotion != nil {
			t.Fatal("slow metadata was allowed to block navigation")
		}
	})
	t.Run("metadata arrives", func(t *testing.T) {
		a, v, pl := collectionFlightFixture(t, false, false, true)
		collectionClickArt(t, v)
		a.playlists[pl.ID] = pl
		delete(a.loadingPl, pl.ID)
		v.Advance(80 * time.Millisecond)
		v.Frame()
		if a.route.playlist != pl.ID || a.collectionMotion == nil || a.collectionMotion.started.IsZero() {
			t.Fatal("prompt asynchronous metadata did not use the exact source match")
		}
	})
	t.Run("back cancels pending", func(t *testing.T) {
		a, v, _ := collectionFlightFixture(t, false, false, true)
		collectionClickArt(t, v)
		a.back()
		v.Advance(collectionFlightLoadWait + time.Millisecond)
		v.Frame()
		if a.route.page != pageHome || a.collectionMotion != nil {
			t.Fatal("cancelled click navigated later")
		}
	})
}
