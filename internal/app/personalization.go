package app

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func (a *app) sidebarSize() float32 {
	if a.blackoutShell() {
		return 0
	}
	if a.materialShell() {
		return materialRailWidth(a.sidebarViewport)
	}
	if a.sidebarWidthRendered > 0 {
		return a.sidebarWidthRendered
	}
	return a.sidebarTargetWidth()
}

func (a *app) animateSidebar(c *ui.Context) bool {
	target := a.sidebarTargetWidth()
	if a.sidebarWidthRendered == 0 || a.sidebarSizing || c.Preferences().ReduceMotion {
		a.sidebarWidthRendered, a.sidebarWidthTarget = target, target
		a.sidebarWidthStart = time.Time{}
		return false
	}
	if a.sidebarWidthTarget != target {
		a.sidebarWidthFrom, a.sidebarWidthTarget, a.sidebarWidthStart = a.sidebarWidthRendered, target, c.Now()
	}
	if !a.sidebarWidthStart.IsZero() {
		progress := float32(c.Now().Sub(a.sidebarWidthStart).Seconds() / 0.18)
		if progress < 1 {
			a.sidebarWidthRendered = lerp(a.sidebarWidthFrom, target, easeOutCubic(progress))
			c.AnimationFrame()
			return true
		}
		a.sidebarWidthStart = time.Time{}
	}
	a.sidebarWidthRendered = target
	return false
}

func (a *app) sidebarTargetWidth() float32 {
	if a.settings.SidebarCollapsed {
		return 60
	}
	width := a.settings.SidebarWidth
	if width == 0 {
		width = sidebarWidth
	}
	return min(width, a.sidebarLimit())
}

func (a *app) sidebarLimit() float32 {
	if a.sidebarViewport <= 0 {
		return 600
	}
	return min(600, max(sidebarWidth, a.sidebarViewport-470))
}

func (a *app) sidebarResizer(c *ui.Context) {
	if a.settings.SidebarCollapsed {
		return
	}
	grip := ui.Box(c.Key("resize-sidebar")).Absolute().Start(-4).Top(topBar(c)).Bottom(0).Width(9).
		Cursor(ui.CursorResizeEW).Label(l10n.T("Drag to resize the sidebar")).Tooltip(l10n.T("Drag to resize the sidebar"))
	if grip.Hovered() || a.sidebarSizing {
		grip.Background(a.pal.accent.Alpha(0.35))
	}
	if dx, _, dragged := grip.Dragged(); dragged {
		if c.Direction() == ui.RightToLeft {
			dx = -dx
		}
		if dx != 0 {
			a.settings.SidebarWidth = min(a.sidebarLimit(), max(168, a.sidebarTargetWidth()+dx))
		}
		a.sidebarSizing = true
	} else if a.sidebarSizing {
		a.sidebarSizing = false
		a.settings.save()
	}
}

func (a *app) sidebarMenu(m *ui.Menu) {
	// Wide Material has a fixed desktop rail; retain the compact sidebar preference.
	if !a.materialShell() {
		label := l10n.T("Collapse sidebar")
		if a.settings.SidebarCollapsed {
			label = l10n.T("Expand sidebar")
		}
		if m.Item(label).Icon(a.menuIcon(iconSidebar)).Chosen() {
			a.settings.SidebarCollapsed = !a.settings.SidebarCollapsed
			a.changed()
		}
	}
	for _, entry := range []struct{ key, name string }{
		{"daily", "Daily picks"}, {"charts", "Charts"}, {"browse", "Browse"},
		{"recent", "Recently played"}, {"song-id", "Song ID"},
		{"mine", "My playlists"}, {"saved", "Your Library"}, {"artists", "Followed artists"},
	} {
		hidden := slices.Contains(a.settings.HiddenSidebar, entry.key)
		if !hidden && entry.key != "mine" && entry.key != "saved" && entry.key != "artists" {
			continue
		}
		action := l10n.T("Hide %s [2]")
		if hidden {
			action = l10n.T("Show %s")
		}
		if m.Item(fmt.Sprintf(action, l10n.T(entry.name))).Icon(a.menuIcon(iconSidebar)).Chosen() {
			if hidden {
				a.settings.HiddenSidebar = slices.DeleteFunc(a.settings.HiddenSidebar, func(key string) bool { return key == entry.key })
				a.changed()
			} else {
				a.hideSidebarItem(entry.key)
			}
		}
	}
	if m.Item(l10n.T("Restore sidebar items")).Icon(a.menuIcon(iconSidebar)).Disabled(len(a.settings.HiddenSidebar) == 0).Chosen() {
		a.settings.HiddenSidebar = nil
		a.changed()
	}
}

func (a *app) sidebarGroup(key string, draw func()) {
	if !slices.Contains(a.settings.HiddenSidebar, key) {
		draw()
	}
}

