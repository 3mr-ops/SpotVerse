package app

import (
	"errors"
	"log"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// artistURI is the URI of the artist id names: a track's artists carry
// their base62 ID, cards their URI.
func artistURI(id string) string {
	if strings.HasPrefix(id, "spotify:") {
		return id
	}
	return "spotify:artist:" + id
}

// openArtist opens the page of the artist id names, once the frame is
// built (goTo).
func (a *app) openArtist(id string) {
	a.goTo(route{page: pageArtist, artist: artistURI(id)})
}

// goTo opens the page of r once the frame is built: opening it at once from
// a link in a list's row would reset the list as it is being built.
func (a *app) goTo(r route) { a.next = &r }

// loadArtist loads the page of the artist uri, unless it has.
func (a *app) loadArtist(uri string) {
	if a.artists[uri] != nil || a.loadingAr[uri] {
		return
	}
	a.loadingAr[uri] = true
	delete(a.arErr, uri)
	go func() {
		pg, err := spotify.ArtistDetail(uri)
		a.post(func() {
			delete(a.loadingAr, uri)
			if err != nil {
				log.Printf("artist %s: %v", uri, err)
				a.arErr[uri] = l10n.T("Could not load the artist")
				return
			}
			a.artists[uri] = pg
		})
		if err != nil {
			return
		}
		radio, err := spotify.ArtistRadioCard(uri)
		if err != nil {
			return
		}
		a.post(func() {
			if a.artists[uri] != pg {
				return
			}
			pg.FeaturedOn = artistFeaturingWithRadio(pg.FeaturedOn, *radio)
		})
	}()
}

func artistFeaturingWithRadio(playlists []spotify.Playlist, radio spotify.Playlist) []spotify.Playlist {
	out := make([]spotify.Playlist, 1, len(playlists)+1)
	out[0] = radio
	for _, pl := range playlists {
		if pl.ID != radio.ID {
			out = append(out, pl)
		}
	}
	return out
}

// loadReleases loads all of an artist's releases of kind, in place of the
// few the page came with.
func (a *app) loadReleases(pg *spotify.ArtistPage, kind spotify.ReleaseKind) {
	key := pg.ID + "#" + string(kind)
	if a.loadingRel[key] || (kind == spotify.KindAppearsOn && time.Now().Before(pg.GuestTracksRetryAt)) {
		return
	}
	a.loadingRel[key] = true
	if kind == spotify.KindAppearsOn {
		pg.AppearsOnError = ""
	}
	uri, name := pg.ID, pg.Name
	prior := pg.AppearsOn
	go func() {
		var all spotify.Releases
		var err error
		if kind == spotify.KindAppearsOn {
			all, err = spotify.MoreArtistAppearances(uri, prior)
		} else {
			all, err = spotify.ArtistReleases(uri, name, kind)
		}
		a.post(func() {
			delete(a.loadingRel, key)
			pg := a.artists[uri]
			if pg == nil {
				return
			}
			if kind == spotify.KindAppearsOn {
				pg.AppearsOn, pg.AppearsOnLoaded = all, err == nil && all.Total <= len(all.Items)
				if err != nil {
					log.Printf("releases %s: %v", key, err)
					noteArtistAppearanceThrottle(pg, err, time.Now())
					pg.AppearsOnError = artistAppearanceError(err)
				}
				return
			}
			if err != nil {
				log.Printf("releases %s: %v", key, err)
				a.toast = l10n.T("Could not load. Please try again later.")
				return
			}
			switch kind {
			case spotify.KindAlbums:
				pg.Albums = all
			case spotify.KindSingles:
				pg.Singles = all
			case spotify.KindCompilations:
				pg.Compilations = all
			}
		})
	}()
}

func artistAppearanceError(err error) string {
	var throttled *spotify.Throttled
	switch {
	case errors.As(err, &throttled):
		return l10n.T("Spotify is rate-limiting this list. Try again later.")
	case errors.Is(err, spotify.ErrSignedOut), strings.Contains(err.Error(), " 401 "), strings.Contains(err.Error(), " 403 "):
		return l10n.T("Spotify did not grant access to more appearances.")
	default:
		return l10n.T("Spotify could not load more appearances.")
	}
}

// toggleFollow follows the artist of pg, or stops following them, at once
// in the app and then with Spotify, which may refuse: it goes back then.
func (a *app) toggleFollow(pg *spotify.ArtistPage) {
	follow := !pg.Followed
	pg.Followed = follow
	uri := pg.ID
	go func() {
		err := saveToLibrary(uri, follow)
		a.post(func() {
			if err != nil {
				if pg := a.artists[uri]; pg != nil {
					pg.Followed = !follow
				}
				a.toast = l10n.T("Action failed. Please try again later.")
				return
			}
			if a.profile != nil {
				a.loadMine(a.profile.UserID)
			}
		})
	}()
}

// saveToLibrary follows an artist or not with Spotify; tests replace it.
var saveToLibrary = spotify.Save

func (a *app) artistPage(c *ui.Context) {
	uri := a.route.artist
	pg := a.artists[uri]
	if pg == nil {
		if !a.loadingAr[uri] {
			a.centered(c, a.arErr[uri], func() { a.loadArtist(uri) })
			return
		}
		s := a.pageShimmer(c)
		a.trackSkeleton(c, s, true, func(c *ui.Context) { a.playlistHeaderSkeleton(c, s) })
		return
	}
	if a.discographyArtist != pg.ID {
		a.discographyArtist, a.discographyFilter = pg.ID, ""
		a.artistPopularExpanded = false
	}
	var shown []int
	if len(pg.TopTracks) > 5 {
		count := 5
		if a.artistPopularExpanded {
			count = min(10, len(pg.TopTracks))
		}
		shown = make([]int, count)
		for i := range shown {
			shown[i] = i
		}
	}
	a.trackRows(c, pg.TopTracks, true,
		func(c *ui.Context) { a.artistHeader(c, pg) },
		func(c *ui.Context) { a.artistFooter(c, pg) }, shown)
}

// artistHeader is the top of an artist's page: their banner, if they have
// one, with their name over it, or else their picture beside it; then
// what they can be played or followed with.
func (a *app) artistHeader(c *ui.Context, pg *spotify.ArtistPage) {
	var stats []string
	if pg.MonthlyListeners > 0 {
		stats = append(stats, plays(float64(pg.MonthlyListeners))+l10n.T(" monthly listeners"))
	}
	if pg.Followers > 0 {
		stats = append(stats, plays(float64(pg.Followers))+l10n.T(" followers"))
	}
	kind := func(color ui.Color) {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, l10n.T("Artist")).FontSize(12).FontWeight(600).TextColor(color)
			if pg.Verified {
				ui.Text(c, l10n.T("Verified")).FontSize(10).FontWeight(700).TextColor(color).Padding(1, 6).Radius(999).Border(1, color.Alpha(0.6))
			}
		})
	}
	if a.settings.AppTheme == "studio-paper" {
		a.studioPaperArtist(c, pg, stats, kind)
	} else {
		a.standardArtistMasthead(c, pg, stats, kind)
		a.artistHeaderActions(c, pg, false)
	}
	if len(pg.TopTracks) > 0 {
		a.section(c, l10n.T("Popular"))
	}
}

