package app

import (
	"bytes"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

func TestIconPackPickerKeepsOptionsAndPlainNamesENAR(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			s := defaultSettings()
			options, selected := iconPackChoices(&s)
			want := [...]string{"", "rounded", "studio-line", "instrument", presscutIconPack, lensIconPack, pinpointIconPack, photographicIconPack}
			if len(options) != len(want) || selected != 0 {
				t.Fatalf("default selection: (%v, %d)", options, selected)
			}
			names := make(map[string]bool)
			for i, option := range options {
				if option.id != want[i] || option.label == "" || names[option.label] {
					t.Fatalf("lost or duplicated option %d: %+v", i, option)
				}
				names[option.label] = true
			}
			for _, label := range []string{"Mechanical", "Dotted", "Photo (preview)", "Some icons use the standard style."} {
				if lang == "ar" && l10n.T(label) == label {
					t.Errorf("missing Arabic translation for %q", label)
				}
			}
			if !names[l10n.T("Mechanical")] || !names[l10n.T("Dotted")] || !names[l10n.T("Photo (preview)")] {
				t.Fatalf("plain labels missing: %v", options)
			}
			s.AppTheme = dotMatrixTheme
			option, selected := iconPackChoices(&s)
			if option[selected].label != l10n.T("Theme icons") || effectiveIconPack(&s) != dotMatrixTheme {
				t.Fatal("theme default is no longer an option")
			}

			a := newTestApp()
			a.settings = s
			a.settings.IconPack = photographicIconPack // existing users keep their saved setting
			a.route = route{page: pageSettings}
			a.settingsSection = settingsAppearance
			a.settingsQuery = l10n.T("Icon pack") // normal Settings search entry to keep the tested row in view
			v := ui.NewTester(a.view, 1000, 770)
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			v.Frame()
			v.Frame()
			note := l10n.T("Some icons use the standard style.")
			if !v.HasText(note) || a.settings.IconPack != photographicIconPack {
				t.Fatal("opening saved Photo did not show its honest disclosure")
			}
			for _, fixture := range []struct{ id, label string }{
				{"instrument", "Mechanical"}, {pinpointIconPack, "Dotted"}, {"", "Theme icons"},
			} {
				menu, ok := v.AccessByRole(ui.RolePopUpButton, l10n.T("Icon pack"))
				if !ok || menu.Bounds.W < 50 || menu.Bounds.H < 20 {
					t.Fatalf("unreachable icon picker: %+v", menu)
				}
				v.ClickAt(menu.Bounds.X+menu.Bounds.W/2, menu.Bounds.Y+menu.Bounds.H/2)
				v.Frame()
				click(t, v, l10n.T(fixture.label))
				v.Frame()
				if a.settings.IconPack != fixture.id || a.settings.AppTheme != dotMatrixTheme || v.HasText(note) {
					t.Fatalf("wrong selection or stale disclosure: %+v", fixture)
				}
			}
		})
	}
}

func TestIconPackPickerRealSamplesAreQuietAndHonorContrastRTL(t *testing.T) {
	const w, h = 96, 18 // Four actual 18 DIP glyphs, three 8 DIP gaps.
	draw := func(pack string, direction ui.Direction, hc bool) *image.RGBA {
		frames := 0
		v := ui.NewTester(func(c *ui.Context) {
			frames++
			iconPackSamples(c, pack, ui.Hex("#d2d7e4"))
		}, w, h)
		v.SetDirection(direction)
		v.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: hc})
		v.Frame()
		v.Frame()
		frames = 0
		v.Advance(3 * time.Second)
		if frames != 0 || v.FramePending() {
			t.Fatalf("%q samples requested %d idle frames", pack, frames)
		}
		return v.Image()
	}
	std := draw("", ui.LeftToRight, false)
	// Every selectable style must actually look different in this tiny strip,
	// including each complete vector pack, not only the renamed choices.
	s := defaultSettings()
	options, _ := iconPackChoices(&s)
	samples := map[string]*image.RGBA{"": std}
	for _, option := range options[1:] {
		rendered := draw(option.id, ui.LeftToRight, false)
		for id, before := range samples {
			if bytes.Equal(before.Pix, rendered.Pix) {
				t.Errorf("picker samples for %q and %q are identical", option.id, id)
			}
		}
		samples[option.id] = rendered
	}
	dots := samples[pinpointIconPack]
	photo := samples[photographicIconPack]
	photoContrast := draw(photographicIconPack, ui.LeftToRight, true)

	if !bytes.Equal(std.Pix, photoContrast.Pix) {
		t.Fatal("high-contrast Photos must paint the safe standard vector samples")
	}
	for i := 0; i < 4; i++ {
		r := image.Rect(i*26, 0, i*26+18, h)
		changed := iconRouteChangedPixels(std, photo, r)
		if (i < 3 && changed < 4) || (i == 3 && changed != 0) {
			t.Errorf("Photo sample %d is not faithful to authored coverage: %d pixels changed", i, changed)
		}
	}

	rtl := draw(pinpointIconPack, ui.RightToLeft, false)
	for i := 0; i < 4; i++ {
		for x := 0; x < 18; x++ {
			for y := 0; y < h; y++ {
				if dots.RGBAAt(i*26+x, y) != rtl.RGBAAt((3-i)*26+x, y) {
					t.Fatal("RTL must mirror the sample order without mirroring the glyph art")
				}
			}
		}
	}
}
