package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

type iconPackChoice struct {
	id, label string
}

// Count only authored Photo roles; the picker never decodes an atlas just
// to decide whether to say Preview. Vector fallbacks are not Photo art.
var photoPackIsPartial = func() bool {
	for _, def := range iconRegistry {
		if !photoIconAuthored(def.id) {
			return true
		}
	}
	return false
}()

func iconPackChoices(s *settings) (options [8]iconPackChoice, selected int) {
	options = [8]iconPackChoice{
		{"", "Standard icons"},
		{"rounded", "Rounded symbols"},
		{"studio-line", "Studio Line"},
		{"instrument", "Mechanical"},
		{presscutIconPack, "Presscut"},
		{lensIconPack, "Lens"},
		{pinpointIconPack, "Dotted"},
		{photographicIconPack, "Photo"},
	}
	if s.AppTheme == dotMatrixTheme {
		options[0].label = "Theme icons"
	}
	if photoPackIsPartial {
		options[7].label = "Photo (preview)"
	}
	for i, entry := range options {
		options[i].label = l10n.T(entry.label)
		if s.IconPack == entry.id {
			selected = i
		}
	}
	return
}

func (a *app) iconPackControls(c *ui.Context, ink, noteInk ui.Color) {
	const pickerWidth = 180
	options, selected := iconPackChoices(&a.settings)
	var labels [len(options)]string
	for i, option := range options {
		labels[i] = option.label
	}
	choice := labels[selected]
	ui.Column(c).Width(pickerWidth).Gap(6).AlignItems(ui.End).Children(func() {
		if ui.Select(c.Key("icon-pack"), &choice, labels[:]).Label(l10n.T("Icon pack")).Width(pickerWidth).Changed() {
			for i, label := range labels {
				if label == choice && i != selected {
					a.settings.IconPack = options[i].id
					a.changed()
					break
				}
			}
		}
		pack := effectiveIconPack(&a.settings)
		iconPackSamples(c.Key("samples"), pack, ink)
		if pack == photographicIconPack && photoPackIsPartial {
			ui.Text(c, l10n.T("Some icons use the standard style.")).Width(pickerWidth).
				FontSize(11).TextAlign(ui.End).TextColor(noteInk)
		}
	})
}

// Real samples from the selected pack with the same accessibility fallback
// as its controls. This small strip is paint-only and never requests redraws.
func iconPackSamples(c *ui.Context, pack string, ink ui.Color) {
	const size = 18
	ui.Row(c).AlignItems(ui.Center).Gap(8).PassThrough().AccessHidden(true).Children(func() {
		for _, id := range [...]IconID{iconIDHome, iconIDPlay, iconIDVolume, iconIDMore} {
			renderAppIcon(c.Key(id), pack, id, iconUse{}, nil).
				Size(size, size).TextColor(ink).Shrink(0).PassThrough().AccessHidden(true)
		}
	})
}