func (a *app) standardArtistMasthead(c *ui.Context, pg *spotify.ArtistPage, stats []string, kind func(ui.Color)) {
	p := a.pal
	if pg.Banner != "" {
		ui.Box(c).Height(300).Radius(16).Margin(0, 0, 22, 0).Shadow(0, 18, 40, -14, p.cardShade).Children(func() {
			a.coverFill(c, pg.Banner, 1600, 16)
			ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Radius(16).
				LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
					{Color: ui.RGBA(0, 0, 0, 0), At: 0.3},
					{Color: ui.RGBA(0, 0, 0, 0.55), At: 1},
				}})
			ui.Column(c).Absolute().Left(28).Right(28).Bottom(24).Gap(6).TextColor(white).Children(func() {
				kind(white.Alpha(0.85))
				ui.Text(c, pg.Name).FontSize(44).FontWeight(800).LetterSpacing(-0.8).SingleLine()
				if len(stats) > 0 {
					ui.Text(c, strings.Join(stats, " · ")).FontSize(13).TextColor(white.Alpha(0.8))
				}
			})
		})
	} else {
		ui.Row(c).Gap(28).AlignItems(ui.Center).Padding(0, 0, 22, 0).Children(func() {
			a.avatar(c, pg.Avatar, 200, p.hover)
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(8).Children(func() {
				kind(p.accent)
				ui.Text(c, pg.Name).FontSize(40).FontWeight(800).LetterSpacing(-0.8).MaxLines(2).LineHeight(1.15)
				if len(stats) > 0 {
					ui.Text(c, strings.Join(stats, " · ")).FontSize(13).TextColor(p.muted)
				}
			})
		})
	}
}

