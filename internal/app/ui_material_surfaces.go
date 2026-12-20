package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

// Standard Material containers share roles, corners and tonal elevation,
// not a texture/backdrop. Their differences are layout, not extra effects.
func (a *app) materialContainer(c *ui.Context, e ui.Element, fill ui.Color, radius float32) ui.Element {
	p := a.pal
	edge := p.hairline
	if c.Preferences().HighContrast {
		fill, edge = p.bg, p.text
	}
	return e.Background(fill).Radius(radius).Border(1, edge)
}

func (a *app) materialDialogPanel(c *ui.Context, panel ui.Element) {
	p := a.pal
	if !a.materialTheme() || p.identity == nil {
		return
	}
	w, _ := c.Size()
	a.materialContainer(c, panel, p.identity.raised, max(28, p.identity.panelRadius)).
		Direction(c.Direction()).MaxWidth(max(120, w-28)).Padding(22)
}

func (a *app) materialSettingsStack(c *ui.Context) bool {
	w, _ := c.Size()
	return a.materialTheme() && w-a.sidebarSize()-2*pagePad < 690
}

// The home lead is made from the existing shortcuts; it cannot start
// another feed request, and retains their actions, ordering and resize.
func (a *app) materialHomeStart(c *ui.Context) {
	items := a.gridItems()
	if len(items) == 0 {
		return
	}
	p := a.pal
	if p.identity == nil {
		a.shortcutGridItems(c, items, a.shortcutColumns(c))
		return
	}
	panel := ui.Column(c.Key("material-home-start")).FillWidth().Padding(15, 18, 4, 18).Gap(12).Margin(0, 0, 14, 0)
	a.materialContainer(c, panel, p.sidebar, max(27, p.identity.panelRadius)).Children(func() {
		ui.Row(c.Key("material-home-kicker")).FillWidth().Gap(11).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(32, 32).Center().Radius(11).Background(p.identity.selected).PassThrough().Children(func() {
				identityIcon(c, iconHome).Size(16, 16).TextColor(p.identity.onSelected)
			})
			ui.Text(c, l10n.T("Your shortcuts")).FontSize(20).FontWeight(750).TextColor(p.text).MinWidth(0).Role(ui.RoleHeading).Level(2)
		})
		a.shortcutGridItems(c, items, a.shortcutColumns(c))
	})
}
