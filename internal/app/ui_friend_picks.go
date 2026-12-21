package app

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

type friendPicksPanel struct {
	friend, account, path string
	link, note, notice    string
	playlistLink          string
	playlistEditing       bool
	folderURI             string
	focusFolder           bool
	folderReturn          string
	data                  friendPicksStore
	loadFailed            bool
}

func (a *app) friendPicksAccount() string {
	if a.profile == nil || strings.TrimSpace(a.profile.UserID) == "" {
		return ""
	}
	return a.profile.UserID
}

func (a *app) isSavedFriend(id string) bool {
	return validFriendID(id) && slices.ContainsFunc(a.settings.Friends, func(saved friendShortcut) bool {
		return saved.ID == id
	})
}

func (a *app) loadFriendPicks(friend string) {
	if !a.isSavedFriend(friend) {
		return
	}
	v := &a.friends.shared
	account := a.friendPicksAccount()
	*v = friendPicksPanel{friend: friend, account: account}
	if account != "" {
		path, err := friendPicksPath(account)
		if err == nil {
			data, err := readFriendPicks(path)
			if err == nil {
				v.path, v.data = path, data
			} else {
				v.loadFailed = true
			}
		} else {
			v.loadFailed = true
		}
	}
	a.redraw()
}

func (a *app) friendPicksActive(friend string) bool {
	v := &a.friends.shared
	return friend != "" && v.friend == friend && v.account != "" && v.account == a.friendPicksAccount() &&
		v.path != "" && !v.loadFailed && a.isSavedFriend(friend)
}

func (a *app) updateFriendPicks(friend string, mutate func(*friendPicksStore) error) bool {
	if !a.friendPicksActive(friend) {
		return false
	}
	v := &a.friends.shared
	data, err := changeFriendPicks(v.path, mutate)
	switch err {
	case nil:
		v.data, v.notice = data, ""
	case errFriendPickFull:
		v.notice = "Your shared picks list is full."
	case errFriendPickDuplicate:
		v.notice = "This link is already saved for this friend."
	default:
		v.notice = "Could not save your shared picks."
	}
	a.redraw()
	return err == nil
}

func (a *app) addFriendPick(friend string) {
	if !a.friendPicksActive(friend) {
		return
	}
	v := &a.friends.shared
	pick := parseFriendPick(v.link)
	if !pick.valid() {
		v.notice = "Paste a full Spotify track, album or playlist link."
		a.redraw()
		return
	}
	pick.Note = cleanFriendPickNote(v.note)
	if a.updateFriendPicks(friend, func(data *friendPicksStore) error { return data.add(friend, pick) }) {
		v.link, v.note = "", ""
	}
}

func (a *app) saveFriendPlaylist(friend, uri string, known bool) bool {
	v := &a.friends.shared
	if a.route.page != pageFriends || !a.friendPicksActive(friend) {
		return false
	}
	id, ok := strings.CutPrefix(uri, "spotify:playlist:")
	pick := friendPick{Kind: "playlist", ID: id}
	if !ok || !validFolderPlaylist(uri) || !pick.valid() {
		v.notice = "Use an official Spotify playlist link or URI."
		a.redraw()
		return false
	}
	if known && a.knownFriendPlaylistByURI(friend, uri) == nil {
		return false
	}
	if !a.updateFriendPicks(friend, func(data *friendPicksStore) error { return data.add(friend, pick) }) {
		return false
	}
	v.notice = "Playlist added to Friends."
	return true
}

func (a *app) friendAddPlaylistForm(c *ui.Context, friend string) {
	v, p := &a.friends.shared, a.pal
	ui.Column(c).FillWidth().Gap(8).Padding(10).Radius(9).Background(p.sidebar).Border(1, p.hairline).
		Children(func() {
			label := l10n.T("Spotify playlist link or URI")
			input := ui.TextInput(c.Key("playlist-link"), &v.playlistLink).Direction(ui.LeftToRight).
				Label(label).Placeholder("https://open.spotify.com/playlist/…").FillWidth().MaxLength(1024).AutoFocus()
			if input.Changed() {
				v.notice = ""
			}
			ui.Row(c.Key("playlist-link-actions")).FillWidth().Wrap().Gap(8).Children(func() {
				add := motionPrimaryButton(c.Key("save"), l10n.T("Save playlist to Friends")).FocusRing(true).
					Disabled(strings.TrimSpace(v.playlistLink) == "")
				if add.Clicked() || input.Submitted() {
					if a.saveFriendPlaylist(friend, folderPlaylistLink(v.playlistLink), false) {
						v.playlistLink, v.playlistEditing = "", false
					}
				}
				if motionButton(c.Key("cancel"), l10n.T("Cancel")).FocusRing(true).Clicked() {
					v.playlistLink, v.notice, v.playlistEditing = "", "", false
				}
			})
		})
}

