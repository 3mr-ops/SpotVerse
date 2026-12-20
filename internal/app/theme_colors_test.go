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
			saveTestFrame(t, tt, "spotverse-theme-swatches-"+lang+".png")
			label := l10n.T("Secondary color")
			well, ok := tt.AccessByRole(ui.RoleColorWell, label)
			if !ok || well.Bounds.H < 12 {
				t.Fatal("secondary color well is not accessible")
			}
			b := well.Bounds
			tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
			tt.Frame()
			field, ok := tt.AccessByRole(ui.RoleTextField, l10n.T("Enter a six-digit hex color"))
			if !ok || field.Bounds.H < 16 {
				t.Fatalf("exact color entry is out of the compact window: %+v", field.Bounds)
			}
			saveTestFrame(t, tt, "spotverse-theme-swatch-editor-"+lang+".png")
			b = field.Bounds
			tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("#3DA5AD")
			tt.Frame()
			if got := a.settings.ThemeColors["signal"]; got.Primary != "#70D7B5" || got.Secondary != "#3DA5AD" {
				t.Fatalf("editing secondary changed the wrong color: %+v", got)
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			click(t, tt, l10n.T("Restore theme colors"))
			tt.Frame()
			if a.settings.ThemeColors["signal"] != (themeColorSet{}) {
				t.Fatal("reset did not clear both colors")
			}
		})
	}
}
