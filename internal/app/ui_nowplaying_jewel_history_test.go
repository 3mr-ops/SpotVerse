package app

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
	"vinyl/internal/player"
	"vinyl/internal/spotify"
)

func jewelHistoryFixture() (*app, []spotify.Track) {
	a := newTestApp()
	q := []spotify.Track{
		{ID: "previous-older", UID: "entry-older"},
		{ID: "previous-near", UID: "entry-near"},
		{ID: "current", UID: "entry-current"},
		{ID: "next-near", UID: "entry-next-near"},
		{ID: "next-far", UID: "entry-next-far"},
	}
	for i := range q {
		q[i].Name = "Synthetic track " + fmt.Sprint(i)
		q[i].Duration = 180000
		q[i].Album.PicURL = fmt.Sprintf("%s%04x%032x", testArtPrefix, 0xb280, i+30)
	}
	asConnect := func(tr spotify.Track) spotify.ConnectTrack {
		return spotify.ConnectTrack{URI: tr.URI(), UID: tr.UID, Metadata: map[string]string{"image_url": tr.Album.PicURL}}
	}
	a.pl.Cue(q[2:]) // provider projection always begins with current
	a.connect = &connectState{
		client: &spotify.Connect{ID: "local"},
		ref:    &spotify.ConnectRef{Index: 0},
	}
	a.connect.cluster.Active = "local"
	a.connect.cluster.Player.Track = asConnect(q[2])
	a.connect.cluster.Player.Prev = []spotify.ConnectTrack{
		asConnect(q[0]),
		{URI: "spotify:delimiter"},
		asConnect(q[1]),
		{URI: "spotify:track:hidden", Metadata: map[string]string{"hidden": "true", "image_url": "not-visible"}},
	}
	a.connect.cluster.Player.Next = []spotify.ConnectTrack{asConnect(q[3]), asConnect(q[4])}
	return a, q
}

func TestJewelCaseProviderPreviousActualOccurrences(t *testing.T) {
	a, q := jewelHistoryFixture()
	want := [4]string{q[1].Album.PicURL, q[0].Album.PicURL, q[3].Album.PicURL, q[4].Album.PicURL}
	if got := a.jewelStackCoverURLs(a.pl.Current()); got != want {
		t.Fatalf("provider queue lost actual previous covers: %v want %v", got, want)
	}
	order, at := a.pl.PlayOrder()
	if at != 0 || len(order) != 3 || a.pl.Queue()[0].ID != q[2].ID {
		t.Fatal("presentation must not add history to provider queue or alter cursor")
	}
	// A duplicate occurrence of the same actual song is not a fabricated slot.
	a.connect.cluster.Player.Prev[0] = a.connect.cluster.Player.Prev[2]
	got := a.jewelStackCoverURLs(a.pl.Current())
	if got[0] != q[1].Album.PicURL || got[1] != q[1].Album.PicURL {
		t.Fatal("real repeated occurrence disappeared")
	}
	a.connect.cluster.Player.Prev[2].Metadata = nil // cached catalog for this exact URI
	a.connect.known = map[string]spotify.Track{q[1].URI(): q[1]}
	if got := a.jewelStackCoverURLs(a.pl.Current()); got[0] != q[1].Album.PicURL {
		t.Fatal("known prior artwork was not retained")
	}
	a.connect.known = nil
	if got := a.jewelStackCoverURLs(a.pl.Current()); got[0] != "" || got[1] != q[1].Album.PicURL {
		t.Fatal("missing artwork must leave the exact slot blank, not shift other songs")
	}
	blank := [4]string{"", "", q[3].Album.PicURL, q[4].Album.PicURL}
	a.connect.cluster.Player.Track.UID = "other-occurrence"
	if got := a.jewelStackCoverURLs(a.pl.Current()); got != blank {
		t.Fatal("stale occurrence incorrectly used historical metadata")
	}
	a.connect.cluster.Player.Track.UID = q[2].UID
	a.connect.cluster.Player.Track.URI = "spotify:track:stale"
	if got := a.jewelStackCoverURLs(a.pl.Current()); got != blank {
		t.Fatal("stale current track incorrectly used historical metadata")
	}
	// A provider may expose an explicitly relinked catalog URI for
	// the same current entry; that observed occurrence still owns history.
	a.connect.cluster.Player.Track.URI = "spotify:track:requested-edition"
	a.pl.Current().LinkedFrom = "requested-edition"
	if got := a.jewelStackCoverURLs(a.pl.Current()); got[1] != q[1].Album.PicURL {
		t.Fatal("explicitly relinked current entry lost its actual history")
	}
	a.pl.Current().LinkedFrom = ""
	a.connect.cluster.Player.Track.URI = q[2].URI()
	a.connect.cluster.Active = "another-device"
	if got := a.jewelStackCoverURLs(a.pl.Current()); got != blank {
		t.Fatal("local playback borrowed remote device's previous songs")
	}
	a.connect.cluster.Active = "local"
	a.connect.ref = nil
	if got := a.jewelStackCoverURLs(a.pl.Current()); got != blank {
		t.Fatal("locally controlled playback borrowed provider history")
	}
	a.connect.ref = &spotify.ConnectRef{}
	a.connect.lost = true
	if got := a.jewelStackCoverURLs(a.pl.Current()); got != blank {
		t.Fatal("lost provider ownership incorrectly used old history")
	}
	a.connect.lost = false
	a.connect.cluster.Player.Prev = nil
	if got := a.jewelStackCoverURLs(a.pl.Current()); got != blank {
		t.Fatal("first song with no history invented previous discs")
	}
}

