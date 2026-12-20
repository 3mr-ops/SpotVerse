package app

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"golang.org/x/image/font/gofont/gomonobold"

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

const quoteMono = "SpotVerse Quote Mono, " + quoteFont

func init() {
	// This open font is already shipped by our x/image dependency; no OS
	// font or web download determines how an exported card looks.
	_ = ui.RegisterFont(gomonobold.TTF, "SpotVerse Quote Mono")
}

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

func (a *app) lyricQuoteCachedCover(pic string) *artwork {
	if a.art == nil || pic == "" {
		return nil
	}
	valid := func(art *artwork) bool { return art != nil && !art.failed && art.bmp != nil }
	if original := a.art.original; original.source == pic && valid(original.cover) {
		return original.cover
	}
	for _, size := range [...]int{640, 320, 240, 120, 48} {
		key := regularCoverRequest(pic, size)
		for _, suffix := range [...]string{"#backdrop", ""} {
			if art := a.art.art[key+suffix]; valid(art) {
				return art
			}
		}
	}
	return nil
}

func (s *lyricQuoteState) chooseTypography(c *ui.Context, p palette) {
	_ = registerQuoteTypefaces()
	ui.Text(c.Key("label"), l10n.T("Quote typography")).FontSize(12).TextColor(p.text).FontWeight(650)
	ui.Row(c.Key("options")).FillWidth().Gap(5).AlignItems(ui.Stretch).Children(func() {
		for i, treatment := range lyricQuoteFonts {
			label := l10n.T(treatment.name)
			btn := ui.ButtonBase(c.Key(i)).Column().Role(ui.RoleRadio).Label(label).Checked(s.typeface == i).
				Grow(1).Basis(0).MinWidth(0).MinHeight(70).Padding(5, 6).Gap(1).AlignItems(ui.Center).
				Justify(ui.Center).Radius(7).FocusRing(true).Background(p.sidebar).Border(1, p.hairline)
			if s.typeface == i {
				btn.Background(p.accent.Alpha(.12).Over(p.bg)).Border(1.3, p.accent)
			} else if btn.Hovered() {
				btn.Background(p.hover.Over(p.sidebar))
			}
			btn.Children(func() {
				sample := "Night"
				if c.Direction() == ui.RightToLeft {
					sample = "ضَوْء"
				}
				font, weight := treatment.face(sample)
				ui.Text(c.Key("specimen"), sample).Direction(lyricDirection(sample)).TextAlign(ui.Center).
					FillWidth().SingleLine().Font(font).FontSize(treatment.specimenSize).FontWeight(weight).TextColor(p.text)
				ui.Text(c.Key("name"), label).FillWidth().MaxLines(2).TextAlign(ui.Center).
					FontSize(11).FontWeight(620).TextColor(p.text)
			})
			if btn.Clicked() {
				s.typeface, s.dirty = i, true
			}
		}
	})
	ui.Text(c.Key("current-pair"), l10n.T(quoteTypeFor(s.typeface).description)).MaxLines(2).
		FontSize(11).TextColor(p.muted)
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
