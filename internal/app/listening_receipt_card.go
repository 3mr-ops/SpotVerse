package app

import (
	"bytes"
	"image"
	"image/png"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

const receiptWidth, receiptHeight = 360, 432

var (
	receiptBed    = ui.Hex("#193534")
	receiptPaper  = ui.Hex("#FCF5E9")
	receiptBottom = ui.Hex("#F1E5D2")
	receiptInk    = ui.Hex("#2D251F")
	receiptSoft   = ui.Hex("#4D4035")
	receiptAccent = ui.Hex("#124743")
	receiptRule   = ui.Hex("#987F6A")
)

// The renderer cannot receive a profile, Spotify entity, art or history row.
// Translation and the user-selected range are frozen when Preview is opened.
type listeningReceipt struct {
	title, datesLabel, dates, timeLabel, heard, playsLabel, plays, scope string
	rtl                                                                  bool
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
	return ui.Render(func(c *ui.Context) { drawListeningReceipt(c, r) }, receiptWidth, receiptHeight, scale)
}

func listeningReceiptPNG(r listeningReceipt) ([]byte, error) {
	var data bytes.Buffer
	err := png.Encode(&data, r.render(3))
	return data.Bytes(), err
}

func drawListeningReceipt(c *ui.Context, r listeningReceipt) {
	dir := ui.LeftToRight
	if r.rtl {
		dir = ui.RightToLeft
	}
	c.Root().Background(receiptBed)
	const pad, measureWidth = 24, 276
	put := func(c *ui.Context, content, font string, size, width float32, weight int, ink ui.Color) {
		font = quoteFontFor(content, font)
		// Native measurement prevents an ellipsis in long dates or totals.
		for ; size > 10; size-- {
			w, _ := c.MeasureText(0, ui.Span{Text: content, Font: font, Weight: weight, Size: size})
			if w <= width-2 {
				break
			}
		}
		ui.Text(c, content).Direction(lyricDirection(content)).TextAlign(quoteTextAlign(content, ui.Start, dir)).
			FillWidth().SingleLine().Font(font).FontSize(size).FontWeight(weight).TextColor(ink)
	}
	ui.Column(c.Key("receipt-paper")).Direction(dir).Absolute().Top(17).Left(18).Right(18).Bottom(17).
		Padding(21, pad).Radius(7).Border(1, receiptRule.Alpha(.72)).Gradient(receiptPaper, receiptBottom, 167).
		Children(func() {
			ui.Row(c.Key("masthead")).FillWidth().AlignItems(ui.Center).Gap(9).Children(func() {
				ui.Box(c).Size(23, 23).Shrink(0).Radius(5).Center().Background(receiptAccent).Children(func() {
					ui.Icon(c, iconNote).Size(14, 14).TextColor(receiptPaper)
				})
				title := ui.Column(c).Grow(1).Basis(0).MinWidth(0)
				title.Children(func() { put(c.Key("brand"), "SpotVerse", quoteFont, 16, 200, 730, receiptAccent) })
				ui.Box(c).Width(44).Height(15).Shrink(0).Draw(func(p *ui.Painter, b ui.Rect) {
					for i, w := range []float32{1, 2, 1, 4, 2, 1, 4, 1} {
						p.Fill(ui.Rect{X: b.X + float32(i)*5, Y: b.Y, W: w, H: b.H}, receiptRule, 0)
					}
				})
			})
			ui.Box(c).Height(12)
			put(c.Key("headline"), r.title, quoteFont, 33, measureWidth, 760, receiptInk)
			ui.Box(c).Height(12)
			ui.Column(c.Key("date-window")).FillWidth().Padding(6, 9).Gap(3).Radius(4).
				Border(1, receiptRule.Alpha(.54)).Background(receiptPaper.Alpha(.72)).Children(func() {
				put(c.Key("range-label"), r.datesLabel, quoteFont, 12, measureWidth-18, 660, receiptSoft)
				put(c.Key("range"), r.dates, quoteFont, 17, measureWidth-18, 630, receiptInk)
			})
			ui.Box(c).Height(14)
			receiptPerforation(c.Key("perforation-one"))
			ui.Box(c).Height(12)
			put(c.Key("duration-label"), r.timeLabel, quoteFont, 14, measureWidth, 620, receiptSoft)
			put(c.Key("duration-value"), r.heard, quoteFont, 38, measureWidth, 720, receiptAccent)
			ui.Box(c).Height(8)
			ui.Row(c.Key("plays")).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Column(c).Grow(1).Basis(0).MinWidth(0).Children(func() {
					put(c.Key("plays-label"), r.playsLabel, quoteFont, 15, 162, 660, receiptSoft)
				})
				ui.Column(c).Width(117).Shrink(0).MinWidth(0).Children(func() {
					put(c.Key("plays-number"), r.plays, quoteMono, 27, 117, 700, receiptInk)
				})
			})
			ui.Box(c).MinHeight(12).Grow(1)
			receiptPerforation(c.Key("perforation-two"))
			ui.Box(c).Height(8)
			put(c.Key("scope"), r.scope, quoteFont, 12, measureWidth, 600, receiptSoft)
		})
}

func receiptPerforation(c *ui.Context) {
	ui.Box(c).Height(3).FillWidth().Draw(func(p *ui.Painter, b ui.Rect) {
		// Fixed press marks, not a histogram or another data series.
		for x := b.X; x+4 <= b.X+b.W; x += 8 {
			p.Fill(ui.Rect{X: x, Y: b.Y + 1, W: 4, H: 1}, receiptRule, 0)
		}
	})
}
