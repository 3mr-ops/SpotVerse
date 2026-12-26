package spotify

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ArtistCard is an artist as lists show one: a name and a picture.
type ArtistCard struct {
	ID     string // its URI
	Name   string
	Avatar string
}

// ArtistPage is what an artist's page shows.
type ArtistPage struct {
	ArtistCard
	Banner           string // the wide picture over the page, if the artist has one
	Verified         bool
	Followers        int64
	MonthlyListeners int64
	Bio              string
	SocialLinks      []ArtistLink
	FeaturedOn       []Playlist
	Followed         bool
	TopTracks        []Track
	// Popular are the releases most listened to; then come some of the
	// artist's releases of each kind, the latest first.
	Popular                       []Playlist
	Albums, Singles, Compilations Releases
	Related                       []ArtistCard
	AppearsOn                     Releases
	AppearsOnLoaded               bool
	AppearsOnError                string
	GuestTracks                   GuestTrackScan
	GuestTracksError              string
	GuestTracksNearEnd            bool
	GuestTracksRetryAt            time.Time
}

type ArtistLink struct {
	Label, URL string
}

type gqlArtistFeaturing struct {
	Items []struct {
		Data gqlEntity `json:"data"`
		Item struct {
			Data gqlEntity `json:"data"`
		} `json:"item"`
	} `json:"items"`
}

type gqlArtistExternalLinks struct {
	Items []struct {
		Name, URL string
	} `json:"items"`
}

func (links gqlArtistExternalLinks) socials() []ArtistLink {
	var result []ArtistLink
	seen := map[string]bool{}
	for _, item := range links.Items {
		link, err := url.Parse(strings.TrimSpace(item.URL))
		if err != nil || link.Scheme != "https" || link.Hostname() == "" || link.User != nil || seen[link.String()] {
			continue
		}
		host := strings.TrimSuffix(strings.ToLower(link.Hostname()), ".")
		label := "Website"
		switch {
		case host == "instagram.com" || strings.HasSuffix(host, ".instagram.com"):
			label = "Instagram"
		case artistLinkDomain(host, "facebook.com") || artistLinkDomain(host, "fb.com"):
			label = "Facebook"
		case artistLinkDomain(host, "wikipedia.org"):
			label = "Wikipedia"
		case host == "x.com" || host == "twitter.com" || strings.HasSuffix(host, ".twitter.com") || strings.HasSuffix(host, ".x.com"):
			label = "X"
		}
		seen[link.String()] = true
		result = append(result, ArtistLink{Label: label, URL: link.String()})
	}
	return result
}

func artistLinkDomain(host, domain string) bool {
	return host == domain || strings.HasSuffix(host, "."+domain)
}

// Releases are some of an artist's releases of a kind, of Total.
type Releases struct {
	Kind       ReleaseKind
	Items      []Playlist
	Total      int
	nextOffset int
}

// ReleaseKind is a kind of release, as the artist's discography sorts them.
type ReleaseKind string

const (
	KindAppearsOn      ReleaseKind = "appears_on"
	KindFeaturedTracks ReleaseKind = "featured_tracks"
	KindAlbums         ReleaseKind = "albums"
	KindSingles        ReleaseKind = "singles"
	KindCompilations   ReleaseKind = "compilations"
)

type gqlRelease struct {
	URI      string     `json:"uri"`
	Name     string     `json:"name"`
	Type     string     `json:"type"`
	Artists  gqlArtists `json:"artists"`
	CoverArt gqlImage   `json:"coverArt"`
	Date     struct {
		Year      int    `json:"year"`
		Month     int    `json:"month"`
		Day       int    `json:"day"`
		ISO       string `json:"isoString"`
		Precision string `json:"precision"`
	} `json:"date"`
}

// playlist returns r, by artist, as a card shows it.
func (r gqlRelease) playlist(artist []Artist) Playlist {
	pl := Playlist{ID: r.URI, Name: r.Name, CoverURL: r.CoverArt.best(), Artists: artist}
	pl.Creator.Nickname = Track{Artists: artist}.ArtistNamesOf()
	pl.Note = releaseNote(r.Date.Year, r.Type)
	pl.ReleaseDate = albumReleaseDate(r.Date.ISO, r.Date.Precision, r.Date.Year, r.Date.Month, r.Date.Day)
	return pl
}