func TestJewelCaseRemoteProviderPrevious(t *testing.T) {
	a, q := jewelHistoryFixture()
	a.connect.ref = nil
	a.connect.cluster.Active = "phone"
	// Mirror metadata without starting actual audio or asking a provider.
	t.Cleanup(player.SetLyricsFetcherForTest(func(spotify.Track) []lyrics.Line { return nil }))
	initial := q[2]
	initial.Album.PicURL = "" // cue must not fetch artwork
	a.pl.MirrorConnect(initial, 0, false)
	a.pl.ConnectQueue(q[2:])
	want := [4]string{q[1].Album.PicURL, q[0].Album.PicURL, q[3].Album.PicURL, q[4].Album.PicURL}
	if got := a.jewelStackCoverURLs(a.pl.Current()); got != want {
		t.Fatalf("remote provider previous omitted: %v", got)
	}
	a.connect.cluster.Active = "local"
	if got := a.jewelStackCoverURLs(a.pl.Current()); got[0] != "" || got[1] != "" {
		t.Fatal("remote mirror used a local replacement snapshot")
	}
}

// A rendered complete jewel case also needs visible history above the lid;
// the isolated stack test below alone would miss occlusion by the booklet.
func TestJewelCaseProviderPreviousCompleteView(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a, q := jewelHistoryFixture()
			a.settings = defaultSettings()
			a.npPane = paneQueue
			var currentArt *artwork
			for i, tr := range q {
				bmp := image.NewRGBA(image.Rect(0, 0, 640, 640))
				for y := range 640 {
					for x := range 640 {
						bmp.SetRGBA(x, y, color.RGBA{R: uint8(80 + i*31), G: uint8(40 + y/4), B: uint8(120 + x/5), A: 255})
					}
				}
				art := &artwork{bmp: ui.NewBitmap(bmp), tint: ui.Hex("#2f5675")}
				for _, size := range []int{48, 64, 96, 128, 160, 192, 240, 256, 320, 400, 480, 600, 640} {
					a.art.art[regularCoverRequest(tr.Album.PicURL, size)] = art
				}
				if i == 2 {
					currentArt = art
				}
			}
			v := ui.NewTesterWith(func(c *ui.Context) {
				a.pal = paletteFor(c.Theme())
				c.Root().Background(ui.Hex("#07111f"))
				a.jewelCaseContent(c, a.pl.Current(), currentArt, ui.Hex("#376491"), 1440, 840)
			}, 1440, 840, ui.TesterOptions{Dark: true, RefreshHz: 90, Preferences: ui.Preferences{ReduceMotion: true}})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Advance(200 * time.Millisecond)
			v.Frame()
			rect, ok := v.Find(l10n.T("CD case"))
			if !ok {
				t.Fatal("actual CD case missing")
			}
			with := v.Image()
			withPixels := append([]byte(nil), with.Pix...)
			a.connect.cluster.Player.Prev = nil
			v.Frame()
			v.Advance(200 * time.Millisecond)
			v.Frame()
			without := v.Image()
			after, ok := v.Find(l10n.T("CD case"))
			if !ok || after != rect {
				t.Fatal("showing previous discs changed main case geometry")
			}
			// Previous cases are physical top left of the stage in both UI
			// directions. Require exposed pixels above—not behind—the lid.
			diff := 0
			for y := 0; y < int(rect.Y); y++ {
				for x := max(0, int(rect.X)-100); x < min(without.Bounds().Max.X, int(rect.X+rect.W*.55)); x++ {
					pos := without.PixOffset(x, y)
					if !bytes.Equal(withPixels[pos:pos+4], without.Pix[pos:pos+4]) {
						diff++
					}
				}
			}
			if diff < 100 {
				t.Fatalf("history is clipped/occluded above the complete lid: %d pixels", diff)
			}
		})
	}
}

