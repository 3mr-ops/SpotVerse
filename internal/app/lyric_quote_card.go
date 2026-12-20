package app

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
)

const (
	quoteLineLimit = 4
	quoteRuneLimit = 160
	quotePageSize  = 5
	quoteWidth     = 360
)

const quoteFont = "Inter, IBM Plex Sans Arabic, system-ui"

type lyricQuoteState struct {
	open, story, customize, limitHit            bool
	first                                       *lyrics.Line
	songID                                      string
	total, page, style                          int
	palette, typeface, alignment, watermarkMode int
	customWatermark                             string
	selected                                    []int
	preview                                     *ui.Bitmap
	previewTitle, previewArtist                 string
	previewRTL, dirty                           bool
	previewTint                                 ui.Color
	previewCover                                *ui.Bitmap
}

type lyricQuoteCard struct {
	lines                        []string
	title, artist, watermark     string
	palette, typeface, alignment int
	albumTint                    ui.Color
	cover                        *ui.Bitmap
	style                        int
	story, mark, rtl             bool
}

type lyricQuoteStyle struct {
	name                    string
	bg, ink, credit, accent ui.Color
	alignment               ui.Align
}

var lyricQuoteStyles = []lyricQuoteStyle{
	{"Letterpress", ui.Hex("#F6EEE1"), ui.Hex("#2C2420"), ui.Hex("#563E37"), ui.Hex("#954636"), ui.Start},
	{"Midnight Ink", ui.Hex("#11182E"), ui.Hex("#FFF8EC"), ui.Hex("#CDCFE6"), ui.Hex("#C0C9FF"), ui.Center},
	{"Concert Poster", ui.Hex("#1B372E"), ui.Hex("#FCF7E5"), ui.Hex("#CAE8CC"), ui.Hex("#DAED95"), ui.End},
}

var errQuoteDoesNotFit = errors.New("lyric quote does not fit on the card")
var errQuoteMissingCredit = errors.New("lyric quote requires the track title and artist")

func quoteEligible(line string) bool {
	return strings.TrimSpace(line) != "" && !strings.ContainsAny(line, "\r\n") && utf8.ValidString(line) && utf8.RuneCountInString(line) <= quoteRuneLimit
}

func (s *lyricQuoteState) choose(lines []lyrics.Line, i int) bool {
	for pos, chosen := range s.selected {
		if chosen == i {
			s.selected = append(s.selected[:pos], s.selected[pos+1:]...)
			s.dirty, s.limitHit = true, false
			return true
		}
	}
	if i < 0 || i >= len(lines) || !quoteEligible(lines[i].Text) ||
		len(s.selected) == quoteLineLimit || len(s.selected)+1 >= s.total {
		s.limitHit = true
		return false
	}
	n := utf8.RuneCountInString(lines[i].Text)
	for _, chosen := range s.selected {
		n += utf8.RuneCountInString(lines[chosen].Text)
	}
	if n > quoteRuneLimit {
		s.limitHit = true
		return false
	}
	s.selected = append(s.selected, i)
	sort.Ints(s.selected)
	s.dirty, s.limitHit = true, false
	return true
}

func (card lyricQuoteCard) height() int {
	if card.story {
		return 640
	}
	return 360
}

// The same native text layout and type fit are used for static preview and export.
// Per-line direction preserves shaping and the original order of mixed-script excerpts.
func (card lyricQuoteCard) render(scale float32) (*image.RGBA, error) {
	return card.renderFrame(scale, false)
}

func (card lyricQuoteCard) renderFrame(scale float32, allowEmpty bool) (*image.RGBA, error) {
	if strings.TrimSpace(card.title) == "" || strings.TrimSpace(card.artist) == "" {
		return nil, errQuoteMissingCredit
	}
	if !validQuoteWatermark(card.watermarkText()) {
		return nil, errQuoteDoesNotFit
	}
	if (!allowEmpty && len(card.lines) == 0) || len(card.lines) > quoteLineLimit || card.style < 0 || card.style >= len(lyricQuoteStyles) {
		return nil, errQuoteDoesNotFit
	}
	n := 0
	for _, line := range card.lines {
		if !quoteEligible(line) {
			return nil, errQuoteDoesNotFit
		}
		n += utf8.RuneCountInString(line)
	}
	if n > quoteRuneLimit || len(card.title)+len(card.artist) > 1024 {
		return nil, errQuoteDoesNotFit
	}
	layoutOK := false
	img := ui.Render(func(c *ui.Context) { layoutOK = drawLyricQuote(c, card) }, quoteWidth, card.height(), scale)
	if !layoutOK {
		return nil, errQuoteDoesNotFit
	}
	return img, nil
}