// Keep the same playback, radio and follow behavior in both layouts.
func (a *app) artistHeaderActions(c *ui.Context, pg *spotify.ArtistPage, wrap bool) {
	p := a.pal
	row := ui.Row(c).Gap(10)
	if wrap {
		row.Wrap().AlignItems(ui.Center)
	}
	row.Children(func() {
		if len(pg.TopTracks) > 0 {
			if pillButton(c.Key("play"), iconPlay, l10n.T("Play"), p.accent, p.onAccent).Clicked() {
				a.playFrom(spotify.HomeItem{Artist: &pg.ArtistCard}, pg.TopTracks, a.playStart(pg.TopTracks))
			}
			a.shuffleSwitch(c)
			label := l10n.T("Artist Radio")
			if a.radioStarting == radioName(pg.ID, pg.Name) {
				label = l10n.T("Starting…")
			}
			if pillButton(c.Key("radio"), iconRadio, label, p.hover.Over(p.bg), p.text).Clicked() {
				a.startRadio(pg.ID, pg.Name)
			}
		}
		icon, label := iconPlus, l10n.T("Follow")
		if pg.Followed {
			icon, label = iconCheck, l10n.T("Following")
		}
		if pillButton(c.Key("follow"), icon, label, p.hover.Over(p.bg), p.text).Clicked() {
			a.toggleFollow(pg)
		}
	})
}

