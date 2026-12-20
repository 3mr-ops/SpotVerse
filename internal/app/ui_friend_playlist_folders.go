package app

import (
	"slices"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

func (a *app) activeFriendPlaylist(friend string, pick friendPick) bool {
	return a.route.page == pageFriends && a.friendPicksActive(friend) && pick.valid() &&
		pick.Kind == "playlist" && validFolderPlaylist(pick.uri()) &&
		slices.ContainsFunc(a.friends.shared.data.Friends[friend], func(saved friendPick) bool {
			return saved.Kind == pick.Kind && saved.ID == pick.ID
		})
}

func (a *app) friendPlaylistFolderButton(c *ui.Context, friend string, pick friendPick, title string) {
	v := &a.friends.shared
	uri := pick.uri()
	label := l10n.T("Add to folder")
	button := motionPrimaryButton(c, label).Label(label + ": " + title).FocusRing(true).
		Expanded(v.folderURI == uri).Disabled(!validFolderPlaylist(uri))
	if v.folderReturn == uri {
		button.Focus(ui.FocusOptions{})
		v.folderReturn = ""
	}
	space := button.Shortcut(0, ui.KeySpace)
	if !(button.Clicked() || space) || !a.activeFriendPlaylist(friend, pick) {
		return
	}
	if v.folderURI == uri {
		v.folderURI, v.focusFolder = "", false
		return
	}
	if !a.folders.loaded || a.folders.account != v.account || a.folders.loadFailed {
		// Read only this owner's existing local folder store, and only
		// when they request the chooser. No provider lookup is performed.
		a.loadPlaylistFolders()
	}
	v.folderURI, v.focusFolder, v.notice = uri, true, ""
}

func (a *app) friendPlaylistFolderChooser(c *ui.Context, friend string, pick friendPick) {
	v, f, p := &a.friends.shared, &a.folders, a.pal
	uri, owner := pick.uri(), v.account
	closePicker := func() {
		v.folderURI, v.focusFolder, v.folderReturn = "", false, uri
	}
	box := ui.Column(c).FillWidth().Gap(5).Padding(8).Radius(7).Border(1, p.hairline)
	if box.Shortcut(0, ui.KeyEscape) {
		closePicker()
		return
	}
	box.Children(func() {
		ui.Text(c.Key("title"), l10n.T("Choose folder")).TextColor(p.text).FontSize(13).FontWeight(650)
		if f.account != owner || f.loadFailed || f.path == "" {
			ui.Text(c.Key("unavailable"), l10n.T("Local folders could not be opened. Existing data was kept.")).
				TextColor(p.muted).FontSize(13)
		} else if len(f.store.Folders) == 0 {
			ui.Text(c.Key("empty"), l10n.T("No folders yet.")).TextColor(p.muted).FontSize(13)
		}
		for _, folder := range f.store.Folders {
			if f.account != owner || f.loadFailed || f.path == "" {
				break
			}
			inFolder := folderHasMember(&folder, uri)
			full := len(folder.Playlists) >= maxFolderPlaylists
			label := l10n.T("Choose folder") + ": " + folder.Name
			choice := motionButton(c.Key(folder.ID), folder.Name).Label(label).FocusRing(true).
				Disabled(inFolder || full)
			if inFolder {
				choice.Description(l10n.T("This playlist is already in this folder."))
			} else if full {
				choice.Description(l10n.T("Folder limit reached."))
			} else if v.focusFolder {
				choice.Focus(ui.FocusOptions{})
				v.focusFolder = false
			}
			space := choice.Shortcut(0, ui.KeySpace)
			if !inFolder && !full && (choice.Clicked() || space) && v.folderURI == uri && a.activeFriendPlaylist(friend, pick) {
				switch a.addLocalPlaylistToFolder(owner, folder.ID, uri) {
				case nil:
					closePicker()
					v.notice = "Playlist added to folder."
					a.toast = l10n.T(v.notice)
				case errFolderPlaylistDuplicate:
					v.notice = "This playlist is already in this folder."
				case errFolderFull:
					v.notice = "Folder limit reached."
				default:
					v.notice = "Could not add playlist to folder."
				}
				a.redraw()
				break
			}
		}
		cancel := motionButton(c.Key("cancel"), l10n.T("Cancel")).FocusRing(true)
		if v.focusFolder {
			cancel.Focus(ui.FocusOptions{})
			v.focusFolder = false
		}
		if cancel.Clicked() || cancel.Shortcut(0, ui.KeySpace) {
			closePicker()
		}
	})
}
