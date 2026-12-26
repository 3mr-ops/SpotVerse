package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

func TestDesktopLyricsFirstWordUsesWallClockRate(t *testing.T) {
	line := lyrics.Line{Words: []lyrics.Word{
		{Text: "first", Start: 10 * time.Second, End: 11 * time.Second},
		{Text: "second", Start: 14 * time.Second, End: 15 * time.Second},
	}}
	for _, tc := range []struct {
		rate    float64
		pos     time.Duration
		playing bool
		want    time.Duration
		reduced bool
		unready bool
	}{
		{rate: 1, pos: 7 * time.Second, playing: true, want: 3 * time.Second},
		{rate: 2, pos: 7 * time.Second, playing: true, want: 1500 * time.Millisecond},
		{rate: 0.5, pos: 7 * time.Second, playing: true, want: 6 * time.Second},
		{rate: 2, pos: 10 * time.Second, playing: true, want: 40 * time.Millisecond, reduced: true},
		{rate: 1, pos: 12 * time.Second, playing: true, want: 2 * time.Second},
		{rate: 2, pos: 12 * time.Second, playing: true, want: time.Second},
		{rate: 0.5, pos: 12 * time.Second, playing: true, want: 4 * time.Second},
		{rate: 2, pos: 13990 * time.Millisecond, playing: true, want: 5 * time.Millisecond},
		{rate: 2, pos: 15 * time.Second, playing: true},
		{rate: 2, pos: 10 * time.Second, playing: true, unready: true},
		{rate: 2, pos: 7 * time.Second, playing: false},
	} {
		t.Run(fmt.Sprint(tc.rate, "-", tc.pos, "-", tc.playing, "-reduced=", tc.reduced, "-unready=", tc.unready), func(t *testing.T) {
			a := newTestApp()
			a.pl.Cue([]spotify.Track{{ID: "episode", Episode: true}})
			a.pl.SetRate(tc.rate)
			if !tc.unready {
				a.pl.AttachFixtureOutput(&findTestOutput{})
			}
			d := &desk{a: a}
			builds := 0
			view := ui.NewTester(func(c *ui.Context) {
				builds++
				color := d.wordColors(c, &line, tc.pos, tc.playing)(0)
				ui.Box(c).Size(10, 10).Background(color)
			}, 25, 25)
			view.SetPreferences(ui.Preferences{ReduceMotion: tc.reduced})
			view.Frame()
			initial := builds
			if tc.want == 0 {
				view.Advance(10 * time.Second)
				if builds > initial || view.FramePending() {
					t.Fatal("paused or sung words should not request repaint")
				}
				return
			}
			view.Advance(tc.want - time.Millisecond)
			if builds > initial || view.FramePending() {
				t.Fatal("word color scheduled repaint before playback reached it")
			}
			view.Advance(2 * time.Millisecond)
			if builds == initial && !view.FramePending() {
				t.Fatal("word color did not schedule repaint on time")
			}
		})
	}
}
