package app

import (
	"bytes"
	"image/png"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestReceiptLocalRankingUsesDatesAndUniqueArtistCredits(t *testing.T) {
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	dates := statsDateRange{start, start.AddDate(0, 0, 7)}
	x := spotify.Artist{ID: "alpha", Name: "Singer A"}
	xURI := spotify.Artist{ID: "spotify:artist:alpha", Name: "Singer A"}
	y := spotify.Artist{ID: "beta", Name: "Singer B"}
	song := spotify.Track{ID: "one", Name: "Same title", Artists: []spotify.Artist{x, xURI, y}}
	other := spotify.Track{ID: "two", Name: "Same title", Artists: []spotify.Artist{x}}
	unknown := spotify.Track{ID: "hidden", Name: "", Artists: []spotify.Artist{{Name: "Without an ID"}}}
	podcast := spotify.Track{ID: "podcast", Name: "Episode", Episode: true, Artists: []spotify.Artist{y}}
	h := &listeningHistory{plays: []playNote{
		{At: start.Add(-time.Nanosecond), Heard: time.Hour, Track: song},
		{At: start, Heard: time.Minute, Track: song},
		{At: start.Add(time.Hour), Heard: time.Minute, Track: other},
		{At: dates.until.Add(-time.Second), Heard: time.Minute, Track: song},
		{At: dates.until, Heard: time.Hour, Track: other},
		{At: start, Heard: time.Minute, Track: unknown},
		{At: start, Heard: time.Hour, Track: podcast},
	}}
	if rows := receiptLocalRanks(h, dates, receiptTotals); len(rows) != 0 {
		t.Fatalf("totals unexpectedly extracted names: %v", rows)
	}
	songs := receiptLocalRanks(h, dates, receiptTracks)
	if len(songs) != 2 || songs[0].name != "Same title" || songs[0].plays != 2 || songs[1].plays != 1 || !strings.Contains(songs[0].credit, y.Name) {
		t.Fatalf("same-name IDs/boundaries not handled: %v", songs)
	}
	artists := receiptLocalRanks(h, dates, receiptArtists)
	if len(artists) != 2 || artists[0].name != x.Name || artists[0].plays != 3 || artists[1].name != y.Name || artists[1].plays != 2 {
		t.Fatalf("artist counts duplicate identities or outside window: %v", artists)
	}
	if got := receiptTidyText("  \u202eMy\tReceipt\n test\x00   ", 44); got != "My Receipt test" {
		t.Fatalf("bad title cleanup: %q", got)
	}
}

func TestListeningTimeCapsuleRetiredAndReceiptCustomizationENAR(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language = lang
			a.profile.UserID = "do-not-export-receipt-account"
			a.route = route{page: pageStats}
			s := &a.statsView
			day := time.Date(2026, 12, 5, 0, 0, 0, 0, time.Local)
			dates := statsDateRange{day, day.AddDate(0, 0, 1)}
			s.period, s.customStart, s.customEnd = statsCustom, day, day
			for i := 0; i < receiptRankingLimit+2; i++ {
				if s.history == nil {
					s.history = &listeningHistory{}
				}
				name := "Example track " + receiptPlayCount(i+1)
				s.history.plays = append(s.history.plays, playNote{At: day.Add(time.Duration(i) * time.Minute), Heard: time.Minute,
					Track: spotify.Track{ID: "private-track-" + name, Name: name, Artists: []spotify.Artist{{ID: "private-id", Name: "Example singer"}}}})
			}
			s.history.plays = append(s.history.plays, playNote{At: dates.until, Heard: time.Hour, Track: spotify.Track{ID: "out-of-period", Name: "Excluded track"}})
			view := ui.NewTester(a.view, 1120, 850)
			if lang == "ar" {
				view.SetDirection(ui.RightToLeft)
			}
			view.SetPreferences(ui.Preferences{ReduceMotion: true})
			view.Frame()
			for _, label := range []string{"Listening Time Capsule", "Back to listening stats"} {
				if view.HasText(l10n.T(label)) {
					t.Fatalf("retired Capsule still visible: %s", label)
				}
			}
			if !view.HasText(l10n.T("Copy summary")) {
				t.Fatal("ordinary Stats no longer reachable")
			}
			click(t, view, l10n.T("Listening receipt"))
			r := &s.receipt
			if !r.open || r.preview == nil || len(r.card.rows) != 0 || r.rankReady != ([2]bool{}) ||
				!view.HasText(l10n.T("Only dates, listening time and play count are included.")) {
				t.Fatal("default not private totals-only")
			}
			open := func(label, choice string) {
				t.Helper()
				item, ok := view.AccessByRole(ui.RolePopUpButton, l10n.T(label))
				if !ok || item.Offscreen {
					t.Fatalf("receipt control not accessible: %s, %+v", label, item)
				}
				view.ClickAt(item.Bounds.X+item.Bounds.W/2, item.Bounds.Y+item.Bounds.H/2)
				view.Frame()
				click(t, view, l10n.T(choice))
				view.Frame()
			}
			open("Receipt content", "Top tracks")
			if len(r.card.rows) != 5 || r.card.rankLabel != l10n.T("Top tracks") || r.rankReady != ([2]bool{true, false}) ||
				!view.HasText(l10n.T("Rankings use only the listening recorded by SpotVerse on this device.")) {
				t.Fatalf("track opt-in did not preview real local data: %+v", r.card)
			}
			open("Receipt length", "Top 10")
			if len(r.card.rows) != 10 || s.period != statsCustom || s.customEnd != day {
				t.Fatal("length changed date selection or row count")
			}
			for _, row := range r.card.rows {
				visible := row.name + row.credit + row.plays
				if strings.Contains(visible, "private-") || strings.Contains(visible, "Excluded") {
					t.Fatalf("unexpected exported field: %s", visible)
				}
			}
			open("Receipt style", "After dark")
			click(t, view, l10n.T("Receipt title"))
			view.Type("Weekend mixtape")
			view.Frame()
			if r.card.style != receiptDarkStyle || r.card.title != "Weekend mixtape" {
				t.Fatalf("style/title not previewed: %+v", r.card)
			}
			open("Receipt content", "Top artists")
			if len(r.card.rows) != 1 || r.card.rows[0].name != "Example singer" || r.card.rows[0].credit != "" {
				t.Fatalf("artist choice incorrect: %+v", r.card.rows)
			}
			open("Receipt content", "Totals only")
			if len(r.card.rows) != 0 || r.card.rankLabel != "" || r.card.height() != receiptHeight || s.receiptSaving {
				t.Fatal("turning ranked content off does not restore totals-only")
			}
			view.Key(0, ui.KeyEscape)
			view.Frame()
			if s.receipt.open || s.receipt.preview != nil || s.receipt.rankReady != ([2]bool{}) || s.receiptSaving {
				t.Fatal("closing did not discard private preview")
			}
		})
	}
}

