package app

import (
	"encoding/json"
	"testing"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

func TestThemeColorsPreserveDefaultsAndContrast(t *testing.T) {
	a := newTestApp()
	for _, id := range append([]string{""}, func() []string {
		keys := make([]string, 0, len(appThemes))
		for _, th := range appThemes {
			keys = append(keys, th.id)
		}
		return keys
	}()...) {
		t.Run(id, func(t *testing.T) {
			defaults := paletteFor(ui.DarkTheme())
			if th := selectedAppTheme(id); th != nil {
				defaults = th.colors()
			}
			if got := a.themePalette(id, true); got != defaults {
				t.Fatal("unconfigured theme drifted")
			}
			a.settings.ThemeColors = map[string]themeColorSet{id: {Primary: "#000000", Secondary: "#EEEEEE"}}
			p := a.themePalette(id, true)
			for _, surface := range []ui.Color{p.bg, p.sidebar} {
				if paletteContrast(p.text, surface) < 4.5 || paletteContrast(p.accent, surface) < 4.5 || paletteContrast(p.muted, surface) < 4.5 {
					t.Fatalf("unreadable palette against %v: %+v", surface, p)
				}
			}
			if paletteContrast(p.onAccent, p.accent) < 4.5 {
				t.Fatal("accent button label lost contrast")
			}
			if m := p.identity; m != nil {
				if paletteContrast(p.accent, m.raised) < 4.5 || paletteContrast(m.selected, m.onSelected) < 4.5 || paletteContrast(white, m.nowPlaying) < 4.5 {
					t.Fatal("contrast lost in identity surfaces")
				}
			}
			if n := testing.AllocsPerRun(30, func() { a.themePalette(id, true) }); n != 0 {
				t.Fatalf("warm palette lookup allocates %.2f", n)
			}
			delete(a.settings.ThemeColors, id)
		})
	}
}
func TestThemeColorsPreserveSurfaceIdentity(t *testing.T) {
	a := newTestApp()
	stock := a.themePalette(liquidGlassThemeID, true)
	if !stock.liquidGlassSelected() || stock.identity.instrument {
		t.Fatal("stock theme did not select the Liquid Glass surface")
	}
	a.setThemeColorSet(liquidGlassThemeID, themeColorSet{Primary: "#F4D6BA", Secondary: "#5A3388"})
	custom := a.themePalette(liquidGlassThemeID, true)
	if custom.identity == stock.identity || custom.sidebar == stock.sidebar {
		t.Fatal("Liquid Glass did not receive customized colors")
	}
	if !custom.liquidGlassSelected() || custom.identity.instrument {
		t.Fatal("customizing colors changed the selected Liquid Glass surface")
	}
	a.setThemeColorSet(liquidGlassThemeID, themeColorSet{})
	if fallback := a.themePalette(liquidGlassThemeID, true); fallback != stock || !fallback.liquidGlassSelected() {
		t.Fatal("reset did not recover exact Liquid Glass defaults")
	}
	a.setThemeColorSet("dot-matrix", themeColorSet{Primary: "#F4D6BA", Secondary: "#5A3388"})
	matrix := a.themePalette("dot-matrix", true)
	if matrix.identity == nil || !matrix.identity.instrument || matrix.liquidGlassSelected() {
		t.Fatal("custom Dot Matrix did not retain its separate surface")
	}
	if normal := a.themePalette("", true); normal.liquidGlassSelected() {
		t.Fatal("the default theme incorrectly selected Liquid Glass")
	}
}

func TestThemeColorsSignalBothRolesAndLegacyIsolation(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.CustomThemeColor = "#10F070"
	a.settings.AppTheme = "signal"
	before := a.signalColors()
	a.setThemeColorSet("signal", themeColorSet{Primary: "#62FDB1"})
	first := a.signalColors()
	if before.gold == first.gold || before.canvas != first.canvas || before.panel != first.panel {
		t.Fatal("Signal primary changed the wrong role")
	}
	a.setThemeColorSet("signal", themeColorSet{Primary: "#62FDB1", Secondary: "#3767B0"})
	second := a.signalColors()
	if second.canvas == before.canvas || second.panel == before.panel || paletteContrast(second.gold, second.panel) < 4.5 {
		t.Fatal("Signal secondary did not safely reach its real player")
	}
	if _, ok := a.settings.ThemeColors["material-dark"]; ok || a.settings.CustomThemeColor != "#10F070" {
		t.Fatal("editing Signal modified other themes")
	}
	a.setThemeColorSet("signal", themeColorSet{})
	if got := a.signalColors(); got != before {
		t.Fatal("reset did not recover exact defaults")
	}
	a.settings.AppTheme = "blue-hour"
	a.pal = a.themePalette("blue-hour", true)
	tt := ui.NewTester(func(c *ui.Context) {
		tc := *c.Theme()
		a.pal = a.themePalette("blue-hour", true)
		a.applyAlbumColors(c, &tc)
	}, 100, 100)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if a.pal.accent == selectedAppTheme("blue-hour").colors().accent {
		t.Fatal("migration lost an inherited prior color")
	}
	a.setThemeColorSet("blue-hour", themeColorSet{})
	tt.Frame()
	if a.pal.accent != selectedAppTheme("blue-hour").colors().accent {
		t.Fatal("explicit reset still inherits the old global color")
	}
	b, _ := json.Marshal(a.settings)
	var saved settings
	if err := json.Unmarshal(b, &saved); err != nil {
		t.Fatal(err)
	}
	if x, ok := saved.ThemeColors["blue-hour"]; !ok || x != (themeColorSet{}) {
		t.Fatal("per-theme reset was lost across settings round trip")
	}
}
func TestThemeColorsEditorArabicAndEnglish(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings.AppTheme = "signal"
			a.setThemeColorSet("signal", themeColorSet{Primary: "#70D7B5", Secondary: "#2257A0"})
			tt := ui.NewTester(func(c *ui.Context) {
				a.pal = a.themePalette(a.settings.AppTheme, true)
				theme := *c.Theme()
				applyThemePalette(&theme, a.pal)
				c.SetTheme(&theme)
				ui.Column(c).Fill().Background(a.pal.bg).Children(func() { a.themeColorEditor(c) })
			}, 280, 330)
			if lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Frame()
			if !tt.HasText(l10n.T("Primary color")) || !tt.HasText(l10n.T("Secondary color")) {
				t.Fatal("both color roles must stay visible")
			}
			label := l10n.T("Secondary color")
			well, ok := tt.AccessByRole(ui.RoleColorWell, label)
			if !ok || !well.Focusable || well.Bounds.H < 25 {
				t.Fatal("secondary color well is not accessible")
			}
			tap := func(b ui.Rect) {
				t.Helper()
				tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
				tt.Frame()
			}
			tap(well.Bounds)
			if _, found := tt.AccessByRole(ui.RoleTextField, ""); found {
				t.Fatal("opening colors still shows a hex field")
			}
			for _, swatch := range themeColorSwatches {
				name := l10n.T(swatch.name)
				opt, found := tt.AccessByRole(ui.RoleOption, name)
				if !found || !opt.Focusable || opt.Bounds.W < 40 || opt.Bounds.H < 40 {
					t.Fatalf("color %q is unreachable in the compact popover: %+v", name, opt)
				}
			}
			red, _ := tt.AccessByRole(ui.RoleOption, l10n.T("Red"))
			gold, _ := tt.AccessByRole(ui.RoleOption, l10n.T("Gold"))
			if (red.Bounds.X < gold.Bounds.X) != (lang == "en") {
				t.Fatal("the swatch grid order did not mirror")
			}
			saveTestFrame(t, tt, "spotverse-theme-swatches-first-"+lang+".png")
			tap(red.Bounds)
			if got := a.settings.ThemeColors["signal"]; got.Secondary != "#FF715A" || got.Primary != "#70D7B5" {
				t.Fatalf("the preset changed the wrong role: %+v", got)
			}
			key := ui.KeyRight
			if lang == "ar" {
				key = ui.KeyLeft
			}
			tt.Key(0, key)
			tt.Frame()
			gold, _ = tt.AccessByRole(ui.RoleOption, l10n.T("Gold"))
			if !gold.Focused {
				t.Fatal("arrow navigation did not move between visible swatches")
			}
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			gold, _ = tt.AccessByRole(ui.RoleOption, l10n.T("Gold"))
			if !gold.Selected || a.settings.ThemeColors["signal"].Secondary != "#F8CE63" {
				t.Fatal("keyboard selection did not choose or mark gold")
			}
			click(t, tt, l10n.T("Custom color"))
			tt.Frame()
			square, ok := tt.AccessByRole(ui.RoleSlider, "")
			field, hasField := tt.AccessByRole(ui.RoleTextField, "")
			if !ok || square.Bounds.H < 70 || !square.Focusable || !hasField || field.Bounds.H < 16 || field.Focused {
				t.Fatalf("visual picker or optional exact field is out of the compact window or took focus: %+v / %+v", square, field)
			}
			saveTestFrame(t, tt, "spotverse-theme-visual-picker-"+lang+".png")
			oldDraft := a.themeColorPicker.draft
			tap(square.Bounds)
			if a.themeColorPicker.draft == oldDraft || a.settings.ThemeColors["signal"].Secondary != "#F8CE63" {
				t.Fatal("the visual color field did not update only its unsaved draft")
			}
			tap(field.Bounds)
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("#3DA5AD")
			tt.Frame()
			if a.settings.ThemeColors["signal"].Secondary != "#F8CE63" {
				t.Fatal("the exact field saved before Apply")
			}
			click(t, tt, l10n.T("Apply"))
			tt.Frame()
			well, _ = tt.AccessByRole(ui.RoleColorWell, label)
			if got := a.settings.ThemeColors["signal"]; got.Primary != "#70D7B5" || got.Secondary != "#3DA5AD" || a.themeColorPicker.open || !well.Focused {
				t.Fatalf("Apply changed the wrong role, or did not close and return focus: %+v, %+v", got, well)
			}
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if !a.themeColorPicker.open || a.themeColorPicker.custom {
				t.Fatal("reopening with the keyboard did not return to presets")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if a.themeColorPicker.open {
				t.Fatal("Escape did not dismiss the picker")
			}
			click(t, tt, l10n.T("Restore theme colors"))
			tt.Frame()
			if a.settings.ThemeColors["signal"] != (themeColorSet{}) {
				t.Fatal("reset did not clear both colors")
			}
		})
	}
}

func TestThemeColorsRealAppearancePane(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.AppTheme, a.settings.Language = "material-dark", lang
			a.route = route{page: pageSettings}
			a.settingsQuery = l10n.T("Theme colors")
			tt := ui.NewTester(a.view, 850, 680)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			if lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Frame()
			click(t, tt, l10n.T("Edit"))
			tt.Frame()
			well, ok := tt.AccessByRole(ui.RoleColorWell, l10n.T("Primary color"))
			if !ok || well.Bounds.H < 25 {
				t.Fatalf("Appearance did not expose a primary color well: %+v", well)
			}
			tt.ClickAt(well.Bounds.X+well.Bounds.W/2, well.Bounds.Y+well.Bounds.H/2)
			tt.Frame()
			saveTestFrame(t, tt, "spotverse-appearance-color-picker-"+lang+".png")
			click(t, tt, l10n.T("Mint"))
			tt.Frame()
			if a.settings.ThemeColors["material-dark"].Primary != "#49CEAA" || a.settings.AppTheme != "material-dark" {
				t.Fatal("real Appearance swatch failed to edit the active theme's primary color")
			}
		})
	}
}
