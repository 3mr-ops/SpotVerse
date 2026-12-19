package app

import (
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestListeningCapsuleCompletedCalendarWeeks(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	// April 1 follows the DST shift; March 23-29 is a 167-hour local week.
	now := time.Date(2026, time.April, 1, 13, 0, 0, 0, loc)
	start := time.Date(2026, time.March, 30, 0, 0, 0, 0, loc)
	mark := func(days int, id string) playNote {
		return playNote{At: start.AddDate(0, 0, days), Heard: 3 * time.Minute, Track: spotify.Track{ID: id, Name: "Song " + id}}
	}
	v := listeningStatsView{history: &listeningHistory{plays: []playNote{
		mark(-22, "x"), mark(-21, "a"), mark(-19, "b"), mark(-14, "b"), mark(-7, "a"), mark(-5, "b"), mark(-1, "a"), mark(0, "never"),
	}}}
	v.calculateCapsule(now)
	c := v.capsule
	if !c.recent.dates.from.Equal(start.AddDate(0, 0, -7)) || c.recent.dates.until.Sub(c.recent.dates.from) != 167*time.Hour {
		t.Fatalf("DST calendar bounds = %+v", c.recent.dates)
	}
	if c.recent.plays != 3 || c.before.plays != 1 || c.recent.heard != 9*time.Minute || c.before.heard != 3*time.Minute || c.returned.ID != "a" {
		t.Fatalf("wrong comparison or return: %+v", c)
	}
	v.calculateCapsule(now.Add(time.Hour))
	if !v.capsule.weekStart.Equal(c.weekStart) {
		t.Fatal("cache should remain in this week")
	}
	v.history = &listeningHistory{}
	v.calculateCapsule(now)
	if v.capsule.recent.plays != 0 || v.capsule.returned.ID != "" {
		t.Fatal("new history left stale capsule data")
	}
	v.calculateCapsule(start.AddDate(0, 0, 7))
	if !v.capsule.recent.dates.from.Equal(start) {
		t.Fatal("Monday did not rotate cache")
	}
}

func TestListeningCapsuleDisclosureInEnglishAndRTL(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language = lang
			a.route = route{page: pageStats}
			v := &a.statsView
			v.history = &listeningHistory{}
			v.period = statsMonth
			width := 1300
			if lang == "ar" {
				width = 720
			}
			tt := ui.NewTester(a.view, width, 850)
			if lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			if v.capsule.history != nil {
				t.Fatal("calculated without opting in")
			}
			click(t, tt, l10n.T("Listening Time Capsule"))
			tt.Advance(time.Second)
			tt.Frame()
			a1, ok := tt.Find(l10n.T("Last full week"))
			a2, ok2 := tt.Find(l10n.T("Week before"))
			if !ok || !ok2 || !tt.HasText(l10n.T("No plays recorded in these two weeks.")) || tt.HasText(l10n.T("Back in rotation")) {
				t.Fatal("capsule did not render a truthful empty comparison")
			}
			if lang == "ar" && a2.Y <= a1.Y || lang == "en" && a2.X <= a1.X {
				t.Fatalf("unexpected responsive reading order: %v %v", a1, a2)
			}
			saveTestFrame(t, tt, "listening-capsule-"+lang+".png")
			click(t, tt, l10n.T("Back to listening stats"))
			if v.capsuleOpen || v.period != statsMonth {
				t.Fatal("return changed stats selection")
			}
		})
	}
}
