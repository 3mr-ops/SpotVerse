package app

import (
	_ "embed"
	"fmt"
	"log"
	"runtime"

	"github.com/egoist/mygo"

	"vinyl/internal/l10n"
)

// trayIcon keeps the Vynero mark readable at notification-area sizes.
//
//go:embed tray.png
var trayIcon []byte

// trayTemplateIcon is the black-and-transparent macOS menu bar variant.
//
//go:embed tray-template.png
var trayTemplateIcon []byte

func brandTrayArtwork(goos string) ([]byte, bool) {
	if goos == "darwin" {
		return trayTemplateIcon, true
	}
	return trayIcon, false
}

// newTray puts the app in the notification area, where it stays while its
// window is closed: a click shows the window, a right click the player's
// controls and a way to quit. It returns nil where there is none.
func (a *app) newTray() *mygo.Tray {
	name := l10n.T("Vynero")
	icon, template := brandTrayArtwork(runtime.GOOS)
	t, err := mygo.NewTray(mygo.TrayOptions{ID: "main", Icon: icon, IconIsTemplate: template, ToolTip: name})
	if err != nil {
		log.Printf("tray: %v", err)
		return nil
	}
	// The taskbar preview's buttons are drawn for the taskbar's mode.
	a.thumbDark = t.Dark()
	t.OnAppearanceChange(func() {
		a.thumbDark = t.Dark()
		a.redraw()
	})
	t.OnClick(a.showMain)
	t.OnRightClick(func() {
		run := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
			return func(*mygo.MenuItem, *mygo.Window) {
				fn()
				a.redraw()
			}
		}
		toggle := l10n.T("Play")
		if a.pl.Playing() {
			toggle = l10n.T("Pause")
		}
		items := []*mygo.MenuItem{
			{Label: fmt.Sprintf(l10n.T("Open %s"), name), Click: run(a.showMain)},
			{Label: l10n.T("Settings"), Click: run(a.openSettings)},
		}
		if a.pl.Current() != nil {
			items = append(items, mygo.Separator(),
				&mygo.MenuItem{Label: l10n.T("Previous"), Click: run(func() { a.pl.Prev() })},
				&mygo.MenuItem{Label: toggle, Click: run(func() { a.pl.TogglePlay() })},
				&mygo.MenuItem{Label: l10n.T("Next"), Click: run(func() { a.pl.Next() })},
			)
		}
		items = append(items, mygo.Separator())
		items = append(items, &mygo.MenuItem{Label: fmt.Sprintf(l10n.T("Quit %s [2]"), name), Click: run(mygo.App.Quit)})
		t.SetMenu(mygo.NewMenu(items))
		// Without a menu, a click reaches OnClick.
		defer t.SetMenu(nil)
		t.PopUpMenu()
	})
	return t
}
