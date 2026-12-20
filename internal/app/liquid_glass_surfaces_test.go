package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestLiquidGlassBoundsOpticalWork(t *testing.T) {
	m := liquidSurface{role: liquidChrome, strength: 1}
	bar := ui.Rect{W: 900, H: 70}
	if !m.refracts(bar, 1) || m.refracts(bar, 2) ||
		m.refracts(ui.Rect{W: 1080, H: 710}, 1) || m.refracts(ui.Rect{}, 1) {
		t.Fatal("only a comfortably bounded physical surface should sample its backdrop")
	}
	for _, role := range []liquidRole{liquidTile, liquidPlate} {
		m.role = role
		if m.refracts(bar, 1) {
			t.Fatal("repeated tiles and decorative plates must not sample a backdrop")
		}
	}
	m.role, m.strength = liquidDialog, 0
	if m.refracts(bar, 1) {
		t.Fatal("glass intensity zero still uses refraction")
	}
}

// A headless material must still transmit the app colors without GPU
// readback; accessibility modes replace it with a genuinely opaque plate.
func TestLiquidGlassSoftwareTransmissionAndAccessibility(t *testing.T) {
	builds := 0
	tt := ui.NewTesterWith(func(c *ui.Context) {
		builds++
		ui.Box(c).Fill().Children(func() {
			ui.Box(c).Absolute().Top(0).Left(0).Width(160).Bottom(0).Background(ui.Hex("#FF5225"))
			ui.Box(c).Absolute().Top(0).Right(0).Width(160).Bottom(0).Background(ui.Hex("#22A5FF"))
			ui.Box(c).Absolute().Top(20).Left(20).Right(20).Bottom(20).Radius(19).
				Material(liquidSurface{bed: liquidGlassIdentity.raised, role: liquidLens, strength: 1})
		})
	}, 320, 160, ui.TesterOptions{Now: time.Unix(1_700_000_000, 0)})
	image := tt.Image()
	left, right := image.RGBAAt(90, 77), image.RGBAAt(232, 77)
	if int(left.R)-int(right.R) < 14 || int(right.B)-int(left.B) < 14 {
		t.Fatalf("the lens flattened the backing colors: %v / %v", left, right)
	}
	outside, inside := image.RGBAAt(90, 12), image.RGBAAt(90, 77)
	if outside == inside {
		t.Fatal("the lens had no tint of its own")
	}
	tt.Advance(time.Second)
	base := builds
	tt.Advance(3 * time.Second)
	if builds != base || tt.FramePending() {
		t.Fatal("static glass requested another frame")
	}
	for _, prefs := range []ui.Preferences{{HighContrast: true}, {ReduceTransparency: true}} {
		tt.SetPreferences(prefs)
		tt.Frame()
		image := tt.Image()
		if left, right := image.RGBAAt(90, 77), image.RGBAAt(232, 77); left != right || left.A != 255 {
			t.Fatalf("accessible glass remained translucent: %v / %v", left, right)
		}
	}
}

func TestLiquidGlassShellKeepsSettingsAndQuickActionsUsable(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.AppTheme = liquidGlassThemeID
	a.route.page = pageSettings
	tt := ui.NewTesterWith(a.view, 1060, 710, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
		Now:         time.Unix(1_700_000_000, 0),
	})
	if !a.pal.liquidGlassSelected() {
		t.Fatal("the app shell did not select the Liquid Glass identity")
	}
	if err := tt.Click("Playback & controls"); err != nil {
		t.Fatal(err)
	}
	if a.settingsSection != settingsAudio {
		t.Fatal("glass cards covered Settings controls")
	}
	tt.Key(quickActionsMods, ui.KeyK)
	tt.Frame()
	if !a.quickActions.open || !tt.Focused("Find an action") {
		t.Fatal("the glass dialog did not keep its command input focused")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.quickActions.open || a.route.page != pageSettings {
		t.Fatal("closing the glass dialog lost the Settings page")
	}
	saveTestFrame(t, tt, "liquid-glass-settings.png")
}
