package app

import (
	"fmt"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

type jewelPerfOutput struct {
	thumbTestOutput
	position time.Duration
}

func (o *jewelPerfOutput) Position() time.Duration { return o.position }
func (o *jewelPerfOutput) Playing() bool           { return true }

func jewelPerfFixture() (*app, *jewelPerfOutput) {
	a, pl := jewelPlaylistFixture(false)
	a.npOpen, a.npChangedAt = true, time.Time{}
	songs := make([]spotify.Track, 500)
	for i := range songs {
		songs[i] = pl.Tracks[i%len(pl.Tracks)]
		songs[i].Name = fmt.Sprintf("Synthetic title %03d", i)
		songs[i].ID = fmt.Sprintf("synthetic-%d", i)
		songs[i].UID = fmt.Sprintf("synthetic-occurrence-%d", i)
		if i%7 != 0 {
			url := fmt.Sprintf("%s%04x%032x", testArtPrefix, 0xb280, i%7)
			songs[i].Album.PicURL = url
			if i < 7 {
				img := image.NewRGBA(image.Rect(0, 0, 320, 320))
				for y := range 320 {
					for x := range 320 {
						img.SetRGBA(x, y, color.RGBA{R: uint8(x + i*29), G: uint8(y + i*19), B: uint8(x + y + i*17), A: 255})
					}
				}
				art := &artwork{bmp: ui.NewBitmap(img), tint: ui.RGB(92, 126, 180)}
				for _, size := range []int{64, 96, 128, 160, 192, 256, 320, 400, 480, 600, 640} {
					a.art.art[regularCoverRequest(url, size)] = art
				}
			}
		}
	}
	pl.Tracks = songs
	a.pl.Cue(songs)
	out := &jewelPerfOutput{position: 5 * time.Second}
	return a, out
}
func BenchmarkJewelCaseWarmFrames(b *testing.B) {
	for _, case_ := range []struct {
		name            string
		pane            int
		playing, reduce bool
	}{
		{"playing-queue", paneQueue, true, false},
		{"playing-lyrics", paneLyrics, true, false},
		{"paused-queue", paneQueue, false, false},
		{"reduced-queue", paneQueue, true, true},
	} {
		b.Run(case_.name, func(b *testing.B) {
			a, out := jewelPerfFixture()
			a.npPane = case_.pane
			if case_.playing {
				a.pl.AttachFixtureOutput(out)
			}
			v := ui.NewTesterWith(a.view, 1920, 1080, ui.TesterOptions{RefreshHz: 90, Preferences: ui.Preferences{ReduceMotion: case_.reduce}})
			v.Move(960, 10)
			v.Advance(500 * time.Millisecond)
			v.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if case_.playing {
					out.position += time.Second / 90
				}
				v.Advance(time.Second / 90)
				v.Frame()
			}
		})
	}
}

func TestJewelCaseRetainedPreview(t *testing.T) {
	a, out := jewelPerfFixture()
	a.npPane = paneQueue
	a.pl.Seek(out.position)
	// Real timed fixture lyrics, not a reconstruction of music. A paused
	// frame partway through a word exposes the sung glow without a sound.
	a.pl.SetLyrics([]lyrics.Line{
		{At: 0, End: 4 * time.Second, Text: "A small quiet room", Timed: true, Words: []lyrics.Word{{Text: "A small quiet room", Start: 0, End: 4 * time.Second}}},
		{At: 4 * time.Second, End: 9 * time.Second, Text: "Light moves across the room", Timed: true, Words: []lyrics.Word{{Text: "Light ", Start: 4 * time.Second, End: 4500 * time.Millisecond}, {Text: "moves ", Start: 4500 * time.Millisecond, End: 5500 * time.Millisecond}, {Text: "across the room", Start: 5500 * time.Millisecond, End: 9 * time.Second}}},
		{At: 9 * time.Second, End: 12 * time.Second, Text: "The colors change when we turn", Timed: true},
	})
	v := ui.NewTesterWith(a.view, 1920, 1080, ui.TesterOptions{RefreshHz: 90, Preferences: ui.Preferences{ReduceMotion: true}})
	v.Move(960, 10)
	v.Frame()
	if _, ok := v.Find(l10n.T("Playlist tracks")); !ok {
		t.Fatal("playlist booklet missing")
	}
	if _, ok := v.Find(l10n.T("Back")); ok {
		t.Fatal("redundant lower-case capsule remained")
	}
	if _, ok := v.Find(l10n.T("Play/Pause")); !ok {
		t.Fatal("transport missing")
	}
	saveTestFrame(t, v, "jewel-v3-queue.png")
	track, pos := a.pl.Current().ID, a.pl.Position()
	click(t, v, l10n.T("Show lyrics"))
	v.Frame()
	if a.npPane != paneLyrics || a.pl.Current().ID != track || a.pl.Position() != pos {
		t.Fatal("lyrics toggle changed playback")
	}
	if _, ok := v.Find("Light moves across the room"); !ok {
		t.Fatal("timed lyric row missing")
	}
	v.SetPreferences(ui.Preferences{})
	v.Advance(time.Second)
	v.Frame()
	saveTestFrame(t, v, "jewel-v3-lyrics.png")
	// Switching retained surfaces should never mutate playlist or queue.
	click(t, v, l10n.T("Album"))
	v.Frame()
	if a.npPane != paneLyrics || a.pl.Current().ID != track {
		t.Fatal("album switch changed lyrics/track")
	}
	click(t, v, l10n.T("Playlist"))
	v.Frame()
	if _, ok := v.Find(l10n.T("Playlist tracks")); !ok {
		t.Fatal("playlist switch lost tracks")
	}
}

