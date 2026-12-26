package app

import (
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func (a *app) activeProfilePlaylist(account, person, uri string) *spotify.Playlist {
	if account == "" || account != a.playlistFolderAccount() || account == person || !validFriendID(person) ||
		!validFolderPlaylist(uri) || a.route.page != pageUser || a.route.user != person {
		return nil
	}
	profile := a.users[person]
	if profile == nil || profile.ID != person {
		return nil
	}
	for i := range profile.Playlists {
		if profile.Playlists[i].ID == uri {
			return &profile.Playlists[i]
		}
	}
	return nil
}

func (a *app) publicProfilePlaylistMenu(m *ui.Menu, account, person, uri string) {
	pl := a.activeProfilePlaylist(account, person, uri)
	if pl == nil {
		return
	}
	saved := a.knownLibraryCollection(uri)
	label := l10n.T("Save to Library")
	if saved {
		label = l10n.T("In your library")
	}
	if m.Item(label).Icon(a.menuIcon(iconPlus)).Disabled(saved).Chosen() {
		if current := a.activeProfilePlaylist(account, person, uri); current != nil && !a.knownLibraryCollection(uri) {
			a.toggleSaved(current)
		}
		return
	}
	a.addCollectionToFolderMenu(m, account, uri, func() *spotify.Playlist {
		return a.activeProfilePlaylist(account, person, uri)
	})
}

// Resolve the playlist again on selection so a stale menu can never write to
// a different person's local folders or add a collection after navigating.
func (a *app) addCollectionToFolderMenu(m *ui.Menu, account, uri string, currentPlaylist func() *spotify.Playlist) {
	m.Submenu(l10n.T("Add to folder"), func(sub *ui.Menu) {
		if currentPlaylist() == nil {
			return
		}
		v := &a.folders
		if !v.loaded || v.account != account || v.loadFailed {
			a.loadPlaylistFolders()
		}
		if v.account != account || v.loadFailed || v.path == "" {
			sub.Item(l10n.T("Local folders could not be opened. Existing data was kept.")).Disabled(true)
			return
		}
		if len(v.store.Folders) == 0 {
			sub.Item(l10n.T("No folders yet.")).Disabled(true)
			return
		}
		for _, folder := range v.store.Folders {
			disabled := folderHasMember(&folder, uri) || len(folder.Playlists) >= maxFolderPlaylists
			if sub.Item(folder.Name).Icon(a.menuIcon(folderIcon)).Disabled(disabled).Chosen() && !disabled {
				if current := currentPlaylist(); current != nil {
					notice := "Playlist added to folder."
					if err := a.addNamedLocalPlaylistToFolder(account, folder.ID, uri, current.DisplayName()); err != nil {
						notice = "Could not add playlist to folder."
					}
					a.toast = l10n.T(notice)
					a.redraw()
				}
				return
			}
		}
	}).Icon(a.menuIcon(folderIcon))
}
