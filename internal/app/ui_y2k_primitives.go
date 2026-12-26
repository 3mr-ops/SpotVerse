package app

import (
	"github.com/egoist/mygo/ui"
	"time"
)

const y2kThemeID = "y2k-desktop"

var y2kTheme = appColorTheme{
	id: y2kThemeID, name: "Y2K", dark: false,
	bg: "#ABBDD2", sidebar: "#9FADC4", text: "#172747", accent: "#173E86", onAccent: "#FFFFFF",
}
var y2kIdentity = surfaceIdentity{
	raised: ui.Hex("#C9C6C1"), selected: ui.Hex("#C7AFD7"), onSelected: ui.Hex("#2C2261"),
	variant: ui.Hex("#323E58"), outline: ui.Hex("#46638F"), nowPlaying: ui.Hex("#111D37"),
	controlRadius: 4, panelRadius: 5, navRadius: 3, cardRadius: 4, chipRadius: 4, artRadius: 3, spacing: 6,
	enter: ui.Animation{Duration: 115 * time.Millisecond, Ease: ui.CubicBezier(.2, 0, .2, 1)},
}

type y2kSection uint8

const (
	y2kAqua y2kSection = iota
	y2kPink
	y2kLime
	y2kLemon
)

func y2kCaptionColor(section y2kSection) ui.Color {
	switch section {
	case y2kPink:
		return ui.Hex("#D9ACC8")
	case y2kLime:
		return ui.Hex("#B9C78E")
	case y2kLemon:
		return ui.Hex("#D8C38B")
	default:
		return ui.Hex("#A7C6D9")
	}
}
func (a *app) y2kActive() bool { return a.settings.AppTheme == y2kThemeID && a.pal.identity != nil }

// Workstation bevel uses only four one-pixel strokes, no CRT shader,
// afterimage or perpetual motion. Direction belongs to real controls.
func (a *app) y2kWindow(c *ui.Context, e ui.Element, fill ui.Color) ui.Element {
	p := a.pal
	e.Clip().Radius(5).Background(fill)
	if c.Preferences().HighContrast {
		return e.Border(2, p.text)
	}
	return e.Border(1, p.hairline).Draw(func(ink *ui.Painter, r ui.Rect) {
		if r.W < 7 || r.H < 7 {
			return
		}
		ink.Fill(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: 1}, fill.Mix(white, .18), 0)
		ink.Fill(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: 1, H: r.H - 2}, fill.Mix(white, .18), 0)
		lower := fill.Mix(p.hairline, .4)
		ink.Fill(ui.Rect{X: r.X + 1, Y: r.Y + r.H - 2, W: r.W - 2, H: 1}, lower, 0)
		ink.Fill(ui.Rect{X: r.X + r.W - 2, Y: r.Y + 1, W: 1, H: r.H - 2}, lower, 0)
	})
}

// Apply this to extra UI, never to album art or to actual translated
// lyrics. Parent flow owns mirroring and the platform editor owns bidi.
func (a *app) y2kTitleBar(c *ui.Context, title string, s y2kSection, ic *ui.SVG, tools func()) {
	p := a.pal
	b := ui.Row(c).FillWidth().MinHeight(34).Padding(3, 8).Gap(7).AlignItems(ui.Center).Radius(4)
	if c.Preferences().HighContrast {
		b.Border(1, p.text).Background(p.identity.raised)
	} else {
		fill := y2kCaptionColor(s)
		b.Border(1, p.hairline).Background(fill)
		if !c.Preferences().ReduceTransparency {
			b.LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{{Color: fill.Mix(white, .12), At: 0}, {Color: fill, At: 1}}})
		}
	}
	b.Children(func() {
		if ic != nil {
			ui.Box(c.Key("section-icon")).Size(17, 17).Shrink(0).Center().TextColor(p.text).AccessHidden(true).PassThrough().
				Children(func() { identityIconAt(c, ic, 15) })
		}
		metadataText(c, title).TextColor(p.text).FontWeight(740).FontSize(14).Grow(1).MinWidth(0).MaxLines(2).
			Role(ui.RoleHeading).Level(2)
		if tools != nil {
			tools()
		}
	})
}
