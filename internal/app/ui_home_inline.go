package app

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

// An in-window drag carries a private, per-edit token and a stable section
// ID, never account data, playlist data, or an external drag format.
type homeEditSession struct{ marker byte }

type homeSectionDrag struct {
	session *homeEditSession
	id      string
}

type inlineHomeEdit struct {
	app          *app
	v            *homeLayoutPanel
	order, shown []string
	titles       map[string]string
}

// A draft uses an already-decoded rendition, never the download/disk
// loader. The nearest regular rendition preserves the normal cover tint.
func (a *app) homePreviewCover(url string, pixels int) *artwork {
	if url == "" || a.art == nil {
		return nil
	}
	if art := a.art.art[regularCoverRequest(url, pixels)]; bitmap(art) != nil {
		return art
	}
	if art := a.cachedFolderArtwork(url); art != nil {
		return art
	}
	if a.art.original.source == url && bitmap(a.art.original.cover) != nil {
		return a.art.original.cover
	}
	return nil
}

func (a *app) homeDraftPreview(c *ui.Context, render func()) {
	ui.Column(c).FillWidth().MinWidth(0).Disabled(true).DimDisabled(false).AccessHidden(true).Children(func() {
		old := a.homeLayout.preview
		a.homeLayout.preview = true
		defer func() { a.homeLayout.preview = old }()
		render()
	})
}

func (a *app) inlineHomeToolbar(c *ui.Context, v *homeLayoutPanel, blocks []homeLayoutBlock, pinned, shortcuts, recent bool) {
	p := a.pal
	var hidden []homeLayoutBlock
	for _, b := range orderedHomeLayout(blocks, v.draft.Order) {
		// Offer real sections that can show immediately. Preserve overrides
		// for absent content, without giving the user an empty preview slot.
		if b.id == "" || b.id == homePinnedID && !pinned || b.id == homeShortcutsID && !shortcuts ||
			b.id == homeSongsID && !recent || v.draft.shows(b.id, b.legacyHidden) {
			continue
		}
		if b.id == homeSongsID && a.settings.AppTheme == "midnight" {
			b.title = l10n.T("Recently played")
		}
		hidden = append(hidden, b)
	}
	panel := ui.Column(c.Key("inline-home-toolbar")).Sticky().FillWidth().Gap(6).
		Padding(8, 10).Radius(10).Background(p.bg.Mix(p.sidebar, .78)).Border(1, p.hairline).
		Margin(0, 0, 14, 0)
	panel.Children(func() {
		ui.Row(c.Key("edit-home-actions")).FillWidth().AlignItems(ui.Center).Wrap().Gap(6).Children(func() {
			ui.Text(c, l10n.T("Edit Home")).Role(ui.RoleHeading).Level(2).FontSize(15).
				FontWeight(710).Grow(1).MinWidth(72)
			if len(hidden) != 0 {
				label := l10n.T("Hidden sections")
				menu := ui.PopoverMenuButton(c.Key("hidden"), label, func(m *ui.Menu) {
					for _, b := range hidden {
						if m.Item(l10n.T("Show section") + ": " + b.title).Chosen() {
							if v.draft.setShown(b.id, true) {
								v.snap, v.focusSection = true, b.id
							} else {
								v.notice = "Too many Home layout changes."
							}
						}
					}
				}).Label(label).FocusRing(true).Disabled(v.loadFailed)
				if v.focusHidden {
					menu.Focus(ui.FocusOptions{})
					v.focusHidden = false
				}
			}
			if motionButton(c.Key("reset"), l10n.T("Restore Home layout")).FocusRing(true).Disabled(v.loadFailed).Clicked() {
				v.draft, v.notice = defaultHomeLayout(), ""
				v.draft.ClearLegacy, v.snap = true, true
			}
			if motionButton(c.Key("cancel"), l10n.T("Cancel")).FocusRing(true).Clicked() {
				closeHomeLayout(v)
			}
			save := motionPrimaryButton(c.Key("save"), l10n.T("Save")).FocusRing(true).Disabled(v.loadFailed)
			if v.focusSave {
				save.Focus(ui.FocusOptions{})
				v.focusSave = false
			}
			if save.Clicked() && a.applyHomeLayout(v, v.draft) {
				closeHomeLayout(v)
			}
		})
		a.broadcastWidgetOptions(c.Key("broadcast-widget-options"), v)
		if v.notice != "" {
			ui.Text(c.Key("edit-home-notice"), l10n.T(v.notice)).FontSize(13).TextColor(p.text).MaxLines(3)
		}
	})
}