func releaseNote(year int, typ string) string {
	kind := map[string]string{"ALBUM": "Album", "SINGLE": "Single", "EP": "EP", "COMPILATION": "Compilation"}[typ]
	switch {
	case year > 0 && kind != "":
		return strconv.Itoa(year) + " · " + kind
	case year > 0:
		return strconv.Itoa(year)
	default:
		return kind
	}
}

// gqlReleaseGroups are a discography's releases of a kind: each item holds
// a release with its other editions, the first the one to show.
type gqlReleaseGroups struct {
	TotalCount int `json:"totalCount"`
	Items      []struct {
		Releases struct {
			Items []gqlRelease `json:"items"`
		} `json:"releases"`
	} `json:"items"`
}

func (g gqlReleaseGroups) releases(kind ReleaseKind, artist []Artist) Releases {
	rs := Releases{Kind: kind, Total: g.TotalCount}
	for _, it := range g.Items {
		if len(it.Releases.Items) > 0 && it.Releases.Items[0].URI != "" {
			release := it.Releases.Items[0]
			credits := artist
			if kind == KindAppearsOn {
				if !strings.HasPrefix(release.URI, "spotify:album:") {
					continue
				}
				credits = release.Artists.list()
			}
			rs.Items = append(rs.Items, release.playlist(credits))
		}
	}
	return rs
}

type gqlArtistCard struct {
	URI     string `json:"uri"`
	Profile struct {
		Name string `json:"name"`
	} `json:"profile"`
	Visuals struct {
		AvatarImage gqlImage `json:"avatarImage"`
	} `json:"visuals"`
}

func (c gqlArtistCard) card() ArtistCard {
	return ArtistCard{ID: c.URI, Name: c.Profile.Name, Avatar: c.Visuals.AvatarImage.best()}
}

