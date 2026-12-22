package app

import (
	"fmt"
	"math"
	"strings"
	"unicode"

	"github.com/egoist/mygo"

	"vinyl/internal/l10n"
)

// menuBarPlayerState and the builder have no OS dependencies. Native Mac
// items are created only after the user enables the menu-bar player.
type menuBarPlayerState struct {
	hasTrack, playing bool
	title, artists    string
	volume            float64
}

type menuBarPlayerActions struct {
	open, settings, previous, toggle, next, quit func()
	setVolume                                    func(float64)
}

func menuBarText(text string) string {
	// The title lives inside the opened menu, never permanently on the
	// status bar. Strip control characters and bound an unusually long title.
	text = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, text)), " ")
	runes := []rune(text)
	if len(runes) > 62 {
		return string(runes[:61]) + "\u2026"
	}
	return text
}

func menuBarVolume(volume float64, direction int) float64 {
	// Match all other local controls: steps are five percentage points.
	if math.IsNaN(volume) {
		volume = 0
	}
	return min(1, max(0, (math.Round(volume*100)+float64(direction*volumeStepPoints))/100))
}

func menuBarPlayerItems(name string, s menuBarPlayerState, actions menuBarPlayerActions) []*mygo.MenuItem {
	run := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) {
			if fn != nil {
				fn()
			}
		}
	}
	percent := int(math.Round(menuBarVolume(s.volume, 0) * 100))
	volume := func(direction int) func() {
		return func() {
			if actions.setVolume != nil {
				actions.setVolume(menuBarVolume(s.volume, direction))
			}
		}
	}
	title := l10n.T("Not playing")
	if s.hasTrack {
		if v := menuBarText(s.title); v != "" {
			title = v
		} else {
			title = l10n.T("Now Playing")
		}
	}
	items := []*mygo.MenuItem{{Label: title, Disabled: true}}
	if s.hasTrack {
		if artist := menuBarText(s.artists); artist != "" {
			items = append(items, &mygo.MenuItem{Label: artist, Disabled: true})
		}
	}
	toggle := l10n.T("Play")
	if s.playing {
		toggle = l10n.T("Pause")
	}
	items = append(items, mygo.Separator(),
		&mygo.MenuItem{Label: l10n.T("Previous"), Disabled: !s.hasTrack, Click: run(actions.previous)},
		&mygo.MenuItem{Label: toggle, Disabled: !s.hasTrack, Click: run(actions.toggle)},
		&mygo.MenuItem{Label: l10n.T("Next"), Disabled: !s.hasTrack, Click: run(actions.next)},
		mygo.Separator(),
		&mygo.MenuItem{Label: fmt.Sprintf("%s \u00b7 %d%%", l10n.T("Volume"), percent), Disabled: true},
		&mygo.MenuItem{Label: l10n.T("Decrease volume"), Disabled: percent <= 0, Click: run(volume(-1))},
		&mygo.MenuItem{Label: l10n.T("Increase volume"), Disabled: percent >= 100, Click: run(volume(1))},
		mygo.Separator(),
		&mygo.MenuItem{Label: fmt.Sprintf(l10n.T("Open %s"), name), Click: run(actions.open)},
		&mygo.MenuItem{Label: l10n.T("Settings"), Click: run(actions.settings)},
		&mygo.MenuItem{Label: fmt.Sprintf(l10n.T("Quit %s [2]"), name), Click: run(actions.quit)},
	)
	return items
}