func (a *app) friendKnownPlaylistSuggestions(c *ui.Context, friend string) {
	p, v := a.pal, &a.friends.shared
	var shown []*spotify.Playlist
	for _, pl := range a.knownFriendPlaylists(friend) {
		if !slices.ContainsFunc(v.data.Friends[friend], func(pick friendPick) bool { return pick.uri() == pl.ID }) {
			shown = append(shown, pl)
		}
	}
	if len(shown) == 0 {
		return
	}
	ui.Column(c).FillWidth().Gap(6).Margin(10, 0, 0, 0).Children(func() {
		ui.Text(c.Key("heading"), l10n.T("Known playlists by this person")).Role(ui.RoleHeading).Level(3).
			FontWeight(700).TextColor(p.text).FontSize(15)
		for _, pl := range shown {
			title := normalizedFriendAlias(pl.DisplayName())
			if title == "" {
				title = strings.TrimPrefix(pl.ID, "spotify:playlist:")
			}
			ui.Row(c.Key(pl.ID)).FillWidth().Wrap().AlignItems(ui.Center).Gap(8).Padding(8).
				Radius(8).Background(p.sidebar).Border(1, p.hairline).Children(func() {
				metadataText(c.Key("title"), title).Grow(1).MinWidth(0).FontSize(13).TextColor(p.text).MaxLines(2)
				label := l10n.T("Save playlist to Friends")
				if motionPrimaryButton(c.Key("save"), label).Label(label + ": " + title).FocusRing(true).Clicked() {
					a.saveFriendPlaylist(friend, pl.ID, true)
				}
			})
		}
	})
}

func (a *app) friendPicksView(c *ui.Context, friend string) {
	v, p := &a.friends.shared, a.pal
	ui.Column(c).FillWidth().Gap(8).Padding(12).Radius(8).Border(1, p.hairline).
		Background(p.bg.Mix(p.sidebar, .58)).Children(func() {
		if v.account == "" {
			ui.Text(c, l10n.T("Sign in to keep shared picks private to your account on this device.")).
				TextColor(p.muted).FontSize(13)
			return
		}
		if v.loadFailed {
			ui.Text(c, l10n.T("Could not open shared picks. Your saved data was kept.")).TextColor(p.text).FontSize(13)
			if motionButton(c.Key("reload"), l10n.T("Retry")).Clicked() {
				a.loadFriendPicks(friend)
			}
			return
		}
		ui.Text(c.Key("section-title"), l10n.T("Shared playlists")).
			Role(ui.RoleHeading).Level(2).FontSize(20).FontWeight(700)
		ui.Text(c, l10n.T("Paste a playlist link or pick one already known to SpotVerse. This saves it locally, not to your Spotify library.")).
			TextColor(p.muted).FontSize(13).FillWidth()
		if !v.playlistEditing {
			if motionPrimaryButton(c.Key("add-friend-playlist"), l10n.T("Add friend playlist")).FocusRing(true).Clicked() {
				v.notice, v.playlistEditing = "", true
			}
		}
		if v.playlistEditing {
			a.friendAddPlaylistForm(c.Key("playlist-form"), friend)
		} else {
			linkLabel := l10n.T("Spotify track, album or playlist link")
			in := ui.TextInput(c.Key("shared-link"), &v.link).Direction(ui.LeftToRight).Label(linkLabel).
				Placeholder("https://open.spotify.com/…").FillWidth().MaxLength(1024).AutoFocus()
			noteLabel := l10n.T("Note (optional)")
			dir := c.Direction()
			if v.note != "" {
				dir = lyricDirection(v.note)
			}
			note := ui.TextInput(c.Key("shared-note"), &v.note).Direction(dir).Label(noteLabel).Placeholder(noteLabel).
				FillWidth().MaxLength(friendPickNoteLimit)
			if motionButton(c.Key("save-pick"), l10n.T("Save shared link")).Clicked() || in.Submitted() || note.Submitted() {
				a.addFriendPick(friend)
			}
		}
		if v.notice != "" {
			ui.Text(c.Key("shared-notice"), l10n.T(v.notice)).TextColor(p.text).FontSize(13).FillWidth()
		}
		rows := v.data.Friends[friend]
		if len(rows) == 0 {
			ui.Text(c.Key("empty"), l10n.T("No links saved for this friend.")).TextColor(p.muted).FontSize(13).FillWidth()
		}
		var havePlaylist, haveOther bool
		for _, row := range rows {
			if row.Kind == "playlist" {
				a.friendPickRow(c.Key(row.uri()), friend, row)
				havePlaylist = true
			} else {
				haveOther = true
			}
		}
		if len(rows) > 0 && !havePlaylist {
			ui.Text(c.Key("no-playlists"), l10n.T("No shared playlists yet.")).TextColor(p.muted).FontSize(13)
		}
		a.friendKnownPlaylistSuggestions(c.Key("known-playlists"), friend)
		if haveOther {
			ui.Text(c.Key("other-links"), l10n.T("Other shared links")).Role(ui.RoleHeading).Level(2).
				TextColor(p.text).FontSize(14).FontWeight(700)
			for _, row := range rows {
				if row.Kind != "playlist" {
					a.friendPickRow(c.Key(row.uri()), friend, row)
				}
			}
		}
	})
}
func (s friendPick) destination() (route, bool) {
	if !s.valid() {
		return route{}, false
	}
	if s.Kind == "track" {
		return route{page: pageTrack, track: s.ID}, true
	}
	return route{page: pagePlaylist, playlist: s.uri()}, true
}

