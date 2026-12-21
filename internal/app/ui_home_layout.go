package app

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

type homeLayoutPanel struct {
	account, path                     string
	loaded, editing, snap             bool
	loadFailed                        bool
	saved, draft                      homeLayoutPrefs
	notice, focusSection              string
	focusHidden, focusSave, preview   bool
	session                           *homeEditSession
	broadcastFocus, broadcastDragging broadcastModule
	broadcastDragRemainder            float32
	weather                           broadcastWeatherState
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
	v.session = &homeEditSession{marker: 1}
	v.focusSave = true
	if v.loadFailed {
		v.notice = "Could not read the saved Home layout."
	}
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
	v.session, v.focusSection, v.focusHidden, v.focusSave = nil, "", false, false
	v.broadcastFocus, v.broadcastDragging, v.broadcastDragRemainder = 0, 0, 0
}

func (a *app) homeLayoutBlocks(sections []spotify.HomeSection) []homeLayoutBlock {
	blocks := make([]homeLayoutBlock, 0, len(sections)+3)
	blocks = append(blocks,
		homeLayoutBlock{id: homePinnedID, title: l10n.T("Pinned folders")},
		homeLayoutBlock{id: homeShortcutsID, title: l10n.T("Your shortcuts"), legacyHidden: a.settings.HideHomeShortcuts},
		homeLayoutBlock{id: homeSongsID, title: l10n.T("Recently played"), legacyHidden: a.settings.HideHomeShortcuts},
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
	if from < to {
		copy(order[from:to], order[from+1:to+1])
	} else if from > to {
		copy(order[to+1:from+1], order[to:from])
	}
	order[to] = id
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

func (a *app) renderHomeLayout(c *ui.Context, blocks []homeLayoutBlock, pinned []playlistFolder, shortcuts bool, loading bool) {
	v := a.homeLayoutState()
	prefs := v.saved
	if v.editing {
		prefs = v.draft
	}
	ordered := orderedHomeLayout(blocks, prefs.Order)
	shown := make([]homeLayoutBlock, 0, len(blocks))
	midnight, material := a.settings.AppTheme == "midnight", a.materialTheme()
	var edit *inlineHomeEdit
	hasGrid, hasHistory := true, true
	if v.editing {
		edit = &inlineHomeEdit{app: a, v: v, titles: make(map[string]string, len(ordered))}
		hasGrid = a.broadcastHomeActive() || len(a.gridItems()) > 0
		hasHistory = len(homeRecentSongs(a.played)) > 0
	}
	for _, b := range ordered {
		if edit != nil && b.id != "" {
			edit.order = append(edit.order, b.id)
			edit.titles[b.id] = b.title
			if midnight && b.id == homeSongsID {
				edit.titles[b.id] = l10n.T("Recently played")
			}
		}
		if !prefs.shows(b.id, b.legacyHidden) || b.id == homePinnedID && len(pinned) == 0 ||
			b.id == homeShortcutsID && !hasGrid || b.id == homeSongsID && !hasHistory {
			continue
		}
		shown = append(shown, b)
		if edit != nil && b.id != "" {
			edit.shown = append(edit.shown, b.id)
		}
	}
	hasPin, any := false, false
	section := func(b homeLayoutBlock, title bool, draw func()) {
		if edit == nil {
			draw()
		} else if b.id != "" {
			edit.section(c, b.id, title, draw)
		} else {
			// A temporary shelf without a stable ID is visible and passive,
			// but cannot be accidentally changed by a translated title.
			a.homeDraftPreview(c.Key("temporary-preview:"+sectionKey(b.shelf)), draw)
		}
	}
	for i := 0; i < len(shown); i++ {
		b := shown[i]
		switch b.id {
		case homePinnedID:
			hasPin = len(pinned) > 0
			section(b, false, func() { a.homeFolderShelf(c, pinned) })
		case homeShortcutsID, homeSongsID:
			if midnight {
				short, recent := b.id == homeShortcutsID, b.id == homeSongsID
				if i+1 < len(shown) && (shown[i+1].id == homeShortcutsID || shown[i+1].id == homeSongsID) {
					short, recent = true, true
					i++
				}
				a.midnightDeskSections(c.Key("desk:"+b.id), short, recent, b.id == homeSongsID, edit)
			} else if b.id == homeSongsID {
				if !loading || shortcuts || edit != nil {
					section(b, false, func() { a.homeRecentTracks(c) })
				}
			} else {
				section(b, !material && !a.carbonActive() && !a.chromeActive() && !a.y2kActive(), func() {
					if material {
						a.materialHomeStart(c)
					} else if a.carbonActive() {
						a.carbonHome(c)
					} else if a.chromeActive() {
						a.chromeHome(c)
					} else if a.y2kActive() {
						a.y2kDesktopHome(c)
					} else {
						a.shortcutGrid(c)
					}
				})
			}
		default:
			if b.shelf != nil {
				section(b, false, func() {
					a.homeShelfWithLayout(c.Key(sectionKey(b.shelf)), b.shelf, b.id)
				})
				any = true
			}
		}
	}
	if v.editing {
		if len(shown) == 0 {
			label := "No Home sections to show yet."
			if len(blocks) > 3 || len(pinned) != 0 || hasGrid || hasHistory {
				label = "All Home sections are hidden."
			}
			ui.Text(c, l10n.T(label)).TextColor(a.pal.muted).FontSize(13)
		}
		return
	}
	if len(a.homeSections) == 0 {
		if loading {
			showShortcuts := v.saved.shows(homeShortcutsID, a.settings.HideHomeShortcuts)
			if shortcuts || !showShortcuts {
				a.shelvesSkeleton(c, a.pageShimmer(c), 2)
			} else {
				a.homeSkeleton(c, a.pageShimmer(c))
			}
		} else if (!hasPin && !(a.broadcastHomeActive() && prefs.shows(homeShortcutsID, a.settings.HideHomeShortcuts))) || a.homeErr != "" {
			a.centered(c, a.homeErr, a.loadHome)
		}
	} else if !any && !hasPin && len(shown) == 0 {
		ui.Text(c, l10n.T("All Home sections are hidden.")).TextColor(a.pal.muted).FontSize(13)
	}
}
