package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestButtonPressMotionKeepsHitBoundsAndClickTiming(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		clicks := 0
		disabled := false
		view := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Padding(15).Children(func() {
				b := motionPrimaryButton(c.Key("action"), "Action").Size(130, 38).Disabled(disabled)
				if b.Clicked() {
					clicks++
				}
			})
		}, 300, 150)
		if rtl {
			view.SetDirection(ui.RightToLeft)
		}
		view.Frame()
		before, ok := view.Find("Action")
		if !ok {
			t.Fatal("missing button")
		}
		x, y := before.X+2, before.Y+before.H/2
		view.Press(x, y)
		view.Frame()
		view.Advance(100 * time.Millisecond)
		view.Frame()
		if clicks != 0 {
			t.Fatal("held pointer fired button")
		}
		if after, ok := view.Find("Action"); !ok || after != before {
			t.Fatalf("press changed hit bounds: %+v -> %+v", before, after)
		}
		view.Release(x, y)
		view.Frame()
		if clicks != 1 {
			t.Fatal("release did not fire exactly once", clicks)
		}
		view.Advance(240 * time.Millisecond)
		view.Frame()
		if view.FramePending() {
			t.Fatal("button still requesting frames at rest")
		}
		view.SetPreferences(ui.Preferences{ReduceMotion: true})
		view.Frame()
		view.Key(0, ui.KeySpace)
		view.Frame()
		if clicks != 2 {
			t.Fatal("focused keyboard action lost", clicks)
		}
		disabled = true
		view.Frame()
		view.Press(x, y)
		view.Release(x, y)
		view.Frame()
		if clicks != 2 {
			t.Fatal("disabled button fired", clicks)
		}
	}
}
