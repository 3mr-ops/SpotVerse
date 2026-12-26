package app

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/player"
	"vinyl/internal/spotify"
)

// The listener's own playlists: making them, renaming them, deleting them,
// and adding songs to them or taking songs out.

// These edit playlists with Spotify; tests replace them.
var (
	createPlaylist     = spotify.CreatePlaylist
	renamePlaylist     = spotify.RenamePlaylist
	addToPlaylist      = spotify.AddToPlaylist
	putInPlaylist      = spotify.PutInPlaylist
	removeFromPlaylist = spotify.RemoveFromPlaylist
	moveInPlaylist     = spotify.MoveInPlaylist
	deletePlaylist     = spotify.DeletePlaylist
)

// nameDialog asks for a playlist's name: a new one's, or one's new name.
type nameDialog struct {
	open   bool
	name   string
	rename string          // the playlist renamed, or "" to make one
	add    []spotify.Track // the songs to add to the playlist made, if any
	busy   bool            // Spotify is making the playlist
}

// deleteDialog asks whether to delete one of the listener's playlists.
type deleteDialog struct {
	open bool
	id   string
	name string
}

// editable returns the listener's playlist id if they may edit its songs
// and name, or nil: the liked songs' are their hearts'.
func (a *app) editable(id string) *spotify.Playlist {
	for i := range a.mine {
		if a.mine[i].ID == id && !a.mine[i].Liked() {
			return &a.mine[i]
		}
	}
	return nil
}

// playlistChanged forgets what was loaded of playlist id, which Spotify
// changed: loaded anew if shown, and the sidebar's covers with it.
func (a *app) playlistChanged(id string) {
	a.deleteCachedPlaylist(id)
	if a.route.page == pagePlaylist && a.route.playlist == id {
		a.loadPlaylist(id, false)
	}
	if a.profile != nil {
		a.loadMine(a.profile.UserID)
	}
}

// newPlaylist asks for the name of a playlist to make, then adds songs to
// it, if any. Signed out, it asks the listener to sign in.
func (a *app) newPlaylist(songs []spotify.Track) {
	if a.profile == nil {
		a.showMain()
		a.openLogin()
		return
	}
	a.naming = nameDialog{open: true, add: songs}
}

// startRename asks for a new name for the listener's playlist pl.
func (a *app) startRename(pl *spotify.Playlist) {
	a.naming = nameDialog{open: true, name: pl.Name, rename: pl.ID}
}

// submitName makes the playlist named, or renames one: at once in the app,
// as Spotify may refuse, when renaming.
func (a *app) submitName() {
	d := &a.naming
	name := strings.TrimSpace(d.name)
	if name == "" || d.busy || a.profile == nil {
		return
	}
	if d.rename != "" {
		id := d.rename
		d.open = false
		pl := a.editable(id)
		if pl == nil || pl.Name == name {
			return
		}
		old := pl.Name
		a.setPlaylistName(id, name)
		go func() {
			err := renamePlaylist(id, name)
			a.post(func() {
				if err != nil {
					a.setPlaylistName(id, old)
					a.toast = l10n.T("Could not rename the playlist. Please try again later.")
				}
			})
		}()
		return
	}
	d.busy = true
	add, user, epoch := d.add, a.profile.UserID, a.libraryEpoch
	go func() {
		pl, err := createPlaylist(user, name)
		a.post(func() {
			a.naming.busy = false
			if epoch != a.libraryEpoch {
				return
			}
			if err != nil {
				a.toast = l10n.T("Could not create the playlist. Please try again later.")
				return
			}
			a.naming.open = false
			// Under the liked songs, as Spotify lists the newest first.
			at := 0
			if len(a.mine) > 0 && a.mine[0].Liked() {
				at = 1
			}
			a.setLibraryMine(slices.Insert(a.mine, at, *pl))
			pl.Tracks = nil
			a.setCachedPlaylist(pl.ID, pl)
			a.open(route{page: pagePlaylist, playlist: pl.ID})
			if len(add) > 0 {
				a.addTo(pl.ID, add)
			}
		})
	}()
}

// confirmDelete asks whether to delete the listener's playlist pl.
func (a *app) confirmDelete(pl *spotify.Playlist) {
	a.deleting = deleteDialog{open: true, id: pl.ID, name: pl.Name}
}

