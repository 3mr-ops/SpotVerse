package app

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const queueCoverLimit = 4

type queueCoverKey struct {
	index   int
	id, uid string
}
type queueCoverItem struct {
	key    queueCoverKey
	track  *spotify.Track
	number int
}
type queueCoverState struct {
	open          bool
	toggle, cards ui.Handle
	selected      queueCoverKey
	lookups       [queueCoverLimit]queueCoverLookup
}

func queueCoverItems(queue []spotify.Track, order []int, at int) ([queueCoverLimit]queueCoverItem, int) {
	var out [queueCoverLimit]queueCoverItem
	if at < 0 || at >= len(order) {
		return out, 0
	}
	count := 0
	for row := at + 1; row < len(order) && row <= at+queueCoverLimit; row++ {
		index := order[row]
		if index < 0 || index >= len(queue) {
			continue
		}
		tr := &queue[index]
		out[count] = queueCoverItem{queueCoverKey{index, tr.ID, tr.UID}, tr, row - at}
		count++
	}
	return out, count
}

var queueThumbnailTiers = [...]int{192, 256, 320, 400, 480, 600, 640, 128, 96, 64, 48}

type queueCoverLookup struct {
	source    string
	keys      [len(queueThumbnailTiers)]string
	backdrops [len(queueThumbnailTiers)]string
}

// Look at a bounded subset of the existing thumbnail tiers. Never scan
// the cache, ask the downloader, read disk, hold art, or make a new bitmap.
// Only compile lookup strings when these four source URLs actually change.
func (l *queueCoverLookup) bitmap(cache *artCache, source string) *ui.Bitmap {
	if cache == nil || source == "" {
		return nil
	}
	if source != l.source {
		l.source = source
		for i, tier := range queueThumbnailTiers {
			l.keys[i] = regularCoverRequest(source, tier)
			l.backdrops[i] = l.keys[i] + "#backdrop"
		}
	}
	for i, key := range l.keys {
		if bmp := bitmap(cache.cached(key)); bmp != nil {
			return bmp
		}
		if bmp := bitmap(cache.cached(l.backdrops[i])); bmp != nil {
			return bmp
		}
	}
	return nil
}

func (item queueCoverItem) name() string {
	if item.track.Name == "" {
		return l10n.T("Track title unavailable")
	}
	return item.track.Name
}

// Space activates a focused inspection control instead of the window's
// otherwise-global playback shortcut. Leaving the pane restores it.
func (a *app) queueCoverHasFocus(c *ui.Context) bool {
	s := &a.queueCovers
	return a.nowPlaying && a.npPane == paneQueue && (c.Focused(s.toggle) || s.open && c.FocusWithin(s.cards))
}

func (a *app) queueCoverToggle(c *ui.Context, queue []spotify.Track, order []int, at int) {
	s := &a.queueCovers
	if !s.open && (at < 0 || at+1 >= len(order)) {
		if tr := a.pl.Current(); tr != nil && !tr.Episode {
			ui.Row(c.Key("queue-cover-toolbar")).FillWidth().Justify(ui.End).Padding(2, 10, 5, 10).Children(func() {
				a.smartShuffleButton(c.Key("queue-smart-shuffle"), white.Alpha(.86), a.pal.accent, 26, true)
			})
		}
		return
	}
	label := l10n.T("Cover Strip")
	icon := iconCoverMode
	if s.open {
		label = l10n.T("Show queue list")
		icon = iconQueue
	}
	ui.Row(c.Key("queue-cover-toolbar")).FillWidth().AlignItems(ui.Center).Justify(ui.End).Gap(5).Padding(2, 10, 5, 10).
		Children(func() {
			if s.open {
				ui.Text(c, l10n.T("Up next")).Grow(1).MinWidth(0).SingleLine().FontSize(11).FontWeight(700).TextColor(white.Alpha(.75))
			} else {
				a.queueFindButton(c, queue, order, at)
			}
			a.smartShuffleButton(c.Key("queue-smart-shuffle"), white.Alpha(.86), a.pal.accent, 26, true)
			b := ui.ButtonBase(c.Key("queue-cover-toggle")).Label(label).Bind(&s.toggle).MinHeight(26).AlignItems(ui.Center).Gap(6).
				Padding(4, 8).Radius(7).Background(white.Alpha(.065))
			if b.Hovered() || b.FocusVisible() {
				b.Background(white.Alpha(.16))
			}
			b.Children(func() {
				identityIconAt(c, icon, 13).TextColor(white.Alpha(.75))
				ui.Text(c, label).FontSize(11).FontWeight(700).TextColor(white)
			})
			if b.Clicked() {
				s.open = !s.open
				if s.open {
					a.queueFinder.clear()
				}
				s.selected = queueCoverKey{}
				// The list keeps its own scroll anchor and queue editor state.
				if !s.open {
					s.lookups = [queueCoverLimit]queueCoverLookup{}
				}
			}
		})
}