// ArtistDetail returns the page of the artist uri stands for.
func ArtistDetail(uri string) (*ArtistPage, error) {
	var res struct {
		ArtistUnion struct {
			Typename string `json:"__typename"`
			URI      string `json:"uri"`
			Saved    bool   `json:"saved"`
			Profile  struct {
				Name          string                 `json:"name"`
				Verified      bool                   `json:"verified"`
				ExternalLinks gqlArtistExternalLinks `json:"externalLinks"`
				Biography     struct {
					Text string `json:"text"`
				} `json:"biography"`
			} `json:"profile"`
			Stats struct {
				Followers        int64 `json:"followers"`
				MonthlyListeners int64 `json:"monthlyListeners"`
			} `json:"stats"`
			Visuals struct {
				AvatarImage gqlImage `json:"avatarImage"`
			} `json:"visuals"`
			HeaderImage *struct {
				Data gqlImage `json:"data"`
			} `json:"headerImage"`
			Discography struct {
				TopTracks struct {
					Items []struct {
						Track *gqlTrack `json:"track"`
					} `json:"items"`
				} `json:"topTracks"`
				PopularReleasesAlbums struct {
					Items []gqlRelease `json:"items"`
				} `json:"popularReleasesAlbums"`
				Albums       gqlReleaseGroups `json:"albums"`
				Singles      gqlReleaseGroups `json:"singles"`
				Compilations gqlReleaseGroups `json:"compilations"`
			} `json:"discography"`
			RelatedContent struct {
				FeaturingV2    gqlArtistFeaturing `json:"featuringV2"`
				Featuring      gqlArtistFeaturing `json:"featuring"`
				FeaturedOn     gqlArtistFeaturing `json:"featuredOn"`
				AppearsOn      gqlReleaseGroups   `json:"appearsOn"`
				RelatedArtists struct {
					Items []gqlArtistCard `json:"items"`
				} `json:"relatedArtists"`
			} `json:"relatedContent"`
		} `json:"artistUnion"`
	}
	if err := query("queryArtistOverview", map[string]any{"uri": uri, "locale": ""}, &res); err != nil {
		return nil, err
	}
	u := &res.ArtistUnion
	if u.Typename != "Artist" || u.URI == "" {
		return nil, ErrNotFound
	}
	me := []Artist{{ID: idOf(u.URI), Name: u.Profile.Name}}
	pg := &ArtistPage{
		ArtistCard:       ArtistCard{ID: u.URI, Name: u.Profile.Name, Avatar: u.Visuals.AvatarImage.best()},
		Verified:         u.Profile.Verified,
		Followers:        u.Stats.Followers,
		MonthlyListeners: u.Stats.MonthlyListeners,
		Bio:              stripTags(u.Profile.Biography.Text),
		Followed:         u.Saved,
		SocialLinks:      u.Profile.ExternalLinks.socials(),
		Albums:           u.Discography.Albums.releases(KindAlbums, me),
		Singles:          u.Discography.Singles.releases(KindSingles, me),
		Compilations:     u.Discography.Compilations.releases(KindCompilations, me),
	}
	pg.AppearsOn = u.RelatedContent.AppearsOn.releases(KindAppearsOn, nil)
	pg.AppearsOnLoaded = len(pg.AppearsOn.Items) > 0 && pg.AppearsOn.Total <= len(pg.AppearsOn.Items)
	if u.HeaderImage != nil {
		pg.Banner = u.HeaderImage.Data.best()
	}
	// The top tracks' albums come without names: those listed here have
	// theirs.
	names := map[string]string{}
	for _, r := range u.Discography.PopularReleasesAlbums.Items {
		pg.Popular = append(pg.Popular, r.playlist(me))
		names[r.URI] = r.Name
	}
	for _, rs := range []Releases{pg.Albums, pg.Singles, pg.Compilations} {
		for _, pl := range rs.Items {
			names[pl.ID] = pl.Name
		}
	}
	items := make([]*gqlTrack, len(u.Discography.TopTracks.Items))
	for i, it := range u.Discography.TopTracks.Items {
		items[i] = it.Track
	}
	pg.TopTracks = tracks(items, nil)
	for i := range pg.TopTracks {
		if al := &pg.TopTracks[i].Album; al.Name == "" {
			al.Name = names[al.ID]
		}
	}
	for _, c := range u.RelatedContent.RelatedArtists.Items {
		if c.URI != "" {
			pg.Related = append(pg.Related, c.card())
		}
	}
	seenFeaturing := map[string]bool{}
	for _, shelf := range []gqlArtistFeaturing{u.RelatedContent.FeaturingV2, u.RelatedContent.Featuring, u.RelatedContent.FeaturedOn} {
		for _, entry := range shelf.Items {
			entity := entry.Data
			if entity.URI == "" {
				entity = entry.Item.Data
			}
			if !strings.HasPrefix(entity.URI, "spotify:playlist:") || seenFeaturing[entity.URI] {
				continue
			}
			if entity.Typename == "" {
				entity.Typename = "Playlist"
			}
			if p, ok := entity.playlist(); ok {
				seenFeaturing[entity.URI] = true
				pg.FeaturedOn = append(pg.FeaturedOn, p)
			}
		}
	}
	return pg, nil
}

// ArtistReleases returns all the releases of kind by the artist uri
// stands for, named name, the latest first.
func ArtistReleases(uri, name string, kind ReleaseKind) (Releases, error) {
	if kind == KindAppearsOn {
		return fetchArtistAppearances(uri, Releases{}, false)
	}
	op := map[ReleaseKind]string{
		KindAlbums:       "queryArtistDiscographyAlbums",
		KindSingles:      "queryArtistDiscographySingles",
		KindCompilations: "queryArtistDiscographyCompilations",
	}[kind]
	if op == "" {
		return Releases{}, fmt.Errorf("spotify: no releases of kind %q", kind)
	}
	me := []Artist{{ID: idOf(uri), Name: name}}
	all := Releases{Kind: kind}
	for offset := 0; ; {
		var res struct {
			ArtistUnion struct {
				Discography map[string]gqlReleaseGroups `json:"discography"`
			} `json:"artistUnion"`
		}
		if err := query(op, map[string]any{"uri": uri, "offset": offset, "limit": 50, "order": "DATE_DESC"}, &res); err != nil {
			return all, err
		}
		g := res.ArtistUnion.Discography[string(kind)]
		all.Items, all.Total = append(all.Items, g.releases(kind, me).Items...), g.TotalCount
		offset += len(g.Items)
		if len(g.Items) == 0 || offset >= g.TotalCount {
			return all, nil
		}
	}
}

var artistAppearanceBase = "https://api.spotify.com/v1/artists/"