func quoteFontFor(text, font string) string {
	if lyricDirection(text) == ui.RightToLeft {
		return "IBM Plex Sans Arabic, Inter, system-ui"
	}
	return font
}

func quoteTextAlign(text string, align ui.Align, dir ui.Direction) ui.Align {
	if lyricDirection(text) != dir {
		switch align {
		case ui.Start:
			return ui.End
		case ui.End:
			return ui.Start
		}
	}
	return align
}

// The art tile shows the entire image without cropping. The same renderer
// draws the preview and PNG; an offline/missing cover gets an original icon.
func quoteArtwork(c *ui.Context, cover *ui.Bitmap, size, radius float32, matte, accent ui.Color, composition bool) {
	if cover != nil {
		ui.Image(c, cover).Size(size, size).Shrink(0).Fit(ui.Contain).Radius(radius).
			Background(matte).Label(l10n.T("Album cover"))
		return
	}
	ui.Box(c).Size(size, size).Shrink(0).Radius(radius).Background(matte).Center().Children(func() {
		ui.Box(c).Size(size*.62, size*.62).Radius(size*.31).Border(1, accent.Alpha(.48)).
			Center().Children(func() {
			if composition {
				// Fixed graphic for the shared preview/export composition.
				ui.Icon(c, iconNote).Size(size*.27, size*.27).TextColor(accent)
			} else {
				identityIconAt(c, iconNote, size*.27).TextColor(accent)
			}
		})
	})
}

const (
	quoteLinerRuleGap    = 3
	quoteLinerRuleHeight = 1
	quotePosterInsetY    = 8
)

func quoteDivider(c *ui.Context, kind quoteTypeTreatment, style lyricQuoteStyle, mark string, height float32) {
	switch kind.composition {
	case quoteBookPage:
		ui.Row(c).FillWidth().Height(height).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c.Key("mark"), mark).Direction(ui.LeftToRight).Font(quoteSerifFamily).
				FontSize(min(28, height*.85)).FontWeight(400).TextColor(style.accent)
			ui.Box(c.Key("spine")).Grow(1).Height(1).Background(style.accent.Alpha(.38))
		})
	case quoteLinerGrid:
		ui.Row(c).FillWidth().Height(height).AlignItems(ui.Center).Gap(5).Children(func() {
			for i := 0; i < 3; i++ {
				ui.Box(c.Key(i)).Size(3, 3).Background(style.accent.Alpha(.8))
			}
			ui.Box(c.Key("rule")).Grow(1).Height(1).Background(style.accent.Alpha(.25))
		})
	case quotePoster:
		ui.Row(c).FillWidth().Height(height).Justify(ui.Center).Children(func() {
			ui.Box(c.Key("bar")).Size(52, 3).Radius(1.5).Background(style.accent)
		})
	}
}

func (t quoteTypeTreatment) backdrop(style lyricQuoteStyle) ui.Color {
	if t.composition != quotePoster {
		return style.bg
	}
	// The panel should read as paper stock, not an opaque panel whose tint
	// can lower contrast unpredictably with custom album colors.
	tinted := style.bg.Mix(style.accent, .06)
	if paletteContrast(style.ink, tinted) < 7 {
		return style.bg
	}
	return tinted
}

