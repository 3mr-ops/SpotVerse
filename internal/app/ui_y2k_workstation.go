package app

import (
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func (a *app) y2kPlayerActive(w, h float32) bool {
	mode := a.lyricsVisualizerMode()
	return a.y2kActive() && w >= 660 && h >= 565 && !a.lyricsFull && a.npPane != paneStage &&
		(mode == "" || mode == "album") && !(a.pl.ShowsVideo() && a.mvPage() != nil)
}

// The two-window workstation keeps the genuine transport, queue editing,
// lyrics and sliders. Native narrow and full-screen fallbacks keep the same data.
func (a *app) y2kPlayer(c *ui.Context, tr *spotify.Track, art *artwork, tint ui.Color, w, h float32) {
	p := a.pal
	pl := a.pl
	inset := min(19, w*.03)
	media := min(365, max(213, w*.34))
	cover := max(95, min(media-38, h-329))
	outer := ui.Row(c.Key("workstation-player")).Grow(1).MinHeight(0).Padding(7, inset, 3, inset).Gap(12).AlignItems(ui.Stretch)
	outer.Children(func() {
		machine := ui.Column(c.Key("workstation-cd")).Width(media).Shrink(0).Padding(7).Gap(8)
		a.y2kWindow(c, machine, p.identity.raised).Children(func() {
			a.y2kTitleBar(c.Key("disc-caption"), l10n.T("Now Playing"), y2kPink, iconNote, nil)
			ui.Column(c.Key("workstation-disc-body")).Grow(1).MinHeight(0).FillWidth().AlignItems(ui.Center).Justify(ui.Center).Gap(10).Children(func() {
				a.npCoverTreatment(c.Key("workstation-art"), tr, art, cover, true)
				ui.Row(c.Key("workstation-track")).FillWidth().MinWidth(0).AlignItems(ui.Center).PaddingX(5).Gap(3).Children(func() {
					ui.Column(c.Key("workstation-metadata")).Grow(1).MinWidth(0).Gap(2).Children(func() {
						metadataText(c, tr.Name).MaxLines(2).FontSize(18).FontWeight(760).MinWidth(0).TextColor(p.text)
						a.artistLinks(c.Key("by"), tr.Artists, 12, p.muted, p.text)
					})
					if pl.HasVideo() {
						a.mvButton(c)
					}
					a.likeButton(c.Key("like"), tr, 16, p.muted)
					a.nowPlayingSongMenu(c.Key("details"), tr, 15, p.muted, tint)
				})

			})
		})
		reader := a.y2kWindow(c, ui.Column(c.Key("workstation-reader")).Grow(1).MinWidth(0).MinHeight(0).Padding(7).Gap(7), p.identity.raised)
		reader.Children(func() {
			paneName, key, icon := lyricsName(tr), y2kAqua, iconLyrics
			if a.npPane == paneQueue {
				paneName, key, icon = l10n.T("Up next"), y2kLime, iconQueue
			}
			a.y2kTitleBar(c.Key("workstation-lyrics-caption"), paneName, key, icon, func() {
				if a.npPane == paneLyrics {
					if iconButton(c.Key("fullscreen"), iconFullScreen, 16, p.text, l10n.T("Full screen")).Clicked() {
						a.toggleLyricsFullScreen()
					}
				}
			})
			ui.Column(c.Key(a.npPane)).Grow(1).MinHeight(0).FillWidth().Clip().Radius(3).Background(p.identity.nowPlaying).Padding(9).Children(func() {
				if a.npPane == paneQueue {
					a.queuePane(c)
				} else {
					a.lyricsPaneStyled(c, tr, h, !tr.Episode)
				}
			})
		})
	})
	timeline := ui.Column(c.Key("workstation-timeline")).Shrink(0).
		Margin(0, inset, 7, inset).Padding(5, 12).Gap(3)
	a.y2kWindow(c, timeline, p.sidebar).Children(func() {
		volume := min(134, max(92, w*.17))
		rail := volume + 32
		ui.Row(c.Key("workstation-controls")).FillWidth().MinHeight(43).Gap(6).
			Direction(ui.LeftToRight).AlignItems(ui.Center).Children(func() {
			ui.Box(c.Key("transport-balance")).Width(rail).Shrink(0).AccessHidden(true)
			ui.Box(c.Key("playback")).Grow(1).MinWidth(0).Center().Children(func() {
				a.transport(c, p.text, p.muted, p.accent, 21)
			})
			ui.Row(c.Key("volume-lane")).Width(rail).Shrink(0).Justify(ui.End).Children(func() {
				a.volumeSlider(c.Key("workstation-volume"), p.text, p.hairline, volume)
			})
		})
		ui.Row(c.Key("workstation-seek-row")).FillWidth().MinHeight(27).Gap(8).
			Direction(ui.LeftToRight).AlignItems(ui.Center).Children(func() {
			ui.Text(c, clock(pl.Position())).TextColor(p.muted).FontSize(12).FontFeatures("tnum").MinWidth(43)
			a.scrubber(c.Key("workstation-seek"), &a.npScrub, p.hairline, p.accent, 16, p.accent).Grow(1).FocusRing(true)
			ui.Text(c, clock(pl.Duration())).TextColor(p.muted).FontSize(12).FontFeatures("tnum").MinWidth(43)
		})
	})
}

func (a *app) y2kCollectionHeader(c *ui.Context, pl *spotify.Playlist, orig []int, details func(*ui.Context)) {
	p := a.pal
	w, _ := c.Size()
	rowSize := max(170, w-a.sidebarSize()-2*pagePad)
	wrapper := a.y2kWindow(c, ui.Column(c.Key("y2k-collection-window")).FillWidth().Padding(7).Gap(9).Margin(0, 0, 18, 0), p.identity.raised)
	wrapper.Children(func() {
		a.y2kTitleBar(c.Key("collection-caption"), l10n.T("Your Library"), y2kLemon, folderIcon, nil)
		row := ui.Row(c.Key("collection-layout")).FillWidth().Padding(8).Gap(13).AlignItems(ui.Center)
		if rowSize < 490 {
			row.Column().AlignItems(ui.Start)
		}
		row.Children(func() {
			a.playlistHeaderArt(c.Key("workstation-collection-art"), pl, max(92, min(160, rowSize*.31)), 4)
			ui.Column(c.Key("collection-body")).Grow(1).MinWidth(0).Gap(6).Children(func() { details(c); a.playlistActions(c, pl, orig) })
		})
	})
}

func (a *app) y2kPanelEdge(c *ui.Context, e ui.Element, section y2kSection) {
	p := a.pal
	fill := y2kCaptionColor(section)
	if c.Preferences().HighContrast {
		fill = p.identity.raised
	}
	a.y2kWindow(c, e, fill)
}

func (a *app) y2kMediaKey(c *ui.Context, label string, icon *ui.SVG, s y2kSection) bool {
	p := a.pal
	fill := y2kCaptionColor(s)
	b := ui.ButtonBase(c).Size(32, 32).Center().Label(label).Tooltip(label).TextColor(p.text).FocusRing(true)
	if c.Preferences().HighContrast {
		fill = p.identity.raised
	} else if b.Pressed() {
		fill = fill.Mix(p.accent, .20)
	} else if b.Hovered() {
		fill = fill.Mix(white, .12)
	}
	a.y2kWindow(c, b, fill).Children(func() { identityIconAt(c.Key("glyph"), icon, 15).PassThrough().AccessHidden(true) })
	return b.Clicked()
}

// A fixed desktop grid. One lightweight paint layer behind native windows.
func (a *app) y2kWallpaper(c *ui.Context, e ui.Element) {
	if c.Preferences().HighContrast || c.Preferences().ReduceTransparency {
		return
	}
	stroke := a.pal.accent.Alpha(.10)
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		const step float32 = 32
		for x := step; x < r.W; x += step {
			p.Fill(ui.Rect{X: r.X + x, Y: r.Y, W: 1, H: r.H}, stroke, 0)
		}
		for y := step; y < r.H; y += step {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + y, W: r.W, H: 1}, stroke, 0)
		}
	})
}

func (a *app) y2kDesktopTitle(c *ui.Context, height float32) {
	page := "Home"
	switch a.route.page {
	case pagePlaylist, pagePlaylistFolders:
		page = "Your Library"
	case pageSettings:
		page = "Settings"
	case pageSearch:
		page = "Search"
	case pageBrowse, pageCategory, pageSection:
		page = "Browse"
	case pageDaily:
		page = "Daily picks"
	case pageRecent:
		page = "Recently played"
	case pageFriends:
		page = "Friends"
	case pageStats:
		page = "Listening stats"
	case pageListen:
		page = "Song ID"
	}
	label := l10n.T("Vynero") + "  /  " + l10n.T(page)
	ui.Row(c.Key("workstation-chrome-caption")).Absolute().Top(0).Left(max(42, c.TitleBar().Left)).
		Right(max(42, c.TitleBar().Right)).Height(height).Center().PassThrough().AccessHidden(true).Children(func() {
		metadataText(c, label).SingleLine().MinWidth(0).FontSize(13).FontWeight(750).TextColor(a.pal.text)
	})
}
