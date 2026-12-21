package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

type broadcastHomeGeometry struct {
	gap, height, heroW, picksW, libraryW float32
}

func broadcastGeometry(width float32, choices int) broadcastHomeGeometry {
	g := broadcastHomeGeometry{gap: min(18, max(10, width*.014)), height: min(328, max(238, width*.30)), heroW: width}
	switch {
	case width >= 940 && choices >= 2:
		g.libraryW = min(246, max(183, width*.19))
		g.heroW = min(width*.43, 659)
		g.picksW = width - g.heroW - g.libraryW - 2*g.gap
	case width >= 660 && choices >= 2:
		g.heroW = width * .52
		g.picksW = width - g.heroW - g.gap
	case width >= 720:
		g.libraryW = min(246, max(183, width*.24))
		g.heroW = width - g.libraryW - g.gap
	}
	return g
}

func (a *app) broadcastHome(c *ui.Context, items []spotify.HomeItem, hero int, rest []int, width float32, resuming bool) {
	g := broadcastGeometry(width, len(rest))
	p := a.pal
	// Use a single bounded pass over visible choices. Reserving an owned
	// list for the rail should not leave a hole in the quick picks panel.
	owned := -1
	if g.libraryW > 0 && len(rest) >= 3 {
		for _, i := range rest {
			id := items[i].ID()
			for j := 0; j < min(16, len(a.mine)); j++ {
				if id == a.mine[j].ID {
					owned = i
					break
				}
			}
			if owned >= 0 {
				break
			}
		}
	}
	var unplaced [shortcutsMax]int
	available := unplaced[:0]
	for _, i := range rest {
		if i != owned {
			available = append(available, i)
		}
	}
	picks := 0
	if g.picksW > 0 {
		picks = min(4, len(available))
	}

	ui.Column(c).FillWidth().MinWidth(0).Margin(2, 0, 18, 0).Gap(g.gap).Children(func() {
		carbonTitle(c.Key("heading"), l10n.T("Your shortcuts"), min(39, max(24, width*.043)), p.text).
			Role(ui.RoleHeading).Level(2)
		ui.Row(c.Key("broadcast-modules")).FillWidth().MinWidth(0).AlignItems(ui.Stretch).Gap(g.gap).Children(func() {
			a.broadcastFeature(c.Key("feature"), &items[hero], g.heroW, g.height, resuming)
			if picks > 0 {
				a.broadcastPicks(c.Key("quick-picks"), items, available[:picks], g)
			}
			if g.libraryW > 0 {
				a.broadcastLibrary(c.Key("library-rail"), items, owned, g)
			}
		})
		if g.libraryW == 0 {
			a.broadcastLibrary(c.Key("library-strip"), items, -1, g)
		}
		if spare := available[picks:]; len(spare) != 0 {
			a.broadcastShelf(c.Key("more"), items, spare, width)
		}
	})
}

func (a *app) broadcastPanel(c *ui.Context, e ui.Element, bed ui.Color, radius float32) ui.Element {
	line := a.pal.hairline
	if c.Preferences().HighContrast {
		line = a.pal.text
	}
	return e.Background(bed).Radius(radius).Border(1, line)
}

