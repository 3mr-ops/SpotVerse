package app

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

func TestVisibleSungLyricsFollowRefresh(t *testing.T) {
	for _, tc := range []struct {
		hz               int
		focused, reduced bool
	}{
		{90, true, false}, {120, false, false}, {180, true, false}, {180, true, true},
	} {
		t.Run(fmt.Sprintf("%dHz-focused=%t-reduced=%t", tc.hz, tc.focused, tc.reduced), func(t *testing.T) {
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.LyricsStyle = "classic"
			if tc.focused {
				a.settings.LyricsStyle = "focused"
			}
			a.pl.Cue([]spotify.Track{{ID: "cadence-fixture", Duration: 90000}})
			a.pl.SetLyrics([]lyrics.Line{{Text: "sing", At: 0, Words: []lyrics.Word{{Text: "sing", Start: 2 * time.Second, End: 5 * time.Second}, {Text: "again", Start: 20 * time.Second, End: 22 * time.Second}}}, {Text: "end", At: 30 * time.Second}})
			out := &findTestOutput{position: 3 * time.Second}
			a.pl.AttachFixtureOutput(out)
			frames := 0
			view := ui.NewTesterWith(func(c *ui.Context) {
				frames++
				c.Root().Background(ui.Hex("#14161a"))
				a.lyricsPane(c, a.pl.Current(), 300)
			}, 500, 300, ui.TesterOptions{Dark: true, RefreshHz: float32(tc.hz), Preferences: ui.Preferences{ReduceMotion: tc.reduced}})
			view.Advance(time.Second)
			before := frames
			prev := bytes.Clone(view.Image().Pix)
			for i := 1; i <= tc.hz; i++ {
				out.position = 3*time.Second + time.Duration(i)*time.Second/time.Duration(tc.hz)
				view.Advance(time.Second / time.Duration(tc.hz))
			}
			if bytes.Equal(prev, view.Image().Pix) {
				t.Fatalf("advancing song did not change lyric pixels: playback=%v / builds=%d", a.pl.SongPosition(), frames-before)
			}
			got := frames - before
			if tc.reduced {
				if got < 20 || got > 26 {
					t.Fatalf("reduced motion built %d frames in a second; want ~25", got)
				}
			} else {
				want := tc.hz
				if tc.hz == 180 {
					want = 90
				}
				if got < want-1 || got > want+1 {
					t.Fatalf("built %d active frames in a second; want ~%d", got, want)
				}
			}
			out.position = 14 * time.Second // silent gap between the two words
			if tc.reduced {
				out.position = 31 * time.Second
			} // legacy reduced cadence stops at the completed line
			view.Frame()
			view.Advance(time.Second)
			before = frames
			view.Advance(time.Second)
			if frames != before {
				t.Fatalf("idle gap still rebuilt %d frames", frames-before)
			}
			if !a.pl.PauseLocalAtSleepDeadline(a.pl.LocalPlaybackEpoch()) {
				t.Fatal("could not pause synthetic playback")
			}
			out.position = 3 * time.Second
			view.Frame()
			view.Advance(time.Second)
			before = frames
			view.Advance(time.Second)
			if frames != before {
				t.Fatalf("paused lyrics still rebuilt %d frames", frames-before)
			}
		})
	}
}

func TestLyricWordMotionStopsBetweenWords(t *testing.T) {
	words := []lyrics.Word{{Start: time.Second, End: 1300 * time.Millisecond}, {Start: 4 * time.Second, End: 5 * time.Second}}
	for _, tc := range []struct {
		position, line time.Duration
		rich, active   bool
		next           time.Duration
	}{
		{0, 0, false, false, time.Second},
		{1100 * time.Millisecond, 0, false, true, 0},
		{1500 * time.Millisecond, 0, false, false, 2500 * time.Millisecond},
		{1500 * time.Millisecond, 0, true, true, 0},
		{2 * time.Second, 0, true, false, 2 * time.Second},
		{5 * time.Second, 0, false, false, 0},
		{5300 * time.Millisecond, 8 * time.Second, true, true, 0},
		{7600 * time.Millisecond, 8 * time.Second, true, false, 0},
	} {
		active, next := lyricWordMotion(words, tc.position, tc.line, tc.rich)
		if active != tc.active || next != tc.next {
			t.Errorf("position %v, rich %t: got (%t,%v), want (%t,%v)", tc.position, tc.rich, active, next, tc.active, tc.next)
		}
	}
}
