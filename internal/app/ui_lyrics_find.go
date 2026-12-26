package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
)

const lyricsFindPageSize = 6

type lyricsFindState struct {
	open, focus                bool
	button                     ui.Handle
	query, indexedQuery, track string
	first                      *lyrics.Line
	length, page               int
	matches                    []int
	matchedTranslations        []bool
}

func (s *lyricsFindState) update(track string, lines []lyrics.Line) {
	var first *lyrics.Line
	if len(lines) > 0 {
		first = &lines[0]
	}
	if s.indexedQuery == s.query && s.track == track && s.first == first && s.length == len(lines) {
		return
	}
	s.indexedQuery, s.track, s.first, s.length = s.query, track, first, len(lines)
	s.matches = s.matches[:0]
	s.matchedTranslations = s.matchedTranslations[:0]
	s.page = 0
	if first == nil || first.Unsynced {
		return
	}
	normalize := func(text string) string { return searchText(strings.ReplaceAll(text, "\u0640", "")) }
	needle := normalize(s.query)
	if needle == "" {
		return
	}
	for i, line := range lines {
		if line.Unsynced {
			continue
		}
		original := strings.Contains(normalize(line.Text), needle)
		translated := !original && line.Translation != "" && strings.Contains(normalize(line.Translation), needle)
		if original || translated {
			s.matches = append(s.matches, i)
			s.matchedTranslations = append(s.matchedTranslations, translated)
		}
	}
}

func (a *app) lyricsFindAvailable(c *ui.Context) bool {
	w, _ := c.Size()
	if !a.nowPlaying || a.npPane != paneLyrics || w < 820 || a.portraitActive(w) {
		return false
	}
	lines, loaded := a.pl.Lyrics()
	return loaded && len(lines) > 0 && !lines[0].Unsynced && a.pl.Current() != nil
}

func (a *app) showLyricsFind(c *ui.Context) bool {
	if !a.lyricsFindAvailable(c) {
		return false
	}
	a.lyricsFind.open, a.lyricsFind.focus = true, true
	return true
}

func (a *app) lyricsFindButton(c *ui.Context) {
	if !a.lyricsFindAvailable(c) {
		return
	}
	s := &a.lyricsFind
	label := l10n.T("Find in lyrics")
	trigger := iconButton(c.Key("find-lyrics"), iconSearch, 16, white.Alpha(.86), label).Expanded(s.open).Bind(&s.button)
	if trigger.Clicked() {
		s.open = !s.open
		s.focus = s.open
	}
	if !s.open {
		return
	}
	track := a.pl.Current()
	lines, _ := a.pl.Lyrics()
	s.update(track.ID, lines)
	p := popoverColors(a.pal.dark)
	ui.PopoverBase(c.Key("lyrics-find-popup"), trigger, &s.open, func(panel ui.Element) {
		panel.AttachTo(trigger, ui.AnchorBottomEnd, ui.AnchorTopEnd).Margin(5, 0, 0, 0).
			Width(345).Padding(9).Gap(5).Radius(14).Background(p.fill).Border(1, p.edge).
			Shadow(0, 8, 24, -4, ui.RGBA(0, 0, 0, .24)).Label(label)
		input := ui.TextInput(c.Key("lyrics-find-text"), &s.query).FillWidth().
			Label(label).Placeholder(l10n.T("Search these lyrics")).MinHeight(34)
		if s.focus {
			input.Focus()
			s.focus = false
		}
		s.update(track.ID, lines)
		jump := func(index int) {
			a.pl.Seek(lines[index].At)
			s.open = false
			trigger.Focus()
		}
		from, to := s.page*lyricsFindPageSize, min((s.page+1)*lyricsFindPageSize, len(s.matches))
		if input.Submitted() && from < to {
			jump(s.matches[from])
			return
		}
		if from == to {
			if strings.TrimSpace(s.query) != "" {
				ui.Text(c, l10n.T("No matching lyrics")).FontSize(12).TextColor(a.pal.muted).Padding(7)
			}
			return
		}
		for match := from; match < to; match++ {
			i := s.matches[match]
			line := lines[i]
			when := clock(line.At)
			itemLabel := when + " · " + line.Text
			row := ui.ButtonBase(c.Key(i)).Height(34).PaddingX(7).Gap(8).AlignItems(ui.Center).
				Justify(ui.Start).Radius(7).Label(itemLabel).Tooltip(line.Text)
			if row.Hovered() || row.Pressed() {
				row.Background(a.pal.hover)
			}
			row.Children(func() {
				ui.Text(c, when).Direction(ui.LeftToRight).FontSize(11).TextColor(a.pal.muted).FontFeatures("tnum")
				title := line.Text
				if s.matchedTranslations[match] {
					title = line.Translation
				}
				ui.Text(c, title).Direction(lyricDirection(title)).Grow(1).MinWidth(0).SingleLine().
					TextAlign(ui.Start).FontSize(13).TextColor(a.pal.text)
			})
			if row.Clicked() {
				jump(i)
				return
			}
		}
		if len(s.matches) > lyricsFindPageSize {
			prev, next := navChevrons(c)
			ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
				if iconButton(c, prev, 14, a.pal.muted, l10n.T("Previous lyric results")).Disabled(s.page == 0).Clicked() {
					s.page--
				}
				ui.Text(c, fmt.Sprintf("%d–%d / %d", from+1, to, len(s.matches))).Direction(ui.LeftToRight).
					TextAlign(ui.Center).Grow(1).FontSize(11).TextColor(a.pal.muted)
				if iconButton(c, next, 14, a.pal.muted, l10n.T("Next lyric results")).Disabled(to == len(s.matches)).Clicked() {
					s.page++
				}
			})
		}
	})
}
