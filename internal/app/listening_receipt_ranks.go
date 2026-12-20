package app

import (
	"cmp"
	"slices"
	"strings"
	"time"
	"unicode"

	"vinyl/internal/spotify"
)

type receiptContent uint8

const (
	receiptTotals receiptContent = iota
	receiptTracks
	receiptArtists
)

const receiptCustomTitleLimit = 44
const receiptRankingLimit = 10

// These are display fields only. An exported ticket cannot contain a profile,
// identifier, URI, artwork URL or a record of when any track was played.
type receiptRankedRow struct {
	name, credit string
	plays        int
}

func receiptTidyText(s string, maxRunes int) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return -1
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	for i := range s {
		if maxRunes == 0 {
			return strings.TrimSpace(s[:i]) + "\u2026"
		}
		maxRunes--
	}
	return s
}

func receiptArtistKey(id string) string {
	id = strings.TrimPrefix(strings.TrimSpace(id), "spotify:artist:")
	if strings.ContainsRune(id, ':') {
		return ""
	}
	return id
}

func receiptTrackCredit(artists []spotify.Artist) string {
	names := make([]string, 0, min(len(artists), 2))
	for _, ar := range artists {
		if name := receiptTidyText(ar.Name, 38); name != "" && !slices.Contains(names, name) {
			names = append(names, name)
			if len(names) == 2 {
				break
			}
		}
	}
	return strings.Join(names, " \u00b7 ")
}

func receiptLocalRanks(history *listeningHistory, dates statsDateRange, content receiptContent) []receiptRankedRow {
	if history == nil || content != receiptTracks && content != receiptArtists {
		return nil
	}
	type rank struct {
		id            string
		row           receiptRankedRow
		heard         time.Duration
		last, namedAt time.Time
	}
	index := make(map[string]*rank)
	add := func(id, name, credit string, n playNote, counted bool) {
		if id == "" {
			return
		}
		record := index[id]
		if record == nil {
			record = &rank{id: id}
			index[id] = record
		}
		if !counted {
			record.row.plays++
			record.heard += n.Heard
			if n.At.After(record.last) {
				record.last = n.At
			}
		}
		if name == "" || n.At.Before(record.namedAt) {
			return
		}
		if n.At.Equal(record.namedAt) && record.row.name != "" &&
			cmp.Or(cmp.Compare(name, record.row.name), cmp.Compare(credit, record.row.credit)) >= 0 {
			return
		}
		record.row.name, record.row.credit, record.namedAt = name, credit, n.At
	}
	seen := map[string]bool{}
	for _, n := range history.plays {
		if !dates.contains(n.At) || n.Heard <= 0 || n.Track.Episode || strings.TrimSpace(n.Track.ID) == "" {
			continue
		}
		if content == receiptTracks {
			id := strings.TrimPrefix(strings.TrimSpace(n.Track.ID), "spotify:track:")
			add(id, receiptTidyText(n.Track.Name, 56), receiptTrackCredit(n.Track.Artists), n, false)
			continue
		}
		clear(seen)
		for _, artist := range n.Track.Artists {
			id := receiptArtistKey(artist.ID)
			if id == "" {
				continue
			}
			add(id, receiptTidyText(artist.Name, 56), "", n, seen[id])
			seen[id] = true
		}
	}
	all := make([]*rank, 0, len(index))
	for _, record := range index {
		if record.row.name != "" {
			all = append(all, record)
		}
	}
	slices.SortFunc(all, func(a, b *rank) int {
		return cmp.Or(cmp.Compare(b.row.plays, a.row.plays), cmp.Compare(b.heard, a.heard),
			b.last.Compare(a.last), cmp.Compare(a.id, b.id))
	})
	rows := make([]receiptRankedRow, 0, min(len(all), receiptRankingLimit))
	for _, record := range all[:min(len(all), receiptRankingLimit)] {
		rows = append(rows, record.row)
	}
	return rows
}
