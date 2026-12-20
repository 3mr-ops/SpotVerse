package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestInstrumentTaskbarIconRoutes(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := iconRouteFixture()
			for _, host := range []struct {
				name string
				view func(*ui.Context)
				w, h int
				side bool
			}{
				{"bottom", a.taskbarView, 368, 42, false},
				{"side", a.sideTaskbarView, 46, 368, true},
			} {
				t.Run(host.name, func(t *testing.T) {
					panel := ui.NewTester(host.view, host.w, host.h)
					if lang == "ar" {
						panel.SetDirection(ui.RightToLeft)
					}
					panel.SetPreferences(ui.Preferences{ReduceMotion: true})
					assertInstrumentRoute(t, a, panel, "instrument-taskbar-"+host.name+"-"+lang, host.side,
						"Previous", "Play/Pause", "Next", "Volume", "Settings")
				})
			}
		})
	}
}
