package app

import (
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const pixelAppThemeID = "pixel-deck-theme"

var pixelAppTheme = appColorTheme{
	id: pixelAppThemeID, name: "Pixel Deck", dark: true,
	bg: "#0A1320", sidebar: "#111E2E", text: "#E6F3F4", accent: "#A3DDD3", onAccent: "#0C1A20",
}

var pixelAppIdentity = surfaceIdentity{
	raised: ui.Hex("#1B2C3D"), selected: ui.Hex("#A3DDD3"), onSelected: ui.Hex("#0C1A20"),
	variant: ui.Hex("#B6CCD6"), outline: ui.Hex("#486274"), nowPlaying: ui.Hex("#0A1421"),
	controlRadius: 1, panelRadius: 1, navRadius: 1, cardRadius: 1, chipRadius: 1, artRadius: 1, spacing: 4,
	enter: ui.Animation{Duration: 110 * time.Millisecond, Ease: ui.EaseOut},
}

func (a *app) pixelThemeActive() bool {
	return a.settings.AppTheme == pixelAppThemeID && a.pal.identity != nil
}

// Edge light is a fixed three-step cut, never a shader, texture or time source.
// The geometry remains distinct when the theme is viewed in grayscale.
func pixelStepEdge(el ui.Element, line, bed ui.Color, rtl bool) {
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W < 36 || r.H < 19 {
			return
		}
		for i := range 3 {
			d := 4 * float32(i)
			x := r.X + r.W - d - 4
			if rtl {
				x = r.X + d
			}
			p.Fill(ui.Rect{X: x, Y: r.Y + float32(i), W: 4, H: float32(3 - i)}, bed, 0)
			p.Fill(ui.Rect{X: x, Y: r.Y + float32(3+i), W: 4, H: 1}, line, 0)
		}
	})
}

func (a *app) pixelFrame(c *ui.Context, e ui.Element, bed ui.Color, step bool) ui.Element {
	p := a.pal
	line := p.hairline
	if c.Preferences().HighContrast {
		line = p.text
	}
	e.Radius(1).Background(bed).Border(1, line)
	if step && !c.Preferences().HighContrast {
		pixelStepEdge(e, p.accent.Alpha(.77), p.bg, c.Direction() == ui.RightToLeft)
	}
	return e
}

func (a *app) pixelSidebar(c *ui.Context, e ui.Element) {
	p := a.pal
	line := p.hairline
	if c.Preferences().HighContrast {
		line = p.text
	}
	e.Background(p.sidebar).BorderColor(line)
	if c.Direction() == ui.RightToLeft {
		e.BorderWidth(0, 0, 0, 2)
	} else {
		e.BorderWidth(0, 2, 0, 0)
	}
}

func (a *app) pixelNavPlate(c *ui.Context, e ui.Element, bg ui.Color, selected bool) {
	p := a.pal
	e.Radius(1).FocusRing(true).Background(bg)
	if selected {
		line := p.identity.onSelected
		e.Border(1, line.Alpha(.73))
		if !c.Preferences().HighContrast {
			pixelStepEdge(e, line, p.sidebar, c.Direction() == ui.RightToLeft)
		}
	} else if c.Preferences().HighContrast {
		e.Border(1, p.text)
	} else {
		e.Border(1, p.hairline.Alpha(.65))
	}
}

func (a *app) pixelSettingsStack(c *ui.Context) bool {
	w, _ := c.Size()
	return a.pixelThemeActive() && w-a.sidebarSize()-2*pagePad < 670
}

// Keep normal text shaping; only Latin instrument counters use a mono face.
func pixelCounter(c *ui.Context, e ui.Element) ui.Element {
	e.FontFeatures("tnum").FontWeight(650)
	if c.Direction() != ui.RightToLeft {
		e.Font("Consolas, Menlo, " + appFont())
	}
	return e
}