func (a *app) broadcastFeature(c *ui.Context, it *spotify.HomeItem, width, height float32, resume bool) {
	p := a.pal
	frame := ui.Column(c).Width(width).MinWidth(0).Shrink(1).Height(height).Clip()
	a.broadcastPanel(c, frame, p.sidebar, 15).Children(func() {
		// The panel stays readable without drawing text over a light cover.
		// It also avoids a floating caption with a fixed-width gutter.
		ui.Box(c.Key("featured-art")).FillWidth().Grow(1).MinHeight(65).Clip().Background(p.identity.raised).
			PassThrough().AccessHidden(true).Children(func() {
			if cover := itemCover(it); cover != "" || it.List != nil && it.List.Liked() {
				a.itemArt(c.Key("art"), it, 480, 0)
				ui.Box(c.Key("fade")).Absolute().Start(0).End(0).Top(0).Bottom(0).PassThrough().
					LinearGradient(ui.LinearGradient{Angle: 180, From: p.bg.Alpha(0), To: p.bg.Alpha(.36)})
			} else {
				// Lightweight graphic when the real collection has no
				// cover; not an empty rectangular slot.
				ui.Box(c.Key("fallback")).Fill().Center().Children(func() {
					identityIconAt(c.Key("mark"), iconRecordMode, 52).TextColor(p.accent).AccessHidden(true)
				})
			}
		})
		caption := l10n.T("Featured collection")
		if resume {
			caption = l10n.T("Jump back in")
		}
		name := itemName(it)
		ui.Column(c.Key("caption")).FillWidth().Padding(10, 14, 13, 14).Gap(5).Children(func() {
			ui.Row(c.Key("eyebrow")).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Box(c.Key("signal")).Size(6, 6).Radius(4).Background(p.accent).Shrink(0).AccessHidden(true)
				ui.Text(c.Key("caption"), caption).FontSize(11).FontWeight(650).TextColor(p.muted).SingleLine()
			})
			carbonTitle(c.Key("name"), name, min(31, max(20, width*.077)), p.text).
				Role(ui.RoleHeading).Level(3).SingleLine().Tooltip(name)
			ui.Row(c.Key("actions")).Wrap().AlignItems(ui.Center).Gap(6).Children(func() {
				if a.homeCollectionPlaying(it) {
					ui.Text(c.Key("playing"), l10n.T("Playing")).FontSize(12).Padding(6, 9).TextColor(p.accent)
				} else {
					b := a.carbonHomeTool(c.Key("play"), l10n.T("Play"), true).Background(p.accent).Border(1, p.accent)
					if b.Hovered() {
						b.Background(p.accent.Mix(p.text, .15))
					}
					b.Children(func() {
						identityIconAt(c.Key("play-symbol"), iconPlay, 13).TextColor(p.onAccent).Shrink(0).AccessHidden(true)
						ui.Text(c.Key("play-label"), l10n.T("Play")).FontSize(12).FontWeight(700).SingleLine().TextColor(p.onAccent).AccessHidden(true)
					})
					if b.Clicked() {
						a.playItem(it)
					}
				}
				open := l10n.T("Open")
				if it.List != nil {
					switch {
					case strings.HasPrefix(it.List.ID, "spotify:album:"):
						open = l10n.T("Open album")
					case it.List.Liked() || strings.HasPrefix(it.List.ID, "spotify:playlist:"):
						open = l10n.T("Open playlist")
					}
				}
				if a.carbonChoice(c.Key("open"), open, false, ui.Color{}) {
					a.openItem(it)
				}
			})
		})
	})
}

func (a *app) broadcastPicks(c *ui.Context, items []spotify.HomeItem, chosen []int, g broadcastHomeGeometry) {
	p := a.pal
	panel := ui.Column(c).Width(g.picksW).MinWidth(0).Shrink(1).Height(g.height).Padding(13).Gap(5)
	a.broadcastPanel(c, panel, p.sidebar, 15).Children(func() {
		ui.Text(c.Key("picks-title"), l10n.T("Quick picks")).Role(ui.RoleHeading).Level(3).
			FontWeight(700).FontSize(14).TextColor(p.text).MinWidth(0).SingleLine()
		const reserved = 51 // panel padding, title and Arabic line metrics
		rowH := min(100, max(40, (g.height-reserved-5*float32(len(chosen)))/float32(len(chosen))))
		for ix, i := range chosen {
			a.broadcastItem(c.Key(items[i].ID()), &items[i], rowH, ix+1)
		}
	})
}

func (a *app) broadcastLibrary(c *ui.Context, items []spotify.HomeItem, owned int, g broadcastHomeGeometry) {
	p := a.pal
	if g.libraryW == 0 {
		rail := ui.Row(c).FillWidth().Wrap().MinHeight(63).Padding(8, 12).AlignItems(ui.Center).Gap(8)
		a.broadcastPanel(c, rail, p.sidebar, 13).Children(func() {
			a.broadcastLibraryCount(c.Key("summary"), p.text, p.muted, 22)
			ui.Box(c).Grow(1)
			a.broadcastFolderButton(c.Key("folders"), false)
		})
		return
	}
	ui.Column(c).Width(g.libraryW).Height(g.height).MinWidth(0).Gap(g.gap).Children(func() {
		summary := ui.Column(c.Key("summary")).FillWidth().Grow(1).MinHeight(0).Padding(12).AlignItems(ui.Start).
			Justify(ui.SpaceBetween).Gap(5)
		a.carbonSheet(c, summary, p.identity.selected, 15).Children(func() {
			ink := p.identity.onSelected
			ui.Text(c.Key("library-title"), l10n.T("Your Library")).Role(ui.RoleHeading).Level(3).
				FontWeight(650).FontSize(13).TextColor(ink).SingleLine()
			ui.Column(c.Key("count")).FillWidth().Grow(1).MinHeight(0).AlignItems(ui.Start).Justify(ui.Center).Gap(1).Children(func() {
				a.broadcastPlaylistCount(c.Key("size"), ink, 50)
				ui.Text(c.Key("unit"), l10n.T("Playlists")).FontSize(12).TextColor(ink.Alpha(.86)).SingleLine()
			})
			a.broadcastFolderButton(c.Key("folders"), true)
		})
		if owned >= 0 {
			carbon := ui.Column(c.Key("library-feature")).FillWidth().Padding(8).Gap(4)
			a.broadcastPanel(c, carbon, p.sidebar, 13).Children(func() {
				ui.Text(c.Key("collection-caption"), l10n.T("From your library")).FontSize(11).
					TextColor(p.muted).SingleLine().Padding(1, 3)
				a.broadcastItem(c.Key("collection"), &items[owned], 54, 0)
			})
		}
	})
}

