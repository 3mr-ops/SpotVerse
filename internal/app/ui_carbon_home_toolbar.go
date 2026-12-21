package app

import (
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

var carbonHomeLayouts = [...]struct {
	id, label string
	mark      *ui.SVG
}{
	{"", "Blackout", iconDesk},
	{carbonGridHome, "Broadcast Grid", iconBrowse},
}

func (a *app) carbonHomeTool(c *ui.Context, label string, primary bool) ui.Element {
	p := a.pal
	bed := p.bg
	if primary {
		bed = p.identity.raised
	}
	line := p.hairline
	if c.Preferences().HighContrast {
		line = p.text
	}
	b := ui.ButtonBase(c).Row().AlignItems(ui.Center).Gap(7).Height(34).Padding(3, 10).
		Radius(8).FocusRing(true).Label(label).Background(bed).Border(1, line)
	if b.Hovered() || b.Pressed() {
		b.Background(p.identity.raised.Mix(p.accent, .10)).Border(1, p.accent)
	}
	return buttonPressMotion(b)
}

func (a *app) carbonHomeEditButton(c *ui.Context) {
	p := a.pal
	label := l10n.T("Edit Home")
	b := a.carbonHomeTool(c, label, true)
	b.Children(func() {
		identityIconAt(c.Key("pencil"), iconEdit, 14).TextColor(p.accent).Shrink(0).AccessHidden(true)
		ui.Text(c.Key("label"), label).FontSize(13).FontWeight(680).SingleLine().TextColor(p.text).AccessHidden(true)
	})
	if b.Clicked() {
		a.editHomeLayout()
	}
}

func (a *app) carbonHomePicker(c *ui.Context) {
	p := a.pal
	selected := 0
	if a.settings.CarbonHome == carbonGridHome {
		selected = 1
	}
	active := carbonHomeLayouts[selected]
	label := l10n.T("Home layout")
	name := l10n.T(active.label)
	b := a.carbonHomeTool(c, label, false).Description(name).Tooltip(label)
	b.Children(func() {
		identityIconAt(c.Key("layout-symbol"), active.mark, 14).TextColor(p.accent).Shrink(0).AccessHidden(true)
		ui.Text(c.Key("layout-name"), name).FontSize(13).FontWeight(650).SingleLine().TextColor(p.text).AccessHidden(true)
		identityIconAt(c.Key("down"), iconDown, 13).TextColor(p.muted).Shrink(0).AccessHidden(true)
	})
	opts := ui.PopoverMenuButtonOptions{At: ui.AnchorBottomEnd, Self: ui.AnchorTopEnd}
	if !c.Preferences().HighContrast {
		opts.Panel = func(panel ui.Element) {
			panel.MinWidth(176).Padding(5).Radius(10).Background(p.sidebar).Border(1, p.hairline)
		}
		opts.Item = func(row ui.Element) { row.Radius(6).MinHeight(34) }
	}
	b.PopoverMenuButton(func(m *ui.Menu) {
		for i, opt := range carbonHomeLayouts {
			if m.Item(l10n.T(opt.label)).Icon(a.menuIcon(opt.mark)).Radio(selected == i).Chosen() && selected != i {
				layout := a.homeLayoutState()
				if a.homeFacet != "" || layout.editing {
					return
				}
				a.settings.CarbonHome = opt.id
				layout.snap = true
				a.settings.save()
				c.DisableAnimations()
				a.redraw()
			}
		}
	}, opts)
}
