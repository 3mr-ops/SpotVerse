package app

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

var folderIcon = strokeIcon("<path d='M3 8a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z'/>")

type playlistFolderView struct {
	account, path                     string
	store                             playlistFolderStore
	covers                            map[int]string
	index                             folderPlaylistIndex
	loadFailed, loaded                bool
	current, pickerPage               int
	pinToggle                         ui.Handle
	members                           folderMemberBrowser
	link                              folderPlaylistLinkView
	homePage                          int
	returnCard                        int
	setup                             folderSetupDraft
	setupReturnFocus, createNameFocus bool
	name, rename, query               string
	notice                            string
	editing, removing                 bool
	picker, creating, createFocus     bool
}

func folderInputDirection(c *ui.Context, text string) ui.Direction {
	if strings.TrimSpace(text) == "" {
		return c.Direction()
	}
	return lyricDirection(text)
}

func (a *app) playlistFolderAccount() string {
	if a.profile == nil || strings.TrimSpace(a.profile.UserID) == "" {
		return ""
	}
	return a.profile.UserID
}

func (a *app) loadPlaylistFolders() {
	account := a.playlistFolderAccount()
	v := &a.folders
	if v.account != account {
		*v = playlistFolderView{account: account}
	}
	v.setup, v.setupReturnFocus = folderSetupDraft{}, false
	v.loaded, v.loadFailed, v.path = true, false, ""
	v.covers = nil
	if account == "" {
		return
	}
	path, err := playlistFoldersPath(account)
	if err == nil {
		var store playlistFolderStore
		store, err = readPlaylistFolderStore(path)
		if err == nil {
			v.store, v.path = store, path
			if choices, coverErr := readFolderCoverChoices(path); coverErr == nil {
				pruneFolderCoverChoices(choices, &v.store)
				v.covers = choices
			}
			if v.current != 0 && v.store.folder(v.current) == nil {
				v.current = 0
			}
			return
		}
	}
	v.loadFailed = true
}

func (a *app) changePlaylistFolders(mutate func(*playlistFolderStore) error) bool {
	v := &a.folders
	if v.account == "" || v.account != a.playlistFolderAccount() || v.path == "" || v.loadFailed {
		return false
	}
	s, covers, pruned, err := changeFoldersAndPruneCovers(v.path, mutate)
	if pruned || err == nil {
		v.covers = covers
	}
	if err != nil {
		v.notice = "Could not save your local folders."
		if err == errFolderFull {
			v.notice = "Folder limit reached."
		}
		a.redraw()
		return false
	}
	v.store, v.notice = s, ""
	a.redraw()
	return true
}

func (a *app) editPlaylistFolder(id int, mutate func(*playlistFolder) error) bool {
	return a.changePlaylistFolders(func(s *playlistFolderStore) error {
		f := s.folder(id)
		if f == nil {
			return errFolderData
		}
		return mutate(f)
	})
}

func (a *app) selectPlaylistFolder(id int) {
	v := &a.folders
	v.returnCard = 0
	if id == 0 && v.store.folder(v.current) != nil {
		v.returnCard = v.current
	}
	if v.current != id {
		v.members = folderMemberBrowser{}
	}
	v.current, v.pickerPage = id, 0
	v.setup, v.setupReturnFocus = folderSetupDraft{}, false
	if id == 0 && a.route.page == pagePlaylistFolders {
		a.route.folderID = 0
		a.route.folderAccount = ""
	}
	v.rename, v.query, v.notice = "", "", ""
	v.editing, v.removing, v.picker = false, false, false
	v.link = folderPlaylistLinkView{}
	a.pageScroll = ui.ScrollState{}
	a.redraw()
}

