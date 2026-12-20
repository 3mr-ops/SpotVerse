package app

import (
	"bytes"
	"errors"
	"image/color"
	"os"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const coverFixtureOne = "spotify:playlist:coverFixtureOne"
const coverFixtureTwo = "spotify:playlist:coverFixtureTwo"

func fixtureCoveredFolder(t *testing.T, path string, name string) {
	t.Helper()
	if _, err := changePlaylistFolderStore(path, func(s *playlistFolderStore) error {
		if err := s.makeFolder(name); err != nil {
			return err
		}
		s.folder(1).ShowOnHome = true
		s.folder(1).Playlists = []folderEntry{{URI: coverFixtureOne, Name: "Front original"}, {URI: coverFixtureTwo, Name: "Other playlist"}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestFolderCoverCustomizationRendersAndPersists(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			path := fakePlaylistFolderPaths(t)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language, a.settings.GlassIntensity, a.settings.HideHomeShortcuts = lang, 0, true
			const title = "Folder cover fixture"
			originalPath := path(a.profile.UserID)
			fixtureCoveredFolder(t, originalPath, title)
			initial, err := os.ReadFile(originalPath)
			if err != nil {
				t.Fatal(err)
			}
			// Resolved detail fixtures are visible to folders without seeding
			// the sidebar, which normally requests its own thumbnails.
			a.setCachedPlaylist(coverFixtureOne, &spotify.Playlist{ID: coverFixtureOne, Name: "Front original", CoverURL: "fixture:original"})
			a.setCachedPlaylist(coverFixtureTwo, &spotify.Playlist{ID: coverFixtureTwo, Name: "Other playlist", CoverURL: "fixture:choice"})
			frontKey := regularCoverRequest("fixture:original", 192)
			choiceKey := regularCoverRequest("fixture:choice", 192)
			a.art.art[frontKey] = &artwork{bmp: folderStackSyntheticBitmap(0)}
			choice := &artwork{bmp: folderStackSyntheticBitmap(1)}
			a.art.art[choiceKey] = choice

			a.show(route{page: pagePlaylistFolders})
			const width, height = 700, 640
			view := ui.NewTesterWith(a.view, width, height, ui.TesterOptions{
				Dark: true, Preferences: ui.Preferences{ReduceMotion: true, HighContrast: lang == "ar"},
			})
			if lang == "ar" {
				view.SetDirection(ui.RightToLeft)
			}
			view.Frame()
			pixel := func() color.RGBA {
				t.Helper()
				folder, ok := view.AccessByRole(ui.RoleButton, title)
				if !ok {
					t.Fatal("folder card is not on screen")
				}
				box := folder.Bounds
				x := box.X + box.W*.50
				y := box.Y + box.W*.41 // inside the foreground sleeve, below its rim
				r, g, b, aa := view.Image().At(int(x), int(y)).RGBA()
				return color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(aa >> 8)}
			}
			wantFront := func(want color.RGBA) {
				t.Helper()
				if got := pixel(); got != want {
					t.Fatalf("front sleeve pixel got %+v, want %+v", got, want)
				}
			}
			orange := color.RGBA{233, 140, 31, 255}
			green := color.RGBA{144, 241, 26, 255}
			wantFront(orange)
			a.selectPlaylistFolder(1)
			view.Frame()
			set := l10n.T("Set as folder cover")
			auto := l10n.T("Use automatic folder cover")
			moreLabel := l10n.T("More") + ": Other playlist"
			more, found := view.AccessByRole(ui.RoleMenuButton, moreLabel)
			open, openOK := view.AccessByRole(ui.RoleButton, l10n.T("Open playlist")+": Other playlist")
			first, firstOK := view.AccessByRole(ui.RoleButton, l10n.T("Open playlist")+": Front original")
			if !found || !openOK || !firstOK || open.Bounds.W < 154 || open.Bounds.W > folderMemberMax ||
				open.Bounds.W != open.Bounds.H || more.Bounds.Y < open.Bounds.Y+open.Bounds.H ||
				more.Bounds.X < open.Bounds.X || more.Bounds.X+more.Bounds.W > open.Bounds.X+open.Bounds.W+.5 ||
				more.Bounds.Y+more.Bounds.H > height {
				t.Fatalf("expected a full square cover and separate visible More: %v %v", open.Bounds, more.Bounds)
			}
			if (first.Bounds.X > open.Bounds.X) != (lang == "ar") {
				t.Fatalf("playlist visual order was not mirrored: %v %v", first.Bounds, open.Bounds)
			}
			for i := 0; i < 24 && !view.Focused(moreLabel); i++ {
				view.Key(0, ui.KeyTab)
				view.Frame()
			}
			if !view.Focused(moreLabel) {
				t.Fatal("playlist menu is not reachable with Tab")
			}
			view.Key(0, ui.KeyEnter)
			if err := view.ChooseMenuItem(set); err != nil {
				t.Fatalf("keyboard did not open folder-cover menu: %v", err)
			}
			view.Frame()
			if a.folders.covers[1] != coverFixtureTwo || !view.HasText(l10n.T("Folder cover")) {
				t.Fatal("menu did not choose the exact playlist with a visible cover badge")
			}
			saveTestFrame(t, view, "folder-members-choice-"+lang+".png")
			if after, err := os.ReadFile(originalPath); err != nil || !bytes.Equal(initial, after) {
				t.Fatal("cover choice rewrote the original folder file or order", err)
			}
			delete(a.art.art, choiceKey)
			view.Frame()
			if !view.HasText(l10n.T("Using an automatic cover until the selected artwork is available.")) {
				t.Fatal("missing cover did not explain the automatic fallback")
			}
			a.selectPlaylistFolder(0)
			view.Frame()
			wantFront(orange)
			a.art.art[choiceKey] = choice
			view.Frame()
			wantFront(green)

			a.loadPlaylistFolders()
			a.show(route{page: pageHome})
			view.Frame()
			wantFront(green)
			if a.folders.covers[1] != coverFixtureTwo || len(a.art.busy) != 0 || len(a.loadingPl) != 0 || a.pl.Current() != nil {
				t.Fatalf("unexpected work: choice=%q artwork=%d playlists=%d playback=%t", a.folders.covers[1], len(a.art.busy), len(a.loadingPl), a.pl.Current() != nil)
			}
			a.show(route{page: pagePlaylistFolders})
			a.selectPlaylistFolder(1)
			view.Frame()
			click(t, view, moreLabel)
			if err := view.ChooseMenuItem(auto); err != nil {
				t.Fatal(err)
			}
			view.Frame()
			a.loadPlaylistFolders()
			if a.folders.covers[1] != "" {
				t.Fatal("automatic choice did not persist")
			}
			a.selectPlaylistFolder(0)
			view.Frame()
			wantFront(orange)
		})
	}
}

func TestFolderCoverIsolationRemovalAndWriteFailures(t *testing.T) {
	paths := fakePlaylistFolderPaths(t)
	a := newTestApp()
	account := a.profile.UserID
	path, other := paths(account), paths("other-account")
	fixtureCoveredFolder(t, path, "Folder A")
	fixtureCoveredFolder(t, other, "Folder B")
	a.loadPlaylistFolders()
	if !a.setPlaylistFolderCover(1, coverFixtureTwo) {
		t.Fatal("could not select initial cover")
	}
	a.profile = &spotify.Profile{UserID: "other-account"}
	if a.setPlaylistFolderCover(1, coverFixtureOne) {
		t.Fatal("stale action wrote a cover after changing account")
	}
	a.loadPlaylistFolders()
	if a.folders.covers[1] != "" {
		t.Fatal("a different account inherited the same numeric folder's artwork")
	}
	a.profile = &spotify.Profile{UserID: account}
	a.loadPlaylistFolders()
	if a.folders.covers[1] != coverFixtureTwo {
		t.Fatal("first account's choice did not survive a fresh load")
	}
	remove := func(f *playlistFolder) error {
		f.Playlists = slices.DeleteFunc(f.Playlists, func(entry folderEntry) bool { return entry.URI == coverFixtureTwo })
		return nil
	}
	write := writePlaylistFolderStore
	defer func() { writePlaylistFolderStore = write }()
	failWrite := func(path string) {
		writePlaylistFolderStore = func(next string, b []byte) error {
			if next == path {
				return os.ErrPermission
			}
			return write(next, b)
		}
	}
	failWrite(folderCoverPath(path))
	if a.editPlaylistFolder(1, remove) || !folderHasMember(a.folders.store.folder(1), coverFixtureTwo) || a.folders.covers[1] != coverFixtureTwo {
		t.Fatal("failed companion cleanup removed membership or hid its saved cover")
	}
	if a.setPlaylistFolderCover(1, coverFixtureTwo) || a.folders.covers[1] != coverFixtureTwo || a.folders.notice == "" {
		t.Fatal("failed cover change affected the view or hid the error")
	}
	failWrite(path)
	if a.editPlaylistFolder(1, remove) || !folderHasMember(a.folders.store.folder(1), coverFixtureTwo) || a.folders.covers[1] != "" {
		t.Fatal("failed second write changed membership or retained an unsafe cover override")
	}
	writePlaylistFolderStore = write
	a.loadPlaylistFolders()
	if a.folders.covers[1] != "" {
		t.Fatal("after partial write the retired cover came back on reload")
	}
	if !a.setPlaylistFolderCover(1, coverFixtureTwo) || !a.editPlaylistFolder(1, remove) {
		t.Fatal("normal removal failed")
	}
	if a.folders.covers[1] != "" {
		t.Fatal("removing the selected member did not switch back to automatic")
	}
	if !a.editPlaylistFolder(1, func(f *playlistFolder) error {
		f.Playlists = append(f.Playlists, folderEntry{URI: coverFixtureTwo, Name: "Other playlist"})
		return nil
	}) {
		t.Fatal("could not re-add member")
	}
	a.loadPlaylistFolders()
	if a.folders.covers[1] != "" {
		t.Fatal("re-adding the same member resurrected the old preference")
	}

	// Simulate restoring an older, empty folder collection while a valid
	// companion file is left behind. The stale exact member and ID must not
	// become active even if recreated together in the next edit.
	if err := writeFolderCoverChoices(path, map[int]string{1: coverFixtureTwo}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"version":1,"next_id":1}`), 0600); err != nil {
		t.Fatal(err)
	}
	a.loadPlaylistFolders()
	if !a.changePlaylistFolders(func(s *playlistFolderStore) error {
		if err := s.makeFolder("Reused ID"); err != nil {
			return err
		}
		s.folder(1).Playlists = []folderEntry{{URI: coverFixtureTwo}}
		return nil
	}) {
		t.Fatal("cannot create new folder")
	}
	a.loadPlaylistFolders()
	if a.folders.covers[1] != "" {
		t.Fatal("a reused folder numbering resurrected a stale preference")
	}
	if _, err := os.Stat(folderCoverPath(other)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the isolated second account wrote a companion file", err)
	}
}

func TestFolderCoverChoiceOutsideAutomaticWindowAndCacheArrival(t *testing.T) {
	a := newTestApp()
	folders, known := folderStackFixtures(a, false)
	f := folders[0]
	const chosen = "spotify:playlist:lateChoice"
	const shade = "fixture:lateChoice"
	for _, uri := range []string{"spotify:playlist:filler1", "spotify:playlist:filler2", "spotify:playlist:filler3", chosen} {
		f.Playlists = append(f.Playlists, folderEntry{URI: uri})
	}
	a.folders.covers = map[int]string{f.ID: chosen}
	before, count := a.folderGalleryImages(f, known)
	if count != 3 || before[0] == nil {
		t.Fatal("an unresolved choice hid available covers")
	}
	known[chosen] = &spotify.Playlist{ID: chosen, CoverURL: shade}
	bmp := folderStackSyntheticBitmap(2)
	a.art.art[regularCoverRequest(shade, 192)] = &artwork{bmp: bmp}
	after, count := a.folderGalleryImages(f, known)
	if count != 3 || after[0] != bmp || after[1] != before[0] || len(a.art.busy) != 0 {
		t.Fatal("cached selected art outside the automatic window did not lead without extra requests")
	}
	f.Playlists = f.Playlists[:len(f.Playlists)-1]
	after, count = a.folderGalleryImages(f, known)
	if count != 3 || after != before {
		t.Fatal("an unknown membership led the stack")
	}
}
