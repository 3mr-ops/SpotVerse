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
	"vinyl/internal/lyrics"
	"vinyl/internal/player"
	"vinyl/internal/spotify"
)

func jewelStackTestPrint(col color.RGBA) *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, 320, 320))
	for y := range 320 {
		for x := range 320 {
			img.SetRGBA(x, y, col)
		}
	}
	return ui.NewBitmap(img)
}
func jewelStackPixelDistance(before []byte, after *image.RGBA, area image.Rectangle) int64 {
	var delta int64
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			j := after.PixOffset(x, y)
			for k := range 3 {
				d := int64(before[j+k]) - int64(after.Pix[j+k])
				if d < 0 {
					d = -d
				}
				delta += d
			}
		}
	}
	return delta
}

// A cold entry, replacement and exit fade the entire retained case.
// An interruption cannot snap the partially blended texture to opacity 1
// or allocate a new raster on every paint; idle slots stop ticking.
func TestJewelStackMotionRetainedEnterReplaceExit(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprint(rtl), func(t *testing.T) {
			prints := []*ui.Bitmap{jewelStackTestPrint(color.RGBA{230, 50, 40, 255}), jewelStackTestPrint(color.RGBA{25, 170, 235, 255}), jewelStackTestPrint(color.RGBA{60, 220, 102, 255})}
			d := jewelCaseColors(ui.Hex("#376491"), ui.Preferences{})
			var stack jewelStack
			var state jewelStackMotion
			builds := 0
			v := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				ui.Box(c).Fill().Background(d.bed).Clip().Draw(func(p *ui.Painter, r ui.Rect) {
					paintJewelArtworkStackMotion(p, r, d, 320, stack, &state, !p.Preferences().ReduceMotion)
				})
			}, 760, 600, ui.TesterOptions{RefreshHz: 90})
			if rtl {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			area := v.Image().Bounds()
			empty := append([]byte(nil), v.Image().Pix...)
			stack = jewelStack{present: [4]bool{true}, bitmaps: [4]*ui.Bitmap{prints[0]}}
			v.Frame()
			if got := jewelStackPixelDistance(empty, v.Image(), area); got != 0 {
				t.Fatalf("new case flashed on first frame: %d", got)
			}
			first := state.slots[0].shown.canvas
			startBuilds := builds
			v.Advance(jewelStackDissolve / 2)
			middle := jewelStackPixelDistance(empty, v.Image(), area)
			if middle == 0 || state.slots[0].shown.canvas != first || builds != startBuilds {
				t.Fatal("enter did not animate retained texture paint-only")
			}
			v.Advance(jewelStackDissolve/2 + 40*time.Millisecond)
			final := jewelStackPixelDistance(empty, v.Image(), area)
			if middle >= final || final == 0 || !state.slots[0].changedAt.IsZero() {
				t.Fatal("entry didn't ease to full case")
			}
			old := append([]byte(nil), v.Image().Pix...)
			stack.bitmaps[0] = prints[1]
			v.Frame()
			s := &state.slots[0]
			if jewelStackPixelDistance(old, v.Image(), area) != 0 || s.outgoing.canvas != first || s.shown.canvas == first || s.shown.canvas == nil {
				t.Fatal("replacement mutated/rendered over the outgoing case at time zero")
			}
			incoming, newStart := s.shown.canvas, s.changedAt
			v.Advance(100 * time.Millisecond)
			blended := append([]byte(nil), v.Image().Pix...)
			stack.bitmaps[0] = prints[2]
			v.Frame()
			if jewelStackPixelDistance(blended, v.Image(), area) != 0 || s.shown.canvas != incoming || s.outgoing.canvas != first || s.changedAt != newStart {
				t.Fatal("rapid replacement jumped or recreated texture midblend")
			}
			v.Advance(2*jewelStackDissolve + 60*time.Millisecond)
			if s.shown.key.arts[0] != prints[2] || s.outgoing.canvas != nil || !s.changedAt.IsZero() || v.FramePending() {
				t.Fatal("latest replacement didn't settle/release outgoing")
			}
			settled := append([]byte(nil), v.Image().Pix...)
			stack = jewelStack{}
			v.Frame()
			if jewelStackPixelDistance(settled, v.Image(), area) != 0 || s.outgoing.canvas == nil {
				t.Fatal("departing case vanished on first frame")
			}
			v.Advance(jewelStackDissolve / 2)
			partial := jewelStackPixelDistance(empty, v.Image(), area)
			if partial == 0 || partial >= jewelStackPixelDistance(empty, &image.RGBA{Pix: settled, Stride: v.Image().Stride, Rect: area}, area) {
				t.Fatal("exit was not a partial fade")
			}
			v.Advance(jewelStackDissolve/2 + 50*time.Millisecond)
			if s.outgoing.canvas != nil || s.shown.canvas != nil || v.FramePending() || jewelStackPixelDistance(empty, v.Image(), area) != 0 {
				t.Fatal("exit retained ghost or active timer")
			}
			stack = jewelStack{present: [4]bool{true}, bitmaps: [4]*ui.Bitmap{prints[0]}}
			v.Frame()
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			v.Frame()
			if s.shown.canvas == nil || s.outgoing.canvas != nil || !s.changedAt.IsZero() || v.FramePending() {
				t.Fatal("reduced motion didn't settle")
			}
		})
	}
}