// deleteChosen deletes the playlist the dialog asked about: at once from
// the sidebar, leaving its page, and then with Spotify, which may refuse:
// it comes back then.
func (a *app) deleteChosen() {
	id := a.deleting.id
	a.deleting.open = false
	i := slices.IndexFunc(a.mine, func(pl spotify.Playlist) bool { return pl.ID == id })
	if i < 0 || a.mine[i].Liked() || a.profile == nil {
		return
	}
	pl, user, epoch := a.mine[i], a.profile.UserID, a.libraryEpoch
	a.setLibraryMine(slices.Delete(slices.Clone(a.mine), i, i+1))
	// Leave no way back to its page, and leave it for the page before.
	gone := func(r route) bool { return r.page == pagePlaylist && r.playlist == id }
	a.history = slices.DeleteFunc(a.history, gone)
	a.forward = slices.DeleteFunc(a.forward, gone)
	if gone(a.route) {
		r := route{page: pageHome}
		if n := len(a.history); n > 0 {
			r, a.history = a.history[n-1], a.history[:n-1]
		}
		a.showAgain(r)
	}
	go func() {
		err := deletePlaylist(user, id)
		a.post(func() {
			if epoch != a.libraryEpoch {
				return
			}
			if err != nil {
				a.setLibraryMine(slices.Insert(a.mine, min(i, len(a.mine)), pl))
				a.toast = l10n.T("Could not delete. Please try again later.")
				return
			}
			a.deleteCachedPlaylist(id)
			a.toast = l10n.T("Playlist deleted")
		})
	}()
}

func (a *app) setPlaylistName(id, name string) {
	if pl := a.editable(id); pl != nil {
		pl.Name = name
	}
	if pl := a.playlists[id]; pl != nil {
		pl.Name = name
	}
}

// addTo adds songs to the listener's playlist pid, in one go; a toast says
// how it went. Spotify would list a song twice: one there already, or
// chosen twice, is not added again.
func (a *app) addTo(pid string, songs []spotify.Track) {
	var there []spotify.Track
	if pl := a.playlists[pid]; pl != nil {
		there = pl.Tracks
	}
	var ids []string
	for _, tr := range songs {
		if !slices.Contains(ids, tr.ID) && !slices.ContainsFunc(there, func(t spotify.Track) bool { return t.ID == tr.ID }) {
			ids = append(ids, tr.ID)
		}
	}
	if len(ids) == 0 {
		a.toast = l10n.T("This song is already in the playlist")
		return
	}
	go func() {
		err := addToPlaylist(pid, ids...)
		a.post(func() {
			if err != nil {
				a.toast = l10n.T("Could not add the song. Please try again later.")
				return
			}
			a.toast = l10n.T("Added to playlist")
			a.playlistChanged(pid)
		})
	}()
}

// removeFrom takes songs, as listed, out of the listener's playlist pid, at
// once in the app and then with Spotify, which may refuse: they come back
// then. A toast offers to put them back where they were (#73).
func (a *app) removeFrom(pid string, songs []spotify.Track) {
	uids := make([]string, len(songs))
	for i, tr := range songs {
		uids[i] = tr.UID
	}
	pl := a.playlists[pid]
	var holes []hole
	// back is whether the songs are listed again: put back once, by Spotify
	// refusing or by the listener undoing, whichever comes first.
	back := false
	listBack := func() {
		if !back && pl != nil && a.playlists[pid] == pl {
			pl.Tracks = putIn(pl.Tracks, holes)
		}
		back = true
	}
	removed := make(chan bool, 1)
	if pl != nil {
		holes = holesOf(pl.Tracks, uids)
		// A new list: the player may be playing the old one.
		pl.Tracks = slices.DeleteFunc(slices.Clone(pl.Tracks), func(t spotify.Track) bool { return slices.Contains(uids, t.UID) })
		a.undo = undoToast{l10n.Count("removedSongCount", len(songs)), func() {
			listBack()
			a.putBack(pid, holes, removed)
		}}
	}
	go func() {
		err := removeFromPlaylist(pid, uids...)
		removed <- err == nil
		a.post(func() {
			if err != nil {
				listBack()
				a.toast = l10n.T("Could not remove the song. Please try again later.")
				return
			}
			// The songs listed are right: only the sidebar's covers may
			// have changed.
			if a.profile != nil {
				a.loadMine(a.profile.UserID)
			}
		})
	}()
}

// undoToast is a toast with an Undo button, to show once: message, and
// what undo does.
type undoToast struct {
	message string
	undo    func()
}

// A hole is songs taken out of a playlist together, a run of them, and the
// place (UID) of the song left above them, "" for none, which they go back
// after. The songs left keep their places, so each hole is filled on its
// own, whatever else changed meanwhile.
type hole struct {
	after string
	songs []spotify.Track
}

