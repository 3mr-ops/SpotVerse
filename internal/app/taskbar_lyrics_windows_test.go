//go:build windows

package app

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

func containsTaskbarFrame(outer, inner taskbarRect) bool {
	return inner.left >= outer.left && inner.top >= outer.top && inner.right <= outer.right && inner.bottom <= outer.bottom && inner.left < inner.right && inner.top < inner.bottom
}

func TestTaskbarLyricsFrameWithinTaskbar(t *testing.T) {
	screen := taskbarRect{-1920, -120, 0, 960}
	bars := []taskbarRect{{-1920, 912, 0, 960}, {-1920, -120, 0, -72}, {-1920, -120, -1872, 960}, {-48, -120, 0, 960}}
	for _, bar := range bars {
		for _, dpi := range []int32{96, 120, 144} {
			for _, position := range []float64{0, 10, 50, 90, 100} {
				frame, ok := taskbarLyricsFrame(bar, screen, taskbarRect{}, dpi, 360, position)
				if !ok || !containsTaskbarFrame(bar, frame) || !containsTaskbarFrame(screen, frame) {
					t.Fatalf("escaped taskbar: bar=%v, frame=%v, ok=%v", bar, frame, ok)
				}
				vertical := bar.bottom-bar.top > bar.right-bar.left
				if position == 0 && ((!vertical && frame.left != bar.left) || (vertical && frame.top != bar.top)) {
					t.Fatalf("leading endpoint moved: %v", frame)
				}
				if position == 100 && ((!vertical && frame.right != bar.right) || (vertical && frame.bottom != bar.bottom)) {
					t.Fatalf("trailing endpoint moved: %v", frame)
				}
			}
		}
	}
	// Bars partly outside their monitor only expose a thin autohide edge.
	if frame, ok := taskbarLyricsFrame(taskbarRect{-1920, 958, 0, 1006}, screen, taskbarRect{}, 96, 360, 50); ok {
		t.Fatalf("auto-hidden bar exposed an overlay: %v", frame)
	}
	if frame, ok := taskbarLyricsFrame(taskbarRect{-1920, 930, 0, 978}, screen, taskbarRect{}, 96, 360, 50); !ok || !containsTaskbarFrame(screen, frame) {
		t.Fatalf("monitor clipping failed: %v, %v", frame, ok)
	}
}

func TestTaskbarLyricsIndependentCollision(t *testing.T) {
	bar := taskbarRect{0, 0, 1000, 48}
	player := taskbarRect{300, 2, 670, 46}
	// Actual player stays put. The preferred position can be used if free.
	frame, ok := taskbarLyricsFrame(bar, bar, player, 96, 260, 0)
	if !ok || frame.left != 0 || taskbarRectsOverlap(frame, player) {
		t.Fatalf("left endpoint collision: %v", frame)
	}
	frame, ok = taskbarLyricsFrame(bar, bar, player, 96, 260, 100)
	if !ok || frame.right != 1000 || taskbarRectsOverlap(frame, player) {
		t.Fatalf("right endpoint collision: %v", frame)
	}
	for _, position := range []float64{10, 25, 50, 75, 90} {
		frame, ok = taskbarLyricsFrame(bar, bar, player, 96, 360, position)
		if !ok || taskbarRectsOverlap(frame, player) || !containsTaskbarFrame(bar, frame) {
			t.Fatalf("collision on %f: %v, %v", position, frame, ok)
		}
	}
	if frame, ok := taskbarLyricsFrame(bar, bar, taskbarRect{120, 0, 880, 48}, 96, 360, 50); ok {
		t.Fatalf("overlaid when no viable space: %v", frame)
	}
	vertical := taskbarRect{0, 0, 48, 1000}
	sidePlayer := taskbarRect{2, 300, 46, 670}
	if frame, ok := taskbarLyricsFrame(vertical, vertical, sidePlayer, 96, 360, 50); !ok || taskbarRectsOverlap(frame, sidePlayer) || !containsTaskbarFrame(vertical, frame) {
		t.Fatalf("vertical player overlap: %v, %v", frame, ok)
	}
}

