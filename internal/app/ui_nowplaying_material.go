package app

import (
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/player"
	"vinyl/internal/spotify"
)

const materialDeckMode = "material-3"

type tonalDeck struct{ surface, ink, muted, secondary, primary, onPrimary, bed ui.Color }

func (a *app) materialTheme() bool {
	return a.settings.AppTheme == "material-light" || a.settings.AppTheme == "material-dark"
}

// Material is an explicit choice on any theme, and the original implicit
// album player on Material themes. Stage, a video and Vertical Player
// keep precedence where those views take over the main window.
func (a *app) materialPlayerActive(w, h float32) bool {
	if a.npPane == paneStage || a.pl.ShowsVideo() && a.mvPage() != nil {
		return false
	}
	mode := a.lyricsVisualizerMode()
	// A Material Queue uses the compact tonal deck as well as the wide one.
	// Keep the original implicit album-cover cutoff and other layouts.
	if mode == materialDeckMode || (a.materialTheme() && a.npPane == paneQueue) {
		return w >= portraitExitWidth && h >= 550
	}
	return w >= 860 && h >= 600 && a.materialTheme() &&
		(mode == "" || mode == "album")
}

func (a *app) materialDeckColors(t ui.Color, high bool) tonalDeck {
	p := a.pal
	if !a.materialTheme() {
		// Tone belongs to the visualizer, not the sidebar. Honor light/dark
		// appearance without switching the surrounding app's theme.
		id := "material-light"
		if p.dark {
			id = "material-dark"
		}
		p = selectedAppTheme(id).colors()
	}
	if high {
		return tonalDeck{p.bg, p.text, p.text, p.sidebar, p.accent, p.onAccent, ui.Hex("#101114")}
	}
	s := p.bg.Mix(t, .13)
	ink := p.text
	// Ink and the dominant button have independent, theme-controlled contrast;
	// the cover colors the surface, not the glyphs themselves.
	return tonalDeck{s, ink, ink.Mix(s, .21), s.Mix(ink, .11), p.accent, p.onAccent, ui.Hex("#17191c").Mix(t, .12)}
}

