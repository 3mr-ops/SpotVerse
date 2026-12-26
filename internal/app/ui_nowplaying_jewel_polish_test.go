package app

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// The shelf reflects nearby playback only, keeps actual cover identity,
// and doesn't invent artwork when previous tracks are unavailable.
func TestJewelCaseActualCoverStack(t *testing.T) {
	q := []spotify.Track{
		{Album: spotify.Album{PicURL: "previous"}},
		{Album: spotify.Album{PicURL: "current"}},
		{Album: spotify.Album{PicURL: "next1"}},
		{Album: spotify.Album{PicURL: "next2"}},
		{Album: spotify.Album{PicURL: "next1"}},
		{Album: spotify.Album{PicURL: ""}},
	}
	if got := jewelStackURLs(q, []int{0, 1, 2, 3, 4, 5}, 1, "current"); got != [4]string{"previous", "", "next1", "next2"} {
		t.Fatalf("incorrect stack cover identity: %v", got)
	}
	if got := jewelStackURLs(q, []int{1}, 0, "current"); got != [4]string{} {
		t.Fatalf("invented blank stack: %v", got)
	}
}

// Real native view: the compact glass reader toggles lyrics independently
// of the physical case, playlist/album toggle and track, and its transport
// remains reachable. Preview artwork is synthetic local fixture data.
func TestJewelCaseGlassPreview(t *testing.T) {
	a, pl := jewelPlaylistFixture(false)
	// More than one album cover is present in the queue, with image bytes
	// already supplied to the actual application's cover cache.
	songs := slices.Clone(pl.Tracks)
	for i := 1; i < len(songs); i++ {
		if i == 2 {
			continue
		} // the repeated entry has the same album cover
		if i == 3 {
			songs[i].Album.ID = "spotify:album:4444444444444444444444"
			songs[i].Album.Name = "Another album"
		}
		url := fmt.Sprintf("%s%04x%s", testArtPrefix, 0xb280+i, testArtID)
		songs[i].Album.PicURL = url
		img := image.NewRGBA(image.Rect(0, 0, 256, 256))
		for y := range 256 {
			for x := range 256 {
				v := uint8((x+y)%192 + 40)
				col := color.RGBA{R: uint8(92 * i), G: v / 2, B: uint8(130 + 27*i), A: 255}
				if (x/27+y/33)%3 == 0 {
					col = color.RGBA{R: v, G: uint8(58 * i), B: 245 - v/2, A: 255}
				}
				img.SetRGBA(x, y, col)
			}
		}
		bmp := &artwork{bmp: ui.NewBitmap(img), tint: ui.RGB(92, 126, 180)}
		for _, size := range []int{64, 96, 128, 160, 320, 640} {
			a.art.art[regularCoverRequest(url, size)] = bmp
		}
	}
	pl.Tracks = songs
	a.pl.Cue(songs)
	a.npPane = paneQueue
	tst := ui.NewTester(a.view, 1440, 840)
	tst.SetTitleBar(ui.TitleBar{Right: 138})
	tst.SetPreferences(ui.Preferences{ReduceMotion: true})
	tst.Move(760, 470)
	tst.Frame()
	tst.Advance(time.Second)
	tst.Frame()
	book := a.jewelBook(a.pl.Current())
	if book.collection != pl || book.active != 0 {
		t.Fatal("preview not in real playlist context")
	}
	if _, ok := tst.Find(l10n.T("Playlist tracks")); !ok {
		t.Fatal("playlist booklet not rendered")
	}
	if p, ok := tst.Find(l10n.T("Play/Pause")); !ok || p.Y+p.H > 841 {
		t.Fatalf("transport unreachable: %+v", p)
	}
	saveTestFrame(t, tst, "jewel-glass-queue.png")
	track := a.pl.Current().ID
	pos := a.pl.Position()
	click(t, tst, l10n.T("Show lyrics"))
	tst.Advance(time.Second)
	tst.Frame()
	if a.npPane != paneLyrics || a.pl.Current().ID != track || a.pl.Position() != pos || !a.jewelCaseActive(1440, 840) {
		t.Fatal("reader changed playback/case instead of only pane")
	}
	saveTestFrame(t, tst, "jewel-glass-lyrics.png")
	click(t, tst, l10n.T("Album"))
	tst.Frame()
	if _, ok := tst.Find(l10n.T("Album tracks")); !ok {
		t.Fatal("album booklet toggle did not rebuild the real album list")
	}
	if a.npPane != paneLyrics || a.pl.Current().ID != track {
		t.Fatal("booklet toggle changed independent reader or playback")
	}
}
