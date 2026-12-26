package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

func (a *app) folderControlCard(c *ui.Context) ui.Element {
	p := a.pal
	radius := float32(15)
	if a.y2kActive() {
		radius = 4
	}
	card := ui.Column(c).FillWidth().MinWidth(0).Padding(15, 17).Gap(9).Radius(radius).
		Background(p.bg.Mix(p.sidebar, .68)).Border(1, p.hairline)
	if a.chromeActive() && !c.Preferences().HighContrast {
		chromeTrim(card, radius, false)
	}
	return card
}

func (a *app) folderControlMark(c *ui.Context, mark *ui.SVG) {
	p := a.pal
	ui.Box(c).Size(38, 38).Radius(10).Background(p.sidebar.Mix(p.accent, .10)).
		Border(1, p.hairline).Shrink(0).Center().AccessHidden(true).Children(func() {
		identityIconAt(c, mark, 18).TextColor(p.text)
	})
}

func (a *app) playlistFolderCreatePanel(c *ui.Context, first bool) {
	v, p := &a.folders, a.pal
	a.folderControlCard(c).MaxWidth(620).Margin(0, 0, 18, 0).Children(func() {
		heading := "Create folder"
		if first {
			heading = "No folders yet."
		}
		ui.Row(c.Key("intro")).AlignItems(ui.Center).FillWidth().Gap(11).Children(func() {
			a.folderControlMark(c.Key("symbol"), folderIcon)
			ui.Text(c.Key("title"), l10n.T(heading)).TextColor(p.text).FontSize(18).FontWeight(700).
				Role(ui.RoleHeading).Level(2).Grow(1).MinWidth(0)
		})
		caption := ui.Text(c.Key("name-caption"), l10n.T("Folder name")).TextColor(p.muted).FontSize(12)
		ui.Row(c.Key("create-row")).FillWidth().Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
			in := ui.TextInput(c.Key("folder-name"), &v.name).LabelledBy(caption).
				Placeholder(l10n.T("e.g. Late Night")).Grow(1).MinWidth(128).MinHeight(38).
				Direction(folderInputDirection(c, v.name)).MaxLength(folderNameLimit)
			if v.creating {
				in.AutoFocus()
			}
			if v.createNameFocus {
				in.Focus(ui.FocusOptions{})
				v.createNameFocus = false
			}
			name := strings.TrimSpace(v.name)
			valid := validFolderName(name)
			btn := motionPrimaryButton(c.Key("create"), l10n.T("Create folder")).MinHeight(38).FocusRing(true).Disabled(!valid)
			if (in.Submitted() || btn.Clicked()) && valid &&
				a.changePlaylistFolders(func(s *playlistFolderStore) error { return s.makeFolder(name) }) {
				v.name, v.creating = "", false
				v.returnCard = v.store.Folders[len(v.store.Folders)-1].ID
				return
			}
			if !first && (motionButton(c.Key("cancel-create"), l10n.T("Cancel")).MinHeight(38).FocusRing(true).Clicked() || in.Shortcut(0, ui.KeyEscape)) {
				v.name, v.creating, v.createFocus = "", false, true
			}
		})
		a.folderNameExamples(c.Key("folder-name-examples"))
	})
}

func (a *app) playlistFolderDetailHeader(c *ui.Context, f playlistFolder) {
	v, p := &a.folders, a.pal
	a.folderControlCard(c).Margin(9, 0, 15, 0).Children(func() {
		ui.Row(c.Key("identity")).FillWidth().AlignItems(ui.Center).Gap(11).Children(func() {
			a.folderControlMark(c.Key("symbol"), folderIcon)
			ui.Column(c.Key("metadata")).MinWidth(0).Grow(1).Gap(2).Children(func() {
				metadataText(c.Key("folder-title"), f.Name).FontSize(27).FontWeight(730).MaxLines(2).
					Role(ui.RoleHeading).Level(1)
				ui.Text(c.Key("folder-detail-count"), fmt.Sprintf(l10n.T("Playlists: %d"), len(f.Playlists))).
					FontSize(12).TextColor(p.muted).SingleLine()
			})
		})
		ui.Divider(c.Key("split")).Background(p.hairline)
		ui.Row(c.Key("actions")).FillWidth().Wrap().AlignItems(ui.Center).Gap(10).Children(func() {
			add := motionPrimaryButton(c.Key("picker-open"), l10n.T("Add playlists")).MinHeight(36).FocusRing(true).
				Disabled(v.picker || v.removing || v.editing || len(f.Playlists) >= maxFolderPlaylists)
			if v.members.focusAdd {
				add.Focus(ui.FocusOptions{})
				v.members.focusAdd = false
			}
			if add.Clicked() {
				v.picker, v.query, v.pickerPage = true, "", 0
				v.link = folderPlaylistLinkView{}
			}
			a.playlistFolderActionsMenu(c.Key("options"), f)
			ui.Box(c.Key("space")).Grow(1).MinWidth(0)
			ui.Row(c.Key("folder-home-setting")).AlignItems(ui.Center).Gap(8).MinHeight(34).Children(func() {
				label := l10n.T("Show on Home")
				ui.Text(c.Key("caption"), label).FontSize(13).FontWeight(650).TextColor(p.text).AccessHidden(true)
				shown := f.ShowOnHome
				if ui.Switch(c.Key("pin-folder"), &shown).Label(label).Bind(&v.pinToggle).Changed() {
					a.editPlaylistFolder(f.ID, func(next *playlistFolder) error { next.ShowOnHome = shown; return nil })
				}
			})
		})
	})
}

