package app

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const coverWallFacet = "cover-wall"
const coverWallLimit = 10

// Cover Wall is a bounded projection of existing Home albums and playlists.
// It keeps the same deduplication order and uses the ordinary Home image path.
func (a *app) coverWallItems() []spotify.HomeItem {
	out := make([]spotify.HomeItem, 0, coverWallLimit)
	seen := make(map[string]bool, coverWallLimit)
	add := func(it spotify.HomeItem) {
		id := it.ID()
		if it.List == nil || seen[id] || len(out) >= coverWallLimit ||
			(!strings.HasPrefix(id, "spotify:album:") && !strings.HasPrefix(id, "spotify:playlist:") && !it.List.Liked()) ||
			(it.List.Cover() == "" && !it.List.Liked()) {
			return
		}
		seen[id] = true
		out = append(out, it)
	}
	if !a.settings.HideHomeShortcuts {
		for _, it := range a.gridItems() {
			add(it)
		}
	}
	for i := range a.homeSections {
		s := &a.homeSections[i]
		if slices.Contains(a.settings.HiddenHomeShelves, sectionKey(s)) {
			continue
		}
		for _, it := range s.Items {
			add(it)
			if len(out) == coverWallLimit {
				return out
			}
		}
	}
	return out
}

func (a *app) coverWall(c *ui.Context) {
	items := a.coverWallItems()
	a.heading(c, l10n.T("Cover Wall"), l10n.T("Albums and playlists from Home"))
	if len(items) == 0 {
		ui.Text(c, l10n.T("No covers on Home yet")).FontSize(14).TextColor(a.pal.muted)
		return
	}
	w, _ := c.Size()
	w -= a.sidebarSize()
	inner := max(0, w-2*pagePad)
	a.coverWallFeature(c.Key("cover-wall-opening"), &items[0], inner)
	a.coverWallBrowse(c.Key("cover-wall-browse"), items[1:], inner)
}

func coverWallByline(list *spotify.Playlist) string {
	if list == nil {
		return ""
	}
	if len(list.Artists) > 0 {
		names := make([]string, 0, len(list.Artists))
		for _, artist := range list.Artists {
			if artist.Name != "" {
				names = append(names, artist.Name)
			}
		}
		if len(names) > 0 {
			return strings.Join(names, ", ")
		}
	}
	if list.Creator.Nickname != "" {
		return list.Creator.Nickname
	}
	return list.Owner
}

func coverWallKind(list *spotify.Playlist) string {
	if strings.HasPrefix(list.ID, "spotify:album:") {
		return l10n.T("Album")
	}
	return l10n.T("Playlist")
}

// Use an ordinary cover at a bounded size. An already decoded rendition
// from Home can fill this first, but don't request an original or a backdrop.
func (a *app) coverWallArtwork(c *ui.Context, it *spotify.HomeItem, dips float32, cap int) *artwork {
	if a.art == nil || it.List.Liked() {
		return nil
	}
	source := it.List.Cover()
	if source == "" {
		return nil
	}
	want := min(cap, artPixels(dips, c.PixelScale()))
	for _, size := range [...]int{want, 240, 256, 320, 192, 128} {
		if size > cap {
			continue
		}
		art := a.art.art[regularCoverRequest(source, size)]
		if bitmap(art) != nil {
			return art
		}
	}
	return a.art.getCover(source, want, false)
}

func coverWallArtworkBox(c *ui.Context, it *spotify.HomeItem, art *artwork, radius float32, box ui.Element) {
	box.Radius(radius).Clip().Center().AccessHidden(true).Children(func() {
		if it.List.Liked() {
			likedArt(c, radius, 38)
			return
		}
		if img := bitmap(art); img != nil {
			ui.Image(c, img).Absolute().Top(0).Left(0).Right(0).Bottom(0).Fit(ui.Contain).PassThrough()
		} else {
			identityIconAt(c, iconCoverMode, 32).TextColor(white.Alpha(.48))
		}
	})
}

