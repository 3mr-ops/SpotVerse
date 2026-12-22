package app

import (
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

func TestMenuBarPlayerItems(t *testing.T) {
	old := i18n.Locale()
	t.Cleanup(func() { i18n.SetLocaleFunc(func() string { return old }) })
	for _, locale := range []string{"en", "ar"} {
		t.Run(locale, func(t *testing.T) {
			i18n.SetLocaleFunc(func() string { return locale })
			find := func(items []*mygo.MenuItem, label string) *mygo.MenuItem {
				t.Helper()
				for _, item := range items {
					if item.Label == label {
						return item
					}
				}
				t.Fatalf("Menu label not found: %q", label)
				return nil
			}
			gotVolume := float64(-1)
			count := 0
			actions := menuBarPlayerActions{toggle: func() { count++ }, setVolume: func(v float64) { gotVolume = v }}
			idle := menuBarPlayerItems("SpotVerse", menuBarPlayerState{}, actions)
			if !find(idle, l10n.T("Play")).Disabled || !find(idle, l10n.T("Decrease volume")).Disabled || !find(idle, l10n.T("Not playing")).Disabled {
				t.Fatal("Idle state should disable playback and lower volume.")
			}
			s := menuBarPlayerState{hasTrack: true, playing: true, title: "Fixture song", artists: "Fixture artist", volume: .96}
			active := menuBarPlayerItems("SpotVerse", s, actions)
			p := find(active, l10n.T("Pause"))
			if p.Disabled || !find(active, s.title).Disabled || !find(active, s.artists).Disabled {
				t.Fatal("Playback menu should expose controls and noninteractive metadata.")
			}
			p.Click(p, nil)
			if count != 1 {
				t.Fatal("Pause did not trigger callback exactly once.")
			}
			inc := find(active, l10n.T("Increase volume"))
			inc.Click(inc, nil)
			if gotVolume != 1 {
				t.Fatalf("Increase volume: %v", gotVolume)
			}
			dec := find(active, l10n.T("Decrease volume"))
			dec.Click(dec, nil)
			if gotVolume != .91 {
				t.Fatalf("Decrease volume: %v", gotVolume)
			}
			s.playing = false
			s.volume = 1
			paused := menuBarPlayerItems("SpotVerse", s, actions)
			if find(paused, l10n.T("Play")).Disabled || !find(paused, l10n.T("Increase volume")).Disabled {
				t.Fatal("Paused or max-volume state incorrect.")
			}
			if locale == "ar" && l10n.T("Show menu bar player") == "Show menu bar player" {
				t.Fatal("Arabic menu label missing.")
			}
		})
	}
}

func TestMenuBarPlayerMetadataAndVolumeBounds(t *testing.T) {
	if got := menuBarText("hi\n\tThere"); got != "hi There" {
		t.Fatalf("unsafe whitespace: %q", got)
	}
	if got := menuBarText(strings.Repeat("\u0636", 80)); len([]rune(got)) != 62 || !strings.HasSuffix(got, "\u2026") {
		t.Fatalf("long title: %q", got)
	}
	for _, v := range []float64{math.NaN(), -1, 0, 1, 2} {
		if got := menuBarVolume(v, -1); math.IsNaN(got) || got < 0 || got > 1 {
			t.Fatalf("unclamped volume %v", got)
		}
	}
}

func TestMenuBarPlayerSettingsUIENAR(t *testing.T) {
	old := i18n.Locale()
	t.Cleanup(func() { i18n.SetLocaleFunc(func() string { return old }) })
	for _, locale := range []string{"en", "ar"} {
		t.Run(locale, func(t *testing.T) {
			i18n.SetLocaleFunc(func() string { return locale })
			a := newTestApp()
			a.settings = defaultSettings()
			view := ui.NewTester(func(c *ui.Context) { a.menuBarSettings(c, a.pal) }, 720, 280)
			if locale == "ar" {
				view.SetDirection(ui.RightToLeft)
			}
			view.Frame()
			label := l10n.T("Show menu bar player")
			if !view.HasText(l10n.T("Menu bar player")) || !view.HasText(label) {
				t.Fatal("Menu bar settings missing.")
			}
			sw, ok := view.AccessByRole(ui.RoleSwitch, label)
			if !ok {
				t.Fatal("Menu bar switch not accessible.")
			}
			view.ClickAt(sw.Bounds.X+sw.Bounds.W/2, sw.Bounds.Y+sw.Bounds.H/2)
			view.Frame()
			if !a.settings.MiniTaskbar {
				t.Fatal("Switch did not enable menu bar player.")
			}
			sw, ok = view.AccessByRole(ui.RoleSwitch, label)
			if !ok {
				t.Fatal("Menu bar switch not accessible.")
			}
			view.ClickAt(sw.Bounds.X+sw.Bounds.W/2, sw.Bounds.Y+sw.Bounds.H/2)
			view.Frame()
			if a.settings.MiniTaskbar {
				t.Fatal("Switch did not disable menu bar player.")
			}
		})
	}
}
