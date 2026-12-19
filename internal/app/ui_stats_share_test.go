package app

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestStatsCopySummaryClipboard(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			var got string
			old := copyText
			copyText = func(s string) error { got = s; return nil }
			defer func() { copyText = old }()
			a := newTestApp()
			a.route = route{page: pageStats}
			active := time.Date(2026, 12, 16, 0, 0, 0, 0, time.Local)
			v := &a.statsView
			v.period, v.customStart, v.customEnd = statsCustom, active, active
			v.history = &listeningHistory{plays: []playNote{
				{At: active.Add(time.Hour), Heard: 7 * time.Minute, Track: spotify.Track{ID: "private-track-id", Name: "Private song name", Artists: []spotify.Artist{{ID: "private-artist-id", Name: "Private artist"}}}},
				{At: active.AddDate(0, 0, 1), Heard: 19 * time.Minute, Track: spotify.Track{ID: "different-id", Name: "Outside range"}},
			}}
			tt := ui.NewTester(a.view, 1200, 820)
			if lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Frame()
			if got != "" {
				t.Fatal("automatic copy is not allowed")
			}
			if err := tt.Click(l10n.T("Copy summary")); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			rows := strings.Split(got, "\n")
			if len(rows) != 5 || rows[0] != l10n.T("Listening stats") ||
				rows[1] != statsLabel("Date range")+": "+shortDate(active, true) ||
				rows[2] != statsLabel("Time listened")+": "+statsListened(7*time.Minute) ||
				rows[3] != statsLabel("Track plays")+": 1" ||
				rows[4] != statsLabel("Album sessions")+": 0" {
				t.Fatalf("unexpected copied summary: %q", got)
			}
			for _, reject := range []string{"Private", "private-", "Outside", "19", "http"} {
				if strings.Contains(got, reject) {
					t.Fatalf("clipboard leaked %q", reject)
				}
			}
			if lang == "ar" && l10n.T("Copy summary") == "Copy summary" {
				t.Fatal("Arabic action is untranslated")
			}
			copyText = func(string) error { return fmt.Errorf("synthetic clipboard unavailable") }
			if err := tt.Click(l10n.T("Copy summary")); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !tt.HasText(l10n.T("Could not copy summary")) {
				t.Fatal("missing clipboard failure message")
			}
			v.customEnd = active.AddDate(0, 0, -1)
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleButton, l10n.T("Copy summary")); ok {
				t.Fatal("invalid range is copyable")
			}
		})
	}
}
