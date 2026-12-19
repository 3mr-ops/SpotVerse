package app

import (
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/player"
	"vinyl/internal/spotify"
)

var trackMomentIcon = strokeIcon(`<path d="M6 4h12v17l-6-4-6 4z"/>`)

type trackMomentTarget struct {
	account, key string
	player       *player.Player
	track        *spotify.Track
	epoch        uint64
}

type trackMomentsState struct {
	open     bool
	target   trackMomentTarget
	path     string
	readOnly bool
	rows     []trackMoment
	atMS     int64
	label    string
	notice   string
}

func (a *app) trackMomentTarget(tr *spotify.Track) (trackMomentTarget, bool) {
	p := a.pl
	if !a.nowPlaying || a.profile == nil || p == nil || tr == nil || tr != p.Current() ||
		a.isRemote() || strings.TrimSpace(a.profile.UserID) == "" || p.TrackMomentDuration() <= 0 {
		return trackMomentTarget{}, false
	}
	key := trackMomentsKey(tr)
	if key == "" {
		return trackMomentTarget{}, false
	}
	return trackMomentTarget{account: a.profile.UserID, key: key, player: p, track: tr, epoch: p.LocalPlaybackEpoch()}, true
}

func (a *app) trackMomentsCurrent() bool {
	current, ok := a.trackMomentTarget(a.trackMoments.target.track)
	return ok && current == a.trackMoments.target
}

func (a *app) captureTrackMoment() {
	s := &a.trackMoments
	if !a.trackMomentsCurrent() {
		return
	}
	s.atMS = -1
	p := s.target.player
	if p.Ready() {
		at := p.SongPosition()
		if at >= 0 && at < p.TrackMomentDuration() && at < trackMomentMaximum {
			s.atMS = at.Milliseconds()
		}
	}
	s.notice = ""
}

func (a *app) openTrackMoments(tr *spotify.Track) {
	target, ok := a.trackMomentTarget(tr)
	if !ok {
		return
	}
	s := &a.trackMoments
	*s = trackMomentsState{open: true, target: target, atMS: -1}
	a.lyricsFind.open = false
	a.npSongMenuOpen = false
	a.sleepTimer.popup = false
	path, err := trackMomentsPath(target.account)
	if err == nil {
		s.path = path
		var data trackMomentFile
		data, err = readTrackMoments(path)
		if err == nil {
			s.rows = data.Tracks[target.key]
		}
	}
	a.captureTrackMoment()
	if err != nil {
		s.readOnly = true
		s.notice = "Could not read saved moments. Nothing was changed."
	}
}

func (a *app) saveTrackMoment() {
	s := &a.trackMoments
	if !s.open || s.readOnly || !a.trackMomentsCurrent() {
		return
	}
	at := s.atMS
	item := trackMoment{AtMS: at, Label: strings.TrimSpace(s.label)}
	if !validTrackMoment(item) || at >= s.target.player.TrackMomentDuration().Milliseconds() {
		s.notice = "Choose a playable time and a short label."
		return
	}
	data, err := updateTrackMoments(s.path, func(f *trackMomentFile) error { return f.add(s.target.key, item) })
	switch {
	case errors.Is(err, errTrackMomentDuplicate):
		s.rows = data.Tracks[s.target.key]
		s.notice = "A moment is already saved near this time."
	case errors.Is(err, errTrackMomentFull):
		s.notice = "Moment storage is full. Remove one before adding another."
	case err != nil:
		s.notice = "Could not save your moment. Nothing was changed."
	default:
		s.rows = data.Tracks[s.target.key]
		s.label = ""
		s.notice = "Moment saved"
	}
}

var errTrackMomentRemoved = errors.New("track moment has already been removed")

func (a *app) removeTrackMoment(item trackMoment) {
	s := &a.trackMoments
	if !s.open || s.readOnly || !a.trackMomentsCurrent() {
		return
	}
	data, err := updateTrackMoments(s.path, func(f *trackMomentFile) error {
		if !f.remove(s.target.key, item) {
			return errTrackMomentRemoved
		}
		return nil
	})
	switch {
	case errors.Is(err, errTrackMomentRemoved):
		s.rows = data.Tracks[s.target.key]
		s.notice = "That moment has already been removed."
	case err != nil:
		s.notice = "Could not remove your moment. Nothing was changed."
	default:
		s.rows = data.Tracks[s.target.key]
		s.notice = "Moment removed"
	}
}

func (a *app) jumpTrackMoment(item trackMoment) {
	s := &a.trackMoments
	if !s.open || !a.trackMomentsCurrent() || !slices.Contains(s.rows, item) {
		return
	}
	if s.target.player.SeekTrackMoment(s.target.epoch, s.target.track, time.Duration(item.AtMS)*time.Millisecond) {
		s.open = false
	} else {
		s.notice = "That time is unavailable in this playback."
	}
}

