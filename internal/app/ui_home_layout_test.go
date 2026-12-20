package app

import (
	"image"
	"image/color"
	"image/draw"
	"maps"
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
			shelf := &a.homeSections[0]
			shelf.Title, shelf.URI = "Synthetic Home shelf", "spotify:section:home-editor-test"
			const cachedURL = "synthetic:inline-home-visible-art"
			const artworkRed, artworkGreen, artworkBlue = 231, 35, 108
			poster := image.NewRGBA(image.Rect(0, 0, 48, 48))
			draw.Draw(poster, poster.Bounds(), image.NewUniform(color.RGBA{R: artworkRed, G: artworkGreen, B: artworkBlue, A: 255}), image.Point{}, draw.Src)
			playlist := shelf.Items[0].List
			playlist.Name, playlist.CoverURL = "Cached artwork fixture", cachedURL
			cached := &artwork{bmp: ui.NewBitmap(poster)}
			// The shelf's actual rendered sizes resolve to different
			// 256/320 pixel tiers in the wide and compact fixtures.
			for _, pixels := range []int{256, 320} {
				a.art.art[regularCoverRequest(cachedURL, pixels)] = cached
			}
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
			width := 1050
			if lang == "ar" {
				width = 760
				a.settings.IconPack = "instrument"
			}
			view := ui.NewTester(a.view, width, 1050)
			// The production EN path uses ordinary motion. For the compact
			// Arabic path, settle the platform preference/RTL change before
			// opening Edit, as already configured on the desktop.
			if lang == "ar" {
				view.SetDirection(ui.RightToLeft)
				view.SetPreferences(ui.Preferences{ReduceMotion: true})
			}
			view.Advance(time.Second)
			view.Frame()
			pin, pinOK := view.Find(l10n.T("Pinned folders"))
			feed, feedOK := view.Find(shelf.Title)
			if !pinOK || !feedOK || pin.Y >= feed.Y {
				t.Fatalf("initial Home order is not the existing order: %+v / %+v", pin, feed)
			}
			editTitle := l10n.T("Edit Home")
			movePin := l10n.T("Section options") + ": " + l10n.T("Pinned folders")
			dragPin := l10n.T("Drag section") + ": " + l10n.T("Pinned folders")
			feedMenu := l10n.T("Section options") + ": " + shelf.Title
			showFeed := l10n.T("Show section") + ": " + shelf.Title
			const feedID = homeFeedPrefix + "spotify:section:home-editor-test"
			coverInk := func() (int, image.Rectangle) {
				var painted int
				var bounds image.Rectangle
				ink := view.Image()
				for x := 0; x < ink.Bounds().Dx(); x += 2 {
					for y := 0; y < ink.Bounds().Dy(); y += 2 {
						px := ink.RGBAAt(x, y)
						if px.R == artworkRed && px.G == artworkGreen && px.B == artworkBlue {
							painted++
							bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
						}
					}
				}
				return painted, bounds
			}
			normalInk, normalBounds := coverInk()
			if normalInk < 120 {
				t.Fatal("the normal Home fixture didn't render its cached cover")
			}
			click(t, view, editTitle)
			// A newly visible art miss in the draft never invokes either loader.
			beforeArt := maps.Clone(a.art.busy)
			missing := shelf.Items[1].List
			missing.CoverURL = "synthetic:inline-home-not-preloaded"
			view.Frame()
			if !a.homeLayout.editing || !view.HasText(movePin) || !view.HasText(feedMenu) {
				t.Fatal("real sections do not have their own inline controls")
			}
			if _, ok := view.AccessByRole(ui.RoleButton, playlist.Name); ok {
				t.Fatal("a preview card was left navigable while editing")
			}
			if _, ok := view.AccessByRole(ui.RoleButton, "Pinned fixture folder"); ok {
				t.Fatal("a preview folder was left navigable while editing")
			}
			// Verify actual already-cached cover pixels, not just section labels.
			painted, draftBounds := coverInk()
			if painted < 120 || !maps.Equal(a.art.busy, beforeArt) || a.pl.Playing() {
				t.Fatalf("inline draft lost cached art, queued more art, or played: pixels=%d before=%v after=%v", painted, beforeArt, a.art.busy)
			}
			// Even without advancing the clock after opening Edit, only the
			// draft cover should be painted. A copy at its former browse
			// position would stretch this one-cover bounding box upward.
			if draftBounds.Min.Y <= normalBounds.Min.Y+20 || draftBounds.Dy() > normalBounds.Dy()+3 {
				t.Fatalf("normal and draft Home overlap on entry: normal %+v, draft %+v", normalBounds, draftBounds)
			}
			saveTestFrame(t, view, "inline-home-"+lang+".png")
			for i := 0; i < 32 && !view.Focused(feedMenu); i++ {
				view.Key(0, ui.KeyTab)
			}
			if !view.Focused(feedMenu) {
				t.Fatal("could not reach the visibility action by keyboard")
			}
			view.Key(0, ui.KeyEnter)
			view.Key(0, ui.KeyEnd)
			if !view.Focused(l10n.T("Hide section")) {
				t.Fatal("could not select Hide section in the real menu by keyboard")
			}
			view.Key(0, ui.KeyEnter)
			view.Frame()
			if a.homeLayout.draft.shows(feedID, false) || view.HasText(feedMenu) || !view.HasText(l10n.T("Hidden sections")) {
				t.Fatal("hiding a section did not immediately update the actual Home")
			}
			click(t, view, l10n.T("Hidden sections"))
			click(t, view, showFeed)
			view.Frame()
			if !a.homeLayout.draft.shows(feedID, false) || !view.HasText(feedMenu) {
				t.Fatal("Hidden sections did not restore the real shelf")
			}

			start, found := view.Find(dragPin)
			target, targetOK := view.Find(feedMenu)
			if !found || !targetOK {
				t.Fatal("cannot find the real pinned and feed sections for drag")
			}
			sx, sy := start.X+start.W/2, start.Y+start.H/2
			tx, ty := target.X+target.W/2, target.Y+target.H/2
			view.Press(sx, sy)
			view.Move(sx, sy+9)
			view.Move(tx, ty)
			view.Frame()
			view.Release(tx, ty)
			view.Frame()
			if slices.Index(a.homeLayout.draft.Order, homePinnedID) <= slices.Index(a.homeLayout.draft.Order, feedID) ||
				len(a.homeLayout.saved.Order) != 0 {
				t.Fatalf("in-window drag did not update only the visible draft: %v / %v", a.homeLayout.draft.Order, a.homeLayout.saved.Order)
			}
			nowPin, pinOK := view.Find(movePin)
			nowFeed, feedOK := view.Find(feedMenu)
			if !pinOK || !feedOK || nowPin.Y <= nowFeed.Y {
				t.Fatalf("draft order is not visible before saving: %+v / %+v", nowPin, nowFeed)
			}
			_, movedBounds := coverInk()
			if movedBounds.Empty() || movedBounds.Min.Y >= draftBounds.Min.Y-20 || movedBounds.Dy() > draftBounds.Dy()+3 {
				t.Fatalf("Home painted the original and moved it at once: draft %+v, moved %+v", draftBounds, movedBounds)
			}
			saveTestFrame(t, view, "inline-home-reordered-"+lang+".png")
			missing.CoverURL = ""
			click(t, view, l10n.T("Cancel"))
			view.Frame()
			pin, pinOK = view.Find(l10n.T("Pinned folders"))
			feed, feedOK = view.Find(shelf.Title)
			if !pinOK || !feedOK || pin.Y >= feed.Y || len(a.homeLayout.saved.Order) != 0 {
				t.Fatalf("Cancel did not restore the previous Home: %+v / %+v", pin, feed)
			}

			click(t, view, editTitle)
			for i := 0; i < 25 && !view.Focused(movePin); i++ {
				view.Key(0, ui.KeyTab)
			}
			if !view.Focused(movePin) {
				t.Fatal("cannot focus the move menu")
			}
			view.Key(0, ui.KeyEnter)
			click(t, view, l10n.T("Move down"))
			view.Frame()
			if slices.Index(a.homeLayout.draft.Order, homePinnedID) <= slices.Index(a.homeLayout.draft.Order, feedID) {
				t.Fatalf("keyboard-accessible menu did not reorder the draft: %v", a.homeLayout.draft.Order)
			}
			click(t, view, l10n.T("Save"))
			view.Frame()
			onDisk, err := readHomeLayout(a.homeLayout.path)
			if err != nil || len(onDisk.Order) != 4 || onDisk.Order[3] != homePinnedID {
				t.Fatalf("persisted layout order = %+v, %v", onDisk, err)
			}
			if a.pl.Playing() || a.folders.store.folder(1) == nil || !a.folders.store.folder(1).ShowOnHome {
				t.Fatal("editing Home affected playback or pin membership")
			}
		})
	}
}
