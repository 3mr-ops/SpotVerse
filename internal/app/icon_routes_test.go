package app

import (
	"fmt"
	"image"
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func iconRouteFixture() *app {
	a := newTestApp()
	a.settings = defaultSettings()
	a.pl.Cue([]spotify.Track{{ID: "instrument-test", Name: "89.3 FM", Duration: 180000}})
	a.volume = .64
	return a
}

func TestInstrumentShellAndMiniIconRoutes(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := iconRouteFixture()
			a.route = route{page: pageSettings}
			a.settingsSection = settingsAppearance
			v := ui.NewTester(a.view, 1200, 850)
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			assertInstrumentRoute(t, a, v, "instrument-app-shell-"+lang, false,
				"Previous", "Play/Pause", "Next", "Made for you", "Daily picks", "Charts", "Browse")
			mini := ui.NewTester(a.miniView, 418, 125)
			if lang == "ar" {
				mini.SetDirection(ui.RightToLeft)
			}
			mini.SetPreferences(ui.Preferences{ReduceMotion: true})
			assertInstrumentRoute(t, a, mini, "instrument-mini-"+lang, false,
				"Previous", "Play/Pause", "Next", "Volume", "Settings")
		})
	}
}

// Use each view's native labels and pixels, not a sample grid of resolver
// inputs. Preserve the view's standard transport order, even in RTL.
func assertInstrumentRoute(t *testing.T, a *app, v *ui.Tester, file string, vertical bool, labels ...string) {
	t.Helper()
	a.settings.IconPack = ""
	defer func() { a.settings.IconPack = "" }()
	v.Frame()
	v.Frame()
	baseline := v.Image()
	pixels := image.NewRGBA(baseline.Bounds())
	copy(pixels.Pix, baseline.Pix)
	before := make([]ui.Rect, len(labels))
	for i, label := range labels {
		var ok bool
		before[i], ok = v.Find(l10n.T(label))
		if !ok || before[i].W <= 0 || before[i].H <= 0 {
			t.Fatalf("missing standard %q control: %v", label, before[i])
		}
	}
	// The horizontal mini follows UI direction today; keep that same physical
	// placement rather than interpreting the artwork as a navigation chevron.
	if vertical && before[0].Y >= before[2].Y {
		t.Fatal("side transport lost its previous-then-next ordering")
	}
	a.settings.IconPack = "instrument"
	v.Frame()
	v.Frame()
	after := v.Image()
	for i, label := range labels {
		bounds, ok := v.Find(l10n.T(label))
		if !ok || bounds != before[i] {
			t.Errorf("Instrument moved %q from %v to %v", label, before[i], bounds)
			continue
		}
		crop := image.Rect(int(bounds.X), int(bounds.Y), int(bounds.X+bounds.W), int(bounds.Y+bounds.H)).Intersect(pixels.Bounds())
		if difference := iconRouteChangedPixels(pixels, after, crop); difference < 4 {
			t.Errorf("%s reused standard artwork for %q (%d pixels changed)", file, label, difference)
		}
	}
	saveTestFrame(t, v, fmt.Sprintf("%s.png", file))
}

func iconRouteChangedPixels(before, after *image.RGBA, crop image.Rectangle) int {
	changed := 0
	for y := crop.Min.Y; y < crop.Max.Y; y++ {
		for x := crop.Min.X; x < crop.Max.X; x++ {
			if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
				changed++
			}
		}
	}
	return changed
}
