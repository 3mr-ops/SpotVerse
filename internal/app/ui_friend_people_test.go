package app

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestFriendsPeopleAndDirectPlaylistENAR(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			paths := friendPicksFixture(t)
			oldOpen, oldProfile, oldFollow := openFriendExternal, userProfile, followPlaylist
			oldListenPath := friendListenLinksPath
			t.Cleanup(func() {
				openFriendExternal, userProfile, followPlaylist = oldOpen, oldProfile, oldFollow
				friendListenLinksPath = oldListenPath
			})
			root := t.TempDir()
			friendListenLinksPath = func(account string) (string, error) {
				return filepath.Join(root, friendPicksFilename(account)+".listen"), nil
			}
			var network atomic.Int32
			var opens []string
			openFriendExternal = func(url string) error { opens = append(opens, url); return nil }
			userProfile = func(string) (*spotify.UserPage, error) {
				network.Add(1)
				return nil, errors.New("profile lookup must not happen from Friends")
			}
			followPlaylist = func(_, _ string, _ bool) error {
				network.Add(1)
				return errors.New("Friends must not alter remote following")
			}
			const (
				account     = "fixture-friend-owner"
				friend      = "mira-user"
				creator     = "sam-user"
				unknown     = "unloaded-friend"
				knownID     = "FixtureKnownMix"
				directID    = "FixtureDirectMix"
				forged      = "FixtureWrongOwner"
				avatar      = "https://i.scdn.co/image/SpotVerseSyntheticFriendAvatar"
				wrongAvatar = "https://unrelated.invalid/FixtureImage"
			)
			alias, name, candidate, knownName := "Mira", "Mira Morris", "Sam Lake", "Sunset collection"
			if lang == "ar" {
				alias, name, candidate, knownName = "ميرا", "ميرا صالح", "سامر ناصر", "مجموعة الغروب"
			}
			a := newTestApp()
			a.profile.UserID = account
			a.settings = defaultSettings()
			a.settings.Language = lang
			a.settings.path = filepath.Join(root, "preview-settings.json")
			a.settings.Friends = []friendShortcut{{ID: friend, Alias: alias}, {ID: unknown}}
			a.route = route{page: pageFriends}

			square := image.NewRGBA(image.Rect(0, 0, 40, 40))
			for y := 0; y < 40; y++ {
				for x := 0; x < 40; x++ {
					square.SetRGBA(x, y, color.RGBA{R: 72, G: 189, B: 231, A: 255})
				}
			}
			bmp := ui.NewBitmap(square)
			a.art.art[spotify.Sized(avatar, 540)] = &artwork{bmp: bmp}
			a.art.art[wrongAvatar] = &artwork{bmp: bmp}
			blockThemeFixtureArtwork(a)
			byMira := spotify.Playlist{ID: "spotify:playlist:" + knownID, Name: knownName, Owner: friend}
			byMira.Creator.Nickname = name
			bySam := spotify.Playlist{ID: "spotify:playlist:FixtureSamMix", Name: "Sam playlist", Owner: creator}
			bySam.Creator.Nickname = candidate
			badOwner := spotify.Playlist{ID: "spotify:playlist:" + forged, Name: "Unrelated owner playlist", Owner: "somebody-else"}
			a.setLibrarySaved([]spotify.Playlist{byMira, bySam})
			a.users = map[string]*spotify.UserPage{
				friend:  {ID: friend, Name: name, Image: avatar, Playlists: []spotify.Playlist{byMira, badOwner}},
				unknown: {ID: "wrong-cached-profile", Name: "Wrong cached profile", Image: wrongAvatar},
			}

			v := ui.NewTesterWith(a.view, 1360, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}, Now: time.Unix(1_700_000_000, 0)})
			if lang == "ar" {
				v.SetSize(950, 1000)
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			find := func(role ui.Role, label string) ui.AccessInfo {
				t.Helper()
				el, ok := v.AccessByRole(role, label)
				if !ok || el.Offscreen || el.Bounds.W < 2 || el.Bounds.H < 2 {
					t.Fatalf("%q was not visible in role %v: %+v", label, role, el)
				}
				return el
			}
			picture := l10n.T("Profile picture") + ": " + alias
			image := find(ui.RoleImage, picture).Bounds
			display := find(ui.RoleText, name).Bounds
			if !v.HasText("@"+friend) || !v.HasText("@"+unknown) || v.HasText("Wrong cached profile") ||
				!v.HasText(l10n.T("Creators from saved playlists")) || !v.HasText(candidate) ||
				(!strings.EqualFold(lang, "ar") && image.X >= display.X) || (lang == "ar" && image.X <= display.X) ||
				network.Load() != 0 || len(a.art.busy) != 0 || a.cachedFriendAvatar(wrongAvatar) != nil {
				t.Fatal("profile details mixed a wrong account, hid the source distinction, did not mirror or requested media")
			}
			pixel := v.Image().RGBAAt(int(image.X+image.W/2), int(image.Y+image.H/2))
			if pixel.B < 180 || pixel.G < 145 {
				t.Fatalf("cached profile picture was not actually painted: %v", pixel)
			}
			saveTestFrame(t, v, "friends-people-loaded-"+lang+".png")
			click(t, v, l10n.T("Friends"))
			click(t, v, l10n.T("Open my Spotify profile"))
			if len(opens) != 1 || opens[0] != "https://open.spotify.com/user/"+account {
				t.Fatalf("explicit Spotify profile did not use the official account URL: %v", opens)
			}
			click(t, v, l10n.T("Add to Friends")+": "+candidate)
			if !a.isSavedFriend(creator) || len(a.settings.Friends) != 3 || network.Load() != 0 ||
				len(opens) != 1 || !v.HasText("@"+creator) {
				t.Fatal("choosing a known playlist creator did not keep a real local profile shortcut")
			}

			add := l10n.T("Add friend playlist")
			field := l10n.T("Spotify playlist link or URI")
			save := l10n.T("Save playlist to Friends")
			click(t, v, add+": "+alias)
			if !v.Focused(field) || !v.HasText(l10n.T("Known playlists by this person")) ||
				!v.HasText(knownName) || v.HasText("Unrelated owner playlist") {
				t.Fatal("quick add did not present a focused playlist-only form and exact known ownership")
			}
			v.Type("https://open.spotify.com/album/FixtureAlbum")
			click(t, v, save)
			if !v.HasText(l10n.T("Use an official Spotify playlist link or URI.")) {
				t.Fatal("playlist-only form accepted an album")
			}
			if _, err := os.Stat(paths(account)); !os.IsNotExist(err) {
				t.Fatal("invalid input wrote shared picks")
			}
			click(t, v, field)
			v.Key(ui.Cmd, ui.KeyA)
			v.Type("https://open.spotify.com/playlist/" + directID + "?si=do-not-retain")
			if lang == "ar" {
				v.Key(0, ui.KeyEnter)
				v.Frame()
			} else {
				click(t, v, save)
			}
			if !v.HasText(l10n.T("Playlist added to Friends.")) || !v.HasText(directID) {
				t.Fatal("valid URL did not become an immediately visible local pick")
			}
			click(t, v, save+": "+knownName)
			if v.HasText(l10n.T("Known playlists by this person")) || !v.HasText(knownName) {
				t.Fatal("known owner playlist remained offered after a local save")
			}
			stored, err := readFriendPicks(paths(account))
			if err != nil || len(stored.Friends[friend]) != 2 || stored.Friends[friend][0].ID != knownID ||
				stored.Friends[friend][1].ID != directID {
				t.Fatalf("unexpected local picks data: %+v / %v", stored, err)
			}
			raw, err := os.ReadFile(paths(account))
			if err != nil || strings.Contains(string(raw), "do-not-retain") || strings.Contains(string(raw), account) ||
				strings.Contains(string(raw), forged) || a.pl.Current() != nil || len(a.saved) != 2 || network.Load() != 0 {
				t.Fatal("direct/known save leaked URL data, touched remote account or altered the library")
			}
			saveTestFrame(t, v, "friends-playlists-added-"+lang+".png")
			click(t, v, l10n.T("Open in Spotify to save")+": "+knownName)
			if len(opens) != 2 || opens[1] != "https://open.spotify.com/playlist/"+knownID || network.Load() != 0 {
				t.Fatal("explicit external playlist handoff did not stay canonical")
			}
			click(t, v, l10n.T("Back to Friends"))
			v.Advance(25 * time.Millisecond)
			if !v.Focused(l10n.T("View friend") + ": " + alias) {
				t.Fatal("Back did not restore the saved profile's keyboard focus")
			}

			a.profile = &spotify.Profile{UserID: "different-fixture-account"}
			a.resetLibraryCollections()
			v.Frame()
			click(t, v, add+": "+alias)
			if v.HasText(directID) || !v.Focused(field) {
				t.Fatal("another account inherited local shared picks")
			}
			if _, err := os.Stat(paths(a.profile.UserID)); !os.IsNotExist(err) {
				t.Fatal("opening an empty friend's form wrote local state")
			}
			after, err := os.ReadFile(paths(account))
			if err != nil || !bytes.Equal(raw, after) || len(a.art.busy) != 0 || network.Load() != 0 {
				t.Fatal("account switch modified old picks or contacted a provider")
			}
			v.Advance(500 * time.Millisecond)
		})
	}
}

func TestFriendsPlaylistChoicesFailClosedWithoutLocalStore(t *testing.T) {
	testLanguage(t, "en")
	path := friendPicksFixture(t)
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.Friends = []friendShortcut{{ID: "local-friend"}}
	a.route = route{page: pageFriends}
	disk := []byte("{")
	if err := os.WriteFile(path(a.profile.UserID), disk, 0600); err != nil {
		t.Fatal(err)
	}
	a.loadFriendPicks("local-friend")
	v := ui.NewTester(a.view, 1000, 850)
	v.SetPreferences(ui.Preferences{ReduceMotion: true})
	v.Frame()
	if !v.HasText(l10n.T("Could not open shared picks. Your saved data was kept.")) ||
		v.HasText(l10n.T("Add friend playlist")) ||
		a.saveFriendPlaylist("local-friend", "spotify:playlist:Fake", false) {
		t.Fatal("a corrupt local friend store still exposed a writable playlist action")
	}
	raw, err := os.ReadFile(path(a.profile.UserID))
	if err != nil || !bytes.Equal(disk, raw) {
		t.Fatal("corrupt store was overwritten")
	}
}
