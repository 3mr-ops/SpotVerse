package app

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestFolderPlaylistLinkParsesExactCanonicalPlaylist(t *testing.T) {
	const uri = "spotify:playlist:PubList17"
	for _, tc := range []struct{ raw, want string }{
		{uri, uri},
		{"  " + uri + "\n", uri},
		{"https://open.spotify.com/playlist/PubList17?si=discard#share", uri},
		{"https://OPEN.SPOTIFY.COM/intl-de/playlist/PubList17/", uri},
		{"http://open.spotify.com/playlist/PubList17", ""},
		{"https://open.spotify.com:443/playlist/PubList17", ""},
		{"https://open.spotify.com.attacker.invalid/playlist/PubList17", ""},
		{"https://open.spotify.com@attacker.invalid/playlist/PubList17", ""},
		{"https://name@open.spotify.com/playlist/PubList17", ""},
		{"https://spotify.link/redirect", ""},
		{"https://open.spotify.com/playlist/Pub%2FList17", ""},
		{"https://open.spotify.com/playlist/Pub%20List17", ""},
		{"https://open.spotify.com/playlist/PubList17/tracks", ""},
		{"https://open.spotify.com/album/PubList17", ""},
		{"spotify:track:PubList17", ""},
		{"spotify:playlist:bad_name", ""},
		{"spotify:playlist:PubList17?si=discard", ""},
		{"spotify:playlist:" + strings.Repeat("x", 65), ""},
		{"", ""},
	} {
		if got := folderPlaylistLink(tc.raw); got != tc.want {
			t.Errorf("canonical link for %q = %q; want %q", tc.raw, got, tc.want)
		}
	}
}

func TestFolderPlaylistLinkLocalOnlyKeyboardAndNormalOpen(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			paths := fakePlaylistFolderPaths(t)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language = lang
			owner := a.profile.UserID
			const uri = "spotify:playlist:UnseenPublic82"
			const saved = "spotify:playlist:SavedFromElsewhere"
			const visited = "spotify:playlist:AlreadyVisited"
			const customLink = "https://open.spotify.com/intl-de/playlist/UnseenPublic82?si=discard"
			name, followedName, visitedName := "Weekend listening", "Followed elsewhere", "Public playlist from search"
			if lang == "ar" {
				name, followedName, visitedName = "موسيقى العطلة", "قائمة أتابعها", "قائمة من البحث"
			}
			storePath := paths(owner)
			if _, err := changePlaylistFolderStore(storePath, func(s *playlistFolderStore) error {
				return s.makeFolder(name)
			}); err != nil {
				t.Fatal(err)
			}
			var alreadySaved = spotify.Playlist{ID: saved, Name: followedName, Owner: "not-current-user"}
			a.setLibrarySaved([]spotify.Playlist{alreadySaved})
			a.setCachedPlaylist(visited, &spotify.Playlist{ID: visited, Name: visitedName, Owner: "another-creator"})
			a.show(route{page: pagePlaylistFolders, folderID: 1, folderAccount: owner})
			v := ui.NewTesterWith(a.view, 680, 850, ui.TesterOptions{
				Dark: true, Preferences: ui.Preferences{ReduceMotion: true, HighContrast: lang == "ar"},
			})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			click(t, v, l10n.T("Add playlists"))
			if !v.HasText(followedName) || !v.HasText(visitedName) {
				t.Fatal("folder picker lost non-owned followed or visited choices")
			}
			label := l10n.T("Add by link")
			for i := 0; i < 22 && !v.Focused(label); i++ {
				v.Key(0, ui.KeyTab)
				v.Frame()
			}
			if !v.Focused(label) {
				t.Fatal("keyboard did not reach Add by link")
			}
			v.Key(0, ui.KeyEnter)
			v.Frame()
			field := l10n.T("Spotify playlist link or URI")
			if !v.Focused(field) {
				t.Fatal("link field did not take focus")
			}
			v.Type("https://open.spotify.com.attacker.invalid/playlist/UnseenPublic82")
			v.Key(0, ui.KeyEnter)
			v.Frame()
			if !v.HasText(l10n.T("Use an official Spotify playlist link or URI.")) || len(a.folders.store.folder(1).Playlists) != 0 {
				t.Fatal("foreign URL was not rejected without mutation")
			}
			v.SetClipboard(customLink)
			v.Key(ui.Cmd, ui.KeyA)
			v.Key(ui.Cmd, ui.KeyV)
			v.Frame()
			saveTestFrame(t, v, "folder-paste-link-"+lang+".png")
			v.Key(0, ui.KeyEnter)
			v.Frame()
			v.Frame()
			f := a.folders.store.folder(1)
			if len(f.Playlists) != 1 || f.Playlists[0].URI != uri || f.Playlists[0].Name != "" ||
				len(a.loadingPl) != 0 || a.playlists[uri] != nil || len(a.art.busy) != 0 || a.pl.Current() != nil {
				t.Fatalf("local add guessed at the playlist, fetched it or saved the wrong ID: %+v", f.Playlists)
			}
			raw, err := os.ReadFile(storePath)
			if err != nil || !bytes.Contains(raw, []byte(uri)) || bytes.Contains(raw, []byte("si=discard")) {
				t.Fatal("bookmark did not persist only its canonical URI", err)
			}
			open := l10n.T("Open playlist") + ": " + l10n.T("Playlist")
			if !v.Focused(open) {
				t.Fatal("saving did not move focus to the actual new bookmark")
			}
			click(t, v, l10n.T("Add playlists"))
			click(t, v, label)
			v.Type(uri)
			v.Key(0, ui.KeyEnter)
			v.Frame()
			after, err := os.ReadFile(storePath)
			if err != nil || !bytes.Equal(raw, after) || !v.HasText(l10n.T("This playlist is already in this folder.")) {
				t.Fatal("equivalent link was duplicated or changed persisted data", err)
			}
			v.Key(0, ui.KeyEscape)
			v.Advance(60 * time.Millisecond)
			v.Frame()
			if a.folders.link.open || !v.Focused(label) {
				t.Fatalf("Escape did not return to the same picker control: form=%v picker=%v focused=%v", a.folders.link.open, a.folders.picker, v.Focused(label))
			}
			click(t, v, l10n.T("Done adding"))

			// A pending normal detail request keeps the fixture from ever
			// contacting Spotify. Deliver its ordinary unavailable result.
			a.loadingPl[uri] = true
			click(t, v, open)
			if a.route.page != pagePlaylist || a.route.playlist != uri || !a.loadingPl[uri] {
				t.Fatalf("bookmark did not open the normal exact playlist route: %+v", a.route)
			}
			a.receivePlaylist(uri, nil, spotify.ErrNotFound, false, time.Now())
			v.Frame()
			if !v.HasText(l10n.T("Could not load the playlist")) || !folderHasMember(a.folders.store.folder(1), uri) {
				t.Fatal("unavailable playlist did not retain its bookmark and normal error")
			}
			a.back()
			v.Frame()

			// A later normal response may fill the real name in memory, not
			// rewrite the locally saved link or require new permissions.
			a.receivePlaylist(uri, &spotify.Playlist{ID: uri, Name: "Night train", Owner: "the-public-creator"}, nil, false, time.Now())
			v.Frame()
			if !v.HasText("Night train") || len(a.loadingPl) != 0 || a.pl.Current() != nil {
				t.Fatal("ordinary playlist metadata arrival was not reflected in the folder")
			}
			after, err = os.ReadFile(storePath)
			if err != nil || !bytes.Equal(raw, after) {
				t.Fatal("displaying real metadata rewrote the bookmark", err)
			}

			a.folders.picker, a.folders.link.open = true, true
			a.profile.UserID = "another-fixture-owner"
			if a.addFolderPlaylistLink(owner, 1, saved) {
				t.Fatal("stale folder accepted input from a switched account")
			}
			if _, err := os.Stat(paths(a.profile.UserID)); !os.IsNotExist(err) {
				t.Fatalf("stale interaction created a different account's folder file: %v", err)
			}
		})
	}
}

