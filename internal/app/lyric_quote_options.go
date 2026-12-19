package app

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

const quoteWatermarkLimit = 24

const (
	quoteWatermarkBrand = iota
	quoteWatermarkOff
	quoteWatermarkCustom
)

type lyricQuotePalette struct {
	name                    string
	bg, ink, credit, accent ui.Color
}

var lyricQuotePalettes = []lyricQuotePalette{
	{name: "Style colors"},
	{"Vanilla & Merlot", ui.Hex("#FFF0D7"), ui.Hex("#351E24"), ui.Hex("#57323A"), ui.Hex("#94384C")},
	{"Petrol & Ice", ui.Hex("#101F37"), ui.Hex("#EAF8FF"), ui.Hex("#BDDAEF"), ui.Hex("#A7E9FF")},
	{"Carbon & Amber", ui.Hex("#251B16"), ui.Hex("#FFF2D6"), ui.Hex("#E7CBAB"), ui.Hex("#F6B654")},
	{"Rosewater", ui.Hex("#FCEBEE"), ui.Hex("#381E31"), ui.Hex("#553344"), ui.Hex("#98446A")},
}

var quoteAlbumPalette = len(lyricQuotePalettes)

var lyricQuoteFonts = []string{"Style type", "Clean sans", "Editorial serif", "Bold sans"}
var lyricQuoteAlignments = []string{"Style alignment", "Leading edge", "Centered", "Trailing edge"}

func paletteForQuoteAlbum(tint ui.Color) lyricQuotePalette {
	// Keep any source color readable, without needing a new image or artwork request.
	opaque := ui.RGB(tint.R, tint.G, tint.B)
	return lyricQuotePalette{"Album colors",
		ui.Hex("#10161E").Mix(opaque, .16),
		ui.Hex("#FFFFFF"),
		ui.Hex("#FFFFFF").Mix(opaque, .13),
		ui.Hex("#FFFFFF").Mix(opaque, .32),
	}
}

func (card lyricQuoteCard) resolvedStyle() lyricQuoteStyle {
	style := lyricQuoteStyles[card.style]
	var p lyricQuotePalette
	switch {
	case card.palette == quoteAlbumPalette && card.albumTint.A != 0:
		p = paletteForQuoteAlbum(card.albumTint)
	case card.palette > 0 && card.palette < len(lyricQuotePalettes):
		p = lyricQuotePalettes[card.palette]
	}
	if p.bg.A != 0 {
		style.bg, style.ink, style.credit, style.accent = p.bg, p.ink, p.credit, p.accent
	}
	switch card.typeface {
	case 1:
		style.font, style.weight = quoteFont, 650
	case 2:
		style.font, style.weight = "Georgia, Times New Roman, "+quoteFont, 700
	case 3:
		style.font, style.weight = quoteFont, 850
	}
	switch card.alignment {
	case 1:
		style.alignment = ui.Start
	case 2:
		style.alignment = ui.Center
	case 3:
		style.alignment = ui.End
	}
	return style
}

func (card lyricQuoteCard) watermarkText() string {
	if card.mark {
		return "SpotVerse"
	}
	return card.watermark
}

func validQuoteWatermark(text string) bool {
	return utf8.ValidString(text) && utf8.RuneCountInString(text) <= quoteWatermarkLimit &&
		!strings.ContainsFunc(text, func(r rune) bool {
			return unicode.IsControl(r) || r == '\u2028' || r == '\u2029' ||
				r >= '\u202A' && r <= '\u202E' || r >= '\u2066' && r <= '\u2069'
		})
}

func (a *app) lyricQuoteAlbumTint(pic string) ui.Color {
	if a.art == nil || pic == "" {
		return ui.Color{}
	}
	if a.art.original.source == pic {
		if cover := a.art.original.cover; cover != nil && !cover.failed && cover.tint.A != 0 {
			return cover.tint
		}
	}
	if cover := a.art.art[regularCoverRequest(pic, 640)+"#backdrop"]; cover != nil && !cover.failed {
		return cover.tint
	}
	return ui.Color{}
}

func quoteSelect(c *ui.Context, label string, current *int, raw []string) bool {
	names := make([]string, len(raw))
	for i, name := range raw {
		names[i] = l10n.T(name)
	}
	choice := names[min(max(0, *current), len(names)-1)]
	if ui.Select(c, &choice, names).Label(l10n.T(label)).FillWidth().Changed() {
		if i := slices.Index(names, choice); i >= 0 {
			*current = i
			return true
		}
	}
	return false
}

func (s *lyricQuoteState) customization(c *ui.Context, p palette, tint ui.Color) {
	if motionButton(c.Key("customize"), l10n.T("Customize card")).Expanded(s.customize).Clicked() {
		s.customize = !s.customize
	}
	if !s.customize {
		return
	}

	names := make([]string, len(lyricQuotePalettes), len(lyricQuotePalettes)+1)
	for i, p := range lyricQuotePalettes {
		names[i] = p.name
	}
	if tint.A != 0 {
		names = append(names, "Album colors")
	}
	if s.palette >= len(names) {
		s.palette, s.dirty = 0, true
	}
	if quoteSelect(c.Key("palette"), "Quote palette", &s.palette, names) {
		s.dirty = true
	}
	if quoteSelect(c.Key("alignment"), "Quote alignment", &s.alignment, lyricQuoteAlignments) {
		s.dirty = true
	}
	if quoteSelect(c.Key("type"), "Quote typography", &s.typeface, lyricQuoteFonts) {
		s.dirty = true
	}

	ui.Text(c, l10n.T("Quote watermark")).FontSize(12).TextColor(p.muted)
	ui.Row(c.Key("marks")).FillWidth().Wrap().Gap(5).Children(func() {
		for i, key := range []string{"SpotVerse", "No watermark", "Custom text"} {
			btn := motionButton(c.Key(i), l10n.T(key)).Role(ui.RoleRadio).Checked(s.watermarkMode == i)
			if s.watermarkMode == i {
				btn.Border(1, p.accent)
			}
			if btn.Clicked() {
				s.watermarkMode, s.dirty = i, true
			}
		}
	})
	if s.watermarkMode == quoteWatermarkCustom {
		label := l10n.T("Custom watermark (24 characters)")
		dir := c.Direction()
		if s.customWatermark != "" {
			dir = lyricDirection(s.customWatermark)
		}
		input := ui.TextInput(c.Key("custom-text"), &s.customWatermark).Direction(dir).
			Label(label).Placeholder(label).MaxLength(quoteWatermarkLimit).FillWidth()
		if input.Changed() {
			s.dirty = true
		}
	}
}
