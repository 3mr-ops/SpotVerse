package app

import (
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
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
		card := ui.Column(c.Key("material-companion-surface")).Absolute().Top(top+6).Bottom(bottom+4).
			Start(2).End(8).Padding(12, 9, 10, 9).Gap(9).Clip().Bind(&s.container)
		if !c.Preferences().ReduceMotion {
			offset := float32(14)
			if c.Direction() == ui.RightToLeft {
				offset = -offset
			}
			card.Transition(ui.ElementTransition{Duration: 190 * time.Millisecond, Enter: &ui.Motion{X: offset, Opacity: .5}})
		}
		a.materialContainer(c, card, a.materialTone(materialRail), 21).Children(func() {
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
	ui.Row(c.Key("material-companion-tabs")).FillWidth().Shrink(0).Gap(3).Role(ui.RoleTabList).
		FocusGroup(ui.Horizontal).Children(func() {
			for _, tab := range [...]materialCompanionTab{materialCompanionInfo, materialCompanionLyrics, materialCompanionQueue} {
				label, active := a.materialCompanionLabel(tab), tab == s.tab
				// Allocate the flexible row from the actual localized
				// labels; an equally wide Arabic Queue tab truncates even
				// when its neighbor has room to share.
				textW, _ := c.MeasureText(0, ui.Span{Text: label, Size: 12, Weight: 670})
				b := ui.ButtonBase(c.Key(tab)).Grow(1).Shrink(1).Basis(textW+13).MinWidth(0).Height(32).PaddingX(4).
					Center().Radius(13).Label(label).Role(ui.RoleTab).AccessSelected(active).FocusRing(true)
				fill, ink := a.materialTone(materialContainerHigh), p.text
				if active {
					fill, ink = p.identity.selected, p.identity.onSelected
				} else if b.Hovered() || b.FocusVisible() {
					fill = fill.Mix(ink, .08)
				}
				b.Background(fill)
				if c.Preferences().HighContrast {
					b.Border(1, ink)
				}
				b.Children(func() {
					ui.Text(c, label).SingleLine().MinWidth(0).FontSize(12).FontWeight(670).TextColor(ink)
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
	if tr == nil {
		ui.Text(c, l10n.T("Not playing")).Padding(10, 6).TextColor(p.text)
		return
	}
	ui.Scroll(c.Key("material-companion-info")).Grow(1).MinHeight(0).Padding(3, 5).Gap(7).Children(func() {
		const radius = 19
		side := min(228, s.width-34)
		cover := ui.Box(c.Key("material-companion-cover")).Size(side, side).Shrink(0).
			AlignSelf(ui.Center).Radius(radius).Clip().Label(l10n.T("Album cover")).Background(a.materialTone(materialContainerHigh))
		cover.Children(func() {
			if bmp := bitmap(a.homePreviewCover(tr.Album.PicURL, artPixels(side, c.PixelScale()))); bmp != nil {
				ui.Image(c, bmp).Absolute().Top(0).Left(0).Right(0).Bottom(0).
					Fit(ui.Contain).PassThrough().AccessHidden(true)
			} else {
				ui.Box(c).Fill().Center().Children(func() {
					identityIconAt(c, iconNote, 32).TextColor(p.muted)
				})
			}
		})
		metadataText(c, tr.Name).FontSize(20).FontWeight(750).MaxLines(3).Role(ui.RoleHeading).Level(2)
		if artist := tr.ArtistNames(); artist != "" {
			metadataText(c, artist).FontSize(14).TextColor(p.text).MaxLines(2)
		}
		if tr.Album.Name != "" {
			metadataText(c, tr.Album.Name).FontSize(13).TextColor(p.muted).MaxLines(2)
		}
		if duration := tr.Length(); duration > 0 {
			ui.Text(c, clock(duration)).FontFeatures("tnum").FontSize(12).TextColor(p.muted)
		}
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

func (a *app) materialCompanionQueueList(c *ui.Context) {
	p, s, pl := a.pal, &a.materialCompanion, a.pl
	order, at := pl.PlayOrder()
	tracks := pl.Queue()
	if len(order) == 0 {
		ui.Text(c, l10n.T("The queue is empty")).Padding(8, 5).TextColor(p.text)
		return
	}
	first := max(0, min(len(order)-1, at))
	remote := a.spotifyOwnsUpNext()
	if remote {
		drawUpNextSection(c, l10n.T("Spotify Connect queue"), p.text)
	}
	s.queue.Key = func(i int) any { return order[first+i] }
	s.queue.Label = func(i int) string { return tracks[order[first+i]].Name }
	ui.List(c.Key("material-companion-queue"), &s.queue, len(order)-first, func(i int) {
		rowAt := first + i
		tr := &tracks[order[rowAt]]
		group := ""
		if !remote {
			group = upNextSection(pl.QueueSourceAt, order, at, rowAt)
		}
		upNextRow(c.Key(order[rowAt]), group, p.muted, func() {
			fill, ink := a.materialTone(materialContainerHigh), p.text
			row := ui.Row(c.Key("song")).MinHeight(39).Gap(6).Padding(4, 8).Radius(9).AlignItems(ui.Center)
			if rowAt == at {
				fill, ink = p.identity.selected, p.identity.onSelected
			}
			row.Background(fill).Children(func() {
				title := metadataText(c, tr.Name).FontSize(13).TextColor(ink).Grow(1).MinWidth(0).SingleLine()
				if rowAt == at {
					title.Current(ui.CurrentItem)
				}
				if duration := tr.Length(); duration > 0 {
					ui.Text(c, clock(duration)).Direction(ui.LeftToRight).FontFeatures("tnum").
						FontSize(11).TextColor(ink).Shrink(0)
				}
			})
		})
	}).Grow(1).MinHeight(0).Gap(5).Padding(0, 3)
}