func TestFolderPlaylistLinkSpaceDoesNotTogglePlayback(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			paths := fakePlaylistFolderPaths(t)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language = lang
			owner := a.profile.UserID
			if _, err := changePlaylistFolderStore(paths(owner), func(s *playlistFolderStore) error {
				return s.makeFolder("Keyboard focus fixture")
			}); err != nil {
				t.Fatal(err)
			}
			a.pl.Cue([]spotify.Track{{ID: "playing-fixture", Name: "Fixture audio", Duration: 200000}})
			a.pl.SetLyrics(nil)
			a.pl.AttachFixtureOutput(thumbTestOutput{})
			a.show(route{page: pagePlaylistFolders, folderID: 1, folderAccount: owner})
			v := ui.NewTester(a.view, 680, 850)
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			v.Frame()
			click(t, v, l10n.T("Add playlists"))
			click(t, v, l10n.T("Add by link"))
			field := l10n.T("Spotify playlist link or URI")
			if !v.Focused(field) || !a.pl.Playing() {
				t.Fatal("fixture needs a focused URL field and playing transport")
			}
			v.Key(0, ui.KeySpace)
			v.Frame()
			if !a.pl.Playing() || !v.Focused(field) {
				t.Fatal("writing a space in the URL field changed playback or focus")
			}
			v.Key(0, ui.KeyEscape)
			v.Frame()
			click(t, v, l10n.T("Done adding"))
			a.route = route{page: pageHome}
			a.homeSections = testSections(1)
			v.Frame()
			v.Key(0, ui.KeySpace)
			v.Frame()
			if a.pl.Playing() {
				t.Fatal("normal global Space stopped working outside the URL field")
			}
		})
	}
}
