package app

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

var quickActionsMods = ui.Cmd | ui.Shift

type quickActionsState struct {
	open  bool
	query string
}

type quickAction struct {
	label string
	run   func()
}

func (a *app) quickActionMatches(query string) []quickAction {
	actions := []quickAction{
		{"Home", func() { a.goTo(route{page: pageHome}) }},
		{"Search", a.focusSearch},
		{"Settings", a.openSettings},
		{"Listening Console", func() { a.listeningConsole = true }},
	}
	if a.pl.Current() != nil {
		actions = append(actions,
			quickAction{"Now Playing", func() {
				if (!a.nowPlaying && a.materialExpandedDefault()) || a.npPane == paneQueue {
					a.npPane = a.defaultNowPlayingPane()
				}
				a.nowPlaying = true
			}},
			quickAction{"Queue", func() {
				a.nowPlaying = true
				a.npSongMenuOpen = false
				a.npPane = paneQueue
			}},
		)
	}
	query = strings.ToLower(strings.TrimSpace(query))
	return filterQuickActions(actions, query)
}

func filterQuickActions(actions []quickAction, query string) []quickAction {
	var matched []quickAction
	for _, action := range actions {
		if strings.Contains(strings.ToLower(l10n.T(action.label)), query) || strings.Contains(strings.ToLower(action.label), query) {
			matched = append(matched, action)
		}
	}
	return matched
}

func (a *app) quickActionsView(c *ui.Context) {
	state := &a.quickActions
	ui.DialogBase(c.Key("quick-actions"), &state.open, func(backdrop, panel ui.Element) {
		w, _ := c.Size()
		p := a.pal
		backdrop.Background(ui.RGBA(0, 0, 0, 0.38))
		panel.Width(min(450, max(0, w-32))).Direction(c.Direction()).Padding(18).Radius(16).Gap(8).
			Background(p.bg).Border(1, p.hairline)
		a.materialDialogPanel(c, panel)
		a.liquidDialogSurface(panel)
		title := l10n.T("Quick actions")
		ui.Text(c, title).FontSize(18).FontWeight(700)
		placeholder := l10n.T("Find an action")
		input := ui.TextInput(c.Key("query"), &state.query).Label(placeholder).Placeholder(placeholder).AutoFocus()
		matches := a.quickActionMatches(state.query)
		if !state.open {
			return
		}
		run := func(action quickAction) {
			state.open = false
			action.run()
		}
		if input.Submitted() && len(matches) > 0 {
			run(matches[0])
			return
		}
		if len(matches) == 0 {
			ui.Text(c, l10n.T("No matching actions")).TextColor(p.muted)
		}
		for _, action := range matches {
			if motionButton(c.Key(action.label), l10n.T(action.label)).Label(l10n.T(action.label)).Clicked() {
				run(action)
				return
			}
		}
	})
}
