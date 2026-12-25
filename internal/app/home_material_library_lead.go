package app

import (
	"slices"
	"strings"

	"vinyl/internal/spotify"
)

// The Material lead remembers a single successful explicit Library open.
// This is account-session navigation, not playback or persisted history.
type materialLibraryLeadState struct {
	owner   string
	account int
	waiting string
	item    *spotify.Playlist
}

func (a *app) openLibraryPlaylist(uri string) {
	target := route{page: pagePlaylist, playlist: uri}
	changed := a.route != target
	a.open(target)
	if changed && a.route == target {
		a.rememberMaterialLibraryOpen(uri)
	}
}

func (a *app) rememberMaterialLibraryOpen(uri string) {
	owner := a.playlistFolderAccount()
	if !a.materialTheme() || owner == "" || !homeResumeCollection(uri) {
		return
	}
	s := &a.materialLibraryLead
	if s.owner != owner || s.account != a.accountGen {
		*s = materialLibraryLeadState{owner: owner, account: a.accountGen}
	}
	s.waiting = uri
	if pl := a.playlists[uri]; pl != nil {
		a.finishMaterialLibraryOpen(a.accountGen, uri, pl, nil)
	}
}

func (a *app) finishMaterialLibraryOpen(account int, uri string, pl *spotify.Playlist, err error) {
	s := &a.materialLibraryLead
	if s.waiting == "" || s.waiting != uri || account != s.account || account != a.accountGen ||
		s.owner == "" || s.owner != a.playlistFolderAccount() {
		return
	}
	s.waiting = ""
	if err == nil && pl != nil && pl.ID == uri && strings.TrimSpace(pl.Name) != "" {
		// Copy only the card identity, never retain a queue or a playlist's tracks.
		s.item = &spotify.Playlist{ID: pl.ID, Name: pl.Name, CoverURL: pl.Cover()}
	}
}

func (a *app) materialHomeShortcutItems() ([]spotify.HomeItem, string) {
	items := a.gridItems()
	s := &a.materialLibraryLead
	if s.item == nil || s.owner == "" || s.owner != a.playlistFolderAccount() || s.account != a.accountGen {
		resume, _ := a.homeResumeItem()
		return items, resume.ID()
	}
	g := spotify.HomeItem{List: s.item}
	i := slices.IndexFunc(items, func(item spotify.HomeItem) bool { return item.ID() == g.ID() })
	if i < 0 {
		if len(items) < shortcutsMax {
			items = append(items, spotify.HomeItem{})
		}
		i = len(items) - 1
	}
	copy(items[1:i+1], items[:i])
	items[0] = g
	return items, g.ID()
}
