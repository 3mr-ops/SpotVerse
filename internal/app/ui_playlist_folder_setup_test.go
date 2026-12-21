package app

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const (
	setupMine   = "spotify:playlist:setupMine"
	setupMine2  = "spotify:playlist:setupMine2"
	setupSaved  = "spotify:playlist:setupSaved"
	setupFiled  = "spotify:playlist:setupFiled"
	setupOpened = "spotify:playlist:setupOpened"
)

func newFolderSetupFixture(t *testing.T) (*app, string) {
	t.Helper()
	folderPath := fakePlaylistFolderPaths(t)
	a := newTestApp()
	a.settings = defaultSettings()
	a.profile.UserID = "folder-setup-fixture"
	a.setLibraryMine([]spotify.Playlist{
		{ID: spotify.LikedURI, Name: "Liked songs"},
		{ID: setupMine, Name: "After hours"},
		{ID: setupMine2, Name: "After hours"},
		{ID: setupFiled, Name: "Already filed"},
	})
	a.setLibrarySaved([]spotify.Playlist{
		{ID: setupMine, Name: "Duplicate appears in both library sections"},
		{ID: setupSaved, Name: "Morning radio"},
		{ID: "spotify:album:setupAlbum", Name: "Not a playlist"},
		{ID: "spotify:playlist:bad/path", Name: "Not a valid ID"},
	})
	a.playlists[setupOpened] = &spotify.Playlist{ID: setupOpened, Name: "Opened, not saved"}
	a.loadPlaylistFolders()
	return a, folderPath(a.profile.UserID)
}