func (s friendPick) kindLabel() string {
	switch s.Kind {
	case "track":
		return l10n.T("Track link")
	case "album":
		return l10n.T("Album link")
	default:
		return l10n.T("Playlist link")
	}
}

// Titles are hints from pages and results SpotVerse already has. Saving or
// viewing the shelf never fetches a preview, artist, friend profile or art.
func (a *app) friendPickTitle(pick friendPick) (title, artist string) {
	switch pick.Kind {
	case "track":
		if pg := a.tracks[pick.ID]; pg != nil && pg.Track.Name != "" {
			return pg.Track.Name, pg.Track.ArtistNames()
		}
		if a.pl != nil {
			if tr := a.pl.Current(); tr != nil && !tr.Episode && tr.URI() == pick.uri() && tr.Name != "" {
				return tr.Name, tr.ArtistNames()
			}
		}
		for _, track := range a.results {
			if !track.Episode && track.URI() == pick.uri() && track.Name != "" {
				return track.Name, track.ArtistNames()
			}
		}
	case "album", "playlist":
		id := pick.uri()
		if pl := a.playlists[id]; pl != nil && pl.DisplayName() != "" {
			return pl.DisplayName(), ""
		}
		if pick.Kind == "playlist" {
			if pl := a.knownFriendPlaylistByURI(a.friends.shared.friend, id); pl != nil && pl.DisplayName() != "" {
				return pl.DisplayName(), ""
			}
		}
		for _, group := range [][]spotify.Playlist{a.mine, a.saved, a.foundAlbums, a.foundLists} {
			for i := range group {
				if pl := &group[i]; pl.ID == id && pl.DisplayName() != "" {
					return pl.DisplayName(), ""
				}
			}
		}
	}
	return "", ""
}

func (a *app) friendPickRow(c *ui.Context, friend string, pick friendPick) {
	p, v := a.pal, &a.friends.shared
	title, artist := a.friendPickTitle(pick)
	label := pick.kindLabel() + " · " + pick.ID
	if title != "" {
		label = title
	}
	ui.Column(c).FillWidth().Padding(8, 10).Gap(5).Radius(7).Border(1, p.hairline).Background(p.sidebar).
		Children(func() {
			ui.Text(c.Key("kind"), pick.kindLabel()).FontSize(11).FontWeight(700).TextColor(p.muted)
			if title != "" {
				metadataText(c.Key("cached-title"), title).FontSize(16).FontWeight(700).MaxLines(2)
				if artist != "" {
					metadataText(c.Key("cached-artist"), artist).FontSize(12).TextColor(p.muted).MaxLines(2)
				}
			} else {
				metadataText(c.Key("item-id"), pick.ID).FontSize(13).TextColor(p.text).MaxLines(2).Tooltip(pick.url())
			}
			if pick.Note != "" {
				metadataText(c.Key("note"), pick.Note).FontSize(13).TextColor(p.text).MaxLines(3).Tooltip(pick.Note)
			}
			ui.Row(c.Key("actions")).FillWidth().AlignItems(ui.Center).Wrap().Gap(5).Children(func() {
				dest, valid := pick.destination()
				if pick.Kind != "playlist" {
					open := l10n.T("Open in SpotVerse")
					if motionPrimaryButton(c.Key("open-app"), open).Label(open+": "+label).Disabled(!valid).Clicked() &&
						valid && a.friendPicksActive(friend) {
						a.open(dest)
					}
				} else {
					a.friendPlaylistFolderButton(c.Key("folder-action"), friend, pick, label)
				}
				external := l10n.T("Open in Spotify")
				if pick.Kind == "playlist" {
					external = l10n.T("Open in Spotify to save")
				}
				if motionButton(c.Key("open-spotify"), external).Label(external+": "+label).Clicked() && a.friendPicksActive(friend) {
					if err := openFriendExternal(pick.url()); err != nil {
						v.notice = "Could not open Spotify."
					} else {
						v.notice = ""
					}
					a.redraw()
				}
				if iconButton(c.Key("copy-pick"), iconCopy, 16, p.muted, l10n.T("Copy link")+": "+label).FocusRing(true).Clicked() &&
					a.friendPicksActive(friend) {
					if err := copyText(pick.url()); err != nil {
						v.notice = "Could not copy shared link."
					} else {
						v.notice = "Shared link copied."
					}
					a.redraw()
				}
				if iconButton(c.Key("remove-pick"), iconTrash, 16, p.muted,
					l10n.T("Remove saved link")+": "+label).FocusRing(true).Clicked() {
					if a.updateFriendPicks(friend, func(data *friendPicksStore) error { return data.remove(friend, pick) }) &&
						v.folderURI == pick.uri() {
						v.folderURI, v.focusFolder = "", false
					}
				}
			})
			if v.folderURI == pick.uri() && pick.Kind == "playlist" {
				a.friendPlaylistFolderChooser(c.Key("folder-picker"), friend, pick)
			}
		})
}