func TestJewelCaseProviderPreviousRender(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprint(rtl), func(t *testing.T) {
			a, q := jewelHistoryFixture()
			// Cache synthetic geometric art; no account or external images.
			for i, tr := range q {
				bmp := image.NewRGBA(image.Rect(0, 0, 640, 640))
				for y := range 640 {
					for x := range 640 {
						bmp.SetRGBA(x, y, color.RGBA{R: uint8(x + i*41), G: uint8(y + i*61), B: uint8(x + y + i*17), A: 255})
					}
				}
				art := &artwork{bmp: ui.NewBitmap(bmp)}
				// side 320 -> a bounded rendition, one exact cached bitmap.
				a.art.art[regularCoverRequest(tr.Album.PicURL, artPixels(320*.73, 1))] = art
			}
			d := jewelCaseColors(ui.Hex("#376491"), ui.Preferences{})
			var rasters [4]jewelDecorRaster
			v := ui.NewTesterWith(func(c *ui.Context) {
				stack := a.jewelStackCovers(c, a.pl.Current(), 320)
				ui.Box(c).Fill().Background(d.bed).Clip().Draw(func(p *ui.Painter, r ui.Rect) {
					paintJewelArtworkStack(p, r, d, 320, stack, &rasters)
				})
			}, 760, 600, ui.TesterOptions{RefreshHz: 90})
			if rtl {
				v.SetDirection(ui.RightToLeft)
			}
			v.Advance(100 * time.Millisecond)
			v.Frame()
			for i, p := range rasters {
				if p.canvas == nil {
					t.Fatalf("actual stack slot %d missing", i)
				}
			}
			withPrevious := v.Image()
			withPixels := append([]byte(nil), withPrevious.Pix...)
			a.connect.cluster.Player.Prev = nil
			v.Frame()
			v.Advance(100 * time.Millisecond)
			v.Frame()
			withoutPrevious := v.Image()
			diff := 0
			for y := 0; y < 240; y++ {
				for x := 0; x < 350; x++ {
					if !bytes.Equal(withPixels[withPrevious.PixOffset(x, y):withPrevious.PixOffset(x, y)+4], withoutPrevious.Pix[withoutPrevious.PixOffset(x, y):withoutPrevious.PixOffset(x, y)+4]) {
						diff++
					}
				}
			}
			if diff < 100 || rasters[0].canvas != nil || rasters[1].canvas != nil || rasters[2].canvas == nil || rasters[3].canvas == nil {
				t.Fatalf("previous cases not visible top-left or upcoming disappeared on history change; changed %d px", diff)
			}
			if v.FramePending() {
				t.Fatal("history-only presentation kept scheduling paint at rest")
			}
		})
	}
}