func TestListeningReceiptRankedArtworkFitsBothStyles(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			card := makeListeningReceipt(statsDateRange{}, time.Hour, 100, lang == "ar")
			card.title = strings.Repeat("W", 34)
			ranks := make([]receiptRankedRow, 10)
			for i := range ranks {
				ranks[i] = receiptRankedRow{name: "Artist " + receiptPlayCount(i+1), credit: "A second line", plays: 100000 + i}
			}
			card.withRanking(receiptTracks, 10, ranks)
			light := card.render(1)
			card.style = receiptDarkStyle
			dark := card.render(1)
			if light.Bounds() != dark.Bounds() || card.height() <= receiptHeight || bytes.Equal(light.Pix, dark.Pix) {
				t.Fatal("night ticket is not a distinct, same-sized composition")
			}
			tester := ui.NewTester(func(c *ui.Context) { drawListeningReceipt(c, card) }, receiptWidth, card.height())
			tester.Frame()
			for _, label := range []string{card.title, card.rankLabel, card.rows[0].name, card.rows[9].name, card.scope} {
				rect, ok := tester.Find(label)
				if !ok || rect.W <= 0 || rect.H <= 0 || rect.X < 20 || rect.X+rect.W > receiptWidth-20 || rect.Y < 18 || rect.Y+rect.H > float32(card.height()-18) {
					t.Fatalf("clipped rendered ticket label %q: %v", label, rect)
				}
			}
			data, err := listeningReceiptPNG(card)
			if err != nil {
				t.Fatal(err)
			}
			pngInfo, err := png.DecodeConfig(bytes.NewReader(data))
			if err != nil || pngInfo.Width != 3*receiptWidth || pngInfo.Height != 3*card.height() {
				t.Fatalf("PNG missed preview geometry: %+v, %v", pngInfo, err)
			}
		})
	}
}
