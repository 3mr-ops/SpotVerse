package app

import (
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

type listeningReceiptView struct {
	card    listeningReceipt
	preview *ui.Bitmap
	open    bool
}

func (a *app) openListeningReceipt(c *ui.Context, dates statsDateRange, heard time.Duration, plays int) {
	v := &a.statsView
	card := makeListeningReceipt(dates, heard, plays, c.Direction() == ui.RightToLeft)
	v.receipt = listeningReceiptView{card: card, preview: ui.NewBitmap(card.render(1)), open: true}
	a.redraw()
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
		backdrop.Background(ui.RGBA(0, 0, 0, .54))
		panel.Direction(c.Direction()).Width(min(470, w-26)).MaxHeight(max(0, h-26)).Radius(16).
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
			ui.Text(c, l10n.T("Only dates, listening time and play count are included.")).FillWidth().
				FontSize(13).TextColor(p.text)
			width := max(1, min(296, min(w-62, (h-160)*receiptWidth/receiptHeight)))
			ui.Box(c).FillWidth().Center().Children(func() {
				ui.Image(c.Key("preview"), v.preview).Size(width, width*receiptHeight/receiptWidth).
					Radius(8).Fit(ui.Contain).Label(l10n.T("Listening receipt preview"))
			})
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
