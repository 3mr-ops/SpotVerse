package app

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

func TestBroadcastGridGeometryNoGuttersOrClippedPicks(t *testing.T) {
	d := defaultHomeLayout().broadcast()
	permutation, _ := d.move(broadcastFolders, broadcastFeatured)
	extreme, _ := permutation.resize(broadcastFolders, broadcastFeatured, 99)
	for _, prefs := range []broadcastHomePrefs{d, permutation, extreme} {
		if !prefs.valid() {
			t.Fatalf("invalid board setup: %+v", prefs)
		}
		for _, width := range []float32{320, 420, 659, 660, 719, 720, 880, 939, 940, 1000, 1360, 1800} {
			for _, count := range []int{0, 1, 3} {
				g := broadcastLayoutFor(width, count != 0, count > 1, prefs)
				got := g.visibleOrder()
				want := prefs.Order[:]
				if count == 0 {
					want = []broadcastModule{broadcastFolders}
				} else if count == 1 {
					want = slices.DeleteFunc(slices.Clone(want), func(id broadcastModule) bool { return id == broadcastPicks })
				}
				if !slices.Equal(got, want) {
					t.Fatalf("modules dropped or reordered at %g, %d items: %v vs %v", width, count, got, want)
				}
				for _, row := range g.rows[:g.count] {
					rowW := g.gap * float32(row.count-1)
					for _, slot := range row.modules() {
						rowW += slot.width
						if row.count > 1 && slot.width+.01 < broadcastMinWidth(slot.id) {
							t.Fatalf("clipped module in multi-column board at %g: %+v", width, row)
						}
					}
					if math.Abs(float64(rowW-width)) > .01 || width < 650 && row.count != 1 {
						t.Fatalf("grid clipped or underfilled its board at %g, %d items: %+v", width, count, row)
					}
				}
			}
		}
	}
}