func TestTaskbarLyricsClockDissolvesAndSleeps(t *testing.T) {
	lines := []lyrics.Line{{At: 2 * time.Second, End: 4 * time.Second, Text: "First fixture"}, {At: 5 * time.Second, End: 6 * time.Second, Text: "Second fixture"}, {At: 15 * time.Second, End: 17 * time.Second, Text: "Last fixture"}}
	check := func(pos time.Duration, text string, alpha float32, wait time.Duration, reduce bool) {
		t.Helper()
		f := taskbarLyricAt(lines, pos, reduce)
		if f.text != text || math.Abs(float64(f.alpha-alpha)) > .001 || f.wait != wait {
			t.Fatalf("at %v reduce=%v: got %+v, want %q %.2f %v", pos, reduce, f, text, alpha, wait)
		}
	}
	check(time.Second, "", 0, time.Second, false)
	check(2*time.Second, "First fixture", 0, 16*time.Millisecond, false)
	check(2*time.Second+110*time.Millisecond, "First fixture", .5, 16*time.Millisecond, false)
	check(3*time.Second, "First fixture", 1, 1780*time.Millisecond, false)
	check(5*time.Second-110*time.Millisecond, "First fixture", .5, 16*time.Millisecond, false)
	check(5*time.Second, "Second fixture", 0, 16*time.Millisecond, false)
	check(6*time.Second+890*time.Millisecond, "Second fixture", .5, 16*time.Millisecond, false)
	check(9*time.Second, "", 0, 6*time.Second, false)
	check(16*time.Second, "Last fixture", 1, 1780*time.Millisecond, false)
	check(18*time.Second, "", 0, 0, false)
	check(2*time.Second, "First fixture", 1, 3*time.Second, true)
	check(5*time.Second-110*time.Millisecond, "First fixture", 1, 110*time.Millisecond, true)
	check(9*time.Second, "", 0, 6*time.Second, true)
	if f := taskbarLyricAt([]lyrics.Line{{Text: "No timing", Unsynced: true}}, time.Second, false); f != (taskbarLyricFrame{}) {
		t.Fatalf("guessed unsynced text: %+v", f)
	}
}

func TestTaskbarLyricsPlacementSettingsIndependent(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.MiniTaskbar = false
	playerPosition := 17.0
	a.settings.TaskbarFullPosition = &playerPosition
	a.settings.TaskbarWidth = 420
	a.settings.TaskbarDisplay = "player-display"
	if a.settings.TaskbarLyrics {
		t.Fatal("lyrics must be off by default")
	}
	view := ui.NewTester(func(c *ui.Context) { a.taskbarLyricsPlacementSettings(c, paletteFor(c.Theme())) }, 600, 260)
	view.SetDirection(ui.RightToLeft)
	view.Frame()
	sw, ok := view.AccessByRole(ui.RoleSwitch, "Show taskbar lyrics")
	if !ok {
		t.Fatal("missing lyric enable switch")
	}
	view.ClickAt(sw.Bounds.X+sw.Bounds.W/2, sw.Bounds.Y+sw.Bounds.H/2)
	view.Frame()
	if !a.settings.TaskbarLyrics || a.settings.MiniTaskbar {
		t.Fatal("lyrics switch unexpectedly changed player")
	}
	pos, ok := view.AccessByRole(ui.RoleSlider, "Lyrics position")
	if !ok {
		t.Fatal("missing lyric position slider")
	}
	view.ClickAt(pos.Bounds.X+pos.Bounds.W-2, pos.Bounds.Y+pos.Bounds.H/2)
	view.Frame()
	if got := a.settings.taskbarLyricsPositionValue(); got != 100 {
		t.Fatalf("physical right endpoint %v", got)
	}
	width, ok := view.AccessByRole(ui.RoleSlider, "Lyrics strip width")
	if !ok {
		t.Fatal("missing lyric width slider")
	}
	view.ClickAt(width.Bounds.X+2, width.Bounds.Y+width.Bounds.H/2)
	view.Frame()
	if got := a.settings.TaskbarLyricsWidth; got != 180 {
		t.Fatalf("lyrics width endpoint %v", got)
	}
	if a.settings.taskbarPositionValue() != 17 || a.settings.TaskbarWidth != 420 || a.settings.TaskbarDisplay != "player-display" {
		t.Fatal("lyrics changed player placement")
	}
	data, err := json.Marshal(a.settings)
	if err != nil {
		t.Fatal(err)
	}
	var saved settings
	if err = json.Unmarshal(data, &saved); err != nil || !saved.TaskbarLyrics || saved.taskbarLyricsPositionValue() != 100 || saved.TaskbarLyricsWidth != 180 {
		t.Fatalf("lyrics settings not persisted: %v", err)
	}
}

