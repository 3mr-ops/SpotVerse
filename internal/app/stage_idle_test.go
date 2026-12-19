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

// Stage's five-second word drift has already settled during a long song outro.
func TestStageFinalLyricRestsAfterWordDrift(t *testing.T) {
	lines := []lyrics.Line{
		{Text: "final", At: time.Second, End: 2 * time.Second, Words: []lyrics.Word{{Text: "final", Start: time.Second, End: 2 * time.Second}}},
	}
	builds := 0
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	view := ui.NewTesterWith(func(c *ui.Context) {
		builds++
		pos := 3*time.Second + c.Now().Sub(start)
		stageNextFrame(c, lines, 0, pos, 1)
	}, 120, 80, ui.TesterOptions{Now: start})
	view.Advance(300 * time.Millisecond)
	if builds < 3 {
		t.Fatal("word drift stopped prematurely")
	}
	view.Advance(4700 * time.Millisecond)
	initial := builds
	view.Advance(2 * time.Second)
	if n := builds - initial; n != 0 {
		t.Fatalf("settled final lyric rebuilt %d times in 2 seconds; want zero", n)
	}
}
