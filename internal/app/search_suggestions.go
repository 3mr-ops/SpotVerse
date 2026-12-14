package app

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/spotify"
)

type searchSuggestions struct {
	query   string
	open    bool
	timer   *time.Timer
	results []spotify.Track
	cache   map[string][]spotify.Track
}

func (a *app) suggest(c *ui.Context, field ui.Element, focused bool) {
	s := &a.suggestions
	q := strings.Join(strings.Fields(a.query), " ")
	if focused && len([]rune(q)) >= 2 && s.query != q {
		s.query, s.results = q, s.cache[q]
		s.open = true
		if s.timer != nil {
			s.timer.Stop()
		}
		if _, cached := s.cache[q]; !cached && a.win != nil {
			s.timer = time.AfterFunc(160*time.Millisecond, func() {
				results, err := spotify.Search(q, 6)
				if err != nil {
					return
				}
				results = rankSearchTracks(q, results)
				a.post(func() {
					if s.cache == nil || len(s.cache) >= 32 {
						s.cache = make(map[string][]spotify.Track)
					}
					s.cache[q] = results
					if s.query == q {
						s.results = results
					}
				})
			})
		}
	}
	if q != s.query || !focused && len(s.results) == 0 {
		s.open = false
		if q != s.query {
			s.query = ""
		}
	}
	if !s.open || len(s.results) == 0 {
		return
	}
	pop := popoverColors(a.pal.dark)
	ui.PopoverBase(c.Key("suggestions"), field, &s.open, func(panel ui.Element) {
		panel.AttachTo(field, ui.AnchorBottomStart, ui.AnchorTopStart).Margin(5, 0, 0, 0).
			Width(max(230, field.Bounds().W)).Padding(5).Gap(2).Radius(12).Background(pop.fill).
			Border(0.5, pop.edge).Transition(popoverTransition)
		for i := range s.results[:min(6, len(s.results))] {
			tr := &s.results[i]
			row := ui.ButtonBase(c.Key(tr.ID)).KeepFocus().Height(44).PaddingX(9).Radius(7).Gap(8).
				AlignItems(ui.Center).Justify(ui.Start).Label(tr.Name)
			if row.Hovered() {
				row.Background(a.pal.hover)
			}
			row.Children(func() {
				if a.art != nil {
					a.cover(c, tr.Album.PicURL, 80, 32, 5).Shrink(0)
				}
				ui.Column(c).Grow(1).MinWidth(0).Children(func() {
					ui.Text(c, tr.Name).Direction(lyricDirection(tr.Name)).FillWidth().TextAlign(ui.Start).FontSize(13).SingleLine()
					artist := tr.ArtistNames()
					ui.Text(c, artist).Direction(lyricDirection(artist)).FillWidth().TextAlign(ui.Start).FontSize(11).TextColor(a.pal.muted).SingleLine()
				})
			})
			if row.Clicked() {
				s.open = false
				a.query = tr.Name
				a.open(route{page: pageTrack, track: tr.ID})
			}
		}
	})
}
