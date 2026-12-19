package app

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func sampleAuditPlaylist() *spotify.Playlist {
	return &spotify.Playlist{ID: "spotify:playlist:syntheticAudit", Name: "Test mix", TrackCount: 21, Tracks: []spotify.Track{
		{ID: "trackA", Name: "Same title"}, {ID: "trackB", Name: "Same title"},
		{ID: "trackA", Name: "Podcast", Episode: true}, {ID: "", Name: "Unavailable"},
		{ID: "trackA", Name: "Same title (alternate metadata)"},
		{ID: "regionA", LinkedFrom: "trackA", Name: "Same title"},
		{ID: "spotify:local:Artist:Disc:local:33", Name: "Local entry"},
		{ID: "trackA", Name: "Video", Video: true}, {ID: "spotify:track:trackB", Name: "Second identity"},
		{ID: "trackUnavailable", Name: "Known unavailable", Unplayable: true},
		{ID: "trackUnavailable", Name: "Known unavailable", Unplayable: true},
	}}
}

func TestPlaylistAuditFlagsExactLoadedPositions(t *testing.T) {
	pl := sampleAuditPlaylist()
	r := auditPlaylist(pl)
	if !r.available || r.loaded != 11 || r.total != 21 || r.identified != 7 {
		t.Fatalf("incorrect audit coverage: %+v", r)
	}
	for i, want := range [][2]int{{1, 5}, {1, 6}, {2, 9}, {10, 11}} {
		if i >= len(r.repeats) || r.repeats[i].first != want[0] || r.repeats[i].repeated != want[1] {
			t.Fatalf("positions incorrect: %+v", r.repeats)
		}
	}
	if len(r.repeats) != 4 || len(pl.Tracks) != 11 || pl.Tracks[4].Name != "Same title (alternate metadata)" {
		t.Fatal("duplicate count wrong or playlist changed")
	}
	if r := auditPlaylist(&spotify.Playlist{ID: pl.ID}); !r.available || r.identified != 0 {
		t.Fatal("empty list should be auditable but not claimed clean")
	}
	if auditPlaylist(&spotify.Playlist{ID: "spotify:album:Demo"}).available || auditPlaylist(nil).available {
		t.Fatal("audit exposed on the wrong page")
	}
}

func TestPlaylistAuditMenuAndBack(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language = lang
			pl := sampleAuditPlaylist()
			a.playlists[pl.ID] = pl
			a.route = route{page: pagePlaylist, playlist: pl.ID}
			width := 1240
			if lang == "ar" {
				width = 820
			}
			tt := ui.NewTester(a.view, width, 850)
			if lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			click(t, tt, l10n.T("More"))
			if err := tt.ChooseMenuItem(l10n.T("Find duplicates")); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			tt.Frame()
			if a.route.page != pagePlaylistAudit || !tt.HasText(fmt.Sprintf(l10n.T("Loaded entries: %d of %d"), 11, 21)) || !tt.HasText("Same title (alternate metadata)") || !tt.HasText(fmt.Sprintf(l10n.T("First: %d \u00b7 Repeat: %d"), 1, 5)) {
				t.Fatalf("audit route or data not visible: %v", a.route)
			}
			saveTestFrame(t, tt, "playlist-audit-"+lang+".png")
			h := ui.NewTester(func(c *ui.Context) { a.playlistAuditPage(c) }, width, 800)
			if lang == "ar" {
				h.SetDirection(ui.RightToLeft)
			}
			h.Frame()
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyEnter)
			h.Frame()
			if a.route.page != pagePlaylist || a.route.playlist != pl.ID || len(pl.Tracks) != 11 || a.pl.Current() != nil {
				t.Fatalf("keyboard Back changed playlist or started music: %v", a.route)
			}
		})
	}
}

func BenchmarkPlaylistAudit10000(b *testing.B) {
	pl := &spotify.Playlist{ID: "spotify:playlist:syntheticAudit"}
	for i := 0; i < 10000; i++ {
		pl.Tracks = append(pl.Tracks, spotify.Track{ID: strconv.Itoa(i % 8000), Name: "Synthetic track"})
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if r := auditPlaylist(pl); len(r.repeats) != 2000 {
			b.Fatal("wrong repeats")
		}
	}
}
