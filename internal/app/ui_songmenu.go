package app

import (
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

// copyText puts text on the clipboard; tests replace it.
var copyText = func(text string) error { return mygo.Clipboard.Write(transfer.TextData(text)) }

func (a *app) frostedContextMenu() ui.PopoverMenuOptions {
	return ui.PopoverMenuOptions{
		Panel: func(panel ui.Element) {
			if a.chromeActive() {
				panel.Padding(7).Radius(13).Background(a.pal.sidebar)
				chromeTrim(panel, 13, false)
				return
			}
			if a.y2kActive() {
				panel.Padding(5).Radius(4).Background(a.pal.identity.raised).Border(1, a.pal.hairline)
				return
			}
			if a.pal.liquidGlassSelected() {
				if a.npOpen {
					a.liquidSurface(panel.Padding(5), a.pal.sidebar, 17, liquidDialog)
				} else {
					a.frostedAppPane(panel.Padding(5), a.pal.sidebar, 17, frostedAppDialog)
				}
				return
			}
			tint := a.pal.accent.Mix(a.pal.bg, 0.88)
			panel.Padding(5).Radius(12).Material(glass.Glass{Style: glass.Regular, Tint: tint.Alpha(0.52)})
		},
		Item: func(item ui.Element) {
			if a.y2kActive() {
				item.Radius(3)
			} else {
				item.Radius(7)
			}
		},
	}
}

// menuBuilder is the subset of ui.Menu used by songItems and playlistItems,
// shared by the native menu and Now Playing's Liquid Glass menu.
type menuBuilder struct {
	item      func(label string, icon *ui.SVG) bool
	separator func()
	submenu   func(label string, icon *ui.SVG, fn func(menuBuilder))
}

func (a *app) nativeMenu(m *ui.Menu) menuBuilder {
	return nativeMenuWithStyle(m, a.nativeIcons())
}

func nativeMenuWithStyle(m *ui.Menu, style nativeIconStyle) menuBuilder {
	return menuBuilder{
		item:      func(label string, icon *ui.SVG) bool { return m.Item(label).Icon(style.menuIcon(icon)).Chosen() },
		separator: m.Separator,
		submenu: func(label string, icon *ui.SVG, fn func(menuBuilder)) {
			m.Submenu(label, func(sub *ui.Menu) { fn(nativeMenuWithStyle(sub, style)) }).Icon(style.menuIcon(icon))
		},
	}
}

type glassMenuKey struct {
	sub   bool
	label string
	dup   int
}

func newGlassMenuBuilder(c *ui.Context, m ui.MenuParts, tint ui.Color, panel ui.Element, submenu bool) menuBuilder {
	panel.Padding(6).Gap(2).Radius(16).Material(nowPlayingGlass(tint)).TextColor(npGlassText)
	if submenu {
		panel.MinWidth(180).MaxWidth(260).Margin(-6, 0, 0, 4).
			Transition(ui.ElementTransition{Duration: 140 * time.Millisecond, Enter: &ui.Motion{Scale: 0.96}})
	} else {
		panel.MinWidth(216).MaxWidth(280).Margin(6, 0, 0, 0).Label(l10n.T("More")).
			Transition(ui.ElementTransition{Duration: 160 * time.Millisecond, Enter: &ui.Motion{Scale: 0.96}})
	}
	var hasItem, needSep bool
	seen := map[string]int{}
	nextKey := func(sub bool, label string) glassMenuKey {
		dup := seen[label]
		seen[label] = dup + 1
		return glassMenuKey{sub: sub, label: label, dup: dup}
	}
	flushSep := func() {
		if needSep {
			ui.Divider(c).Background(npGlassDivider).Margin(4, 6).Shrink(0)
			needSep = false
		}
	}
	styleRow := func(row ui.Element, label string, icon *ui.SVG, isSub bool) {
		row.Label(label).Padding(7, 10).Radius(8).AlignItems(ui.Center).Gap(8).Shrink(0)
		bg := ui.Transparent
		if row.Highlighted() {
			bg = npGlassHover
		}
		row.Background(row.AnimateColor("bg", bg, ui.Animation{Duration: 100 * time.Millisecond}))
		row.Children(func() {
			if icon != nil {
				identityIcon(c, icon).Size(16, 16).TextColor(npGlassMuted).Shrink(0)
			}
			ui.Text(c, label).FontSize(13).FontWeight(500).TextColor(npGlassText).Grow(1).Shrink(1).MinWidth(0).SingleLine()
			if isSub {
				_, forward := navChevrons(c)
				identityIcon(c, forward).Size(13, 13).TextColor(npGlassMuted).Shrink(0)
			}
		})
	}
	return menuBuilder{
		separator: func() {
			if hasItem {
				needSep = true
			}
		},
		item: func(label string, icon *ui.SVG) bool {
			flushSep()
			hasItem = true
			c.Key(nextKey(false, label))
			row := m.Item()
			styleRow(row, label, icon, false)
			return row.Clicked()
		},
		submenu: func(label string, icon *ui.SVG, fn func(menuBuilder)) {
			flushSep()
			hasItem = true
			c.Key(nextKey(true, label))
			row := m.SubmenuItem()
			styleRow(row, label, icon, true)
			m.Submenu(row, func(subPanel ui.Element) {
				fn(newGlassMenuBuilder(c, m, tint, subPanel, true))
			})
		},
	}
}

// songMenu is three dots that open the menu of tr.
func (a *app) songMenu(c *ui.Context, tr *spotify.Track, size float32, color ui.Color) ui.Element {
	b := iconButton(c, iconMore, size, color, l10n.T("More"))
	b.Menu(a.songItems(tr, ""))
	return b
}

// nowPlayingSongMenu opens the song's menu in Now Playing over a dark Liquid
// Glass surface matching the Connect device popover.
func (a *app) nowPlayingSongMenu(c *ui.Context, tr *spotify.Track, size float32, color, tint ui.Color) ui.Element {
	// Keep Now Playing's Liquid Glass dark in light mode while preserving appFont.
	wrap := ui.Themed(c, nowPlayingPopupTheme(c.Theme())).Background(ui.Transparent)
	wrap.Children(func() {
		m := ui.MenuBase(c.Key("np-song-menu"), &a.npSongMenuOpen)
		styleRoundButton(m.Trigger, size, color, l10n.T("More"), m.Open()).FocusRing(false).
			Children(func() { identityIcon(c, iconMore).Size(size, size) })
		m.Popup(func(panel ui.Element) {
			b := newGlassMenuBuilder(c, m, tint, panel, false)
			if _, ok := a.trackMomentTarget(tr); ok {
				if b.item(l10n.T("Track Moments"), trackMomentIcon) {
					a.openTrackMoments(tr)
				}
				b.separator()
			}
			a.buildSongItems(b, tr, "")
		})
	})
	return wrap
}

// songItems builds the menu of what can be done with tr, behind its dots
// or a right click on its row: playing it next or queueing it; copying its
// title, its title with its artists, the link to its page or, while it
// plays, its lyrics; going to its artists or album; and, signed in, adding
// it to a playlist or taking it out of pid, the playlist it is listed in,
// if set.
func (a *app) songItems(tr *spotify.Track, pid string) func(m *ui.Menu) {
	return func(m *ui.Menu) {
		a.buildSongItems(a.nativeMenu(m), tr, pid)
	}
}

func (a *app) buildSongItems(b menuBuilder, tr *spotify.Track, pid string) {
	if tr.Playable() {
		// With nothing playing, either plays it: no toast needed. Nor
		// when Spotify Connect could not take it and said why, such as
		// while it reconnects: saying it was queued hid that it was not.
		queued := a.pl.Current() != nil
		if b.item(l10n.T("Play next"), iconNext) {
			a.pl.PlayNext(*tr)
			if queued && a.toast == "" {
				a.toast = l10n.T("Playing next")
			}
		}
		if b.item(l10n.T("Add to queue"), iconQueue) {
			switch {
			case !a.pl.AddToQueue(*tr):
				a.toast = l10n.T("This song is already in the queue")
			case queued && a.toast == "":
				a.toast = l10n.T("Added to queue")
			}
		}
		if !tr.Episode && b.item(l10n.T("Start radio"), iconRadio) {
			a.startRadio(tr.URI(), tr.Name)
		}
		b.separator()
	}
	if b.item(l10n.T("Copy song name"), iconCopy) {
		copyText(tr.Name)
	}
	if b.item(l10n.T("Copy song and artist"), iconCopy) {
		copyText(tr.Name + " - " + tr.ArtistNames())
	}
	b.separator()
	if b.item(l10n.T("Copy link"), iconLink) {
		copyText(tr.URL())
	}
	// The lyrics are the playing song's alone: only it has them loaded.
	if cur := a.pl.Current(); cur != nil && cur.ID == tr.ID {
		if lines, _ := a.pl.Lyrics(); len(lines) > 0 {
			name := "Copy lyrics"
			if tr.Episode {
				name = "Copy transcript"
			}
			if b.item(l10n.T(name), iconLyrics) {
				copyText(lyricsText(lines))
			}
		}
	}
	b.separator()
	if here := (route{page: pageTrack, track: tr.ID}); !tr.Episode && a.route != here && b.item(l10n.T("Go to song"), iconNote) {
		a.goTo(here)
	}
	if !tr.Episode && tr.ID != "" && b.item(l10n.T("Show credits"), iconUser) {
		a.showCredits(tr)
	}
	for _, ar := range tr.Artists {
		if ar.ID != "" && b.item(l10n.T("Go to artist: ")+ar.Name, iconUser) {
			a.openArtist(ar.ID)
		}
	}
	album := l10n.T("Go to album: ")
	if tr.Episode {
		album = l10n.T("Go to podcast: ")
	}
	if tr.Album.ID != "" && a.route != (route{page: pagePlaylist, playlist: tr.Album.ID}) && b.item(album+tr.Album.Name, iconDiscMode) {
		a.goTo(route{page: pagePlaylist, playlist: tr.Album.ID})
	}
	a.buildPlaylistItems(b, []spotify.Track{*tr}, pid)
}

// lyricsText is the lyrics as the lyrics pane shows them, in plain text: a
// line to a line with its translation under it, no times, and the pauses
// between stanzas kept as one blank line each.
func lyricsText(lines []lyrics.Line) string {
	var b strings.Builder
	blank := false
	for _, l := range lines {
		t := strings.TrimSpace(l.Text)
		if t == "" {
			blank = b.Len() > 0
			continue
		}
		if blank {
			b.WriteString("\n")
			blank = false
		}
		b.WriteString(t)
		b.WriteString("\n")
		if tl := strings.TrimSpace(l.Translation); tl != "" {
			b.WriteString(tl)
			b.WriteString("\n")
		}
	}
	return strings.TrimSuffix(b.String(), "\n")
}
