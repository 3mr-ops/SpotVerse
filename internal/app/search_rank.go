package app

import (
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
	"vinyl/internal/spotify"
)

func searchText(text string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(text)) {
		switch {
		case unicode.IsLetter(r) || unicode.IsNumber(r):
			b.WriteRune(r)
		case !unicode.IsMark(r):
			b.WriteByte(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func rankSearchTracks(query string, tracks []spotify.Track) []spotify.Track {
	query = searchText(query)
	if query == "" {
		return tracks
	}
	terms := strings.Fields(query)
	type match struct {
		track spotify.Track
		score int
	}
	matches := make([]match, 0, len(tracks))
	seen := make(map[string]bool, len(tracks))
	for _, tr := range tracks {
		if tr.ID != "" && seen[tr.ID] {
			continue
		}
		if tr.ID != "" {
			seen[tr.ID] = true
		}
		title, artists := searchText(tr.Name), searchText(tr.ArtistNames())
		words := " " + title + " " + artists + " "
		hits := 0
		for _, term := range terms {
			if strings.Contains(words, " "+term+" ") {
				hits++
			}
		}
		score := hits * 2
		switch {
		case title == query:
			score += 30
		case title+" "+artists == query || artists+" "+title == query:
			score += 28
		case strings.HasPrefix(title, query+" "):
			score += 16
		case artists == query:
			score += 12
		case hits == len(terms):
			score += 8
		}
		matches = append(matches, match{tr, score})
	}
	slices.SortStableFunc(matches, func(a, b match) int { return b.score - a.score })
	out := make([]spotify.Track, 0, len(matches))
	for _, m := range matches {
		out = append(out, m.track)
	}
	return out
}
