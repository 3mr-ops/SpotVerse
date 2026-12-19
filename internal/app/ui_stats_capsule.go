package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

type capsuleWeek struct {
	dates statsDateRange
	plays int
	heard time.Duration
}

type capsuleCache struct {
	history        *listeningHistory
	weekStart      time.Time
	recent, before capsuleWeek
	returned       spotify.Track
}

func (v *listeningStatsView) calculateCapsule(now time.Time) {
	this, _ := statsPeriod(statsWeek, now, time.Time{}, time.Time{})
	if v.capsule.history == v.history && v.capsule.weekStart == this.from {
		return
	}
	recent := statsDateRange{this.from.AddDate(0, 0, -7), this.from}
	before := statsDateRange{recent.from.AddDate(0, 0, -7), recent.from}
	older := statsDateRange{before.from.AddDate(0, 0, -7), before.from}
	cv := capsuleCache{history: v.history, weekStart: this.from, recent: capsuleWeek{dates: recent}, before: capsuleWeek{dates: before}}
	if v.history == nil {
		v.capsule = cv
		return
	}
	type note struct {
		n     int
		at    time.Time
		track spotify.Track
	}
	tracks := make(map[string]note)
	skip := make(map[string]bool)
	seen := make(map[string]bool)
	for _, n := range v.history.plays {
		switch {
		case recent.contains(n.At):
			cv.recent.plays++
			cv.recent.heard += n.Heard
			if n.Track.ID == "" || strings.TrimSpace(n.Track.Name) == "" {
				continue
			}
			h := tracks[n.Track.ID]
			h.n++
			if n.At.After(h.at) {
				h.at, h.track = n.At, n.Track
			}
			tracks[n.Track.ID] = h
		case before.contains(n.At):
			cv.before.plays++
			cv.before.heard += n.Heard
			skip[n.Track.ID] = true
		case older.contains(n.At):
			seen[n.Track.ID] = true
		}
	}
	var best note
	for id, h := range tracks {
		if !seen[id] || skip[id] {
			continue
		}
		if h.n > best.n || (h.n == best.n && (h.at.After(best.at) || h.at.Equal(best.at) && id < best.track.ID)) {
			best = h
		}
	}
	cv.returned = best.track
	v.capsule = cv
}

func (a *app) listeningCapsule(c *ui.Context, v *listeningStatsView, now time.Time, compact bool) {
	p := a.pal
	v.calculateCapsule(now)
	data := v.capsule
	ui.Column(c).FillWidth().Gap(14).Children(func() {
		if motionButton(c.Key("back"), l10n.T("Back to listening stats")).Clicked() {
			v.capsuleOpen = false
			a.redraw()
		}
		a.heading(c, l10n.T("Listening Time Capsule"), "")
		ui.Text(c, l10n.T("Compare two full weeks of listening on this device.")).TextColor(p.muted).FontSize(13).MaxLines(3)
		cols := 2
		if compact {
			cols = 1
		}
		ui.Grid(c.Key("comparison")).Columns(cols).Gap(8).FillWidth().Children(func() {
			a.capsuleWeek(c.Key("recent"), l10n.T("Last full week"), data.recent, compact)
			a.capsuleWeek(c.Key("before"), l10n.T("Week before"), data.before, compact)
		})
		if data.recent.plays == 0 && data.before.plays == 0 {
			ui.Text(c, l10n.T("No plays recorded in these two weeks.")).TextColor(p.muted).FontSize(13)
		}
		if tr := data.returned; tr.ID != "" {
			ui.Column(c.Key("return")).FillWidth().Radius(10).Border(1, p.hairline).Padding(12).Gap(5).Children(func() {
				ui.Text(c, l10n.T("Back in rotation")).TextColor(p.accent.Mix(p.text, .35)).FontSize(12).FontWeight(700)
				metadataText(c, tr.Name).FontSize(21).FontWeight(730).MaxLines(2)
				if names := tr.ArtistNames(); names != "" {
					metadataText(c, names).TextColor(p.muted).FontSize(13).MaxLines(2)
				}
				ui.Text(c, l10n.T("Played again after a week without a recorded play.")).TextColor(p.muted).FontSize(12).MaxLines(3)
			})
		}
	})
}

func (a *app) capsuleWeek(c *ui.Context, label string, week capsuleWeek, compact bool) {
	p := a.pal
	ui.Column(c).MinWidth(0).FillWidth().Padding(12).Gap(5).Radius(10).Background(p.hover).Border(1, p.hairline).Children(func() {
		ui.Text(c, label).TextColor(p.text).FontWeight(680).FontSize(14)
		ui.Text(c, statsDateCaption(week.dates)).TextColor(p.muted).FontSize(12)
		metadataText(c, statsSummaryTime(week.heard, compact)).FontSize(21).FontWeight(720).TextColor(p.text)
		ui.Text(c, fmt.Sprintf("%s: %d", statsLabel("Track plays"), week.plays)).TextColor(p.muted).FontSize(12)
	})
}
