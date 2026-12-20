package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

type iconPackChoice struct {
	id, label string
}

// Photo uses two asset tables. Count authored roles, not successful paint calls:
// the picker must not decode assets just to decide whether to say Preview.
// If another atlas is added, include its IDs here as well as in the resolver.
var photoPackIsPartial = func() bool {
	for _, def := range iconRegistry {
		if _, ok := photoTiles[def.mark]; ok {
			continue
		}
		if _, ok := photoTransportSlots[def.id]; !ok {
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
	use := iconUse{highContrast: c.Preferences().HighContrast}
	ui.Row(c).AlignItems(ui.Center).Gap(8).PassThrough().AccessHidden(true).Children(func() {
		for _, id := range [...]IconID{iconIDHome, iconIDPlay, iconIDVolume, iconIDMore} {
			r := resolveAppIcon(pack, id, use)
			if r.bitmap != nil {
				ui.Image(c.Key(id), r.bitmap).Fit(ui.Contain).Size(size, size).Shrink(0).PassThrough().AccessHidden(true)
			} else if r.svg != nil {
				ui.Icon(c.Key(id), r.svg).Size(size, size).TextColor(ink).Shrink(0).PassThrough().AccessHidden(true)
			}
		}
	})
}
