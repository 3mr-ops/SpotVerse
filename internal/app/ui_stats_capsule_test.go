package app

import (
	"fmt"
	"strings"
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

func TestListeningCapsuleChangeUsesOnlyRecordedTime(t *testing.T) {
	testLanguage(t, "en")
	week := func(plays int, heard time.Duration) capsuleWeek { return capsuleWeek{plays: plays, heard: heard} }
	for _, tc := range []struct {
		name           string
		recent, before capsuleWeek
		want           string
	}{
		{"empty", week(0, 0), week(0, 0), "No plays recorded in these two weeks."},
		{"zero-duration", week(2, 0), week(1, 0), "No listening time recorded in either week."},
		{"no-baseline", week(1, 12*time.Minute), week(0, 0), "No listening time recorded the week before."},
		{"no-current", week(0, 0), week(1, 12*time.Minute), "No listening time recorded last week."},
		{"equal-different-counts", week(8, 24*time.Minute), week(2, 24*time.Minute), "Same listening time as the week before."},
		{"more", week(1, 56*time.Minute), week(4, 32*time.Minute), "24 min more than the week before"},
		{"less", week(9, 32*time.Minute), week(3, 56*time.Minute), "24 min less than the week before"},
		{"subsecond", week(1, time.Minute+time.Millisecond), week(1, time.Minute), "Less than 1 second more than the week before"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := capsuleChange(tc.recent, tc.before); got != tc.want {
				t.Fatalf("change = %q; want %q", got, tc.want)
			}
		})
	}
}

func TestListeningCapsuleComparisonAndZeroProof(t *testing.T) {
	now := time.Date(2026, time.July, 22, 12, 0, 0, 0, time.Local)
	week, _ := statsPeriod(statsWeek, now, time.Time{}, time.Time{})
	for _, proof := range []struct {
		lang, name string
		width      int
		compact    bool
		zero       bool
	}{
		{"en", "wide-en", 1280, false, false},
		{"en", "compact-en", 650, true, false},
		{"ar", "compact-ar", 650, true, false},
		{"en", "zero-en", 650, true, true},
		{"ar", "zero-ar", 1280, false, true},
	} {
		t.Run(proof.name, func(t *testing.T) {
			testLanguage(t, proof.lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language = proof.lang
			a.route = route{page: pageStats}
			v := &a.statsView
			const returning = "Second light / ضوء ثاني"
			track := spotify.Track{ID: "capsule-return", Name: returning, Artists: []spotify.Artist{{Name: "Night Signal"}}}
			note := func(days int, elapsed time.Duration, tr spotify.Track) playNote {
				return playNote{At: week.from.AddDate(0, 0, days), Heard: elapsed, Track: tr}
			}
			plays := []playNote{note(-18, 8*time.Minute, track), note(-5, 44*time.Minute, track)}
			if proof.zero {
				plays = plays[1:]
			} else {
				other := spotify.Track{ID: "capsule-other", Name: "Other signal"}
				plays = append(plays, note(-4, 12*time.Minute, other), note(-10, 32*time.Minute, other))
			}
			v.history = &listeningHistory{plays: plays}
			v.period = statsMonth
			tt := ui.NewTesterWith(a.view, proof.width, 820, ui.TesterOptions{
				Now: now, Dark: true, Preferences: ui.Preferences{ReduceMotion: true, HighContrast: proof.name == "zero-ar"},
			})
			if proof.lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Frame()
			click(t, tt, l10n.T("Listening Time Capsule"))
			tt.Advance(time.Second)
			tt.Frame()

			change := fmt.Sprintf(l10n.T("%s more than the week before"), statsListened(24*time.Minute))
			if proof.zero {
				change = l10n.T("No listening time recorded the week before.")
			}
			changeBox, changeOK := tt.Find(change)
			lastBox, lastOK := tt.Find(l10n.T("Last full week"))
			beforeBox, beforeOK := tt.Find(l10n.T("Week before"))
			if !changeOK || !lastOK || !beforeOK || changeBox.Y >= lastBox.Y || changeBox.H == 0 ||
				proof.lang == "ar" && strings.Contains(change, "the week") {
				t.Fatalf("change is missing, unlocalized or outside the lead: %q %+v", change, changeBox)
			}
			if proof.compact && lastBox.Y >= beforeBox.Y ||
				!proof.compact && (lastBox.X > beforeBox.X) != (proof.lang == "ar") {
				t.Fatalf("periods have wrong reading order: last=%+v before=%+v", lastBox, beforeBox)
			}
			if !tt.HasText(statsDateCaption(v.capsule.recent.dates)) || !tt.HasText(statsDateCaption(v.capsule.before.dates)) {
				t.Fatal("one of the actual calendar ranges was dropped")
			}
			if proof.zero {
				if tt.HasText(l10n.T("Back in rotation")) || !tt.HasText(statsListened(0)) {
					t.Fatal("zero baseline invented a return or hid the zero duration")
				}
			} else {
				returnBox, found := tt.Find(returning)
				if !found || !tt.HasText("Night Signal") || returnBox.Y <= beforeBox.Y || returnBox.H == 0 {
					t.Fatal("genuine returning song not displayed below the comparison")
				}
			}
			if len(a.art.busy) != 0 || a.pl.Current() != nil {
				t.Fatal("capsule requested artwork or playback")
			}
			saveTestFrame(t, tt, "listening-capsule-proof-"+proof.name+".png")
			click(t, tt, l10n.T("Back to listening stats"))
			if v.capsuleOpen || v.period != statsMonth {
				t.Fatal("back changed the stats range")
			}
		})
	}
}
