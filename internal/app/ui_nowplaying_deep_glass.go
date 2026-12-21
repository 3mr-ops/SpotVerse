package app

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const deepGlassMode = "deep-glass"

var iconDeepGlassMode = strokeIcon(`<rect x="2.5" y="6" width="17" height="14" rx="3"/><path d="M7 6V5a2 2 0 0 1 2-2h10a3 3 0 0 1 3 3v9a2 2 0 0 1-2 2h-.5M6 9h6"/>`)

func (a *app) deepGlassActive(w, h float32) bool {
	return a.lyricsVisualizerMode() == deepGlassMode && w >= 865 && h >= 580 &&
		a.npPane != paneStage && !(a.pl.ShowsVideo() && a.mvPage() != nil)
}

// Use the active artwork's existing blurred companion. Nothing is sampled
// behind the window or re-blurred at UI size; no second cache lives here.
func deepGlassBackdrop(c *ui.Context, art *artwork, tint ui.Color) {
	base := ui.Hex("#07111D")
	if prefs := c.Preferences(); prefs.HighContrast || prefs.ReduceTransparency {
		ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Background(base).PassThrough()
		return
	}
	ui.Box(c.Key("deep-glass-backlight")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
		Background(base).PassThrough().Children(func() {
		if art != nil && art.backdrop != nil {
			ui.Image(c, art.backdrop).Absolute().Top(0).Left(0).Right(0).Bottom(0).Fit(ui.Cover).
				Opacity(.77).PassThrough()
		}
		ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).PassThrough().
			LinearGradient(ui.LinearGradient{Angle: 142, Stops: []ui.GradientStop{
				{Color: base.Mix(tint, .36).Alpha(.55), At: 0},
				{Color: tint.Mix(ui.Hex("#AFE5FB"), .16).Alpha(.17), At: .30},
				{Color: base.Mix(tint, .23).Alpha(.27), At: .63},
				{Color: base.Alpha(.90), At: 1},
			}})
	})
}

// Deep Glass is an optical listening surface, not the app-wide glass theme.
// Only the existing bounded blur is sampled, with no live backdrop filter.
func deepGlassOpticalBackdrop(c *ui.Context, art *artwork, tint ui.Color) {
	prefs := c.Preferences()
	base := ui.Hex("#090B10")
	solid := prefs.HighContrast || prefs.ReduceTransparency
	if prefs.HighContrast {
		base = ui.Hex("#050505")
	}
	ui.Box(c.Key("deep-glass-optics-bed")).Absolute().Top(0).Bottom(0).Start(0).End(0).
		Background(base).PassThrough().AccessHidden(true).Children(func() {
		if solid {
			return
		}
		if blur := liquidCachedFrost(art); blur != nil {
			ui.Image(c.Key("optical-color"), blur).Absolute().Top(0).Bottom(0).Start(0).End(0).
				Fit(ui.FillBox).Opacity(.81).PassThrough()
		}
		ui.Box(c.Key("optical-shade")).Absolute().Top(0).Bottom(0).Start(0).End(0).PassThrough().
			LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: base.Mix(tint, .04).Alpha(.48), At: 0},
				{Color: base.Alpha(.42), At: .49},
				{Color: base.Alpha(.54), At: 1},
			}})
	})
}

type deepGlassInk struct {
	ink, secondary, bed, reader, rim, shine, action ui.Color
	solid, high                                     bool
}

func deepGlassColors(tint ui.Color, prefs ui.Preferences) deepGlassInk {
	d := deepGlassInk{
		ink: ui.Hex("#FAFBFF"), secondary: ui.Hex("#D5DDE6"),
		bed:    ui.Hex("#141A24").Mix(tint, .12),
		reader: ui.Hex("#11151D").Mix(tint, .05),
		rim:    ui.Hex("#92A9B6").Mix(tint, .27).Alpha(.42),
		shine:  ui.Hex("#E2F4FF").Mix(tint, .22),
		action: ui.Hex("#C7EDFF").Mix(tint, .24),
		solid:  prefs.HighContrast || prefs.ReduceTransparency,
		high:   prefs.HighContrast,
	}
	if prefs.ReduceTransparency {
		d.rim = ui.Hex("#526270")
	}
	if d.high {
		d.bed, d.reader = ui.Hex("#101010"), ui.Hex("#050505")
		d.ink, d.secondary, d.rim, d.shine, d.action = white, white, white, white, white
	}
	return d
}

func (d deepGlassInk) rimStroke() float32 {
	if d.high {
		return 1.5
	}
	return 1
}