func (a *app) playlistFoldersPage(c *ui.Context) {
	v, p := &a.folders, a.pal
	// Normal entry calls load in show(). This guard also protects a stale
	// page if the account changes before another navigation frame.
	if !v.loaded || v.account != a.playlistFolderAccount() {
		a.loadPlaylistFolders()
	}
	a.scrollPage(c, "playlist-folders", func() {
		if v.account == "" {
			a.heading(c, l10n.T("Playlist folders"), "")
			ui.Text(c, l10n.T("Sign in to organize playlists on this device.")).TextColor(p.muted).FontSize(14)
			return
		}
		if v.loadFailed {
			a.heading(c, l10n.T("Playlist folders"), "")
			ui.Text(c, l10n.T("Local folders could not be opened. Existing data was kept.")).TextColor(p.muted).FontSize(14)
			if motionButton(c.Key("reload"), l10n.T("Retry")).Clicked() {
				a.loadPlaylistFolders()
				a.redraw()
			}
			return
		}
		if v.current != 0 {
			if f := v.store.folder(v.current); f != nil {
				a.playlistFolderDetail(c, *f)
				return
			}
		}
		showCreate := v.creating || len(v.store.Folders) == 0
		ui.Row(c.Key("folder-gallery-heading")).FillWidth().Wrap().Gap(9).AlignItems(ui.Center).Margin(0, 0, 7, 0).Children(func() {
			p.identityHeading(c, ui.Text(c, l10n.T("Playlist folders")).LetterSpacing(-0.6), 30, 700).Grow(1).MinWidth(0)
			if !showCreate && !v.setup.open {
				create := motionButton(c.Key("open-create"), l10n.T("Create folder"))
				if v.createFocus {
					create.Focus(ui.FocusOptions{})
					v.createFocus = false
				}
				if create.Clicked() {
					v.creating = true
				}
			}
			if !v.setup.open {
				setup := motionButton(c.Key("open-setup"), l10n.T("Set up folders")).FocusRing(true)
				if v.setupReturnFocus {
					setup.Focus(ui.FocusOptions{})
					v.setupReturnFocus = false
				}
				if setup.Clicked() {
					v.setup = a.newFolderSetupDraft()
					v.notice = ""
					a.pageScroll = ui.ScrollState{}
				}
			}
		})
		ui.Text(c, l10n.T("Private to this Spotify account on this device. Spotify playlists are never changed.")).
			TextColor(p.muted).FontSize(12).Margin(0, 0, 14, 0)
		if v.setup.open {
			a.playlistFolderSetup(c.Key("folder-setup"))
			return
		}
		if showCreate {
			ui.Row(c.Key("create-row")).Wrap().AlignItems(ui.Center).FillWidth().Gap(8).Margin(0, 0, 13, 0).Children(func() {
				label := l10n.T("Folder name")
				in := ui.TextInput(c.Key("folder-name"), &v.name).Label(label).Placeholder(l10n.T("e.g. Late Night")).Width(230).
					Direction(folderInputDirection(c, v.name)).MaxLength(folderNameLimit)
				if v.creating {
					in.AutoFocus()
				}
				if v.createNameFocus {
					in.Focus(ui.FocusOptions{})
					v.createNameFocus = false
				}
				name := strings.TrimSpace(v.name)
				btn := motionPrimaryButton(c.Key("create"), l10n.T("Create folder")).Disabled(!validFolderName(name))
				if (in.Submitted() || btn.Clicked()) && validFolderName(name) &&
					a.changePlaylistFolders(func(s *playlistFolderStore) error { return s.makeFolder(name) }) {
					v.name, v.creating = "", false
					v.returnCard = v.store.Folders[len(v.store.Folders)-1].ID
				}
				if len(v.store.Folders) > 0 && (motionButton(c.Key("cancel-create"), l10n.T("Cancel")).Clicked() || in.Shortcut(0, ui.KeyEscape)) {
					v.name, v.creating, v.createFocus = "", false, true
				}
			})
			a.folderNameExamples(c.Key("folder-name-examples"))
		}
		a.folderNotice(c)
		if len(v.store.Folders) == 0 {
			ui.Text(c, l10n.T("No folders yet.")).TextColor(p.muted).FontSize(13)
			return
		}
		a.playlistFolderGallery(c, v.store.Folders, a.knownFolderPlaylists())
	})
}