// holesOf returns the holes taking the songs at the places uids out of
// tracks leaves, in order.
func holesOf(tracks []spotify.Track, uids []string) []hole {
	var holes []hole
	after, open := "", false
	for _, t := range tracks {
		if !slices.Contains(uids, t.UID) {
			after, open = t.UID, false
			continue
		}
		if !open {
			holes = append(holes, hole{after: after})
			open = true
		}
		holes[len(holes)-1].songs = append(holes[len(holes)-1].songs, t)
	}
	return holes
}

// putIn returns tracks with the songs of holes back: each run after the
// song it was under, or at the top.
func putIn(tracks []spotify.Track, holes []hole) []spotify.Track {
	out := slices.Clone(tracks)
	for _, h := range holes {
		at := 0
		if h.after != "" {
			at = slices.IndexFunc(out, func(t spotify.Track) bool { return t.UID == h.after }) + 1
		}
		out = slices.Insert(out, at, h.songs...)
	}
	return out
}

// putBack has Spotify put the songs of holes back in the playlist pid where
// they were, once it has taken them out, if it did. The playlist is loaded
// again after: the songs back have new places.
func (a *app) putBack(pid string, holes []hole, removed <-chan bool) {
	go func() {
		if !<-removed {
			return
		}
		var err error
		for _, h := range holes {
			ids := make([]string, len(h.songs))
			for i, t := range h.songs {
				ids[i] = t.ID
			}
			if err = putInPlaylist(pid, ids, h.after); err != nil {
				break
			}
		}
		a.post(func() {
			if err != nil {
				a.toast = l10n.T("Could not put the songs back. Please try again later.")
			}
			a.playlistChanged(pid)
		})
	}()
}

// moveTracks moves songs of the listener's playlist pid, at once in the app
// and then with Spotify, which may refuse: the songs go back then. Rows are
// those of the list that shows the playlist, its header the first, and to the
// row they go before, as ListState.Reorder says.
func (a *app) moveTracks(pid string, rows []int, to int) {
	pl := a.playlists[pid]
	if pl == nil {
		return
	}
	n := len(pl.Tracks)
	var from []int
	for _, r := range rows {
		if r >= 1 && r <= n {
			from = append(from, r-1)
		}
	}
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	order = player.MovedOrder(order, -1, from, min(max(to-1, 0), n))
	if order == nil {
		return
	}
	for _, i := range from {
		if pl.Tracks[i].UID == "" {
			a.toast = l10n.T("Could not move the song. Please try again later.")
			return
		}
	}
	// The songs moved are together in the new order, from where the first of
	// them is.
	at := slices.IndexFunc(order, func(i int) bool { return slices.Contains(from, i) })
	moved := make([]string, len(from))
	for k := range moved {
		moved[k] = pl.Tracks[order[at+k]].UID
	}
	after := ""
	if at > 0 {
		after = pl.Tracks[order[at-1]].UID
	}
	// A new list: the player may be playing the old one.
	before := pl.Tracks
	pl.Tracks = tracksAt(before, order)
	go func() {
		if err := moveInPlaylist(pid, moved, after); err != nil {
			a.post(func() { a.moveRefused(pid, pl, before) })
		}
	}()
}

// moveRefused puts the songs of pl, the playlist pid, back as they were
// before a move Spotify turned down, and says so: a move is never lost
// silently. A playlist loaded again since is Spotify's own and stays.
func (a *app) moveRefused(pid string, pl *spotify.Playlist, before []spotify.Track) {
	if a.playlists[pid] == pl {
		pl.Tracks = before
	}
	a.toast = l10n.T("Could not move the song. Please try again later.")
}

// playlistItems are the items of the menu of songs, one or those chosen,
// that put them in the listener's playlists, or take them out of pid, the
// one they are listed in, if set.
func (a *app) playlistItems(m *ui.Menu, songs []spotify.Track, pid string) {
	a.buildPlaylistItems(a.nativeMenu(m), songs, pid)
}

func (a *app) buildPlaylistItems(b menuBuilder, songs []spotify.Track, pid string) {
	// Episodes go in no playlist of Vinyl's: it lists their songs only.
	if a.profile == nil || slices.ContainsFunc(songs, func(t spotify.Track) bool { return t.Episode }) {
		return
	}
	if len(songs) > 0 {
		a.buildAddToPlaylist(b, pid, func() []spotify.Track { return songs })
	}
	placed := !slices.ContainsFunc(songs, func(t spotify.Track) bool { return t.UID == "" })
	if placed && a.editable(pid) != nil && b.item(l10n.T("Remove from playlist"), iconMinus) {
		a.removeFrom(pid, songs)
	}
}

