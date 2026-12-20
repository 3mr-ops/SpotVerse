package app

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const sidebarRecentLimit = 5

type sidebarRecentEntry struct{ uri, name string }
type sidebarRecentState struct {
	// Populated only by signedIn, not by an unverified profile snapshot.
	owner   string
	entries []sidebarRecentEntry
	open    bool
}

func (a *app) syncSidebarRecentAccount() {
	uid := ""
	if a.profile != nil {
		uid = a.profile.UserID
	}
	if a.sidebarRecent.owner == uid {
		return
	}
	a.sidebarRecent = sidebarRecentState{owner: uid}
	// The existing Resume pointer is account-scoped. The rest of the
	// historical file is not, so never seed from its unverified entries.
	if item, ok := a.homeResumeItem(); ok {
		a.sidebarRecent.remember(uid, item)
	}
}
func (s *sidebarRecentState) remember(uid string, item spotify.HomeItem) {
	if uid == "" || uid != s.owner || item.List == nil || !homeResumeCollection(item.ID()) {
		return
	}
	id, name := item.ID(), strings.TrimSpace(itemName(&item))
	if name == "" {
		return
	}
	i := slices.IndexFunc(s.entries, func(e sidebarRecentEntry) bool { return e.uri == id })
	next := sidebarRecentEntry{id, name}
	if i == 0 {
		s.entries[0] = next
		return
	}
	// Shift, preserving recency and bounding both rows and retained data.
	if i < 0 {
		i = min(len(s.entries), sidebarRecentLimit-1)
		if len(s.entries) < sidebarRecentLimit {
			s.entries = append(s.entries, sidebarRecentEntry{})
		}
	}
	copy(s.entries[1:i+1], s.entries[:i])
	s.entries[0] = next
}

var sidebarRecentDown = strokeIcon(`<path d="m6 9 6 6 6-6"/>`)
var sidebarRecentUp = strokeIcon(`<path d="m6 15 6-6 6 6"/>`)

func (a *app) sidebarRecentCollections(c *ui.Context) {
	s, p := &a.sidebarRecent, a.pal
	if a.profile == nil || s.owner == "" || s.owner != a.profile.UserID || len(s.entries) == 0 || a.sidebarLibraryFilter() != "" {
		return
	}
	title := l10n.T("Recent albums and playlists")
	ui.Column(c.Key("recent-collections")).FillWidth().Gap(2).Margin(3, 0).MinWidth(0).Bind(&a.sidebarRecentFocus).Children(func() {
		toggle := ui.ButtonBase(c.Key("recent-toggle")).FillWidth().MinHeight(34).Radius(8).Padding(3, 7).Gap(5).AlignItems(ui.Center).Label(title).Tooltip(title).Expanded(s.open).FocusRing(true)
		if toggle.Hovered() || toggle.FocusVisible() {
			toggle.Background(p.hover)
		}
		toggle.Children(func() {
			identityIcon(c, iconRecent).Size(14, 14).Shrink(0).TextColor(p.muted)
			ui.Text(c, title).Grow(1).MinWidth(0).MaxLines(2).FontSize(12).FontWeight(650).TextColor(p.text).AccessHidden(true)
			indicator := sidebarRecentDown
			if s.open {
				indicator = sidebarRecentUp
			}
			identityIcon(c, indicator).Size(11, 11).Shrink(0).TextColor(p.muted)
		})
		if toggle.Clicked() {
			s.open = !s.open
		}
		if !s.open {
			return
		}
		for _, e := range s.entries {
			selected := a.route.page == pagePlaylist && a.route.playlist == e.uri && !a.nowPlaying
			b := ui.ButtonBase(c.Key(e.uri)).FillWidth().Height(30).Radius(7).PaddingX(9).Gap(7).AlignItems(ui.Center).Label(e.name).Tooltip(e.name).FocusRing(true).AccessSelected(selected)
			if selected {
				b.Background(p.press)
			} else if b.Hovered() || b.FocusVisible() {
				b.Background(p.hover)
			}
			b.Children(func() {
				icon := iconQueue
				if collectionsAlbum(e.uri) {
					icon = iconDiscMode
				}
				identityIcon(c, icon).Size(13, 13).Shrink(0).TextColor(p.muted)
				metadataText(c, e.name).Grow(1).MinWidth(0).SingleLine().FontSize(12).TextColor(p.text).AccessHidden(true)
			})
			// No play or resume: an explicit click opens the ordinary detail page.
			if b.Clicked() {
				a.goTo(route{page: pagePlaylist, playlist: e.uri})
			}
		}
	})
}
