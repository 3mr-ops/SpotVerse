package app

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

type broadcastHomeDrag struct {
	session *homeEditSession
	module  broadcastModule
}

type broadcastHomeEdit struct {
	a                    *app
	v                    *homeLayoutPanel
	prefs                broadcastHomePrefs
	board                broadcastBoard
	width                float32
	hasFeature, hasPicks bool
}

var iconBroadcastResize = strokeIcon("<path d='M4 12h16M8 8l-4 4 4 4m8-8 4 4-4 4'/>")

func (e broadcastHomeEdit) moduleLabel(id broadcastModule) string {
	switch id {
	case broadcastFeatured:
		return l10n.T("Featured collection")
	case broadcastPicks:
		return l10n.T("Quick picks")
	default:
		return l10n.T(e.prefs.Widget.spec().title)
	}
}

func (e broadcastHomeEdit) module(c *ui.Context, slot broadcastSlot, row broadcastRow, i int, render func()) {
	p := e.a.pal
	root := ui.Column(c).Width(slot.width).MinWidth(0).Shrink(1).Gap(5).Radius(10)
	if !e.v.loadFailed {
		if drag, okay := ui.DragOver[broadcastHomeDrag](root); okay && drag.session == e.v.session && drag.module != slot.id {
			root.Border(1, p.accent)
		}
		if drag, okay := ui.Drop[broadcastHomeDrag](root); okay && drag.session != nil && drag.session == e.v.session {
			e.move(drag.module, slot.id)
		}
	}
	root.Children(func() {
		e.moduleControls(c.Key("actions"), slot, row, i)
		e.a.homeDraftPreview(c.Key("module-preview"), render)
	})
}

func (e broadcastHomeEdit) stage(next broadcastHomePrefs) bool {
	if e.v.loadFailed || !e.v.editing || e.v.draft.broadcast() == next || !next.valid() {
		return false
	}
	e.v.draft.Broadcast, e.v.snap = &next, true
	e.a.redraw()
	return true
}

func (e broadcastHomeEdit) move(id, target broadcastModule) {
	if prefs, okay := e.v.draft.broadcast().move(id, target); okay && e.stage(prefs) {
		e.v.broadcastFocus = id
	}
}

func (e broadcastHomeEdit) resize(id, neighbor broadcastModule, amount int) {
	if prefs, okay := e.v.draft.broadcast().resize(id, neighbor, amount); okay {
		e.stage(prefs)
	}
}

func (e broadcastHomeEdit) canResize(id, neighbor broadcastModule, amount int) bool {
	width := e.board.widthOf(id)
	if neighbor == 0 || !e.v.editing || e.v.loadFailed || width <= 0 {
		return false
	}
	next, okay := e.prefs.resize(id, neighbor, amount)
	if !okay {
		return false
	}
	got := broadcastLayoutFor(e.width, e.hasFeature, e.hasPicks, next).widthOf(id)
	return max(got-width, width-got) > .3
}

