package app

import "vinyl/internal/spotify"

type folderPlaylistIndex struct {
	account string
	known   map[string]*spotify.Playlist
}

// Gallery, detail and pinned Home cards use the same read-only projection.
// Rebuild on an actual collection change, not on every scroll or hover.
func (a *app) knownFolderPlaylists() map[string]*spotify.Playlist {
	current := a.playlistFolderAccount()
	if current == "" {
		a.invalidateFolderPlaylistIndex()
		return nil
	}
	index := &a.folders.index
	if index.account != current || index.known == nil {
		*index = folderPlaylistIndex{account: current, known: a.buildFolderPlaylistIndex()}
	}
	return index.known
}

func isFolderPlaylist(pl *spotify.Playlist) bool {
	return pl != nil && validFolderPlaylist(pl.ID)
}

func (a *app) buildFolderPlaylistIndex() map[string]*spotify.Playlist {
	known := make(map[string]*spotify.Playlist)
	add := func(pl *spotify.Playlist) {
		if isFolderPlaylist(pl) {
			known[pl.ID] = pl
		}
	}
	for i := range a.mine {
		add(&a.mine[i])
	}
	for i := range a.saved {
		add(&a.saved[i])
	}
	// As before, loaded playlist pages win over sidebar summaries.
	for _, pl := range a.playlists {
		add(pl)
	}
	return known
}

func (a *app) invalidateFolderPlaylistIndex() {
	a.folders.index = folderPlaylistIndex{}
}

// Membership changes route through these helpers or setLibraryMine/
// setLibrarySaved. In-place title/cover changes are already visible through
// the stored pointer, and non-playlist details are never in this index.
func (a *app) setCachedPlaylist(id string, pl *spotify.Playlist) {
	if isFolderPlaylist(a.playlists[id]) || isFolderPlaylist(pl) {
		a.invalidateFolderPlaylistIndex()
	}
	a.playlists[id] = pl
}

func (a *app) deleteCachedPlaylist(id string) {
	if isFolderPlaylist(a.playlists[id]) {
		a.invalidateFolderPlaylistIndex()
	}
	delete(a.playlists, id)
}

func (a *app) resetCachedPlaylists() {
	a.playlists = map[string]*spotify.Playlist{}
	a.invalidateFolderPlaylistIndex()
}