// MoreArtistAppearances adds public Web API appearance credits to the artist
// overview. If Spotify stops a later request, retain the earlier items and offset.
func MoreArtistAppearances(uri string, prior Releases) (Releases, error) {
	return fetchArtistAppearances(uri, prior, true)
}

func fetchArtistAppearances(uri string, prior Releases, onDemand bool) (Releases, error) {
	out := Releases{Kind: KindAppearsOn, Items: append([]Playlist(nil), prior.Items...), Total: prior.Total, nextOffset: prior.nextOffset}
	seen := map[string]bool{}
	for _, pl := range out.Items {
		seen[pl.ID] = true
	}
	for pages := 0; ; pages++ {
		offset := out.nextOffset
		endpoint := artistAppearanceBase + url.PathEscape(idOf(uri)) + "/albums?include_groups=appears_on&limit=10&offset=" + strconv.Itoa(offset)
		body, err := do(func() (*http.Request, error) { return http.NewRequest(http.MethodGet, endpoint, nil) })
		if err != nil {
			return out, err
		}
		var page struct {
			Next  string
			Total int
			Items []struct {
				URI, Name   string
				AlbumGroup  string `json:"album_group"`
				ReleaseDate string `json:"release_date"`
				Artists     []struct{ ID, Name string }
				Images      []struct{ URL string }
			}
		}
		if err := json.Unmarshal(body, &page); err != nil {
			return out, err
		}
		out.Total = max(out.Total, page.Total)
		for _, it := range page.Items {
			// Spotify has deprecated the response group; use the requested filter
			// when it omits the field, but never accept a contradicting group.
			if (it.AlbumGroup != "" && it.AlbumGroup != "appears_on") || !strings.HasPrefix(it.URI, "spotify:album:") || seen[it.URI] {
				continue
			}
			seen[it.URI] = true
			pl := Playlist{ID: it.URI, Name: it.Name, Note: strings.SplitN(it.ReleaseDate, "-", 2)[0]}
			if len(it.Images) > 0 {
				pl.CoverURL = it.Images[0].URL
			}
			for _, ar := range it.Artists {
				pl.Artists = append(pl.Artists, Artist{ID: ar.ID, Name: ar.Name})
			}
			pl.Creator.Nickname = Track{Artists: pl.Artists}.ArtistNamesOf()
			out.Items = append(out.Items, pl)
		}
		if page.Next == "" || len(page.Items) == 0 {
			out.Total = len(out.Items)
			out.nextOffset = 0
			return out, nil
		}
		nextOffset := offset + len(page.Items)
		if next, err := url.Parse(page.Next); err == nil {
			if n, err := strconv.Atoi(next.Query().Get("offset")); err == nil && n > offset {
				nextOffset = n
			}
		}
		// Follow only the next offset, never send authentication to a response URL.
		out.nextOffset = nextOffset
		if onDemand && (len(out.Items) > len(prior.Items) || pages >= 2) {
			return out, nil
		}
	}
}

// ArtistRadioCard returns the actual Spotify playlist associated with this
// artist's seed. Only the card metadata is loaded; opening it loads the tracks.
func ArtistRadioCard(artistURI string) (*Playlist, error) {
	uri, err := Radio(artistURI)
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(uri, "spotify:playlist:") {
		return nil, ErrNotFound
	}
	page, err := playlistPage(uri, 0, 1)
	if err != nil {
		return nil, err
	}
	card := page.Playlist
	if card.ID != uri || card.DisplayName() == "" || card.Name == "" {
		return nil, ErrNotFound
	}
	card.Tracks, card.Preview = nil, nil
	return &card, nil
}

// SearchArtists returns the artists matching q, the best first.
func SearchArtists(q string, limit int) ([]ArtistCard, error) {
	var res struct {
		SearchV2 struct {
			Artists struct {
				Items []struct {
					Data gqlArtistCard `json:"data"`
				} `json:"items"`
			} `json:"artists"`
		} `json:"searchV2"`
	}
	err := query("searchArtists", map[string]any{
		"searchTerm": q, "offset": 0, "limit": limit, "numberOfTopResults": 5,
		"includeAudiobooks": false, "includePreReleases": false, "includeAuthors": false,
	}, &res)
	if err != nil {
		return nil, err
	}
	var out []ArtistCard
	for _, it := range res.SearchV2.Artists.Items {
		if it.Data.URI != "" {
			out = append(out, it.Data.card())
		}
	}
	return out, nil
}
