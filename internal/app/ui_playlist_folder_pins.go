package app

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

func (a *app) homePinnedFolders() []playlistFolder {
	account := a.playlistFolderAccount()
	if account == "" {
		return nil
	}
	if !a.folders.loaded || a.folders.account != account {
		a.loadPlaylistFolders()
	}
	if a.folders.loadFailed || a.folders.account != account {
		return nil
	}
	var out []playlistFolder
	for _, f := range a.folders.store.Folders {
		if f.ShowOnHome {
			out = append(out, f)
		}
	}
	slices.SortFunc(out, func(a, b playlistFolder) int { return cmp.Compare(a.ID, b.ID) })
	return out
}

func (a *app) folderHomeLink(account string, id int) {
	if account == "" || account != a.playlistFolderAccount() || a.folders.account != account {
		return
	}
	if f := a.folders.store.folder(id); f == nil || !f.ShowOnHome {
		return
	}
	a.goTo(route{page: pagePlaylistFolders, folderID: id, folderAccount: account})
}

func (a *app) homeFolderShelf(c *ui.Context, folders []playlistFolder) {
	if len(folders) == 0 {
		return
	}
	const gap float32 = 12
	w, _ := c.Size()
	w -= a.sidebarSize() + a.materialCompanion.width
	w = max(0, w-2*pagePad)
	// Fill the shelf before introducing another page. Previously the fixed
	// four-card limit hid pins even with room for a second set of cards.
	slots := min(12, max(1, int((w+gap)/178)))
	pages := (len(folders) + slots - 1) / slots
	v := &a.folders
	// A pointer standing still over a moving shelf is not an intentional
	// artwork hover. Do not start a bounce during scroll-driven frames.
	v.homeScrollMoving = a.pageScroll.Scrolling() || (v.homeScrollSeen && v.homeScrollY != a.pageScroll.Y)
	v.homeScrollSeen, v.homeScrollY = true, a.pageScroll.Y
	v.homePage = min(pages-1, max(0, v.homePage))
	start := slots * v.homePage
	selected := folders[start:min(len(folders), start+slots)]
	count := min(slots, len(folders))
	size := max(0, min(178, (w-float32(count-1)*gap)/float32(count)))
	if !a.homeLayout.preview && !a.homeLayout.editing {
		v.homeFolderRaster.beginShelf(selected, size)
		v.homeFolderRaster.moving = v.homeScrollMoving
		if v.homeScrollMoving {
			c.After(100 * time.Millisecond)
		}
	}
	known := a.knownFolderPlaylists()
	account := v.account
	ui.Column(c.Key("home-folder-shelf")).FillWidth().Gap(8).Margin(0, 0, 20, 0).Children(func() {
		ui.Row(c.Key("home-folder-shelf-heading")).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			a.homeShelfTitle(c, l10n.T("Pinned folders"))
			if pages > 1 {
				ui.Text(c.Key("folder-page"), fmt.Sprintf("%d / %d", v.homePage+1, pages)).
					FontSize(11).TextColor(a.pal.muted).Direction(ui.LeftToRight).SingleLine().Shrink(0)
				prev, next := navChevrons(c)
				if iconButton(c.Key("prev"), prev, 16, a.pal.muted, l10n.T("Previous folders")).FocusRing(true).Disabled(v.homePage == 0).Clicked() {
					v.homePage--
				}
				if iconButton(c.Key("next"), next, 16, a.pal.muted, l10n.T("Next folders")).FocusRing(true).Disabled(v.homePage+1 >= pages).Clicked() {
					v.homePage++
				}
			}
			if link(c.Key("manage"), l10n.T("Manage folders"), 12, a.pal.muted, a.pal.text).Clicked() {
				a.selectPlaylistFolder(0)
				a.goTo(route{page: pagePlaylistFolders})
			}
		})
		ui.Row(c.Key("pinned-folder-cards")).FillWidth().Gap(gap).AlignItems(ui.Start).FocusGroup(ui.Horizontal).Children(func() {
			for _, f := range selected {
				ui.Column(c.Key(f.ID)).Width(size).MinWidth(0).Shrink(1).Children(func() {
					a.folderCard(c.Key("pin"), f, known, func() { a.folderHomeLink(account, f.ID) })
				})
			}
		})
	})
}
