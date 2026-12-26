package app

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

func TestCarouselIncomingDissolveEnvelope(t *testing.T) {
	at := 2 * time.Second
	const n = 8
	last := time.Duration(n-1) * carouselLineInStep(n)
	end := at + carouselLineInTime + last
	if end-at > 450*time.Millisecond || carouselLineIn(at, at, 0, n) != 0 || carouselLineIn(end, at, n-1, n) != 1 {
		t.Fatal("invalid bounded entry")
	}
	sample := at + 200*time.Millisecond
	if early, late := carouselLineIn(sample, at, 0, n), carouselLineIn(sample, at, n-1, n); !(early > late && late > 0 && early < 1) {
		t.Fatalf("entry is not staggered: %v %v", early, late)
	}
	for i := range n {
		var before float32
		for p := at; p <= end; p += time.Millisecond {
			next := carouselLineIn(p, at, i, n)
			if next < before || next-before > .025 {
				t.Fatalf("word %d entry discontinuity %v -> %v", i, before, next)
			}
			before = next
		}
	}
	l := lyrics.Line{At: at, End: 10 * time.Second, Text: "one two three four five six seven eight"}
	if moving, _ := carouselLyricMoving(&l, end-time.Millisecond, 0, n); !moving {
		t.Fatal("last word entrance lost motion")
	}
	if moving, _ := carouselLyricMoving(&l, end, 0, n); moving {
		t.Fatal("settled entrance still requests frames")
	}
}

// Exercise the exact retained main-line paint on real lyric cues, with an
// un-timed word segmentation (no fabricated word timing) and a mixed-script
// line. At 180Hz the 450ms incoming transition remains a paint-only request.
func TestCarouselIncomingDissolveRetainedLTRAndRTL(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.LyricsStyle = "focused"
			a.pl.Cue([]spotify.Track{{ID: "incoming-fixture", Duration: 90000}})
			text := "Quiet clouds drift over open water"
			if lang == "ar" {
				text = "نور هادئ horizon فوق الماء"
			}
			l := lyrics.Line{At: 2 * time.Second, End: 10 * time.Second, Text: text}
			a.pl.SetLyrics([]lyrics.Line{l})
			out := &findTestOutput{position: l.At}
			a.pl.AttachFixtureOutput(out)
			builds := 0
			v := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				c.Root().Background(ui.Hex("#151920"))
				a.carouselCenteredLyrics(c, a.pl.Current(), 480, 320)
			}, 480, 320, ui.TesterOptions{Dark: true, RefreshHz: 180})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			start := builds
			cached := a.carouselLyrics.lines[0]
			if cached == nil || cached.timed || len(cached.words) < 4 {
				t.Fatal("visual-only entry segmentation missing")
			}
			for _, w := range cached.words {
				if w.Start != l.At || w.End != l.End {
					t.Fatal("invented word timing")
				}
			}
			before := append([]byte(nil), v.Image().Pix...)
			changes := 0
			lateChanges := 0
			for i := 1; i <= 82; i++ {
				out.position = l.At + time.Duration(i)*time.Second/180
				v.Advance(time.Second / 180)
				if !bytes.Equal(before, v.Image().Pix) {
					changes++
					if out.position-l.At > 320*time.Millisecond {
						lateChanges++
					}
					copy(before, v.Image().Pix)
				}
			}
			if builds != start || a.carouselLyrics.lines[0] != cached || changes < 20 || lateChanges < 2 {
				t.Fatalf("incoming paint/cadence regression: builds=%d frames=%d late=%d", builds-start, changes, lateChanges)
			}
			if !v.HasText(text) {
				t.Fatal("accessible line lost")
			}
			t.Logf("retained incoming: %d builds, %d changed raster frames (%d after 320ms)", builds-start, changes, lateChanges)
			a.pl.PauseLocalAtSleepDeadline(a.pl.LocalPlaybackEpoch())
			v.Frame()
			start = builds
			v.Advance(time.Second)
			if builds != start || v.FramePending() {
				t.Fatal("paused entry did not sleep")
			}
		})
	}
}