func (d *inlineHomeEdit) move(id, target string) {
	from, to := slices.Index(d.order, id), slices.Index(d.order, target)
	if from < 0 || to < 0 || from == to || d.v.loadFailed {
		return
	}
	if moveHomeLayout(&d.v.draft, d.order, id, to-from) {
		d.v.snap, d.v.focusSection = true, id
	} else {
		d.v.notice = "Too many Home layout changes."
	}
}

func (d *inlineHomeEdit) dropTarget(shell ui.Element, id string) {
	if id == "" || d.v.loadFailed {
		return
	}
	if seen, ok := ui.DragOver[homeSectionDrag](shell); ok && seen.session == d.v.session && seen.id != id {
		shell.Border(1, d.app.pal.accent)
	}
	if value, ok := ui.Drop[homeSectionDrag](shell); ok && value.session != nil && value.session == d.v.session &&
		slices.Contains(d.shown, value.id) {
		d.move(value.id, id)
	}
}

func (d *inlineHomeEdit) controls(c *ui.Context, id string, showTitle bool) {
	p, title := d.app.pal, d.titles[id]
	if id == "" {
		return
	}
	index := slices.Index(d.shown, id)
	ui.Row(c.Key("inline-controls")).FillWidth().MinWidth(0).Height(30).AlignItems(ui.Center).Gap(5).Children(func() {
		if showTitle {
			ui.Text(c, title).FontSize(15).FontWeight(680).SingleLine().MinWidth(0).Grow(1)
		} else {
			ui.Box(c).Grow(1).MinWidth(0).Height(1).Background(p.hairline)
		}
		// MyGo menus open on pointer-down. The separate pointer grip
		// never opens a menu; the adjacent button is the keyboard route.
		if !d.v.loadFailed && len(d.shown) > 1 {
			label := l10n.T("Drag section") + ": " + title
			grip := ui.Box(c.Key("grip")).Size(29, 27).Shrink(0).Center().
				Label(label).Tooltip(label).AccessHidden(true).Cursor(ui.CursorGrab).
				Drag(homeSectionDrag{d.v.session, id})
			grip.Children(func() { identityIcon(c, iconReorderGrip).Size(16, 16).TextColor(p.text).PassThrough() })
		}
		label := l10n.T("Section options") + ": " + title
		menu := iconButton(c.Key("section-menu"), iconMore, 16, p.text, label).
			Size(29, 27).FocusRing(true).Tooltip(label).Disabled(d.v.loadFailed)
		menu.PopoverMenuButton(func(m *ui.Menu) {
			if m.Item(l10n.T("Move up")).Disabled(index <= 0).Chosen() && index > 0 {
				d.move(id, d.shown[index-1])
			}
			if m.Item(l10n.T("Move down")).Disabled(index < 0 || index+1 >= len(d.shown)).Chosen() &&
				index >= 0 && index+1 < len(d.shown) {
				d.move(id, d.shown[index+1])
			}
			if m.Item(l10n.T("Hide section")).Chosen() {
				if d.v.draft.setShown(id, false) {
					d.v.focusHidden, d.v.snap = true, true
				} else {
					d.v.notice = "Too many Home layout changes."
				}
			}
		})
		if d.v.focusSection == id {
			menu.Focus(ui.FocusOptions{})
			d.v.focusSection = ""
		}
	})
}

func (d *inlineHomeEdit) section(c *ui.Context, id string, title bool, render func()) {
	panel := ui.Column(c.Key("home-inline:" + id)).FillWidth().MinWidth(0).Gap(3)
	d.dropTarget(panel, id)
	panel.Children(func() {
		d.controls(c, id, title)
		if id == homeShortcutsID && d.app.broadcastHomeActive() {
			// Its individual bodies, not the widget editor, are passive.
			render()
		} else {
			d.app.homeDraftPreview(c.Key("visible-home-preview"), render)
		}
	})
}
