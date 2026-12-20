package app

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func friendPicksFixture(t *testing.T) func(string) string {
	t.Helper()
	root := t.TempDir()
	path := func(account string) string { return filepath.Join(root, friendPicksFilename(account)) }
	orig := friendPicksPath
	friendPicksPath = func(account string) (string, error) {
		if account == "" {
			t.Fatal("signed-out Friend Picks tried opening a store")
		}
		return path(account), nil
	}
	t.Cleanup(func() { friendPicksPath = orig })
	return path
}

func TestFriendPicksLinkValidationAndRoutes(t *testing.T) {
	for _, test := range []struct {
		raw, kind, id string
		want          route
	}{
		{" https://open.spotify.com/track/Env123?si=discard#next ", "track", "Env123", route{page: pageTrack, track: "Env123"}},
		{"https://open.spotify.com/intl-ar/album/Preview0001/", "album", "Preview0001", route{page: pagePlaylist, playlist: "spotify:album:Preview0001"}},
		{"https://OPEN.SPOTIFY.COM/playlist/playlistAlpha", "playlist", "playlistAlpha", route{page: pagePlaylist, playlist: "spotify:playlist:playlistAlpha"}},
	} {
		pick := parseFriendPick(test.raw)
		dest, valid := pick.destination()
		if pick.Kind != test.kind || pick.ID != test.id || pick.url() != "https://open.spotify.com/"+test.kind+"/"+test.id ||
			!valid || dest != test.want {
			t.Fatalf("bad route or canonical URL for %q: %+v %+v", test.raw, pick, dest)
		}
	}
	for _, raw := range []string{
		"https://open.spotify.com/user/a", "https://open.spotify.com/track/a%2Fb",
		"https://open.spotify.com/track/..", "https://open.spotify.com/track/abc//",
		"http://open.spotify.com/track/abc", "https://open.spotify.com:443/track/abc",
		"https://open.spotify.com@external.test/track/abc", "https://open.spotify.com.evil.test/track/abc",
		"https://spotify.link/redirect", "spotify:track:abc", "https://open.spotify.com/track/abc_def",
	} {
		if pick := parseFriendPick(raw); pick.valid() || pick.url() != "" {
			t.Fatalf("accepted noncanonical source %q", raw)
		}
	}
}