func TestPlaylistFolderSetupDraftUsesOnlyLoadedUnfiledPlaylistIDs(t *testing.T) {
	testLanguage(t, "en")
	a, path := newFolderSetupFixture(t)
	if !a.changePlaylistFolders(func(s *playlistFolderStore) error {
		if err := s.makeFolder("Saved playlists"); err != nil {
			return err
		}
		s.Folders[0].ShowOnHome = true
		s.Folders[0].Playlists = []folderEntry{{URI: setupFiled, Name: "Already filed"}}
		return nil
	}) {
		t.Fatal("could not seed fixtures")
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	d := a.newFolderSetupDraft()
	if !d.open || d.account != a.profile.UserID || len(d.groups) != 2 {
		t.Fatal("missing local suggestions")
	}
	made, saved := d.groups[0], d.groups[1]
	if made.kind != folderSetupMade || len(made.members) != 2 ||
		made.members[0].entry.URI != setupMine || made.members[1].entry.URI != setupMine2 ||
		made.members[0].label == made.members[1].label {
		t.Fatalf("owned group failed exact selection: %+v", made)
	}
	if saved.kind != folderSetupSaved || saved.name != "Saved playlists 2" ||
		len(saved.members) != 1 || saved.members[0].entry.URI != setupSaved {
		t.Fatalf("saved group duplicated a name, album, or owned playlist: %+v", saved)
	}
	a.folders.setup = d
	a.folders.setup.groups[0].name = "  Evening drives  "
	a.folders.setup.groups[0].members[0].included = false
	if still, err := os.ReadFile(path); err != nil || !bytes.Equal(still, before) {
		t.Fatal("making or editing a draft wrote the store")
	}
	if !a.saveFolderSetup() || a.folders.setup.open {
		t.Fatal("explicit Save did not apply the reviewed draft")
	}
	got, err := readPlaylistFolderStore(path)
	if err != nil || len(got.Folders) != 3 || got.Folders[0].Name != "Saved playlists" ||
		!got.Folders[0].ShowOnHome || len(got.Folders[0].Playlists) != 1 ||
		got.Folders[0].Playlists[0].URI != setupFiled {
		t.Fatalf("existing local folder or pin changed: %+v (%v)", got, err)
	}
	if m := got.Folders[1]; m.Name != "Evening drives" || !m.ShowOnHome ||
		len(m.Playlists) != 1 || m.Playlists[0].URI != setupMine2 ||
		!got.Folders[2].ShowOnHome || got.Folders[2].Playlists[0].URI != setupSaved {
		t.Fatalf("save did not honor reviewed names, membership and defaults: %+v", got)
	}
}

func TestPlaylistFolderSetupRechecksCurrentStoreAndAccount(t *testing.T) {
	testLanguage(t, "en")
	a, path := newFolderSetupFixture(t)
	a.folders.setup = a.newFolderSetupDraft()
	if _, err := changePlaylistFolderStore(path, func(s *playlistFolderStore) error {
		if err := s.makeFolder("Another window filed this"); err != nil {
			return err
		}
		// Collide with the SECOND draft group. Neither group may be saved.
		s.Folders[0].Playlists = []folderEntry{{URI: setupSaved, Name: "Morning radio"}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if a.saveFolderSetup() || !a.folders.setup.open ||
		a.folders.notice != "Your playlists or folders changed. Reopen setup to review." {
		t.Fatal("latest store conflicts should alert and leave draft open")
	}
	a.profile.UserID = "other-fixture-account"
	if a.saveFolderSetup() {
		t.Fatal("a stale draft could write after account switch")
	}
	if after, err := os.ReadFile(path); err != nil || !bytes.Equal(after, before) {
		t.Fatal("partial save or account switch changed the old store")
	}
	a.loadPlaylistFolders()
	if a.folders.setup.open || len(a.folders.store.Folders) != 0 {
		t.Fatal("other account inherited prior draft or folders")
	}
}

func TestPlaylistFolderSetupKeepsDraftOnWriteErrorAndChecksQuota(t *testing.T) {
	testLanguage(t, "en")
	a, path := newFolderSetupFixture(t)
	a.folders.setup = a.newFolderSetupDraft()
	oldWrite := writePlaylistFolderStore
	defer func() { writePlaylistFolderStore = oldWrite }()
	writePlaylistFolderStore = func(string, []byte) error { return os.ErrPermission }
	if a.saveFolderSetup() || !a.folders.setup.open || len(a.folders.store.Folders) != 0 ||
		a.folders.notice != "Could not save your local folders." {
		t.Fatal("a write failure discarded the draft or showed it as saved")
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("write failure left a new store")
	}
	limits := playlistFolderStore{Version: 1, NextID: 1}
	for i := 0; i < maxPlaylistFolders-1; i++ {
		if err := limits.makeFolder(fmt.Sprintf("Preset %d", i)); err != nil {
			t.Fatal(err)
		}
	}
	if p := folderSetupProblem(&limits, &a.folders.setup); p != "Folder limit reached." {
		t.Fatalf("two checked groups exceeded one remaining folder: %q", p)
	}
	a.folders.setup.groups[1].included = false
	if p := folderSetupProblem(&limits, &a.folders.setup); p != "" {
		t.Fatalf("one remaining folder should be allowed: %q", p)
	}
}

func TestPlaylistFolderSetupShowsItsDraftCap(t *testing.T) {
	testLanguage(t, "en")
	a, _ := newFolderSetupFixture(t)
	var mine []spotify.Playlist
	for n := 0; n < maxFolderPlaylists+3; n++ {
		mine = append(mine, spotify.Playlist{ID: fmt.Sprintf("spotify:playlist:mine%d", n), Name: "Fixture"})
	}
	a.setLibraryMine(mine)
	d := a.newFolderSetupDraft()
	if g := d.groups[0]; len(g.members) != maxFolderPlaylists || g.overflow != 3 {
		t.Fatalf("unbounded or hidden starter overflow: members=%d overflow=%d", len(g.members), g.overflow)
	}
}

func TestPlaylistFolderSetupPreviewAndExamplesKeyboardRTL(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a, path := newFolderSetupFixture(t)
			// A genuine library snapshot separates owned and saved rows.
			// The draft algorithm's duplicate safety is tested directly above.
			a.setLibrarySaved([]spotify.Playlist{{ID: setupSaved, Name: "Morning radio"}})
			a.settings.Language = lang
			v := ui.NewTester(a.view, 1220, 900)
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: lang == "ar"})
			v.Frame()
			click(t, v, l10n.T("Playlist folders"))
			v.Advance(time.Second)
			useName := fmt.Sprintf(l10n.T("Use name: %s"), l10n.T("Late Night"))
			click(t, v, useName)
			v.Frame()
			if field, ok := v.AccessByRole(ui.RoleTextField, l10n.T("Folder name")); !ok || !field.Focused || field.Value != l10n.T("Late Night") || a.folders.name != field.Value {
				t.Fatalf("example did not fill and focus the original field: name=%q field=%+v", a.folders.name, field)
			}
			if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("example chip created a saved folder")
			}
			click(t, v, l10n.T("Set up folders"))
			v.Frame()
			madeName := fmt.Sprintf(l10n.T("Folder name for %s"), l10n.T("Created by me"))
			if field, ok := v.AccessByRole(ui.RoleTextField, madeName); !a.folders.setup.open || !ok || !field.Focused {
				t.Fatal("setup did not open an editable, keyboard-focused preview")
			}
			row, ok := v.AccessByRole(ui.RoleCheckBox, "Morning radio")
			if !ok || row.Offscreen || !row.Checked {
				t.Fatal("the precise selectable playlist is not accessible")
			}
			v.ClickAt(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
			v.Frame()
			if a.folders.setup.groups[1].members[0].included {
				t.Fatal("playlist could not be excluded before save")
			}
			v.Key(0, ui.KeyEscape)
			v.Frame()
			if a.folders.setup.open || !v.Focused(l10n.T("Set up folders")) || a.folders.name != l10n.T("Late Night") {
				t.Fatal("Escape did not close the preview, restore focus, and preserve manual text")
			}
			if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("review and cancellation wrote the store")
			}
			click(t, v, l10n.T("Set up folders"))
			v.Frame()
			group, ok := v.AccessByRole(ui.RoleCheckBox, l10n.T("Saved playlists"))
			if !ok || group.Offscreen || !group.Checked {
				t.Fatal("missing included saved group")
			}
			v.ClickAt(group.Bounds.X+group.Bounds.W/2, group.Bounds.Y+group.Bounds.H/2)
			v.Frame()
			if a.folders.setup.groups[1].included {
				t.Fatal("entire suggested folder could not be excluded")
			}
			saveTestFrame(t, v, "playlist-folder-setup-"+lang+".png")
			click(t, v, l10n.T("Save folders"))
			v.Frame()
			got, err := readPlaylistFolderStore(path)
			if err != nil || len(got.Folders) != 1 || got.Folders[0].Name != l10n.T("Created by me") ||
				len(got.Folders[0].Playlists) != 3 || a.pl.Current() != nil {
				t.Fatalf("reviewed one-group save failed: %+v, %v", got, err)
			}
		})
	}
}

