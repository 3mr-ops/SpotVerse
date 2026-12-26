package app

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func fakePlaylistFolderPaths(t *testing.T) func(string) string {
	t.Helper()
	root := t.TempDir()
	path := func(account string) string { return filepath.Join(root, playlistFolderFilename(account)) }
	original := playlistFoldersPath
	playlistFoldersPath = func(account string) (string, error) {
		if account == "" {
			t.Fatal("signed-out folders attempted to read a store")
		}
		return path(account), nil
	}
	t.Cleanup(func() { playlistFoldersPath = original })
	return path
}

func TestPlaylistFoldersKeyboardRTLAndExactIDs(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			path := fakePlaylistFolderPaths(t)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language = lang
			a.profile.UserID = "fixture-account-A"
			const one = "spotify:playlist:synthFolderA"
			const two = "spotify:playlist:synthFolderB"
			img := image.NewRGBA(image.Rect(0, 0, 160, 160))
			for y := range 160 {
				for x := range 160 {
					img.SetRGBA(x, y, color.RGBA{R: uint8(150 + x/2), G: uint8(y), B: 70, A: 255})
				}
			}
			const url = "test-fixture:folder-cover"
			a.mine = []spotify.Playlist{{ID: one, Name: "Twin playlist", CoverURL: url}, {ID: two, Name: "Twin playlist", CoverURL: url}}
			cover := &artwork{bmp: ui.NewBitmap(img)}
			for pixels := 1; pixels <= 640; pixels++ {
				a.art.art[regularCoverRequest(url, artPixels(float32(pixels), 1))] = cover
			}
			a.playlists[one], a.playlists[two] = &a.mine[0], &a.mine[1]
			w := 1150
			if lang == "ar" {
				w = 800
			}
			v := ui.NewTester(a.view, w, 850)
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: lang == "ar"})
			v.Frame()
			click(t, v, l10n.T("Playlist folders"))
			v.Advance(time.Second)
			if a.route.page != pagePlaylistFolders || !v.HasText(l10n.T("No folders yet.")) {
				t.Fatal("did not open the local folder page")
			}
			if _, err := os.Stat(path(a.profile.UserID)); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("read-only entry created a file")
			}
			name := "Evening listening"
			if lang == "ar" {
				name = "قوائم المساء"
			}
			saveTestFrame(t, v, "playlist-folder-create-"+lang+".png")
			click(t, v, l10n.T("Folder name"))
			if !v.Focused(l10n.T("Folder name")) {
				t.Fatal("clicking the folder-name caption did not focus the field")
			}
			v.Type(name)
			v.Key(0, ui.KeyEnter)
			v.Frame()
			click(t, v, name)
			if !v.HasText(l10n.T("No playlists in this folder.")) {
				t.Fatal("missing empty-folder view")
			}
			click(t, v, l10n.T("Add playlists"))
			click(t, v, l10n.T("Find a playlist to add"))
			v.Type("twin")
			v.Frame()
			click(t, v, "Twin playlist · synthFolderB")
			click(t, v, "Twin playlist · synthFolderA")
			click(t, v, l10n.T("Done adding"))
			if f := a.folders.store.folder(a.folders.current); f == nil || len(f.Playlists) != 2 || f.Playlists[0].URI != two || f.Playlists[1].URI != one {
				t.Fatalf("same-name selection failed exact URI ordering: %+v", f)
			}
			more, found := v.AccessByRole(ui.RoleMenuButton, l10n.T("More"))
			if !found || more.Offscreen {
				t.Fatal("folder actions menu is not accessible")
			}
			for i := 0; i < 30 && !v.Focused(l10n.T("More")); i++ {
				v.Key(0, ui.KeyTab)
				v.Frame()
			}
			if !v.Focused(l10n.T("More")) {
				t.Fatal("folder options cannot be reached by keyboard")
			}
			v.Key(0, ui.KeyEnter)
			v.Frame()
			saveTestFrame(t, v, "playlist-folder-options-"+lang+".png")
			if err := v.ChooseMenuItem(l10n.T("Rename folder")); err != nil {
				t.Fatal(err)
			}
			v.Frame()
			click(t, v, l10n.T("Folder name"))
			v.Key(0, ui.KeyEnd)
			v.Type(" 2")
			v.Key(0, ui.KeyEnter)
			v.Frame()
			if f := a.folders.store.folder(a.folders.current); f == nil || f.Name != name+" 2" {
				t.Fatalf("keyboard rename did not save: %+v", f)
			}
			click(t, v, l10n.T("Back to folders"))
			v.Advance(time.Second)
			if !v.Focused(name + " 2") {
				t.Fatal("returning to gallery did not restore the folder focus")
			}
			saveTestFrame(t, v, "local-playlist-folders-"+lang+".png")
			click(t, v, name+" 2")
			click(t, v, l10n.T("Open playlist")+": Twin playlist · synthFolderB")
			if a.route.page != pagePlaylist || a.route.playlist != two || len(a.loadingPl) != 0 {
				t.Fatalf("did not open the first exact saved playlist from cache: %+v", a.route)
			}
			a.back()
			v.Frame()
			if len(a.folders.store.folder(a.folders.current).Playlists) != 2 {
				t.Fatal("back lost folder membership")
			}
			click(t, v, l10n.T("More")+": Twin playlist · synthFolderB")
			if err := v.ChooseMenuItem(l10n.T("Remove from folder")); err != nil {
				t.Fatal(err)
			}
			v.Frame()
			if f := a.folders.store.folder(a.folders.current); len(f.Playlists) != 1 || f.Playlists[0].URI != one {
				t.Fatalf("remove did not affect just selected URI: %+v", f)
			}
			click(t, v, l10n.T("More"))
			if err := v.ChooseMenuItem(l10n.T("Delete local folder")); err != nil {
				t.Fatal(err)
			}
			v.Frame()
			if len(a.folders.store.Folders) != 1 {
				t.Fatal("deleted without confirmation")
			}
			v.Key(0, ui.KeyEscape)
			v.Frame()
			if a.folders.removing || !v.Focused(l10n.T("More")) || len(a.folders.store.Folders) != 1 {
				t.Fatal("Escape didn't cancel the local deletion and restore focus")
			}
			click(t, v, l10n.T("More"))
			if err := v.ChooseMenuItem(l10n.T("Delete local folder")); err != nil {
				t.Fatal(err)
			}
			v.Frame()
			click(t, v, l10n.T("Confirm folder deletion"))
			if known := a.knownFolderPlaylists(); len(a.folders.store.Folders) != 0 || known[one] == nil || known[two] == nil ||
				a.pl.Current() != nil || len(a.art.busy) != 0 {
				t.Fatalf("local action changed non-folder state: folders=%d known=%d playing=%v artwork=%+v", len(a.folders.store.Folders), len(known), a.pl.Current() != nil, a.art.busy)
			}
		})
	}
}

