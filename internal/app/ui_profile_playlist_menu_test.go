package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestFriendPublicPlaylistRightClick(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings.Language = lang
			account := a.profile.UserID
			const person = "public-fixture-user"
			const title = "Profile playlist fixture"
			const uri = "spotify:playlist:ProfileAsk01"
			const folder = "My test playlist folder"
			a.route = route{page: pageUser, user: person}
			a.users = map[string]*spotify.UserPage{person: {ID: person, Name: "Public profile", Total: 1, Playlists: []spotify.Playlist{{ID: uri, Name: title, Owner: person}}}}
			paths := fakePlaylistFolderPaths(t)
			if _, err := changePlaylistFolderStore(paths(account), func(s *playlistFolderStore) error { return s.makeFolder(folder) }); err != nil {
				t.Fatal(err)
			}
			req := make(chan bool, 1)
			prev := followPlaylist
			t.Cleanup(func() { followPlaylist = prev })
			followPlaylist = func(user, gotURI string, save bool) error {
				req <- user == account && gotURI == uri && save
				return nil
			}
			v := ui.NewTesterWith(a.view, 1240, 880, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			open := func() {
				t.Helper()
				if err := v.RightClick(title); err != nil {
					t.Fatal(err)
				}
			}
			open()
			if err := v.ChooseMenuItem(l10n.T("Add to folder"), folder); err != nil {
				t.Fatalf("%v: %v", err, v.Menu())
			}
			v.Frame()
			f, err := readPlaylistFolderStore(paths(account))
			if err != nil || len(f.Folders) != 1 || len(f.Folders[0].Playlists) != 1 || f.Folders[0].Playlists[0].URI != uri ||
				f.Folders[0].Playlists[0].Name != title || a.isSaved(uri) || a.route.page != pageUser {
				t.Fatalf("folder shortcut changed something unexpected: %+v / %v / %+v", f, err, a.route)
			}
			select {
			case <-req:
				t.Fatal("folder action wrote to Spotify")
			default:
			}
			open()
			if err := v.ChooseMenuItem(l10n.T("Save to Library")); err != nil {
				t.Fatal(err)
			}
			v.Frame()
			select {
			case ok := <-req:
				if !ok {
					t.Fatal("wrong save action")
				}
			case <-time.After(time.Second):
				t.Fatal("missing save action")
			}
			if !a.isSaved(uri) || a.route.page != pageUser {
				t.Fatal("save opened the playlist or failed to list it")
			}
			if a.activeProfilePlaylist("wrong-user", person, uri) != nil || a.activeProfilePlaylist(account, person, "spotify:playlist:Other") != nil {
				t.Fatal("stale or foreign menu accepted")
			}
		})
	}
}
