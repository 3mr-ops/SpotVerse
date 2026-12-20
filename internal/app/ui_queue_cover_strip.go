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
	source string
	keys   [len(queueThumbnailTiers)]string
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
		}
	}
	for _, key := range l.keys {
		if bmp := bitmap(cache.art[key]); bmp != nil {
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
			b := ui.ButtonBase(c.Key("queue-cover-toggle")).Label(label).Bind(&s.toggle).MinHeight(26).AlignItems(ui.Center).Gap(6).
				Padding(4, 8).Radius(7).Background(white.Alpha(.065))
			if b.Hovered() || b.FocusVisible() {
				b.Background(white.Alpha(.16))
			}
			b.Children(func() {
				ui.Icon(c, icon).Size(13, 13).TextColor(white.Alpha(.75))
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
	ui.Scroll(c.Key("cover-strip")).Grow(1).MinHeight(0).Padding(3, 10, 12, 10).Children(func() {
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
		ui.Column(c).Gap(10).FillWidth().Children(func() {
			ui.Row(c.Key("cover-strip-cards")).FillWidth().Gap(6).AlignItems(ui.Stretch).
				Role(ui.RoleListBox).Label(l10n.T("Cover Strip")).Bind(&a.queueCovers.cards).FocusGroup(ui.Horizontal).Children(func() {
				for i, item := range items[:n] {
					name := item.name()
					ordinal := strconv.Itoa(item.number)
					b := ui.ButtonBase(c.Key(item.key)).Direction(c.Direction()).Column().Shrink(1).Grow(1).Basis(0).MinWidth(0).
						Label(fmt.Sprintf("%d. %s", item.number, name)).PositionInSet(i+1, n).Role(ui.RoleOption).AccessSelected(selected == i).
						Padding(5).Gap(5).Radius(9).AlignItems(ui.Start)
					edge := white.Alpha(.14)
					bg := white.Alpha(.06)
					if selected == i {
						bg, edge = accent.Alpha(.14), accent.Alpha(.82)
					} else if b.Hovered() || b.FocusVisible() {
						bg = white.Alpha(.11)
					}
					if c.Preferences().HighContrast {
						edge = white.Alpha(.65)
						if selected == i {
							edge = white
							bg = white.Alpha(.23)
						}
					}
					b.Background(bg).Border(1, edge).Children(func() {
						ui.Box(c.Key("card-art")).FillWidth().AspectRatio(1).MaxWidth(145).AlignSelf(ui.Center).Center().
							Background(ui.Hex("#252629")).Radius(5).Clip().AccessHidden(true).Children(func() {
							if bmp := a.queueCovers.lookups[i].bitmap(a.art, item.track.Album.PicURL); bmp != nil {
								ui.Image(c, bmp).Absolute().Top(0).Bottom(0).Left(0).Right(0).Fit(ui.Cover).PassThrough()
							} else {
								ui.Icon(c, iconNote).Size(22, 22).TextColor(white.Alpha(.46))
							}
							ui.Box(c.Key("position-marker")).Absolute().Start(3).Top(3).MinWidth(18).Height(17).Center().PaddingX(3).
								Radius(4).Background(ui.Hex("#17191c")).Children(func() {
								ui.Text(c, ordinal).FontSize(10).FontWeight(750).TextColor(white).FontFeatures("tnum")
							})
						})
						metadataText(c, name).FontSize(11).FontWeight(700).SingleLine().MinWidth(0).TextColor(white).AccessHidden(true)
					})
					if b.Clicked() {
						a.queueCovers.selected = item.key
						selected = i
					}
				}
				// On a short queue, keep the same card size instead of stretching
				// a single cover to the entire pane.
				for i := n; i < queueCoverLimit; i++ {
					ui.Box(c.Key(i)).Grow(1).Basis(0).MinWidth(0)
				}
			})
			item := items[selected]
			tr := item.track
			ui.Column(c.Key("cover-strip-details")).FillWidth().MinWidth(0).Padding(9, 11).Gap(4).Radius(8).
				Background(white.Alpha(.06)).Border(1, white.Alpha(.14)).Children(func() {
				if trackDuration := tr.Length(); trackDuration > 0 {
					ui.Text(c, clock(trackDuration)).TextColor(accent).FontSize(11).FontFeatures("tnum")
				}
				metadataText(c, item.name()).FontSize(16).FontWeight(750).MaxLines(2).TextColor(white)
				if names := tr.ArtistNames(); names != "" {
					metadataText(c, names).SingleLine().FontSize(12).TextColor(white.Alpha(.79))
				}
				if tr.Album.Name != "" {
					metadataText(c, tr.Album.Name).SingleLine().FontSize(11).TextColor(white.Alpha(.64))
				}
			})
		})
	})
}
