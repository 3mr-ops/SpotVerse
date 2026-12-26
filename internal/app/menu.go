package app

import (
	"fmt"
	"runtime"

	"github.com/egoist/mygo"

	"vinyl/internal/l10n"
)

// syncDockMenu gives the Dock icon the player's controls (macOS), to pause
// without bringing up the window, saying 播放 or 暂停 as the player is.
// The Dock asks for no menu as it opens one, so it is set again whenever
// that changes.
func (a *app) syncDockMenu() {
	if runtime.GOOS != "darwin" {
		return
	}
	toggle := l10n.T("Play")
	if a.pl.Playing() {
		toggle = l10n.T("Pause")
	}
	idle := a.pl.Current() == nil
	sig := toggle + fmt.Sprint(idle, a.settings.DeskLyrics, a.settings.DeskLocked)
	if sig == a.dockSig {
		return
	}
	a.dockSig = sig
	run := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) {
			fn()
			a.redraw()
		}
	}
	mygo.App.Dock.SetMenu(mygo.NewMenu(append([]*mygo.MenuItem{
		{Label: toggle, Disabled: idle, Click: run(func() { a.pl.TogglePlay() })},
		{Label: l10n.T("Next"), Disabled: idle, Click: run(func() { a.pl.Next() })},
		{Label: l10n.T("Previous"), Disabled: idle, Click: run(func() { a.pl.Prev() })},
		mygo.Separator(),
	}, a.deskMenu(run)...)))
}

// deskMenu is the desktop lyrics' part of the Dock's menu and the
// notification area's: showing or hiding them and, locked, unlocking them,
// were the pointer to find no key on them.
func (a *app) deskMenu(run func(func()) func(*mygo.MenuItem, *mygo.Window)) []*mygo.MenuItem {
	if !deskHere {
		return nil
	}
	if !a.settings.DeskLyrics {
		return []*mygo.MenuItem{{Label: l10n.T("Show desktop lyrics"), Click: run(func() { a.setDesk(true) })}}
	}
	items := []*mygo.MenuItem{{Label: l10n.T("Hide desktop lyrics"), Click: run(func() { a.setDesk(false) })}}
	if !a.deskShown() {
		items = append([]*mygo.MenuItem{{Label: l10n.T("Show desktop lyrics"), Click: run(func() { a.setDesk(true) })}}, items...)
	}
	if a.settings.DeskLocked {
		items = append(items, &mygo.MenuItem{Label: l10n.T("Unlock desktop lyrics"), Click: run(func() { a.setDeskLocked(false) })})
	}
	return items
}

// setMenu gives the app its menu bar, localized and named as the app
// is, with the settings in the app menu and the player's controls in a
// menu of their own.
func (a *app) setMenu() {
	run := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) {
			fn()
			a.redraw()
		}
	}
	name := l10n.T("Vynero")
	showMain := &mygo.MenuItem{Label: name, Click: run(a.showMain)}
	if runtime.GOOS == "darwin" {
		showMain.Accelerator = "CmdOrCtrl+0"
	}
	appMenu := []*mygo.MenuItem{
		{Role: mygo.RoleAbout, Label: fmt.Sprintf(l10n.T("About %s"), name)},
		{Label: l10n.T("Check for Updates…"), Click: run(func() {
			a.openUpdateSettings()
			a.checkUpdate(true)
		})},
		mygo.Separator(),
		{Label: l10n.T("Settings…"), Accelerator: "CmdOrCtrl+,", Click: run(a.openSettings)},
		mygo.Separator(),
	}
	// Services and hiding are macOS's alone. Elsewhere MyGo leaves their
	// items out but keeps the separators around them, which then stack.
	if runtime.GOOS == "darwin" {
		appMenu = append(appMenu,
			&mygo.MenuItem{Role: mygo.RoleServices, Label: l10n.T("Services")},
			mygo.Separator(),
			&mygo.MenuItem{Role: mygo.RoleHide, Label: fmt.Sprintf(l10n.T("Hide %s"), name)},
			&mygo.MenuItem{Role: mygo.RoleHideOthers, Label: l10n.T("Hide Others")},
			&mygo.MenuItem{Role: mygo.RoleUnhide, Label: l10n.T("Show All")},
			mygo.Separator(),
		)
	}
	appMenu = append(appMenu, &mygo.MenuItem{Role: mygo.RoleQuit, Label: fmt.Sprintf(l10n.T("Quit %s"), name)})
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Label: name, Submenu: appMenu},
		{Label: l10n.T("File"), Submenu: []*mygo.MenuItem{
			{Label: l10n.T("New Playlist…"), Accelerator: "CmdOrCtrl+N", Click: run(func() {
				a.showMain()
				a.nowPlaying = false
				a.newPlaylist(nil)
			})},
		}},
		{Label: l10n.T("Edit"), Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleUndo, Label: l10n.T("Undo")},
			{Role: mygo.RoleRedo, Label: l10n.T("Redo")},
			mygo.Separator(),
			{Role: mygo.RoleCut, Label: l10n.T("Cut")},
			{Role: mygo.RoleCopy, Label: l10n.T("Copy")},
			{Role: mygo.RolePaste, Label: l10n.T("Paste")},
			{Role: mygo.RoleSelectAll, Label: l10n.T("Select All")},
		}},
		{Label: l10n.T("Controls"), Submenu: []*mygo.MenuItem{
			{Label: l10n.T("Play/Pause"), Click: run(func() { a.pl.TogglePlay() })},
			{Label: l10n.T("Next"), Accelerator: "CmdOrCtrl+Right", Click: run(func() { a.pl.Next() })},
			{Label: l10n.T("Previous"), Accelerator: "CmdOrCtrl+Left", Click: run(func() { a.pl.Prev() })},
			mygo.Separator(),
			{Label: l10n.T("Like/Unlike"), Accelerator: "CmdOrCtrl+D", Click: run(a.likeCurrent)},
			mygo.Separator(),
			{Label: l10n.T("Shuffle"), Click: run(func() { a.pl.ToggleShuffle() })},
			{Label: l10n.T("Cycle Repeat Mode"), Click: run(func() { a.pl.CycleRepeat() })},
			mygo.Separator(),
			{Label: l10n.T("Now Playing"), Accelerator: "CmdOrCtrl+L", Click: run(func() {
				a.showMain()
				a.nowPlaying = !a.nowPlaying && a.pl.Current() != nil
				if a.nowPlaying && a.materialExpandedDefault() {
					a.npPane = a.defaultNowPlayingPane()
				}
			})},
			{Label: l10n.T("Show/Hide desktop lyrics"), Disabled: !deskHere, Click: run(func() { a.toggleDesk() })},
		}},
		{Label: l10n.T("Window"), Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleMinimize, Label: l10n.T("Minimize")},
			{Role: mygo.RoleZoom, Label: l10n.T("Zoom")},
			{Role: mygo.RoleClose, Label: l10n.T("Close")},
			mygo.Separator(),
			showMain,
			{Role: mygo.RoleFront, Label: l10n.T("Bring All to Front")},
		}},
	}))
}
