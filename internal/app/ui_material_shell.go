package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

const materialShellMinWidth = 1150

func (a *app) materialShell() bool {
	return a.sidebarViewport >= materialShellMinWidth && a.materialTheme()
}

func materialRailWidth(w float32) float32 {
	return min(236, max(202, w*.19))
}

// The wide shell keeps navigation in the leading rail. Only the single
// window/search/account row shares space with the native caption controls.
func (a *app) materialCommandBar(c *ui.Context) {
	p := a.pal
	top, _ := a.insets(c)
	inset := c.TitleBar()
	start, end := inset.Left, inset.Right
	if c.Direction() == ui.RightToLeft {
		start, end = end, start
	}
	chrome := ui.Column(c.Key("material-command-bar")).Absolute().Top(0).Left(0).Right(0).
		Height(top).DragWindow()
	a.materialContainer(c, chrome, a.materialTone(materialRail), 0).Children(func() {
		ui.Row(c).Absolute().Top(0).Bottom(0).Start(start + 16).End(end + 16).
			AlignItems(ui.Center).Gap(8).DragWindow().Children(func() {
			backIcon, forwardIcon := navChevrons(c)
			if len(a.history) > 0 && iconButton(c.Key("back"), backIcon, 17, p.muted, l10n.T("Back")).FocusRing(true).Clicked() {
				a.back()
			}
			if len(a.forward) > 0 && iconButton(c.Key("forward"), forwardIcon, 17, p.muted, l10n.T("Forward")).FocusRing(true).Clicked() {
				a.goForward()
			}
			brandMark(c.Key("brand-mark"), 24)
			ui.Text(c, l10n.T("Vynero")).FontSize(15).FontWeight(750).TextColor(p.text).Margin(0, 6)
			field := ui.Row(c.Key("material-search")).Height(34).Grow(1).MinWidth(0).MaxWidth(620).PaddingX(13).Gap(8).
				AlignItems(ui.Center)
			a.tour.anchor(tourSearch, field)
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
			if a.materialCompanionAvailable() {
				a.materialCompanionTrigger(c)
			}
			ui.Box(c).Width(142).Children(func() { a.accountRow(c) })
			if a.tour.anchor(tourSettings, iconButton(c.Key("material-settings"), iconSettings, 17, p.text, l10n.T("Settings")).FocusRing(true)).Clicked() {
				a.openSettings()
			}
		})
	})
}

// Real route and library controls remain mounted while the center changes
// route. A narrow window falls back to the existing collapsible sidebar.
func (a *app) materialDesktopRail(c *ui.Context) {
	top, bottom := a.insets(c)
	ui.Box(c.Key("material-desktop-rail")).Width(a.sidebarSize()).Shrink(0).Children(func() {
		panel := ui.Column(c.Key("material-rail-surface")).Absolute().Top(top+6).Bottom(bottom+4).
			Start(8).End(2).Padding(8, 8, 8, 8).Clip().Bind(&a.sidebarRailBox).PopoverMenu(a.sidebarMenu, a.frostedContextMenu())
		a.materialContainer(c, panel, a.materialTone(materialRail), 19).Children(func() {
			nav := ui.Scroll(c.Key("nav")).Grow(1).MinHeight(0).TrackScroll(&a.navScroll).Gap(4)
			a.collectionSidebarViewport = nav.Bounds()
			nav.Children(func() {
				ui.Column(c.Key("material-rail-navigation")).FillWidth().Gap(2).Role(ui.RoleNavigation).Children(func() {
					a.browseDestinations(c)
				})
				if a.sidebarHasLibrary() {
					a.sidebarLibraryControls(c)
				}
				a.libraryGroups(c)
			})
		})
	})
}