// artistFooter follows an artist's top tracks: their releases, artists
// like them, and who they are.
func (a *app) artistFooter(c *ui.Context, pg *spotify.ArtistPage) {
	p := a.pal
	ui.Column(c).PaddingX(12).Children(func() {
		if len(pg.TopTracks) > 5 {
			label := l10n.T("Show more")
			if a.artistPopularExpanded {
				label = l10n.T("Show less")
			}
			ui.Row(c.Key("popular-more-row")).FillWidth().Justify(ui.Start).Margin(8, 0, 3, 0).Children(func() {
				b := ui.ButtonBase(c.Key("toggle-popular-tracks")).Label(label).
					Height(30).PaddingX(10).Radius(7).AlignItems(ui.Center)
				if b.Hovered() || b.Pressed() {
					b.Background(p.hover)
				}
				b.Children(func() { ui.Text(c, label).FontSize(13).FontWeight(650).TextColor(p.text) })
				if b.Clicked() {
					a.artistPopularExpanded = !a.artistPopularExpanded
				}
			})
		}
		cols := a.columns(c, 168)
		cards := func(list []spotify.Playlist) {
			ui.Grid(c).Columns(cols).GapX(20).GapY(28).Children(func() {
				for i := range list {
					a.playlistCard(c.Key(list[i].ID), &list[i])
				}
			})
		}
		if a.discographyArtist != pg.ID {
			a.discographyArtist, a.discographyFilter = pg.ID, ""
		}
		a.section(c, l10n.T("Discography"))
		filters := []struct {
			kind  spotify.ReleaseKind
			label string
			rs    *spotify.Releases
		}{
			{"", "Popular", nil},
			{spotify.KindAlbums, "Albums", &pg.Albums},
			{spotify.KindSingles, "Singles and EPs", &pg.Singles},
			{spotify.KindAppearsOn, "Appears On", &pg.AppearsOn},
			{spotify.KindFeaturedTracks, "Featured Tracks", nil},
		}
		ui.Row(c.Key("discography-filters")).Wrap().Gap(8).Margin(0, 0, 18, 0).Children(func() {
			for _, f := range filters {
				label := artistFeatureLabel(f.label)
				chip := ui.ButtonBase(c.Key(f.kind)).Label(label).Padding(7, 12).Radius(999)
				color := p.text
				if a.discographyFilter == f.kind {
					chip.Background(p.accent)
					color = p.onAccent
				} else {
					chip.Background(p.hover.Over(p.bg))
				}
				chip.Children(func() { ui.Text(c, label).TextColor(color).FontSize(13).FontWeight(600) })
				if chip.Clicked() {
					if a.discographyFilter != f.kind {
						pg.GuestTracksNearEnd = false
					}
					a.discographyFilter = f.kind
					if f.kind == spotify.KindFeaturedTracks && pg.GuestTracks.ReleaseIndex == 0 && pg.GuestTracks.AlbumOffset == 0 && len(pg.GuestTracks.Tracks) == 0 && pg.GuestTracksError == "" {
						a.loadGuestTracks(pg)
					}
					if f.kind == spotify.KindAppearsOn && !pg.AppearsOnLoaded && len(pg.AppearsOn.Items) == 0 && pg.AppearsOnError == "" {
						a.loadReleases(pg, f.kind)
					}
				}
			}
		})
		for _, f := range filters {
			if f.kind != a.discographyFilter {
				continue
			}
			if f.kind == spotify.KindFeaturedTracks {
				a.artistGuestTrackRows(c, pg)
				continue
			}
			items := pg.Popular
			if f.rs != nil {
				items = f.rs.Items
			}
			loading := a.loadingRel[pg.ID+"#"+string(f.kind)]
			if len(items) != 0 {
				cards(items)
			}
			switch {
			case loading:
				ui.Text(c, l10n.T("Loading.")).TextColor(p.muted).Padding(10, 0)
			case f.kind == spotify.KindAppearsOn && pg.AppearsOnError != "":
				ui.Text(c, pg.AppearsOnError).TextColor(p.muted).Padding(10, 0)
				wait := time.Until(pg.GuestTracksRetryAt)
				if wait > 0 {
					c.After(wait + time.Millisecond)
				}
				if motionButton(c.Key("retry-features"), l10n.T("Retry")).Disabled(wait > 0).Clicked() {
					a.loadReleases(pg, f.kind)
				}
			case len(items) == 0:
				ui.Text(c, l10n.T("No releases in this category")).TextColor(p.muted).Padding(10, 0)
			case f.kind == spotify.KindAppearsOn && !pg.AppearsOnLoaded:
				if motionButton(c.Key("load-more-appearances"), l10n.T("Load more appearances")).Margin(12, 0, 0, 0).Clicked() {
					a.loadReleases(pg, f.kind)
				}
			case f.rs != nil && f.rs.Total > len(items):
				label := l10n.T("Show all ") + plays(float64(f.rs.Total))
				if motionButton(c.Key("all-releases"), label).Margin(12, 0, 0, 0).Clicked() {
					a.loadReleases(pg, f.kind)
				}
			}
		}
		if len(pg.FeaturedOn) > 0 {
			a.section(c, l10n.T("Featured on"))
			cards(pg.FeaturedOn)
		}
		if len(pg.Related) > 0 {
			a.section(c, l10n.T("Related artists"))
			ui.Grid(c).Columns(a.columns(c, 150)).GapX(20).GapY(24).Children(func() {
				for i := range pg.Related {
					a.artistCard(c.Key(pg.Related[i].ID), &pg.Related[i])
				}
			})
		}
		a.artistAbout(c, pg)
	})
}

