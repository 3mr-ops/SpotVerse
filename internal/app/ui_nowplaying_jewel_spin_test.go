package app

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestJewelSpinEnvelope(t *testing.T) {
	d := 180 * time.Second
	for _, c := range []struct {
		pos, dur time.Duration
		want     float64
	}{
		{0, d, .2},
		{2 * time.Second, d, .6},
		{4 * time.Second, d, 1},
		{90 * time.Second, d, 1},
		{d - 3*time.Second, d, .6},
		{d, d, .2},
		{-time.Second, d, .2},
		{d + time.Second, d, .2},
		{time.Second, 0, 1},
		{time.Second, 2 * time.Second, 1},
	} {
		if got := jewelSpinTarget(c.pos, c.dur); math.Abs(got-c.want) > 1e-6 {
			t.Fatalf("position %v, duration %v: got %v want %v", c.pos, c.dur, got, c.want)
		}
	}
}

func TestJewelDiscMotionRealPlayheadEnvelope(t *testing.T) {
	a, out := jewelPerfFixture()
	a.pl.AttachFixtureOutput(out)
	duration := a.pl.Duration()
	out.position = duration - 10*time.Second // remote/local mid-track opening
	d := jewelCaseColors(ui.Hex("#376491"), ui.Preferences{})
	source := a.pl.Queue()[0].Album.PicURL
	art := a.art.original.cover
	var s jewelDiscMotion
	hidden := false
	v := ui.NewTesterWith(func(c *ui.Context) {
		ui.Box(c).Fill().Draw(func(p *ui.Painter, _ ui.Rect) {
			a.paintJewelDiscMotion(p, ui.Rect{X: 40, Y: 40, W: 160, H: 160}, source, art, d, hidden, &s)
		})
	}, 248, 248, ui.TesterOptions{RefreshHz: 90})
	v.Advance(100 * time.Millisecond)
	if s.rate < .99 {
		t.Fatalf("mid-track spin should immediately be normal: %v", s.rate)
	}
	priorRate := s.rate
	for i := 1; i <= 60; i++ {
		out.position = duration - 6*time.Second + time.Duration(i)*100*time.Millisecond
		before := s.angle
		v.Advance(100 * time.Millisecond)
		delta := math.Mod(float64(s.angle-before)+360, 360)
		if delta <= 0 || delta > 4.6 || s.rate > priorRate+1e-6 {
			t.Fatalf("end easing discontinuity: delta=%v rate=%v previous=%v", delta, s.rate, priorRate)
		}
		priorRate = s.rate
	}
	if s.rate > .23 || s.rate < .2 {
		t.Fatalf("end rate not near slow crawl: %v", s.rate)
	}
	// Simulate actual handoff to a new cover at playhead zero. Physical
	// phase does not jump; the new print dissolves using the same pose.
	before := s.angle
	source = a.pl.Queue()[1].Album.PicURL
	art = a.homePreviewCover(source, 640)
	out.position = 0
	v.Frame()
	if s.angle != before || s.old == nil || s.rate > .23 {
		t.Fatalf("new track snapped: rate=%v angle=%v prior=%v", s.rate, s.angle, before)
	}
	priorRate = s.rate
	for i := 1; i <= 50; i++ {
		out.position = time.Duration(i) * 100 * time.Millisecond
		v.Advance(100 * time.Millisecond)
		// At very first frame the residual end slowdown can still settle.
		if i > 3 && s.rate+1e-6 < priorRate {
			t.Fatalf("startup rate decreased: %v < %v", s.rate, priorRate)
		}
		priorRate = s.rate
	}
	if s.rate < .99 || s.old != nil {
		t.Fatalf("start never regained normal speed: %v", s.rate)
	}
	// Seek near start from full speed: velocity eases without angle reset.
	out.position = 0
	v.Advance(11 * time.Millisecond)
	if s.rate < .85 || s.rate >= 1 {
		t.Fatalf("seek caused abrupt speed jump or no easing: %v", s.rate)
	}
	a.pl.TogglePlay()
	v.Frame()
	frozen := s.angle
	v.Advance(time.Second)
	if s.angle != frozen || v.FramePending() {
		t.Fatal("paused rotation scheduled a frame")
	}
	hidden = true
	a.pl.TogglePlay()
	v.Frame()
	v.Advance(time.Second)
	if s.angle != frozen || v.FramePending() {
		t.Fatal("hidden rotation scheduled a frame")
	}
	v.SetPreferences(ui.Preferences{ReduceMotion: true})
	hidden = false
	v.Frame()
	if s.angle != 0 || v.FramePending() {
		t.Fatal("reduced motion did not settle")
	}
}
