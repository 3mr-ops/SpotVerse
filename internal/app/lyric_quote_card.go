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
	font                    string
	weight                  int
}

var lyricQuoteStyles = []lyricQuoteStyle{
	{"Letterpress", ui.Hex("#F6EEE1"), ui.Hex("#2C2420"), ui.Hex("#563E37"), ui.Hex("#954636"), ui.Start, quoteFont, 480},
	{"Midnight Ink", ui.Hex("#11182E"), ui.Hex("#FFF8EC"), ui.Hex("#CDCFE6"), ui.Hex("#C0C9FF"), ui.Center, quoteFont, 480},
	{"Concert Poster", ui.Hex("#1B372E"), ui.Hex("#FCF7E5"), ui.Hex("#CAE8CC"), ui.Hex("#DAED95"), ui.End, quoteFont, 480},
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
func quoteArtwork(c *ui.Context, cover *ui.Bitmap, size, radius float32, matte, accent ui.Color) {
	if cover != nil {
		ui.Image(c, cover).Size(size, size).Shrink(0).Fit(ui.Contain).Radius(radius).
			Background(matte).Label(l10n.T("Album cover"))
		return
	}
	ui.Box(c).Size(size, size).Shrink(0).Radius(radius).Background(matte).Center().Children(func() {
		ui.Box(c).Size(size*.62, size*.62).Radius(size*.31).Border(1, accent.Alpha(.48)).
			Center().Children(func() {
			ui.Icon(c, iconNote).Size(size*.27, size*.27).TextColor(accent)
		})
	})
}

func drawLyricQuote(c *ui.Context, card lyricQuoteCard) bool {
	style := card.resolvedStyle()
	dir := ui.LeftToRight
	if card.rtl {
		dir = ui.RightToLeft
	}
	c.Root().Background(style.bg)
	const padding, contentWidth, lineGap = 24, quoteWidth - 48, 7
	const artGap, beforeRule, afterRule = 15, 17, 15
	edge, creditWidth := float32(76), float32(contentWidth-76-artGap)
	titleSize, artistSize, quoteSize := float32(23), float32(14), float32(32)
	creditAlign := ui.Start
	if card.story {
		edge, creditWidth = 144, contentWidth
		titleSize, artistSize, quoteSize = 31, 16, 38
		creditAlign = ui.Center
	}
	measure := func(width float32, text, font string, size float32, weight int) (float32, float32) {
		return c.MeasureText(width, ui.Span{Text: text, Font: quoteFontFor(text, font), Size: size, Weight: weight})
	}
	var creditHeight float32
	for ; titleSize >= 14; titleSize, artistSize = titleSize-1, max(11.5, artistSize-.5) {
		tw, th := measure(creditWidth, card.title, quoteFont, titleSize, 750)
		aw, ah := measure(creditWidth, card.artist, quoteFont, artistSize, 500)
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
			w, h := measure(0, watermark, quoteFont, watermarkSize, 550)
			if w <= contentWidth {
				footerHeight = h + 13
				break
			}
		}
		if footerHeight == 0 {
			return false
		}
	}
	budget := float32(card.height()) - (2*padding + heroHeight + beforeRule + 1 + afterRule + footerHeight + 3)
	for ; quoteSize >= 14; quoteSize-- {
		used := float32(max(0, len(card.lines)-1)) * lineGap
		valid := true
		for _, line := range card.lines {
			w, h := measure(contentWidth, line, style.font, quoteSize, style.weight)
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

	ui.Column(c).Direction(dir).FillWidth().FillHeight().Padding(padding).Children(func() {
		var hero ui.Element
		if card.story {
			hero = ui.Column(c.Key("story-record")).FillWidth().Gap(artGap).AlignItems(ui.Center)
		} else {
			hero = ui.Row(c.Key("record")).FillWidth().Gap(artGap).AlignItems(ui.Center)
		}
		hero.Children(func() {
			quoteArtwork(c.Key("cover"), card.cover, edge, 6, style.bg.Mix(style.accent, .17), style.accent)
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
		ui.Row(c.Key("rule")).FillWidth().Children(func() {
			ui.Box(c.Key("accent")).Width(22).Height(1).Background(style.accent)
			ui.Box(c.Key("rest")).Grow(1).Height(1).Background(style.accent.Alpha(.34))
		})
		ui.Box(c.Key("quote-gap")).Height(afterRule)
		ui.Column(c.Key("excerpt")).FillWidth().Grow(1).MinHeight(0).Gap(lineGap).Justify(ui.Center).Children(func() {
			for i, line := range card.lines {
				ui.Text(c.Key(i), line).Direction(lyricDirection(line)).TextAlign(quoteTextAlign(line, style.alignment, dir)).
					FillWidth().Font(quoteFontFor(line, style.font)).FontSize(quoteSize).FontWeight(style.weight).TextColor(style.ink)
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
