package app

import (
	"bytes"
	"image"
	"image/png"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

const receiptWidth, receiptHeight = 360, 432

var (
	receiptBed    = ui.Hex("#241A23")
	receiptPaper  = ui.Hex("#F9F4EC")
	receiptBottom = ui.Hex("#F0E7DF")
	receiptInk    = ui.Hex("#271E26")
	receiptSoft   = ui.Hex("#50444D")
	receiptAccent = ui.Hex("#651D3C")
	receiptRule   = ui.Hex("#A58994")
)

type receiptStyle uint8

const (
	receiptPaperStyle receiptStyle = iota
	receiptDarkStyle
)

type receiptCardRow struct{ position, name, credit, plays string }

// The renderer cannot receive a profile, Spotify entity, artwork or history
// event. Only an explicit ranking choice can add localized display rows.
type listeningReceipt struct {
	title, datesLabel, dates, timeLabel, heard, playsLabel, plays, scope string
	rankLabel, rankEmpty                                                 string
	rows                                                                 []receiptCardRow
	style                                                                receiptStyle
	rtl                                                                  bool
}

func (r listeningReceipt) height() int {
	if r.rankLabel == "" {
		return receiptHeight
	}
	return receiptHeight + 45 + max(1, len(r.rows))*35
}

func (r *listeningReceipt) withRanking(content receiptContent, limit int, ranking []receiptRankedRow) {
	if content == receiptTotals {
		return
	}
	r.rankLabel = l10n.T("Top tracks")
	if content == receiptArtists {
		r.rankLabel = l10n.T("Top artists")
	}
	r.rankEmpty = l10n.T("No ranked plays recorded for this period.")
	rank := func(n int) string {
		label := receiptPlayCount(n)
		if r.rtl {
			label = receiptArabicDigits(label)
		}
		return label
	}
	for i, entry := range ranking[:min(len(ranking), max(limit, 0))] {
		r.rows = append(r.rows, receiptCardRow{rank(i + 1), entry.name, entry.credit, rank(entry.plays)})
	}
}

func makeListeningReceipt(dates statsDateRange, heard time.Duration, plays int, rtl bool) listeningReceipt {
	values := listeningReceipt{
		title: l10n.T("Listening receipt"), datesLabel: statsLabel("Date range"), dates: statsDateCaption(dates),
		timeLabel: statsLabel("Time listened"), heard: statsListened(max(0, heard)),
		playsLabel: statsLabel("Track plays"), plays: receiptPlayCount(max(0, plays)),
		scope: l10n.T("Listening on this device"), rtl: rtl,
	}
	if l10n.Language() == l10n.LangAR {
		values.dates = receiptArabicDigits(values.dates)
		values.heard = receiptArabicDigits(values.heard)
		values.plays = receiptArabicDigits(values.plays)
	}
	return values
}

func receiptPlayCount(n int) string {
	s := strconv.Itoa(n)
	sep := ","
	if l10n.Language() == l10n.LangAR {
		sep = "٬"
	} else if l10n.Language() == l10n.LangIT {
		sep = "."
	}
	var out strings.Builder
	for i := range len(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			out.WriteString(sep)
		}
		out.WriteByte(s[i])
	}
	return out.String()
}

func receiptArabicDigits(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return '٠' + r - '0'
		}
		return r
	}, s)
}

func (r listeningReceipt) render(scale float32) *image.RGBA {
	return ui.Render(func(c *ui.Context) { drawListeningReceipt(c, r) }, receiptWidth, r.height(), scale)
}

func listeningReceiptPNG(r listeningReceipt) ([]byte, error) {
	var data bytes.Buffer
	err := png.Encode(&data, r.render(3))
	return data.Bytes(), err
}

type receiptTextLayout uint8

const (
	receiptSingleLine receiptTextLayout = iota
	receiptWrapped
	receiptTiming
	receiptDates
)

func receiptDisplayText(content string, layout receiptTextLayout) string {
	switch layout {
	case receiptTiming:
		runes := []rune(content)
		for i := 1; i+1 < len(runes); i++ {
			// Number and localized unit belong to one line in either
			// direction. Leave digit groups and the data string untouched.
			if runes[i] == ' ' && unicode.IsDigit(runes[i-1]) && unicode.IsLetter(runes[i+1]) {
				runes[i] = '\u00a0'
			}
		}
		return string(runes)
	case receiptDates:
		return receiptDateText(content, false)
	}
	return content
}

