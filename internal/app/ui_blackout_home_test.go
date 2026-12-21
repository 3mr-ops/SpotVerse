package app

import (
	"crypto/sha256"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

func TestBlackoutPrintsDistinctAndRotate(t *testing.T) {
	a := newTestApp()
	a.settings.BlackoutArtwork = 3
	at := time.Unix(1_702_000_000, 0)
	v := ui.NewTesterWith(func(c *ui.Context) {
		a.blackoutArtworkAt(c)
	}, 600, 400, ui.TesterOptions{Dark: true, Now: at})
	v.Frame()
	first := a.blackoutArtwork.current
	if first == 3 || a.settings.BlackoutArtwork != first {
		t.Fatal("opening Blackout repeated the previously saved artwork")
	}
	v.Advance(53 * time.Second)
	v.Frame()
	if a.blackoutArtwork.current == first || a.blackoutArtwork.prior != first ||
		a.settings.BlackoutArtwork != a.blackoutArtwork.current {
		t.Fatal("the artwork did not choose another print when its timer elapsed")
	}
	v.SetPreferences(ui.Preferences{ReduceMotion: true})
	paused := a.blackoutArtwork.current
	v.Advance(105 * time.Second)
	v.Frame()
	if a.blackoutArtwork.current != paused {
		t.Fatal("reduced motion did not keep the art still")
	}
	seen := map[[32]byte]bool{}
	for i, render := range blackoutPrints {
		view := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().Background(ui.Hex("#151515")).Draw(func(p *ui.Painter, r ui.Rect) {
				drawBlackoutPrint(p, render(), r, 1)
			})
		}, 640, 410)
		view.Frame()
		key := sha256.Sum256(view.Image().Pix)
		if seen[key] {
			t.Fatalf("print %d repeated another design", i)
		}
		seen[key] = true
		saveTestFrame(t, view, fmt.Sprintf("blackout-print-%d.png", i+1))
	}
}

func TestBlackoutKeepsOneLikedCollection(t *testing.T) {
	mk := func(id, title string) spotify.HomeItem {
		return spotify.HomeItem{List: &spotify.Playlist{ID: id, Name: title}}
	}
	got := blackoutCollections([]spotify.HomeItem{
		mk("spotify:user:fixture:collection", "Liked Songs"),
		mk("spotify:playlist:first", "Archive"),
		mk(spotify.LikedURI, "Liked Songs"),
		mk("spotify:playlist:second", "Archive"),
	})
	if len(got) != 3 || got[1].ID() != spotify.LikedURI {
		t.Fatalf("only the duplicated Liked Songs card should disappear: %+v", got)
	}
}
