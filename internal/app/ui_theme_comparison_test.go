package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

func TestThemeComparisonDisclosure(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.AppTheme = "studio-paper"
			a.route = route{page: pageSettings}
			v := ui.NewTester(a.view, 1200, 1700)
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			if v.HasText(l10n.T("Signal")) {
				t.Fatal("comparison samples were shown before asking")
			}
			click(t, v, l10n.T("Compare themes"))
			v.Frame()
			for _, name := range []string{"Material 3 Dark", "Material 3 Light", "Midnight", "Studio Paper", "Signal"} {
				if !v.HasText(l10n.T(name)) {
					t.Fatalf("%s sample missing", name)
				}
			}
			if n := framesAt(a, v, 12*time.Second); n > 3 {
				t.Fatalf("static preview requested %d frames", n)
			}
			saveTestFrame(t, v, "theme-comparison-"+lang+".png")
			click(t, v, l10n.T("Hide theme previews"))
			if v.HasText(l10n.T("Signal")) || a.settings.AppTheme != "studio-paper" {
				t.Fatal("compare disclosure changed active theme or failed to hide")
			}
		})
	}
}
