package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

type folderSetupKind uint8

const (
	folderSetupMade folderSetupKind = iota
	folderSetupSaved
	folderSetupPageSize = 5
)

type folderSetupMember struct {
	entry    folderEntry
	label    string
	included bool
}

type folderSetupGroup struct {
	kind     folderSetupKind
	label    string
	name     string
	included bool
	overflow int
	page     int
	members  []folderSetupMember
}

type folderSetupDraft struct {
	account string
	open    bool
	focus   bool
	groups  []folderSetupGroup
}

func (group *folderSetupGroup) selected() int {
	if !group.included {
		return 0
	}
	n := 0
	for _, m := range group.members {
		if m.included {
			n++
		}
	}
	return n
}

func folderSetupExisting(store *playlistFolderStore) (map[string]bool, map[string]bool) {
	names := make(map[string]bool, len(store.Folders))
	members := make(map[string]bool)
	for _, f := range store.Folders {
		names[strings.ToLower(f.Name)] = true
		for _, m := range f.Playlists {
			members[m.URI] = true
		}
	}
	return names, members
}

func folderSetupName(base string, taken map[string]bool) string {
	name := base
	for n := 2; taken[strings.ToLower(name)]; n++ {
		name = fmt.Sprintf("%s %d", base, n)
	}
	return name
}

// Build once at the user's request. Loaded library provenance is reliable;
// title/genre guesses, open playlist pages, albums and Liked Songs are not.
func (a *app) newFolderSetupDraft() folderSetupDraft {
	d := folderSetupDraft{open: true, focus: true, account: a.folders.account}
	taken, seen := folderSetupExisting(&a.folders.store)
	for _, source := range [...]struct {
		kind  folderSetupKind
		label string
		lists []spotify.Playlist
	}{
		{folderSetupMade, l10n.T("Created by me"), a.mine},
		{folderSetupSaved, l10n.T("Saved playlists"), a.saved},
	} {
		group := folderSetupGroup{kind: source.kind, label: source.label, included: true}
		names := make(map[string]int)
		for _, p := range source.lists {
			if !validFolderPlaylist(p.ID) || seen[p.ID] {
				continue
			}
			seen[p.ID] = true
			if len(group.members) >= maxFolderPlaylists {
				group.overflow++
				continue
			}
			name := folderEntryName(p.DisplayName())
			key := strings.ToLower(name)
			names[key]++
			group.members = append(group.members, folderSetupMember{
				entry: folderEntry{URI: p.ID, Name: name}, label: name, included: true,
			})
		}
		if len(group.members) == 0 {
			continue
		}
		for i := range group.members {
			m := &group.members[i]
			if m.label == "" || names[strings.ToLower(m.label)] > 1 {
				suffix := strings.TrimPrefix(m.entry.URI, "spotify:playlist:")
				if m.label == "" {
					m.label = suffix
				} else {
					m.label += " · " + suffix
				}
			}
		}
		group.name = folderSetupName(source.label, taken)
		taken[strings.ToLower(group.name)] = true
		d.groups = append(d.groups, group)
	}
	return d
}

func folderSetupProblem(store *playlistFolderStore, draft *folderSetupDraft) string {
	names := make(map[string]bool, len(store.Folders)+len(draft.groups))
	for _, f := range store.Folders {
		names[strings.ToLower(f.Name)] = true
	}
	n := 0
	for i := range draft.groups {
		group := &draft.groups[i]
		if group.selected() == 0 {
			continue
		}
		n++
		name := strings.TrimSpace(group.name)
		if !validFolderName(name) {
			return "Enter a name for each folder you want to save."
		}
		key := strings.ToLower(name)
		if names[key] {
			return "Use a different name for each new folder."
		}
		names[key] = true
	}
	if len(store.Folders)+n > maxPlaylistFolders {
		return "Folder limit reached."
	}
	if n == 0 && len(draft.groups) != 0 {
		return "Select at least one playlist."
	}
	return ""
}

func (a *app) closeFolderSetup() {
	a.folders.setup = folderSetupDraft{}
	a.folders.setupReturnFocus = true
	a.folders.notice = ""
	a.redraw()
}

func (a *app) saveFolderSetup() bool {
	v := &a.folders
	d := &v.setup
	if !d.open || d.account == "" || d.account != a.playlistFolderAccount() ||
		len(d.groups) == 0 || folderSetupProblem(&v.store, d) != "" {
		return false
	}
	// Check only the current cache. Nothing here opens or edits Spotify or
	// refreshes the network. A changed membership must be reviewed again.
	library := make(map[string]folderSetupKind, len(a.mine)+len(a.saved))
	for _, p := range a.saved {
		if validFolderPlaylist(p.ID) {
			library[p.ID] = folderSetupSaved
		}
	}
	for _, p := range a.mine {
		if validFolderPlaylist(p.ID) {
			library[p.ID] = folderSetupMade
		}
	}
	var conflict string
	saved := a.changePlaylistFolders(func(store *playlistFolderStore) error {
		if conflict = folderSetupProblem(store, d); conflict != "" {
			return errFolderData
		}
		_, occupied := folderSetupExisting(store)
		for i := range d.groups {
			group := &d.groups[i]
			n := group.selected()
			if n == 0 {
				continue
			}
			if n > maxFolderPlaylists {
				return errFolderFull
			}
			entries := make([]folderEntry, 0, n)
			for _, m := range group.members {
				if !m.included {
					continue
				}
				uri := m.entry.URI
				kind, ok := library[uri]
				if !ok || kind != group.kind || occupied[uri] {
					conflict = "Your playlists or folders changed. Reopen setup to review."
					return errFolderData
				}
				occupied[uri] = true
				entries = append(entries, m.entry)
			}
			if err := store.makeFolder(strings.TrimSpace(group.name)); err != nil {
				return err
			}
			store.Folders[len(store.Folders)-1].Playlists = entries
		}
		return nil
	})
	if !saved {
		if conflict != "" {
			v.notice = conflict
		}
		return false
	}
	a.closeFolderSetup()
	return true
}

