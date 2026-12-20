package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/player"
	"vinyl/internal/spotify"
)

// The editorial artist page must still support keyboard Follow, Play, and
// Radio in both layouts, and display the complete artist above their tracks.
func TestStudioPaperArtistRoute(t *testing.T) {
	for _, tc := range []struct {
		lang  string
		width int
	}{{"en", 1240}, {"ar", 795}} {
		t.Run(tc.lang, func(t *testing.T) {
			testLanguage(t, tc.lang)
			a := artistApp()
			a.settings.AppTheme, a.settings.Language = "studio-paper", tc.lang
			a.route = route{page: pageArtist, artist: easonURI}
			pg := a.artists[easonURI]
			pg.Name = "The Atlas Ensemble"
			if tc.lang == "ar" {
				pg.Name = "فرقة أطلس للموسيقى المستقلة"
			}
			pg.TopTracks[0].Name = "Fixture top track"
			pg.Verified, pg.MonthlyListeners, pg.Followers = true, 12850, 2470
			image := portraitTestApp(false).art.original
			if tc.lang == "ar" {
				pg.Avatar = image.source
				a.art.art[spotify.Sized(pg.Avatar, 600)] = image.cover
			} else {
				pg.Banner = image.source
				a.art.art[regularCoverRequest(pg.Banner, 640)] = image.cover
			}
			saves, radios := make(chan string, 1), make(chan string, 1)
			oldSave, oldRadio := saveToLibrary, radioTracks
			t.Cleanup(func() { saveToLibrary, radioTracks = oldSave, oldRadio })
			saveToLibrary = func(id string, follow bool) error {
				if follow {
					saves <- id
				}
				return nil
			}
			radioTracks = func(id string) ([]spotify.Track, error) { radios <- id; return nil, nil }
			var req player.QueueRequest
			a.pl.Control = func(kind string, arg any) bool {
				if kind == "play" {
					req = arg.(player.QueueRequest)
				}
				return true
			}
			const height = 820
			tt := ui.NewTester(a.view, tc.width, height)
			if tc.lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			saveTestFrame(t, tt, "studio-paper-artist-refined-"+tc.lang+".png")
			title, ok := tt.AccessByRole(ui.RoleHeading, pg.Name)
			if title.Level != 1 {
				t.Fatal("the complete artist name is not exposed as the page heading")
			}
			heading := title.Bounds
			top, topOK := tt.Find(pg.TopTracks[0].Name)
			if !ok || !topOK || heading.W < 110 || heading.H < 30 || heading.Y < 0 || heading.X < 0 || heading.X+heading.W > float32(tc.width) || heading.Y+heading.H >= top.Y || top.Y > 390 {
				t.Fatalf("artist header pushed the first track below the useful area: %+v %+v", heading, top)
			}
			follow := l10n.T("Follow")
			for i := 0; i < 30 && !tt.Focused(follow); i++ {
				tt.Key(0, ui.KeyTab)
			}
			if !tt.Focused(follow) {
				t.Fatal("Follow was not reachable with Tab")
			}
			tt.Key(0, ui.KeyEnter)
			if !pg.Followed {
				t.Fatal("keyboard press did not follow")
			}
			select {
			case id := <-saves:
				if id != pg.ID {
					t.Fatalf("follow requested for %q", id)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("no follow request")
			}
			click(t, tt, l10n.T("Play"))
			if len(req.Tracks) != len(pg.TopTracks) || req.Start != 0 || req.Tracks[0].ID != pg.TopTracks[0].ID || a.pl.Current() != nil {
				t.Fatalf("original top-track playback request was not preserved: %+v", req)
			}
			click(t, tt, l10n.T("Artist Radio"))
			select {
			case id := <-radios:
				if id != pg.ID {
					t.Fatalf("radio requested for %q", id)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("no radio request")
			}
		})
	}
}
