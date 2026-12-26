package app

import (
	"strings"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

type materialCompanionTab int

const (
	materialCompanionInfo materialCompanionTab = iota
	materialCompanionLyrics
	materialCompanionQueue
)

// This viewport state is not a setting, a playback pane, or a Mini
// Player state. It is forgotten on account changes.
type materialCompanionState struct {
	account, activeLine int
	tab                 materialCompanionTab
	open, restore       bool
	focusTab, cacheOnly bool
	width               float32
	container, opener   ui.Handle
	lyricTrack          string
	lyrics, queue       ui.ListState
}

func (a *app) materialCompanionAvailable() bool {
	return a.materialShell() && a.route.page == pageHome && a.homeFacet == "" && !a.homeLayout.editing && !a.nowPlaying
}

func (a *app) syncMaterialCompanion(w float32) {
	s := &a.materialCompanion
	if s.account != a.accountGen {
		*s = materialCompanionState{account: a.accountGen, activeLine: -2}
	}
	s.width = 0
	if s.open && a.materialCompanionAvailable() {
		s.width = min(360, w*.28)
	}
}

func (a *app) materialCompanionOwnsSpace(c *ui.Context) bool {
	s := &a.materialCompanion
	return (a.materialCompanionAvailable() && c.Focused(s.opener)) ||
		(s.width > 0 && c.FocusWithin(s.container))
}

func (s *materialCompanionState) dismiss() {
	s.open, s.restore, s.focusTab = false, true, false
}

func (a *app) materialCompanionTrigger(c *ui.Context) {
	s, p := &a.materialCompanion, a.pal
	label := l10n.T("Listening panel")
	fill, ink := a.materialTone(materialContainerHigh), p.text
	if s.open {
		fill, ink = p.identity.selected, p.identity.onSelected
	}
	b := ui.ButtonBase(c.Key("material-companion-toggle")).Size(34, 34).Shrink(0).Center().Label(label).
		Expanded(s.open).FocusRing(true).Background(fill).TextColor(ink).Radius(11).Tooltip(label).Bind(&s.opener)
	if c.Preferences().HighContrast {
		b.Border(1, ink)
	}
	b.Children(func() { identityIconAt(c, iconSidebar, 17) })
	if s.restore {
		b.Focus(ui.FocusOptions{PreventScroll: true})
		s.restore = false
	}
	if b.Clicked() {
		if s.open {
			s.dismiss()
		} else {
			s.open, s.focusTab = true, true
		}
	}
}

func (a *app) materialCompanionRail(c *ui.Context) {
	s := &a.materialCompanion
	top, bottom := a.insets(c)
	ui.Box(c.Key("material-companion-rail")).Width(s.width).Shrink(0).Children(func() {
		card := ui.Column(c.Key("material-companion-surface")).Absolute().Top(top+9).
			Start(6).End(11).Padding(11, 12, 10, 12).Gap(11).Clip().Bind(&s.container)
		if s.tab == materialCompanionInfo {
			// Facts form a short card, not an empty window-height sheet.
			// The larger lyric and queue viewports still reach the dock.
			_, h := c.Size()
			limit := float32(314)
			if a.pl.Current() == nil {
				limit = 140
			}
			card.Height(min(limit, max(0, h-top-bottom-17)))
		} else {
			card.Bottom(bottom + 8)
		}
		if !c.Preferences().ReduceMotion {
			offset := float32(14)
			if c.Direction() == ui.RightToLeft {
				offset = -offset
			}
			card.Transition(ui.ElementTransition{Duration: 190 * time.Millisecond, Enter: &ui.Motion{X: offset, Opacity: .5}})
		}
		fill := a.materialTone(materialContainerLow)
		a.materialContainer(c, card, fill, 23)
		if !c.Preferences().HighContrast {
			card.Border(1, a.pal.text.Mix(fill, .81))
		}
		card.Children(func() {
			if card.Shortcut(0, ui.KeyEscape) {
				s.dismiss()
			}
			a.materialCompanionTabs(c)
			content := ui.Column(c.Key(s.tab)).Grow(1).MinHeight(0).MinWidth(0).Role(ui.RoleTabPanel).
				Label(a.materialCompanionLabel(s.tab)).Clip()
			content.Children(func() {
				switch s.tab {
				case materialCompanionLyrics:
					a.materialCompanionLyricList(c)
				case materialCompanionQueue:
					a.materialCompanionQueueList(c)
				default:
					a.materialCompanionTrackInfo(c)
				}
			})
		})
	})
}

func (a *app) materialCompanionLabel(tab materialCompanionTab) string {
	switch tab {
	case materialCompanionLyrics:
		return lyricsName(a.pl.Current())
	case materialCompanionQueue:
		return l10n.T("Queue")
	default:
		return l10n.T("Track info")
	}
}

func (a *app) materialCompanionTabs(c *ui.Context) {
	p, s := a.pal, &a.materialCompanion
	tabs := [...]materialCompanionTab{materialCompanionInfo, materialCompanionLyrics, materialCompanionQueue}
	var labels [len(tabs)]string
	for i, tab := range tabs {
		labels[i] = a.materialCompanionLabel(tab)
	}
	const weight = 670
	size := float32(13)
	for size > 11 {
		// The panel has a fixed external footprint; measure the actual
		// localized names before trading down a size, never crop a tab.
		room := s.width - 59
		for _, label := range labels {
			w, _ := c.MeasureText(0, ui.Span{Text: label, Size: size, Weight: weight})
			room -= w + 14
		}
		if room >= 0 {
			break
		}
		size--
	}
	track := ui.Row(c.Key("material-companion-tabs")).FillWidth().Shrink(0).Padding(3).Gap(3).
		Role(ui.RoleTabList).FocusGroup(ui.Horizontal)
	a.materialContainer(c, track, a.materialTone(materialContainerHigh), 19)
	track.Children(func() {
		for i, tab := range tabs {
			label, active := labels[i], tab == s.tab
			textW, _ := c.MeasureText(0, ui.Span{Text: label, Size: size, Weight: weight})
			b := ui.ButtonBase(c.Key(tab)).Grow(1).Shrink(1).Basis(textW + 14).MinWidth(0).Height(34).PaddingX(5).
				Center().Radius(16).Label(label).Role(ui.RoleTab).AccessSelected(active).FocusRing(true)
			ink := p.text
			if active {
				if c.Preferences().HighContrast {
					b.Border(1, ink)
				} else {
					ink = p.identity.onSelected
					b.Background(p.identity.selected)
				}
			} else if b.Hovered() || b.FocusVisible() {
				b.Background(a.materialTone(materialControl))
			}
			b.Children(func() {
				ui.Text(c, label).SingleLine().MinWidth(0).FontSize(size).FontWeight(weight).TextColor(ink)
			})
			if active && s.focusTab {
				b.Focus(ui.FocusOptions{PreventScroll: true})
				s.focusTab = false
			}
			if b.Clicked() {
				s.tab = tab
			}
		}
	})
}

func (a *app) materialCompanionTrackInfo(c *ui.Context) {
	p, s, tr := a.pal, &a.materialCompanion, a.pl.Current()
	fill := a.materialTone(materialContainerHigh)
	high := c.Preferences().HighContrast
	softInk, rule := p.text.Mix(fill, .18), p.text.Mix(fill, .79)
	if high {
		softInk, rule = p.text, p.text
	}
	if tr == nil {
		empty := ui.Row(c.Key("material-companion-empty")).FillWidth().MinHeight(54).
			AlignItems(ui.Center).Padding(12).Gap(9)
		a.materialContainer(c, empty, fill, 16).Children(func() {
			identityIconAt(c, iconNote, 18).TextColor(softInk)
			ui.Text(c, l10n.T("Not playing")).FontSize(13).TextColor(p.text)
		})
		return
	}
	ui.Scroll(c.Key("material-companion-info")).Grow(1).MinHeight(0).Padding(1, 1, 4, 1).Children(func() {
		sheet := ui.Column(c.Key("material-companion-track-sheet")).FillWidth().MinWidth(0).Padding(12).Gap(11)
		a.materialContainer(c, sheet, fill, 19).Children(func() {
			ui.Row(c.Key("material-companion-track-identity")).FillWidth().AlignItems(ui.Center).Gap(11).
				Children(func() {
					side := min(84, max(70, s.width*.23))
					a.materialCompanionCover(c.Key("material-companion-cover"), tr.Album.PicURL, l10n.T("Album cover"), side, 13, softInk)
					ui.Column(c.Key("material-companion-track-text")).Grow(1).Basis(0).MinWidth(0).Gap(4).
						Children(func() {
							title := materialCompanionTrackTitle(tr)
							metadataText(c.Key("title"), title).FontSize(18).FontWeight(750).TextColor(p.text).
								MinWidth(0).MaxLines(2).Role(ui.RoleHeading).Level(2)
							artist := strings.TrimSpace(tr.ArtistNames())
							if artist != "" {
								metadataText(c.Key("artist"), artist).FontSize(13).TextColor(softInk).MinWidth(0).MaxLines(2)
							}
							// An episode has a podcast rather than an album.
							if show := strings.TrimSpace(tr.Album.Name); tr.Episode && show != "" && show != artist {
								metadataText(c.Key("podcast"), show).FontSize(12).TextColor(softInk).MinWidth(0).MaxLines(2)
							}
						})
				})
			ui.Box(c.Key("metadata-rule")).FillWidth().Height(1).Background(rule).AccessHidden(true)
			playing := a.pl.Playing()
			status := l10n.T("Paused")
			if playing {
				status = l10n.T("Playing")
			}
			playback, album, duration := l10n.T("Playback"), l10n.T("Album"), l10n.T("Duration")
			width := float32(62)
			for _, label := range [...]string{playback, album, duration} {
				w, _ := c.MeasureText(0, ui.Span{Text: label, Size: 12, Weight: 630})
				width = min(94, max(width, w+3))
			}
			dot := softInk
			if playing && !high {
				dot = p.accent
			}
			ui.Column(c.Key("material-companion-track-details")).FillWidth().Gap(4).Children(func() {
				a.materialCompanionDetailRow(c.Key("playback"), playback, status, width, softInk, func() {
					ui.Row(c).Grow(1).Basis(0).MinWidth(0).AlignItems(ui.Center).Gap(6).Children(func() {
						ui.Text(c, status).TextColor(p.text).FontSize(13).FontWeight(670).MinWidth(0)
						ui.Box(c).Size(6, 6).Shrink(0).Radius(3).Background(dot)
					})
				})
				if name := strings.TrimSpace(tr.Album.Name); name != "" && !tr.Episode {
					a.materialCompanionDetailRow(c.Key("album"), album, name, width, softInk, func() {
						metadataText(c, name).Grow(1).Basis(0).MinWidth(0).FontSize(13).TextColor(p.text).MaxLines(2)
					})
				}
				if secs := tr.Length(); secs > 0 {
					length := clock(secs)
					a.materialCompanionDetailRow(c.Key("duration"), duration, length, width, softInk, func() {
						align := ui.Start
						if c.Direction() == ui.RightToLeft {
							align = ui.End
						}
						ui.Text(c, length).Grow(1).Basis(0).MinWidth(0).Direction(ui.LeftToRight).TextAlign(align).
							FontFeatures("tnum").FontSize(13).TextColor(p.text).SingleLine()
					})
				}
			})
		})
	})
}

// Expose the label and its value together, once per real metadata field.
func (a *app) materialCompanionDetailRow(c *ui.Context, label, value string, width float32, ink ui.Color, draw func()) {
	ui.Row(c).FillWidth().MinHeight(21).AlignItems(ui.Start).Gap(9).Role(ui.RoleGroup).Label(label + ": " + value).
		Children(func() {
			ui.Text(c, label).Width(width).MinWidth(0).Shrink(0).TextColor(ink).FontSize(12).FontWeight(630).
				MaxLines(2).AccessHidden(true)
			ui.Row(c).Grow(1).Basis(0).MinWidth(0).AccessHidden(true).Children(draw)
		})
}

func (a *app) materialCompanionLyricList(c *ui.Context) {
	p, s, tr := a.pal, &a.materialCompanion, a.pl.Current()
	lines, loaded := a.pl.Lyrics()
	if tr == nil || len(lines) == 0 {
		label := l10n.T("Lyrics unavailable")
		if tr != nil && !loaded {
			label = l10n.T("Loading… [2]")
		}
		ui.Text(c, label).Padding(8, 5).TextColor(p.text)
		return
	}
	if s.lyricTrack != tr.ID {
		s.lyricTrack, s.activeLine, s.lyrics = tr.ID, -2, ui.ListState{}
	}
	at := -1
	if !lines[0].Unsynced {
		pos := a.pl.SongPosition()
		at = lyrics.Index(lines, pos)
		if at != s.activeLine {
			s.lyrics.ScrollTo(max(at, 0), ui.Center)
		}
		if a.pl.Playing() && at+1 < len(lines) {
			wait := time.Duration(float64(lines[at+1].At-pos) / max(.1, a.pl.Rate()))
			c.After(max(time.Millisecond, wait))
		}
	}
	s.activeLine = at
	// List supplies the one accessible list item for each virtual row.
	s.lyrics.Label = func(i int) string { return lines[i].Text }
	ui.List(c.Key("material-companion-lyrics"), &s.lyrics, len(lines), func(i int) {
		line := lines[i]
		fill := a.materialTone(materialRail)
		ink := p.muted
		row := ui.Column(c.Key(i)).Padding(6, 8).Gap(3).MinWidth(0)
		if i == at {
			fill, ink = p.identity.selected, p.identity.onSelected
		} else if c.Preferences().HighContrast {
			ink = p.text
		}
		row.Radius(12).Background(fill).Children(func() {
			original := ui.Text(c, line.Text).Direction(lyricDirection(line.Text)).FillWidth().TextAlign(ui.Start).
				FontSize(16).FontWeight(680).TextColor(ink).Description(line.Translation)
			if i == at {
				original.Current(ui.CurrentItem)
			}
			if line.Translation != "" {
				ui.Text(c, line.Translation).Direction(lyricDirection(line.Translation)).FillWidth().
					TextAlign(lyricTranslationAlignment(line.Text, line.Translation)).FontSize(12).TextColor(ink).AccessHidden(true)
			}
		})
	}).Grow(1).MinHeight(0).Gap(5).Padding(0, 3)
}

func (a *app) materialCompanionCover(c *ui.Context, source, label string, side, radius float32, ink ui.Color) {
	p := a.pal
	well := ui.Box(c).Size(side, side).Shrink(0).Radius(radius).Clip().
		Background(a.materialTone(materialRail))
	if label == "" {
		well.AccessHidden(true)
	} else {
		well.Label(label)
	}
	if c.Preferences().HighContrast {
		well.Background(p.bg).Border(1, p.text)
	}
	well.Children(func() {
		if bmp := bitmap(a.homePreviewCover(source, artPixels(side, c.PixelScale()))); bmp != nil {
			ui.Image(c, bmp).Absolute().Top(0).Left(0).Right(0).Bottom(0).
				Fit(ui.Contain).PassThrough().AccessHidden(true)
		} else {
			ui.Box(c).Fill().Center().AccessHidden(true).Children(func() {
				identityIconAt(c, iconNote, min(24, side*.42)).TextColor(ink)
			})
		}
	})
}

func (a *app) materialCompanionQueueList(c *ui.Context) {
	p, s, pl := a.pal, &a.materialCompanion, a.pl
	order, at := pl.PlayOrder()
	tracks := pl.Queue()
	first := min(len(order), max(0, at+1))
	current := pl.Current()
	fill, ink := a.materialTone(materialContainerHigh), p.text
	muted := ink.Mix(fill, .20)
	high := c.Preferences().HighContrast
	if high {
		muted = ink
	}
	if current != nil {
		currentCard := ui.Row(c.Key("queue-current")).FillWidth().AlignItems(ui.Center).
			MinHeight(68).Gap(9).Padding(9)
		a.materialContainer(c, currentCard, fill.Mix(p.identity.selected, .28), 16).Children(func() {
			a.materialCompanionCover(c.Key("current-cover"), current.Album.PicURL, "", 42, 9, muted)
			ui.Column(c.Key("current-credit")).Grow(1).Basis(0).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, l10n.T("Now Playing")).TextColor(muted).FontSize(11).FontWeight(670).
					Role(ui.RoleHeading).Level(2)
				a.materialCompanionQueueTrack(c, current, ink, muted, true)
			})
		})
	}
	title := l10n.T("Up next")
	if a.spotifyOwnsUpNext() {
		title = l10n.T("Spotify Connect queue")
	}
	ui.Text(c.Key("queue-title"), title).FontSize(14).FontWeight(740).TextColor(ink).
		Role(ui.RoleHeading).Level(2).Padding(0, 3)
	if first >= len(order) {
		message := l10n.T("No upcoming tracks.")
		if len(order) == 0 && current == nil {
			message = l10n.T("The queue is empty")
		}
		empty := ui.Row(c.Key("queue-empty")).FillWidth().MinHeight(46).
			AlignItems(ui.Center).Gap(8).Padding(9)
		a.materialContainer(c, empty, fill, 13).Children(func() {
			identityIconAt(c, iconQueue, 16).TextColor(muted)
			ui.Text(c, message).FontSize(13).TextColor(ink)
		})
		ui.Box(c.Key("queue-empty-spacer")).Grow(1).MinHeight(0)
	} else {
		number := i18n.NewNumberFormatter(l10n.Language(), i18n.NumberOptions{Integer: true})
		remote := a.spotifyOwnsUpNext()
		s.queue.Key = func(i int) any { return order[first+i] }
		s.queue.Label = func(i int) string {
			if index := order[first+i]; index >= 0 && index < len(tracks) {
				return materialCompanionTrackTitle(&tracks[index])
			}
			return ""
		}
		ui.List(c.Key("material-companion-queue"), &s.queue, len(order)-first, func(i int) {
			rowAt := first + i
			index := order[rowAt]
			if index < 0 || index >= len(tracks) {
				return
			}
			tr := &tracks[index]
			group := ""
			if !remote {
				group = upNextSection(pl.QueueSourceAt, order, at, rowAt)
			}
			upNextRow(c.Key(index), group, muted, func() {
				row := ui.Row(c.Key("song")).MinHeight(50).FillWidth().Gap(8).Padding(5, 6).
					AlignItems(ui.Center).Radius(12).Background(fill)
				if high {
					row.Background(p.bg).Border(1, ink)
				}
				row.Children(func() {
					ui.Text(c.Key("position"), number.Format(i+1)).MinWidth(18).Shrink(0).
						Direction(ui.LeftToRight).TextAlign(ui.Center).FontFeatures("tnum").FontSize(11).
						TextColor(muted).AccessHidden(true)
					a.materialCompanionCover(c.Key("next-cover"), tr.Album.PicURL, "", 34, 8, muted)
					ui.Column(c.Key("next-credit")).Grow(1).Basis(0).MinWidth(0).Gap(2).Children(func() {
						a.materialCompanionQueueTrack(c, tr, ink, muted, false)
					})
				})
			})
		}).Grow(1).MinHeight(0).Gap(4).Padding(0, 2)
	}
	if current != nil {
		label := l10n.T("Open full queue")
		b := ui.ButtonBase(c.Key("material-companion-full-queue")).FillWidth().Height(38).Shrink(0).
			PaddingX(10).Gap(8).AlignItems(ui.Center).Radius(15).Label(label).FocusRing(true).
			Background(a.materialTone(materialControl)).TextColor(ink)
		if b.Hovered() || b.Pressed() || b.FocusVisible() {
			b.Background(a.materialTone(materialControl).Mix(ink, .10))
		}
		if high {
			b.Background(p.bg).Border(1, ink)
		}
		b.Children(func() {
			identityIconAt(c, iconQueue, 15)
			ui.Text(c, label).Grow(1).MinWidth(0).FontSize(13).FontWeight(680).SingleLine()
			_, chevron := navChevrons(c)
			identityIconAt(c, chevron, 15)
		})
		if b.Clicked() || b.Shortcut(0, ui.KeySpace) {
			// Same view-only handoff as the full Queue control on the dock.
			// Returning to Home restores focus to the selected rail tab.
			s.focusTab = true
			a.nowPlaying, a.npPane = true, paneQueue
		}
	}
}

func materialCompanionTrackTitle(tr *spotify.Track) string {
	if name := strings.TrimSpace(tr.Name); name != "" {
		return name
	}
	return l10n.T("Track title unavailable")
}

func (a *app) materialCompanionQueueTrack(c *ui.Context, tr *spotify.Track, ink, muted ui.Color, current bool) {
	size := float32(13)
	if current {
		size = 15
	}
	title := metadataText(c.Key("title"), materialCompanionTrackTitle(tr)).FontSize(size).FontWeight(700).
		TextColor(ink).MinWidth(0).SingleLine()
	if current {
		title.Current(ui.CurrentItem)
	}
	if who := strings.TrimSpace(tr.ArtistNames()); who != "" {
		metadataText(c.Key("artist"), who).TextColor(muted).FontSize(11).MinWidth(0).SingleLine()
	}
}
