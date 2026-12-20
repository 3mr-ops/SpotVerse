package app

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestHomeLayoutStableOrderAndDormantSections(t *testing.T) {
	const remote = homeFeedPrefix + "spotify:section:fixture"
	const dormant = homeFeedPrefix + "spotify:section:dormant"
	plan := []homeLayoutBlock{{id: homePinnedID}, {title: "volatile label"}, {id: homeShortcutsID}, {id: homeSongsID}, {id: remote}}
	p := defaultHomeLayout()
	p.Order = []string{homePinnedID, dormant, homeShortcutsID, homeSongsID, remote}
	active := []string{homePinnedID, homeShortcutsID, homeSongsID, remote}
	if !moveHomeLayout(&p, active, homePinnedID, 1) ||
		!slices.Equal(p.Order, []string{homeShortcutsID, dormant, homePinnedID, homeSongsID, remote}) {
		t.Fatalf("moving a block lost unavailable positions: %v", p.Order)
	}
	out := orderedHomeLayout(plan, p.Order)
	if out[0].id != homeShortcutsID || out[1].title != "volatile label" || out[2].id != homePinnedID ||
		plan[0].id != homePinnedID {
		t.Fatalf("merging a stored layout displaced a volatile section or changed the source: %+v", out)
	}
	if validHomeLayoutID("feed:Local translated title") || !validHomeLayoutID(remote) {
		t.Fatal("only stable service identities should be persisted")
	}
}

func TestHomeLayoutStoreKeepsAccountsAndFailedWritesSeparate(t *testing.T) {
	settingsPath := filepath.Join(t.TempDir(), "settings.json")
	first, second := homeLayoutPath(settingsPath, "fixture-a"), homeLayoutPath(settingsPath, "fixture-b")
	if first == second || first == "" || homeLayoutPath(settingsPath, "") != "" {
		t.Fatal("account is not required for local layout storage")
	}
	before, _ := readHomeLayout(first)
	after := before.clone()
	after.Order = []string{homeSongsID, homePinnedID, homeShortcutsID}
	after.setShown(homeShortcutsID, false)
	if err := saveHomeLayout(first, before, after); err != nil {
		t.Fatal(err)
	}
	loaded, err := readHomeLayout(first)
	other, err2 := readHomeLayout(second)
	if err != nil || err2 != nil || loaded.shows(homeShortcutsID, false) || !other.shows(homeShortcutsID, false) ||
		!slices.Equal(loaded.Order, after.Order) || len(other.Order) != 0 {
		t.Fatalf("account isolation or persisted layout failed: %+v, %+v, %v / %v", loaded, other, err, err2)
	}
	if err := saveHomeLayout(first, before, other); err == nil {
		t.Fatal("an outdated editor overwrote a newer preference")
	}
	const future = "{\"version\":2,\"order\":[\"pinned-folders\"]}"
	if err := os.WriteFile(second, []byte(future), 0600); err != nil {
		t.Fatal(err)
	}
	if err := saveHomeLayout(second, other, after); err == nil {
		t.Fatal("a newer settings file was accepted for overwrite")
	}
	if data, err := os.ReadFile(second); err != nil || string(data) != future {
		t.Fatalf("unsupported preferences were changed: %q, %v", data, err)
	}
}

