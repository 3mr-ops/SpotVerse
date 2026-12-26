package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const queueFindPageSize = 5

type queueFindEntry struct {
	row int
	key queueCoverKey
}
type queueFindSnapshot struct {
	first                 *spotify.Track
	firstOrder            *int
	count, orderCount, at int
	inPlace               uint64
}

func queueFindInput(q []spotify.Track, order []int, at int, version uint64) queueFindSnapshot {
	out := queueFindSnapshot{count: len(q), orderCount: len(order), at: at, inPlace: version}
	if len(q) > 0 {
		out.first = &q[0]
	}
	if len(order) > 0 {
		out.firstOrder = &order[0]
	}
	return out
}

type queueFinder struct {
	open               bool
	query              string
	page               int
	toggle, panel      ui.Handle
	cached             queueFindSnapshot
	lastQuery          string
	rows               []queueFindEntry
	located            queueFindEntry
	highlight, pending bool
}

func (f *queueFinder) close() {
	f.open = false
	f.query = ""
	f.lastQuery = ""
	f.cached = queueFindSnapshot{}
	f.rows = nil
	f.page = 0
}
func (f *queueFinder) clear() {
	f.close()
	f.highlight = false
	f.pending = false
}
func (f *queueFinder) matches(q []spotify.Track, order []int, at int, version uint64) []queueFindEntry {
	term := strings.TrimSpace(f.query)
	if term == "" || at < 0 || at >= len(order) {
		return nil
	}
	source := queueFindInput(q, order, at, version)
	if f.cached == source && f.lastQuery == term {
		return f.rows
	}
	if f.lastQuery != term {
		f.page = 0
	}
	f.cached, f.lastQuery = source, term
	f.rows = f.rows[:0]
	terms := foldedTrackQuery(term)
	// Search only what can be shown, in actual playback order. History can
	// be most of a long queue; it needs neither matching nor a result index.
	for pos := at + 1; pos < len(order); pos++ {
		i := order[pos]
		if i < 0 || i >= len(q) {
			continue
		}
		tr := &q[i]
		if trackMatchesWords(tr, terms) {
			f.rows = append(f.rows, queueFindEntry{pos, queueCoverKey{i, tr.ID, tr.UID}})
		}
	}
	return f.rows
}
func (e queueFindEntry) stillAt(q []spotify.Track, order []int, at int) bool {
	if e.row <= at || e.row < 0 || e.row >= len(order) {
		return false
	}
	i := order[e.row]
	return i == e.key.index && i >= 0 && i < len(q) && q[i].ID == e.key.id && q[i].UID == e.key.uid
}

func (a *app) queueFinderHasFocus(c *ui.Context) bool {
	f := &a.queueFinder
	return a.nowPlaying && a.npPane == paneQueue && !a.queueCovers.open && (c.Focused(f.toggle) || f.open && c.FocusWithin(f.panel))
}
func (a *app) queueFindButton(c *ui.Context, q []spotify.Track, order []int, at int) {
	f := &a.queueFinder
	label := l10n.T("Find in queue")
	button := ui.ButtonBase(c.Key("queue-find-toggle")).Bind(&f.toggle).Label(label).Tooltip(label).Expanded(f.open).
		MinHeight(26).Size(28, 26).Radius(7).Center().FocusRing(true).Background(white.Alpha(.065))
	if button.Hovered() || button.FocusVisible() || f.open {
		button.Background(white.Alpha(.16))
	}
	button.Children(func() { identityIcon(c, iconSearch).Size(13, 13).TextColor(white) })
	if button.Clicked() {
		if f.open {
			f.close()
		} else {
			f.clear()
			f.open = true
		}
	}
	ui.PopoverBase(c.Key("queue-find-popover"), button, &f.open, func(panel ui.Element) {
		w, h := c.Size()
		panel.Bind(&f.panel).Label(label).AttachTo(button, ui.AnchorBottomStart, ui.AnchorTopStart).
			Width(min(274, max(140, w-18))).Padding(6).Gap(4).Radius(9).
			Background(ui.Hex("#222326")).Border(1, white.Alpha(.30)).TextColor(white)
		// Escape closes the finder and returns its keyboard focus.
		if panel.OverlayShortcut(0, ui.KeyEscape) {
			f.close()
			button.Focus(ui.FocusOptions{PreventScroll: true})
			return
		}
		input := l10n.T("Search upcoming tracks")
		field := ui.TextInput(c.Key("queue-find-input"), &f.query).Label(input).Placeholder(input).Height(30).FillWidth().Background(ui.Hex("#191a1d")).Border(1, white.Alpha(.26)).TextColor(white).AutoFocus()
		matches := f.matches(q, order, at, a.pl.QueueOrderVersion())
		pages := max(1, (len(matches)+queueFindPageSize-1)/queueFindPageSize)
		f.page = min(f.page, pages-1)
		lo, hi := f.page*queueFindPageSize, min((f.page+1)*queueFindPageSize, len(matches))
		locate := func(e queueFindEntry) {
			if e.stillAt(q, order, at) {
				f.located, f.highlight, f.pending = e, true, true
			}
			f.close()
			button.Focus(ui.FocusOptions{PreventScroll: true})
		}
		if field.Submitted() && lo < hi {
			locate(matches[lo])
			return
		}
		if lo < hi {
			ui.Scroll(c.Key("queue-find-results")).FillWidth().Height(min(float32(hi-lo)*34, max(46, h-145))).FocusGroup(ui.Vertical).Children(func() {
				for _, hit := range matches[lo:hi] {
					tr := &q[hit.key.index]
					name := tr.Name
					if name == "" {
						name = l10n.T("Track title unavailable")
					}
					position := hit.row - at
					entryLabel := fmt.Sprintf("%d. %s", position, name)
					b := ui.ButtonBase(c.Key(hit.key)).FillWidth().Height(34).PaddingX(5).Gap(7).Radius(5).AlignItems(ui.Center).Label(entryLabel).FocusRing(true)
					if b.Hovered() || b.FocusVisible() {
						b.Background(white.Alpha(.13))
					}
					b.Children(func() {
						ui.Text(c, fmt.Sprint(position)).FontSize(11).FontFeatures("tnum").TextColor(white.Alpha(.63)).Shrink(0).AccessHidden(true)
						ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
							metadataText(c, name).FontSize(12).SingleLine().MinWidth(0).TextColor(white).AccessHidden(true)
							if detail := tr.ArtistNames(); detail != "" {
								metadataText(c, detail).FontSize(10).SingleLine().MinWidth(0).TextColor(white.Alpha(.69)).AccessHidden(true)
							}
						})
					})
					if b.Clicked() {
						locate(hit)
					}
				}
			})
			if pages > 1 {
				ui.Row(c.Key("queue-find-pages")).FillWidth().AlignItems(ui.Center).Gap(4).Children(func() {
					if motionButton(c.Key("prev"), l10n.T("Previous")).Disabled(f.page == 0).Height(25).Clicked() {
						f.page--
					}
					ui.Text(c, fmt.Sprintf("%d / %d", f.page+1, pages)).Grow(1).MinWidth(0).TextAlign(ui.Center).FontSize(11).TextColor(white)
					if motionButton(c.Key("next"), l10n.T("Next")).Disabled(f.page >= pages-1).Height(25).Clicked() {
						f.page++
					}
				})
			}
		} else if strings.TrimSpace(f.query) != "" {
			ui.Text(c, l10n.T("No upcoming tracks match")).Padding(5, 4).FontSize(12).TextColor(white.Alpha(.76))
		}
	})
	if !f.open && (f.query != "" || f.rows != nil) {
		f.close()
	}
}
