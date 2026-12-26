package app

import (
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

var (
	sidebarArrowLeft  = strokeIcon(`<rect x="3" y="4" width="18" height="16" rx="3"/><path d="M10 4v16m6.8-11-3 3 3 3"/>`)
	sidebarArrowRight = strokeIcon(`<rect x="3" y="4" width="18" height="16" rx="3"/><path d="M14 4v16m-6.8-11 3 3-3 3"/>`)
)

func sidebarDisclosureIcon(collapsed, rtl bool) *ui.SVG {
	// The arrow shows where the inner edge will move. Reflect it along
	// with the sidebar, independently of the chosen icon pack.
	if collapsed == rtl {
		return sidebarArrowLeft
	}
	return sidebarArrowRight
}

func (a *app) sidebarDisclosure(c *ui.Context) ui.Element {
	collapsed := a.settings.SidebarCollapsed
	label, align := l10n.T("Collapse sidebar"), ui.End
	if collapsed {
		label, align = l10n.T("Expand sidebar"), ui.Center
	}
	b := iconButton(c, sidebarDisclosureIcon(collapsed, c.Direction() == ui.RightToLeft), 17, a.pal.text, label).
		Size(32, 32).Radius(sidebarHeaderCorners(a.pal, a.settings.AppTheme).control).AlignSelf(align).Shrink(0).Tooltip(label).Expanded(!collapsed).FocusRing(true).Bind(&a.sidebarToggleBox)
	if a.sidebarToggleRestore {
		// The pane contents use a different key while the width animates.
		// Restore focus to the new button so Enter or Space can undo the move.
		b.Focus(ui.FocusOptions{PreventScroll: true})
		a.sidebarToggleRestore = false
	}
	if b.Clicked() {
		a.settings.SidebarCollapsed = !collapsed
		a.sidebarToggleRestore = true
		a.changed()
	}
	return b
}

// Only the focused rail or its entry controls claim Space. Keep the existing
// play/pause shortcut everywhere else, including the Material title row.
func (a *app) sidebarOwnsSpace(c *ui.Context) bool {
	return c.Focused(a.librarySearchBox) || c.FocusWithin(a.sidebarRecentFocus) ||
		c.Focused(a.sidebarToggleBox) || c.FocusWithin(a.sidebarRailBox)
}

func (a *app) sidebarHasLibrary() bool {
	return len(a.mine) > 0 || len(a.saved) > 0 || len(a.followed) > 0
}