func (a *app) pixelCollectionHeader(c *ui.Context, pl *spotify.Playlist, orig []int, details func(*ui.Context)) {
	p := a.pal
	w, _ := c.Size()
	inner := w - a.sidebarSize() - 2*pagePad
	cartridge := ui.Column(c.Key("pixel-cartridge")).FillWidth().Gap(0).Margin(0, 0, 19, 0)
	a.pixelFrame(c, cartridge, p.sidebar, true).Children(func() {
		top := ui.Row(c.Key("pixel-cartridge-readout")).FillWidth().MinWidth(0).AlignItems(ui.Stretch).
			Gap(12).Padding(12)
		if inner < 500 {
			top.Column().AlignItems(ui.Start)
		}
		top.Children(func() {
			// This is the existing real cover and Enlarge Cover action, never a pixelated copy.
			artSize := float32(193)
			if inner < 500 {
				artSize = min(174, max(95, inner-24))
			}
			ui.Box(c.Key("pixel-art-bay")).Size(artSize, artSize).Shrink(0).Children(func() {
				a.playlistHeaderArt(c.Key("pixel-original-art"), pl, artSize, 1)
			})
			lcd := ui.Column(c.Key("pixel-meta")).MinWidth(0).Justify(ui.Center).Gap(8).Padding(12, 14)
			if inner < 500 {
				lcd.FillWidth()
			} else {
				lcd.Grow(1).Basis(0)
			}
			a.pixelFrame(c, lcd, p.identity.nowPlaying, false).Children(func() { details(c) })
		})
		ui.Divider(c.Key("pixel-cartridge-joint")).Background(p.hairline)
		ui.Column(c.Key("pixel-cartridge-actions")).FillWidth().Padding(8, 12, 10, 12).
			Children(func() { a.playlistActions(c, pl, orig) })
	})
}

func (a *app) pixelPageDock(c *ui.Context, e ui.Element) {
	p := a.pal
	e.Background(p.bg).Children(func() {
		bed := ui.Box(c.Key("pixel-dock-plate")).Absolute().Start(3).End(3).Top(3).Bottom(3).
			PassThrough().AccessHidden(true)
		a.pixelFrame(c, bed, p.sidebar, true)
	})
}

func (a *app) pixelTransportCore(c *ui.Context, size float32) {
	pl, p := a.pl, a.pal
	key := func(id string, glyph *ui.SVG, label string, primary bool, action func()) {
		width := max(31, size+7)
		if primary {
			width += 9
		}
		b := ui.ButtonBase(c.Key(id)).Size(width, size+11).Shrink(0).Center().Label(label).FocusRing(true)
		bg, ink := p.identity.raised, p.text
		if primary {
			bg, ink = p.identity.selected, p.identity.onSelected
		} else if b.Pressed() || b.Hovered() {
			bg = bg.Mix(p.text, .15)
		}
		a.pixelNavPlate(c, b, bg, primary)
		b.TextColor(ink).Children(func() { identityIcon(c, glyph).Size(size*.83, size*.83) })
		if b.Clicked() {
			action()
		}
	}
	pg := iconPlay
	if pl.Playing() {
		pg = iconPause
	}
	key("prev", iconPrev, l10n.T("Previous"), false, pl.Prev)
	key("play", pg, l10n.T("Play/Pause"), true, pl.TogglePlay)
	key("next", iconNext, l10n.T("Next"), false, pl.Next)
}

// Twelve rectangular tally cells show the exact elapsed fraction; the last
// lit cell can be partial. This routine does not schedule animation frames.
func drawPixelSeek(p *ui.Painter, r ui.Rect, frac float32, track, fill ui.Color, thick float32) {
	const cells = 12
	gap := min(2, r.W/float32(cells*3))
	cell := max(0, (r.W-float32(cells-1)*gap)/cells)
	if cell <= 0 {
		return
	}
	edge := r.W * frac
	y := r.Y + (r.H-thick)/2
	for i := range cells {
		x := float32(i) * (cell + gap)
		p.Fill(ui.Rect{X: r.X + x, Y: y, W: cell, H: thick}, track, 0)
		if n := min(cell, edge-x); n > 0 {
			p.Fill(ui.Rect{X: r.X + x, Y: y, W: n, H: thick}, fill, 0)
		}
	}
}

const pixelStandardPanelInset = 14

func pixelStandardCoverSize(side, height float32) float32 {
	// Leave room for a wrapped title and the actual controls even on the
	// shortest desktop. A tall window does not turn the art into a poster.
	return max(48, min(side-2*pixelStandardPanelInset-2, height*.35, height-440, 360))
}

func pixelStandardVolumeWidth(side float32, connect bool) float32 {
	controls := float32(38) // mute target plus its gap
	if connect {
		controls += 38 // device target plus its gap
	}
	return min(230, max(70, side-2*pixelStandardPanelInset-2-controls))
}

func (a *app) pixelStandardPlayer() bool {
	if !a.pixelThemeActive() {
		return false
	}
	mode := a.lyricsVisualizerMode()
	return (mode == "" || mode == "album") && !(a.pl.ShowsVideo() && a.mvPage() != nil)
}
