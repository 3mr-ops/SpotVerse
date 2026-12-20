package app

import (
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/spotify"
)

const carbonThemeID = "carbon"

var carbonTheme = appColorTheme{
	id: carbonThemeID, name: "Carbon", dark: true,
	bg: "#141311", sidebar: "#1C1B18", text: "#F4F0E7", accent: "#EDE4D2", onAccent: "#191816",
}

var carbonIdentity = surfaceIdentity{
	raised: ui.Hex("#2A2824"), selected: ui.Hex("#EEE5D6"), onSelected: ui.Hex("#191816"),
	variant: ui.Hex("#C7C0B5"), outline: ui.Hex("#45413A"), nowPlaying: ui.Hex("#161512"),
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

// A short array of stamped apertures reads as a seam, not a font or
// trademark. Native headings remain intact for every script.
func carbonSeam(c *ui.Context, ink ui.Color) {
	if c.Preferences().HighContrast {
		return
	}
	rtl := c.Direction() == ui.RightToLeft
	ui.Box(c).Size(32, 13).Shrink(0).PassThrough().AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
		const top, middle, bottom = 0b001011, 0b011111, 0b101110
		for i, bits := range [...]int{top, middle, bottom} {
			for j := range 6 {
				if bits&(1<<j) == 0 {
					continue
				}
				x := float32(j*5 + 2)
				if rtl {
					x = r.W - x - 2
				}
				p.Fill(ui.Rect{X: r.X + x, Y: r.Y + float32(i*4+1), W: 2, H: 2}, ink, 1)
			}
		}
	})
}

func (a *app) carbonHeading(c *ui.Context, title string, size float32) {
	p := a.pal
	ui.Row(c).MinHeight(26).AlignItems(ui.Center).Gap(8).Children(func() {
		metadataText(c, title).FontSize(size).FontWeight(760).MinWidth(0).TextColor(p.text).MaxLines(2).
			Role(ui.RoleHeading).Level(2)
		carbonSeam(c, p.muted.Alpha(.67))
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
			carbonSeam(c, p.muted.Alpha(.61))
			details(c)
			ui.Box(c).Grow(1).MinHeight(8)
			a.playlistActions(c, pl, orig)
		})
	})
}
