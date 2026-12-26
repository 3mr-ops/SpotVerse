package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

func TestTaskbarWidgetSidePlacement(t *testing.T) {
	bars := []taskbarRect{{-1600, -180, -1552, 720}, {1872, 0, 1920, 1080}}
	for _, bar := range bars {
		for _, dpi := range []int32{96, 144} {
			for _, pos := range []float64{0, 50, 100} {
				f, side, ok := taskbarWidgetFrame(bar, dpi, 368, pos)
				if !ok || !side || f.left < bar.left || f.right > bar.right || f.top < bar.top || f.bottom > bar.bottom {
					t.Fatalf("side placement escaped bounds: %v within %v (dpi=%d, pos=%g)", f, bar, dpi, pos)
				}
				if f.bottom-f.top != 368*dpi/96 {
					t.Fatalf("length does not use the same size preference: %v at dpi %d", f, dpi)
				}
				near, far := f.left-bar.left, bar.right-f.right
				if near-far < -1 || near-far > 1 || dpi == 96 && min(near, far) < 6 {
					t.Fatalf("side player must have balanced breathing room: %v within %v", f, bar)
				}
				diff := f.top + f.bottom - bar.top - bar.bottom
				if pos == 0 && f.top != bar.top || pos == 100 && f.bottom != bar.bottom ||
					pos == 50 && (diff < -1 || diff > 1) {
					t.Fatalf("position did not follow vertical axis: %v at %g", f, pos)
				}
			}
		}
	}
	f, side, ok := taskbarWidgetFrame(taskbarRect{0, 1032, 1920, 1080}, 96, 368, 50)
	if !ok || side || f != (taskbarRect{776, 1036, 1144, 1082}) {
		t.Fatalf("bottom placement changed: %v (side=%t, ok=%t)", f, side, ok)
	}
}

func TestSideTaskbarReflowsExistingControls(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.pl.Cue([]spotify.Track{{ID: "side", Name: "Song", Duration: 180000}})
	view := ui.NewTester(a.sideTaskbarView, 46, 368)
	var at time.Duration
	a.pl.Control = func(action string, value any) bool {
		if action == "seek" {
			at = value.(time.Duration)
		}
		return true
	}
	for _, mode := range []string{"", "minimal", "timeline"} {
		a.settings.TaskbarMode = mode
		view.Frame()
		var last float32
		for i, label := range []string{"Previous", "Play/Pause", "Next", "Volume", "Settings"} {
			r, found := view.Find(label)
			if !found || r.X < 0 || r.X+r.W > 46 || r.Y+r.H > 368 || i > 0 && r.Y < last {
				t.Fatalf("%s: misplaced %s: %+v (found=%t)", mode, label, r, found)
			}
			last = r.Y + r.H
		}
		if _, exists := view.AccessByRole(ui.RoleSlider, "Volume"); exists {
			t.Fatal("added an extra volume slider")
		}
		seek, exists := view.AccessByRole(ui.RoleSlider, "Playback position")
		if exists != (mode == "timeline") {
			t.Fatalf("seeking should match the existing timeline mode: %s", mode)
		}
		if exists {
			view.ClickAt(seek.Bounds.X+seek.Bounds.W/2, seek.Bounds.Y+seek.Bounds.H/2)
			if at < 70*time.Second || at > 110*time.Second {
				t.Fatalf("side timeline sought to %v", at)
			}
		}
	}
}