func TestSuggestedFolderPinsAppearOnHomeUnlessUnselected(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a, path := newFolderSetupFixture(t)
			a.settings.Language = lang
			a.route = route{page: pagePlaylistFolders}
			a.folders.setup = a.newFolderSetupDraft()
			v := ui.NewTester(a.view, 1024, 850)
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			v.Frame()
			label := l10n.T("Show new folders on Home")
			pin, ok := v.AccessByRole(ui.RoleCheckBox, label)
			if !ok || !pin.Checked {
				t.Fatal("automatic folder pin preference is missing or off by default")
			}
			optOut := lang == "ar"
			if optOut {
				click(t, v, label)
				v.Frame()
				if a.folders.setup.pinToHome {
					t.Fatal("pin preference was not reversible")
				}
			}
			if !a.saveFolderSetup() {
				t.Fatal("could not save reviewed folders")
			}
			got, err := readPlaylistFolderStore(path)
			if err != nil || len(got.Folders) != 2 || got.Folders[0].ShowOnHome == optOut || got.Folders[1].ShowOnHome == optOut {
				t.Fatalf("new folder pins not saved according to choice: %+v / %v", got, err)
			}
			a.show(route{page: pageHome})
			v.Frame()
			for _, name := range []string{"Created by me", "Saved playlists"} {
				_, found := v.AccessByRole(ui.RoleButton, l10n.T(name))
				if found == optOut {
					t.Fatalf("Home pin visibility is wrong for %s", name)
				}
			}
		})
	}
}
