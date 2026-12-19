package app

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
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
}

type lyricQuoteCard struct {
	lines                        []string
	title, artist, watermark     string
	palette, typeface, alignment int
	albumTint                    ui.Color
	style                        int
	story, mark, rtl             bool
}

type lyricQuoteStyle struct {
	name                    string
	bg, ink, credit, accent ui.Color
	alignment               ui.Align
	font                    string
	weight                  int
}

var lyricQuoteStyles = []lyricQuoteStyle{
	{"Letterpress", ui.Hex("#F6EEE1"), ui.Hex("#2C2420"), ui.Hex("#563E37"), ui.Hex("#954636"), ui.Start, "Georgia, Times New Roman, " + quoteFont, 700},
	{"Midnight Ink", ui.Hex("#11182E"), ui.Hex("#FFF8EC"), ui.Hex("#CDCFE6"), ui.Hex("#C0C9FF"), ui.Center, quoteFont, 700},
	{"Concert Poster", ui.Hex("#1B372E"), ui.Hex("#FCF7E5"), ui.Hex("#CAE8CC"), ui.Hex("#DAED95"), ui.End, quoteFont, 800},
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
	if strings.TrimSpace(card.title) == "" || strings.TrimSpace(card.artist) == "" {
		return nil, errQuoteMissingCredit
	}
	if !validQuoteWatermark(card.watermarkText()) {
		return nil, errQuoteDoesNotFit
	}
	if len(card.lines) == 0 || len(card.lines) > quoteLineLimit || card.style < 0 || card.style >= len(lyricQuoteStyles) {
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
		return quoteFont
	}
	return font
}

