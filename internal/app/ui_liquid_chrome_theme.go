package app

import (
	"github.com/egoist/mygo/ui"
	"time"
	"vinyl/internal/l10n"
	"vinyl/internal/player"
	"vinyl/internal/spotify"
)

const chromeThemeID = "metallic-chrome"

var chromeTheme = appColorTheme{
	id: chromeThemeID, name: "Metallic Chrome", dark: true,
	bg: "#0C0D10", sidebar: "#15171C", text: "#F1F2F5", accent: "#D5D5D5", onAccent: "#10131A",
}
var chromeIdentity = surfaceIdentity{
	raised: ui.Hex("#1B1D24"), selected: ui.Hex("#D4D4D4"), onSelected: ui.Hex("#11141C"),
	variant: ui.Hex("#C7C7C7"), outline: ui.Hex("#626B81"), nowPlaying: ui.Hex("#0C0D10"),
	controlRadius: 20, panelRadius: 17, navRadius: 14, cardRadius: 9, chipRadius: 9, artRadius: 9, spacing: 6,
	enter: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(.2, 0, .2, 1)},
}

func (a *app) chromeActive() bool {
	return a.settings.AppTheme == chromeThemeID && a.pal.identity != nil
}

func (a *app) chromeDock(c *ui.Context, e ui.Element) {
	p := a.pal
	e.Background(p.bg).Children(func() {
		plate := ui.Box(c.Key("chrome-dock-rim")).Absolute().Start(5).End(5).Top(4).Bottom(4).Radius(22).Background(p.sidebar).PassThrough()
		if c.Preferences().HighContrast {
			plate.Border(1, p.text)
			return
		}
		plate.LinearGradient(ui.LinearGradient{Angle: 84, Stops: []ui.GradientStop{
			{Color: ui.Hex("#0A0C12"), At: 0}, {Color: ui.Hex("#838383"), At: .12},
			{Color: ui.Hex("#DFDFDF"), At: .20}, {Color: ui.Hex("#3E3E3E"), At: .28},
			{Color: ui.Hex("#12151B"), At: .58}, {Color: ui.Hex("#929292"), At: .83},
			{Color: ui.Hex("#E3E3E3"), At: .91}, {Color: ui.Hex("#0A0C12"), At: 1},
		}}).Children(func() {
			ui.Box(c.Key("matte-bed")).Absolute().Start(2).End(2).Top(2).Bottom(2).
				Radius(20).Background(p.sidebar).PassThrough()
		})
	})
}

func (a *app) chromeHome(c *ui.Context) {
	items := a.gridItems()
	if len(items) == 0 {
		return
	}
	w, _ := c.Size()
	area := max(220, w-a.sidebarSize()-2*pagePad)
	col := ui.Column(c.Key("chrome-home")).FillWidth().Gap(10).Margin(4, 0, 18, 0)
	col.Children(func() {
		ui.Text(c, l10n.T("Your shortcuts")).FontSize(22).FontWeight(750).TextColor(a.pal.text).Role(ui.RoleHeading).Level(2)
		if area < 400 {
			a.shortcutGridItems(c.Key("compact-shortcuts"), items, a.shortcutColumns(c))
			return
		}
		a.chromeLiquidHomeHero(c.Key("chrome-home-hero"), &items[0], area)
		if len(items) > 1 {
			a.shortcutGridItems(c.Key("chrome-remaining"), items[1:], a.shortcutColumns(c))
		}
	})
}
func (a *app) chromePlayerActive(w, h float32) bool {
	mode := a.lyricsVisualizerMode()
	return a.chromeActive() && !a.lyricsFull && w >= 805 && h >= 580 && a.npPane != paneStage &&
		(mode == "" || mode == "album") && !(a.pl.ShowsVideo() && a.mvPage() != nil)
}

