package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

var themeSketchLabels = []string{
	"Layout sketches for wide windows",
	"Top navigation band",
	"Poster and lyrics",
	"Standard layout",
}

func TestThemeComparisonDisclosure(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.route = route{page: pageSettings}
			v := ui.NewTester(a.view, 1200, 1700)
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			if v.HasText(l10n.T("Signal")) || v.HasText(l10n.T(themeSketchLabels[0])) {
				t.Fatal("comparison samples were shown before asking")
			}
			click(t, v, l10n.T("Compare themes"))
			v.Frame()
			for _, name := range []string{"Material 3", "Midnight", "Signal"} {
				if !v.HasText(l10n.T(name)) {
					t.Fatalf("%s sample missing", name)
				}
			}
			for _, retired := range []string{"Studio Paper", "Editorial Home", "Material 3 Light", "Material 3 Dark", "Porcelain Radio", "Record Sleeve", "Fern Glass"} {
				if v.HasText(l10n.T(retired)) {
					t.Fatalf("comparison still shows %q", retired)
				}
			}
			for _, label := range themeSketchLabels {
				if !v.HasText(l10n.T(label)) {
					t.Fatalf("%s sketch label missing", label)
				}
			}
			if n := framesAt(a, v, 12*time.Second); n > 3 {
				t.Fatalf("static preview requested %d frames", n)
			}
			saveTestFrame(t, v, "theme-comparison-"+lang+".png")
			click(t, v, l10n.T("Hide theme previews"))
			if v.HasText(l10n.T("Signal")) || a.settings.AppTheme != "" {
				t.Fatal("compare disclosure changed active theme or failed to hide")
			}
		})
	}
}

func TestThemeComparisonNarrow(t *testing.T) {
	for _, tc := range []struct {
		lang, theme string
		direction   ui.Direction
	}{
		{"en", "signal", ui.LeftToRight},
		{"ar", "material-light", ui.RightToLeft},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			testLanguage(t, tc.lang)
			a := &app{pal: selectedAppTheme(tc.theme).colors()}
			v := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).FillWidth().FillHeight().Background(a.pal.bg).Children(func() {
					a.themeComparison(c.Key("comparison"))
				})
			}, 150, 1400)
			v.SetDirection(tc.direction)
			v.Frame()
			for _, theme := range appearanceThemeOptions {
				if !v.HasText(l10n.T(theme.name)) {
					t.Fatalf("narrow comparison lost %q", theme.name)
				}
			}
			for _, retired := range []string{"Studio Paper", "Editorial Home", "Material 3 Light", "Material 3 Dark", "Porcelain Radio", "Record Sleeve", "Fern Glass"} {
				if v.HasText(l10n.T(retired)) {
					t.Fatalf("comparison still shows %q", retired)
				}
			}
			for _, label := range themeSketchLabels {
				if tc.lang == "ar" && l10n.T(label) == label {
					t.Fatalf("missing Arabic translation for %q", label)
				}
				if !v.HasText(l10n.T(label)) {
					t.Fatalf("narrow comparison lost %q", label)
				}
			}
			saveTestFrame(t, v, "theme-comparison-narrow-"+tc.lang+".png")
		})
	}
}
