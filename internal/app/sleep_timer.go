package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/player"
)

const maxSleepTimer = 90 * time.Minute

var sleepTimerPresets = []int{15, 30, 45, 60, 90}
var sleepTimerIcon = strokeIcon(`<circle cx="12" cy="13" r="7"/><path d="M12 9v4l3 2M9 3h6M19 6l2 2"/>`)

type sleepPlaybackScope struct {
	player  *player.Player
	epoch   uint64
	account string
	owner   *connectState
	machine string
}

type sleepTimerState struct {
	deadline   time.Time
	scope      sleepPlaybackScope
	generation uint64
	alarm      *time.Timer
	popup      bool
}

func (a *app) sleepScope() (sleepPlaybackScope, bool) {
	p := a.pl
	if a.quitting || p == nil || p.Current() == nil || a.isRemote() {
		return sleepPlaybackScope{}, false
	}
	scope := sleepPlaybackScope{player: p, epoch: p.LocalPlaybackEpoch(), owner: a.connect}
	if a.profile != nil {
		scope.account = a.profile.UserID
	}
	if a.connect != nil && a.connect.ref != nil {
		scope.machine = a.connect.machine.ID
	}
	return scope, true
}

func (a *app) cancelSleepTimer() {
	s := &a.sleepTimer
	if s.alarm != nil {
		s.alarm.Stop()
		s.alarm = nil
	}
	s.generation++ // A wake or elapsed callback may already be on the main queue.
	s.deadline = time.Time{}
	s.scope = sleepPlaybackScope{}
}

func (a *app) startSleepTimer(now time.Time, duration time.Duration) bool {
	scope, local := a.sleepScope()
	if !local || !a.pl.Playing() || duration <= 0 || duration > maxSleepTimer {
		return false
	}
	a.cancelSleepTimer()
	s := &a.sleepTimer
	// A wall-clock deadline also includes sleep on clocks whose monotonic
	// component stops advancing. The platform resume event rechecks it.
	s.deadline, s.scope = now.Round(0).Add(duration), scope
	a.scheduleSleepTimer(now)
	return true
}

func (a *app) keepSleepTimer() bool {
	s := &a.sleepTimer
	if s.deadline.IsZero() {
		return false
	}
	if scope, local := a.sleepScope(); local && scope == s.scope {
		return true
	}
	a.cancelSleepTimer()
	return false
}

func (a *app) scheduleSleepTimer(now time.Time) {
	win := a.win
	if win == nil || a.sleepTimer.deadline.IsZero() {
		return
	}
	s := &a.sleepTimer
	if s.alarm != nil {
		s.alarm.Stop()
	}
	s.generation++
	gen := s.generation
	s.alarm = time.AfterFunc(max(0, s.deadline.Sub(now.Round(0))), func() {
		win.Update(func() {
			if a.sleepAlarmElapsed(gen, time.Now()) {
				a.redraw()
			}
		})
	})
}

func (a *app) sleepAlarmElapsed(generation uint64, now time.Time) bool {
	return a.sleepTimer.generation == generation && a.recheckSleepTimer(now)
}

// recheckSleepTimer runs on the main thread. A stopped alarm cannot affect
// a newer selection, a different player/account, or a transferred session.
func (a *app) recheckSleepTimer(now time.Time) bool {
	s := &a.sleepTimer
	if s.deadline.IsZero() {
		return false
	}
	if !a.keepSleepTimer() {
		return true
	}
	if now.Round(0).Before(s.deadline) {
		a.scheduleSleepTimer(now)
		return false
	}
	scope := s.scope
	a.cancelSleepTimer()
	if scope.player.PauseLocalAtSleepDeadline(scope.epoch) {
		a.toast = l10n.T("Sleep timer paused playback")
	}
	return true
}

// Only the visible controls request a countdown tick. An armed timer away
// from this view has just the single alarm and the platform resume hook.
func (a *app) sleepTimeLeft(c *ui.Context) string {
	if a.sleepTimer.deadline.IsZero() {
		return ""
	}
	d := max(0, a.sleepTimer.deadline.Sub(c.Now().Round(0)))
	seconds := int((d + time.Second - 1) / time.Second)
	if seconds > 0 {
		c.After(max(time.Millisecond, d-time.Duration(seconds-1)*time.Second))
	}
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}

func (a *app) sleepTimerOptions(c *ui.Context, ink, faint ui.Color) {
	ui.Text(c, l10n.T("Sleep timer")).FontSize(14).FontWeight(700).TextColor(ink)
	remaining := a.sleepTimeLeft(c)
	if remaining != "" {
		ui.Row(c.Key("active")).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(4).Wrap().Children(func() {
				ui.Text(c, l10n.T("Pauses in")).FontSize(12).TextColor(ink)
				ui.Text(c, remaining).Direction(ui.LeftToRight).FontSize(12).FontWeight(650).TextColor(ink).FontFeatures("tnum")
			})
			if motionButton(c.Key("cancel"), l10n.T("Cancel sleep timer")).Clicked() {
				a.cancelSleepTimer()
			}
		})
	} else {
		ui.Text(c, l10n.T("Pause playback on this device after…")).FontSize(12).TextColor(faint)
	}
	_, local := a.sleepScope()
	if !local || a.pl == nil || !a.pl.Playing() {
		if remaining == "" {
			ui.Text(c, l10n.T("Start local playback to set a timer.")).FontSize(12).TextColor(faint)
		}
		return
	}
	ui.Row(c.Key("presets")).FillWidth().Wrap().Gap(5).Children(func() {
		for _, minutes := range sleepTimerPresets {
			if motionButton(c.Key(minutes), l10n.Count("sleepMinutes", minutes)).Clicked() {
				a.startSleepTimer(c.Now(), time.Duration(minutes)*time.Minute)
			}
		}
	})
}

func (a *app) sleepTimerButton(c *ui.Context) {
	if _, local := a.sleepScope(); !local {
		a.sleepTimer.popup = false
		return
	}
	s := &a.sleepTimer
	trigger := ui.ButtonBase(c.Key("sleep-timer")).Height(33).PaddingX(6).Gap(3).AlignItems(ui.Center).
		Radius(8).FocusRing(true).Label(l10n.T("Sleep timer")).Expanded(s.popup)
	if trigger.Hovered() || s.popup {
		trigger.Background(white.Alpha(.12))
	}
	trigger.Children(func() {
		ui.Icon(c, sleepTimerIcon).Size(17, 17).TextColor(white.Alpha(.86))
		if remaining := a.sleepTimeLeft(c); remaining != "" {
			ui.Text(c, remaining).Direction(ui.LeftToRight).FontSize(11).FontWeight(650).TextColor(white).FontFeatures("tnum")
		}
	})
	if trigger.Clicked() {
		s.popup = !s.popup
	}
	if s.popup {
		p := popoverColors(a.pal.dark)
		w, _ := c.Size()
		ui.PopoverBase(c.Key("sleep-timer-popup"), trigger, &s.popup, func(panel ui.Element) {
			panel.AttachTo(trigger, ui.AnchorBottomEnd, ui.AnchorTopEnd).Margin(5, 0, 0, 0).Width(min(286, w-20)).
				Padding(12).Gap(7).Radius(14).Background(p.fill).Border(1, p.edge).
				Label(l10n.T("Sleep timer"))
			a.sleepTimerOptions(c, a.pal.text, a.pal.muted)
		})
	}
}

func (a *app) sleepTimerResume() {
	if win := a.win; win != nil {
		win.Update(func() {
			if a.recheckSleepTimer(time.Now()) {
				a.redraw()
			}
		})
	}
}
