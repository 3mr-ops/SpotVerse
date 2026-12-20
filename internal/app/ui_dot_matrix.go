package app

import (
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const dotMatrixTheme = "dot-matrix"

var matrixIdentity = surfaceIdentity{
	raised: ui.Hex("#26292C"), selected: ui.Hex("#472924"), onSelected: ui.Hex("#FFF0E8"),
	variant: ui.Hex("#C6C9C8"), outline: ui.Hex("#494D50"), nowPlaying: ui.Hex("#141719"),
	controlRadius: 5, panelRadius: 8, navRadius: 4, cardRadius: 7, chipRadius: 4, artRadius: 4, spacing: 4, instrument: true,
	enter: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut},
}
var (
	matrixRoutingIcon   = strokeIcon(`<rect x="3" y="3" width="18" height="18" rx="3"/><path d="M7 16h10M7 12h3m4 0h3m-10-4h5m4 0h1"/>`)
	matrixFolderIcon    = strokeIcon(`<path d="M3 7h7l2 2h9v10H3zM7 15h2m2 0h2m2 0h2"/>`)
	matrixTransportIcon = strokeIcon(`<path d="M4 19V5h16v14zM10 8l5 4-5 4z"/>`)
	matrixSearchIcon    = strokeIcon(`<circle cx="10" cy="10" r="5.5"/><path d="m14 14 5 5M8 10h4"/>`)
	matrixSettingsIcon  = strokeIcon(`<path d="M4 6h16M4 12h16M4 18h16M8 4v4m8 2v4m-5 2v4"/>`)
)
var matrixGlyphs = map[*ui.SVG]*ui.SVG{
	iconHome: matrixRoutingIcon, iconSearch: matrixSearchIcon, iconSettings: matrixSettingsIcon, folderIcon: matrixFolderIcon,
	iconQueue:  strokeIcon(`<path d="M4 5h16v14H4zm4 4h8m-8 3h8m-8 3h8"/>`),
	iconPlay:   strokeIcon(`<path d="M7 4h3v2h3v2h3v2h3v4h-3v2h-3v2h-3v2H7z"/>`),
	iconPause:  strokeIcon(`<rect x="5" y="4" width="5" height="16"/><rect x="14" y="4" width="5" height="16"/>`),
	iconLyrics: strokeIcon(`<path d="M4 5h16v14H4zm3 4h10M7 12h7m-7 3h4"/>`),
}

// Sparse screenprinting is bounded and static; it never schedules a frame.
func matrixMarks(c *ui.Context, ink ui.Color, columns, rows int) {
	if c.Preferences().HighContrast {
		return
	}
	columns, rows = min(columns, 8), min(rows, 3)
	ui.Box(c).Width(float32(columns * 5)).Height(float32(rows * 5)).Shrink(0).PassThrough().AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
		for y := range rows {
			for x := range columns {
				d := ink.Alpha(.48)
				if (x+y*3)%7 == 0 {
					d = ink
				}
				p.Fill(ui.Rect{X: r.X + float32(x*5) + 1, Y: r.Y + float32(y*5) + 1, W: 2, H: 2}, d, 1)
			}
		}
	})
}
func (a *app) matrixStamp(c *ui.Context, label string, ink ui.Color) {
	ui.Row(c).MinHeight(26).AlignItems(ui.Center).Gap(8).Children(func() {
		matrixMarks(c, ink, 3, 2)
		text := ui.Text(c, label).FontSize(11).FontWeight(700).TextColor(ink).Grow(1).MinWidth(0).SingleLine()
		if c.Direction() != ui.RightToLeft {
			text.Font("Consolas, Menlo, " + appFont()).LetterSpacing(.8)
		}
	})
}

func (a *app) matrixHome(c *ui.Context) {
	p := a.pal
	w, _ := c.Size()
	inner := w - a.sidebarSize() - 2*pagePad
	type command struct {
		label    string
		icon     *ui.SVG
		action   func()
		disabled bool
	}
	commands := [...]command{
		{"Search", matrixSearchIcon, a.focusSearch, false},
		{"Playlist folders", matrixFolderIcon, func() { a.goTo(route{page: pagePlaylistFolders}) }, false},
		{"Listening Console", matrixRoutingIcon, func() { a.listeningConsole = true }, false},
		{"Now Playing", matrixTransportIcon, func() { a.nowPlaying = true }, a.pl.Current() == nil},
	}
	cols := 4
	if inner < 670 {
		cols = 2
	}
	if inner < 285 {
		cols = 1
	}
	rule := a.matrixRule(c)
	ui.Column(c).FillWidth().MinWidth(0).Margin(2, 0, 15, 0).Gap(8).Children(func() {
		ui.Row(c.Key("home-label")).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
			metadataText(c.Key("title"), l10n.T("Made for you")).FontSize(31).FontWeight(780).
				TextColor(p.text).Grow(1).MinWidth(0).MaxLines(2)
			if inner >= 370 {
				matrixMarks(c.Key("edge-print"), p.text.Alpha(.62), 8, 3)
			}
		})
		ui.Column(c.Key("commands")).FillWidth().MinWidth(0).Background(p.sidebar).Border(1, rule).Children(func() {
			metadataText(c.Key("caption"), l10n.T("Quick actions")).FontSize(12).FontWeight(650).
				TextColor(p.text).Padding(6, 10)
			ui.Divider(c.Key("command-joint")).Background(rule)
			ui.Grid(c.Key("command-strip")).Columns(cols).FillWidth().Gap(0).Children(func() {
				for i, m := range commands {
					label := l10n.T(m.label)
					b := ui.ButtonBase(c.Key(m.label)).MinWidth(0).MinHeight(42).Gap(7).Padding(6, 9).
						AlignItems(ui.Center).Justify(ui.Start).Label(label).Tooltip(label).Disabled(m.disabled).FocusRing(true)
					if (i+1)%cols != 0 {
						if c.Direction() == ui.RightToLeft {
							b.BorderWidth(0, 0, 0, 1)
						} else {
							b.BorderWidth(0, 1, 0, 0)
						}
					}
					if i+cols < len(commands) {
						if (i+1)%cols == 0 {
							b.BorderWidth(0, 0, 1, 0)
						} else if c.Direction() == ui.RightToLeft {
							b.BorderWidth(0, 0, 1, 1)
						} else {
							b.BorderWidth(0, 1, 1, 0)
						}
					}
					b.BorderColor(rule)
					ink := p.text
					if m.disabled {
						ink = p.muted
					} else if b.Hovered() || b.FocusVisible() {
						b.Background(p.press)
					}
					b.Children(func() {
						identityIcon(c.Key("glyph"), m.icon).Size(17, 17).TextColor(ink).Shrink(0)
						metadataText(c.Key("command-name"), label).FontSize(12).FontWeight(650).TextColor(ink).
							Grow(1).MinWidth(0).MaxLines(2).AccessHidden(true)
					})
					if !m.disabled && b.Clicked() {
						m.action()
					}
				}
			})
		})
	})
}