// Both surfaces tint the same window-sized cover wash underneath. They
// never clone or rescale the picture into their individual bounds. Keep
// the readout glaze continuous across the former hard vertical seam.
func (d deepGlassInk) surface(e ui.Element, dir ui.Direction, radius float32, dock bool) ui.Element {
	e.Radius(radius).Border(d.rimStroke(), d.rim)
	if d.solid {
		return e.Background(d.reader)
	}
	glaze := ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
		{Color: d.bed.Mix(d.shine, .07).Alpha(.48), At: 0},
		{Color: d.reader.Alpha(.52), At: .24},
		{Color: d.reader.Alpha(.60), At: 1},
	}}
	if !dock {
		glaze.Angle = 90
		if dir == ui.RightToLeft {
			glaze.Angle = 270
		}
		glaze.Stops = []ui.GradientStop{
			{Color: d.bed.Mix(d.shine, .05).Alpha(.43), At: 0},
			{Color: d.bed.Alpha(.47), At: .25},
			{Color: d.reader.Alpha(.62), At: .54},
			{Color: d.reader.Alpha(.63), At: 1},
		}
	}
	return e.LinearGradient(glaze).DrawOver(func(p *ui.Painter, r ui.Rect) {
		liquidEdgeLight(p, r, radius, d.shine, .40)
	})
}

// The art stays clear. Its blurred companion is visible through the annular
// bevel only; the faceted glass is decorative and never intercepts gestures.
func deepGlassBevel(c *ui.Context, art *artwork, d deepGlassInk) {
	facet := ui.Box(c.Key("lens-bevel")).Absolute().Top(0).Bottom(0).Start(0).End(0).Radius(25).Clip().
		Background(d.bed).Border(d.rimStroke(), d.rim).PassThrough().AccessHidden(true)
	facet.Children(func() {
		if d.solid {
			return
		}
		if blur := liquidCachedFrost(art); blur != nil {
			ui.Image(c.Key("lens-color"), blur).Absolute().Top(0).Bottom(0).Start(0).End(0).
				Fit(ui.Cover).Opacity(.68).PassThrough()
		}
		ui.Box(c.Key("lens-facets")).Absolute().Top(0).Bottom(0).Start(0).End(0).Radius(25).PassThrough().
			LinearGradient(ui.LinearGradient{Angle: 139, Stops: []ui.GradientStop{
				{Color: d.shine.Alpha(.56), At: 0}, {Color: d.shine.Alpha(.20), At: .17},
				{Color: d.bed.Alpha(.38), At: .40}, {Color: ui.Hex("#08090E").Alpha(.86), At: .74},
				{Color: d.action.Alpha(.40), At: 1},
			}})
	})
	if !d.solid {
		facet.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Stroke(insetLiquidRect(r, 2), d.shine.Alpha(.24), 23, .85)
			liquidEdgeLight(p, r, 25, d.shine, .72)
		})
	}
}

func (a *app) deepGlassContent(c *ui.Context, tr *spotify.Track, art *artwork, tint, _ ui.Color, w, h float32) {
	d := deepGlassColors(tint, c.Preferences())
	inset := min(78, max(24, w*.053))
	stageW := min(1670, w-2*inset)
	leadW := min(575, stageW*.43)
	const lensPad = 17
	artSize := min(390, max(112, min(leadW-84, h-344)))
	stage := ui.Row(c.Key("deep-glass-main")).Grow(1).MinHeight(0).Width(stageW).AlignSelf(ui.Center).
		Margin(9, 0, 0, 0).AlignItems(ui.Stretch).Clip()
	d.surface(stage, c.Direction(), 29, false).Children(func() {
		left := ui.Column(c.Key("deep-glass-art-stack")).Width(leadW).Shrink(0).MinHeight(0).
			Padding(12, 26).Gap(15).AlignItems(ui.Center).Justify(ui.Center)
		left.Children(func() {
			lens := ui.Box(c.Key("art-lens")).Size(artSize+2*lensPad, artSize+2*lensPad).Shrink(0).Center().Radius(25)
			if !d.solid {
				lens.Shadow(0, 14, 21, -7, ui.Hex("#000000").Alpha(.62))
			}
			lens.Children(func() {
				deepGlassBevel(c, art, d)
				ui.Box(c.Key("art-matte")).Absolute().Top(lensPad - 2).Bottom(lensPad - 2).Start(lensPad - 2).End(lensPad - 2).
					Radius(15).Background(ui.Hex("#080A0F")).PassThrough().AccessHidden(true)
				ui.Box(c.Key("lens-cover")).ZIndex(2).Size(artSize, artSize).Center().Children(func() {
					a.npCoverTreatment(c.Key("cover"), tr, art, artSize, true)
				})
			})
			a.deepGlassTrack(c.Key("track-info"), tr, d, min(leadW-52, artSize+2*lensPad))
		})
		ui.Column(c.Key("deep-glass-readout")).Grow(1).Basis(0).MinWidth(0).MinHeight(0).Padding(15, 22, 0, 21).
			Children(func() {
				label := l10n.T("Up next")
				if a.npPane == paneLyrics {
					label = lyricsName(tr)
				}
				ui.Row(c.Key("readout-heading")).Height(29).AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Box(c.Key("readout-light")).Size(5, 5).Radius(2.5).Shrink(0).Background(d.action).
						PassThrough().AccessHidden(true)
					ui.Text(c.Key("readout-label"), label).FontSize(13).FontWeight(680).TextColor(d.ink).
						SingleLine().MinWidth(0).Role(ui.RoleHeading).Level(2)
				})
				ui.Divider(c.Key("readout-rule")).Background(d.rim)
				ui.Column(c.Key(a.npPane)).Grow(1).MinHeight(0).Padding(4, 0, 0, 0).Clip().Children(func() {
					if a.npPane == paneLyrics {
						// The static folio reader keeps line hierarchy and keyboard focus
						// without scaling letters up over their neighbors.
						a.lyricsPaneStyled(c, tr, h, true)
					} else {
						a.queuePane(c)
					}
				})
			})
	})
	a.deepGlassDock(c.Key("deep-glass-dock"), tr, tint, d, stageW)
}