func TestHomeLayoutEditorActualHomeENAR(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.profile = &spotify.Profile{UserID: "home-edit-fixture"}
			a.settings = defaultSettings()
			a.settings.Language, a.settings.GlassIntensity, a.settings.HideHomeShortcuts = lang, 0, true
			a.settings.path = filepath.Join(t.TempDir(), "settings.json")
			a.homeSections = testSections(1)
			a.homeSections[0].Title, a.homeSections[0].URI = "Synthetic Home shelf", "spotify:section:home-editor-test"
			paths := fakePlaylistFolderPaths(t)
			if _, err := changePlaylistFolderStore(paths(a.profile.UserID), func(s *playlistFolderStore) error {
				if err := s.makeFolder("Pinned fixture folder"); err != nil {
					return err
				}
				s.folder(1).ShowOnHome = true
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			v := ui.NewTester(a.view, 900, 920)
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			pin, pinOK := v.Find(l10n.T("Pinned folders"))
			feed, feedOK := v.Find("Synthetic Home shelf")
			if !pinOK || !feedOK || pin.Y >= feed.Y {
				t.Fatalf("initial Home order is not the existing order: %+v / %+v", pin, feed)
			}
			oldPin, ok := v.AccessByRole(ui.RoleButton, "Pinned fixture folder")
			if !ok {
				t.Fatal("baseline pin has no interactive card")
			}
			oldX, oldY := int(oldPin.Bounds.X+oldPin.Bounds.W*.27), int(oldPin.Bounds.Y+oldPin.Bounds.H*.32)
			click(t, v, l10n.T("Edit Home"))
			label := l10n.T("Show section") + ": Synthetic Home shelf"
			toggle, ok := v.AccessByRole(ui.RoleSwitch, label)
			if !ok || !toggle.Checked {
				t.Fatal("current shelf visibility is not exposed as a real switch")
			}
			for i := 0; i < 38 && !v.Focused(label); i++ {
				v.Key(0, ui.KeyTab)
			}
			if !v.Focused(label) {
				t.Fatal("could not reach the visibility switch by keyboard")
			}
			v.Key(0, ui.KeySpace)
			v.Frame()
			if a.homeLayout.draft.shows(homeFeedPrefix+a.homeSections[0].URI, false) {
				t.Fatalf("Space did not change draft visibility: %+v", a.homeLayout.draft.Visible)
			}
			click(t, v, l10n.T("Cancel"))
			if !v.HasText("Synthetic Home shelf") {
				t.Fatal("Cancel applied the draft")
			}
			click(t, v, l10n.T("Edit Home"))
			move := l10n.T("Move down") + ": " + l10n.T("Pinned folders")
			for i := 0; i < 3; i++ {
				click(t, v, move)
				v.Frame()
			}
			// Snapshot the settled layout with the pointer away from controls.
			v.Move(1, 909)
			v.Advance(650 * time.Millisecond)
			v.Frame()
			if lang == "ar" {
				saveTestFrame(t, v, "home-layout-editor-ar.png")
			}
			if _, visible := v.AccessByRole(ui.RoleButton, "Pinned fixture folder"); visible {
				t.Fatal("an outgoing Home card is still keyboard navigable while editing")
			}
			click(t, v, l10n.T("Save"))
			v.Frame()
			pin, pinOK = v.Find(l10n.T("Pinned folders"))
			feed, feedOK = v.Find("Synthetic Home shelf")
			if !pinOK || !feedOK || pin.Y <= feed.Y+feed.H || !a.folders.store.folder(1).ShowOnHome {
				t.Fatalf("pin shelf failed to move independently of membership: %+v / %+v", pin, feed)
			}
			immediate := v.Image().RGBAAt(oldX, oldY)
			if lang == "en" {
				saveTestFrame(t, v, "home-layout-pins-immediate-en.png")
			}
			if _, visible := v.AccessByRole(ui.RoleButton, l10n.T("Move down")+": "+l10n.T("Pinned folders")); visible {
				t.Fatal("an outgoing editor row is still keyboard navigable after Save")
			}
			v.Move(1, 909)
			v.Advance(650 * time.Millisecond)
			v.Frame()
			pin, pinOK = v.Find(l10n.T("Pinned folders"))
			feed, feedOK = v.Find("Synthetic Home shelf")
			if !pinOK || !feedOK || pin.Y <= feed.Y+feed.H {
				t.Fatalf("the settled pin shelf lost the saved order: %+v / %+v", pin, feed)
			}
			if lang == "en" {
				settled := v.Image().RGBAAt(oldX, oldY)
				if max(int(immediate.R)-int(settled.R), int(settled.R)-int(immediate.R)) > 25 {
					t.Fatalf("outgoing pin remained visible at its old position: first=%v settled=%v", immediate, settled)
				}
				saveTestFrame(t, v, "home-layout-pins-reordered-en.png")
			}
			onDisk, err := readHomeLayout(a.homeLayout.path)
			if err != nil || len(onDisk.Order) != 4 || onDisk.Order[3] != homePinnedID {
				t.Fatalf("persisted layout order = %+v, %v", onDisk, err)
			}
			click(t, v, l10n.T("Edit Home"))
			click(t, v, l10n.T("Restore Home layout"))
			click(t, v, l10n.T("Save"))
			v.Frame()
			pin, pinOK = v.Find(l10n.T("Pinned folders"))
			feed, feedOK = v.Find("Synthetic Home shelf")
			if !pinOK || !feedOK || pin.Y >= feed.Y || !a.settings.HideHomeShortcuts {
				t.Fatalf("reset did not recover the default without mutating legacy settings: %+v / %+v", pin, feed)
			}
			if a.pl.Playing() || a.folders.store.folder(1) == nil || !a.folders.store.folder(1).ShowOnHome {
				t.Fatal("editing Home affected playback or pin membership")
			}
			saveTestFrame(t, v, "home-layout-"+lang+".png")
		})
	}
}
