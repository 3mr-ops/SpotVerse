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

// capsuleChange describes recorded time rather than grading someone for how
// much they listened. A week with no baseline never turns into a percentage.
func capsuleChange(recent, before capsuleWeek) string {
	switch {
	case recent.plays == 0 && before.plays == 0:
		return l10n.T("No plays recorded in these two weeks.")
	case recent.heard <= 0 && before.heard <= 0:
		return l10n.T("No listening time recorded in either week.")
	case before.heard <= 0:
		return l10n.T("No listening time recorded the week before.")
	case recent.heard <= 0:
		return l10n.T("No listening time recorded last week.")
	case recent.heard == before.heard:
		return l10n.T("Same listening time as the week before.")
	}
	amount, pattern := recent.heard-before.heard, "%s more than the week before"
	if amount < 0 {
		amount, pattern = -amount, "%s less than the week before"
	}
	elapsed := statsListened(amount)
	if amount < time.Second {
		elapsed = l10n.T("Less than 1 second")
	}
	return fmt.Sprintf(l10n.T(pattern), elapsed)
}

func (a *app) listeningCapsule(c *ui.Context, v *listeningStatsView, now time.Time, compact bool) {
	p := a.pal
	v.calculateCapsule(now)
	data := v.capsule
	ui.Column(c).FillWidth().MaxWidth(820).AlignSelf(ui.Start).Gap(13).Children(func() {
		if motionButton(c.Key("back"), l10n.T("Back to listening stats")).AlignSelf(ui.Start).Clicked() {
			v.capsuleOpen = false
			a.redraw()
		}
		ui.Column(c.Key("heading")).FillWidth().Gap(4).Children(func() {
			p.identityHeading(c, ui.Text(c.Key("title"), l10n.T("Listening Time Capsule")), 30, 740)
			metadataText(c.Key("scope"), l10n.T("Compare two full weeks of listening on this device.")).
				TextColor(p.muted).FontSize(13).MaxLines(3)
		})

		pad, gap := float32(23), float32(16)
		changeSize := float32(24)
		if compact {
			pad, gap, changeSize = 15, 12, 19
		}
		paper := ui.Column(c.Key("paper")).FillWidth().MinWidth(0).Padding(pad).Gap(gap).Radius(16)
		ruleColor := p.text.Alpha(.14)
		if c.Preferences().HighContrast {
			paper.Background(p.bg).Border(1, p.text)
			ruleColor = p.text
		} else {
			// A still tonal surface, not a second window backdrop or a draw loop.
			paper.Gradient(p.bg.Mix(p.accent, .08), p.bg.Mix(p.sidebar, .58), 125).Border(1, p.hairline)
		}
		paper.Children(func() {
			metadataText(c.Key("change"), capsuleChange(data.recent, data.before)).TextColor(p.text).
				FontSize(changeSize).FontWeight(710).LineHeight(1.16).MaxLines(4)
			ui.Divider(c.Key("change-rule")).Background(ruleColor)
			if compact {
				a.capsuleWeek(c.Key("recent"), l10n.T("Last full week"), data.recent, true, true)
				ui.Divider(c.Key("week-rule")).Background(ruleColor)
				a.capsuleWeek(c.Key("before"), l10n.T("Week before"), data.before, true, false)
			} else {
				ui.Grid(c.Key("periods")).Columns(2).FillWidth().Gap(32).AlignItems(ui.Start).Children(func() {
					a.capsuleWeek(c.Key("recent"), l10n.T("Last full week"), data.recent, false, true)
					a.capsuleWeek(c.Key("before"), l10n.T("Week before"), data.before, false, false)
				})
			}
			if tr := data.returned; tr.ID != "" {
				ui.Divider(c.Key("return-rule")).Background(ruleColor)
				a.capsuleReturn(c.Key("return"), tr)
			}
		})
	})
}

func (a *app) capsuleWeek(c *ui.Context, label string, week capsuleWeek, compact, recent bool) {
	p := a.pal
	size := float32(30)
	weight := 650
	if recent {
		size, weight = 38, 750
	}
	if compact {
		size -= 5
	}
	heard := max(0, week.heard)
	ui.Column(c).MinWidth(0).FillWidth().Gap(4).Children(func() {
		metadataText(c.Key("label"), label).TextColor(p.text).FontWeight(670).FontSize(14)
		metadataText(c.Key("dates"), statsDateCaption(week.dates)).TextColor(p.muted).
			FontSize(12).FontFeatures("tnum").MaxLines(2)
		metadataText(c.Key("time"), statsListened(heard)).FontSize(size).
			FontWeight(weight).FontFeatures("tnum").TextColor(p.text).MaxLines(2)
		metadataText(c.Key("count"), fmt.Sprintf("%s: %d", statsLabel("Track plays"), week.plays)).
			TextColor(p.muted).FontSize(13).MaxLines(2)
	})
}

func (a *app) capsuleReturn(c *ui.Context, track spotify.Track) {
	p := a.pal
	ui.Column(c).MinWidth(0).FillWidth().Gap(4).Children(func() {
		metadataText(c.Key("label"), l10n.T("Back in rotation")).TextColor(p.text.Mix(p.accent, .22)).
			FontSize(12).FontWeight(700).Tooltip(l10n.T("Played again after a week without a recorded play."))
		metadataText(c.Key("title"), track.Name).FontSize(18).FontWeight(690).MaxLines(2)
		if names := track.ArtistNames(); names != "" {
			metadataText(c.Key("artist"), names).TextColor(p.muted).FontSize(13).MaxLines(2)
		}
	})
}