func (a *app) deepGlassTrack(c *ui.Context, tr *spotify.Track, d deepGlassInk, w float32) {
	ui.Column(c).Width(w).MinWidth(0).Shrink(0).Gap(4).Children(func() {
		drawTitle := func() {
			metadataText(c.Key("title"), tr.Name).FontSize(23).FontWeight(730).LetterSpacing(-.35).
				SingleLine().MinWidth(0).TextColor(d.ink).Role(ui.RoleHeading).Level(2)
		}
		if tr.Album.ID != "" && a.npPane == paneLyrics {
			b := ui.ButtonBase(c.Key("open-album")).FillWidth().FocusRing(true).Radius(5).Label(tr.Name)
			if b.Hovered() {
				b.Background(d.shine.Alpha(.08))
			}
			b.Children(drawTitle)
			if b.Clicked() {
				a.nowPlaying = false
				a.goTo(route{page: pagePlaylist, playlist: tr.Album.ID})
			}
		} else {
			drawTitle()
		}
		a.artistLinks(c.Key("artist"), tr.Artists, 14, d.secondary, d.ink)
		if album := strings.TrimSpace(tr.Album.Name); album != "" && !strings.EqualFold(album, strings.TrimSpace(tr.Name)) {
			metadataText(c.Key("album"), album).FontSize(12).TextColor(d.secondary).SingleLine().MinWidth(0)
		}
	})
}

func (a *app) deepGlassDock(c *ui.Context, tr *spotify.Track, tint ui.Color, d deepGlassInk, width float32) {
	pl := a.pl
	dock := ui.Column(c).Width(width).AlignSelf(ui.Center).Shrink(0).Margin(12, 0, 16, 0).Padding(7, 17, 7, 17).Gap(4)
	d.surface(dock, c.Direction(), 21, true).Children(func() {
		ui.Row(c.Key("level-rail")).Direction(ui.LeftToRight).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Text(c.Key("elapsed"), clock(pl.Position())).Width(46).FontFeatures("tnum").FontSize(11).TextAlign(ui.Start).TextColor(d.secondary)
			a.scrubber(c.Key("seek"), &a.npScrub, d.secondary.Alpha(.32), d.action, 16, d.ink).Grow(1).MinWidth(0).FocusRing(true)
			status := clock(pl.Duration())
			if pl.Loading() {
				status = l10n.T("Buffering.")
			}
			ui.Text(c.Key("duration"), status).Width(46).FontFeatures("tnum").FontSize(11).TextAlign(ui.End).TextColor(d.secondary).SingleLine()
		})
		ui.Row(c.Key("dock-rail")).FillWidth().MinHeight(38).Gap(14).AlignItems(ui.Center).Children(func() {
			ui.Row(c.Key("song-actions")).Grow(1).Basis(0).MinWidth(0).AlignItems(ui.Center).Gap(9).Children(func() {
				a.likeButton(c.Key("like"), tr, 19, d.ink)
				a.nowPlayingSongMenu(c.Key("more"), tr, 19, d.ink, tint)
			})
			a.transport(c.Key("transport"), d.ink, d.secondary, d.action, 23)
			ui.Row(c.Key("sound-actions")).Grow(1).Basis(0).MinWidth(0).Justify(ui.End).AlignItems(ui.Center).Gap(8).Children(func() {
				a.volumeSlider(c.Key("volume"), d.ink, d.secondary.Alpha(.32), min(126, width*.14))
				if a.connect != nil {
					a.nowPlayingConnectButton(c.Key("connect"), tint)
				}
			})
		})
	})
}
