package app

import (
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

type searchSuggestions struct {
	query   string
	open    bool
	timer   *time.Timer
	results []searchSuggestion
	cache   map[string][]searchSuggestion
}

type searchSuggestion struct {
	name, subtitle, cover string
	destination           route
}

func fetchSearchSuggestions(q string) ([]searchSuggestion, bool) {
	const limit = 6
	var tracks []spotify.Track
	var artists []spotify.ArtistCard
	var albums []spotify.Playlist
	var trackErr, artistErr, albumErr error
	var wg sync.WaitGroup
	wg.Go(func() { tracks, trackErr = spotify.Search(q, limit) })
	wg.Go(func() { artists, artistErr = spotify.SearchArtists(q, limit) })
	wg.Go(func() { albums, albumErr = spotify.SearchAlbums(q, limit) })
	wg.Wait()
	return rankSuggestions(q, tracks, artists, albums), trackErr == nil && artistErr == nil && albumErr == nil
}

func rankSuggestions(q string, tracks []spotify.Track, artists []spotify.ArtistCard, albums []spotify.Playlist) []searchSuggestion {
	var results []searchSuggestion
	for _, artist := range artists {
		results = append(results, searchSuggestion{artist.Name, "Artist", artist.Avatar, route{page: pageArtist, artist: artist.ID}})
	}
	for _, album := range albums {
		results = append(results, searchSuggestion{album.Name, "Album", album.CoverURL, route{page: pagePlaylist, playlist: album.ID}})
	}
	for _, track := range rankSearchTracks(q, tracks) {
		results = append(results, searchSuggestion{track.Name, track.ArtistNames(), track.Album.PicURL, route{page: pageTrack, track: track.ID}})
	}

	query := searchText(q)
	terms := strings.Fields(query)
	artistInCredits := slices.ContainsFunc(tracks, func(track spotify.Track) bool {
		return slices.ContainsFunc(track.Artists, func(artist spotify.Artist) bool { return searchText(artist.Name) == query })
	})
	score := func(result searchSuggestion) int {
		name := searchText(result.name)
		if query == "" {
			return 0
		}
		if name == query {
			switch result.destination.page {
			case pageArtist:
				// Artist names can collide with popular song and album titles.
				if artistInCredits {
					return 70
				}
				return 64
			case pageTrack:
				if len(tracks) > 0 && result.destination.track == tracks[0].ID {
					return 68
				}
			}
			return 65
		}
		if result.destination.page == pageTrack {
			credit := searchText(result.subtitle)
			if name+" "+credit == query || credit+" "+name == query {
				return 60
			}
		}
		if strings.HasPrefix(name, query) {
			return 50
		}
		words := strings.Fields(name)
		if len(words) == len(terms) && !slices.ContainsFunc(terms, func(term string) bool { return !slices.Contains(words, term) }) {
			return 55
		}
		if !slices.ContainsFunc(terms, func(term string) bool {
			return !slices.ContainsFunc(words, func(word string) bool { return strings.HasPrefix(word, term) })
		}) {
			return 40
		}
		if result.destination.page == pageTrack {
			words = append(words, strings.Fields(searchText(result.subtitle))...)
			if !slices.ContainsFunc(terms, func(term string) bool { return !slices.Contains(words, term) }) {
				return 30
			}
			// Keep Spotify's track ordering as a fallback for fuzzy matches.
			return 1
		}
		return 0
	}
	type rankedSuggestion struct {
		result searchSuggestion
		score  int
	}
	ranked := make([]rankedSuggestion, 0, len(results))
	for _, result := range results {
		if relevance := score(result); relevance > 0 {
			ranked = append(ranked, rankedSuggestion{result, relevance})
		}
	}
	slices.SortStableFunc(ranked, func(a, b rankedSuggestion) int { return b.score - a.score })
	visible := make([]searchSuggestion, 0, min(6, len(ranked)))
	for _, item := range ranked[:min(6, len(ranked))] {
		visible = append(visible, item.result)
	}
	return visible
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
				results, complete := fetchSearchSuggestions(q)
				a.post(func() {
					if complete {
						if s.cache == nil || len(s.cache) >= 32 {
							s.cache = make(map[string][]searchSuggestion)
						}
						s.cache[q] = results
					}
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
		for _, result := range s.results {
			row := ui.ButtonBase(c.Key(result.destination)).KeepFocus().Height(44).PaddingX(9).Radius(7).Gap(8).
				AlignItems(ui.Center).Justify(ui.Start).Label(result.name)
			if row.Hovered() {
				row.Background(a.pal.hover)
			}
			var origin ui.Element
			row.Children(func() {
				if a.art != nil {
					origin = a.cover(c, result.cover, 80, 32, 5).Shrink(0)
				}
				ui.Column(c).Grow(1).MinWidth(0).Children(func() {
					ui.Text(c, result.name).Direction(lyricDirection(result.name)).FillWidth().TextAlign(ui.Start).FontSize(13).SingleLine()
					subtitle := result.subtitle
					if result.destination.page != pageTrack {
						subtitle = l10n.T(subtitle)
					}
					ui.Text(c, subtitle).Direction(lyricDirection(subtitle)).FillWidth().TextAlign(ui.Start).FontSize(11).TextColor(a.pal.muted).SingleLine()
				})
			})
			if row.Clicked() {
				s.open = false
				a.query = result.name
				handled := false
				if result.destination.page == pagePlaylist && origin.Valid() {
					pl := &spotify.Playlist{ID: result.destination.playlist, Name: result.name, CoverURL: result.cover}
					handled = a.collectionOpenFromSuggestion(c, pl, origin, panel)
				}
				if !handled {
					a.open(result.destination)
				}
			}
		}
	})
}
