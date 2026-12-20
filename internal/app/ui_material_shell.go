package app

import (
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

const materialShellMinWidth = 1150
const materialNavigationHeight = 56

func (a *app) materialShell() bool {
	if a.sidebarViewport < materialShellMinWidth {
		return false
	}
	return a.materialTheme()
}

func (a *app) materialCommandBar(c *ui.Context) {
	p := a.pal
	top, _ := a.insets(c)
	inset := c.TitleBar()
	start, end := inset.Left, inset.Right
	if c.Direction() == ui.RightToLeft {
		start, end = end, start
	}
	// This is the only titlebar at wide Material sizes. Leave native window
	// buttons unobstructed; unused space in the band still drags the window.
	ui.Column(c.Key("material-command-bar")).Absolute().Top(0).Left(0).Right(0).
		Height(top).Background(p.identity.raised).DragWindow().Children(func() {
		row := ui.Row(c).Absolute().Top(0).Bottom(materialNavigationHeight).Start(start + 16).End(end + 16).
			AlignItems(ui.Center).Gap(8).DragWindow()
		row.Children(func() {
			backIcon, forwardIcon := navChevrons(c)
			if len(a.history) > 0 && iconButton(c.Key("back"), backIcon, 17, p.muted, l10n.T("Back")).Clicked() {
				a.back()
			}
			if len(a.forward) > 0 && iconButton(c.Key("forward"), forwardIcon, 17, p.muted, l10n.T("Forward")).Clicked() {
				a.goForward()
			}
			ui.Text(c, "SpotVerse").FontSize(15).FontWeight(700).TextColor(p.text).Margin(0, 6)
			field := ui.Row(c).Height(32).Grow(1).MinWidth(0).MaxWidth(620).PaddingX(13).Gap(8).
				Radius(16).AlignItems(ui.Center).Background(p.bg).Border(1, p.hairline)
			focused := c.Focused(a.searchBox)
			if focused {
				field.Border(1, p.accent)
			}
			field.Children(func() {
				identityIcon(c, iconSearch).Size(14, 14).TextColor(p.muted)
				a.sidebarSearchInput(c)
			})
			a.suggest(c, field, focused)
			ui.Box(c).Grow(1)
			a.updateBadge(c)
			ui.Box(c).Width(142).Children(func() { a.accountRow(c) })
			if iconButton(c.Key("material-settings"), iconSettings, 17, p.text, l10n.T("Settings")).Clicked() {
				a.openSettings()
			}
		})
		ui.Row(c.Key("material-navigation")).Absolute().Bottom(0).Start(0).End(0).
			Height(materialNavigationHeight).PaddingX(16).Gap(5).AlignItems(ui.Center).Children(func() {
			group := ui.Row(c.Key("material-destinations")).Height(44).Grow(1).MinWidth(0).Gap(4).Padding(3, 5).AlignItems(ui.Center)
			a.materialContainer(c, group, p.bg, 21).Children(func() {
				a.browseDestinations(c)
			})
			a.materialLibrary(c)
		})
	})
	ui.Divider(c).Absolute().Top(top - 1).Start(0).End(0).Background(p.hairline)
}

func (a *app) materialLibrary(c *ui.Context) {
	p := a.pal
	label := l10n.T("Your Library")
	trigger := ui.ButtonBase(c.Key("material-library")).Height(38).PaddingX(12).Gap(7).
		AlignItems(ui.Center).Radius(p.identity.navRadius).Label(label).Expanded(a.materialLibraryOpen)
	fill, ink := p.sidebar, p.text
	if a.materialLibraryOpen {
		fill, ink = p.identity.selected, p.identity.onSelected
	} else if trigger.Hovered() || trigger.FocusVisible() {
		fill = p.hover.Over(p.sidebar)
	}
	trigger.Background(fill).FocusRing(true)
	trigger.Children(func() {
		identityIcon(c, iconQueue).Size(16, 16).TextColor(ink)
		ui.Text(c, label).SingleLine().FontSize(12).FontWeight(600).TextColor(ink)
	})
	if trigger.Clicked() {
		a.accountOpen = false
		a.materialLibraryOpen = !a.materialLibraryOpen
	}
	trigger.PopoverMenu(a.sidebarMenu, a.frostedContextMenu())
	ui.PopoverBase(c.Key("material-library-drawer"), trigger, &a.materialLibraryOpen, func(panel ui.Element) {
		_, height := c.Size()
		panel.AttachTo(trigger, ui.AnchorBottomEnd, ui.AnchorTopEnd).Margin(7, 0, 0, 0).
			Width(338).Height(max(130, min(520, height-220))).Padding(13).Gap(8).
			Shadow(0, 10, 28, -5, p.bg.Alpha(.48)).Label(label)
		a.materialContainer(c, panel, p.sidebar, max(26, p.identity.panelRadius))
		if len(a.mine) > 0 || len(a.saved) > 0 || len(a.followed) > 0 {
			a.sidebarLibraryControls(c)
		}
		ui.Scroll(c.Key("material-library-scroll")).Grow(1).TrackScroll(&a.navScroll).Gap(4).Children(func() {
			a.sidebarRecentCollections(c)
			a.libraryGroups(c)
		})
	})
}