func (a *app) trackMomentsButton(c *ui.Context) {
	w, _ := c.Size()
	if w < 1000 || a.pl == nil {
		return
	} // Tight windows use the same Now Playing menu entry.
	tr := a.pl.Current()
	if _, ok := a.trackMomentTarget(tr); !ok {
		return
	}
	if iconButton(c.Key("track-moments"), trackMomentIcon, 17, white.Alpha(.86), l10n.T("Track Moments")).Clicked() {
		a.openTrackMoments(tr)
	}
}

func (a *app) trackMomentsView(c *ui.Context) {
	s := &a.trackMoments
	if !s.open || !a.trackMomentsCurrent() {
		if s.target.player != nil {
			*s = trackMomentsState{}
		}
		return
	}
	ui.DialogBase(c.Key("track-moments-dialog"), &s.open, func(backdrop, panel ui.Element) {
		p := a.pal
		w, h := c.Size()
		backdrop.Background(ui.RGBA(0, 0, 0, .50))
		panel.Direction(c.Direction()).Width(min(480, max(0, w-24))).MaxHeight(max(0, h-24)).Padding(14).
			Gap(8).Radius(16).Background(p.bg).Border(1, p.hairline).Label(l10n.T("Track Moments"))
		ui.Row(c.Key("head")).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, l10n.T("Track Moments")).Grow(1).MinWidth(0).FontSize(19).FontWeight(750)
			if motionButton(c.Key("close"), l10n.T("Close")).Clicked() {
				s.open = false
			}
		})
		if !s.open {
			return
		}
		metadataText(c.Key("track-title"), s.target.track.Name).FillWidth().MaxLines(2).FontSize(13).FontWeight(650)
		ui.Text(c, l10n.T("Saved on this device for your profile.")).FontSize(12).TextColor(p.muted)
		ui.Scroll(c.Key("body")).Shrink(1).MinHeight(0).Gap(7).Children(func() {
			if !s.readOnly {
				ui.Column(c.Key("editor")).FillWidth().Gap(6).Padding(8).Radius(8).Background(p.hover.Over(p.bg)).Children(func() {
					ui.Row(c.Key("capture")).FillWidth().Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
						if s.atMS >= 0 {
							ui.Text(c, l10n.T("Captured at")).FontSize(12).TextColor(p.muted)
							ui.Text(c, clock(time.Duration(s.atMS)*time.Millisecond)).Direction(ui.LeftToRight).FontSize(13).FontFeatures("tnum")
						}
						if motionButton(c.Key("recapture"), l10n.T("Use current time")).Disabled(!s.target.player.Ready()).Clicked() {
							a.captureTrackMoment()
						}
					})
					lbl := l10n.T("Moment label (optional)")
					label := ui.TextInput(c.Key("label"), &s.label).FillWidth().MaxLength(trackMomentLabelLimit).Label(lbl).
						Placeholder(lbl).AutoFocus()
					if (motionPrimaryButton(c.Key("add"), l10n.T("Save moment")).Disabled(s.atMS < 0).Clicked() || label.Submitted()) && s.atMS >= 0 {
						a.saveTrackMoment()
					}
				})
			}
			if s.notice != "" {
				ui.Text(c.Key("notice"), l10n.T(s.notice)).FontSize(12).TextColor(p.text)
			}
			if len(s.rows) == 0 && !s.readOnly {
				ui.Text(c, l10n.T("No saved moments for this track.")).FontSize(12).TextColor(p.muted)
			}
			for _, row := range s.rows {
				at := clock(time.Duration(row.AtMS) * time.Millisecond)
				ui.Row(c.Key(row.AtMS)).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
					jumpLabel := l10n.T("Jump to moment: ") + at
					jump := ui.ButtonBase(c.Key("jump")).Grow(1).MinWidth(0).MinHeight(36).Padding(7, 8).Radius(7).
						AlignItems(ui.Center).Gap(9).FocusRing(true).Label(jumpLabel)
					if jump.Hovered() {
						jump.Background(p.hover)
					}
					jump.Children(func() {
						ui.Text(c, at).Direction(ui.LeftToRight).FontFeatures("tnum").FontWeight(650).TextColor(p.text)
						if row.Label != "" {
							metadataText(c, row.Label).Grow(1).Basis(0).MinWidth(0).MaxLines(2).TextColor(p.text)
						}
					})
					if jump.Clicked() {
						a.jumpTrackMoment(row)
					}
					if iconButton(c.Key("remove"), iconX, 15, p.muted, l10n.T("Remove moment: ")+at).Disabled(s.readOnly).Clicked() {
						a.removeTrackMoment(row)
					}
				})
			}
		})
	})
}