func (a *app) broadcastLibraryCount(c *ui.Context, fg, secondary ui.Color, digits float32) {
	ui.Column(c).MinWidth(0).Gap(2).Children(func() {
		ui.Text(c.Key("library-title"), l10n.T("Your Library")).Role(ui.RoleHeading).Level(3).
			FontWeight(650).FontSize(13).TextColor(fg).SingleLine()
		ui.Row(c.Key("count")).AlignItems(ui.Center).Gap(6).Children(func() {
			a.broadcastPlaylistCount(c.Key("size"), fg, digits)
			ui.Text(c.Key("unit"), l10n.T("Playlists")).FontSize(11).TextColor(secondary).SingleLine()
		})
	})
}

func (a *app) broadcastPlaylistCount(c *ui.Context, ink ui.Color, digits float32) {
	count := fmt.Sprint(len(a.mine))
	carbonDisplay(c, ui.Text(c, count).FontSize(digits).FontWeight(700).TextColor(ink).
		Direction(ui.LeftToRight).SingleLine().MinWidth(0), count, digits)
}
func (a *app) broadcastFolderButton(c *ui.Context, bright bool) {
	p := a.pal
	label := l10n.T("Playlist folders")
	ink, base, line := p.text, p.bg, p.hairline
	if bright {
		ink = p.identity.onSelected
		base, line = p.identity.selected.Mix(ink, .085), ink.Alpha(.32)
	}
	b := ui.ButtonBase(c).Row().AlignItems(ui.Center).Gap(4).MinHeight(32).Padding(2, 7).
		Radius(6).MinWidth(0).FocusRing(true).Background(base).Border(1, line).Label(label)
	if b.Hovered() {
		b.Background(base.Mix(ink, .12))
	}
	b.Children(func() {
		identityIconAt(c.Key("folder-symbol"), folderIcon, 13).Shrink(0).TextColor(ink).AccessHidden(true)
		metadataText(c.Key("library-action"), label).TextColor(ink).FontSize(11).SingleLine().MinWidth(0).AccessHidden(true)
	})
	if b.Clicked() {
		a.open(route{page: pagePlaylistFolders})
	}
}

func (a *app) broadcastShelf(c *ui.Context, items []spotify.HomeItem, remaining []int, width float32) {
	p := a.pal
	cols := min(4, max(1, int((width+11)/220)))
	rows := (len(remaining) + cols - 1) / cols
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		ui.Text(c.Key("more-title"), l10n.T("More for you")).Role(ui.RoleHeading).Level(3).
			FontSize(15).FontWeight(700).TextColor(p.text)
		for y := range rows {
			n := len(remaining)
			count := (n + rows - y - 1) / (rows - y)
			row := remaining[:count]
			ui.Grid(c.Key(y)).FillWidth().Columns(count).Gap(9).Children(func() {
				for _, i := range row {
					a.broadcastItem(c.Key(items[i].ID()), &items[i], 60, 0)
				}
			})
			remaining = remaining[count:]
		}
	})
}

func (a *app) broadcastItem(c *ui.Context, it *spotify.HomeItem, height float32, order int) {
	p := a.pal
	name := itemName(it)
	b := ui.ButtonBase(c).Row().AlignItems(ui.Center).FillWidth().Height(height).MinWidth(0).
		Padding(5, 7).Gap(7).Radius(8).FocusRing(true).Label(name).Tooltip(name).
		Background(p.identity.raised)
	if b.Hovered() || b.FocusVisible() {
		b.Background(p.identity.raised.Mix(p.accent, .10))
	}
	if c.Preferences().HighContrast {
		b.Border(1, p.text)
	}
	b.Children(func() {
		if order > 0 {
			n := fmt.Sprintf("%02d", order)
			carbonDisplay(c, ui.Text(c.Key("index"), n).Width(18).Shrink(0).FontSize(11).
				Direction(ui.LeftToRight).TextColor(p.muted).AccessHidden(true), n, 11)
		}
		art := min(48, height-12)
		ui.Box(c.Key("tile")).Size(art, art).Shrink(0).Radius(5).Clip().Background(p.sidebar).
			Center().AccessHidden(true).Children(func() {
			if cover := itemCover(it); cover != "" || it.List != nil && it.List.Liked() {
				a.itemArt(c.Key("cover"), it, 120, 5)
			} else {
				identityIconAt(c.Key("collection-mark"), iconNote, 16).TextColor(p.muted)
			}
		})
		metadataText(c.Key("title"), name).Grow(1).MinWidth(0).SingleLine().FontSize(13).
			FontWeight(650).TextColor(p.text).AccessHidden(true)
		_, next := navChevrons(c)
		identityIconAt(c.Key("next"), next, 11).Shrink(0).TextColor(p.muted).AccessHidden(true)
	})
	if b.Clicked() {
		a.openItem(it)
	}
}
