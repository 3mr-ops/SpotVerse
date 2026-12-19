package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const playlistAuditBatch = 40

type playlistAuditEntry struct {
	name, artist    string
	first, repeated int
}

type playlistAuditReport struct {
	available                         bool
	name                              string
	loaded, total, identified, offset int
	repeats                           []playlistAuditEntry
}

func canAuditPlaylist(pl *spotify.Playlist) bool {
	return pl != nil && strings.HasPrefix(pl.ID, "spotify:playlist:")
}

func auditTrackID(tr *spotify.Track) string {
	if tr.Episode || tr.Video {
		return ""
	}
	id := strings.TrimPrefix(libraryID(tr), "spotify:track:")
	if id == "" || strings.ContainsFunc(id, func(r rune) bool {
		return r < '0' || (r > '9' && r < 'A') || (r > 'Z' && r < 'a') || r > 'z'
	}) {
		return ""
	}
	return id
}

func auditPlaylist(pl *spotify.Playlist) playlistAuditReport {
	if !canAuditPlaylist(pl) {
		return playlistAuditReport{}
	}
	r := playlistAuditReport{available: true, name: pl.DisplayName(), loaded: len(pl.Tracks), total: max(len(pl.Tracks), pl.TrackCount)}
	first := make(map[string]int, len(pl.Tracks))
	for i := range pl.Tracks {
		tr := &pl.Tracks[i]
		id := auditTrackID(tr)
		if id == "" {
			continue
		}
		r.identified++
		pos := i + 1
		if old, ok := first[id]; ok {
			name := tr.Name
			if name == "" {
				name = pl.Tracks[old-1].Name
			}
			r.repeats = append(r.repeats, playlistAuditEntry{name, tr.ArtistNames(), old, pos})
		} else {
			first[id] = pos
		}
	}
	return r
}

func (a *app) playlistAuditPage(c *ui.Context) {
	r, p := &a.playlistAudit, a.pal
	a.scrollPage(c, "playlist-audit", func() {
		if motionButton(c.Key("audit-back"), l10n.T("Back to playlist")).Clicked() {
			a.back()
		}
		a.heading(c, l10n.T("Playlist audit"), "")
		if !r.available {
			ui.Text(c, l10n.T("The playlist is no longer loaded.")).TextColor(p.muted)
			return
		}
		metadataText(c, r.name).FontSize(18).FontWeight(650).MaxLines(2)
		ui.Text(c, l10n.T("Only loaded entries are checked. Nothing is changed.")).TextColor(p.muted).FontSize(13).MaxLines(3)
		scope := fmt.Sprintf(l10n.T("Loaded entries: %d"), r.loaded)
		if r.total > r.loaded {
			scope = fmt.Sprintf(l10n.T("Loaded entries: %d of %d"), r.loaded, r.total)
		}
		ui.Text(c, scope).TextColor(p.muted).FontSize(13).Margin(2, 0, 9, 0)
		if r.identified == 0 {
			ui.Text(c, l10n.T("No identifiable songs loaded.")).TextColor(p.text)
			return
		}
		if len(r.repeats) == 0 {
			ui.Text(c, l10n.T("No exact repeats found in the loaded songs.")).TextColor(p.text).MaxLines(3)
			return
		}
		ui.Text(c, fmt.Sprintf(l10n.T("Repeated entries: %d"), len(r.repeats))).TextColor(p.text).FontWeight(700)
		end := min(len(r.repeats), r.offset+playlistAuditBatch)
		for _, entry := range r.repeats[r.offset:end] {
			ui.Column(c.Key(entry.repeated)).FillWidth().Padding(8, 10).Gap(3).Margin(3, 0, 0, 0).Radius(7).Background(p.hover).Children(func() {
				name := entry.name
				if name == "" {
					name = l10n.T("songKind")
				}
				metadataText(c, name).FontWeight(650).MaxLines(2)
				if entry.artist != "" {
					metadataText(c, entry.artist).TextColor(p.muted).FontSize(12).MaxLines(2)
				}
				ui.Text(c, fmt.Sprintf(l10n.T("First: %d \u00b7 Repeat: %d"), entry.first, entry.repeated)).TextColor(p.muted).FontSize(12).FontFeatures("tnum")
			})
		}
		a.auditPagination(c.Key("audit-pages"), r, end)
	})
}

func (a *app) auditPagination(c *ui.Context, r *playlistAuditReport, end int) {
	ui.Row(c).Wrap().Gap(8).Margin(9, 0, 0, 0).Children(func() {
		if r.offset > 0 && motionButton(c.Key("prev"), l10n.T("Previous")).Clicked() {
			r.offset -= playlistAuditBatch
			a.pageScroll = ui.ScrollState{}
			a.redraw()
		}
		if end < len(r.repeats) && motionButton(c.Key("next"), l10n.T("Show more repeats")).Clicked() {
			r.offset = end
			a.pageScroll = ui.ScrollState{}
			a.redraw()
		}
	})
}