func (a *app) folderNameExamples(c *ui.Context) {
	v, p := &a.folders, a.pal
	width, _ := c.Size()
	// Small windows get the example placeholder, without crowding the input.
	if strings.TrimSpace(v.name) != "" || width-a.sidebarSize()-2*pagePad < 490 {
		return
	}
	ui.Row(c).FillWidth().Wrap().Gap(6).AlignItems(ui.Center).Margin(0, 0, 12, 0).Children(func() {
		ui.Text(c, l10n.T("Examples")).TextColor(p.muted).FontSize(12)
		for _, key := range [...]string{"Late Night", "Workout", "Road Trips"} {
			name := l10n.T(key)
			btn := motionButton(c.Key(key), name).FocusRing(true)
			btn.Label(fmt.Sprintf(l10n.T("Use name: %s"), name))
			if btn.Clicked() {
				v.name, v.createNameFocus = name, true
			}
		}
	})
}

func (a *app) playlistFolderSetup(c *ui.Context) {
	v, p := &a.folders, a.pal
	d := &v.setup
	panel := ui.Column(c).FillWidth().Gap(10)
	panel.Children(func() {
		ui.Text(c, l10n.T("Review the suggested folders. Nothing is saved until you choose Save folders.")).
			TextColor(p.muted).FontSize(13)
		if len(d.groups) == 0 {
			ui.Text(c, l10n.T("No unfiled playlists are loaded yet.")).TextColor(p.muted).FontSize(13)
		}
		for i := range d.groups {
			group := &d.groups[i]
			a.playlistFolderSetupGroup(c.Key(i), group, d.focus && i == 0)
		}
		problem := folderSetupProblem(&v.store, d)
		if problem != "" {
			ui.Text(c.Key("setup-problem"), l10n.T(problem)).TextColor(p.muted).FontSize(13)
		}
		a.folderNotice(c)
		ui.Row(c.Key("setup-actions")).FillWidth().Wrap().Gap(8).Children(func() {
			if motionPrimaryButton(c.Key("save"), l10n.T("Save folders")).Disabled(len(d.groups) == 0 || problem != "").Clicked() {
				a.saveFolderSetup()
				return
			}
			cancel := motionButton(c.Key("cancel"), l10n.T("Cancel"))
			if d.focus && len(d.groups) == 0 {
				cancel.Focus(ui.FocusOptions{})
			}
			if cancel.Clicked() || panel.Shortcut(0, ui.KeyEscape) {
				a.closeFolderSetup()
			}
		})
	})
	d.focus = false
}

func (a *app) playlistFolderSetupGroup(c *ui.Context, group *folderSetupGroup, focus bool) {
	p := a.pal
	ui.Column(c).FillWidth().Gap(6).Padding(10).Radius(8).Border(1, p.hairline).
		Background(p.bg.Mix(p.sidebar, .68)).Children(func() {
		ui.Checkbox(c.Key("include"), &group.included, group.label).FillWidth()
		if !group.included {
			return
		}
		nameLabel := fmt.Sprintf(l10n.T("Folder name for %s"), group.label)
		input := ui.TextInput(c.Key("name"), &group.name).Label(nameLabel).
			Placeholder(l10n.T("Folder name")).FillWidth().MinWidth(0).
			Direction(folderInputDirection(c, group.name)).MaxLength(folderNameLimit)
		if focus {
			input.Focus(ui.FocusOptions{})
		}
		ui.Text(c.Key("picked"), fmt.Sprintf(l10n.T("Selected playlists: %d of %d"), group.selected(), len(group.members))).
			TextColor(p.muted).FontSize(12)
		if group.overflow > 0 {
			ui.Text(c.Key("overflow"), fmt.Sprintf(l10n.T("Not included in this draft: %d"), group.overflow)).
				TextColor(p.muted).FontSize(12)
		}
		pages := (len(group.members) + folderSetupPageSize - 1) / folderSetupPageSize
		page := min(max(0, group.page), pages-1)
		begin := page * folderSetupPageSize
		for i := begin; i < min(len(group.members), begin+folderSetupPageSize); i++ {
			m := &group.members[i]
			ui.Checkbox(c.Key(m.entry.URI), &m.included, m.label).FillWidth().MinWidth(0)
		}
		if pages > 1 {
			prev, next := navChevrons(c)
			ui.Row(c.Key("pages")).Gap(6).AlignItems(ui.Center).Children(func() {
				if iconButton(c.Key("prev"), prev, 15, p.muted, l10n.T("Previous page")).Disabled(page == 0).Clicked() {
					group.page = page - 1
				}
				ui.Text(c, fmt.Sprintf("%d / %d", page+1, pages)).FontSize(12).TextColor(p.muted).Direction(ui.LeftToRight)
				if iconButton(c.Key("next"), next, 15, p.muted, l10n.T("Next page")).Disabled(page+1 == pages).Clicked() {
					group.page = page + 1
				}
			})
		}
	})
}
