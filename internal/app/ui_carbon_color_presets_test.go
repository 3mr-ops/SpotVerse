package app

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

func TestNothingPaletteCardsInRealSettings(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.AppTheme, a.settings.Language = carbonThemeID, lang
			a.route = route{page: pageSettings}
			a.settingsQuery = l10n.T("Theme colors")
			r := ui.NewTester(a.view, 1260, 770)
			if lang == "ar" {
				r.SetDirection(ui.RightToLeft)
			}
			r.SetPreferences(ui.Preferences{ReduceMotion: true})
			r.Frame()
			click(t, r, l10n.T("Edit"))
			r.Frame()
			for _, width := range []int{1260, 640} {
				if width == 640 {
					r.SetSize(width, 835)
					r.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: true})
					r.Frame()
				}
				name0, name1 := l10n.T(carbonPresets[0].name), l10n.T(carbonPresets[1].name)
				first, gotFirst := r.AccessByRole(ui.RoleRadio, name0)
				second, gotSecond := r.AccessByRole(ui.RoleRadio, name1)
				if !gotFirst || !gotSecond || !first.Focusable || first.Bounds.W < 40 || first.Bounds.H < 50 ||
					(first.Bounds.X < second.Bounds.X) != (lang == "en") {
					t.Fatalf("palette cards don't mirror or fit at %d: %+v / %+v", width, first, second)
				}
				saveTestFrame(t, r, fmt.Sprintf("nothing-palette-cards-%s-%d.png", lang, width))
				for i, opt := range carbonPresets {
					if !clickPaletteRadio(t, r, opt.name).Checked || a.settings.ThemeColors[carbonThemeID] != opt.colors ||
						a.pal.accent != carbonPresetPreviews()[i].accent {
						t.Fatalf("Nothing palette not applied/announced: %s", opt.name)
					}
				}
				if _, ok := r.AccessByRole(ui.RoleColorWell, l10n.T("Primary color")); !ok {
					t.Fatal("custom accent control was lost")
				}
			}
		})
	}
}

func clickPaletteRadio(t *testing.T, r *ui.Tester, key string) ui.AccessInfo {
	t.Helper()
	name := l10n.T(key)
	opt, ok := r.AccessByRole(ui.RoleRadio, name)
	if !ok || opt.Bounds.W <= 0 || opt.Bounds.H <= 0 {
		t.Fatalf("missing Nothing palette %s", key)
	}
	r.ClickAt(opt.Bounds.X+opt.Bounds.W/2, opt.Bounds.Y+opt.Bounds.H/2)
	r.Frame()
	opt, ok = r.AccessByRole(ui.RoleRadio, name)
	if !ok {
		t.Fatalf("palette disappeared when activated: %s", key)
	}
	return opt
}

func TestNothingPaletteRetainsSavedCustomSelection(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings.AppTheme = carbonThemeID
	custom := themeColorSet{Primary: "#E8C4FF", Secondary: "#4D3255"} // legacy Plum + lilac
	other := themeColorSet{Primary: "#49CEAA"}
	a.settings.ThemeColors = map[string]themeColorSet{carbonThemeID: custom, materialLightAppID: other}
	r := ui.NewTester(func(c *ui.Context) {
		a.pal = a.themePalette(carbonThemeID, true)
		a.carbonPalettePresets(c)
	}, 600, 310)
	r.Frame()
	label := l10n.T("Saved custom colors")
	if button, ok := r.AccessByRole(ui.RoleToggleButton, label); !ok || !button.Checked {
		t.Fatal("previous colors were not left active")
	}
	clickPaletteRadio(t, r, carbonPresets[2].name)
	if a.settings.CarbonCustomColors == nil || *a.settings.CarbonCustomColors != custom {
		t.Fatal("selecting a preset discarded the previous pair")
	}
	b, err := json.Marshal(a.settings)
	var loaded settings
	if err != nil || json.Unmarshal(b, &loaded) != nil || loaded.CarbonCustomColors == nil ||
		*loaded.CarbonCustomColors != custom {
		t.Fatalf("saved custom pair was not persisted: %+v", loaded.CarbonCustomColors)
	}
	a.settings = loaded
	r.Frame()
	click(t, r, label)
	r.Frame()
	if button, ok := r.AccessByRole(ui.RoleToggleButton, label); !ok || !button.Checked ||
		a.settings.ThemeColors[carbonThemeID] != custom || a.settings.ThemeColors[materialLightAppID] != other {
		t.Fatal("custom pair failed to restore or an unrelated theme changed")
	}
}

func TestNothingPalettePreviewMatchesActualThemeAndContrasts(t *testing.T) {
	a := newTestApp()
	a.settings.AppTheme = carbonThemeID
	distinct := map[ui.Color]bool{}
	for i, preset := range carbonPresets {
		p := carbonPresetPreviews()[i]
		a.setThemeColorSet(carbonThemeID, preset.colors)
		real := a.themePalette(carbonThemeID, true)
		if p.bg != real.bg || p.accent != real.accent || p.sidebar != real.sidebar || p.identity.raised != real.identity.raised || p.identity.nowPlaying != real.identity.nowPlaying {
			t.Fatalf("preview doesn't reflect applied colors: %s", preset.name)
		}
		for _, bed := range [...]ui.Color{p.bg, p.sidebar, p.identity.raised, p.identity.nowPlaying} {
			if paletteContrast(p.text, bed) < 7 || paletteContrast(p.accent, bed) < 4.5 {
				t.Fatalf("preset lacks contrast: %s", preset.name)
			}
		}
		if paletteContrast(p.onAccent, p.accent) < 4.5 || distinct[p.accent] {
			t.Fatalf("preset accent is unreadable or doesn't differ: %s", preset.name)
		}
		distinct[p.accent] = true
		r := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().Draw(func(ink *ui.Painter, rect ui.Rect) { drawCarbonPaletteFrame(ink, rect, p, false) })
		}, 180, 62)
		r.Frame()
		img := r.Image()
		hits := 0
		for y := 0; y < 62; y++ {
			for x := 0; x < 180; x++ {
				r, g, b, _ := img.At(x, y).RGBA()
				if uint8(r>>8) == p.accent.R && uint8(g>>8) == p.accent.G && uint8(b>>8) == p.accent.B {
					hits++
				}
			}
		}
		if hits < 20 {
			t.Fatalf("accent isn't really painted in miniature player: %s (%d px)", preset.name, hits)
		}
	}
}
