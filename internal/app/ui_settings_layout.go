package app

import "github.com/egoist/mygo/ui"

type settingsCard struct {
	key       string
	fullWidth bool
	draw      func(half bool)
}

func (a *app) settingsContentWidth(c *ui.Context) float32 {
	w, _ := c.Size()
	if a.matrixSettingsStack(c) || a.carbonSettingsStack(c) {
		return w - a.sidebarSize() - 2*pagePad
	}
	if a.materialTheme() {
		if a.materialShell() {
			return w - 154 - 16 - 2*pagePad
		}
		if a.materialSettingsStack(c) {
			return w - a.sidebarSize() - 2*pagePad
		}
	}
	return w - a.sidebarSize() - 154 - 16 - 2*pagePad
}

func orderSettingsCards(cards []settingsCard, order ...string) []settingsCard {
	ordered := make([]settingsCard, 0, len(cards))
	for _, key := range order {
		for _, card := range cards {
			if card.key == key {
				ordered = append(ordered, card)
				break
			}
		}
	}
	for _, card := range cards {
		listed := false
		for _, key := range order {
			if card.key == key {
				listed = true
				break
			}
		}
		if !listed {
			ordered = append(ordered, card)
		}
	}
	return ordered
}

// settingsCards keeps a single aligned grid for all settings tabs. Pairs
// stack in the same reading order when the content area gets too narrow.
func settingsCards(c *ui.Context, width float32, cards []settingsCard) {
	for i := 0; i < len(cards); i++ {
		left := cards[i]
		if width >= settingsTwoColumnWidth && !left.fullWidth && i+1 < len(cards) && !cards[i+1].fullWidth {
			right := cards[i+1]
			ui.Row(c.Key("settings-columns-" + left.key)).Gap(14).AlignItems(ui.Start).Children(func() {
				for _, card := range []settingsCard{left, right} {
					ui.Column(c.Key(card.key)).Grow(1).Basis(0).MinWidth(0).Gap(8).Children(func() { card.draw(true) })
				}
			})
			i++
			continue
		}
		ui.Column(c.Key("settings-card-" + left.key)).FillWidth().MinWidth(0).Gap(8).Children(func() { left.draw(false) })
	}
}
