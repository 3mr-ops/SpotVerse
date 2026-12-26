//go:build darwin

package app

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

// A native menu-bar item is the Mac equivalent of the Windows taskbar
// widget. It has no overlay window or frame loop, and does not replace the
// optional notch player. Metadata is only shown when the menu is opened.
func (a *app) syncTaskbarWidget() {
	if a.quitting || !a.settings.MiniTaskbar {
		if a.tray != nil {
			a.tray.Destroy()
			a.tray = nil
		}
		return
	}
	if a.win == nil || a.pl == nil || a.tray != nil {
		return
	}
	t, err := mygo.NewTray(mygo.TrayOptions{ID: "player", Icon: trayTemplateIcon, IconIsTemplate: true, ToolTip: appName})
	if err != nil {
		log.Printf("menu bar player: %v", err)
		return
	}
	a.tray = t
	open := func() {
		if a.quitting || a.tray != t || a.pl == nil {
			return
		}
		track := a.pl.Current()
		state := menuBarPlayerState{hasTrack: track != nil, playing: a.pl.Playing(), volume: a.volume}
		if track != nil {
			state.title, state.artists = track.Name, track.ArtistNames()
		}
		redraw := func(fn func()) func() { return func() { fn(); a.redraw() } }
		items := menuBarPlayerItems(appName, state, menuBarPlayerActions{
			open: a.showMain, settings: a.openTaskbarSettings,
			previous: redraw(a.pl.Prev), toggle: redraw(a.pl.TogglePlay), next: redraw(a.pl.Next),
			setVolume: func(v float64) { a.setVolume(v); a.redraw() },
			quit:      mygo.App.Quit,
		})
		t.SetMenu(mygo.NewMenu(items))
		defer t.SetMenu(nil)
		t.PopUpMenu()
	}
	t.OnClick(open)
	t.OnRightClick(open)
}

func (a *app) taskbarSettingsPage(c *ui.Context, p palette) {
	a.menuBarSettings(c, p)
	if a.settings.MiniTaskbar && a.win != nil && a.tray == nil {
		ui.Text(c, l10n.T("Menu bar player could not start.")).FontSize(13).TextColor(p.text).Margin(10, 0)
	}
}
