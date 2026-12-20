package app

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// The release must not present unknown dates or the length of only some of its tracks.
func TestStudioPaperReleaseOmitsUnknownFacts(t *testing.T) {
	testLanguage(t, "en")
	pl := &spotify.Playlist{Note: "2000 · EP", TrackCount: 3, Tracks: []spotify.Track{{Duration: 62000}, {Duration: 38000}}}
	if kind, facts := studioPaperReleaseFacts(pl); kind != l10n.T("EP") || !slices.Equal(facts, []string{"2000", l10n.Count("songCount", 3)}) {
		t.Fatalf("incomplete release: %s %v", kind, facts)
	}
	pl.Note = ""
	pl.TrackCount = 2
	pl.Tracks[1].Duration = 0
	if _, facts := studioPaperReleaseFacts(pl); !slices.Equal(facts, []string{l10n.Count("songCount", 2)}) {
		t.Fatalf("unknown date or duration shown: %v", facts)
	}
	pl.Tracks[1].Duration = 61000
	if _, facts := studioPaperReleaseFacts(pl); !slices.Equal(facts, []string{l10n.Count("songCount", 2), listened(123 * time.Second)}) {
		t.Fatalf("complete release: %v", facts)
	}
}

// The Studio Paper album route keeps the cover and shared library/playback
// actions usable; resizing into the fallback preserves the same track order.
func TestStudioPaperReleaseRoute(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			a := portraitTestApp(rtl)
			a.settings.AppTheme = "studio-paper"
			a.settings.Language = lang
			a.nowPlaying = false
			const album = "spotify:album:studio-release-fixture"
			art := a.art.original
			pl := &spotify.Playlist{ID: album, Name: "Little Rooms for the Night", Note: "2023 · Album", CoverURL: art.source, TrackCount: 2,
				Artists: []spotify.Artist{{ID: "fixture-paper-band", Name: "Lumen Atlas"}},
				Tracks:  []spotify.Track{{ID: "west-window", Name: "West Window", Duration: 122000}, {ID: "second-floor", Name: "Second Floor", Duration: 171000}}}
			if rtl {
				pl.Name = "غرف صغيرة لليل"
				pl.Artists[0].Name = "أطلس النور"
			}
			for i := range pl.Tracks {
				pl.Tracks[i].Album = spotify.Album{ID: pl.ID, Name: pl.Name, PicURL: art.source}
				pl.Tracks[i].Artists = pl.Artists
			}
			for _, px := range []int{48, 64, 96, 128, 192, 256, 320, 400, 480, 600, 640} {
				a.art.art[regularCoverRequest(pl.CoverURL, px)] = art.cover
			}
			for _, px := range []int{800, 1024, 1400, 1800, 2304} {
				a.art.art[spotify.OriginalCover(pl.CoverURL, px)] = art.cover
			}
			a.playlists[album] = pl
			a.route = route{page: pagePlaylist, playlist: album}
			a.playingFrom = album
			a.pl.Cue(pl.Tracks)
			a.pl.AttachFixtureOutput(&findTestOutput{})
			oldSave := saveToLibrary
			t.Cleanup(func() { saveToLibrary = oldSave })
			calls := make(chan string, 1)
			saveToLibrary = func(id string, b bool) error {
				if b {
					calls <- id
				}
				return nil
			}
			tt := ui.NewTester(a.view, 1240, 805)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			saveTestFrame(t, tt, "studio-paper-release-refined-"+lang+".png")
			cover, ok := tt.Find(l10n.T("Enlarge cover art"))
			title, titleOK := tt.AccessByRole(ui.RoleHeading, pl.Name)
			name := title.Bounds
			if !ok || !titleOK || cover.W < 210 || cover.H < 210 || name.H < 40 ||
				(!rtl && cover.X+cover.W > name.X) || (rtl && name.X+name.W > cover.X+1) {
				t.Fatalf("art/title geometry: %+v %+v", cover, name)
			}
			if tt.HasText(l10n.T("Streams")) {
				t.Fatal("optional stream figures should not leave a blank labeled column")
			}
			header, ok := tt.AccessByRole(ui.RoleColumnHeader, l10n.T("Duration"))
			first, _ := tt.Find(pl.Tracks[0].Name)
			if !ok || first.Y <= header.Bounds.Y || first.Y > 375 {
				t.Fatalf("tracks were hidden behind the header: %+v %+v", header.Bounds, first)
			}
			if !tt.HasText("2023") || !tt.HasText(listened(293*time.Second)) {
				t.Fatal("known release facts missing")
			}
			tracksInOrder := func() {
				t.Helper()
				first, ok1 := tt.Find(pl.Tracks[0].Name)
				second, ok2 := tt.Find(pl.Tracks[1].Name)
				if !ok1 || !ok2 || first.Y >= second.Y {
					t.Fatalf("track order changed: %+v %+v", first, second)
				}
			}
			tracksInOrder()
			click(t, tt, l10n.T("Pause"))
			if a.pl.Playing() || a.activeCollectionURI() != album {
				t.Fatal("did not pause the album in place")
			}
			click(t, tt, l10n.T("Save"))
			select {
			case saved := <-calls:
				if saved != album || !a.isSaved(album) {
					t.Fatal("Save applied to the wrong record")
				}
			case <-time.After(2 * time.Second):
				t.Fatal("Save was not called")
			}
			click(t, tt, l10n.T("Enlarge cover art"))
			if !a.coverPreview.open || a.coverPreview.cover != pl.CoverURL {
				t.Fatal("cover did not open the original preview")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)
			tt.Frame()
			if a.coverPreview.open {
				t.Fatal("Escape should close the cover")
			}
			tt.SetSize(850, 805)
			tt.Frame()
			tracksInOrder()
			if !tt.HasText("2023") {
				t.Fatal("compact header lost release metadata")
			}
			saveTestFrame(t, tt, "studio-paper-release-compact-"+lang+".png")
			tt.SetSize(700, 805)
			tt.Frame()
			if tt.HasText("2023") {
				t.Fatal("wide cover header did not fall back below its usable width")
			}
			click(t, tt, l10n.T("Play"))
			if !a.pl.Playing() || a.activeCollectionURI() != album {
				t.Fatal("narrow fallback did not resume the album")
			}
		})
	}
}