func TestPlaylistFoldersProfileIsolationAndWriteFailure(t *testing.T) {
	path := fakePlaylistFolderPaths(t)
	a := newTestApp()
	a.profile.UserID = "fake-account/A"
	a.loadPlaylistFolders()
	if !a.changePlaylistFolders(func(s *playlistFolderStore) error { return s.makeFolder("Private to A") }) {
		t.Fatal("profile A did not save")
	}
	before, err := os.ReadFile(path("fake-account/A"))
	if err != nil {
		t.Fatal(err)
	}
	write := writePlaylistFolderStore
	defer func() { writePlaylistFolderStore = write }()
	writePlaylistFolderStore = func(string, []byte) error { return os.ErrPermission }
	if a.editPlaylistFolder(1, func(f *playlistFolder) error { f.Name = "unsaved rename"; return nil }) ||
		a.folders.store.Folders[0].Name != "Private to A" || a.folders.notice == "" {
		t.Fatal("failed write changed UI data or hid the failure")
	}
	writePlaylistFolderStore = write
	after, err := os.ReadFile(path("fake-account/A"))
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("failed write altered A's existing data")
	}
	a.profile = &spotify.Profile{UserID: "fake-account-B"}
	if a.changePlaylistFolders(func(s *playlistFolderStore) error { return s.makeFolder("stale edit") }) {
		t.Fatal("accepted a stale mutation after profile replacement")
	}
	a.loadPlaylistFolders()
	if len(a.folders.store.Folders) != 0 || a.folders.current != 0 {
		t.Fatal("B inherited A's private folder UI")
	}
	if !a.changePlaylistFolders(func(s *playlistFolderStore) error { return s.makeFolder("Private to B") }) {
		t.Fatal("profile B did not save")
	}
	a.profile = nil
	a.loadPlaylistFolders()
	if len(a.folders.store.Folders) != 0 || a.folders.path != "" {
		t.Fatal("sign-out leaked a prior profile's data")
	}
	a.profile = &spotify.Profile{UserID: "fake-account/A"}
	a.loadPlaylistFolders()
	if len(a.folders.store.Folders) != 1 || a.folders.store.Folders[0].Name != "Private to A" {
		t.Fatal("returning account did not reopen its exact previous store")
	}
	if filename := playlistFolderFilename("fake-account/A"); strings.Contains(filename, "fake-account") || filepath.Base(filename) != filename {
		t.Fatal("profile text was exposed in the filename")
	}
}
func TestPlaylistFoldersRejectBadStoreWithoutReplacement(t *testing.T) {
	path := fakePlaylistFolderPaths(t)("fake-account-corrupt")
	for _, raw := range []string{
		"{",
		`{"version":2,"next_id":1,"folders":[]}`,
		`{"version":1,"next_id":2,"folders":[{"id":1,"name":"Old","playlists":[{"uri":"spotify:album:Invalid"}]}]}`,
	} {
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		called := false
		if _, err := changePlaylistFolderStore(path, func(s *playlistFolderStore) error {
			called = true
			return s.makeFolder("must not replace")
		}); err == nil || called {
			t.Fatal("damaged or future folder file accepted")
		}
		after, err := os.ReadFile(path)
		if err != nil || string(after) != raw {
			t.Fatal("modified file on incompatible read")
		}
	}
	s := playlistFolderStore{Version: 1, NextID: 1}
	for i := 0; i < maxPlaylistFolders; i++ {
		if err := s.makeFolder("Name"); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.makeFolder("Do not drop any existing folder"); err != errFolderFull || s.Folders[0].ID != 1 || len(s.Folders) != maxPlaylistFolders {
		t.Fatal("folder limit silently discarded stored folders")
	}
}

func TestPlaylistFolderCarbonControlsResponsive(t *testing.T) {
	testLanguage(t, "en")
	a, _ := newFolderSetupFixture(t)
	a.settings.AppTheme = carbonThemeID
	a.setLibrarySaved([]spotify.Playlist{{ID: setupSaved, Name: "Morning radio"}})
	v := ui.NewTesterWith(a.view, 1220, 900, ui.TesterOptions{Dark: true})
	v.SetPreferences(ui.Preferences{ReduceMotion: true})
	v.Frame()
	a.show(route{page: pagePlaylistFolders})
	v.Frame()
	v.Advance(time.Second)
	saveTestFrame(t, v, "playlist-folder-create-carbon.png")
	click(t, v, l10n.T("Set up folders"))
	before, ok1 := v.AccessByRole(ui.RoleCheckBox, l10n.T("Created by me"))
	after, ok2 := v.AccessByRole(ui.RoleCheckBox, l10n.T("Saved playlists"))
	if !ok1 || !ok2 || before.Bounds.Y != after.Bounds.Y || before.Bounds.X >= after.Bounds.X {
		t.Fatalf("wide folder suggestions do not sit side by side: %+v / %+v", before, after)
	}
	saveTestFrame(t, v, "playlist-folder-setup-carbon.png")
	v.SetSize(730, 900)
	v.Frame()
	before, ok1 = v.AccessByRole(ui.RoleCheckBox, l10n.T("Created by me"))
	after, ok2 = v.AccessByRole(ui.RoleCheckBox, l10n.T("Saved playlists"))
	if !ok1 || !ok2 || before.Bounds.X != after.Bounds.X || before.Bounds.Y >= after.Bounds.Y {
		t.Fatalf("narrow folder suggestions do not stack: %+v / %+v", before, after)
	}
	v.SetSize(1220, 900)
	v.Frame()
	click(t, v, l10n.T("Save folders"))
	click(t, v, l10n.T("Created by me"))
	click(t, v, l10n.T("More"))
	saveTestFrame(t, v, "playlist-folder-options-carbon.png")
	if err := v.ChooseMenuItem(l10n.T("Rename folder")); err != nil {
		t.Fatal(err)
	}
	v.Frame()
	if field, ok := v.AccessByRole(ui.RoleTextField, l10n.T("Folder name")); !ok || !field.Focused {
		t.Fatalf("rename field is not keyboard-ready: %+v", field)
	}
}