func TestTaskbarLyricsRenderer(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]spotify.Track{{ID: "fixture-lyrics", Name: "Fixture track"}})
	a.pl.SetLyrics([]lyrics.Line{{At: time.Second, End: 4 * time.Second, Text: "A synchronized line"}, {At: 5 * time.Second, End: 8 * time.Second, Text: "Another synchronized line"}})
	a.pl.Hold(2 * time.Second)
	for _, dims := range [][2]int{{360, 42}, {42, 360}, {180, 23}} {
		view := ui.NewTester(a.taskbarLyricsView, dims[0], dims[1])
		view.Frame()
		im := view.Image()
		bright := 0
		for y := 0; y < dims[1]; y++ {
			for x := 0; x < dims[0]; x++ {
				p := im.RGBAAt(x, y)
				if p.R > 180 && p.G > 180 && p.B > 180 && p.A > 180 {
					bright++
				}
			}
		}
		if bright < 12 {
			t.Fatalf("no visible lyric pixels at %v: %d", dims, bright)
		}
		if view.HasText("Fixture track") || view.HasText("Play/Pause") {
			t.Fatal("lyrics view included player controls")
		}
	}
	a.pl.Hold(6 * time.Second)
	view := ui.NewTester(a.taskbarLyricsView, 360, 42)
	view.Frame()
	if view.HasText("A synchronized line") || !view.HasText("Another synchronized line") {
		t.Fatal("renderer did not follow corrected song clock")
	}
}

// A hidden 180x42 overlay is created at the native default origin. MyGo
// sets SWP_NOMOVE on *all* native positions if DisableMove is true, so the
// placement verification used to hide it at (0,0) on every poll.
func TestTaskbarLyricsWindowAllowsNativePlacement(t *testing.T) {
	a := newTestApp()
	bar := taskbarRect{0, 1032, 1920, 1080}
	screen := taskbarRect{0, 0, 1920, 1080}
	player := taskbarRect{0, 1036, 390, 1082}
	frame, ok := taskbarLyricsFrame(bar, screen, player, 96, 180, 3)
	if !ok || frame != (taskbarRect{394, 1035, 574, 1077}) {
		t.Fatalf("reported taskbar geometry: frame=%v, ok=%v", frame, ok)
	}
	opts := a.taskbarLyricsWindowOptions(frame.right-frame.left, frame.bottom-frame.top, 96)
	if opts.DisableMove {
		t.Fatal("MyGo would reject native position changes, leaving the hidden strip at its creation origin")
	}
	if !opts.Hidden || !opts.Frameless || !opts.Transparent || !opts.DisableResize || !opts.IgnoreMouseEvents || !opts.SkipTaskbar {
		t.Fatalf("lyrics strip lost its click-through, noninteractive hidden-window options: %+v", opts)
	}
	if opts.Width != 180 || opts.Height != 42 {
		t.Fatalf("unexpected window size: %dx%d", opts.Width, opts.Height)
	}
}

func TestTaskbarLyricReadinessReasons(t *testing.T) {
	synced := []lyrics.Line{{Text: "Fixture", At: time.Second, End: 2 * time.Second}}
	for _, tc := range []struct {
		enabled, track, loaded bool
		lines                  []lyrics.Line
		want                   string
	}{
		{false, true, true, synced, "Taskbar lyrics are disabled."},
		{true, false, false, nil, "Waiting for a song."},
		{true, true, false, nil, "Loading lyrics."},
		{true, true, true, nil, "No lyrics were returned for this song."},
		{true, true, true, []lyrics.Line{{Text: "Unsynced", Unsynced: true}}, "This song has no synchronized lyrics."},
		{true, true, true, synced, ""},
	} {
		if got := taskbarLyricDataStatus(tc.enabled, tc.track, tc.loaded, tc.lines); got != tc.want {
			t.Fatalf("status %q want %q", got, tc.want)
		}
	}
	bar, screen, player := taskbarRect{0, 1032, 1920, 1080}, taskbarRect{0, 0, 1920, 1080}, taskbarRect{0, 1036, 390, 1082}
	frame, ok := taskbarLyricsFrame(bar, screen, player, 96, 800, 30)
	if !ok || !containsTaskbarFrame(bar, frame) || taskbarRectsOverlap(frame, player) {
		t.Fatalf("reported 800px strip geometry failed: %v %v", frame, ok)
	}
}