func (a *app) hideSidebarItem(key string) {
	if !slices.Contains(a.settings.HiddenSidebar, key) {
		a.settings.HiddenSidebar = append(a.settings.HiddenSidebar, key)
		a.changed()
	}
}

func (a *app) homeLayoutMenu(m *ui.Menu) {
	if a.homeFacet == "" && a.playlistFolderAccount() != "" {
		if m.Item(l10n.T("Edit Home")).Icon(a.menuIcon(iconHome)).Chosen() {
			a.editHomeLayout()
		}
		return
	}
	label := l10n.T("Hide shortcuts")
	if a.settings.HideHomeShortcuts {
		label = l10n.T("Show shortcuts")
	}
	if m.Item(label).Icon(a.menuIcon(iconHome)).Chosen() {
		a.settings.HideHomeShortcuts = !a.settings.HideHomeShortcuts
		a.changed()
	}
	if m.Item(l10n.T("Restore Home layout")).Icon(a.menuIcon(iconHome)).Disabled(!a.settings.HideHomeShortcuts && len(a.settings.HiddenHomeShelves) == 0 && a.settings.HomeShortcutHeight == 0).Chosen() {
		a.settings.HideHomeShortcuts, a.settings.HiddenHomeShelves, a.settings.HomeShortcutHeight = false, nil, 0
		a.changed()
	}
}

func navChevrons(c *ui.Context) (back, forward *ui.SVG) {
	if c.Direction() == ui.RightToLeft {
		return iconForward, iconBack
	}
	return iconBack, iconForward
}

func (a *app) trackAccent(tr *spotify.Track, fallback ui.Color) ui.Color {
	if tr == nil || a.art == nil {
		return fallback
	}
	if cover := a.art.get(spotify.Sized(tr.Album.PicURL, 120), false); cover != nil && !cover.failed {
		return cover.tint
	}
	return fallback
}

func (a *app) applyAlbumColors(c *ui.Context, t *ui.Theme) {
	p := &a.pal
	if p.identity != nil || a.themeColorsActive() {
		// Theme roles form contrast pairs. Don’t replace one role with an uncontrolled tint.
		return
	}
	_, hasThemeColors := a.settings.ThemeColors[a.settings.AppTheme]
	if accent, ok := customThemeColor(a.settings.CustomThemeColor); ok && !hasThemeColors {
		p.bg = p.bg.Mix(accent, 0.13)
		p.sidebar = p.sidebar.Mix(accent, 0.20)
		p.accent = accent.Mix(p.text, 0.24)
		p.onAccent = p.bg
	}
	if !a.settings.FixedAlbumColors && a.route.page == pagePlaylist && strings.HasPrefix(a.route.playlist, "spotify:album:") && a.art != nil {
		album := a.playlists[a.route.playlist]
		if album == nil && a.collectionMotion != nil && a.collectionMotion.target == a.route {
			album = &a.collectionMotion.seed
		}
		if album != nil {
			var cover *artwork
			if a.loadingCollectionHeader(album) {
				cover = a.collectionMotion.art
			} else {
				cover = a.art.get(spotify.Sized(album.Cover(), 200), false)
			}
			if (cover == nil || cover.failed) && a.collectionMotion != nil && a.collectionMotion.target == a.route {
				// Blend from the actual source photograph on entry, rather
				// than waiting for a second rendition to finish decoding.
				cover = a.collectionMotion.art
			}
			if cover != nil && !cover.failed {
				p.bg = p.bg.Mix(cover.tint, 0.19)
				p.sidebar = p.sidebar.Mix(cover.tint, 0.29)
				p.accent = cover.tint.Mix(p.text, 0.45)
				p.onAccent = p.bg
			}
		}
	}
	if !c.Preferences().ReduceMotion {
		anim := ui.Animation{Duration: 420 * time.Millisecond}
		if m := a.collectionMotion; m != nil && m.target == a.route && m.animating(c.Now()) {
			anim.Ease = collectionFlightEase
		}
		p.bg = c.Root().AnimateColor("album-bg", p.bg, anim)
		p.sidebar = c.Root().AnimateColor("album-sidebar", p.sidebar, anim)
		p.accent = c.Root().AnimateColor("album-accent", p.accent, anim)
	}
	t.Background, t.Surface = p.bg, p.sidebar
	t.SurfaceHover, t.SurfacePressed = p.sidebar.Mix(p.text, 0.08), p.sidebar.Mix(p.text, 0.15)
	t.Focus, t.InactiveAccent = p.accent, p.accent
	t.AccentHover, t.AccentPressed = p.accent.Mix(p.text, 0.06), p.accent.Mix(p.text, 0.12)
}

func customThemeColor(s string) (ui.Color, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) != 6 || strings.ContainsFunc(s, func(r rune) bool { return !strings.ContainsRune("0123456789abcdefABCDEF", r) }) {
		return ui.Transparent, false
	}
	return ui.Hex("#" + s), true
}
