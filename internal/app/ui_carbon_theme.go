package app

import (
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/spotify"
)

const carbonThemeID = "carbon"
const carbonAccentHex = "#FF5064"

var carbonTheme = appColorTheme{
	id: carbonThemeID, name: "Nothing", dark: true,
	bg: "#090909", sidebar: "#171717", text: "#F5F2ED", accent: carbonAccentHex, onAccent: "#101010",
}

var carbonIdentity = surfaceIdentity{
	raised: ui.Hex("#272727"), selected: ui.Hex("#EFEDE8"), onSelected: ui.Hex("#161616"),
	variant: ui.Hex("#C7C7C7"), outline: ui.Hex("#454545"), nowPlaying: ui.Hex("#0B0B0B"),
	controlRadius: 16, panelRadius: 20, navRadius: 19, cardRadius: 16, chipRadius: 12, artRadius: 12, spacing: 5,
	enter: ui.Animation{Duration: 170 * time.Millisecond, Ease: ui.CubicBezier(.2, 0, .2, 1)},
}

func (a *app) carbonActive() bool {
	return a.settings.AppTheme == carbonThemeID && a.pal.identity != nil
}

func (a *app) carbonSheet(c *ui.Context, e ui.Element, bed ui.Color, radius float32) ui.Element {
	p := a.pal
	e.Radius(radius).Background(bed)
	if c.Preferences().HighContrast {
		e.Border(1, p.text)
	}
	return e
}

func (a *app) carbonHeading(c *ui.Context, title string, size float32) {
	ui.Row(c).MinHeight(26).AlignItems(ui.Center).Children(func() {
		text := metadataText(c, title).FontSize(size).FontWeight(760).MinWidth(0).TextColor(a.pal.text).MaxLines(2).
			Role(ui.RoleHeading).Level(2)
		carbonDisplay(c, text, title, size+3)
	})
}

func (a *app) carbonSidebar(c *ui.Context, e ui.Element) {
	p := a.pal
	e.Background(p.sidebar)
	if c.Direction() == ui.RightToLeft {
		e.BorderWidth(0, 0, 0, 1)
	} else {
		e.BorderWidth(0, 1, 0, 0)
	}
	line := p.hairline
	if c.Preferences().HighContrast {
		line = p.text
	}
	e.BorderColor(line)
}

func (a *app) carbonNav(c *ui.Context, b ui.Element, selected bool) {
	b.Radius(18).Height(36).Gap(8).FocusRing(true)
	if selected {
		b.Current(ui.CurrentPage)
		if c.Preferences().HighContrast {
			b.Border(1, a.pal.identity.onSelected)
		}
	}
}

func (a *app) carbonSettingsStack(c *ui.Context) bool {
	w, _ := c.Size()
	return a.carbonActive() && w-a.sidebarSize()-2*pagePad < 670
}

func (a *app) carbonPageDock(c *ui.Context, e ui.Element) {
	p := a.pal
	if a.blackoutShell() {
		e.Background(p.sidebar).BorderWidth(1, 0, 0, 0).BorderColor(p.hairline)
		return
	}
	e.Background(p.bg).Children(func() {
		panel := ui.Box(c.Key("carbon-lower-frame")).Absolute().Start(8).End(8).Top(3).Bottom(6).PassThrough()
		a.carbonSheet(c, panel, p.identity.raised, 20)
	})
}

// Retain the same metadata, cover request and collection actions. The
// faceplate differs from Matrix's outlined catalog and the original stack.
func (a *app) carbonCollectionHeader(c *ui.Context, pl *spotify.Playlist, orig []int, details func(*ui.Context)) {
	p := a.pal
	w, _ := c.Size()
	inner := w - a.sidebarSize() - 2*(pagePad-12)
	if inner < 520 {
		// In the tight layout the art and controls stay in one flow.
		ui.Column(c).Padding(0, 0, 20, 0).Gap(9).Children(func() {
			a.playlistHeaderArt(c.Key("art"), pl, min(212, max(98, inner-4)), 18)
			details(c)
			a.playlistActions(c, pl, orig)
		})
		return
	}
	const size = 212
	block := ui.Row(c.Key("carbon-collection")).FillWidth().AlignItems(ui.Stretch).
		Gap(9).Padding(9).Margin(0, 0, 20, 0)
	a.carbonSheet(c, block, p.sidebar, 23).Children(func() {
		a.playlistHeaderArt(c.Key("art"), pl, size, 17)
		panel := ui.Column(c.Key("carbon-collection-details")).Grow(1).MinWidth(0).Padding(12).Gap(7)
		a.carbonSheet(c, panel, p.identity.raised, 17).Children(func() {
			details(c)
			ui.Box(c).Grow(1).MinHeight(8)
			a.playlistActions(c, pl, orig)
		})
	})
}