func (a *app) coverWallFeature(c *ui.Context, it *spotify.HomeItem, inner float32) {
	p := a.pal
	compact, small := inner < 340, inner < 496
	side := min(210, max(82, inner*.40))
	if small {
		side = min(side, 148)
	}
	if compact {
		side = min(156, max(72, inner-28))
	}
	art := a.coverWallArtwork(c, it, side, 480)
	color := p.accent
	if art != nil && bitmap(art) != nil && art.tint != (ui.Color{}) {
		color = art.tint
	}
	rule, fill := p.hairline, p.bg.Mix(color, .11)
	if c.Preferences().HighContrast {
		rule, fill = p.text, p.bg
	}
	name, by := itemName(it), coverWallByline(it.List)
	b := ui.ButtonBase(c.Key(it.ID())).FillWidth().AlignItems(ui.Stretch).Column().MinWidth(0).
		Label(name).Description(by).FocusRing(true).Radius(19).Padding(13).Background(fill).Border(1, rule)
	focus := b.Hovered() || b.FocusVisible()
	if focus {
		b.Border(1, p.text.Alpha(.50))
	}
	clicked, handled := b.Clicked(), false
	b.Children(func() {
		deck := ui.Row(c.Key("spread")).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(21)
		if small {
			deck.Gap(13)
		}
		if compact {
			deck.Column().AlignItems(ui.Stretch).Gap(11)
		}
		deck.Children(func() {
			box := ui.Box(c.Key("spotlight-sleeve")).Size(side, side).AlignSelf(ui.Center).Shrink(0).
				Background(ui.Hex("#232529")).PassThrough()
			coverWallArtworkBox(c, it, art, 10, box)
			if bitmap(art) != nil || it.List.Liked() {
				handled = a.collectionOpenFromArtwork(c, it.List, box, 10, clicked, art, true, false, 38)
			}
			notes := ui.Column(c.Key("spotlight-notes")).Grow(1).MinWidth(0).Gap(6).AlignItems(ui.Start).Padding(3, 4, 3, 4)
			if small {
				notes.Gap(4)
			}
			notes.Children(func() {
				ui.Row(c.Key("spotlight-kicker")).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Width(17).Height(1).Background(p.text.Alpha(.43))
					ui.Text(c, l10n.T("Featured cover")).FontSize(11).FontWeight(700).TextColor(p.text.Alpha(.75)).SingleLine().MinWidth(0)
				})
				ts := float32(34)
				if small {
					ts = 25
				}
				metadataText(c.Key("spotlight-title"), name).FontSize(ts).FontWeight(700).LetterSpacing(-.5).MaxLines(2).
					TextColor(p.text).AccessHidden(true)
				if by != "" {
					metadataText(c.Key("spotlight-credit"), by).FontSize(15).SingleLine().TextColor(p.text.Alpha(.77)).AccessHidden(true)
				}
				ui.Text(c, coverWallKind(it.List)).FontSize(12).TextColor(p.muted).SingleLine().AccessHidden(true)
				label := "Open playlist"
				if strings.HasPrefix(it.ID(), "spotify:album:") {
					label = "Open album"
				}
				ink := p.text.Alpha(.76)
				if focus {
					ink = p.text
				}
				_, arrow := navChevrons(c)
				ui.Row(c.Key("spotlight-link")).Height(29).AlignItems(ui.Center).Gap(7).Margin(4, 0, 0, 0).PassThrough().
					Children(func() {
						ui.Text(c, l10n.T(label)).FontSize(12).FontWeight(720).TextColor(ink).AccessHidden(true)
						identityIconAt(c, arrow, 14).TextColor(ink).AccessHidden(true)
					})
			})
		})
	})
	if clicked && !handled {
		a.openItem(it)
	}
}

func coverWallPageSize(width float32) int {
	return min(4, max(1, int((width+12)/151)))
}