func (a *app) matrixNowPlaying(w, h float32) bool {
	if a.settings.AppTheme != dotMatrixTheme || w < 780 || h < 560 || a.npPane == paneStage || a.pl.ShowsVideo() && a.mvPage() != nil {
		return false
	}
	return a.npPane == paneQueue || a.lyricsVisualizerMode() == "album" || a.lyricsVisualizerMode() == ""
}

func (a *app) matrixPlayer(c *ui.Context, tr *spotify.Track, art *artwork, tint ui.Color, w, h float32) {
	p := a.pal
	bed := p.identity.nowPlaying
	readout := ui.Hex("#202326").Mix(bed, .32)
	primary := paletteInk(p.accent, white, 4.5, bed, readout)
	dim := white.Alpha(.72)
	pad := min(42, w*.032)
	mediaWidth := min(w*.39, 440)
	size := max(90, min(mediaWidth-31, h-336))
	ui.Row(c.Key("matrix-deck")).Grow(1).MinHeight(0).FillWidth().Padding(10, pad, 12, pad).Gap(10).AlignItems(ui.Stretch).Children(func() {
		ui.Column(c.Key("matrix-channel")).Width(mediaWidth).MinHeight(0).Padding(10, 12).Radius(6).Gap(8).Background(readout).Border(1, white.Alpha(.21)).Children(func() {
			a.matrixStamp(c, l10n.T("Now Playing"), primary)
			ui.Divider(c).Background(white.Alpha(.22))
			ui.Column(c).Grow(1).MinHeight(0).AlignItems(ui.Center).Justify(ui.Center).Children(func() { a.npCover(c, tr, art, size) })
			ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
					title := ui.ButtonBase(c.Key("matrix-open-album")).Label(tr.Name).AlignSelf(ui.Start).MaxWidthPercent(100).Disabled(tr.Album.ID == "")
					title.Children(func() { metadataText(c, tr.Name).MaxLines(2).FontSize(19).FontWeight(750).TextColor(white) })
					if tr.Album.ID != "" && title.Clicked() {
						a.nowPlaying = false
						a.goTo(route{page: pagePlaylist, playlist: tr.Album.ID})
					}
					a.artistLinks(c.Key("matrix-credit"), tr.Artists, 12, dim, white)
					if radio := a.pl.Radio(); radio != "" {
						a.radioChip(c, radio)
					}
				})
				if a.pl.HasVideo() {
					a.mvButton(c)
				}
				a.likeButton(c.Key("matrix-like"), tr, 17, dim)
				a.nowPlayingSongMenu(c.Key("matrix-menu"), tr, 16, dim, bed)
			})
		})
		ui.Column(c.Key("matrix-readout")).Grow(1).Basis(0).MinWidth(0).MinHeight(0).Padding(9, 12, 0, 12).Gap(6).
			Radius(6).Background(bed).Border(1, white.Alpha(.21)).Clip().Children(func() {
			label := l10n.T("Up next")
			if a.npPane != paneQueue {
				label = lyricsName(tr)
			}
			a.matrixStamp(c, label, primary)
			ui.Divider(c).Background(white.Alpha(.22))
			ui.Column(c.Key(a.npPane)).Grow(1).MinWidth(0).MinHeight(0).Children(func() {
				if a.npPane == paneQueue {
					a.queuePane(c)
				} else {
					a.lyricsPane(c, tr, h)
				}
			})
		})
	})
	ui.Row(c.Key("matrix-transport")).Height(66).Shrink(0).Margin(0, pad, 12, pad).AlignItems(ui.Center).Gap(8).PaddingX(9).
		Radius(6).Background(readout).Border(1, white.Alpha(.21)).Children(func() {
		a.transport(c, white, dim, primary, 22)
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Row(c).Direction(ui.LeftToRight).FillWidth().Children(func() { a.scrubber(c.Key("matrix-scrub"), &a.npScrub, white.Alpha(.22), primary, 15, primary).Grow(1) })
			ui.Row(c).Direction(ui.LeftToRight).FillWidth().Children(func() {
				ui.Text(c, clock(a.pl.Position())).FontSize(10).FontFeatures("tnum").TextColor(dim)
				ui.Spacer(c)
				ui.Text(c, clock(a.pl.Duration())).FontSize(10).FontFeatures("tnum").TextColor(dim)
			})
		})
		a.volumeSlider(c.Key("matrix-volume"), dim, white.Alpha(.30), 83)
		if a.connect != nil {
			a.nowPlayingConnectButton(c, tint)
		}
	})
}