var (
	artistInstagramIcon = strokeIcon(`<rect x="3" y="3" width="18" height="18" rx="5"/><circle cx="12" cy="12" r="4"/><path d="M17.5 6.5h.01"/>`)
	artistXIcon         = strokeIcon(`<path d="M4 4h4l12 16h-4zM20 4l-7 8M11 12l-7 8"/>`)
	artistFacebookIcon  = strokeIcon(`<path d="M14 21v-8h3l.5-4H14V7c0-1 .4-2 2-2h2V2.5a15 15 0 0 0-3-.3c-3 0-5 1.8-5 5V9H7v4h3v8"/>`)
	artistWikipediaIcon = strokeIcon(`<path d="m3 6 5 13 4-9 4 9 5-13M2 6h4m12 0h4m-13 0h6"/>`)
	artistWebsiteIcon   = strokeIcon(`<circle cx="12" cy="12" r="9"/><path d="M3 12h18"/><ellipse cx="12" cy="12" rx="4" ry="9"/>`)
)

func artistLinkIcon(label string) *ui.SVG {
	switch label {
	case "Instagram":
		return artistInstagramIcon
	case "X":
		return artistXIcon
	case "Facebook":
		return artistFacebookIcon
	case "Wikipedia":
		return artistWikipediaIcon
	default:
		return artistWebsiteIcon
	}
}

func (a *app) artistAbout(c *ui.Context, pg *spotify.ArtistPage) {
	p := a.pal
	bio := strings.TrimSpace(pg.Bio)
	if bio == "" && len(pg.SocialLinks) == 0 {
		return
	}
	a.section(c, l10n.T("About [2]"))
	ui.Column(c.Key("artist-about-card")).Padding(20).Gap(14).Radius(16).
		Background(p.hover.Over(p.bg)).Border(1, p.text.Alpha(.12)).Children(func() {
		if bio != "" {
			ui.Text(c, pg.Name).FontSize(18).FontWeight(700).TextColor(p.text)
			ui.Text(c, bio).FontSize(14).TextColor(p.muted.Mix(p.text, .36)).
				MaxWidth(720).LineHeight(1.65)
		}
		if len(pg.SocialLinks) == 0 {
			return
		}
		if bio != "" {
			ui.Box(c).FillWidth().Height(1).Background(p.text.Alpha(.12))
		}
		ui.Text(c, l10n.T("Artist links")).FontSize(13).FontWeight(650).TextColor(p.text)
		ui.Row(c).Wrap().Gap(8).Children(func() {
			for _, link := range pg.SocialLinks {
				if pillButton(c.Key(link.URL), artistLinkIcon(link.Label), artistFeatureLabel(link.Label), p.bg, p.text).Clicked() {
					if err := mygo.Shell.OpenExternal(link.URL); err != nil {
						log.Printf("open artist link: %v", err)
					}
				}
			}
		})
	})
}

// artistCard is an artist's round picture with their name below: a click
// opens their page.
func (a *app) artistCard(c *ui.Context, ar *spotify.ArtistCard) {
	p := a.pal
	card := ui.ButtonBase(c).Column().Gap(10).AlignItems(ui.Stretch).FocusRing(false).Label(ar.Name)
	hovered := card.Hovered()
	card.Children(func() {
		art := ui.Box(c).AspectRatio(1).Radius(999)
		lift := ui.Pose{}
		if hovered {
			lift = ui.Pose{Y: -3}
			art.Shadow(0, 12, 28, -6, p.cardShade)
		} else {
			art.Shadow(0, 2, 8, -2, p.cardShade)
		}
		art.AnimatePose(lift, ui.Snappy)
		art.Children(func() { a.coverFill(c, ar.Avatar, 320, 999) })
		ui.Column(c).Gap(2).AlignItems(ui.Center).Children(func() {
			ui.Text(c, ar.Name).FontSize(13).FontWeight(500).SingleLine()
			ui.Text(c, l10n.T("Artist")).FontSize(12).TextColor(p.muted)
		})
	})
	if card.Clicked() {
		a.openArtist(ar.ID)
	}
}

