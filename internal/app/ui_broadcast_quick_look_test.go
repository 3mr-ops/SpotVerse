package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

func TestBroadcastQuickLookResponsive(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.pal = a.themePalette(carbonThemeID, true)
			a.homeLayout.weather = broadcastWeatherState{temp: 8.4, hasTemp: true, condition: 61}
			prefs := defaultHomeLayout().broadcast()
			prefs.Widget = broadcastWidgetQuickLook
			prefs.City = broadcastWeatherCity{Name: "Test City", Lat: 50, Lon: 10}
			if !prefs.valid() {
				t.Fatal("combined widget rejected by prefs")
			}
			for _, w := range []int{560, 255} {
				v := ui.NewTesterWith(func(c *ui.Context) { a.broadcastUtilityWidget(c, broadcastWidgetQuickLook, prefs, float32(w), 365) }, w, 370, ui.TesterOptions{Now: time.Date(2026, 1, 1, 13, 44, 59, 0, time.Local), Preferences: ui.Preferences{ReduceMotion: true}})
				if lang == "ar" {
					v.SetDirection(ui.RightToLeft)
				}
				v.Frame()
				clock, hasTime := v.Find("13:44")
				weather, hasWeather := v.Find("Test City")
				if !hasTime || !hasWeather || !v.HasText(l10n.T("Rain")) || !v.HasText("8\u00b0C") {
					t.Fatalf("missing Quick Look contents at width %d", w)
				}
				if (w < 420 && clock.Y+clock.H > weather.Y) || (w >= 420 && ((lang == "ar" && clock.X < weather.X) || (lang == "en" && clock.X > weather.X))) {
					t.Fatalf("invalid responsive layout: clock %+v weather %+v", clock, weather)
				}
				v.Advance(time.Second + time.Millisecond)
				if !v.HasText("13:45") {
					t.Fatal("combined clock did not tick")
				}
			}
		})
	}
}