func (a *app) materialPlayer(c *ui.Context, tr *spotify.Track, art *artwork, tint ui.Color, w, h float32) {
	d := a.materialDeckColors(tint, c.Preferences().HighContrast)
	inset := min(36, w*.024)
	left := min(w*.51, 750)
	// Reserve actual header rows on tight/native-caption layouts, plus the
	// track controls. Nothing below the cover should slide outside the window.
	reserved := float32(295)
	if a.pl.Radio() != "" {
		reserved += 20
	}
	if a.npPane != paneQueue && a.lyricsTranslationNotice() != "" {
		reserved += 20
	}
	side := max(130, min(left-40, h-reserved))
	ui.Row(c.Key("material-player")).Grow(1).MinHeight(0).Padding(6, inset, 15, inset).Gap(12).AlignItems(ui.Stretch).Children(func() {
		deck := ui.Column(c.Key("tonal-deck")).Width(left).MinHeight(0).Padding(12, 18, 12, 18).Radius(30).Background(d.surface).TextColor(d.ink)
		if c.Preferences().HighContrast {
			deck.Border(1, d.ink)
		}
		deck.Children(func() {
			ui.Column(c.Key("album-stage")).Grow(1).MinHeight(0).Center().Children(func() { a.npCover(c, tr, art, side) })
			ui.Row(c.Key("record")).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(0).Children(func() {
					if radio := a.pl.Radio(); radio != "" {
						a.radioChip(c, radio)
					}
					title := func() { metadataText(c, tr.Name).MaxLines(1).FontSize(25).FontWeight(750).TextColor(d.ink) }
					if tr.Album.ID == "" {
						title()
					} else {
						b := ui.ButtonBase(c.Key("album-link")).AlignSelf(ui.Start).MaxWidthPercent(100).Radius(4).Label(tr.Name)
						if b.Hovered() || b.FocusVisible() {
							b.Background(d.secondary)
						}
						b.Children(title)
						if b.Clicked() {
							a.nowPlaying = false
							a.goTo(route{page: pagePlaylist, playlist: tr.Album.ID})
						}
					}
					if len(tr.Artists) > 0 {
						a.artistLinks(c.Key("by"), tr.Artists, 14, d.muted, d.ink)
					}
				})
				if a.pl.HasVideo() {
					a.mvButton(c)
				}
				a.nowPlayingSongMenu(c.Key("more"), tr, 18, d.muted, tint)
			})
			ui.Row(c.Key("seek")).Direction(ui.LeftToRight).FillWidth().Children(func() {
				a.drawScrubber(c.Key("position"), &a.npScrub, d.secondary, d.ink, 23, a.trackAccent(tr, d.primary), true).Grow(1)
			})
			ui.Row(c).Direction(ui.LeftToRight).FillWidth().Children(func() {
				ui.Text(c, clock(a.pl.Position())).FontFeatures("tnum").FontSize(11).TextColor(d.muted)
				ui.Spacer(c)
				end := "-" + clock(a.pl.Duration()-a.pl.Position())
				if a.pl.Loading() {
					end = l10n.T("Buffering…")
				}
				ui.Text(c, end).FontFeatures("tnum").FontSize(11).TextColor(d.muted)
			})
			ui.Row(c.Key("material-transport")).FillWidth().Direction(ui.LeftToRight).Margin(7, 0, 6, 0).Gap(5).AlignItems(ui.Center).Children(func() {
				b := materialDeckButton(c.Key("previous"), l10n.T("Previous"), d.secondary, d.ink, 49, 22)
				b.Children(func() { identityIcon(c, iconPrev).Size(19, 19) })
				if b.Clicked() {
					a.pl.Prev()
				}
				b = materialDeckButton(c.Key("play"), l10n.T("Play/Pause"), d.primary, d.onPrimary, 54, 18)
				b.Children(func() { playPause(c, b, a.pl.Playing(), 27) })
				if b.Clicked() {
					a.pl.TogglePlay()
				}
				b = materialDeckButton(c.Key("next"), l10n.T("Next"), d.secondary, d.ink, 49, 22)
				b.Children(func() { identityIcon(c, iconNext).Size(19, 19) })
				if b.Clicked() {
					a.pl.Next()
				}
			})
			ui.Row(c.Key("material-secondary")).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Row(c).Direction(ui.LeftToRight).Gap(3).AlignItems(ui.Center).Children(func() {
					if tr.Episode && !a.isRemote() {
						a.rateButton(c.Key("speed"), d.muted, d.ink, 24)
					} else {
						icon, label, fg := iconShuffle, l10n.T("Shuffle"), d.muted
						if a.pl.Shuffle() {
							fg = d.ink
						}
						if a.pl.SmartShuffleActive() && a.smartShuffleAvailable() {
							icon, label = iconSmartShuffle, l10n.T("Smart Shuffle")
						}
						if toggleIconButton(c.Key("shuffle"), icon, 17, fg, label, a.pl.Shuffle()).PopoverMenu(a.shuffleMenu, a.frostedContextMenu()).Clicked() {
							a.toggleTransportShuffle()
						}
					}
					icon, fg := iconRepeat, d.muted
					if a.pl.Repeat() != 0 {
						fg = d.ink
					}
					if a.pl.Repeat() == player.RepeatOne {
						icon = iconRepeat1
					}
					if toggleIconButton(c.Key("repeat"), icon, 17, fg, l10n.T("Repeat"), a.pl.Repeat() != 0).Clicked() {
						a.pl.CycleRepeat()
					}
					a.likeButton(c.Key("like"), tr, 17, d.muted)
				})
				ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
					a.volumeSlider(c.Key("volume"), d.ink, d.secondary, min(110, left*.20))
					if a.connect != nil {
						a.nowPlayingConnectButton(c, tint)
					}
				})
			})
		})
		pane := ui.Column(c.Key("tonal-pane")).Grow(1).Basis(0).MinWidth(0).MinHeight(0).Radius(28).Clip().Background(d.bed).Padding(14, 18, 8, 18)
		if c.Preferences().HighContrast {
			pane.Border(1, white)
		}
		pane.Children(func() {
			label := lyricsName(tr)
			if a.npPane == paneQueue {
				label = l10n.T("Up next")
			}
			ui.Row(c).Height(28).AlignItems(ui.Center).Gap(9).Children(func() {
				ui.Box(c).Width(20).Height(5).Radius(3).Background(d.primary.Mix(white, .4))
				ui.Text(c, label).FontSize(13).FontWeight(650).TextColor(white.Alpha(.92))
			})
			ui.Column(c.Key(a.npPane)).MinHeight(0).Grow(1).Children(func() {
				if a.npPane == paneQueue {
					a.queuePane(c)
				} else {
					a.lyricsPane(c, tr, h)
				}
			})
		})
	})
}

func materialDeckButton(c *ui.Context, label string, base, ink ui.Color, height, radius float32) ui.Element {
	b := ui.ButtonBase(c).Grow(1).Basis(0).MinWidth(0).Height(height).Center().Radius(radius).FocusRing(true).TextColor(ink).Label(label)
	if b.Pressed() {
		base = base.Mix(ink, .17)
	} else if b.Hovered() || b.FocusVisible() {
		base = base.Mix(ink, .09)
	}
	b.Background(base)
	buttonPressMotion(b)
	return b
}
