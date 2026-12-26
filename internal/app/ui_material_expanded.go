package app

import (
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

var materialExpandedMotion = ui.Animation{Spring: ui.SpringOptions{Duration: 440 * time.Millisecond}}
var materialCoverMotion = ui.Animation{Duration: 230 * time.Millisecond, Ease: ui.EaseOut}

// The app's implicit listening sheet is not the separately selected
// Material 3 visualizer. Video, Stage and the Vertical Player keep their
// existing precedence and transitions.
func (a *app) materialExpandedDefault() bool {
	if !a.materialTheme() || a.pl.VideoOn() || a.pl.ShowsVideo() || a.theater() {
		return false
	}
	mode := a.lyricsVisualizerMode()
	return mode == "" || mode == "album"
}

func (a *app) materialExpandedActive(w, h float32) bool {
	return w >= portraitExitWidth && h >= 550 && a.npPane != paneStage && a.materialExpandedDefault()
}

func (a *app) defaultNowPlayingPane() int {
	if a.lyricsVisualizerMode() == coverCarouselMode {
		return paneCarousel
	}
	if a.materialExpandedDefault() && !a.settings.LyricsStage {
		return paneMaterialCover
	}
	return a.lyricsPaneChosen()
}

func materialExpandedCoverSize(w, h float32, pane int) float32 {
	if pane == paneMaterialCover {
		return min(235, max(135, min(w*.235, h*.35)))
	}
	return min(150, max(82, min(w*.15, h*.22)))
}

// A single small cached blur of the actual cover, with no saturation lift,
// palette tint, or per-frame filtering. The existing Material controls keep their theme colors.
func materialNeutralBackdrop(art *artwork) *ui.Bitmap {
	if art == nil || art.matrixSource == nil {
		return nil
	}
	if art.neutralBackdrop == nil {
		art.neutralBackdrop = ui.NewBitmap(blurImageSaturation(art.matrixSource, 1))
	}
	return art.neutralBackdrop
}

func (a *app) materialExpandedView(c *ui.Context, tr *spotify.Track, art *artwork, tint ui.Color, w, h float32) bool {
	prefs, pane := c.Preferences(), a.npPane
	cover := materialExpandedCoverSize(w, h, pane)
	edge, top := min(37, max(18, w*.027)), topBar(c)
	tone := a.materialDeckColors(tint, prefs.HighContrast)
	wash := tone.bed.Mix(tint, .12)
	ink, dim := white, white.Alpha(.68)
	if prefs.HighContrast {
		dim = ink
	}
	if pane != paneQueue {
		a.queueAt = -1
	}
	a.tickTimes(c)
	sheet := ui.Column(c.Key("material-expanded")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
		Background(tone.bed).TextColor(ink)
	if !prefs.HighContrast {
		sheet.LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
			{Color: wash, At: 0},
			{Color: tone.bed, At: 1},
		}})
	}
	// Paint the cached original-color blur in the sheet's underpaint, not
	// as an absolute child: flow children must remain above it.
	if pane == paneLyrics && !prefs.HighContrast && !prefs.ReduceTransparency {
		if blur := materialNeutralBackdrop(art); blur != nil {
			sheet.Draw(func(p *ui.Painter, r ui.Rect) {
				p.Image(blur, r, ui.FillBox)
				p.Fill(r, ui.RGB(0, 0, 0).Alpha(.57), 0)
			})
		}
	}
	sheet.Children(func() {
		a.materialExpandedHeader(c, top, pane)
		body := ui.Column(c.Key("material-expanded-body")).Grow(1).MinHeight(0).
			Padding(7, edge, 14, edge).Gap(8)
		if !prefs.ReduceMotion {
			cover = body.AnimateTo("cover-edge", cover, materialCoverMotion)
		}
		body.Children(func() {
			space := ui.Column(c.Key("material-expanded-pane")).Grow(1).MinHeight(0).Clip()
			space.Children(func() {
				switch pane {
				case paneLyrics:
					if status := a.lyricsTranslationNotice(); status != "" {
						ui.Text(c, l10n.T(status)).FontSize(12).TextColor(dim).Padding(3, 10)
					}
					a.lyricsPane(c, tr, max(100, h-top-cover-135))
				case paneQueue:
					a.queuePane(c)
				}
			})
			a.materialExpandedRecord(c, tr, art, tint, cover, ink, dim)
			a.materialExpandedSeek(c, tr, tone, dim)
			a.materialExpandedControls(c, tr, tint, tone, ink, dim, pane == paneLyrics, pane == paneQueue)
		})
	})
	// Return whether the actual underpaint can cover the whole parent. A
	// translucent artwork tint must not silently remove its undercoat.
	return tone.bed.A == 255 && (prefs.HighContrast || wash.A == 255)
}