func TestJewelCaseDurationCacheInvalidation(t *testing.T) {
	a, _ := jewelPlaylistFixture(false)
	q := a.pl.Queue()
	order, at := a.pl.PlayOrder()
	var state jewelDurationCache
	d, valid := state.get(q, order, at, a.pl.QueueOrderVersion())
	if !valid || d != q[1].Length() {
		t.Fatal("incorrect initial duration")
	}
	// Actual queue insertion changes pointer, length or version.
	a.pl.AddToQueue(spotify.Track{ID: "synthetic-append", Duration: 30000})
	q = a.pl.Queue()
	order, at = a.pl.PlayOrder()
	d, valid = state.get(q, order, at, a.pl.QueueOrderVersion())
	if !valid || d != q[1].Length()+30*time.Second {
		t.Fatal("queue duration stale after append")
	}
}

func paintJewelArtworkStackLegacy(p *ui.Painter, r ui.Rect, d jewelTones, side float32, stack [4]*ui.Bitmap, rasters *[4]coverFaceRaster) {
	cy := r.Y + r.H*.46
	n := side * .73
	for i, art := range stack {
		if art == nil {
			continue
		} // no decorative blank or invented records
		angle := []float32{-21, -12, 23, 34}[i]
		x, y := r.X+side*.035+float32(i)*side*.105, cy-side*.78-float32(i)*side*.035
		if i >= 2 {
			x = r.X + r.W - n - side*.02 - float32(i-2)*side*.14
			y = cy + side*.13 + float32(i-2)*side*.045
		}
		b := ui.Rect{X: x, Y: y, W: n, H: n}
		// All clips and bevels bake once into a bounded static texture.
		// The tilted stacks do not re-mask images at the disc's refresh.
		bmp := rasters[i].bitmap(p, ui.Rect{W: n, H: n}, art, d.plate, func(cp *ui.Painter, box ui.Rect) {
			paintJewelStackFace(cp, box, art, d)
		})
		p.Transform(ui.Rotation(angle), b.X+n*.5, b.Y+n*.5, func() {
			p.Shadow(b, 5, 4, 8, 10, -3, ui.Hex("#00070d").Alpha(.67))
			p.ImageRegion(bmp, ui.Rect{}, b, ui.ImageOptions{})
		})
	}
}

func BenchmarkJewelCaseNeighborDamage(b *testing.B) {
	a, _ := jewelPerfFixture()
	art := bitmap(a.art.original.cover)
	stack := [4]*ui.Bitmap{art, art, art, art}
	tones := jewelCaseColors(ui.RGB(92, 126, 180), ui.Preferences{})
	for _, legacy := range []bool{true, false} {
		name := "retained"
		if legacy {
			name = "legacy"
		}
		b.Run(name, func(b *testing.B) {
			var before [4]coverFaceRaster
			var after [4]jewelDecorRaster
			phase := float32(0)
			v := ui.NewTesterWith(func(c *ui.Context) {
				ui.Box(c).Fill().Background(tones.bed).Clip().Draw(func(p *ui.Painter, r ui.Rect) {
					if legacy {
						paintJewelArtworkStackLegacy(p, r, tones, 500, stack, &before)
					} else {
						paintJewelArtworkStack(p, r, tones, 500, jewelStack{bitmaps: stack}, &after)
					}
					// Actual stage damage across case/disc overlap, with distinct
					// poses as playback advances; stand-in foreground is the same
					// static album bitmap in both strategies.
					p.Transform(ui.Rotation(phase), r.W*.73, r.H*.48, func() {
						p.ImageRegion(art, ui.Rect{}, ui.Rect{X: r.W*.73 - 225, Y: r.H*.48 - 225, W: 450, H: 450}, ui.ImageOptions{})
					})
				})
			}, 1110, 880, ui.TesterOptions{RefreshHz: 90})
			v.Advance(100 * time.Millisecond)
			v.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				phase += .5
				v.Frame()
			}
		})
	}
}
