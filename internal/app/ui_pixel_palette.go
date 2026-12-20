package app

import (
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

type pixelDeckPalette struct {
	id, name                                string
	bed, stage, well, ink, dim, line, plate ui.Color
}

var pixelDeckPalettes = [...]pixelDeckPalette{
	{"", "Ice Blue", ui.Hex("#070d17"), ui.Hex("#0a1422"), ui.Hex("#0e1e2d"), ui.Hex("#9ce9f3"), ui.Hex("#92bdcc"), ui.Hex("#396378"), ui.Hex("#c3e6fb")},
	{"acid", "Acid Lime", ui.Hex("#0c1102"), ui.Hex("#192500"), ui.Hex("#232d06"), ui.Hex("#dcff66"), ui.Hex("#bdca7c"), ui.Hex("#647523"), ui.Hex("#daff73")},
	{"redline", "Redline", ui.Hex("#14080b"), ui.Hex("#230b12"), ui.Hex("#2e1018"), ui.Hex("#ffc3b5"), ui.Hex("#d8a09d"), ui.Hex("#8d4148"), ui.Hex("#ff9c87")},
	{id: "cover", name: "Album colors"},
}

func pixelDeckColors(id string, tint ui.Color, highContrast bool) pixelDeckPalette {
	p := pixelDeckPalettes[0]
	for _, preset := range pixelDeckPalettes[1:] {
		if preset.id == id {
			p = preset
			break
		}
	}
	if p.id == "cover" {
		if tint.A == 0 {
			tint = pixelDeckPalettes[0].ink
		}
		tint = ui.RGB(tint.R, tint.G, tint.B)
		p.bed = ui.Hex("#090c13").Mix(tint, .065)
		p.stage = ui.Hex("#0c1421").Mix(tint, .10)
		p.well = ui.Hex("#111c2a").Mix(tint, .12)
		p.ink = white.Mix(tint, .29)
		p.dim = white.Mix(tint, .38)
		p.plate = white.Mix(tint, .50)
		p.line = p.well.Mix(p.ink, .38)
	}
	if highContrast {
		p.bed, p.stage, p.well = ui.Hex("#000000"), ui.Hex("#080808"), ui.Hex("#111111")
		p.ink, p.dim, p.line, p.plate = white, white, white, white
	}
	return p
}

func (a *app) pixelDeckColorPicker(c *ui.Context, palette pixelDeckPalette) {
	var choices [len(pixelDeckPalettes)]string
	for i, p := range pixelDeckPalettes {
		choices[i] = l10n.T(p.name)
	}
	selected := l10n.T(palette.name)
	ui.Row(c.Key("pixel-color")).AlignItems(ui.Center).Gap(5).Shrink(0).Children(func() {
		ui.Box(c).Size(8, 8).Background(palette.ink).PassThrough().AccessHidden(true)
		console := *ui.DarkTheme()
		console.Background, console.Surface = palette.well, palette.stage
		console.SurfaceHover = palette.stage.Mix(palette.ink, .12)
		console.SurfacePressed = palette.stage.Mix(palette.ink, .2)
		console.Text, console.TextMuted, console.Border = palette.ink, palette.dim, palette.line
		console.Accent, console.AccentText = palette.ink, palette.bed
		console.Font, console.Radius = quoteMono, 1
		console.IconPack = c.Theme().IconPack
		ui.Themed(c.Key("console"), &console).Background(ui.Transparent).Children(func() {
			choice := ui.Select(c.Key("palette"), &selected, choices[:]).Label(l10n.T("Pixel Deck color")).Width(136)
			if choice.Changed() {
				for i, text := range choices {
					if selected == text && a.settings.PixelDeckColor != pixelDeckPalettes[i].id {
						a.settings.PixelDeckColor = pixelDeckPalettes[i].id
						a.changed()
						break
					}
				}
			}
		})
	})
}
