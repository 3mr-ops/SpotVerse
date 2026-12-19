package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/lyrics"
)

func TestReducedMotionStageRestsAndWakesAtNextLine(t *testing.T) {
	lines := []lyrics.Line{
		{Text: "first", End: time.Second, Words: []lyrics.Word{{Text: "first", End: time.Second}}},
		{Text: "second", At: 4 * time.Second, End: 5 * time.Second},
	}
	builds, current := 0, -1
	var start time.Time
	v := ui.NewTester(func(c *ui.Context) {
		if start.IsZero() {
			start = c.Now()
		}
		pos := 2 * c.Now().Sub(start)
		current = lyrics.Index(lines, pos)
		builds++
		stageNextFrame(c, lines, current, pos, 2)
	}, 320, 220)
	v.SetPreferences(ui.Preferences{ReduceMotion: true})
	v.Frame()
	baseline := builds
	v.Advance(1900 * time.Millisecond)
	if n := builds - baseline; n != 0 {
		t.Errorf("the static stage rebuilt %d times before the next lyric", n)
	}
	v.Advance(200 * time.Millisecond)
	if current != 1 {
		t.Fatalf("no scheduled update for the next lyric: current line %d", current)
	}
}