func receiptDateText(content string, twoLines bool) string {
	dash := "\u2013" // statsDateCaption's published range separator
	first, next, ok := strings.Cut(content, " "+dash+" ")
	if !ok {
		dash = "-"
		first, next, ok = strings.Cut(content, " "+dash+" ")
	}
	if !ok {
		return content
	}
	noBreak := func(s string) string { return strings.ReplaceAll(s, " ", "\u00a0") }
	gap := " "
	if twoLines {
		gap = "\n"
	}
	return noBreak(first) + gap + dash + "\u00a0" + noBreak(next)
}

// receiptText uses the same native measurement and bidi shaping for the
// preview and exported PNG. Large totals wrap instead of losing precision.
func receiptText(c *ui.Context, content string, dir ui.Direction, width, size, minSize float32, weight int, ink ui.Color, layout receiptTextLayout) {
	receiptTextFace(c, content, dir, width, size, minSize, weight, ink, layout, quoteFont)
}

func receiptTextFace(c *ui.Context, content string, dir ui.Direction, width, size, minSize float32, weight int, ink ui.Color, layout receiptTextLayout, family string) {
	display := receiptDisplayText(content, layout)
	wrap := layout != receiptSingleLine
	font := quoteFontFor(content, family)
	if layout == receiptDates {
		full, _ := c.MeasureText(0, ui.Span{Text: display, Font: font, Weight: weight, Size: size})
		if full > width-2 {
			display = receiptDateText(content, true)
		}
	}
	dateFirst, dateLast, splitDates := strings.Cut(display, "\n")
	for ; size > minSize; size-- {
		span := ui.Span{Text: display, Font: font, Weight: weight, Size: size}
		if splitDates {
			// The range break is intentional. Keep the two dates whole
			// rather than allowing emergency wraps in a date endpoint.
			span.Text = dateFirst
			first, _ := c.MeasureText(0, span)
			span.Text = dateLast
			last, _ := c.MeasureText(0, span)
			if max(first, last) <= width-2 {
				break
			}
			continue
		}
		full, one := c.MeasureText(0, span)
		if !wrap {
			if full <= width-2 {
				break
			}
			continue
		}
		used, h := c.MeasureText(width-2, span)
		if used <= width && h <= min(122, one*2+.5) {
			break
		}
	}
	textDir, align := lyricDirection(content), quoteTextAlign(content, ui.Start, dir)
	if strings.IndexFunc(content, unicode.IsLetter) < 0 {
		textDir, align = dir, ui.Start
	}
	text := ui.Text(c, display).Label(content).Direction(textDir).TextAlign(align).
		FillWidth().Font(font).FontSize(size).FontWeight(weight).TextColor(ink)
	if wrap {
		text.MaxLines(2)
	} else {
		text.SingleLine()
	}
}