// buildAddToPlaylist never offers source mutations. Whole-collection menus
// reuse it without accidentally exposing "Remove from playlist" for every row.
func (a *app) buildAddToPlaylist(b menuBuilder, pid string, selected func() []spotify.Track) {
	if a.profile == nil {
		return
	}
	b.separator()
	b.submenu(l10n.T("Add to playlist"), iconPlus, func(b menuBuilder) {
		if b.item(l10n.T("New Playlist…"), iconPlus) {
			a.newPlaylist(selected())
		}
		var to []*spotify.Playlist
		for i := range a.mine {
			if pl := &a.mine[i]; !pl.Liked() && pl.ID != pid {
				to = append(to, pl)
			}
		}
		if len(to) > 0 {
			b.separator()
		}
		for _, pl := range to {
			if b.item(pl.Name, nil) {
				a.addTo(pl.ID, selected())
			}
		}
	})
}

// playlistNameDialog asks for the name of a playlist to make, or a new
// name for one.
func (a *app) playlistNameDialog(c *ui.Context) {
	p := a.pal
	d := &a.naming
	ui.DialogBase(c.Key("playlist-name"), &d.open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, 0.35))
		panel.Width(360).Padding(24).Radius(18).Gap(16).
			Background(p.bg).Border(1, p.hairline).Shadow(0, 24, 60, -12, ui.RGBA(0, 0, 0, 0.4)).
			Transition(ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{Scale: 0.94}, Exit: &ui.Motion{Scale: 0.96}})
		a.materialDialogPanel(c, panel)
		if a.y2kActive() {
			a.y2kWindow(c, panel, p.identity.raised).Padding(12)
		}
		title, action := l10n.T("New Playlist"), l10n.T("Create")
		if d.rename != "" {
			title, action = l10n.T("Rename Playlist"), l10n.T("Save [2]")
		}
		if d.busy {
			action = l10n.T("Creating…")
		}
		if a.y2kActive() {
			a.y2kTitleBar(c.Key("name-caption"), title, y2kPink, folderIcon, nil)
		} else {
			ui.Text(c, title).FontSize(17).FontWeight(700)
		}
		in := ui.TextInput(c.Key("name"), &d.name).Placeholder(l10n.T("Playlist name")).Label(l10n.T("Playlist name")).FontSize(14).AutoFocus()
		if in.Submitted() {
			a.submitName()
		}
		ui.Row(c).Gap(10).Justify(ui.End).Children(func() {
			if pillButton(c.Key("cancel"), nil, l10n.T("Cancel"), p.hover.Over(p.bg), p.text).Clicked() {
				d.open = false
			}
			ok := pillButton(c.Key("ok"), nil, action, p.accent, p.onAccent)
			if strings.TrimSpace(d.name) == "" {
				ok.Disabled(true).Opacity(0.5)
			}
			if ok.Clicked() {
				a.submitName()
			}
		})
	})
}

// deletePlaylistDialog asks whether to delete a playlist.
func (a *app) deletePlaylistDialog(c *ui.Context) {
	p := a.pal
	d := &a.deleting
	ui.DialogBase(c.Key("playlist-delete"), &d.open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, 0.35))
		panel.Width(360).Padding(24).Radius(18).Gap(8).
			Background(p.bg).Border(1, p.hairline).Shadow(0, 24, 60, -12, ui.RGBA(0, 0, 0, 0.4)).
			Transition(ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{Scale: 0.94}, Exit: &ui.Motion{Scale: 0.96}})
		a.materialDialogPanel(c, panel)
		if a.y2kActive() {
			a.y2kWindow(c, panel, p.identity.raised).Padding(12)
			a.y2kTitleBar(c.Key("delete-caption"), l10n.T("Delete Playlist"), y2kLemon, folderIcon, nil)
		} else {
			ui.Text(c, l10n.T("Delete Playlist")).FontSize(17).FontWeight(700)
		}
		ui.Text(c, l10n.T("Delete playlist “")+d.name+l10n.T("”? It will be removed from your library.")).FontSize(13).TextColor(p.muted).LineHeight(1.45)
		ui.Row(c).Gap(10).Justify(ui.End).Margin(8, 0, 0, 0).Children(func() {
			if pillButton(c.Key("cancel"), nil, l10n.T("Cancel"), p.hover.Over(p.bg), p.text).Clicked() {
				d.open = false
			}
			if pillButton(c.Key("ok"), nil, l10n.T("Delete"), p.accent, p.onAccent).Clicked() {
				a.deleteChosen()
			}
		})
	})
}