func drawLyricQuote(c *ui.Context, card lyricQuoteCard) bool {
	_ = registerQuoteTypefaces()
	style := card.resolvedStyle()
	kind := quoteTypeFor(card.typeface)
	dir := ui.LeftToRight
	if card.rtl {
		dir = ui.RightToLeft
	}
	c.Root().Background(style.bg)
	const padding, contentWidth = 24, quoteWidth - 48
	quoteAlign := kind.alignment(card.alignment, style.alignment)
	const artGap = 15
	beforeRule, afterRule := float32(14), float32(12)
	edge, creditWidth := float32(76), float32(contentWidth-76-artGap)
	titleSize, artistSize := float32(23), float32(14)
	creditAlign := ui.Start
	if card.story {
		edge, creditWidth = 144, contentWidth
		titleSize, artistSize = 31, 16
		creditAlign = ui.Center
	}
	measure := func(width float32, text, font string, size float32, weight int) (float32, float32) {
		return c.MeasureText(width, ui.Span{Text: text, Font: font, Size: size, Weight: weight})
	}
	var creditHeight float32
	for ; titleSize >= 14; titleSize, artistSize = titleSize-1, max(11.5, artistSize-.5) {
		tw, th := measure(creditWidth, card.title, quoteFontFor(card.title, quoteFont), titleSize, 750)
		aw, ah := measure(creditWidth, card.artist, quoteFontFor(card.artist, quoteFont), artistSize, 500)
		creditHeight = th + ah + 4
		if tw <= creditWidth+1 && aw <= creditWidth+1 && creditHeight <= 110 {
			break
		}
	}
	if titleSize < 14 {
		return false
	}
	heroHeight := max(edge, creditHeight)
	if card.story {
		heroHeight = edge + artGap + creditHeight
	}
	watermark := card.watermarkText()
	watermarkSize, footerHeight := float32(10.5), float32(0)
	if watermark != "" {
		for ; watermarkSize >= 8.5; watermarkSize -= .5 {
			w, h := measure(0, watermark, quoteFontFor(watermark, quoteFont), watermarkSize, 550)
			if w <= contentWidth {
				footerHeight = h + 13
				break
			}
		}
		if footerHeight == 0 {
			return false
		}
	}
	dividerHeight := float32(3)
	mark := ""
	if kind.composition == quoteBookPage {
		mark = "“"
		if dir == ui.RightToLeft {
			mark = "”"
		}
		_, dividerHeight = measure(contentWidth, mark, quoteSerifFamily, 28, 400)
	}
	inset, gap, lineRuleGap := kind.inset, kind.lineGap, float32(quoteLinerRuleGap)
	bodyPaddingY := float32(0)
	if kind.composition == quotePoster {
		bodyPaddingY = quotePosterInsetY
	}
	// Resolve font stacks once per paragraph. Native bidi and shaping handle
	// mixed runs in one layout instead of separating Arabic into fragments.
	var faces [quoteLineLimit]ui.Span
	for i, line := range card.lines {
		font, weight := kind.face(line)
		faces[i] = ui.Span{Text: line, Font: font, Weight: weight}
	}
	fit := func() float32 {
		bodyWidth := contentWidth - 2*inset
		budget := float32(card.height()) - (2*padding + heroHeight + beforeRule + dividerHeight + afterRule + footerHeight + 3 + 2*bodyPaddingY)
		minUsed := float32(max(0, len(card.lines)-1)) * gap
		if kind.composition == quoteLinerGrid {
			minUsed += float32(len(card.lines)) * (lineRuleGap + quoteLinerRuleHeight)
		}
		for size := kind.size(card.story); size >= 14; size-- {
			used := minUsed
			valid := true
			for _, span := range faces[:len(card.lines)] {
				span.Size = size
				w, h := c.MeasureText(bodyWidth, span)
				valid = valid && w <= bodyWidth+1
				used += h
			}
			if valid && used <= budget {
				return size
			}
		}
		return 0
	}
	quoteSize := fit()
	if quoteSize == 0 {
		// In a dense square, give space back to the exact lyrics before
		// rejecting an otherwise valid card. Credits never move or truncate.
		inset, bodyPaddingY, gap, lineRuleGap = 0, 0, 4, 1
		beforeRule, dividerHeight, afterRule = 12, min(dividerHeight, 15), 10
		quoteSize = fit()
	}
	if quoteSize < 14 {
		return false
	}

	ui.Column(c).Direction(dir).FillWidth().FillHeight().Padding(padding).Children(func() {
		var hero ui.Element
		if card.story {
			hero = ui.Column(c.Key("story-record")).FillWidth().Gap(artGap).AlignItems(ui.Center)
		} else {
			hero = ui.Row(c.Key("record")).FillWidth().Gap(artGap).AlignItems(ui.Center)
		}
		hero.Children(func() {
			quoteArtwork(c.Key("cover"), card.cover, edge, 6, style.bg.Mix(style.accent, .17), style.accent, true)
			identity := ui.Column(c.Key("credit")).MinWidth(0).Gap(4)
			if card.story {
				identity.FillWidth()
			} else {
				identity.Grow(1).Basis(0)
			}
			identity.Children(func() {
				put := func(key, text string, size float32, weight int, color ui.Color) {
					ui.Text(c.Key(key), text).FillWidth().Direction(lyricDirection(text)).
						TextAlign(quoteTextAlign(text, creditAlign, dir)).
						Font(quoteFontFor(text, quoteFont)).FontSize(size).FontWeight(weight).TextColor(color)
				}
				put("title", card.title, titleSize, 750, style.ink)
				put("artist", card.artist, artistSize, 500, style.credit)
			})
		})
		ui.Box(c.Key("head-gap")).Height(beforeRule)
		quoteDivider(c.Key("rule"), kind, style, mark, dividerHeight)
		ui.Box(c.Key("quote-gap")).Height(afterRule)
		body := ui.Column(c.Key("excerpt")).FillWidth().Grow(1).MinHeight(0).
			Padding(bodyPaddingY, inset).Gap(gap).Justify(ui.Center)
		if kind.composition == quotePoster && len(card.lines) > 0 {
			body.Background(kind.backdrop(style)).Radius(3)
		}
		body.Children(func() {
			for i, line := range card.lines {
				put := func(textCtx *ui.Context) {
					ui.Text(textCtx, line).Direction(lyricDirection(line)).
						TextAlign(quoteTextAlign(line, quoteAlign, dir)).
						FillWidth().Font(faces[i].Font).FontSize(quoteSize).FontWeight(faces[i].Weight).TextColor(style.ink)
				}
				if kind.composition != quoteLinerGrid {
					put(c.Key(i))
					continue
				}
				ui.Column(c.Key(i)).FillWidth().Gap(lineRuleGap).Children(func() {
					put(c.Key("lyric"))
					ui.Box(c.Key("baseline")).FillWidth().Height(quoteLinerRuleHeight).
						Background(style.accent.Alpha(.21))
				})
			}
		})
		if watermark != "" {
			ui.Box(c.Key("foot-gap")).Height(13)
			ui.Text(c.Key("brand"), watermark).FillWidth().Direction(lyricDirection(watermark)).
				TextAlign(quoteTextAlign(watermark, ui.End, dir)).Font(quoteFontFor(watermark, quoteFont)).
				FontSize(watermarkSize).FontWeight(550).TextColor(style.credit)
		}
	})
	return true
}
func lyricQuotePNG(card lyricQuoteCard) ([]byte, error) {
	img, err := card.render(3)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	err = png.Encode(&out, img)
	return out.Bytes(), err
}

