package app

import (
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

// loadStats adds up the plays kept, for each span the stats page shows.
func (a *app) loadStats() {
	path := a.playsFile
	if path == "" {
		a.statsOf = make([]stats, len(statsSpans))
		return
	}
	go func() {
		plays, err := readPlays(path)
		if err != nil {
			log.Printf("plays: %v", err)
		}
		now := time.Now()
		of := make([]stats, len(statsSpans))
		recent := make([]stats, len(statsSpans))
		for i, span := range statsSpans {
			since := time.Time{}
			if span > 0 {
				since = now.Add(-span)
			}
			of[i] = tally(plays, since)
			recent[i] = tallyBy(plays, since, true)
		}
		a.post(func() { a.statsOf, a.statsRecent = of, recent })
	}()
}

// forgetPlays clears the stats kept, from the settings, once the listener
// says so: there is no getting them back.
func (a *app) forgetPlays() {
	path := a.playsFile
	go func() {
		// Message blocks until the listener answers, waiting on the main
		// thread.
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: a.win, Type: mygo.MessageWarning, Message: l10n.T("Clear listening stats?"),
			Detail:  l10n.T("Every play noted on this computer will be deleted. This cannot be undone."),
			Buttons: []string{l10n.T("Cancel"), l10n.T("Clear")}, CancelButton: 0, DestructiveButtons: []int{1},
		})
		if err != nil || res.Button != 1 {
			return
		}
		err = clearPlays(path)
		a.post(func() {
			a.statsOf, a.statsRecent = nil, nil
			if err != nil {
				log.Printf("plays: %v", err)
				a.toast = l10n.T("Could not clear them. Please try again later.")
				return
			}
			a.toast = l10n.T("Listening stats cleared")
		})
	}()
}

// listened says how long, as hours and minutes.
func listened(d time.Duration) string {
	h, m := int(d.Hours()), int(d.Minutes())%60
	if h == 0 {
		return fmt.Sprintf(l10n.T("%d min"), m)
	}
	return fmt.Sprintf(l10n.T("%d hr %d min"), h, m)
}

// statsPage shows what was played most here, over the last four weeks, six
// months or all time: how long, the artists, the albums, and the songs,
// which play from there as any list does.
func (a *app) statsPage(c *ui.Context) {
	p := a.pal
	var s stats
	items := a.statsOf
	if a.statsSort == 1 && a.statsRecent != nil {
		items = a.statsRecent
	}
	if a.statsSpan < len(items) {
		s = items[a.statsSpan]
	}
	artistsLabel, albumsLabel, songsLabel := l10n.T("Top artists"), l10n.T("Top albums"), l10n.T("Top songs")
	if a.statsSort == 1 {
		artistsLabel, albumsLabel, songsLabel = l10n.T("Recent artists"), l10n.T("Recent albums"), l10n.T("Recent songs")
	}
	header := func(c *ui.Context) {
		a.heading(c, l10n.T("Listening stats"), fmt.Sprintf(l10n.T("In %s"), appName))
		ui.Column(c).PaddingX(12).Margin(0, 0, 8, 0).Children(func() {
			ui.Row(c).Wrap().Gap(10).Children(func() {
				segmented(c.Key("span"), &a.statsSpan, l10n.T("Last 4 weeks"), l10n.T("Last 6 months"), l10n.T("All"))
				segmented(c.Key("stats-sort"), &a.statsSort, l10n.T("Most played"), l10n.T("Most recent"))
			})
			if s.plays == 0 {
				return
			}
			ui.Row(c).Gap(48).Margin(24, 0, 0, 0).Children(func() {
				for _, it := range [][2]string{{listened(s.heard), l10n.T("Time listened")}, {strconv.Itoa(s.plays), l10n.T("Plays")}} {
					ui.Column(c).Gap(4).Children(func() {
						ui.Text(c, it[0]).FontSize(26).FontWeight(700).FontFeatures("tnum").LetterSpacing(-0.4)
						ui.Text(c, it[1]).FontSize(12.5).TextColor(p.muted)
					})
				}
			})
			if len(s.artists) > 0 {
				a.section(c, artistsLabel)
				ui.Grid(c).Columns(a.columns(c, 200)).GapX(20).GapY(6).Children(func() {
					for i, ar := range s.artists {
						ui.Row(c.Key(ar.ID)).Gap(12).AlignItems(ui.Center).Height(32).Children(func() {
							ui.Textf(c, "%d", i+1).FontSize(13).FontFeatures("tnum").TextColor(p.faint).Width(20)
							if link(c.Key("name"), ar.Name, 14, p.text, p.accent).Clicked() {
								a.openArtist(ar.ID)
							}
						})
					}
				})
			}
			if len(s.albums) > 0 {
				a.section(c, albumsLabel)
				cols := a.columns(c, 150)
				ui.Grid(c).Columns(cols).GapX(20).GapY(28).Children(func() {
					for i := range s.albums[:min(len(s.albums), cols)] {
						a.playlistCard(c.Key(s.albums[i].ID), &s.albums[i])
					}
				})
			}
			a.section(c, songsLabel)
		})
	}
	if s.plays == 0 {
		top, bottom := a.insets(c)
		ui.Column(c).Grow(1).Padding(top+pageGap, pagePad, bottom, pagePad).Children(func() {
			header(c)
			if a.statsOf != nil {
				a.centered(c, fmt.Sprintf(l10n.T("From this version on, every song you listen to in %s for 30 seconds or more is noted on this computer; earlier listening was not kept. After a few days, your top songs, artists and albums will appear here"), appName), nil)
			}
		})
		return
	}
	a.trackRows(c, s.songs, true, header, nil, nil)
}
