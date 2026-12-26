package app

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// The real Friends detail can attach a shared playlist exactly once to
// one's own folder, without following it or sharing the stored note.
func TestFriendDetailPlaylistFolderActionsENAR(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			picks := friendPicksFixture(t)
			folders := fakePlaylistFolderPaths(t)
			oldOpen, oldFollow := openFriendExternal, followPlaylist
			t.Cleanup(func() { openFriendExternal, followPlaylist = oldOpen, oldFollow })
			var opened []string
			var remote atomic.Int32
			openFriendExternal = func(link string) error { opened = append(opened, link); return nil }
			followPlaylist = func(_, _ string, _ bool) error {
				remote.Add(1)
				return errors.New("friend detail must not follow on Spotify")
			}

			const (
				actor  = "friend-folder-fixture-A"
				other  = "friend-folder-fixture-B"
				friend = "public-profile-id"
			)
			const (
				listID    = "SharedFixturePlaylist1"
				wrongKind = "SharedFixtureAlbum1"
				note      = "Private folder test note"
			)
			const uri = "spotify:playlist:" + listID
			const canonical = "https://open.spotify.com/playlist/" + listID
			a := newTestApp()
			a.profile.UserID = actor
			a.settings = defaultSettings()
			a.settings.Language, a.settings.GlassIntensity = lang, 0
			alias, folderName, listName := "Mira", "Weekend shelf", "Fixture mixtape"
			if lang == "ar" {
				alias, folderName, listName = "ميرا", "رف نهاية الأسبوع", "قائمة من ميرا"
			}
			a.settings.Friends = []friendShortcut{{ID: friend, Alias: alias}, {ID: "different-profile", Alias: "Another friend"}}
			a.route = route{page: pageFriends}
			a.setCachedPlaylist(uri, &spotify.Playlist{ID: uri, Name: listName})
			if _, err := changeFriendPicks(picks(actor), func(store *friendPicksStore) error {
				if err := store.add(friend, friendPick{Kind: "playlist", ID: listID, Note: note}); err != nil {
					return err
				}
				return store.add(friend, friendPick{Kind: "album", ID: wrongKind})
			}); err != nil {
				t.Fatal(err)
			}
			for _, account := range []string{actor, other} {
				if _, err := changePlaylistFolderStore(folders(account), func(s *playlistFolderStore) error {
					return s.makeFolder(folderName)
				}); err != nil {
					t.Fatal(err)
				}
			}
			otherBefore, err := os.ReadFile(folders(other))
			if err != nil {
				t.Fatal(err)
			}
			v := ui.NewTesterWith(a.view, 1040, 1000, ui.TesterOptions{
				Preferences: ui.Preferences{ReduceMotion: true}, Now: time.Unix(1_700_000_000, 0),
			})
			if lang == "ar" {
				v.SetSize(760, 1000)
				v.SetDirection(ui.RightToLeft)
			}
			click(t, v, l10n.T("Friends"))
			click(t, v, l10n.T("View friend")+": "+alias)
			if !v.HasText(l10n.T("Shared playlists")) || !v.HasText(listName) || !v.HasText(note) ||
				!v.HasText(l10n.T("Other shared links")) || v.HasText("Another friend") || a.folders.loaded ||
				len(opened) != 0 || len(a.loadingPl) != 0 || len(a.art.busy) != 0 {
				t.Fatal("opening the friend did not show a real separate, passive playlist detail")
			}
			add := l10n.T("Add to folder") + ": " + listName
			destination := l10n.T("Choose folder") + ": " + folderName
			click(t, v, add)
			if !v.Focused(destination) {
				t.Fatal("folder chooser did not focus the first real destination")
			}
			if lang == "ar" {
				v.Key(0, ui.KeyEnter)
				v.Frame()
			} else {
				click(t, v, destination)
			}
			state, err := readPlaylistFolderStore(folders(actor))
			if err != nil || len(state.Folders) != 1 || len(state.Folders[0].Playlists) != 1 ||
				state.Folders[0].Playlists[0].URI != uri || state.Folders[0].Playlists[0].Name != listName ||
				!v.HasText(l10n.T("Playlist added to folder.")) || len(a.saved) != 0 || a.pl.Current() != nil {
				t.Fatalf("local action did not attach one playlist without playback/saving: %+v / %v", state, err)
			}
			before, err := os.ReadFile(folders(actor))
			if err != nil || strings.Contains(string(before), note) || strings.Contains(string(before), friend) {
				t.Fatal("friend association or note leaked into the local folder")
			}
			click(t, v, add)
			if choice, ok := v.AccessByRole(ui.RoleButton, destination); !ok || !choice.Disabled {
				t.Fatal("the already added playlist was offered again")
			}
			click(t, v, l10n.T("Cancel"))
			if err := a.addLocalPlaylistToFolder(actor, 99999, uri); err != errFolderData {
				t.Fatalf("a missing destination accepted an add: %v", err)
			}
			click(t, v, l10n.T("Open in Spotify to save")+": "+listName)
			if len(opened) != 1 || opened[0] != canonical || len(a.saved) != 0 || remote.Load() != 0 {
				t.Fatalf("explicit Spotify handoff took an unexpected action: %v", opened)
			}

			click(t, v, l10n.T("Back to Friends"))
			v.Advance(25 * time.Millisecond)
			if !v.Focused(l10n.T("View friend") + ": " + alias) {
				t.Fatal("Back did not return focus to the same friend")
			}
			a.profile = &spotify.Profile{UserID: other}
			v.Frame()
			click(t, v, l10n.T("View friend")+": "+alias)
			if v.HasText(note) || v.HasText(listName) || !v.HasText(l10n.T("No links saved for this friend.")) {
				t.Fatal("another account inherited the friend playlist or note")
			}
			if err := a.addLocalPlaylistToFolder(actor, state.Folders[0].ID, uri); err != errFolderData {
				t.Fatalf("a stale owner accepted a folder write: %v", err)
			}
			after, err := os.ReadFile(folders(actor))
			otherAfter, errOther := os.ReadFile(folders(other))
			if err != nil || errOther != nil || !bytes.Equal(before, after) || !bytes.Equal(otherBefore, otherAfter) ||
				len(a.loadingPl) != 0 || len(a.art.busy) != 0 || remote.Load() != 0 {
				t.Fatal("duplicate, stale owner or external handoff wrote folder data or fetched metadata")
			}
		})
	}
}
