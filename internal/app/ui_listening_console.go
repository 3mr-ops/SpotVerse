package app

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const consoleNextLimit = 3

// consoleUpcoming reads the current play order without shuffling it, fetching
// anything or guessing which context contributed a track.
func consoleUpcoming(queue []spotify.Track, order []int, at int) []spotify.Track {
	if at < 0 || at >= len(order) {
		return nil
	}
	var upcoming []spotify.Track
	for _, i := range order[at+1:] {
		if i >= 0 && i < len(queue) {
			upcoming = append(upcoming, queue[i])
			if len(upcoming) == consoleNextLimit {
				break
			}
		}
	}
	return upcoming
}

func (a *app) listeningConsoleView(c *ui.Context) {
	ui.DialogBase(c.Key("listening-console"), &a.listeningConsole, func(backdrop, panel ui.Element) {
		p := a.pal
		w, h := c.Size()
		backdrop.Background(ui.RGBA(0, 0, 0, .42))
		panel.Width(min(435, max(0, w-32))).MaxHeight(max(0, h-24)).Direction(c.Direction()).
			Padding(16).Radius(19).Gap(8).Background(p.bg).Border(1, p.hairline)
		a.liquidDialogSurface(panel)
		title := l10n.T("Listening Console")
		ui.Row(c.Key("head")).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			ui.Text(c, title).FontSize(18).FontWeight(750)
			if motionButton(c.Key("close"), l10n.T("Close")).AutoFocus().Clicked() {
				a.listeningConsole = false
			}
		})
		if !a.listeningConsole {
			return
		}
		ui.Scroll(c.Key("body")).Shrink(1).MinHeight(0).Gap(12).Children(func() {
			tr := a.pl.Current()
			if tr == nil {
				ui.Text(c, l10n.T("Nothing is playing")).TextColor(p.muted)
			} else {
				ui.Column(c.Key("current")).FillWidth().Padding(12).Radius(12).Gap(4).
					Background(p.accent.Alpha(.12).Over(p.bg)).Children(func() {
					ui.Text(c, l10n.T("Now Playing")).FontSize(11).FontWeight(650).TextColor(p.muted)
					ui.Text(c, tr.Name).FontSize(22).FontWeight(750).SingleLine()
					if name := tr.ArtistNames(); name != "" {
						ui.Text(c, name).FontSize(13).SingleLine().TextColor(p.muted)
					}
					if tr.ID != "" && motionButton(c.Key("share"), l10n.T("Copy link")).Clicked() {
						if err := copyText(tr.URL()); err != nil {
							a.toast = l10n.T("Could not copy link")
						} else {
							a.toast = l10n.T("Link copied")
						}
					}
				})
			}
			if !a.isRemote() {
				volume := a.volume
				label := l10n.T("Volume")
				ui.Row(c.Key("volume")).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Text(c, label).FontSize(13)
					slider := ui.Slider(c.Key("level"), &volume, 0, 1).Grow(1).MinWidth(0).Step(.01).Label(label)
					slider.HandleInput(a.scrollVolume)
					if slider.Changed() {
						a.setVolume(volume)
					}
					metadataText(c, fmt.Sprintf("%d%%", int(math.Round(100*a.volume)))).MinWidth(44)
				})
			}
			ui.Column(c.Key("sleep-timer")).FillWidth().Gap(5).Padding(10).Radius(10).
				Background(p.hover.Over(p.bg)).Children(func() {
				a.sleepTimerOptions(c, p.text, p.muted)
			})
			order, at := a.pl.PlayOrder()
			if upcoming := consoleUpcoming(a.pl.Queue(), order, at); len(upcoming) > 0 {
				header := l10n.T("Queue")
				if a.spotifyOwnsUpNext() {
					header = l10n.T("Spotify Connect queue")
				}
				ui.Column(c.Key("up-next")).FillWidth().Gap(4).Children(func() {
					ui.Text(c, header).FontSize(12).FontWeight(700).TextColor(p.muted)
					for i, track := range upcoming {
						ui.Row(c.Key(i)).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
							ui.Text(c, fmt.Sprintf("%d", i+1)).MinWidth(16).FontSize(12).TextColor(p.muted)
							ui.Text(c, track.Name).Grow(1).MinWidth(0).FontSize(13).SingleLine()
						})
					}
				})
			}
		})
	})
}
