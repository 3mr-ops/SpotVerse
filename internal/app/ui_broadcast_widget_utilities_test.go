package app

import (
	"context"
	"github.com/egoist/mygo/ui"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

type broadcastWeatherTransport func(*http.Request) (*http.Response, error)

func (f broadcastWeatherTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestBroadcastWeatherContract(t *testing.T) {
	old := broadcastWeatherClient
	t.Cleanup(func() { broadcastWeatherClient = old })
	calls := 0
	broadcastWeatherClient = &http.Client{Transport: broadcastWeatherTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		q := r.URL.Query()
		var body string
		switch r.URL.Host {
		case "geocoding-api.open-meteo.com":
			if r.URL.Scheme != "https" || q.Get("name") != "Test City" || q.Get("count") != "3" {
				t.Fatal(r.URL)
			}
			body = `{"results":[{"name":"Test City","country":"Test Country","latitude":50,"longitude":10}]}`
		case "api.open-meteo.com":
			if r.URL.Scheme != "https" || q.Get("latitude") != "50.0000" || q.Get("current") != "temperature_2m,weather_code" {
				t.Fatal(r.URL)
			}
			if calls == 2 {
				body = `{"current":{"temperature_2m":8.4,"weather_code":61}}`
			} else {
				body = `{"current":{}}`
			}
		default:
			t.Fatal(r.URL)
		}
		if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Fatal("weather sent credentials")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})}
	cities, err := broadcastFindWeatherCities(context.Background(), "Test City", "en")
	if err != nil || len(cities) != 1 || !cities[0].valid() {
		t.Fatalf("cities %+v %v", cities, err)
	}
	temp, condition, err := broadcastReadConditions(context.Background(), cities[0])
	if temp != 8.4 || condition != 61 || err != nil {
		t.Fatalf("temperature %g %v", temp, err)
	}
	if _, _, err := broadcastReadConditions(context.Background(), cities[0]); err == nil {
		t.Fatal("missing temperature accepted")
	}
	p := defaultHomeLayout().broadcast()
	p.Widget = broadcastWidgetWeather
	p.City = cities[0]
	if !p.valid() {
		t.Fatal("city cannot be saved")
	}
	p.City.Lat = 999
	if p.valid() {
		t.Fatal("invalid city accepted")
	}
}
func TestBroadcastClockTick(t *testing.T) {
	a := newTestApp()
	a.pal = a.themePalette(carbonThemeID, true)
	start := time.Date(2026, 1, 1, 13, 44, 59, 0, time.Local)
	v := ui.NewTesterWith(func(c *ui.Context) {
		a.broadcastUtilityWidget(c, broadcastWidgetClock, defaultHomeLayout().broadcast(), 220, 230)
	}, 240, 250, ui.TesterOptions{Now: start})
	v.Frame()
	if !v.HasText("13:44") {
		t.Fatal("wrong clock time")
	}
	v.Advance(time.Second + time.Millisecond)
	if !v.HasText("13:45") {
		t.Fatal("clock missed minute boundary")
	}
}
func TestFriendSavedProfileOpensExistingPage(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings.Language = lang
			a.settings.path = filepath.Join(t.TempDir(), "settings.json")
			a.route = route{page: pageFriends}
			a.settings.Friends = []friendShortcut{{ID: "profile-example", Alias: "Profile shortcut fixture"}}
			a.users = map[string]*spotify.UserPage{"profile-example": {ID: "profile-example", Name: "Public profile fixture"}}
			v := ui.NewTesterWith(a.view, 1200, 850, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			click(t, v, l10n.T("View profile")+": Profile shortcut fixture")
			if a.route.page != pageUser || a.route.user != "profile-example" || !v.HasText("Public profile fixture") {
				t.Fatalf("wrong profile: %+v", a.route)
			}
		})
	}
}
