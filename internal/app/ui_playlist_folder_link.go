package app

import (
	"errors"
	"strings"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

var (
	errFolderPlaylistDuplicate = errors.New("playlist already in local folder")
	errFolderPlaylistLinkWrite = errors.New("could not write local playlist folder")
)

type folderPlaylistLinkView struct {
	raw, notice string
	input       ui.Handle
	open        bool
	returnFocus int
}

// A bookmark records only the ordinary playlist URI. It neither dereferences
// the pasted URL nor stores tracking queries, fragments or other URL data.
func folderPlaylistLink(raw string) string {
	raw = strings.TrimSpace(raw)
	if validFolderPlaylist(raw) {
		return raw
	}
	parts := spotifyShareParts(raw)
	if len(parts) != 2 || parts[0] != "playlist" {
		return ""
	}
	uri := "spotify:playlist:" + parts[1]
	if !validFolderPlaylist(uri) {
		return ""
	}
	return uri
}

func (a *app) folderPlaylistLinkHasFocus(c *ui.Context) bool {
	v := &a.folders
	return a.route.page == pagePlaylistFolders && v.picker && v.link.open &&
		v.account == a.playlistFolderAccount() && c.Focused(v.link.input)
}

func (a *app) playlistFolderLinkForm(c *ui.Context, f playlistFolder) {
	v, p := &a.folders, a.pal
	link := &v.link
	owner := v.account
	closeLink := func() {
		if owner == a.playlistFolderAccount() && v.account == owner && v.current == f.ID && v.link.open {
			v.link = folderPlaylistLinkView{returnFocus: 2}
			a.redraw()
		}
	}
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		label := l10n.T("Spotify playlist link or URI")
		field := ui.TextInput(c.Key("link"), &link.raw).Label(label).Placeholder(label).FillWidth().
			MinWidth(0).Direction(ui.LeftToRight).MaxLength(1024).Bind(&link.input).AutoFocus().
			OnTextKey(func(k ui.TextKey) bool {
				if k.Key == ui.KeyEscape && k.Mods == 0 {
					closeLink()
					return true
				}
				return false
			})
		if field.Changed() {
			link.notice = ""
		}
		ui.Row(c.Key("actions")).Wrap().Gap(7).AlignItems(ui.Center).Children(func() {
			add := motionPrimaryButton(c.Key("save"), l10n.T("Add to folder")).
				Disabled(strings.TrimSpace(link.raw) == "" || len(f.Playlists) >= maxFolderPlaylists)
			if (field.Submitted() || add.Clicked()) && strings.TrimSpace(link.raw) != "" {
				a.addFolderPlaylistLink(owner, f.ID, link.raw)
			}
			if motionButton(c.Key("cancel"), l10n.T("Cancel")).Clicked() {
				closeLink()
			}
		})
		if link.notice != "" {
			metadataText(c.Key("notice"), l10n.T(link.notice)).TextColor(p.text).FontSize(13).MaxLines(3)
		}
	})
}

func (a *app) addFolderPlaylistLink(owner string, id int, raw string) bool {
	v := &a.folders
	if owner == "" || owner != a.playlistFolderAccount() || owner != v.account || v.loadFailed || v.path == "" ||
		a.route.page != pagePlaylistFolders || v.current != id || !v.picker || !v.link.open {
		return false
	}
	f := v.store.folder(id)
	if f == nil {
		return false
	}
	reject := func(notice string) bool {
		v.notice, v.link.notice = "", notice
		a.redraw()
		return false
	}
	uri := folderPlaylistLink(raw)
	if uri == "" {
		return reject("Use an official Spotify playlist link or URI.")
	}
	switch a.addLocalPlaylistToFolder(owner, id, uri) {
	case nil:
		v.link, v.picker = folderPlaylistLinkView{}, false
		v.members.focusURI = uri
		return true
	case errFolderPlaylistDuplicate:
		return reject("This playlist is already in this folder.")
	case errFolderFull:
		return reject("Folder limit reached.")
	default:
		return false
	}
}

// Both user entry points keep their own route/selection guards. This
// operation only attaches a canonical URI to a real folder of the current
// account; the same checks run again inside the atomic local update.
func (a *app) addLocalPlaylistToFolder(owner string, id int, uri string) error {
	return a.addNamedLocalPlaylistToFolder(owner, id, uri, "")
}

func (a *app) addNamedLocalPlaylistToFolder(owner string, id int, uri, name string) error {
	v := &a.folders
	if owner == "" || owner != a.playlistFolderAccount() || owner != v.account ||
		!v.loaded || v.loadFailed || v.path == "" || !validFolderPlaylist(uri) {
		return errFolderData
	}
	check := func(f *playlistFolder) error {
		switch {
		case f == nil:
			return errFolderData
		case folderHasMember(f, uri):
			return errFolderPlaylistDuplicate
		case len(f.Playlists) >= maxFolderPlaylists:
			return errFolderFull
		}
		return nil
	}
	if err := check(v.store.folder(id)); err != nil {
		return err
	}
	entry := folderEntry{URI: uri, Name: folderEntryName(name)}
	if pl := a.knownFolderPlaylists()[uri]; entry.Name == "" && pl != nil {
		entry.Name = folderEntryName(pl.DisplayName())
	}
	var rejected error
	if !a.editPlaylistFolder(id, func(next *playlistFolder) error {
		if rejected = check(next); rejected != nil {
			return rejected
		}
		next.Playlists = append(next.Playlists, entry)
		return nil
	}) {
		if rejected != nil {
			return rejected
		}
		return errFolderPlaylistLinkWrite
	}
	return nil
}