func (e broadcastHomeEdit) moduleControls(c *ui.Context, slot broadcastSlot, row broadcastRow, i int) {
	p, title := e.a.pal, e.moduleLabel(slot.id)
	order := e.board.visibleOrder()
	index := slices.Index(order, slot.id)
	var neighbor broadcastModule
	if row.count > 1 {
		near := i + 1
		if near == row.count {
			near = i - 1
		}
		neighbor = row.slots[near].id
	}
	prevLabel, nextLabel, prevIcon, nextIcon := "Move left", "Move right", iconBack, iconForward
	if e.width < 650 {
		prevLabel, nextLabel, prevIcon, nextIcon = "Move up", "Move down", iconMoveUp, iconMoveDown
	} else if c.Direction() == ui.RightToLeft {
		prevLabel, nextLabel, prevIcon, nextIcon = nextLabel, prevLabel, nextIcon, prevIcon
	}
	bar := ui.Row(c).FillWidth().Wrap().MinHeight(36).Padding(3, 5).Gap(3).AlignItems(ui.Center).
		Radius(8).Background(p.sidebar).Border(1, p.hairline)
	bar.Children(func() {
		if len(order) > 1 && !e.v.loadFailed {
			drag := l10n.T("Drag module") + ": " + title
			ui.Box(c.Key("module-drag")).Size(24, 28).Shrink(0).Center().Cursor(ui.CursorGrab).
				Label(drag).Tooltip(drag).AccessHidden(true).Drag(broadcastHomeDrag{e.v.session, slot.id}).
				Children(func() {
					identityIconAt(c.Key("grip"), iconReorderGrip, 14).TextColor(p.muted).PassThrough()
				})
		}
		metadataText(c.Key("module-name"), title).FontSize(12).FontWeight(700).TextColor(p.text).
			SingleLine().MinWidth(15).Grow(1)
		move := func(key, label string, icon *ui.SVG, target int) {
			label = l10n.T(label) + ": " + title
			enabled := !e.v.loadFailed && index >= 0 && target >= 0 && target < len(order)
			b := iconButton(c.Key(key), icon, 13, p.text, label).Size(26, 28).
				Shrink(0).FocusRing(true).Tooltip(label).Disabled(!enabled)
			if enabled && e.v.broadcastFocus == slot.id {
				b.Focus(ui.FocusOptions{})
				e.v.broadcastFocus = 0
			}
			if enabled && b.Clicked() {
				e.move(slot.id, order[target])
			}
		}
		move("move-earlier", prevLabel, prevIcon, index-1)
		move("move-later", nextLabel, nextIcon, index+1)
		if neighbor == 0 {
			return
		}
		resize := func(key, label string, icon *ui.SVG, amount int) {
			label = l10n.T(label) + ": " + title
			can := e.canResize(slot.id, neighbor, amount)
			b := iconButton(c.Key(key), icon, 13, p.text, label).Size(26, 28).Shrink(0).
				FocusRing(true).Tooltip(label).Disabled(!can)
			if can && b.Clicked() {
				e.resize(slot.id, neighbor, amount)
			}
		}
		resize("narrow", "Make narrower", iconMinus, -4)
		resize("wide", "Make wider", iconPlus, 4)
		if !e.v.loadFailed && (e.canResize(slot.id, neighbor, 4) || e.canResize(slot.id, neighbor, -4) || e.v.broadcastDragging == slot.id) {
			e.resizeGrip(c.Key("resize"), slot.id, neighbor, title, row)
		}
	})
}

func (e broadcastHomeEdit) resizeGrip(c *ui.Context, id, neighbor broadcastModule, title string, row broadcastRow) {
	p := e.a.pal
	label := l10n.T("Drag to resize module") + ": " + title
	handle := ui.Box(c).Size(26, 28).Shrink(0).Center().Cursor(ui.CursorResizeEW).
		Label(label).Tooltip(label).AccessHidden(true)
	handle.Children(func() {
		identityIconAt(c.Key("resize-icon"), iconBroadcastResize, 14).TextColor(p.muted).PassThrough()
	})
	if dx, _, dragging := handle.Dragged(); dragging {
		if e.v.broadcastDragging != id {
			e.v.broadcastDragging, e.v.broadcastDragRemainder = id, 0
		}
		if c.Direction() == ui.RightToLeft {
			dx = -dx
		}
		weight := 0
		area := float32(0)
		for _, cell := range row.modules() {
			weight += e.prefs.Weights[cell.id-1]
			area += cell.width
		}
		e.v.broadcastDragRemainder += dx * float32(weight) / max(1, area)
		delta := int(e.v.broadcastDragRemainder)
		if delta != 0 {
			e.v.broadcastDragRemainder -= float32(delta)
			e.resize(id, neighbor, delta)
		}
	} else if e.v.broadcastDragging == id {
		e.v.broadcastDragging, e.v.broadcastDragRemainder = 0, 0
	}
}