func drawLyricQuote(c *ui.Context, card lyricQuoteCard) bool {
	style := card.resolvedStyle()
	dir := ui.LeftToRight
	if card.rtl {
		dir = ui.RightToLeft
	}
	c.Root().Background(style.bg)
	const padding, contentWidth, lineGap = 30, quoteWidth - 60, 6
	credit := []string{card.title, card.artist}
	measure := func(text, font string, size float32, weight int) (float32, float32) {
		return c.MeasureText(contentWidth, ui.Span{Text: text, Font: quoteFontFor(text, font), Size: size, Weight: weight})
	}
	quoteSize := float32(32)
	if card.story {
		quoteSize = 36
	}
	if card.style == 2 {
		quoteSize += 3
	}
	titleSize, artistSize := float32(16), float32(13)
	var creditHeight float32
	for ; titleSize >= 10; titleSize, artistSize = titleSize-1, artistSize-.5 {
		tw, th := measure(credit[0], quoteFont, titleSize, 750)
		aw, ah := measure(credit[1], quoteFont, artistSize, 550)
		creditHeight = th + ah + 9
		if tw <= contentWidth+1 && aw <= contentWidth+1 && creditHeight <= 83 {
			break
		}
	}
	if titleSize < 10 {
		return false
	}
	// Leave room for the ornaments and credit, including when a long title wraps.
	headerHeight := float32(8)
	if card.style == 0 {
		_, headerHeight = measure("“", quoteFont, 28, 800)
	}
	watermark := card.watermarkText()
	watermarkSize := float32(11)
	if watermark != "" {
		for ; watermarkSize >= 9; watermarkSize -= .5 {
			w, h := c.MeasureText(0, ui.Span{Text: watermark, Font: quoteFont, Size: watermarkSize, Weight: 650})
			if w <= 220 {
				headerHeight = max(headerHeight, h)
				break
			}
		}
		if watermarkSize < 9 {
			return false
		}
	}
	// Count the actual ornament height; a Letterpress quotation mark is
	// much taller than the other styles' simple marks.
	budget := float32(card.height()) - (2*padding + 4*8 + 1 + 8 + headerHeight) - creditHeight
	for ; quoteSize >= 14; quoteSize-- {
		used := float32(len(card.lines)-1) * lineGap
		valid := true
		for _, line := range card.lines {
			w, h := measure(line, style.font, quoteSize, style.weight)
			valid = valid && w <= contentWidth+1
			used += h
		}
		if valid && used <= budget {
			break
		}
	}
	if quoteSize < 14 {
		return false
	}
	ui.Column(c).Direction(dir).FillWidth().FillHeight().Padding(padding).Gap(8).Children(func() {
		ui.Row(c.Key("top")).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
			if card.style == 0 {
				ui.Text(c, "“").Font(quoteFont).FontSize(28).FontWeight(800).TextColor(style.accent)
				ui.Box(c).Grow(1).Height(1).Background(style.accent.Alpha(.45))
			} else if card.style == 1 {
				ui.Box(c).Grow(1).Height(1).Background(style.accent.Alpha(.45))
				ui.Box(c).Size(8, 8).Radius(4).Background(style.accent)
				ui.Box(c).Grow(1).Height(1).Background(style.accent.Alpha(.45))
			} else {
				ui.Box(c).Size(38, 6).Radius(3).Background(style.accent)
				ui.Box(c).Size(16, 6).Radius(3).Background(style.accent.Alpha(.45))
			}
			if watermark != "" {
				ui.Text(c.Key("brand"), watermark).Direction(lyricDirection(watermark)).SingleLine().
					Font(quoteFont).FontSize(watermarkSize).FontWeight(650).TextColor(style.credit)
			}
		})
		clip := ui.Column(c.Key("excerpt")).FillWidth().Grow(1).MinHeight(0).Gap(lineGap)
		if card.style == 2 {
			clip.Justify(ui.End)
		} else {
			clip.Justify(ui.Center)
		}
		clip.Children(func() {
			for i, line := range card.lines {
				d := lyricDirection(line)
				align := style.alignment
				if align != ui.Center && d != dir {
					if align == ui.Start {
						align = ui.End
					} else {
						align = ui.Start
					}
				}
				ui.Text(c.Key(i), line).Direction(d).TextAlign(align).FillWidth().Font(quoteFontFor(line, style.font)).
					FontSize(quoteSize).FontWeight(style.weight).TextColor(style.ink)
			}
		})
		ui.Box(c.Key("credit-rule")).FillWidth().Height(1).Background(style.accent.Alpha(.55))
		put := func(key, text string, size float32, weight int) {
			if text == "" {
				return
			}
			d := lyricDirection(text)
			align := ui.Start
			if card.alignment > 0 || style.alignment == ui.Center {
				align = style.alignment
			}
			if align != ui.Center && d != dir {
				if align == ui.Start {
					align = ui.End
				} else {
					align = ui.Start
				}
			}
			ui.Text(c.Key(key), text).Direction(d).TextAlign(align).FillWidth().Font(quoteFont).FontSize(size).FontWeight(weight).TextColor(style.credit)
		}
		put("title", card.title, titleSize, 750)
		put("artist", card.artist, artistSize, 550)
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

func (a *app) exportLyricQuote(card lyricQuoteCard, save bool) {
	if a.quoteExporting || a.win == nil {
		return
	}
	a.quoteExporting = true
	win := a.win
	go func() {
		path := ""
		var err error
		if save {
			path, err = mygo.Dialog.Save(mygo.SaveDialogOptions{
				Parent: win, Title: l10n.T("Save quote PNG"), DefaultPath: "SpotVerse-lyric-quote.png",
				Filters: []mygo.FileFilter{{Name: "PNG", Extensions: []string{"png"}}},
			})
		}
		msg := ""
		if err == nil && (!save || path != "") {
			var data []byte
			data, err = lyricQuotePNG(card)
			if err == nil && save {
				if filepath.Ext(path) == "" {
					path += ".png"
				}
				if strings.EqualFold(filepath.Ext(path), ".png") {
					// Never overwrite, even after an extension was added.
					var f *os.File
					f, err = os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
					if err == nil {
						_, err = f.Write(data)
						if closeErr := f.Close(); err == nil {
							err = closeErr
						}
						if err != nil {
							_ = os.Remove(path)
						}
					}
				} else {
					err = errors.New("not a PNG path")
				}
				msg = "Quote saved"
			} else if err == nil {
				err = mygo.Clipboard.WriteImage(data)
				msg = "Quote image copied"
			}
		}
		if err != nil {
			if save {
				msg = "Could not save quote. Choose a new PNG filename."
			} else {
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
