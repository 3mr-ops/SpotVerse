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
	pl, p := a.pl, a.pal
	padding := min(100, w*.09)
	lines, _ := pl.Lyrics()
	ui.Column(c.Key("blackout-focus")).Fill().Background(p.identity.nowPlaying).Padding(12, padding, 8, padding).Gap(8).Children(func() {
		ui.Row(c.Key("focus-navigation")).FillWidth().AlignItems(ui.Center).Gap(8).
			Padding(0, max(0, c.TitleBar().Right-padding), 0, max(0, c.TitleBar().Left-padding)).Children(func() {
			carbonTitle(c, tr.Name, 14, p.muted).Grow(1).SingleLine()
			if a.carbonChoice(c.Key("exit"), l10n.T("Exit full screen"), false, ui.Color{}) {
				a.toggleLyricsFullScreen()
			}
		})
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
			ui.Column(c.Key("focus-lines")).Grow(1).MinHeight(0).FillWidth().Center().Gap(min(22, h*.025)).Padding(3, 0).Clip().Children(func() {
				side := func(i int, ink ui.Color) {
					if i >= 0 && i < len(lines) {
						l := lines[i]
						b := ui.ButtonBase(c.Key(i)).MaxWidthPercent(100).MinHeight(28).FocusRing(true).Radius(4).Center().Label(l.Text)
						if b.Hovered() {
							b.Background(p.hover)
						}
						b.Children(func() {
							ui.Text(c, l.Text).Direction(lyricDirection(l.Text)).FontSize(min(26, max(15, w*.023))).TextAlign(ui.Center).MaxLines(2).TextColor(ink)
						})
						if b.Clicked() {
							pl.Seek(l.At)
						}
					} else {
						ui.Box(c.Key(i)).Height(28)
					}
				}
				side(cur-1, p.muted)
				if cur >= 0 {
					l := lines[cur]
					size := min(74, max(23, min(w*.052, h*.11)))
					ui.Column(c.Key("current-line")).FillWidth().AlignItems(ui.Center).Gap(3).Children(func() {
						if len(l.Words) > 0 && !c.Preferences().ReduceMotion {
							e := ui.RichText(c.Key("focus-words")).FillWidth().Direction(lyricDirection(l.Text)).TextAlign(ui.Center).
								MaxLines(3).FontSize(size).FontWeight(700).LineHeight(1.13).Label(l.Text)
							carbonHeadlineTypeface(c, e, l.Text)
							e.Children(func() {
								for i, word := range l.Words {
									frac := clamp01(float32(float64(pos-word.Start) / float64(max(50*time.Millisecond, word.End-word.Start))))
									ui.Text(c.Key(i), word.Text).TextColor(p.text.Mix(p.muted, 1-smoothWordRamp(frac)))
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
							carbonTitle(c, l.Text, size, p.text).Direction(lyricDirection(l.Text)).FillWidth().TextAlign(ui.Center).MaxLines(3)
						}
						if l.Translation != "" {
							ui.Text(c, l.Translation).Direction(lyricDirection(l.Translation)).TextAlign(ui.Center).FillWidth().MaxLines(2).FontSize(min(20, size*.49)).TextColor(p.muted)
						}
					})
				}
				side(cur+1, p.muted)
			})
		}
		ui.Column(c.Key("focus-controls")).AlignSelf(ui.Center).Width(min(460, max(190, w*.49))).Gap(4).Children(func() {
			ui.Box(c.Key("focus-accent")).Size(6, 6).Radius(3).Background(p.accent).AlignSelf(ui.Center).PassThrough()
			a.carbonClock(c, clock(pl.Position()), ui.Center).AlignSelf(ui.Center)
			a.scrubber(c.Key("focus-seek"), &a.npScrub, p.hairline, p.accent, 15, p.accent).FillWidth().FocusRing(true)
			ui.Row(c.Key("focus-transport")).FillWidth().Center().Children(func() { a.transport(c, p.text, p.muted, p.accent, 22) })
		})
	})
}
