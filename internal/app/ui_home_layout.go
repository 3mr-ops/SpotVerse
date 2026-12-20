package app

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

type homeLayoutPanel struct {
	account, path         string
	loaded, editing, snap bool
	loadFailed            bool
	saved, draft          homeLayoutPrefs
	notice                string
}

type homeLayoutBlock struct {
	id, title    string
	shelf        *spotify.HomeSection
	legacyHidden bool
}

func (a *app) homeLayoutState() *homeLayoutPanel {
	account := a.playlistFolderAccount()
	v := &a.homeLayout
	if v.loaded && v.account == account {
		return v
	}
	*v = homeLayoutPanel{account: account, loaded: true, snap: v.loaded}
	v.path = homeLayoutPath(a.settings.path, account)
	var err error
	v.saved, err = readHomeLayout(v.path)
	v.loadFailed = err != nil
	return v
}

func (a *app) editHomeLayout() {
	v := a.homeLayoutState()
	if a.homeFacet != "" || v.account == "" {
		return
	}
	v.draft, v.editing, v.notice, v.snap = v.saved.clone(), true, "", true
	if v.loadFailed {
		v.notice = "Could not read the saved Home layout."
	}
	a.pageScroll = ui.ScrollState{}
}

func (a *app) applyHomeLayout(v *homeLayoutPanel, next homeLayoutPrefs) bool {
	if v.account == "" || v.account != a.playlistFolderAccount() || v.loadFailed {
		return false
	}
	if err := saveHomeLayout(v.path, v.saved, next); err != nil {
		v.notice = "Could not save your Home layout."
		return false
	}
	v.saved, v.notice, v.snap = next.clone(), "", true
	return true
}

func closeHomeLayout(v *homeLayoutPanel) {
	v.editing, v.draft, v.notice, v.snap = false, homeLayoutPrefs{}, "", true
}

func (a *app) homeLayoutBlocks(sections []spotify.HomeSection) []homeLayoutBlock {
	blocks := make([]homeLayoutBlock, 0, len(sections)+3)
	blocks = append(blocks,
		homeLayoutBlock{id: homePinnedID, title: l10n.T("Pinned folders")},
		homeLayoutBlock{id: homeShortcutsID, title: l10n.T("Your shortcuts"), legacyHidden: a.settings.HideHomeShortcuts},
		homeLayoutBlock{id: homeSongsID, title: l10n.T("Recently played") + " · " + l10n.T("Songs"), legacyHidden: a.settings.HideHomeShortcuts},
	)
	recent := false
	for i := range sections {
		s := &sections[i]
		id := homeFeedPrefix + s.URI
		if s.Recent && !recent {
			recent, id = true, homeCollectionsID
		}
		if !validHomeLayoutID(id) || slices.ContainsFunc(blocks, func(b homeLayoutBlock) bool { return b.id == id }) {
			id = "" // volatile titles are never written to a user's preferences
		}
		blocks = append(blocks, homeLayoutBlock{id: id, title: l10n.T(s.Title), shelf: s,
			legacyHidden: slices.Contains(a.settings.HiddenHomeShelves, sectionKey(s))})
	}
	return blocks
}

// Order only stable blocks. Title-only feed sections keep their original
// slots, and a transient disappearance never discards a saved position.
func orderedHomeLayout(blocks []homeLayoutBlock, order []string) []homeLayoutBlock {
	if len(order) == 0 {
		return blocks
	}
	byID := make(map[string]homeLayoutBlock, len(blocks))
	for _, block := range blocks {
		if block.id != "" {
			byID[block.id] = block
		}
	}
	selected := make([]homeLayoutBlock, 0, len(byID))
	for _, id := range order {
		if block, ok := byID[id]; ok {
			selected = append(selected, block)
			delete(byID, id)
		}
	}
	for _, block := range blocks {
		if _, ok := byID[block.id]; ok {
			selected = append(selected, block)
		}
	}
	out := slices.Clone(blocks)
	at := 0
	for i := range out {
		if out[i].id != "" {
			out[i] = selected[at]
			at++
		}
	}
	return out
}

func moveHomeLayout(prefs *homeLayoutPrefs, editable []string, id string, offset int) bool {
	from := slices.Index(editable, id)
	to := from + offset
	if from < 0 || to < 0 || to >= len(editable) {
		return false
	}
	order := slices.Clone(editable)
	order[from], order[to] = order[to], order[from]
	// Do not lose server sections that happen to be absent on this visit.
	next := make([]string, 0, max(len(order), len(prefs.Order)))
	i := 0
	for _, old := range prefs.Order {
		if slices.Contains(order, old) {
			next = append(next, order[i])
			i++
		} else {
			next = append(next, old)
		}
	}
	next = append(next, order[i:]...)
	if len(next) > homeLayoutLimit {
		return false
	}
	prefs.Order = next
	return true
}

