package app

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func (a *app) matrixActive() bool {
	return a.settings.AppTheme == dotMatrixTheme && a.pal.identity != nil && a.pal.identity.instrument
}

func (a *app) matrixRule(c *ui.Context) ui.Color {
	if c.Preferences().HighContrast {
		return a.pal.text
	}
	return a.pal.text.Alpha(.20)
}

func (a *app) matrixSidebarFrame(c *ui.Context, side ui.Element) {
	side.Background(a.pal.sidebar)
	if c.Direction() == ui.RightToLeft {
		side.BorderWidth(0, 0, 0, 1)
	} else {
		side.BorderWidth(0, 1, 0, 0)
	}
	side.BorderColor(a.matrixRule(c))
}

func (a *app) matrixNavRow(c *ui.Context, b ui.Element, selected bool) {
	rule := a.matrixRule(c)
	if selected && !c.Preferences().HighContrast {
		rule = a.pal.text.Alpha(.60)
	}
	b.Height(34).PaddingX(11).Gap(8).Radius(0).FocusRing(true).
		BorderWidth(0, 0, 1, 0).BorderColor(rule)
	if selected {
		b.Current(ui.CurrentPage)
	}
}

func (a *app) matrixNavNotch(c *ui.Context, ink ui.Color) {
	ui.Box(c).Absolute().Start(0).Top(7).Size(3, 19).Background(ink).PassThrough().AccessHidden(true)
}

// A route stamp identifies a real destination, never a clock or diagnostic.
// Skip it if the actual title buttons and navigation cannot both fit.
func (a *app) matrixPageEdge(c *ui.Context, edge ui.Element, height float32) {
	p := a.pal
	edge.Background(p.identity.raised).BorderWidth(0, 0, 1, 0).BorderColor(a.matrixRule(c))
	name := a.matrixRouteLabel()
	if name == "" {
		return
	}
	bar := c.TitleBar()
	leading, trailing := bar.Left, bar.Right
	if c.Direction() == ui.RightToLeft {
		leading, trailing = max(bar.Left, bar.Right), min(bar.Left, bar.Right)
	}
	start, end := max(float32(20), leading+8)+72, max(float32(30), trailing+12)
	w, _ := c.Size()
	if w-a.sidebarSize()-start-end < 150 {
		return
	}
	ui.Row(c.Key("matrix-route-stamp")).Absolute().Start(start).End(end).Top(0).Height(height).
		AlignItems(ui.Center).Gap(8).PassThrough().AccessHidden(true).Children(func() {
		a.matrixStamp(c.Key("route"), l10n.T(name), p.text)
	})
}

func (a *app) matrixRouteLabel() string {
	switch a.route.page {
	case pageHome:
		return "Made for you"
	case pageDaily:
		return "Daily picks"
	case pageCharts:
		return "Charts"
	case pagePlaylist:
		switch {
		case strings.HasPrefix(a.route.playlist, "spotify:album:"):
			return "Album"
		case strings.HasPrefix(a.route.playlist, "spotify:show:"):
			return "Podcasts"
		default:
			return "Playlist"
		}
	case pageSearch:
		return "Search results"
	case pageArtist:
		return "Artist"
	case pageRecent:
		return "Recently played"
	case pageBrowse, pageCategory:
		return "Browse"
	case pageSettings:
		return "Settings"
	case pageListen:
		return "Song ID"
	case pageStats:
		return "Listening stats"
	case pageFriends:
		return "Friends"
	case pagePlaylistFolders:
		return "Playlist folders"
	}
	return ""
}

func (a *app) matrixPlaylistHeader(c *ui.Context, pl *spotify.Playlist, orig []int, details func(*ui.Context)) {
	p := a.pal
	width, _ := c.Size()
	inner := width - a.sidebarSize() - 2*pagePad
	size := min(float32(180), max(float32(98), inner*.28))
	pad := float32(16)
	if inner < 430 {
		size, pad = min(float32(128), size), 11
	}
	rule := a.matrixRule(c)
	ui.Column(c.Key("matrix-catalog")).FillWidth().MinWidth(0).Margin(0, 0, 19, 0).
		Background(p.bg.Mix(p.sidebar, .54)).Border(1, rule).Children(func() {
		plate := ui.Row(c.Key("catalog-cover-and-title")).FillWidth().MinWidth(0).
			Gap(18).Padding(pad).AlignItems(ui.Center)
		if inner < 275 {
			plate.Column().Gap(9).AlignItems(ui.Start)
		}
		plate.Children(func() {
			a.playlistHeaderArt(c.Key("catalog-cover"), pl, size, 2)
			ui.Column(c.Key("catalog-title")).Grow(1).MinWidth(0).Gap(6).Children(func() {
				details(c)
			})
		})
		ui.Divider(c.Key("catalog-joint")).Background(rule)
		ui.Column(c.Key("catalog-actions")).FillWidth().MinWidth(0).Padding(0, pad, pad, pad).Children(func() {
			a.playlistActions(c, pl, orig)
		})
	})
}

func (a *app) matrixSettingsStack(c *ui.Context) bool {
	w, _ := c.Size()
	return a.matrixActive() && w-a.sidebarSize()-2*pagePad < 560
}

func (a *app) matrixSettingsIndex(c *ui.Context, navigation ui.Element) {
	navigation.AlignSelf(ui.Start).Padding(6).Gap(4).Background(a.pal.sidebar).
		Border(1, a.matrixRule(c))
}

func (a *app) matrixSettingsGroup(c *ui.Context, sheet ui.Element) {
	sheet.Background(a.pal.bg.Mix(a.pal.sidebar, .54)).
		BorderWidth(1, 0, 1, 0).BorderColor(a.matrixRule(c))
}
