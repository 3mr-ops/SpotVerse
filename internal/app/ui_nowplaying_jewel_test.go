package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func jewelFixture(ar bool) (*app, []spotify.Track) {
	a := portraitTestApp(ar)
	a.npOpen, a.npChangedAt = true, time.Time{}
	a.settings.LyricsLanguage, a.settings.Fog, a.settings.Smoke = "off", false, false
	a.settings.LyricsTheme = "cover"
	album := spotify.Album{ID: "spotify:album:1234567890123456789012", Name: "Blue Hours", PicURL: a.pl.Current().Album.PicURL}
	if ar {
		album.Name = "ساعات زرقاء"
	}
	artists := []spotify.Artist{{Name: "Studio North"}}
	songs := make([]spotify.Track, 12)
	for i := range songs {
		name := fmt.Sprintf("Chapter %02d", i+1)
		if ar {
			name = fmt.Sprintf("الفصل %02d", i+1)
		}
		songs[i] = spotify.Track{ID: fmt.Sprintf("jewel-%d", i), Name: name, Album: album, Artists: artists, Duration: 180000 + int64(i)*1000}
	}
	a.pl.Cue(songs[:3])
	a.playlists[album.ID] = &spotify.Playlist{ID: album.ID, Name: album.Name, Tracks: songs, Artists: artists}
	return a, songs
}

// The real selector opens an accessible jewel case, its track rows invoke
// the actual queue jump, and changing tabs does not change the visualizer.
func TestJewelCasePreviewGalleryAndPlayback(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a, songs := jewelFixture(lang == "ar")
			a.settings.AppTheme = "material-dark"
			tt := ui.NewTester(a.view, 1440, 840)
			if lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
				tt.SetTitleBar(ui.TitleBar{Left: 138})
			} else {
				tt.SetTitleBar(ui.TitleBar{Right: 138})
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Move(700, 300)
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			click(t, tt, l10n.T("Visualizer"))
			click(t, tt, l10n.T("CD case (experimental)"))
			tt.Advance(time.Second)
			tt.Frame()
			if !a.jewelCaseActive(1440, 840) || a.settings.AppTheme != "material-dark" {
				t.Fatal("experimental visualizer did not activate independently of app theme")
			}
			book := a.jewelBook(a.pl.Current())
			if len(book.tracks) != 12 || book.active != 0 || book.collection == nil {
				t.Fatalf("album not shown in full: %+v", book)
			}
			caseBounds, ok := tt.Find(l10n.T("CD case"))
			artBounds, artOK := tt.Find(l10n.T("Album cover"))
			playBounds, playOK := tt.Find(l10n.T("Play/Pause"))
			if !ok || !artOK || !playOK || caseBounds.W < 500 || artBounds.W < 230 || caseBounds.Y < 0 || caseBounds.X < 0 || caseBounds.X+caseBounds.W > 1441 || playBounds.Y+playBounds.H > 841 {
				t.Fatalf("case or controls clipped: %+v %+v %+v", caseBounds, artBounds, playBounds)
			}
			// Route clicks through the existing control interface, without
			// invoking real Spotify credentials, audio, or network.
			var jump = -1
			a.pl.Control = func(kind string, value any) bool {
				if kind == "jump" {
					jump = value.(int)
				}
				return true
			}
			click(t, tt, songs[1].Name)
			if jump != 1 {
				t.Fatalf("track click jumped to queue index %d", jump)
			}
			click(t, tt, l10n.T("List"))
			tt.Advance(time.Second)
			tt.Frame()
			if a.npPane != paneQueue || !a.jewelCaseActive(1440, 840) {
				t.Fatal("queue tab left jewel case")
			}
			saveTestFrame(t, tt, "jewel-case-queue-"+lang+".png")
			tt.SetSize(900, 620)
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			if a.jewelCaseActive(900, 620) || a.settings.LyricsVisualizer != jewelCaseMode {
				t.Fatal("compact fallback lost visualizer selection")
			}
			if _, ok := tt.Find(l10n.T("Play/Pause")); !ok {
				t.Fatal("compact fallback lost transport")
			}
		})
	}
}

// A partial collection never claims to be the full album, and selecting a
// matching row is mapped to the original queue, not its filtered index.
func TestJewelCasePartialQueue(t *testing.T) {
	a, songs := jewelFixture(false)
	delete(a.playlists, songs[0].Album.ID)
	other := songs[5]
	other.Album.ID = "spotify:album:2222222222222222222222"
	a.pl.Cue([]spotify.Track{songs[0], other, songs[2]})
	book := a.jewelBook(a.pl.Current())
	if book.collection != nil || len(book.tracks) != 2 || book.active != 0 || book.queueIndices[1] != 2 {
		t.Fatalf("incorrect subset %+v", book)
	}
	var jump = -1
	a.pl.Control = func(kind string, value any) bool {
		if kind == "jump" {
			jump = value.(int)
		}
		return true
	}
	a.jewelPlayTrack(book, 1)
	if jump != 2 {
		t.Fatalf("subset click jumped to %d", jump)
	}
}

// A paused, settled experiment must not request animation frames.
func TestJewelCasePausedIdleAndMotionPreference(t *testing.T) {
	a, _ := jewelFixture(false)
	a.settings.LyricsVisualizer = jewelCaseMode
	a.npPane = paneQueue
	tt := ui.NewTester(a.view, 1440, 840)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true, HighContrast: true})
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	tt.Frame()
	saveTestFrame(t, tt, "jewel-case-high-contrast.png")
	if !a.jewelCaseActive(1440, 840) || tt.FramePending() {
		t.Fatal("paused high contrast jewel case did not settle")
	}
}
