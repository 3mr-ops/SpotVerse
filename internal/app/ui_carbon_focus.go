package app

import (
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

func (a *app) carbonFocusActive(tr *spotify.Track) bool {
	mode := a.lyricsVisualizerMode()
	return a.carbonActive() && a.lyricsFull && a.npPane == paneLyrics && !tr.Episode &&
		(mode == "" || mode == "album") && !(a.pl.ShowsVideo() && a.mvPage() != nil)
}

func (a *app) carbonFocus(c *ui.Context, tr *spotify.Track, w, h float32) {
	a.carbonFocusArt(c, tr, nil, w, h)
}

func (a *app) carbonFocusArt(c *ui.Context, tr *spotify.Track, art *artwork, w, h float32) {
	pl, p := a.pl, a.pal
	padding := min(100, w*.09)
	lines, _ := pl.Lyrics()
	mode := carbonScreenLayout(a.settings.CarbonFullscreen)
	if len(lines) > 0 && !lines[0].Unsynced && !c.Preferences().ReduceMotion && !c.Preferences().HighContrast {
		prepareCarbonDiagonal()
	}
	ui.Column(c.Key("blackout-focus")).Fill().Background(p.identity.nowPlaying).Padding(12, padding, 8, padding).Gap(8).Children(func() {
		ui.Row(c.Key("focus-navigation")).ZIndex(2).FillWidth().AlignItems(ui.Center).Gap(8).
			Padding(0, max(0, c.TitleBar().Right-padding), 0, max(0, c.TitleBar().Left-padding)).Children(func() {
			if mode == "" {
				carbonTitle(c, tr.Name, 14, p.muted).Grow(1).SingleLine()
			} else {
				ui.Box(c).Grow(1)
			}
			label := l10n.T("Exit full screen")
			exit := ui.ButtonBase(c.Key("exit")).MinHeight(34).MinWidth(118).Padding(3, 10).
				Center().Radius(6).FocusRing(true).Label(label)
			shown := exit.Hovered() || exit.FocusVisible() || c.Preferences().HighContrast
			if shown {
				exit.Background(p.hover)
			}
			exit.Children(func() {
				ink := p.text
				if !shown {
					ink = ink.Alpha(0)
				}
				ui.Text(c, label).SingleLine().FontSize(13).TextColor(ink)
			})
			if exit.Clicked() {
				a.toggleLyricsFullScreen()
			}
		})
		a.carbonScreenPicker(c.Key("looks"))
		wideArt := backdrop(art) != nil && w >= 900 && h >= 550 && !c.Preferences().HighContrast && !c.Preferences().ReduceTransparency
		reader := func(c *ui.Context, w float32) {
			contextInk, unsungInk := carbonFocusSecondaryInk(p.text, p.muted, p.identity.nowPlaying, c.Preferences().HighContrast)
			if len(lines) == 0 || lines[0].Unsynced {
				a.lyricsPane(c.Key("focus-unsynced"), tr, h)
			} else {
				pos := pl.SongPosition()
				cur := lyrics.Index(lines, pos)
				var next time.Duration
				if cur+1 < len(lines) {
					next = lines[cur+1].At
					if pl.Playing() {
						c.After(max(time.Millisecond, time.Duration(float64(next-pos)/max(.1, pl.Rate()))))
					}
				}
				m := &a.carbonLyricMotion
				prefs := c.Preferences()
				allowed := pl.Playing() && pl.Ready() && !pl.Loading() && !prefs.ReduceMotion && !prefs.HighContrast
				rate := max(.1, pl.Rate())
				now := c.Now()
				var cue, lead time.Duration
				if cur >= 0 {
					cue = lines[cur].At
					if allowed {
						lead = carbonSweepWindow(lines[cur], next, rate)
					}
				}
				m.update(tr.ID, cur, pos-cue, allowed)
				epoch := m.epoch
				_, inMotion := carbonMaskAt(pos, cue, next, lead, rate, m.reveal)
				outgoing := allowed && lead > 0 && pos >= next-lead
				incoming := allowed && inMotion && !outgoing
				if allowed {
					if lead > 0 && pos < next-lead {
						c.After(max(time.Millisecond, time.Duration(float64(next-lead-pos)/rate)))
					}
					if incoming {
						c.After(max(time.Millisecond, time.Duration(float64(cue+time.Duration(float64(carbonCueReveal)*rate)-pos)/rate)))
					}
				}
				ui.Column(c.Key("focus-lines").Key(epoch)).Grow(1).MinHeight(0).FillWidth().Center().Gap(min(22, h*.025)).Padding(3, 0).Clip().Children(func() {
					side := func(i int, ink ui.Color, hidden bool) {
						if i >= 0 && i < len(lines) {
							l := lines[i]
							b := ui.ButtonBase(c.Key(i)).MaxWidthPercent(100).MinHeight(28).FocusRing(true).Radius(4).Center().Label(l.Text)
							if allowed {
								fade := float32(0)
								if hidden {
									fade = 1
									b.IgnoreInput(true).AccessHidden(true)
								}
								b.AnimatePose(ui.Pose{Fade: fade}, ui.Animation{Duration: 115 * time.Millisecond, Ease: ui.CubicBezier(.2, .6, .22, 1)})
							}
							if b.Hovered() {
								b.Background(p.hover)
							}
							b.Children(func() {
								carbonLyricTypeface(c, ui.Text(c, l.Text).Direction(lyricDirection(l.Text)).FontSize(min(26, max(15, w*.023))).TextAlign(ui.Center).MaxLines(2).TextColor(ink), l.Text)
							})
							if b.Clicked() {
								pl.Seek(l.At)
							}
						} else {
							ui.Box(c.Key(i)).Height(28)
						}
					}
					side(cur-1, contextInk, incoming)
					if cur >= 0 {
						l := lines[cur]
						size := min(74, max(23, min(w*.052, h*.11)))
						panel := ui.Column(c.Key("current-line").Key(cur)).FillWidth().AlignItems(ui.Center).Gap(3).ZIndex(1)
						panel.Children(func() {
							glyphs := ui.Column(c.Key("current-glyphs")).AlignSelf(ui.Center).MinWidth(0).MaxWidthPercent(100)
							if allowed && inMotion {
								reveal := m.reveal
								glyphs.PaintMask(func(paint *ui.Painter, _ ui.Rect) (*ui.Bitmap, ui.Rect) {
									if m.epoch != epoch || m.index != cur {
										return nil, ui.Rect{}
									}
									media := pos + time.Duration(float64(max(0, paint.Now().Sub(now)))*rate)
									if next > cue && media >= next {
										media = next - time.Nanosecond
									}
									phase, running := carbonMaskAt(media, cue, next, lead, rate, reveal)
									if !running {
										return nil, ui.Rect{}
									}
									if media < next-time.Nanosecond || phase.phase == carbonIntoSolid {
										paint.AnimationFrameRate(carbonMaskFPS)
									}
									if atlas := carbonReadyMask.Load(); atlas != nil {
										return atlas, carbonDiagonalRegion(phase)
									}
									return nil, ui.Rect{}
								})
							}
							glyphs.Children(func() {
								if len(l.Words) > 0 && !c.Preferences().ReduceMotion {
									e := ui.RichText(c.Key("focus-words")).MaxWidthPercent(100).Direction(lyricDirection(l.Text)).TextAlign(ui.Center).
										MaxLines(3).FontSize(size).FontWeight(700).LineHeight(1.13).Label(l.Text)
									carbonLyricTypeface(c, e, l.Text)
									e.Children(func() {
										for i, word := range l.Words {
											frac := clamp01(float32(float64(pos-word.Start) / float64(max(50*time.Millisecond, word.End-word.Start))))
											ui.Text(c.Key(i), word.Text).TextColor(unsungInk.Mix(p.text, smoothWordRamp(frac)))
										}
									})
									if pl.Playing() && pl.Ready() && !pl.Loading() {
										moving, wait := lyricWordMotion(l.Words, pos, next, false)
										if moving {
											c.AnimationFrame()
										} else if wait > 0 {
											c.After(max(time.Millisecond, time.Duration(float64(wait)/max(.1, pl.Rate()))))
										}
									}
								} else {
									carbonLyricTypeface(c, ui.Text(c, l.Text).FontWeight(700).FontSize(size).TextColor(p.text).Direction(lyricDirection(l.Text)).MaxWidthPercent(100).TextAlign(ui.Center).MaxLines(3), l.Text)
								}
							})
							if l.Translation != "" {
								ui.Text(c, l.Translation).Direction(lyricDirection(l.Translation)).TextAlign(ui.Center).FillWidth().MaxLines(2).FontSize(min(20, size*.49)).TextColor(p.muted)
							}
						})
					}
					side(cur+1, contextInk, outgoing)
				})
			}
		}
		if mode != "" {
			a.carbonScreenStage(c.Key("alt-screen"), tr, art, mode, w, h, padding, reader)
		} else {
			a.carbonScreenArtwork = carbonScreenArt{}
			// Paint the existing Frost treatment behind the lyrics.
			ui.Box(c.Key("fullscreen-cover-bed")).Absolute().Start(0).End(0).Top(40).Bottom(78).
				PassThrough().AccessHidden(true).Children(func() {
				carbonCoverFrost(c, art, p.identity.nowPlaying, true)
				if backdrop(art) != nil && !c.Preferences().HighContrast && !c.Preferences().ReduceTransparency {
					ui.Box(c.Key("focus-art-shade")).Absolute().Top(0).Bottom(0).Start(0).End(0).
						Background(p.identity.nowPlaying.Alpha(.43)).PassThrough().AccessHidden(true)
				}
			})
			readW := w - 2*padding
			if wideArt {
				readW *= .57
			}
			ui.Column(c.Key("focus-reader")).ZIndex(2).Width(readW).AlignSelf(ui.Start).Grow(1).MinHeight(0).Children(func() {
				reader(c.Key("reader"), readW)
			})
		}

		wideVolume := w-2*padding >= 840
		ui.Column(c.Key("focus-controls")).ZIndex(2).AlignSelf(ui.Center).Width(min(460, max(190, w-2*padding))).Gap(4).Children(func() {
			ui.Row(c.Key("focus-time-rail")).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Box(c.Key("elapsed-cell")).Width(50).Shrink(0).Children(func() {
					a.carbonClock(c.Key("elapsed"), clock(pl.Position()), ui.Start)
				})
				a.scrubber(c.Key("focus-seek"), &a.npScrub, p.hairline, p.accent, 15, p.accent).Grow(1).MinWidth(0).FocusRing(true)
				ui.Box(c.Key("duration-cell")).Width(50).Shrink(0).Children(func() {
					a.carbonClock(c.Key("duration"), clock(pl.Duration()), ui.End)
				})
			})
			ui.Row(c.Key("focus-transport")).FillWidth().Center().Children(func() { a.transport(c, p.text, p.muted, p.accent, 22) })
			if !wideVolume {
				ui.Row(c.Key("focus-volume-row")).FillWidth().MinHeight(26).Center().Children(func() {
					a.volumeSlider(c.Key("focus-volume"), p.text, p.hairline, 105)
				})
			}
		})
		if wideVolume {
			ui.Row(c.Key("focus-volume-row")).Absolute().End(padding).Bottom(12).ZIndex(3).MinHeight(30).AlignItems(ui.Center).Children(func() {
				a.volumeSlider(c.Key("focus-volume"), p.text, p.hairline, 126)
			})
		}
	})
}

func carbonFocusSecondaryInk(active, muted, backdrop ui.Color, highContrast bool) (context, unsung ui.Color) {
	if highContrast {
		return active, muted
	}
	return active.Mix(backdrop, .39), active.Mix(backdrop, .51)
}
