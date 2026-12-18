package spotify

import (
	"errors"
	"strings"
)

// GuestTrackScan is resumable: a view asks for a small batch from Spotify's
// Appears On releases, never fetches the complete discography in one turn.
type GuestTrackScan struct {
	Tracks       []Track
	ReleaseIndex int
	AlbumOffset  int
}

func (s GuestTrackScan) HasMore(releases Releases) bool {
	return s.ReleaseIndex < len(releases.Items)
}

func guestCredit(tr Track, artistURI string) bool {
	artist := idOf(artistURI)
	// Spotify orders the credited performing artists. Treat the first credit
	// as principal; do not infer guest credits from track titles or metadata text.
	if artist == "" || tr.ID == "" || len(tr.Artists) < 2 || tr.Artists[0].ID == "" || idOf(tr.Artists[0].ID) == artist {
		return false
	}
	for _, credit := range tr.Artists[1:] {
		if credit.ID != "" && idOf(credit.ID) == artist {
			return true
		}
	}
	return false
}

const (
	guestTracksPerBatch     = 12
	guestAlbumPagesPerBatch = 14
)

// ScanGuestTracks reads a useful grid batch with a bounded page budget, continuing at the exact
// cursor on a later click even if a response was truncated or rate limited.
func ScanGuestTracks(artistURI string, releases Releases, prior GuestTrackScan) (GuestTrackScan, error) {
	out := prior
	out.Tracks = append([]Track(nil), prior.Tracks...)
	seen := map[string]bool{}
	for _, tr := range out.Tracks {
		seen[tr.ID] = true
	}
	for pages := 0; pages < guestAlbumPagesPerBatch && out.HasMore(releases) && len(out.Tracks)-len(prior.Tracks) < guestTracksPerBatch; {
		pl := releases.Items[out.ReleaseIndex]
		if !strings.HasPrefix(pl.ID, "spotify:album:") {
			out.ReleaseIndex++
			out.AlbumOffset = 0
			continue
		}
		pages++
		items, count, total, err := guestAlbumPage(pl, out.AlbumOffset)
		if errors.Is(err, ErrNotFound) {
			// A market-unavailable release must not block checking later ones.
			out.ReleaseIndex++
			out.AlbumOffset = 0
			continue
		}
		if err != nil {
			return out, err
		}
		for _, tr := range items {
			if !seen[tr.ID] && guestCredit(tr, artistURI) {
				seen[tr.ID] = true
				out.Tracks = append(out.Tracks, tr)
			}
		}
		out.AlbumOffset += count
		if count == 0 || out.AlbumOffset >= total {
			out.ReleaseIndex++
			out.AlbumOffset = 0
		}
	}
	return out, nil
}

func guestAlbumPage(pl Playlist, offset int) (items []Track, count, total int, err error) {
	var res struct {
		AlbumUnion struct {
			URI, Name string
			CoverArt  gqlImage `json:"coverArt"`
			TracksV2  struct {
				TotalCount int `json:"totalCount"`
				Items      []struct {
					Track *gqlTrack `json:"track"`
				} `json:"items"`
			} `json:"tracksV2"`
		} `json:"albumUnion"`
	}
	err = query("getAlbum", map[string]any{"uri": pl.ID, "locale": "", "offset": offset, "limit": 35}, &res)
	if err != nil {
		return nil, 0, 0, err
	}
	a := res.AlbumUnion
	if a.URI != pl.ID {
		return nil, 0, 0, ErrNotFound
	}
	album := Album{ID: pl.ID, Name: a.Name, PicURL: a.CoverArt.best()}
	if album.Name == "" {
		album.Name = pl.Name
	}
	if album.PicURL == "" {
		album.PicURL = pl.Cover()
	}
	raw := make([]*gqlTrack, len(a.TracksV2.Items))
	for i, it := range a.TracksV2.Items {
		if it.Track != nil {
			it.Track.Typename = "Track"
			raw[i] = it.Track
		}
	}
	return tracks(raw, &album), len(raw), max(a.TracksV2.TotalCount, offset+len(raw)), nil
}