// The real CD transport uses the animated stack, not merely a standalone
// painter. Different synthetic covers make changes above the lid visible;
// repeated actual clicks must leave the queue and case geometry intact.
func TestJewelCaseTransportRearDissolves(t *testing.T) {
	t.Cleanup(player.SetLyricsFetcherForTest(func(spotify.Track) []lyrics.Line { return nil }))
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a, q := jewelFixture(lang == "ar")
			q = slices.Clone(q[:8])
			a.settings.LyricsVisualizer = jewelCaseMode
			a.settings.LyricsTheme = "dark"
			a.npPane, a.nowPlaying, a.npOpen = paneQueue, true, true
			a.art.sem = make(chan struct{})
			cols := [8]color.RGBA{{210, 40, 30, 255}, {35, 80, 235, 255}, {230, 185, 20, 255}, {40, 175, 65, 255}, {170, 30, 180, 255}, {20, 175, 170, 255}, {225, 95, 20, 255}, {150, 150, 180, 255}}
			order := make([]int, len(q))
			for i := range q {
				order[i] = i
				q[i].UID = fmt.Sprintf("decor-entry-%d", i)
				q[i].Album.PicURL = fmt.Sprintf("fixture:decor-art-%d", i)
				art := &artwork{bmp: jewelStackTestPrint(cols[i]), tint: ui.Hex("#6377ac")}
				for _, size := range []int{48, 64, 96, 128, 160, 192, 240, 256, 320, 400, 480, 600, 640} {
					a.art.art[regularCoverRequest(q[i].Album.PicURL, size)] = art
				}
			}
			id := jewelTestPlaylistID
			a.playlists[id] = &spotify.Playlist{ID: id, Name: "Decor fixture playlist", Tracks: q}
			a.playingFrom = id
			at := 2
			cue := func() { a.pl.Restore(player.Session{Queue: q, Order: order, At: at}) }
			cue()
			a.pl.Control = func(kind string, _ any) bool {
				if kind == "skip_next" {
					at++
					cue()
				}
				return true
			}
			v := ui.NewTesterWith(a.view, 1440, 840, ui.TesterOptions{RefreshHz: 90, Dark: true})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			v.Advance(time.Second)
			v.Frame()
			box, ok := v.Find(l10n.T("CD case"))
			if !ok {
				t.Fatal("CD Case not rendered")
			}
			before := v.Image()
			area := image.Rect(int(box.X)-80, int(box.Y)-120, int(box.X+box.W)+70, int(box.Y)-3).Intersect(before.Bounds())
			original := append([]byte(nil), before.Pix...)
			click(t, v, l10n.T("Next"))
			v.Frame()
			if at != 3 {
				t.Fatal("transport Next did not advance")
			}
			first := jewelStackPixelDistance(original, v.Image(), area)
			v.Advance(100 * time.Millisecond)
			v.Frame()
			intermediate := jewelStackPixelDistance(original, v.Image(), area)
			if intermediate <= first {
				t.Fatal("actual stack did not change progressively after Next")
			}
			saveTestFrame(t, v, "jewel-rear-mid-"+lang+".png")
			beforeSecond := append([]byte(nil), v.Image().Pix...)
			click(t, v, l10n.T("Next"))
			v.Frame()
			jump := jewelStackPixelDistance(beforeSecond, v.Image(), area)
			if at != 4 {
				t.Fatal("rapid Next lost playback request")
			}
			v.Advance(2*jewelStackDissolve + 150*time.Millisecond)
			v.Frame()
			final := jewelStackPixelDistance(original, v.Image(), area)
			if final < 10000 || first > final/8 || jump > final/8 || intermediate >= final {
				t.Fatalf("stack popped or skipped blend: start=%d middle=%d interruption=%d final=%d", first, intermediate, jump, final)
			}
			if b, _ := v.Find(l10n.T("CD case")); b != box {
				t.Fatal("case geometry jumped")
			}
			if got, current := a.pl.PlayOrder(); current != 4 || !slices.Equal(got, order) || len(a.pl.Queue()) != len(q) || a.pl.Current().UID != q[4].UID {
				t.Fatal("decorative motion modified the queue")
			}
			saveTestFrame(t, v, "jewel-rear-settled-"+lang+".png")
		})
	}
}
