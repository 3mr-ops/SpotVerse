package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestHomeFolderPinsExactAndLocal(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			paths := fakePlaylistFolderPaths(t)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language = lang
			a.settings.HideHomeShortcuts = true
			a.settings.GlassIntensity = 0
			id := a.profile.UserID
			const member = "spotify:playlist:actualfixture"
			const cover = "synthetic:pinned-folder-member"
			a.mine = []spotify.Playlist{{ID: member, Name: "Real member", CoverURL: cover}}
			original := editorialFixtureArt(3)
			for _, tier := range [...]int{48, 64, 96, 128, 192, 240, 256, 320, 400} {
				a.art.art[regularCoverRequest(cover, tier)] = original
			}
			name := "Exact local folder"
			if lang == "ar" {
				name = "مجلّد محلي محدد"
			}
			if _, err := changePlaylistFolderStore(paths(id), func(s *playlistFolderStore) error {
				if err := s.makeFolder(name); err != nil {
					return err
				}
				if err := s.makeFolder(name); err != nil {
					return err
				}
				s.folder(2).Playlists = []folderEntry{{URI: member, Name: "Real member"}}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			v := ui.NewTester(a.view, 960, 730)
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			if v.HasText(l10n.T("Pinned folders")) || len(a.homePinnedFolders()) != 0 {
				t.Fatal("old stores did not default off")
			}
			a.show(route{page: pagePlaylistFolders})
			a.selectPlaylistFolder(2)
			v.Frame()
			toggleLabel := l10n.T("Show on Home")
			control, ok := v.AccessByRole(ui.RoleSwitch, toggleLabel)
			if !ok || control.Checked {
				t.Fatalf("missing initially off Home shortcut toggle: %+v", control)
			}
			v.ClickAt(control.Bounds.X+control.Bounds.W/2, control.Bounds.Y+control.Bounds.H/2)
			v.Frame()
			if !a.folders.store.folder(2).ShowOnHome || a.folders.store.folder(1).ShowOnHome {
				t.Fatal("did not pin only exact folder ID")
			}
			a.show(route{page: pageHome})
			v.Frame()
			v.Advance(260 * time.Millisecond)
			if !v.HasText(l10n.T("Pinned folders")) || !v.HasText(name) {
				t.Fatal("local pin not available before Home feed")
			}
			saveTestFrame(t, v, "astra-pinned-folders-shell-"+lang+".png")
			click(t, v, name)
			if a.route.page != pagePlaylistFolders || a.route.folderID != 2 || a.folders.current != 2 || !v.HasText("Real member") {
				t.Fatalf("duplicate-name pin did not open exact local folder: %+v / %d", a.route, a.folders.current)
			}
			if a.pl.Playing() || len(a.loadingPl) != 0 || len(a.art.busy) != 0 {
				t.Fatal("a local folder pin queued Spotify data or playback")
			}
			saved := a.route
			a.profile = &spotify.Profile{UserID: "next-listener"}
			a.show(saved)
			v.Frame()
			if a.folders.current != 0 || len(a.homePinnedFolders()) != 0 || v.HasText(l10n.T("Open playlist")+": Real member") {
				t.Fatal("old deep link resolved against new profile")
			}
			a.profile = &spotify.Profile{UserID: id}
			a.show(saved)
			v.Frame()
			if a.folders.current != 2 || !v.HasText("Real member") {
				t.Fatal("opening saved account did not restore exact folder")
			}
			toggle, ok := v.Find(toggleLabel)
			if !ok {
				t.Fatal("missing pin switch label")
			}
			_ = toggle
			for i := 0; i < 24 && !v.Focused(toggleLabel); i++ {
				v.Key(0, ui.KeyTab)
				v.Frame()
			}
			if !v.Focused(toggleLabel) {
				t.Fatal("could not reach the pin switch with the keyboard")
			}
			v.Key(0, ui.KeySpace)
			v.Frame()
			if a.folders.store.folder(2).ShowOnHome || a.pl.Playing() {
				t.Fatal("Space did not safely unpin the local folder")
			}
			data, err := readPlaylistFolderStore(paths(id))
			if err != nil || data.folder(2) == nil || len(data.folder(2).Playlists) != 1 || data.folder(2).Playlists[0].URI != member {
				t.Fatal("unpin changed folder membership or couldn't persist", err)
			}
			a.show(route{page: pageHome})
			v.Frame()
			if v.HasText(l10n.T("Pinned folders")) {
				t.Fatal("unpin left stale Home widget")
			}
		})
	}
}

func TestHomeFolderPinsKeepCreationOrder(t *testing.T) {
	a := newTestApp()
	a.folders = playlistFolderView{account: a.profile.UserID, loaded: true, store: playlistFolderStore{Folders: []playlistFolder{
		{ID: 4, Name: "Aaaa", ShowOnHome: true}, {ID: 2, Name: "Zzzz", ShowOnHome: true}, {ID: 1, Name: "Not pinned"},
	}}}
	pinned := a.homePinnedFolders()
	if len(pinned) != 2 || pinned[0].ID != 2 || pinned[1].ID != 4 {
		t.Fatalf("unexpected fixed Home pin order %+v", pinned)
	}
}

func TestHomeFolderPinsUseDesktopWidthBeforePaging(t *testing.T) {
	testLanguage(t, "en")
	fakePlaylistFolderPaths(t)
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.AppTheme, a.settings.CarbonHome = carbonThemeID, carbonGridHome
	a.route = route{page: pageHome}
	a.folders.account, a.folders.loaded = a.profile.UserID, true
	for i, name := range []string{"First", "Second", "Third", "Fourth", "Created by me", "Saved playlists"} {
		a.folders.store.Folders = append(a.folders.store.Folders, playlistFolder{ID: i + 1, Name: name, ShowOnHome: true})
	}
	v := ui.NewTesterWith(a.view, 1919, 900, ui.TesterOptions{Dark: true, Preferences: ui.Preferences{ReduceMotion: true}})
	v.Frame()
	for _, name := range []string{"Created by me", "Saved playlists"} {
		if _, ok := v.AccessByRole(ui.RoleButton, name); !ok {
			t.Fatalf("wide home hid %q on a second page", name)
		}
	}
	if _, ok := v.Find(l10n.T("Next folders")); ok {
		t.Fatal("wide home still paginates six pins")
	}
	v.SetSize(850, 900)
	v.Frame()
	if _, ok := v.AccessByRole(ui.RoleButton, l10n.T("Next folders")); !ok {
		t.Fatal("compact home lost paging for overflow")
	}
}