// artistRow lists artists as cards, as many as fit across, in one row.
func (a *app) artistRow(c *ui.Context, list []spotify.ArtistCard) {
	cols := a.columns(c, 150)
	ui.Grid(c).Columns(cols).GapX(20).Children(func() {
		for i := range list[:min(len(list), cols)] {
			a.artistCard(c.Key(list[i].ID), &list[i])
		}
	})
}

// link is text that opens something when clicked, brighter under the
// pointer, as an artist's name or an album's in a line of credits.
func link(c *ui.Context, text string, size float32, color, hover ui.Color) ui.Element {
	b := ui.ButtonBase(c).FocusRing(false).Label(text).Shrink(1).MinWidth(0).Cursor(ui.CursorPointer)
	h := b.Hovered()
	if h {
		b.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 2, W: r.W, H: 1.5}, hover, 0)
		})
	}
	b.Children(func() {
		t := ui.Text(c, text).FontSize(size).SingleLine().Padding(0, 0, 2, 0)
		if h {
			t.TextColor(hover)
		} else {
			t.TextColor(color)
		}
	})
	return b
}

// artistLinks names artists, each a link to their page. Short of room, the
// last give way first, the first keeping their names whole, rather than
// each cut to a letter (H…, …, T…, …).
func (a *app) artistLinks(c *ui.Context, artists []spotify.Artist, size float32, color, hover ui.Color) ui.Element {
	return a.artistsFrom(c, artists, 0, size, color, hover)
}

// artistsFrom is artists from i on: the name of the i-th, which does not
// shrink but past the row, and the rest in a row of their own that does.
// A name sharing the shrinking at all, by a hair, ends in an ellipsis.
func (a *app) artistsFrom(c *ui.Context, artists []spotify.Artist, i int, size float32, color, hover ui.Color) ui.Element {
	row := ui.Row(c).Shrink(1).MinWidth(0).AlignItems(ui.Center)
	if i > 0 {
		row.Clip()
	}
	return row.Children(func() {
		if i >= len(artists) {
			return
		}
		ar := artists[i]
		if i > 0 {
			// A trailing space would be trimmed: the gap is a margin.
			ui.Text(c, ",").FontSize(size).TextColor(color).Shrink(0).Margin(0, size*0.3, 0, 0)
		}
		if link(c.Key("name"), ar.Name, size, color, hover).Shrink(0).MaxWidthPercent(100).Clicked() {
			if ar.ID != "" {
				a.openArtist(ar.ID)
			} else {
				a.search(ar.Name)
			}
		}
		if i+1 < len(artists) {
			a.artistsFrom(c.Key("rest"), artists, i+1, size, color, hover)
		}
	})
}

// followedArtists lists the artists the listener follows, in the sidebar.
func (a *app) followedArtists(c *ui.Context) {
	if len(a.followed) == 0 || a.settings.SidebarCollapsed {
		return
	}
	p := a.pal
	ui.Text(c, l10n.T("Followed artists")).FontSize(11.5).FontWeight(600).TextColor(p.faint).Margin(18, 4, 6, 10)
	artists := a.sidebarArtists()
	draw := func() {
		for i := range artists {
			ar := &artists[i]
			selected := a.route.page == pageArtist && a.route.artist == ar.ID && !a.nowPlaying
			b := a.sidebarLibraryItem(c, ar.ID, ar.Name, l10n.T("Artist"), selected, func(c *ui.Context) {
				a.coverFill(c, ar.Avatar, 200, 999)
			})
			if b.Clicked() {
				a.openArtist(ar.ID)
			}
		}
	}
	if a.libraryView().grid() {
		ui.Grid(c.Key("followed-grid")).Columns(2).Gap(6).Children(draw)
	} else {
		draw()
	}
}
