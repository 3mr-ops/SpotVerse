package app

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

// Expanding the visible songs changes the list, but a collapsed row still starts the full artist queue.
func TestArtistPopularExpansionPreservesQueue(t *testing.T) {
	testLanguage(t, "en")
	a := artistApp()
	a.route = route{page: pageArtist, artist: easonURI}
	pg := a.artists[easonURI]
	pg.TopTracks = nil
	for i := 1; i <= 10; i++ {
		pg.TopTracks = append(pg.TopTracks, spotify.Track{ID: fmt.Sprint(i), Name: fmt.Sprintf("Fixture track %02d", i), Duration: 180000})
	}
	tt := ui.NewTester(a.view, 1200, 1550)
	tt.Frame()
	if !tt.HasText("Fixture track 05") || tt.HasText("Fixture track 06") {
		t.Fatal("collapsed list did not show exactly the first five tracks")
	}
	click(t, tt, "Fixture track 03")
	if q := a.pl.Queue(); len(q) != 10 || a.pl.Current() == nil || a.pl.Current().ID != "3" {
		t.Fatalf("clicked row started the wrong queue: %d tracks; current %v", len(q), a.pl.Current())
	}
	click(t, tt, "Show more")
	if !tt.HasText("Fixture track 10") {
		t.Fatal("expansion did not display the second five tracks")
	}
	click(t, tt, "Show less")
	if tt.HasText("Fixture track 06") {
		t.Fatal("collapse left the second five tracks visible")
	}
}

// The compact expand control stays on the reading-start edge in both directions.
func TestArtistPopularToggleFollowsDirection(t *testing.T) {
	testLanguage(t, "en")
	for _, rtl := range []bool{false, true} {
		a := artistApp()
		a.route = route{page: pageArtist, artist: easonURI}
		pg := a.artists[easonURI]
		pg.TopTracks = append(pg.TopTracks, spotify.Track{ID: "a", Name: "Track A"}, spotify.Track{ID: "b", Name: "Track B"}, spotify.Track{ID: "c", Name: "Track C"}, spotify.Track{ID: "d", Name: "Track D"})
		tt := ui.NewTester(func(c *ui.Context) { a.artistFooter(c, pg) }, 800, 900)
		if rtl {
			tt.SetDirection(ui.RightToLeft)
		}
		tt.Frame()
		b, ok := tt.AccessByRole(ui.RoleButton, "Show more")
		isRight := b.Bounds.X+b.Bounds.W/2 > 400
		if !ok || b.Bounds.W > 150 || isRight != rtl {
			t.Fatalf("bad Show more placement: rtl=%v found=%v bounds=%+v", rtl, ok, b.Bounds)
		}
	}
}