func (a *app) playlistFolderActionsMenu(c *ui.Context, f playlistFolder) {
	v := &a.folders
	owner := v.account
	more := motionButton(c, l10n.T("More")).MinHeight(36).FocusRing(true).Disabled(v.editing || v.removing)
	if v.optionsFocus {
		more.Focus(ui.FocusOptions{})
		v.optionsFocus = false
	}
	opts := ui.PopoverMenuButtonOptions{At: ui.AnchorBottomStart, Self: ui.AnchorTopStart}
	if !c.Preferences().HighContrast {
		// Keep the options opaque over colorful playlist artwork.
		panelRadius, itemRadius := float32(12), float32(7)
		if a.y2kActive() {
			panelRadius, itemRadius = 4, 3
		}
		opts.Panel = func(panel ui.Element) {
			panel.Padding(5).Radius(panelRadius).Background(a.pal.sidebar).Border(1, a.pal.hairline)
			if a.chromeActive() {
				chromeTrim(panel, panelRadius, false)
			}
		}
		opts.Item = func(row ui.Element) { row.Radius(itemRadius) }
	}
	more.PopoverMenuButton(func(m *ui.Menu) {
		rename := m.Item(l10n.T("Rename folder")).Icon(a.menuIcon(iconEdit)).Chosen()
		m.Separator()
		remove := m.Item(l10n.T("Delete local folder")).Icon(a.menuIcon(iconTrash)).Danger().Chosen()
		if (!rename && !remove) || a.route.page != pagePlaylistFolders || owner == "" ||
			v.account != owner || a.playlistFolderAccount() != owner || v.current != f.ID || v.store.folder(f.ID) == nil {
			return
		}
		v.picker, v.link, v.notice = false, folderPlaylistLinkView{}, ""
		v.editing, v.removing = rename, remove
		if rename {
			v.rename = v.store.folder(f.ID).Name
		}
		a.redraw()
	}, opts)
}

func (a *app) playlistFolderRenamePanel(c *ui.Context, f playlistFolder) {
	v, p := &a.folders, a.pal
	a.folderControlCard(c).MaxWidth(620).Margin(0, 0, 14, 0).Children(func() {
		caption := ui.Text(c.Key("caption"), l10n.T("Folder name")).FontSize(12).TextColor(p.muted)
		ui.Row(c.Key("rename-row")).FillWidth().Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
			field := ui.TextInput(c.Key("rename-field"), &v.rename).LabelledBy(caption).
				Grow(1).MinWidth(128).MinHeight(38).
				Direction(folderInputDirection(c, v.rename)).MaxLength(folderNameLimit).AutoFocus()
			name := strings.TrimSpace(v.rename)
			btn := motionPrimaryButton(c.Key("save-rename"), l10n.T("Save")).MinHeight(38).FocusRing(true).Disabled(!validFolderName(name))
			if (field.Submitted() || btn.Clicked()) && validFolderName(name) &&
				a.editPlaylistFolder(f.ID, func(next *playlistFolder) error { next.Name = name; return nil }) {
				v.editing, v.optionsFocus = false, true
			}
			if motionButton(c.Key("cancel-rename"), l10n.T("Cancel")).MinHeight(38).FocusRing(true).Clicked() || field.Shortcut(0, ui.KeyEscape) {
				v.editing, v.optionsFocus = false, true
			}
		})
	})
}

func (a *app) playlistFolderDeletePanel(c *ui.Context, f playlistFolder) {
	v, p := &a.folders, a.pal
	card := a.folderControlCard(c).MaxWidth(620).Margin(0, 0, 14, 0)
	card.Children(func() {
		ui.Text(c.Key("warning"), l10n.T("Delete only this folder? Your playlists are kept.")).
			TextColor(p.text).FontSize(15).FontWeight(650)
		ui.Row(c.Key("confirm-actions")).Wrap().Gap(8).Children(func() {
			if motionButton(c.Key("cancel"), l10n.T("Cancel")).MinHeight(36).FocusRing(true).AutoFocus().Clicked() ||
				card.Shortcut(0, ui.KeyEscape) {
				v.removing, v.optionsFocus = false, true
				return
			}
			if motionButton(c.Key("confirm"), l10n.T("Confirm folder deletion")).MinHeight(36).FocusRing(true).Clicked() &&
				a.changePlaylistFolders(func(s *playlistFolderStore) error { return s.deleteFolder(f.ID) }) {
				a.selectPlaylistFolder(0)
			}
		})
	})
}
