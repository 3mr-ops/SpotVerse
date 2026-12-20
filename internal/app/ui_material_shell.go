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
	// The native caption keeps its space and the blank top band still
	// drags the window. Only Material has these stacked tonal shelves.
	chrome := ui.Column(c.Key("material-command-bar")).Absolute().Top(0).Left(0).Right(0).
		Height(top).DragWindow()
	a.materialContainer(c, chrome, a.materialTone(materialRail), 0).Children(func() {
		row := ui.Row(c).Absolute().Top(0).Bottom(materialNavigationHeight).Start(start + 16).End(end + 16).
			AlignItems(ui.Center).Gap(8).DragWindow()
		row.Children(func() {
			backIcon, forwardIcon := navChevrons(c)
			if len(a.history) > 0 && iconButton(c.Key("back"), backIcon, 17, p.muted, l10n.T("Back")).FocusRing(true).Clicked() {
				a.back()
			}
			if len(a.forward) > 0 && iconButton(c.Key("forward"), forwardIcon, 17, p.muted, l10n.T("Forward")).FocusRing(true).Clicked() {
				a.goForward()
			}
			ui.Text(c, "SpotVerse").FontSize(15).FontWeight(750).TextColor(p.text).Margin(0, 6)
			field := ui.Row(c.Key("material-search")).Height(34).Grow(1).MinWidth(0).MaxWidth(620).PaddingX(13).Gap(8).
				AlignItems(ui.Center)
			a.materialContainer(c, field, a.materialTone(materialContainerHigh), 17)
			focused := c.Focused(a.searchBox)
			if focused {
				field.Border(1, p.accent)
			}
			field.Children(func() {
				identityIcon(c, iconSearch).Size(15, 15).TextColor(p.muted)
				a.sidebarSearchInput(c)
			})
			a.suggest(c, field, focused)
			ui.Box(c).Grow(1)
			a.updateBadge(c)
			ui.Box(c).Width(142).Children(func() { a.accountRow(c) })
			if iconButton(c.Key("material-settings"), iconSettings, 17, p.text, l10n.T("Settings")).FocusRing(true).Clicked() {
				a.openSettings()
			}
		})
		ui.Row(c.Key("material-navigation")).Absolute().Bottom(0).Start(0).End(0).
			Height(materialNavigationHeight).PaddingX(16).Gap(9).AlignItems(ui.Center).Children(func() {
			group := ui.Row(c.Key("material-destinations")).Height(44).Grow(1).MinWidth(0).
				Gap(4).Padding(3, 5).AlignItems(ui.Center).Role(ui.RoleNavigation)
			a.materialContainer(c, group, a.materialTone(materialContainerLow), 22).Children(func() {
				a.browseDestinations(c)
			})
			a.materialLibrary(c)
		})
	})
	if c.Preferences().HighContrast {
		ui.Divider(c).Absolute().Top(top - 1).Start(0).End(0).Background(p.text)
	}
}

func (a *app) materialLibrary(c *ui.Context) {
	p := a.pal
	label := l10n.T("Your Library")
	// Match the wide navigation buttons' vertical hit bounds.
	trigger := ui.ButtonBase(c.Key("material-library")).Height(38).PaddingX(14).Gap(7).
		AlignItems(ui.Center).Radius(19).Label(label).Expanded(a.materialLibraryOpen)
	fill, ink := a.materialTone(materialControl), p.text
	if a.materialLibraryOpen {
		fill, ink = p.identity.selected, p.identity.onSelected
	} else if trigger.Hovered() || trigger.FocusVisible() {
		fill = fill.Mix(ink, .09)
	}
	trigger.Background(fill).FocusRing(true)
	if c.Preferences().HighContrast {
		trigger.Border(1, ink)
	}
	trigger.Children(func() {
		identityIcon(c, iconQueue).Size(17, 17).TextColor(ink)
		ui.Text(c, label).SingleLine().FontSize(12).FontWeight(680).TextColor(ink)
	})
	if trigger.Clicked() {
		a.accountOpen = false
		a.materialLibraryOpen = !a.materialLibraryOpen
	}
	trigger.PopoverMenu(a.sidebarMenu, a.frostedContextMenu())
	ui.PopoverBase(c.Key("material-library-drawer"), trigger, &a.materialLibraryOpen, func(panel ui.Element) {
		_, height := c.Size()
		panel.AttachTo(trigger, ui.AnchorBottomEnd, ui.AnchorTopEnd).Margin(7, 0, 0, 0).
			Width(362).Height(max(130, min(520, height-220))).Padding(12).Gap(8).Label(label)
		if !c.Preferences().HighContrast {
			panel.Shadow(0, 10, 28, -5, p.bg.Alpha(.48))
		}
		a.materialContainer(c, panel, a.materialTone(materialContainerHigh), 28)
		ui.Row(c.Key("material-library-title")).MinHeight(26).AlignItems(ui.Center).Gap(8).PaddingX(5).Children(func() {
			identityIcon(c, iconQueue).Size(18, 18).TextColor(p.accent).Shrink(0)
			ui.Text(c, label).FontSize(19).FontWeight(720).TextColor(p.text).Role(ui.RoleHeading).Level(2)
		})
		if len(a.mine) > 0 || len(a.saved) > 0 || len(a.followed) > 0 {
			tools := ui.Column(c.Key("material-library-tools")).FillWidth().Padding(2, 4)
			a.materialContainer(c, tools, a.materialTone(materialContainerLow), 16).Children(func() {
				a.sidebarLibraryControls(c)
			})
		}
		ui.Scroll(c.Key("material-library-scroll")).Grow(1).MinHeight(0).TrackScroll(&a.navScroll).Gap(4).Children(func() {
			a.sidebarRecentCollections(c)
			a.libraryGroups(c)
		})
	})
}