func (a *app) materialExpandedHeader(c *ui.Context, height float32, pane int) {
	caption := c.TitleBar()
	lead, trail := caption.Left, caption.Right
	if c.Direction() == ui.RightToLeft {
		lead, trail = trail, lead
	}
	ui.Row(c.Key("material-expanded-header")).Height(height).Shrink(0).DragWindow().Children(func() {
		ui.Row(c).Absolute().Top(0).Bottom(0).Start(lead + 13).End(trail + 13).
			Gap(4).AlignItems(ui.Center).DragWindow().Children(func() {
			back, _ := navChevrons(c)
			if iconButton(c.Key("material-sheet-close"), back, 19, white, l10n.T("Close Now Playing")).FocusRing(true).Clicked() {
				a.nowPlaying = false
			}
			a.visualizerSelector(c)
			ui.Box(c).Grow(1)
			if pane == paneLyrics {
				a.lyricsFindButton(c)
				a.lyricQuoteButton(c)
			}
			a.sleepTimerButton(c)
			a.trackMomentsButton(c)
			if iconButton(c.Key("material-sheet-full"), iconFullScreen, 17, white, l10n.T("Full screen")).FocusRing(true).Clicked() {
				a.toggleLyricsFullScreen()
			}
		})
	})
}

func (a *app) materialExpandedRecord(c *ui.Context, tr *spotify.Track, art *artwork, tint ui.Color, size float32, ink, dim ui.Color) {
	ui.Row(c.Key("material-expanded-record")).FillWidth().Shrink(0).Gap(15).AlignItems(ui.End).Children(func() {
		const radius = 15
		cover := ui.Box(c.Key("material-expanded-cover")).Size(size, size).Shrink(0).
			Label(l10n.T("Album cover")).Radius(radius).Clip().Background(white.Alpha(.11))
		cover.Bind(&a.npHeroCover)
		flying := a.materialArtworkFlying(c) && bitmap(art) != nil
		if flying {
			bmp := bitmap(art)
			a.npMaterialFlightArt = bmp
			cover.Draw(func(p *ui.Painter, r ui.Rect) {
				alpha := float32(1)
				from, to := a.materialFlightBounds(c)
				if from.W > 1 && to.W > 1 {
					alpha = materialArtworkTargetAlpha(1 - a.genieAmount(p.Now()))
				}
				paintFlightPicture(p, bmp, r, radius, alpha)
				if p.Now().Sub(a.npChangedAt) < genieTime {
					p.AnimationFrameRate(activePaintFPS)
				}
			})
		}
		cover.Children(func() {
			if bmp := bitmap(art); bmp != nil {
				if flying {
					return
				}
				ui.Image(c, bmp).Absolute().Top(0).Right(0).Bottom(0).Left(0).
					Fit(ui.Contain).PassThrough().AccessHidden(true)
			} else {
				ui.Box(c).Fill().Center().Children(func() {
					identityIcon(c, iconNote).Size(32, 32).TextColor(dim)
				})
			}
		})
		ui.Column(c).Grow(1).MinWidth(0).Padding(0, 0, 5, 0).Gap(3).Children(func() {
			if radio := a.pl.Radio(); radio != "" {
				a.radioChip(c, radio)
			}
			title := func() { metadataText(c, tr.Name).MaxLines(2).FontSize(25).FontWeight(750).TextColor(ink) }
			if tr.Album.ID == "" {
				title()
			} else {
				b := ui.ButtonBase(c.Key("material-sheet-album")).AlignSelf(ui.Start).MaxWidthPercent(100).
					Radius(5).Label(tr.Name).FocusRing(true)
				if b.Hovered() || b.FocusVisible() {
					b.Background(white.Alpha(.10))
				}
				b.Children(title)
				if b.Clicked() {
					a.nowPlaying = false
					a.goTo(route{page: pagePlaylist, playlist: tr.Album.ID})
				}
			}
			a.artistLinks(c.Key("by"), tr.Artists, 14, dim, ink)
		})
		if a.pl.HasVideo() {
			a.mvButton(c)
		}
		a.likeButton(c.Key("like"), tr, 17, dim)
		a.nowPlayingSongMenu(c.Key("more"), tr, 17, dim, tint)
	})
}