func (a *app) folderNotice(c *ui.Context) {
	if a.folders.notice != "" {
		ui.Text(c.Key("folder-notice"), l10n.T(a.folders.notice)).TextColor(a.pal.text).FontSize(13).Margin(4, 0, 10, 0)
	}
}
func (a *app) cachedFolderCover(url string) *ui.Bitmap { return bitmap(a.cachedFolderArtwork(url)) }

func (a *app) cachedFolderArtwork(url string) *artwork {
	if url == "" || a.art == nil {
		return nil
	}
	// Test the same cached renditions in the same order without creating a
	// string per lookup. Go borrows each byte slice for the map read; long
	// URLs can grow this call's scratch space, but nothing is kept afterward.
	var scratch [256]byte
	key := scratch[:0]
	for _, size := range [...]int{640, 600, 480, 400, 320, 256, 240, 192, 160, 128, 120, 96, 64, 48} {
		key = spotify.AppendSizedCoverKey(key[:0], url, size)
		if art := a.art.art[string(key)]; bitmap(art) != nil {
			return art
		}
		key = append(key, "#backdrop"...)
		if art := a.art.art[string(key)]; bitmap(art) != nil {
			return art
		}
	}
	return nil
}

func (a *app) playlistFolderDetail(c *ui.Context, f playlistFolder) {
	v, p := &a.folders, a.pal
	back := motionButton(c.Key("back"), l10n.T("Back to folders"))
	if !v.picker && v.members.focusURI == "" && !v.members.focusAdd {
		back.AutoFocus()
	}
	if back.Clicked() {
		a.selectPlaylistFolder(0)
		return
	}
	metadataText(c.Key("folder-title"), f.Name).FontSize(29).FontWeight(730).Margin(0, 0, 3, 0)
	ui.Text(c.Key("folder-detail-count"), fmt.Sprintf(l10n.T("Playlists: %d"), len(f.Playlists))).FontSize(12).TextColor(p.muted).Margin(0, 0, 14, 0)

	a.folderNotice(c)
	ui.Row(c.Key("folder-home-setting")).FillWidth().AlignItems(ui.Center).Gap(10).Margin(0, 0, 12, 0).Children(func() {
		label := l10n.T("Show on Home")
		ui.Text(c, label).FontSize(13).FontWeight(650).TextColor(p.text).AccessHidden(true)
		shown := f.ShowOnHome
		if ui.Switch(c.Key("pin-folder"), &shown).Label(label).Bind(&v.pinToggle).Changed() {
			a.editPlaylistFolder(f.ID, func(next *playlistFolder) error { next.ShowOnHome = shown; return nil })
		}
	})
	ui.Row(c.Key("folder-actions")).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).Margin(0, 0, 12, 0).Children(func() {
		if v.editing {
			label := l10n.T("Folder name")
			field := ui.TextInput(c.Key("rename-field"), &v.rename).Label(label).Width(210).
				Direction(folderInputDirection(c, v.rename)).MaxLength(folderNameLimit).AutoFocus()
			name := strings.TrimSpace(v.rename)
			btn := motionPrimaryButton(c.Key("save-rename"), l10n.T("Save")).Disabled(!validFolderName(name))
			if (field.Submitted() || btn.Clicked()) && validFolderName(name) &&
				a.editPlaylistFolder(f.ID, func(next *playlistFolder) error { next.Name = name; return nil }) {
				v.editing = false
			}
			if motionButton(c.Key("cancel-rename"), l10n.T("Cancel")).Clicked() {
				v.editing = false
			}
		} else if motionButton(c.Key("rename"), l10n.T("Rename folder")).Clicked() {
			v.editing, v.removing, v.picker, v.rename = true, false, false, f.Name
		}
		if !v.removing && !v.editing && motionButton(c.Key("ask-remove"), l10n.T("Delete local folder")).Clicked() {
			v.removing, v.picker = true, false
		}
		if !v.picker && !v.editing && !v.removing {
			btn := motionPrimaryButton(c.Key("picker-open"), l10n.T("Add playlists")).Disabled(len(f.Playlists) >= maxFolderPlaylists)
			if v.members.focusAdd {
				btn.Focus(ui.FocusOptions{})
				v.members.focusAdd = false
			}
			if btn.Clicked() {
				v.picker, v.query, v.pickerPage = true, "", 0
				v.link = folderPlaylistLinkView{}
			}
		}
	})
	if v.removing {
		ui.Column(c.Key("remove-confirm")).FillWidth().Gap(7).Padding(10).
			Background(p.sidebar).Border(1, p.hairline).Radius(8).Children(func() {
			ui.Text(c, l10n.T("Delete only this folder? Your playlists are kept.")).TextColor(p.text)
			ui.Row(c).Wrap().Gap(8).Children(func() {
				if motionButton(c.Key("confirm"), l10n.T("Confirm folder deletion")).Clicked() &&
					a.changePlaylistFolders(func(s *playlistFolderStore) error { return s.deleteFolder(f.ID) }) {
					a.selectPlaylistFolder(0)
				}
				if motionButton(c.Key("cancel"), l10n.T("Cancel")).Clicked() {
					v.removing = false
				}
			})
		})
	}
	known := a.knownFolderPlaylists()
	if v.picker {
		a.playlistFolderPicker(c.Key("picker"), f, known)
		if !v.picker && v.members.focusURI != "" {
			// An added link now exists in the stored folder, but this frame
			// still holds the old membership value. Restore its focus next frame.
			return
		}
	}
	if len(f.Playlists) == 0 {
		ui.Text(c.Key("empty"), l10n.T("No playlists in this folder.")).FontSize(13).TextColor(p.muted)
		return
	}
	preferred := v.covers[f.ID]
	preferredCover := a.folderCoverBitmap(known[preferred])
	if preferred != "" && preferredCover == nil {
		ui.Text(c.Key("folder-cover-fallback"), l10n.T("Using an automatic cover until the selected artwork is available.")).
			FontSize(12).TextColor(p.muted).Margin(0, 0, 8, 0)
	}
	a.folderMembers(c.Key("members"), f, known)
}
func folderAdds(f playlistFolder, known map[string]*spotify.Playlist, query string) ([]string, map[string]int) {
	query = strings.ToLower(strings.TrimSpace(query))
	added := make(map[string]bool, len(f.Playlists))
	for _, e := range f.Playlists {
		added[e.URI] = true
	}
	names := make(map[string]int, len(known))
	ids := make([]string, 0, len(known))
	for id, pl := range known {
		name := strings.ToLower(pl.DisplayName())
		names[name]++
		if !added[id] && (query == "" || strings.Contains(name, query) || strings.Contains(strings.ToLower(id), query)) {
			ids = append(ids, id)
		}
	}
	slices.SortFunc(ids, func(x, y string) int {
		if order := strings.Compare(strings.ToLower(known[x].DisplayName()), strings.ToLower(known[y].DisplayName())); order != 0 {
			return order
		}
		return strings.Compare(x, y)
	})
	return ids, names
}