func (a *app) homeLayoutEditor(c *ui.Context, v *homeLayoutPanel, blocks []homeLayoutBlock) {
	p := a.pal
	panel := ui.Column(c.Key("edit-home-panel")).FillWidth().MaxWidth(780).Gap(8).
		Padding(12).Radius(10).Background(p.sidebar).Border(1, p.hairline)
	panel.Children(func() {
		ui.Text(c, l10n.T("Edit Home")).Role(ui.RoleHeading).Level(2).FontSize(23).FontWeight(700)
		if panel.Shortcut(0, ui.KeyEscape) {
			closeHomeLayout(v)
			return
		}
		ui.Row(c.Key("edit-home-actions")).FillWidth().Wrap().Gap(8).Children(func() {
			if motionPrimaryButton(c.Key("save"), l10n.T("Save")).FocusRing(true).Disabled(v.loadFailed).Clicked() &&
				a.applyHomeLayout(v, v.draft) {
				closeHomeLayout(v)
				a.pageScroll = ui.ScrollState{}
			}
			if motionButton(c.Key("cancel"), l10n.T("Cancel")).FocusRing(true).Clicked() {
				closeHomeLayout(v)
			}
			if motionButton(c.Key("reset"), l10n.T("Restore Home layout")).FocusRing(true).Disabled(v.loadFailed).Clicked() {
				v.draft, v.notice = defaultHomeLayout(), ""
				v.draft.ClearLegacy, v.snap = true, true
			}
		})
		if !v.editing {
			return
		}
		blocks = orderedHomeLayout(blocks, v.draft.Order)
		var editable []string
		for _, block := range blocks {
			if block.id != "" {
				editable = append(editable, block.id)
			}
		}
		for _, block := range blocks {
			if block.id == "" {
				continue
			}
			id, label := block.id, block.title
			index := slices.Index(editable, id)
			shown := v.draft.shows(id, block.legacyHidden)
			ui.Row(c.Key(id)).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).Padding(7).
				Border(1, p.hairline).Radius(6).Children(func() {
				ui.Text(c, label).Grow(1).MinWidth(83).MaxLines(2).FontSize(14).FontWeight(630)
				toggle := l10n.T("Show section")
				ui.Row(c.Key("visibility")).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Text(c, toggle).FontSize(12).TextColor(p.muted)
					fill, thumb, slot := p.hover.Alpha(.86).Over(p.sidebar), p.text, ui.Start
					if shown {
						fill, thumb, slot = p.accent, p.onAccent, ui.End
					}
					switcher := ui.ButtonBase(c.Key("visible")).Size(36, 21).Shrink(0).PaddingX(3).
						Radius(10.5).Justify(slot).AlignItems(ui.Center).Background(fill).Border(1, p.hairline).
						Role(ui.RoleSwitch).Checked(shown).Label(toggle + ": " + label).FocusRing(true).Disabled(v.loadFailed)
					switcher.Children(func() {
						ui.Box(c).Size(13, 13).Shrink(0).Radius(6.5).Background(thumb).PassThrough().AccessHidden(true)
					})
					space := switcher.Shortcut(0, ui.KeySpace)
					if (switcher.Clicked() || space) && !v.draft.setShown(id, !shown) {
						v.notice = "Too many Home layout changes."
					}
				})
				for _, move := range []struct {
					key, label string
					delta      int
					disabled   bool
				}{
					{"up", "Move up", -1, index == 0},
					{"down", "Move down", 1, index == len(editable)-1},
				} {
					action := l10n.T(move.label)
					if motionButton(c.Key(move.key), action).FocusRing(true).Label(action + ": " + label).
						Disabled(v.loadFailed || move.disabled).Clicked() {
						if moveHomeLayout(&v.draft, editable, id, move.delta) {
							v.snap = true
						} else {
							v.notice = "Too many Home layout changes."
						}
					}
				}
			})
		}
		if v.notice != "" {
			ui.Text(c.Key("edit-home-notice"), l10n.T(v.notice)).FontSize(13).TextColor(p.text).MaxLines(3)
		}
	})
}

func (a *app) renderHomeLayout(c *ui.Context, blocks []homeLayoutBlock, pinned []playlistFolder, shortcuts bool, loading bool) {
	v := a.homeLayoutState()
	shown := make([]homeLayoutBlock, 0, len(blocks))
	midnight, material := a.settings.AppTheme == "midnight", a.materialTheme()
	for _, b := range orderedHomeLayout(blocks, v.saved.Order) {
		if v.saved.shows(b.id, b.legacyHidden) && (b.id != homePinnedID || len(pinned) != 0) {
			shown = append(shown, b)
		}
	}
	hasPin, any := false, false
	for i := 0; i < len(shown); i++ {
		b := shown[i]
		switch b.id {
		case homePinnedID:
			hasPin = len(pinned) > 0
			a.homeFolderShelf(c, pinned)
		case homeShortcutsID, homeSongsID:
			if midnight {
				short, recent := b.id == homeShortcutsID, b.id == homeSongsID
				if i+1 < len(shown) && (shown[i+1].id == homeShortcutsID || shown[i+1].id == homeSongsID) {
					short, recent = true, true
					i++
				}
				a.midnightDeskSections(c.Key("desk:"+b.id), short, recent, b.id == homeSongsID)
			} else if b.id == homeSongsID {
				if !loading || shortcuts {
					a.homeRecentTracks(c)
				}
			} else if material {
				a.materialHomeStart(c)
			} else if a.carbonActive() {
				a.carbonHome(c)
			} else {
				a.shortcutGrid(c)
			}
		default:
			if b.shelf != nil {
				a.homeShelfWithLayout(c.Key(sectionKey(b.shelf)), b.shelf, b.id)
				any = true
			}
		}
	}
	if len(a.homeSections) == 0 {
		if loading {
			showShortcuts := v.saved.shows(homeShortcutsID, a.settings.HideHomeShortcuts)
			if shortcuts || !showShortcuts {
				a.shelvesSkeleton(c, a.pageShimmer(c), 2)
			} else {
				a.homeSkeleton(c, a.pageShimmer(c))
			}
		} else if !hasPin || a.homeErr != "" {
			a.centered(c, a.homeErr, a.loadHome)
		}
	} else if !any && !hasPin && len(shown) == 0 {
		ui.Text(c, l10n.T("All Home sections are hidden.")).TextColor(a.pal.muted).FontSize(13)
	}
}
