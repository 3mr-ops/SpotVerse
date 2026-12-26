package app

import (
	"slices"
	"strings"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// followPlaylist keeps a playlist in the listener's library or not; tests
// replace it. Albums and podcasts go through saveToLibrary.
var followPlaylist = spotify.FollowPlaylist

// isSaved reports whether the listener keeps the album, playlist or
// podcast id in their library, as the sidebar lists it.
func (a *app) isSaved(id string) bool {
	return slices.ContainsFunc(a.saved, func(p spotify.Playlist) bool { return p.ID == id })
}

// toggleSaved keeps pl in the listener's library, or takes it out: at once
// in the sidebar, then with Spotify, which may refuse: it goes back then.
func (a *app) toggleSaved(pl *spotify.Playlist) {
	if a.profile == nil {
		a.showMain()
		a.openLogin()
		return
	}
	save := !a.isSaved(pl.ID)
	uri, user, epoch := pl.ID, a.profile.UserID, a.libraryEpoch
	kept := *pl
	kept.Tracks = nil
	if save {
		a.setLibrarySaved(append([]spotify.Playlist{kept}, a.saved...))
	} else {
		a.setLibrarySaved(slices.DeleteFunc(slices.Clone(a.saved), func(p spotify.Playlist) bool { return p.ID == uri }))
	}
	go func() {
		var err error
		if strings.HasPrefix(uri, "spotify:playlist:") {
			err = followPlaylist(user, uri, save)
		} else {
			err = saveToLibrary(uri, save)
		}
		a.post(func() {
			if epoch != a.libraryEpoch {
				return
			}
			if err != nil {
				if save {
					a.setLibrarySaved(slices.DeleteFunc(slices.Clone(a.saved), func(p spotify.Playlist) bool { return p.ID == uri }))
				} else if !a.isSaved(uri) {
					a.setLibrarySaved(append([]spotify.Playlist{kept}, a.saved...))
				}
				a.toast = l10n.T("Action failed. Please try again later.")
				return
			}
			if save {
				a.toast = l10n.T("Saved")
			} else {
				a.toast = l10n.T("Removed from Library")
			}
		})
	}()
}