func (a *app) chromePlayer(c *ui.Context, tr *spotify.Track, art *artwork, tint ui.Color, w, h float32) {
	p := a.pal
	width := max(240, min(460, min(w*.37, (h-188)*.75)))
	inset := min(26, w*.032)
	ui.Row(c.Key("liquid-chrome-reader")).Grow(1).MinHeight(0).Padding(8, inset, 3, inset).Gap(12).AlignItems(ui.Stretch).Children(func() {
		ui.Column(c.Key("sleeve")).Width(width).MinHeight(0).Shrink(0).Justify(ui.Center).Gap(5).Children(func() {
			a.chromeLiquidSleeve(c.Key("deck"), tr, art, width)
			ui.Row(c.Key("track-byline")).FillWidth().AlignItems(ui.Center).Gap(4).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
					metadataText(c, tr.Name).SingleLine().MinWidth(0).FontSize(16).FontWeight(740).TextColor(p.text)
					a.artistLinks(c.Key("by"), tr.Artists, 12, p.muted, p.text)
				})
				if a.pl.HasVideo() {
					a.mvButton(c)
				}
				a.likeButton(c.Key("like"), tr, 16, p.muted)
				a.nowPlayingSongMenu(c.Key("more"), tr, 15, p.muted, tint)
			})
		})
		pane := ui.Column(c.Key("matte-reader")).Grow(1).Basis(0).MinWidth(0).MinHeight(0).Padding(11).Gap(6).
			Clip().Radius(18).Border(1, p.hairline).Background(p.sidebar)
		if c.Preferences().HighContrast {
			pane.Border(2, p.text)
		}
		chromeTrim(pane, 18, c.Preferences().HighContrast)
		pane.Children(func() {
			ui.Row(c.Key("panel-heading")).MinHeight(36).AlignItems(ui.Center).Gap(7).Children(func() {
				label := l10n.T("Up next")
				if a.npPane == paneLyrics {
					label = lyricsName(tr)
				}
				ui.Text(c, label).FontSize(18).FontWeight(700).TextColor(p.text).Grow(1).Role(ui.RoleHeading).Level(2)
				if a.npPane == paneLyrics {
					if iconButton(c.Key("full"), iconFullScreen, 16, p.text, l10n.T("Full screen")).Clicked() {
						a.toggleLyricsFullScreen()
					}
				}
			})
			ui.Column(c.Key(a.npPane)).Grow(1).MinHeight(0).Children(func() {
				if a.npPane == paneQueue {
					a.queuePane(c)
				} else {
					a.lyricsPaneStyled(c, tr, h, !tr.Episode)
				}
			})
		})
	})
	ui.Row(c.Key("chrome-timeline")).Height(40).Margin(0, inset, 7, inset).PaddingX(9).
		Gap(7).Direction(ui.LeftToRight).AlignItems(ui.Center).Children(func() {
		pl := a.pl
		if tr.Episode && !a.isRemote() {
			a.rateButton(c.Key("chrome-rate"), p.muted, p.accent, 17)
		} else {
			shuffleIcon, shuffleLabel := iconShuffle, l10n.T("Shuffle")
			active := pl.Shuffle()
			if a.pl.SmartShuffleActive() && a.smartShuffleAvailable() {
				shuffleIcon, shuffleLabel = iconSmartShuffle, l10n.T("Smart Shuffle")
			}
			ink := p.muted
			if active {
				ink = p.accent
			}
			if toggleIconButton(c.Key("chrome-shuffle"), shuffleIcon, 16, ink, shuffleLabel, active).
				PopoverMenu(a.shuffleMenu, a.frostedContextMenu()).Clicked() {
				a.toggleTransportShuffle()
			}
		}
		ui.Text(c, clock(pl.Position())).TextColor(p.muted).FontSize(12).FontFeatures("tnum").MinWidth(45)
		a.scrubber(c.Key("sleeve-seek"), &a.npScrub, p.hairline, p.accent, 16, p.accent).Grow(1).FocusRing(true)
		ui.Text(c, clock(pl.Duration())).TextColor(p.muted).FontSize(12).FontFeatures("tnum").MinWidth(45)
		repeatIcon, repeatInk := iconRepeat, p.muted
		if pl.Repeat() != 0 {
			repeatInk = p.accent
		}
		if pl.Repeat() == player.RepeatOne {
			repeatIcon = iconRepeat1
		}
		if toggleIconButton(c.Key("chrome-repeat"), repeatIcon, 16, repeatInk, l10n.T("Repeat"), pl.Repeat() != 0).Clicked() {
			pl.CycleRepeat()
		}
	})
}

// Reflections are static, inexpensive gradient strips. Their bright peaks
// trace the material edges instead of washing out content or album artwork.
var chromeReflection = ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
	{Color: ui.Hex("#464646"), At: 0},
	{Color: ui.Hex("#CACACA"), At: .16},
	{Color: ui.Hex("#F3F3F3"), At: .25},
	{Color: ui.Hex("#787878"), At: .39},
	{Color: ui.Hex("#4A4A4A"), At: .58},
	{Color: ui.Hex("#D5D5D5"), At: .85},
	{Color: ui.Hex("#676767"), At: 1},
}}

var chromePressedMetal = ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
	{Color: ui.Hex("#F5F5F5"), At: 0},
	{Color: ui.Hex("#C4C4C4"), At: .46},
	{Color: ui.Hex("#A4A4A4"), At: .54},
	{Color: ui.Hex("#E4E4E4"), At: 1},
}}

func chromeTrim(e ui.Element, radius float32, flat bool) {
	e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W < 8 || r.H < 6 {
			return
		}
		// Inset the radius along with the rectangle so both the base rim
		// and the specular reflection are concentric with the actual panel.
		radius = max(0, min(radius, min(r.W, r.H)/2)-1)
		in := insetLiquidRect(r, 1)
		p.Stroke(in, ui.Hex("#626E81"), radius, 1)
		if flat {
			return
		}
		// A single curved reflection retains the metallic highlights but
		// has no disconnected straight segments or abrupt tangent joins.
		reflection := chromeReflection
		reflection.Angle = 110
		p.StrokeGradient(in, reflection, radius, 1.4)
	})
}
