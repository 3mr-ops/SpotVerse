package app

import (
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

// Kept in shared UI code so the actual settings row can be exercised
// through the rendering harness without a real Mac or a status item.
func (a *app) menuBarSettings(c *ui.Context, p palette) {
	title := l10n.T("Menu bar player")
	label := l10n.T("Show menu bar player")
	ui.Row(c).AlignItems(ui.Center).Gap(12).Margin(3, 0, 5, 0).Children(func() {
		identityIconAt(c, iconTaskbarPlayer, 24).TextColor(p.accent).Shrink(0)
		ui.Text(c, title).FontSize(25).FontWeight(750).TextColor(p.text).Grow(1).MinWidth(0)
	})
	ui.Column(c.Key("menu-bar-options")).FillWidth().MaxWidth(780).Padding(15).Radius(12).Background(p.hover).
		Border(1, p.hairline).Gap(8).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Text(c, label).TextColor(p.text).Grow(1).MinWidth(0)
			if ui.Switch(c.Key("menu-bar-player-enabled"), &a.settings.MiniTaskbar).Label(label).Changed() {
				a.changed()
			}
		})
		ui.Text(c, l10n.T("Use the macOS menu bar to control playback without opening SpotVerse.")).FontSize(13).TextColor(p.muted)
	})
}