func (a *app) playlistFolderPicker(c *ui.Context, f playlistFolder, known map[string]*spotify.Playlist) {
	v, p := &a.folders, a.pal
	const pageSize = 8
	ui.Column(c).FillWidth().Gap(6).Padding(10).Radius(8).Border(1, p.hairline).
		Background(p.bg.Mix(p.sidebar, .68)).Children(func() {
		if v.link.open {
			a.playlistFolderLinkForm(c.Key("playlist-link"), f)
			return
		}
		ui.Row(c.Key("tools")).FillWidth().Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
			label := l10n.T("Find a playlist to add")
			input := ui.TextInput(c.Key("search"), &v.query).Label(label).Placeholder(label).Grow(1).MinWidth(130).
				Direction(folderInputDirection(c, v.query)).MaxLength(120)
			if v.link.returnFocus == 0 {
				input.AutoFocus()
			}
			if input.Changed() {
				v.pickerPage = 0
			}
			byLink := motionButton(c.Key("add-by-link"), l10n.T("Add by link")).Disabled(len(f.Playlists) >= maxFolderPlaylists)
			if v.link.returnFocus > 0 {
				if byLink.Focused() {
					v.link.returnFocus = 0
				} else {
					byLink.Focus(ui.FocusOptions{})
					v.link.returnFocus--
					if v.link.returnFocus > 0 {
						// The link text editor is being removed. Give its
						// trigger a final focus opportunity after focus repair.
						c.AnimationFrame()
					}
				}
			}
			if byLink.Clicked() {
				v.link = folderPlaylistLinkView{open: true}
				v.notice = ""
			}
			if motionButton(c.Key("done"), l10n.T("Done adding")).Clicked() {
				v.picker = false
				v.link = folderPlaylistLinkView{}
			}
		})
		if len(f.Playlists) >= maxFolderPlaylists {
			ui.Text(c, l10n.T("Folder limit reached.")).TextColor(p.muted).FontSize(13)
			return
		}
		ids, names := folderAdds(f, known, v.query)
		if len(ids) == 0 {
			ui.Text(c, l10n.T("No loaded playlists match.")).TextColor(p.muted).FontSize(13)
			return
		}
		pages := (len(ids) + pageSize - 1) / pageSize
		v.pickerPage = min(max(v.pickerPage, 0), pages-1)
		begin := v.pickerPage * pageSize
		for _, uri := range ids[begin:min(len(ids), begin+pageSize)] {
			pl := known[uri]
			name := pl.DisplayName()
			label, ref := name, ""
			if names[strings.ToLower(name)] > 1 {
				ref = strings.TrimPrefix(uri, "spotify:playlist:")
				label = name + " · " + ref
			}
			row := ui.ButtonBase(c.Key(uri)).FillWidth().MinHeight(34).Padding(5, 6).Gap(8).
				AlignItems(ui.Center).FocusRing(true).Radius(6).Label(label)
			if row.Hovered() {
				row.Background(p.hover)
			}
			row.Children(func() {
				identityIconAt(c, iconPlus, 15).TextColor(p.accent).Shrink(0)
				metadataText(c.Key("title"), name).Grow(1).MinWidth(0).SingleLine().Tooltip(name)
				if ref != "" {
					ui.Text(c.Key("uri"), ref).Direction(ui.LeftToRight).FontSize(11).TextColor(p.muted).SingleLine()
				}
			})
			if row.Clicked() {
				a.editPlaylistFolder(f.ID, func(next *playlistFolder) error {
					if len(next.Playlists) >= maxFolderPlaylists {
						return errFolderFull
					}
					if slices.ContainsFunc(next.Playlists, func(entry folderEntry) bool { return entry.URI == uri }) {
						return errFolderData
					}
					next.Playlists = append(next.Playlists, folderEntry{URI: uri, Name: folderEntryName(name)})
					return nil
				})
			}
		}
		if pages > 1 {
			prev, next := navChevrons(c)
			ui.Row(c.Key("page")).Gap(6).AlignItems(ui.Center).Children(func() {
				if iconButton(c.Key("prev"), prev, 15, p.muted, l10n.T("Previous page")).Disabled(v.pickerPage == 0).Clicked() {
					v.pickerPage--
				}
				ui.Text(c.Key("count"), fmt.Sprintf("%d / %d", v.pickerPage+1, pages)).
					Direction(ui.LeftToRight).FontSize(12).TextColor(p.muted)
				if iconButton(c.Key("next"), next, 15, p.muted, l10n.T("Next page")).Disabled(v.pickerPage == pages-1).Clicked() {
					v.pickerPage++
				}
			})
		}
	})
}