func TestFriendPicksWorkflowEnglishArabic(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			path := friendPicksFixture(t)
			origOpen, origCopy := openFriendExternal, copyText
			t.Cleanup(func() { openFriendExternal, copyText = origOpen, origCopy })
			var opened, copied []string
			openFriendExternal = func(link string) error { opened = append(opened, link); return nil }
			copyText = func(link string) error { copied = append(copied, link); return nil }
			a := newTestApp()
			a.profile.UserID = "friend-picks-fixture-A"
			a.settings = defaultSettings()
			a.settings.Language = lang
			name, note := "Mira", "Listen to the bridge"
			if lang == "ar" {
				name, note = "ميرا", "اسمع المقطع الأخير"
			}
			a.settings.Friends = []friendShortcut{{ID: "savedFriend1", Alias: name}, {ID: "otherFriend2", Alias: "Other"}}
			const song = "TestSong123"
			const album = "SpotAlbum123"
			const canonical = "https://open.spotify.com/track/" + song
			a.tracks = map[string]*spotify.TrackPage{song: {Track: spotify.Track{ID: song, Name: "Cached song title"}}}
			a.credits = map[string]*spotify.Credits{song: {}}
			w := 1230
			if lang == "ar" {
				w = 845
			}
			tt := ui.NewTester(a.view, w, 960)
			if lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			click(t, tt, l10n.T("Friends"))
			tt.Advance(time.Second)
			click(t, tt, l10n.T("Shared picks")+": "+name)
			if !tt.HasText(l10n.T("No links saved for this friend.")) {
				t.Fatal("separate friend shelf was not visible")
			}
			if _, err := os.Stat(path(a.profile.UserID)); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("opening wrote a store")
			}
			click(t, tt, l10n.T("Spotify track, album or playlist link"))
			tt.Type(canonical + "?si=secret-token")
			click(t, tt, l10n.T("Note (optional)"))
			tt.Type(note)
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			rows := a.friends.shared.data.Friends["savedFriend1"]
			if len(rows) != 1 || rows[0].ID != song || rows[0].Note != note || !tt.HasText("Cached song title") || !tt.HasText(note) {
				t.Fatalf("add action or loaded metadata failed: %+v", rows)
			}
			raw, err := os.ReadFile(path(a.profile.UserID))
			if err != nil || strings.Contains(string(raw), "secret-token") || strings.Contains(string(raw), a.profile.UserID) {
				t.Fatal("share query/account leaked to disk")
			}
			if len(opened) != 0 || len(copied) != 0 || len(a.loadingTr) != 0 || len(a.loadingPl) != 0 || len(a.art.busy) != 0 {
				t.Fatal("saving triggered music/profile/art loading or a share action")
			}
			saveTestFrame(t, tt, "spotverse-shared-picks-"+lang+".png")
			click(t, tt, l10n.T("Copy link")+": Cached song title")
			click(t, tt, l10n.T("Open in Spotify")+": Cached song title")
			if len(copied) != 1 || copied[0] != canonical || len(opened) != 1 || opened[0] != canonical {
				t.Fatalf("explicit actions did not use only the canonical link: %v %v", copied, opened)
			}
			click(t, tt, l10n.T("Open in SpotVerse")+": Cached song title")
			if a.route.page != pageTrack || a.route.track != song || len(a.loadingTr) != 0 || len(a.loadingCr) != 0 || a.pl.Current() != nil {
				t.Fatal("SpotVerse open lost exact route, unnecessarily refetched or started playback")
			}
			a.back()
			tt.Frame()
			tt.Advance(time.Second)
			click(t, tt, l10n.T("Remove saved link")+": Cached song title")
			if len(a.friends.shared.data.Friends["savedFriend1"]) != 0 || len(a.settings.Friends) != 2 || a.settings.Friends[0].Alias != name ||
				a.tracks[song] == nil {
				t.Fatal("remove affected aliases or music")
			}
			click(t, tt, l10n.T("Spotify track, album or playlist link"))
			tt.Type("https://open.spotify.com/album/" + album)
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if !tt.HasText(album) || !tt.HasText(l10n.T("Album link")) || len(a.loadingPl) != 0 {
				t.Fatal("unknown album used fabricated metadata or fetched prematurely")
			}
		})
	}
}
func TestFriendPicksIsolatedAndAtomic(t *testing.T) {
	path := friendPicksFixture(t)
	a := newTestApp()
	a.settings = defaultSettings()
	const friend = "old-bookmark"
	a.settings.Friends = []friendShortcut{{ID: friend, Alias: "Keep my alias"}}
	a.profile.UserID = "fixture/A"
	a.loadFriendPicks(friend)
	v := &a.friends.shared
	v.link, v.note = "https://open.spotify.com/playlist/listAlpha?si=discard", "Keep this note"
	a.addFriendPick(friend)
	before, err := os.ReadFile(path("fixture/A"))
	if err != nil {
		t.Fatal(err)
	}
	write := writeFriendPicksFile
	t.Cleanup(func() { writeFriendPicksFile = write })
	writeFriendPicksFile = func(string, []byte) error { return os.ErrPermission }
	v.link = "https://open.spotify.com/track/ForbiddenEdit"
	a.addFriendPick(friend)
	after, err := os.ReadFile(path("fixture/A"))
	if err != nil || !bytes.Equal(before, after) || len(v.data.Friends[friend]) != 1 || v.notice == "" {
		t.Fatal("write failure changed old disk or UI state")
	}
	writeFriendPicksFile = write
	a.profile = &spotify.Profile{UserID: "fixture-B"}
	v.link = "https://open.spotify.com/track/Stale"
	a.addFriendPick(friend)
	after, err = os.ReadFile(path("fixture/A"))
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("stale action wrote to the prior account")
	}
	a.loadFriendPicks(friend)
	if len(v.data.Friends) != 0 || v.account != "fixture-B" {
		t.Fatal("new profile inherited prior share notes")
	}
	v.link, v.note = "https://open.spotify.com/track/Other", "For B"
	a.addFriendPick(friend)
	a.profile = nil
	a.loadFriendPicks(friend)
	if v.path != "" || len(v.data.Friends) != 0 {
		t.Fatal("signed-out view leaked stored links")
	}
	a.profile = &spotify.Profile{UserID: "fixture/A"}
	a.loadFriendPicks(friend)
	if rows := v.data.Friends[friend]; len(rows) != 1 || rows[0].ID != "listAlpha" || rows[0].Note != "Keep this note" ||
		a.settings.Friends[0].Alias != "Keep my alias" {
		t.Fatal("returning profile lost its own entries or old alias")
	}
	if name := friendPicksFilename("fixture/A"); strings.Contains(name, "fixture") || name != filepath.Base(name) {
		t.Fatal("profile is exposed directly in the filename")
	}
}

func TestFriendPicksLimitsAndCorruptDataPreservation(t *testing.T) {
	root := friendPicksFixture(t)("fake-account-corrupt")
	for _, raw := range []string{
		"{",
		`{"version":2,"friends":{}}`,
		`{"version":1,"friends":{"friend":[{"kind":"episode","id":"test"}]}}`,
	} {
		if err := os.WriteFile(root, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		called := false
		if _, err := changeFriendPicks(root, func(*friendPicksStore) error { called = true; return nil }); err == nil || called {
			t.Fatal("unsupported data was accepted for mutation")
		}
		got, err := os.ReadFile(root)
		if err != nil || string(got) != raw {
			t.Fatal("unsupported version or corrupt data was replaced")
		}
	}
	store := friendPicksStore{Version: 1, Friends: make(map[string][]friendPick)}
	for i := 0; i < friendPicksPerFriend; i++ {
		if err := store.add("friend", friendPick{Kind: "track", ID: fmt.Sprintf("Track%d", i)}); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.add("friend", friendPick{Kind: "track", ID: "Track0"}); err != errFriendPickDuplicate {
		t.Fatalf("same URL was not deduplicated: %v", err)
	}
	if err := store.add("friend", friendPick{Kind: "track", ID: "Extra"}); err != errFriendPickFull ||
		store.Friends["friend"][len(store.Friends["friend"])-1].ID != "Track0" {
		t.Fatal("limit silently dropped earlier saved links")
	}
	if note := cleanFriendPickNote("  صوت\tهادئ\u202e"); note != "صوت هادئ" {
		t.Fatalf("unexpected note normalization: %q", note)
	}
}
