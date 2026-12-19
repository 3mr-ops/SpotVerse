package app

import (
	"errors"
	"github.com/egoist/mygo/ui"
	"time"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func artistFeatureLabel(label string) string {
	if l10n.Language() == l10n.LangAR {
		switch label {
		case "Appears On":
			return "إصدارات يشارك فيها"
		case "Featured Tracks":
			return "أغانٍ يشارك فيها"
		case "Load more tracks":
			return "تحميل المزيد من الأغاني"
		case "Guest tracks on other artists’ releases.":
			return "أغانٍ يشارك فيها هذا الفنان ضمن إصدارات فنانين آخرين."
		case "No guest tracks found in the releases checked so far.":
			return "لم تظهر أغانٍ مشتركة في الإصدارات التي فُحصت حتى الآن."
		case "Spotify did not return any guest tracks.":
			return "لم يعرض سبوتيفاي أي أغانٍ مشتركة."
		case "Spotify could not load guest tracks.":
			return "تعذّر تحميل الأغاني المشتركة من سبوتيفاي."
		case "Facebook":
			return "فيسبوك"
		case "Wikipedia":
			return "ويكيبيديا"
		}
	}
	return l10n.T(label)
}

func (a *app) loadGuestTracks(pg *spotify.ArtistPage) {
	uri := pg.ID
	key := uri + "#" + string(spotify.KindFeaturedTracks)
	releaseKey := uri + "#" + string(spotify.KindAppearsOn)
	if a.loadingRel[key] || a.loadingRel[releaseKey] || time.Now().Before(pg.GuestTracksRetryAt) {
		return
	}
	a.loadingRel[key] = true
	a.loadingRel[releaseKey] = true
	pg.GuestTracksError = ""
	before, snapshot, complete := pg.GuestTracks, pg.AppearsOn, pg.AppearsOnLoaded
	go func() {
		var err error
		if !before.HasMore(snapshot) && !complete {
			snapshot, err = spotify.MoreArtistAppearances(uri, snapshot)
			complete = err == nil && snapshot.Total <= len(snapshot.Items)
		}
		after := before
		if err == nil {
			after, err = spotify.ScanGuestTracks(uri, snapshot, before)
		}
		a.post(func() {
			delete(a.loadingRel, key)
			delete(a.loadingRel, releaseKey)
			if a.artists[uri] != pg {
				return
			}
			pg.GuestTracks, pg.AppearsOn, pg.AppearsOnLoaded = after, snapshot, complete
			if err != nil {
				noteArtistAppearanceThrottle(pg, err, time.Now())
				pg.GuestTracksError = artistAppearanceError(err)
				if pg.GuestTracksError == l10n.T("Spotify could not load more appearances.") {
					pg.GuestTracksError = artistFeatureLabel("Spotify could not load guest tracks.")
				}
			}
		})
	}()
}

func noteArtistAppearanceThrottle(pg *spotify.ArtistPage, err error, now time.Time) {
	var throttle *spotify.Throttled
	if errors.As(err, &throttle) {
		wait := throttle.Wait
		if wait <= 0 {
			wait = 30 * time.Second
		}
		pg.GuestTracksRetryAt = now.Add(wait)
	}
}

// A visible sentinel can start only one batch until it scrolls out of range.
// Sparse or failed scans never repeatedly request the same visible area.
func guestPrefetchNearEnd(pg *spotify.ArtistPage, near, ready bool) bool {
	if !near {
		pg.GuestTracksNearEnd = false
		return false
	}
	if !ready || pg.GuestTracksNearEnd {
		return false
	}
	pg.GuestTracksNearEnd = true
	return true
}

func (a *app) artistGuestTrackRows(c *ui.Context, pg *spotify.ArtistPage) {
	p := a.pal
	ui.Text(c, artistFeatureLabel("Guest tracks on other artists' releases.")).TextColor(p.muted).FontSize(13).Margin(0, 0, 14, 0)
	busy := a.loadingRel[pg.ID+"#"+string(spotify.KindAppearsOn)]
	tracks := pg.GuestTracks.Tracks
	if len(tracks) > 0 {
		ui.Grid(c.Key("featured-track-grid")).Columns(a.columns(c, 150)).GapX(14).GapY(14).Children(func() {
			for i, tr := range tracks {
				if a.artistGuestTrackCard(c.Key(tr.ID), tr) {
					a.playFrom(spotify.HomeItem{Artist: &pg.ArtistCard}, tracks, i)
				}
			}
		})
	}
	marker := ui.Box(c.Key("featured-track-sentinel")).FillWidth().Height(4).PassThrough()
	more := pg.GuestTracks.HasMore(pg.AppearsOn) || !pg.AppearsOnLoaded
	wait := time.Until(pg.GuestTracksRetryAt)
	coolingDown := wait > 0
	if coolingDown {
		c.After(wait + time.Millisecond)
	}
	ready := !busy && !coolingDown && more && pg.GuestTracksError == "" && len(tracks) > 0
	if guestPrefetchNearEnd(pg, marker.InViewMargin(200, 0), ready) {
		a.loadGuestTracks(pg)
		busy = true
	}
	if busy {
		ui.Text(c, l10n.T("Loading.")).TextColor(p.muted).Padding(10, 0)
		return
	}
	if pg.GuestTracksError != "" {
		ui.Text(c, pg.GuestTracksError).TextColor(p.muted).Padding(10, 0)
	}
	if len(tracks) == 0 && pg.GuestTracksError == "" {
		label := "No guest tracks found in the releases checked so far."
		if !more {
			label = "Spotify did not return any guest tracks."
		}
		ui.Text(c, artistFeatureLabel(label)).TextColor(p.muted).Padding(10, 0)
	}
	if more || pg.GuestTracksError != "" {
		label := artistFeatureLabel("Load more tracks")
		if pg.GuestTracksError != "" {
			label = l10n.T("Retry")
		}
		ui.Row(c).Justify(ui.Start).Margin(8, 0).Children(func() {
			if motionButton(c.Key("load-guest-tracks"), label).Disabled(coolingDown).Clicked() {
				pg.GuestTracksNearEnd = true
				a.loadGuestTracks(pg)
			}
		})
	}
}

func (a *app) artistGuestTrackCard(c *ui.Context, tr spotify.Track) bool {
	p := a.pal
	card := ui.ButtonBase(c).Label(tr.Name).Column().Gap(4).Padding(9).MinWidth(0).
		Radius(10).AlignItems(ui.Stretch).Justify(ui.Start).Disabled(!tr.Playable())
	highlight := p.text.Alpha(.04)
	if card.Hovered() || card.Focused() {
		highlight = p.hover
	}
	card.Background(highlight)
	card.Children(func() {
		ui.Box(c).AspectRatio(1).Radius(8).Margin(0, 0, 4, 0).Children(func() {
			a.coverFill(c, tr.Album.PicURL, 600, 8)
			if card.Hovered() && tr.Playable() {
				ui.Box(c).Absolute().Bottom(8).Right(8).Size(32, 32).Radius(999).
					Background(p.accent).Center().PassThrough().Children(func() {
					identityIcon(c, iconPlay).Size(15, 15).TextColor(p.onAccent).PassThrough()
				})
			}
		})
		ui.Text(c, tr.Name).SingleLine().MinWidth(0).FontSize(14).FontWeight(650).TextColor(p.text)
		ui.Text(c, tr.ArtistNamesOf()).SingleLine().MinWidth(0).FontSize(12).TextColor(p.muted)
	})
	return card.Clicked() && tr.Playable()
}
