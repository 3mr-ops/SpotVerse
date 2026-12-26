package app

import (
	"strings"

	"vinyl/internal/spotify"
)

type libraryMembership struct {
	account string
	ids     map[string]struct{}
}

func (a *app) setLibraryMine(mine []spotify.Playlist) {
	a.mine = mine
	a.libraryMembership = libraryMembership{}
	a.invalidateFolderPlaylistIndex()
}

func (a *app) setLibrarySaved(saved []spotify.Playlist) {
	a.saved = saved
	a.libraryMembership = libraryMembership{}
	a.invalidateFolderPlaylistIndex()
}

func (a *app) resetLibraryCollections() {
	a.libraryEpoch++
	a.setLibraryMine(nil)
	a.setLibrarySaved(nil)
}

// knownLibraryCollection uses an index of the sidebar's existing snapshots.
// Snapshot replacement or mutation invalidates it, never ordinary frames.
func (a *app) knownLibraryCollection(uri string) bool {
	if a.profile == nil || a.profile.UserID == "" {
		a.libraryMembership = libraryMembership{}
		return false
	}
	if uri == "spotify:album:" || uri == "spotify:playlist:" ||
		!strings.HasPrefix(uri, "spotify:album:") && !strings.HasPrefix(uri, "spotify:playlist:") {
		return false
	}
	if a.libraryMembership.account != a.profile.UserID {
		ids := make(map[string]struct{}, len(a.mine)+len(a.saved))
		for _, p := range a.mine {
			if strings.HasPrefix(p.ID, "spotify:playlist:") && p.ID != "spotify:playlist:" {
				ids[p.ID] = struct{}{}
			}
		}
		for _, p := range a.saved {
			if strings.HasPrefix(p.ID, "spotify:playlist:") && p.ID != "spotify:playlist:" ||
				strings.HasPrefix(p.ID, "spotify:album:") && p.ID != "spotify:album:" {
				ids[p.ID] = struct{}{}
			}
		}
		a.libraryMembership = libraryMembership{account: a.profile.UserID, ids: ids}
	}
	_, ok := a.libraryMembership.ids[uri]
	return ok
}