func (a *app) materialExpandedSeek(c *ui.Context, tr *spotify.Track, tone tonalDeck, dim ui.Color) {
	pl := a.pl
	ui.Row(c.Key("material-expanded-seek")).FillWidth().Shrink(0).Direction(ui.LeftToRight).
		Gap(7).AlignItems(ui.Center).Children(func() {
		ui.Text(c, clock(pl.Position())).FontSize(11).FontFeatures("tnum").TextColor(dim).Width(38)
		accent := a.trackAccent(tr, tone.primary)
		rail := white.Alpha(.27)
		if c.Preferences().HighContrast {
			rail, accent = ui.Hex("#888888"), white
		}
		a.drawScrubber(c.Key("position"), &a.npScrub, rail, accent, 19, ui.Transparent, !c.Preferences().HighContrast).
			FocusRing(true).Grow(1)
		end := clock(pl.Duration())
		if pl.Loading() {
			end = l10n.T("Buffering…")
		}
		ui.Text(c, end).FontSize(11).FontFeatures("tnum").TextColor(dim).TextAlign(ui.End).Shrink(0)
	})
}

func (a *app) materialExpandedControls(c *ui.Context, tr *spotify.Track, tint ui.Color, tone tonalDeck, ink, dim ui.Color, lyricsOpen, queueOpen bool) {
	ui.Row(c.Key("material-expanded-controls")).FillWidth().Shrink(0).Gap(8).AlignItems(ui.Center).
		Justify(ui.SpaceBetween).Children(func() {
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			a.transportRow(c, ink, dim, tone.primary, 18, true, false)
			a.volumeSlider(c.Key("volume"), ink, white.Alpha(.25), 67)
		})
		ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
			if a.connect != nil {
				a.nowPlayingConnectButton(c, tint)
			}
			if a.materialDockToggle(c.Key("material-sheet-lyrics"), iconLyrics, lyricsName(tr), lyricsOpen).
				Role(ui.RoleToggleButton).Clicked() {
				a.npSongMenuOpen = false
				if lyricsOpen {
					a.npPane = paneMaterialCover
				} else {
					a.npPane, a.lyricAt = paneLyrics, -2
				}
			}
			if a.materialDockToggle(c.Key("material-sheet-queue"), iconQueue, l10n.T("Queue"), queueOpen).
				Role(ui.RoleToggleButton).Clicked() {
				a.npSongMenuOpen = false
				if queueOpen {
					a.npPane = paneMaterialCover
				} else {
					a.npPane = paneQueue
				}
			}
			if motionButton(c.Key("material-sheet-stage"), l10n.T("Stage")).FocusRing(true).Clicked() {
				a.npSongMenuOpen = false
				a.npPane = paneStage
				a.settings.LyricsStage = true
				a.settings.save()
			}
		})
	})
}
