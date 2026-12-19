package app

import (
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

// Only constructed while requested: small, static color/shape samples, not live page previews.
func (a *app) themeComparison(c *ui.Context) {
	ui.Row(c).FillWidth().Wrap().Gap(8).Padding(6, 12, 12, 12).Children(func() {
		for _, t := range appThemes {
			a.themeSample(c.Key(t.id), t)
		}
	})
}

func (a *app) themeSample(c *ui.Context, t appColorTheme) {
	p := t.colors()
	radius, chipRadius := float32(9), float32(5)
	surface := p.sidebar
	if identity := p.identity; identity != nil {
		radius, chipRadius = identity.cardRadius, identity.chipRadius
		surface = identity.raised
	}
	ui.Column(c).Basis(124).MinWidth(112).Grow(1).Gap(5).Padding(7).Radius(8).Border(1, a.pal.hairline).Children(func() {
		ui.Text(c, l10n.T(t.name)).TextColor(a.pal.text).FontSize(11).FontWeight(650).SingleLine().MinWidth(0)
		ui.Row(c.Key("sample")).FillWidth().Height(28).Gap(5).Padding(4).AlignItems(ui.Center).Background(p.bg).Radius(radius).Border(1, p.hairline).Children(func() {
			ui.Column(c.Key("surface")).Grow(1).FillHeight().Radius(chipRadius).Background(surface).Padding(4).Justify(ui.Center).Children(func() {
				ui.Column(c.Key("ink")).Width(22).Height(2).Radius(1).Background(p.text)
			})
			ui.Column(c.Key("accent")).Width(18).Height(14).Radius(chipRadius).Background(p.accent)
		})
	})
}