func TestBroadcastBoardEditSaveCancelAndReopen(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language = lang
			a.settings.AppTheme, a.settings.CarbonHome = carbonThemeID, carbonGridHome
			a.settings.path = filepath.Join(t.TempDir(), "settings.json")
			a.homeSections = matrixProofShelves(a, false)
			a.route = route{page: pageHome}
			paths := fakePlaylistFolderPaths(t)
			const first, second = "Solo piano", "Road trips"
			if _, err := changePlaylistFolderStore(paths(a.profile.UserID), func(s *playlistFolderStore) error {
				for _, name := range []string{first, second, "Full shelf only"} {
					if err := s.makeFolder(name); err != nil {
						return err
					}
					s.Folders[len(s.Folders)-1].ShowOnHome = true
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			rtl := lang == "ar"
			uiView := ui.NewTesterWith(a.view, 1440, 880, ui.TesterOptions{
				Dark: true, Preferences: ui.Preferences{ReduceMotion: true},
			})
			if rtl {
				uiView.SetDirection(ui.RightToLeft)
			}
			uiView.Frame()
			uiView.Advance(300 * time.Millisecond)
			pinLabel := l10n.T("Pinned folders") + ": " + second
			if _, ok := uiView.AccessByRole(ui.RoleButton, first); !ok {
				t.Fatal("standalone stacked folders were removed")
			}
			if _, ok := uiView.AccessByRole(ui.RoleButton, l10n.T("Pinned folders")+": Full shelf only"); ok {
				t.Fatal("the compact widget duplicated more than two full shelf links")
			}
			click(t, uiView, pinLabel)
			if a.route.page != pagePlaylistFolders || a.route.folderID != 2 || a.folders.current != 2 {
				t.Fatalf("pinned shortcut did not open the exact folder: %+v", a.route)
			}
			a.back()
			uiView.Frame()
			uiView.Advance(300 * time.Millisecond)

			edit, title := l10n.T("Edit Home"), l10n.T("Playlist folders")
			dir := "Move left"
			if rtl {
				dir = "Move right"
			}
			move, wider := l10n.T(dir)+": "+title, l10n.T("Make wider")+": "+title
			path := homeLayoutPath(a.settings.path, a.profile.UserID)
			start := a.homeLayoutState().saved.broadcast()

			click(t, uiView, edit)
			// The draft shows movable widgets but cannot open a playlist or folder.
			if _, ok := uiView.AccessByRole(ui.RoleButton, pinLabel); ok {
				t.Fatal("live link leaked into the editable preview")
			}
			click(t, uiView, move)
			drag := l10n.T("Drag module") + ": " + title
			target := l10n.T("Drag module") + ": " + l10n.T("Featured collection")
			startDrag, foundDrag := uiView.Find(drag)
			endDrag, foundTarget := uiView.Find(target)
			if !foundDrag || !foundTarget {
				t.Fatal("cannot find the actual widget drag handles")
			}
			x, y := startDrag.X+startDrag.W/2, startDrag.Y+startDrag.H/2
			tx, ty := endDrag.X+endDrag.W/2, endDrag.Y+endDrag.H/2
			uiView.Press(x, y)
			uiView.Move(x, y+9)
			uiView.Move(tx, ty)
			uiView.Frame()
			uiView.Release(tx, ty)
			uiView.Frame()
			if a.homeLayout.draft.broadcast().Order[0] != broadcastFolders {
				t.Fatal("dropping a widget did not reorder the live draft")
			}
			grip, foundGrip := uiView.Find(l10n.T("Drag to resize module") + ": " + title)
			if !foundGrip {
				t.Fatal("no horizontal resize grip was drawn")
			}
			x, y = grip.X+grip.W/2, grip.Y+grip.H/2
			dx := float32(68)
			if rtl {
				dx = -dx
			}
			uiView.Press(x, y)
			uiView.Move(x+dx/2, y)
			uiView.Move(x+dx, y)
			uiView.Frame()
			uiView.Release(x+dx, y)
			uiView.Frame()
			draft := a.homeLayout.draft.broadcast()
			if draft.Order[0] != broadcastFolders || draft.Weights[broadcastFolders-1] <= start.Weights[broadcastFolders-1] {
				t.Fatalf("editor move/resize did not update draft: %+v", draft)
			}
			if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("draft changes were written before Save")
			}
			saveTestFrame(t, uiView, "broadcast-board-edit-"+lang+".png")
			click(t, uiView, l10n.T("Cancel"))
			if a.homeLayout.editing || a.homeLayout.saved.broadcast() != start {
				t.Fatal("Cancel did not restore the previous board")
			}

			click(t, uiView, edit)
			click(t, uiView, move)
			click(t, uiView, move)
			click(t, uiView, wider)
			want := a.homeLayout.draft.broadcast()
			click(t, uiView, l10n.T("Save"))
			saved, err := readHomeLayout(path)
			if a.homeLayout.editing || err != nil || saved.broadcast() != want {
				t.Fatalf("Save did not persist the exact edited board: %+v / %v", saved, err)
			}
			a.homeLayout = homeLayoutPanel{} // reopen from disk
			uiView.Frame()
			if a.homeLayout.saved.broadcast() != want {
				t.Fatal("reopening Home discarded the saved widget sizes/order")
			}
			before, has := uiView.AccessByRole(ui.RoleButton, pinLabel)
			if !has || (before.Bounds.X < 720) == rtl {
				t.Fatalf("saved board didn't place folders at the leading edge: %+v", before)
			}
			saveTestFrame(t, uiView, "broadcast-board-saved-"+lang+".png")
			uiView.SetSize(730, 780)
			uiView.Frame()
			click(t, uiView, edit)
			if _, ok := uiView.AccessByRole(ui.RoleButton, l10n.T("Move down")+": "+title); !ok {
				t.Fatal("compact editor did not adapt its move controls to a stacked layout")
			}
			if _, ok := uiView.AccessByRole(ui.RoleButton, wider); ok {
				t.Fatal("compact editor exposed a nonfunctional side-to-side resize")
			}
			uiView.Key(0, ui.KeyEscape)
			uiView.Frame()
			if a.homeLayout.editing || a.homeLayout.saved.broadcast() != want {
				t.Fatal("Escape changed the saved board")
			}
		})
	}
}

func TestBroadcastLayoutStoreRejectsCrossSessionEdits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "home.json")
	before := defaultHomeLayout()
	after := before.clone()
	p := after.broadcast()
	p, _ = p.move(broadcastFolders, broadcastFeatured)
	after.Broadcast = &p
	if err := saveHomeLayout(path, before, after); err != nil {
		t.Fatal(err)
	}
	stale := before.clone()
	stale.setShown(homePinnedID, false)
	if err := saveHomeLayout(path, before, stale); err == nil {
		t.Fatal("stale preferences replaced the saved Broadcast layout")
	}
	bad := after.clone()
	bad.Broadcast.Weights[0] = 0
	if after.Broadcast.Weights[0] == 0 || saveHomeLayout(path, after, bad) == nil {
		t.Fatal("invalid widths or shared draft memory damaged saved preferences")
	}
}