func (a *app) coverWallBrowse(c *ui.Context, items []spotify.HomeItem, inner float32) {
	if len(items) == 0 {
		return
	}
	p := a.pal
	slots := coverWallPageSize(inner)
	pageCount := (len(items) + slots - 1) / slots
	a.coverWallPage = min(max(0, a.coverWallPage), pageCount-1)
	begin := slots * a.coverWallPage
	shown := items[begin:min(len(items), begin+slots)]
	limit := float32(136)
	if inner < 496 {
		limit = 108
	}
	aSize := max(0, min(limit, (inner-float32(slots-1)*12)/float32(slots)))
	ui.Column(c).FillWidth().MinWidth(0).Margin(18, 0, 0, 0).Gap(9).Children(func() {
		ui.Row(c.Key("browse-covers-header")).FillWidth().Height(30).AlignItems(ui.Center).Gap(9).Children(func() {
			ui.Text(c, l10n.T("Explore covers")).Grow(1).MinWidth(0).FontSize(18).FontWeight(700).TextColor(p.text).SingleLine()
			if pageCount <= 1 {
				return
			}
			prev, next := navChevrons(c)
			bl := l10n.T("Previous covers")
			fl := l10n.T("Next covers")
			if iconButton(c.Key("wall-prev"), prev, 16, p.text, bl).FocusRing(true).Disabled(a.coverWallPage <= 0).Clicked() {
				a.coverWallPage--
			}
			ui.Text(c, fmt.Sprintf("%d / %d", a.coverWallPage+1, pageCount)).Direction(ui.LeftToRight).FontSize(11).TextColor(p.muted).SingleLine()
			if iconButton(c.Key("wall-next"), next, 16, p.text, fl).FocusRing(true).Disabled(a.coverWallPage >= pageCount-1).Clicked() {
				a.coverWallPage++
			}
		})
		// One bounded, book-spine row. Pagination never instantiates offscreen art.
		ui.Row(c.Key("wall-spines")).FillWidth().Gap(12).AlignItems(ui.Start).FocusGroup(ui.Horizontal).Children(func() {
			for _, it := range shown {
				a.coverWallSpine(c.Key(it.ID()), &it, aSize)
			}
		})
	})
}

func (a *app) coverWallSpine(c *ui.Context, it *spotify.HomeItem, w float32) {
	p := a.pal
	title, by := itemName(it), coverWallByline(it.List)
	b := ui.ButtonBase(c).Column().Width(w).MinWidth(0).Shrink(1).Gap(6).AlignItems(ui.Stretch).Radius(9).
		Label(title).Description(by).FocusRing(true).Tooltip(title)
	focused := b.FocusVisible() || b.Hovered()
	ink, edge := p.muted, p.hairline
	if focused {
		ink, edge = p.text, p.text.Alpha(.58)
	}
	if c.Preferences().HighContrast {
		ink, edge = p.text, p.text
	}
	clicked, handled := b.Clicked(), false
	b.Children(func() {
		art := a.coverWallArtwork(c, it, w, 256)
		shell := ui.Box(c.Key("wall-spine-image")).FillWidth().AspectRatio(1).Border(1, edge).Background(ui.Hex("#232529")).PassThrough()
		coverWallArtworkBox(c, it, art, 8, shell)
		if bitmap(art) != nil || it.List.Liked() {
			handled = a.collectionOpenFromArtwork(c, it.List, shell, 8, clicked, art, true, false, 38)
		}
		metadataText(c.Key("wall-spine-name"), title).FontSize(13).FontWeight(680).SingleLine().MinWidth(0).TextColor(p.text).AccessHidden(true)
		sub := by
		if sub == "" {
			sub = coverWallKind(it.List)
		}
		metadataText(c.Key("wall-spine-credit"), sub).FontSize(11).SingleLine().MinWidth(0).TextColor(ink).AccessHidden(true)
	})
	if clicked && !handled {
		a.openItem(it)
	}
}