// snapshotQuoteCover detaches at the largest size the PNG can show. It
// runs only on Copy/Save, on the UI thread, so the background encoder
// cannot race the live artwork cache or its mutable bitmap mip levels.
func snapshotQuoteCover(cover *ui.Bitmap) *ui.Bitmap {
	if cover == nil {
		return nil
	}
	w, h := cover.Size()
	if w <= 0 || h <= 0 {
		return nil
	}
	if edge := max(w, h); edge > 432 {
		w, h = max(1, w*432/edge), max(1, h*432/edge)
	}
	return ui.NewBitmap(ui.Render(func(c *ui.Context) {
		ui.Image(c, cover).Size(float32(w), float32(h)).Fit(ui.Contain)
	}, w, h, 1))
}
func (a *app) exportLyricQuote(card lyricQuoteCard, save bool) {
	if a.quoteExporting || a.win == nil {
		return
	}
	a.quoteExporting = true
	card.cover = snapshotQuoteCover(card.cover)
	win, title := a.win, l10n.T("Save quote PNG")
	go func() {
		var msg string
		if save {
			saved, err := saveLocalPNG(win, title, "SpotVerse-lyric-quote.png", func() ([]byte, error) {
				return lyricQuotePNG(card)
			})
			if err != nil {
				msg = "Could not save quote. Choose a new PNG filename."
			} else if saved {
				msg = "Quote saved"
			}
		} else {
			data, err := lyricQuotePNG(card)
			if err == nil {
				err = mygo.Clipboard.WriteImage(data)
			}
			msg = "Quote image copied"
			if err != nil {
				msg = "Could not copy quote image"
			}
		}
		a.post(func() {
			a.quoteExporting = false
			if msg != "" {
				a.toast = l10n.T(msg)
			}
		})
	}()
}