func (a *app) drawQueueCoverStrip(c *ui.Context, queue []spotify.Track, order []int, at int) {
	items, n := queueCoverItems(queue, order, at)
	ui.Scroll(c.Key("cover-strip")).Bind(&a.queueCovers.cards).Grow(1).MinHeight(0).Padding(3, 10, 12, 10).Children(func() {
		if n == 0 {
			ui.Text(c, l10n.T("No tracks up next")).TextColor(white.Alpha(.7)).FontSize(13).Padding(12, 2)
			return
		}
		selected := 0
		for i := range n {
			if items[i].key == a.queueCovers.selected {
				selected = i
				break
			}
		}
		accent := a.pal.accent.Mix(white, .42)
		high := c.Preferences().HighContrast
		ui.Column(c).Gap(9).FillWidth().Children(func() {
			ui.Column(c.Key("cover-strip-cards")).FillWidth().Gap(4).Role(ui.RoleListBox).Label(l10n.T("Cover Strip")).
				FocusGroup(ui.Vertical).Children(func() {
				for i, item := range items[:n] {
					name := item.name()
					artist := item.track.ArtistNames()
					label := fmt.Sprintf("%d. %s", item.number, name)
					b := ui.ButtonBase(c.Key(item.key)).Direction(c.Direction()).FillWidth().MinHeight(64).
						PositionInSet(i+1, n).Role(ui.RoleOption).AccessSelected(selected == i).Label(label).Description(artist).
						Padding(6, 9, 6, 9).Gap(10).Radius(7).AlignItems(ui.Center).FocusRing(true)
					if selected == i {
						bg := accent.Alpha(.12)
						if high {
							bg = white.Alpha(.24)
						}
						b.Background(bg)
					} else if b.Hovered() || b.FocusVisible() {
						b.Background(white.Alpha(.075))
					}
					b.Children(func() {
						ui.Text(c, strconv.Itoa(item.number)).Width(18).Shrink(0).FontSize(11).FontWeight(650).
							FontFeatures("tnum").TextColor(white.Alpha(.68)).AccessHidden(true)
						ui.Box(c.Key("row-art")).Size(50, 50).Shrink(0).Radius(5).Clip().Center().AccessHidden(true).
							Background(ui.Hex("#252629")).Children(func() {
							if art := a.queueCovers.lookups[i].bitmap(a.art, item.track.Album.PicURL); art != nil {
								ui.Image(c, art).Absolute().Top(0).Left(0).Right(0).Bottom(0).Fit(ui.Contain).PassThrough()
							} else {
								identityIconAt(c, iconNote, 17).TextColor(white.Alpha(.45))
							}
						})
						ui.Column(c.Key("track-credit")).Grow(1).MinWidth(0).Gap(4).Children(func() {
							metadataText(c.Key("track-name"), name).FontSize(14).FontWeight(680).SingleLine().MinWidth(0).
								TextColor(white).AccessHidden(true)
							if artist != "" {
								metadataText(c.Key("track-credit"), artist).FontSize(12).SingleLine().MinWidth(0).
									TextColor(white.Alpha(.72)).AccessHidden(true)
							}
						})
					})
					if b.Clicked() {
						a.queueCovers.selected = item.key
						selected = i
					}
				}
			})
			item := items[selected]
			label := l10n.T("Show track in queue")
			ui.Row(c.Key("cover-strip-actions")).FillWidth().Justify(ui.End).Children(func() {
				b := ui.ButtonBase(c.Key(item.key)).Label(label).FocusRing(true).Padding(5, 8).Gap(6).
					AlignItems(ui.Center).Radius(7)
				if b.Hovered() || b.FocusVisible() {
					b.Background(white.Alpha(.09))
				}
				b.Children(func() {
					identityIconAt(c, iconQueue, 14).TextColor(accent)
					ui.Text(c, label).FontSize(12).FontWeight(700).TextColor(white)
				})
				if b.Clicked() {
					a.revealQueueCoverRow(queue, order, at, item)
				}
			})
		})
	})
}

// Expand the real queue at this exact occurrence. No row is played or
// moved, and serial queue indexes are not mistaken for title or track IDs.
func (a *app) revealQueueCoverRow(queue []spotify.Track, order []int, at int, item queueCoverItem) {
	row := at + item.number
	if at < 0 || row <= at || row >= len(order) {
		return
	}
	index := order[row]
	if index < 0 || index >= len(queue) {
		return
	}
	tr := queue[index]
	if item.key != (queueCoverKey{index, tr.ID, tr.UID}) {
		return
	}
	a.queueCovers.open = false
	a.queueCovers.selected = queueCoverKey{}
	a.queueCovers.lookups = [queueCoverLimit]queueCoverLookup{}
	// The default active-row auto-scroll must not overwrite this request.
	a.queueAt = at
	a.queueList.ScrollTo(row, ui.Center)
	a.redraw()
}