func drawListeningReceipt(c *ui.Context, r listeningReceipt) {
	dir := ui.LeftToRight
	if r.rtl {
		dir = ui.RightToLeft
	}
	bed, paper, bottom := receiptBed, receiptPaper, receiptBottom
	ink, soft, accent, rule := receiptInk, receiptSoft, receiptAccent, receiptRule
	radius, titleFace := float32(8), quoteFont
	if r.style == receiptDarkStyle {
		bed, paper, bottom = ui.Hex("#0D0B13"), ui.Hex("#211829"), ui.Hex("#302337")
		ink, soft, accent, rule = ui.Hex("#F5EBFA"), ui.Hex("#C7B5D0"), ui.Hex("#FFD098"), ui.Hex("#9A6E91")
		radius, titleFace = 2, "Georgia, Times New Roman, serif"
	}
	c.Root().Background(bed)
	const pad, measureWidth = 26, 268
	const seamY = 239
	ticket := ui.Column(c.Key("receipt-paper")).Direction(dir).Absolute().Top(18).Left(20).Right(20).Bottom(18).
		Radius(radius).Background(paper)
	ticket.Draw(func(p *ui.Painter, b ui.Rect) {
		p.Clip(b, radius, func() {
			p.Fill(ui.Rect{X: b.X, Y: b.Y + seamY, W: b.W, H: b.H - seamY}, bottom, 0)
		})
	}).DrawOver(func(p *ui.Painter, b ui.Rect) {
		y := b.Y + seamY
		if r.style == receiptDarkStyle {
			// A clipped-edge night ticket with a fine double rule, no ink notches.
			for _, dy := range [...]float32{0, 3} {
				p.Fill(ui.Rect{X: b.X + 13, Y: y + dy, W: b.W - 26, H: .9}, rule, 0)
			}
			return
		}
		// A single press line with symmetric cut-outs, not a barcode or a
		// visual encoding of the listener's private data.
		for x := b.X + 13; x+3 <= b.X+b.W-13; x += 7 {
			p.Fill(ui.Rect{X: x, Y: y, W: 3, H: .9}, rule, 0)
		}
		for _, x := range [...]float32{b.X, b.X + b.W} {
			p.Fill(ui.Rect{X: x - 5, Y: y - 5, W: 10, H: 10}, bed, 5)
		}
	})
	ticket.Children(func() {
		placement := func(key string, top, height float32) ui.Element {
			return ui.Column(c.Key(key)).Absolute().Top(top).Start(pad).End(pad).Height(height)
		}
		placement("receipt-heading", 21, 40).Justify(ui.Center).Children(func() {
			receiptTextFace(c.Key("title"), r.title, dir, measureWidth, 18, 12, 700, ink, receiptWrapped, titleFace)
		})
		placement("receipt-hero", 68, 153).Gap(8).Justify(ui.Center).Children(func() {
			receiptText(c.Key("time-label"), r.timeLabel, dir, measureWidth, 14, 11, 620, soft, receiptSingleLine)
			receiptText(c.Key("time-value"), r.heard, dir, measureWidth, 54, 29, 780, accent, receiptTiming)
		})
		fact := func(key, label, value string, top, h, valueSize float32, layout receiptTextLayout) {
			placement(key, top, h).Children(func() {
				const labelWidth, gap = 81, 13
				const valueWidth = measureWidth - labelWidth - gap
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(gap).Children(func() {
					ui.Column(c.Key("label")).Width(labelWidth).Shrink(0).Children(func() {
						receiptText(c, label, dir, labelWidth, 12, 9.5, 610, soft, receiptWrapped)
					})
					ui.Column(c.Key("value")).Grow(1).Basis(0).MinWidth(0).Children(func() {
						receiptText(c, value, dir, valueWidth, valueSize, 10, 670, ink, layout)
					})
				})
			})
		}
		fact("receipt-period", r.datesLabel, r.dates, 258, 43, 16, receiptDates)
		fact("receipt-plays", r.playsLabel, r.plays, 308, 32, 24, receiptSingleLine)
		if r.rankLabel != "" {
			table := ui.Column(c.Key("receipt-ranks")).Absolute().Start(pad).End(pad).Top(353).Gap(0)
			table.Children(func() {
				ui.Row(c.Key("heading")).FillWidth().AlignItems(ui.Center).Gap(7).Height(28).
					BorderWidth(0, 0, 1, 0).BorderColor(rule).Children(func() {
					ui.Column(c).Grow(1).MinWidth(0).Children(func() {
						receiptTextFace(c, r.rankLabel, dir, 174, 13, 10, 720, ink, receiptSingleLine, titleFace)
					})
					ui.Column(c).Width(87).Shrink(0).Children(func() {
						receiptText(c, r.playsLabel, dir, 87, 11, 9.5, 600, soft, receiptSingleLine)
					})
				})
				if len(r.rows) == 0 {
					ui.Column(c.Key("no-plays")).Padding(10, 0).Children(func() {
						receiptText(c, r.rankEmpty, dir, measureWidth, 12, 10, 540, soft, receiptWrapped)
					})
				}
				for i, row := range r.rows {
					ui.Row(c.Key(i)).Height(35).FillWidth().AlignItems(ui.Center).Gap(7).Children(func() {
						ui.Column(c).Width(22).Shrink(0).Children(func() {
							receiptText(c, row.position, dir, 22, 10.5, 10, 620, accent, receiptSingleLine)
						})
						ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
							receiptText(c, row.name, dir, 165, 12, 9.5, 690, ink, receiptSingleLine)
							if row.credit != "" {
								receiptText(c, row.credit, dir, 165, 10, 9, 500, soft, receiptSingleLine)
							}
						})
						ui.Column(c).Width(67).Shrink(0).Children(func() {
							receiptText(c, row.plays, dir, 67, 12, 9.5, 680, accent, receiptSingleLine)
						})
					})
				}
			})
		}
		ui.Row(c.Key("receipt-signoff")).Absolute().Start(pad).End(pad).Bottom(20).Gap(9).AlignItems(ui.Center).Children(func() {
			ui.Column(c.Key("scope")).Grow(1).Basis(0).MinWidth(0).Children(func() {
				receiptText(c, r.scope, dir, 173, 11, 9.5, 570, soft, receiptSingleLine)
			})
			ui.Column(c.Key("credit")).Width(78).Shrink(0).Children(func() {
				// The existing attribution is quieter than the listener's totals.
				creditDir := ui.LeftToRight
				align := ui.End
				if dir != creditDir {
					align = ui.Start
				}
				ui.Text(c, "SpotVerse").Direction(creditDir).TextAlign(align).FillWidth().
					SingleLine().Font(quoteFont).FontSize(11).FontWeight(700).TextColor(accent)
			})
		})
	})
}
