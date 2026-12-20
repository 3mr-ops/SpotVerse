package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestListeningConsoleKeyboardAndArabic(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.volume = .5
			a.pl.Cue([]spotify.Track{{ID: "fixture-one", Name: "Fixture first"}, {ID: "second", Name: "Fixture second"}, {ID: "third", Name: "Fixture third"}, {ID: "fourth", Name: "Fixture fourth"}, {ID: "fifth", Name: "Fixture fifth"}})
			var copied string
			old := copyText
			copyText = func(s string) error { copied = s; return nil }
			defer func() { copyText = old }()
			v := ui.NewTester(a.view, 730, 660)
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			if v.HasText(l10n.T("Listening Console")) {
				t.Fatal("Console is visible by default")
			}
			v.Key(quickActionsMods, ui.KeyK)
			v.Frame()
			if lang == "ar" {
				v.Type("لوحة")
			} else {
				v.Type("listening")
			}
			v.Frame()
			v.Key(0, ui.KeyEnter)
			v.Frame()
			if !a.listeningConsole || !v.HasText("Fixture first") || !v.HasText("Fixture fourth") || v.HasText("Fixture fifth") {
				t.Fatal("missing bounded now-playing snapshot")
			}
			if copied != "" || a.pl.Playing() {
				t.Fatal("open changed playback or clipboard")
			}
			v.Key(0, ui.KeyTab)
			v.Frame()
			v.Key(0, ui.KeyEnter)
			v.Frame()
			if copied != "https://open.spotify.com/track/fixture-one" {
				t.Fatalf("keyboard did not copy current track link: %q", copied)
			}
			v.Key(0, ui.KeyTab)
			v.Frame()
			v.Key(0, ui.KeyRight)
			v.Frame()
			if (lang == "en" && (a.volume < .549 || a.volume > .551)) || (lang == "ar" && (a.volume < .449 || a.volume > .451)) {
				t.Fatalf("volume did not move five percentage points in the correct direction: %v", a.volume)
			}
			v.Key(0, ui.KeyEscape)
			v.Frame()
			if a.listeningConsole || a.pl.Playing() {
				t.Fatal("dismissal did not preserve playback")
			}
		})
	}
}

func TestListeningConsoleUpcomingUsesExactOrder(t *testing.T) {
	queue := []spotify.Track{{ID: "one"}, {ID: "two"}, {ID: "three"}, {ID: "four"}}
	got := consoleUpcoming(queue, []int{2, 0, -1, 3, 1}, 1)
	if len(got) != 2 || got[0].ID != "four" || got[1].ID != "two" {
		t.Fatalf("invalid upcoming sequence: %v", got)
	}
	if len(consoleUpcoming(queue, []int{0}, -1)) != 0 {
		t.Fatal("upcoming was inferred with no current position")
	}
}

func TestListeningConsoleReopenWithNewTrack(t *testing.T) {
	a := newTestApp()
	a.listeningConsole = true
	v := ui.NewTester(a.view, 730, 660)
	v.Frame()
	if !v.HasText(l10n.T("Nothing is playing")) {
		t.Fatal("missing empty state")
	}
	v.Key(0, ui.KeyEscape)
	v.Frame()
	a.pl.Cue([]spotify.Track{{ID: "new", Name: "Replacement fixture"}})
	a.listeningConsole = true
	v.Frame()
	if !v.HasText("Replacement fixture") || v.HasText(l10n.T("Nothing is playing")) {
		t.Fatal("reopened Console did not reflect the new track")
	}
}
