package app

import (
	"errors"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// albumHeaderMenu is the album's own More menu; playlist edit and audit
// commands have no meaning here. Use the record's order, even while the
// visible track table is sorted or filtered.
func (a *app) albumHeaderMenu(m *ui.Menu, album *spotify.Playlist, shareURL string) {
	b := a.nativeMenu(m)
	if a.canSaveCollection(album) {
		a.collectionSaveItem(b, album)
	}
	a.collectionQueueItem(b, album)
	// The album artist is not necessarily the artist of track one.
	if len(album.Artists) > 0 && album.Artists[0].ID != "" {
		seed := artistURI(album.Artists[0].ID)
		if id, ok := strings.CutPrefix(seed, "spotify:artist:"); ok && id != "" && !strings.ContainsAny(id, ":/ ?#") {
			if b.item(l10n.T("Go to artist radio"), iconRadio) {
				from, epoch := a.route, a.libraryEpoch
				lookupAlbumRadio(a, seed, func(uri string, err error) {
					if a.route != from || a.libraryEpoch != epoch {
						return // don't send the listener back after navigation/sign-out
					}
					radio := spotify.Playlist{ID: uri}
					if err != nil || !strings.HasPrefix(uri, "spotify:playlist:") || radio.URL() == "" {
						a.toast = l10n.T("Could not open artist radio")
						return
					}
					// Opening the station is navigation, not a Play command.
					a.goTo(route{page: pagePlaylist, playlist: uri})
				})
			}
		}
	}
	a.collectionPlaylistItem(b, album)
	b.separator()
	b.submenu(l10n.T("Share"), iconLink, func(sub menuBuilder) {
		if sub.item(l10n.T("Copy link"), iconLink) {
			a.copyCollectionLink(shareURL)
		}
	})
	a.collectionAppearanceMenu(m, album)
}

func (a *app) copyCollectionLink(url string) {
	if err := copyText(url); err != nil {
		a.toast = l10n.T("Could not copy link")
	} else {
		a.toast = l10n.T("Link copied")
	}
}

// A playlist's credited owner can be known before "My Playlists" finishes
// loading. Never offer to unfollow an owned playlist through that gap.
func (a *app) canSaveCollection(pl *spotify.Playlist) bool {
	return a.profile != nil && !pl.Liked() && a.editable(pl.ID) == nil &&
		!(strings.HasPrefix(pl.ID, "spotify:playlist:") && pl.Owner != "" && pl.Owner == a.profile.UserID)
}

func (a *app) collectionSaveItem(b menuBuilder, pl *spotify.Playlist) {
	label, icon := l10n.T("Save to Library"), iconPlus
	if a.isSaved(pl.ID) {
		label, icon = l10n.T("Remove from Library"), iconCheck
	}
	if b.item(label, icon) {
		a.toggleSaved(pl)
	}
}

// Use the canonical collection order, never the filtered/sorted view. Queue
// accepts playable episodes too; playlist writes accept song references only.
func (a *app) collectionQueueItem(b menuBuilder, pl *spotify.Playlist) {
	eligible := func(t spotify.Track) bool { return t.ID != "" && t.Playable() }
	if slices.ContainsFunc(pl.Tracks, eligible) && b.item(l10n.T("Add to queue"), iconQueue) && a.canPlay() {
		a.queueCollectionTracks(selectedCollectionTracks(pl.Tracks, eligible))
	}
}

func (a *app) collectionPlaylistItem(b menuBuilder, pl *spotify.Playlist) {
	eligible := func(t spotify.Track) bool { return t.ID != "" && !t.Episode }
	if a.profile != nil && slices.ContainsFunc(pl.Tracks, eligible) {
		a.buildAddToPlaylist(b, pl.ID, func() []spotify.Track { return selectedCollectionTracks(pl.Tracks, eligible) })
	}
}

// Snapshot only on selection, never while displaying a large collection's menu.
func selectedCollectionTracks(tracks []spotify.Track, eligible func(spotify.Track) bool) []spotify.Track {
	out := make([]spotify.Track, 0, len(tracks))
	for _, tr := range tracks {
		if eligible(tr) {
			out = append(out, tr)
		}
	}
	return out
}

func (a *app) playlistHeaderExtras(m *ui.Menu, pl *spotify.Playlist) {
	b := a.nativeMenu(m)
	if a.canSaveCollection(pl) {
		a.collectionSaveItem(b, pl)
	}
	a.collectionQueueItem(b, pl)
	a.collectionPlaylistItem(b, pl)
	if account := a.playlistFolderAccount(); account != "" && validFolderPlaylist(pl.ID) {
		a.addCollectionToFolderMenu(m, account, pl.ID, func() *spotify.Playlist {
			if a.route.page != pagePlaylist || a.route.playlist != pl.ID || a.playlistFolderAccount() != account {
				return nil
			}
			return a.playlists[pl.ID]
		})
	}
	if validFriendID(pl.Owner) && b.item(l10n.T("Go to playlist creator"), iconUser) {
		a.goTo(route{page: pageUser, user: pl.Owner})
	}
	b.separator()
}

// Resolve the actual artist station, without changing the current queue.
var lookupAlbumRadio = func(a *app, seed string, got func(string, error)) {
	go func() {
		uri, err := spotify.Radio(seed)
		a.post(func() { got(uri, err) })
	}()
}

func (a *app) queueCollectionTracks(songs []spotify.Track) {
	if a.isRemote() || a.spotifyOwnsUpNext() {
		// Put the entire append in a single serialized worker job. Firing one
		// job per track silently drops the end of long albums when the bounded
		// Connect channel fills up. Never rebuild a partial provider snapshot.
		state := a.connect
		if state == nil || state.client == nil || state.lost || !state.observer || !state.receiver {
			a.toast = l10n.T("Connect is reconnecting. Please wait.")
			return
		}
		state.mu.RLock()
		target := state.cluster.Active
		state.mu.RUnlock()
		if target == "" {
			target = state.client.ID
		}
		a.connectJob(func() error {
			for _, track := range songs {
				select {
				case <-state.done:
					return nil // don't continue after disconnect/sign-out
				default:
				}
				state.mu.RLock()
				active := state.cluster.Active
				state.mu.RUnlock()
				if active == "" {
					active = state.client.ID
				}
				if active != target {
					return errors.New(l10n.T("Queueing stopped because the playback device changed."))
				}
				body := map[string]any{"track": map[string]any{"uri": track.URI(), "metadata": map[string]string{"is_queued": "true"}, "provider": "queue"}}
				if err := connectCommand(state.client, target, "add_to_queue", body); err != nil {
					return err // previous tracks may be accepted; do not retry/duplicate them
				}
			}
			a.post(func() {
				if a.connect == state {
					a.toast = l10n.T("Added to queue")
				}
			})
			return nil
		})
		return
	}
	if a.pl.Current() == nil {
		// As with a single track, queuing into an empty player starts it.
		// A single request preserves the remaining tracks even during handoff.
		a.playQueue(songs, 0)
		return
	}
	if a.pl.AppendLocalTracks(songs) {
		a.toast = l10n.T("Added to queue")
	} else {
		a.toast = l10n.T("These songs are already in the queue")
	}
}
