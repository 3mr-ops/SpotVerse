package app

import (
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

type listeningReceiptView struct {
	card                   listeningReceipt
	preview                *ui.Bitmap
	open, rtl              bool
	dates                  statsDateRange
	heard                  time.Duration
	plays                  int
	title                  string
	style, content, length int
	ranked                 [2][]receiptRankedRow
	rankReady              [2]bool
}

func (a *app) openListeningReceipt(c *ui.Context, dates statsDateRange, heard time.Duration, plays int) {
	v := &a.statsView
	v.receipt = listeningReceiptView{dates: dates, heard: heard, plays: plays, rtl: c.Direction() == ui.RightToLeft, open: true}
	v.receipt.refresh(nil)
	a.redraw()
}

func (v *listeningReceiptView) refresh(history *listeningHistory) {
	card := makeListeningReceipt(v.dates, v.heard, v.plays, v.rtl)
	if title := receiptTidyText(v.title, receiptCustomTitleLimit); title != "" {
		card.title = title
	}
	card.style = receiptStyle(v.style)
	if content := receiptContent(v.content); content == receiptTracks || content == receiptArtists {
		i := v.content - 1
		if !v.rankReady[i] {
			v.ranked[i] = receiptLocalRanks(history, v.dates, content)
			v.rankReady[i] = true
		}
		card.withRanking(content, [...]int{5, 10}[v.length], v.ranked[i])
	}
	v.card, v.preview = card, ui.NewBitmap(card.render(1))
}

func receiptChoice(c *ui.Context, label string, selected *int, raw ...string) bool {
	var choices [3]string
	for i, key := range raw {
		choices[i] = l10n.T(key)
	}
	pick := choices[*selected]
	if !ui.Select(c, &pick, choices[:len(raw)]).Width(150).Label(l10n.T(label)).Changed() {
		return false
	}
	for i, value := range choices[:len(raw)] {
		if pick == value && i != *selected {
			*selected = i
			return true
		}
	}
	return false
}

func receiptTitleDirection(c *ui.Context, title string) ui.Direction {
	if title == "" {
		return c.Direction()
	}
	return lyricDirection(title)
}
func (a *app) receiptOptions(c *ui.Context, v *listeningReceiptView, compact bool) {
	p := a.pal
	dirty := false
	ui.Column(c).MinWidth(0).FillWidth().Gap(6).Children(func() {
		row := func(key string, control func()) {
			row := ui.Row(c.Key(key)).FillWidth().AlignItems(ui.Center).Gap(8).Justify(ui.SpaceBetween)
			if compact {
				row.Wrap()
			}
			row.Children(func() {
				ui.Text(c, l10n.T(key)).FontSize(12).TextColor(p.text).MinWidth(0)
				control()
			})
		}
		row("Receipt style", func() {
			if receiptChoice(c.Key("style"), "Receipt style", &v.style, "Paper", "After dark") {
				dirty = true
			}
		})
		row("Receipt content", func() {
			if receiptChoice(c.Key("content"), "Receipt content", &v.content, "Totals only", "Top tracks", "Top artists") {
				dirty = true
			}
		})
		if v.content != int(receiptTotals) {
			row("Receipt length", func() {
				if receiptChoice(c.Key("length"), "Receipt length", &v.length, "Top 5", "Top 10") {
					dirty = true
				}
			})
		}
		title := l10n.T("Receipt title")
		if ui.TextInput(c.Key("title"), &v.title).Label(title).Placeholder(title).FillWidth().
			Direction(receiptTitleDirection(c, v.title)).MaxLength(receiptCustomTitleLimit).Changed() {
			dirty = true
		}
	})
	if dirty {
		v.refresh(a.statsView.history)
		a.redraw()
	}
}

func (a *app) listeningReceiptDialog(c *ui.Context) {
	v := &a.statsView.receipt
	if !v.open {
		*v = listeningReceiptView{}
		return
	}
	p := a.pal
	ui.DialogBase(c.Key("listening-receipt-dialog"), &v.open, func(backdrop, panel ui.Element) {
		w, h := c.Size()
		wide := w >= 650 && h >= 580
		width := min(470, w-26)
		if wide {
			width = min(660, w-26)
		}
		backdrop.Background(ui.RGBA(0, 0, 0, .54))
		panel.Direction(c.Direction()).Width(width).MaxHeight(max(0, h-26)).Radius(16).
			Background(p.bg).Border(1, p.hairline).Padding(13).Gap(8).Label(l10n.T("Listening receipt"))
		a.liquidDialogSurface(panel)
		ui.Row(c.Key("heading")).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, l10n.T("Listening receipt")).Grow(1).MinWidth(0).FontSize(19).FontWeight(750)
			if motionButton(c.Key("close"), l10n.T("Close receipt")).AutoFocus().Clicked() {
				v.open = false
			}
		})
		if !v.open {
			return
		}
		ui.Scroll(c.Key("preview-body")).Shrink(1).MinHeight(0).Gap(8).Children(func() {
			preview := func(previewWidth float32) {
				note := "Only dates, listening time and play count are included."
				if v.content != int(receiptTotals) {
					note = "Rankings use only the listening recorded by SpotVerse on this device."
				}
				cardHeight := float32(v.card.height())
				width := max(float32(1), min(previewWidth, max(float32(146), (h-265)*receiptWidth/cardHeight)))
				ui.Column(c.Key("preview-column")).MinWidth(0).FillWidth().Gap(5).Children(func() {
					ui.Text(c, l10n.T(note)).FillWidth().FontSize(12).TextColor(p.text)
					ui.Box(c).FillWidth().Center().Children(func() {
						ui.Image(c.Key("preview"), v.preview).Size(width, width*cardHeight/receiptWidth).
							Radius(8).Fit(ui.Contain).Label(l10n.T("Listening receipt preview"))
					})
				})
			}
			if wide {
				ui.Row(c.Key("receipt-columns")).FillWidth().Gap(18).AlignItems(ui.Start).Children(func() {
					ui.Column(c.Key("edit-pane")).Width(238).Shrink(0).Children(func() { a.receiptOptions(c.Key("options"), v, true) })
					ui.Column(c.Key("preview-pane")).Grow(1).Basis(0).MinWidth(0).Children(func() { preview(287) })
				})
			} else {
				a.receiptOptions(c.Key("options"), v, true)
				preview(min(290, w-62))
			}
		})
		ui.Row(c.Key("save-row")).FillWidth().Justify(ui.End).Children(func() {
			if motionPrimaryButton(c.Key("save"), l10n.T("Save receipt PNG")).Disabled(a.statsView.receiptSaving).Clicked() {
				a.saveListeningReceipt(v.card)
			}
		})
	})
}
func (a *app) saveListeningReceipt(receipt listeningReceipt) {
	if a.statsView.receiptSaving || a.win == nil {
		return
	}
	a.statsView.receiptSaving = true
	win, title := a.win, l10n.T("Save receipt PNG")
	go func() {
		saved, err := saveLocalPNG(win, title, "SpotVerse-listening-receipt.png", func() ([]byte, error) {
			return listeningReceiptPNG(receipt)
		})
		a.post(func() {
			a.statsView.receiptSaving = false
			if err != nil {
				a.toast = l10n.T("Could not save receipt. Choose a new PNG filename.")
			} else if saved {
				a.toast = l10n.T("Listening receipt saved")
			}
		})
	}()
}
