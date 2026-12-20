package app

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

func TestVolumeSliderFivePointKeyboardAndFinePointer(t *testing.T) {
	for _, tc := range []struct {
		name, lang, layout string
		rightFrom52        float64
	}{
		{"shared LTR", "en", "shared", .57},
		{"shared RTL stays LTR", "ar", "shared", .57},
		{"popover vertical", "ar", "vertical", .57},
		{"settings slider mirrors", "ar", "mirrored", .47},
		{"pixel deck dial", "en", "pixel", .57},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testLanguage(t, tc.lang)
			a := newTestApp()
			label := l10n.T("Volume")
			view := ui.NewTester(func(c *ui.Context) {
				a.pal = paletteFor(c.Theme())
				switch tc.layout {
				case "shared":
					a.volumeSlider(c, white, white.Alpha(.2), 117)
				case "vertical":
					a.nativeVolumeSlider(c, popoverColors(a.pal.dark))
				case "pixel":
					a.pixelDeckVolume(c, white, white.Alpha(.2), 117)
				case "mirrored":
					level := a.volume
					slider := ui.Slider(c, &level, 0, 1).Width(160).Step(.01).Label(label)
					if a.volumeSliderInput(slider).Changed() {
						a.setVolume(level)
					}
				}
			}, 182, 152)
			if tc.lang == "ar" {
				view.SetDirection(ui.RightToLeft)
			}
			view.Frame()
			control, ok := view.AccessByRole(ui.RoleSlider, label)
			if !ok {
				t.Fatal("focused volume slider is missing")
			}
			b := control.Bounds
			x, y := b.X+.573*b.W, b.Y+.442*b.H
			view.ClickAt(x, y)
			dragged := a.volume
			if dragged < .1 || dragged > .9 || math.Abs(dragged*20-math.Round(dragged*20)) < .07 {
				t.Fatalf("pointer should land on a fine level, not 5-point multiples: %v", dragged)
			}
			check := func(action string, want float64) {
				t.Helper()
				if math.Abs(a.volume-want) > .001 || math.Abs(a.pl.Volume()-want) > .001 {
					t.Fatalf("%s = app %v, player %v; want %v", action, a.volume, a.pl.Volume(), want)
				}
			}
			a.setVolume(.52)
			view.Frame()
			view.Key(0, ui.KeyRight)
			check("physical Right", tc.rightFrom52)
			view.Key(0, ui.KeyLeft)
			check("physical Left", .52)
			view.Key(0, ui.KeyUp)
			check("Up", .57)
			view.Key(0, ui.KeyDown)
			check("Down", .52)
			view.Key(0, ui.KeyHome)
			check("Home", 0)
			view.Key(0, ui.KeyPageUp)
			check("Page Up", .10)
			view.Key(0, ui.KeyPageDown)
			check("Page Down", 0)
			view.Key(0, ui.KeyEnd)
			check("End", 1)
			view.Key(0, ui.KeyUp)
			check("upper clamp", 1)
			a.setVolume(.02)
			view.Frame()
			view.Key(0, ui.KeyDown)
			check("lower clamp", 0)
			a.setVolume(.39)
			view.Frame()
			// Tester.Scroll models precise touchpad DIPs, not a detent.
			view.Scroll(x, y, 0, -8)
			check("precise touchpad", .41)
		})
	}
}

func TestVolumeArrowOptInLeavesOrdinarySliderUnchanged(t *testing.T) {
	level := 0.0
	view := ui.NewTester(func(c *ui.Context) {
		ui.Slider(c, &level, 0, 1).Width(160).Label("Unrelated slider")
	}, 182, 44)
	click(t, view, "Unrelated slider")
	view.Key(0, ui.KeyHome)
	view.Key(0, ui.KeyRight)
	if math.Abs(level-.01) > .001 {
		t.Fatalf("ordinary slider arrow step changed: %v", level)
	}
}
