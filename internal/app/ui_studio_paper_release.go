package app

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// studioPaperRelease reads like a sleeve: an unaltered cover in a small
// mat, a dominant title, linked artist credits, then the release facts.
// Keep artwork requests and the playback/library toolbar shared.
func (a *app) studioPaperRelease(c *ui.Context, pl *spotify.Playlist, orig []int, width float32) {
	p := a.pal
	surface, mat, rule := ui.Hex("#fff6e8"), ui.Hex("#fffaf3"), ui.Hex("#b7a08a")
	ink, muted := studioPaperInk, studioPaperMuted
	if c.Preferences().HighContrast {
		surface, mat, rule, ink, muted = p.bg, p.bg, p.text, p.text, p.text
	}
	const cover = 212 // match the standard header's request tier at every DPI
	kind, facts := studioPaperReleaseFacts(pl)
	ui.Row(c.Key("paper-release")).FillWidth().AlignItems(ui.Center).Gap(27).
		Margin(0, 0, 22, 0).Padding(18, 21, 18, 18).Radius(7).Background(surface).Border(1, rule).Children(func() {
		ui.Box(c.Key("paper-mat")).Size(cover+16, cover+16).Shrink(0).Padding(8).
			Radius(4).Background(mat).Border(1, rule).Children(func() { a.playlistHeaderArt(c, pl, cover, 2) })
		ui.Column(c.Key("paper-credits")).Grow(1).Basis(0).MinWidth(0).Gap(6).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Box(c).Width(20).Height(2).Shrink(0).Background(p.accent).PassThrough()
				ui.Text(c, kind).FontSize(12).FontWeight(700).TextColor(p.accent)
			})
			title := metadataText(c, pl.DisplayName()).FontSize(min(53, max(36, width*.056))).FontWeight(700).
				MaxLines(2).LineHeight(1.11).TextColor(ink)
			if c.Direction() != ui.RightToLeft && lyricDirection(pl.DisplayName()) != ui.RightToLeft {
				title.Font("Georgia, Times New Roman, " + appFont()).LetterSpacing(-.65)
			}
			if len(pl.Artists) > 0 {
				a.artistLinks(c.Key("by"), pl.Artists, 17, ink, p.accent)
			} else if pl.Creator.Nickname != "" {
				metadataText(c, pl.Creator.Nickname).FontSize(17).FontWeight(600).TextColor(ink).MaxLines(1)
			}
			if len(facts) > 0 {
				ui.Row(c).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
					for _, f := range facts {
						ui.Box(c).Padding(3, 8).Radius(4).Background(mat).Border(.7, rule).Children(func() {
							ui.Text(c, f).Direction(lyricDirection(f)).FontSize(12).FontFeatures("tnum").TextColor(muted)
						})
					}
				})
			}
			if d := strings.TrimSpace(pl.Description); d != "" {
				metadataText(c, strings.ReplaceAll(d, "\n", " ")).FontSize(12.5).TextColor(muted).MaxLines(2).LineHeight(1.4)
			}
			ui.Box(c).FillWidth().Height(1).Margin(4, 0, 0, 0).Background(rule).PassThrough()
			a.playlistActions(c, pl, orig)
		})
	})
}

// Edition metadata comes directly from the album. Never call a partial
// listing or a track with unknown duration the length of the release.
func studioPaperReleaseFacts(pl *spotify.Playlist) (string, []string) {
	kind := l10n.T("Album")
	note := strings.TrimSpace(pl.Note)
	year, qualifier, hasQualifier := strings.Cut(note, " · ")
	if !hasQualifier {
		qualifier = note
	}
	switch qualifier {
	case "Album", "Single", "EP", "Compilation":
		kind = l10n.T(qualifier)
	}
	facts := make([]string, 0, 3)
	if y, err := strconv.Atoi(year); err == nil && len(year) == 4 && y > 0 {
		facts = append(facts, year)
	}
	count := max(len(pl.Tracks), pl.TrackCount)
	if count > 0 {
		facts = append(facts, l10n.Count("songCount", count))
	}
	if count == 0 || len(pl.Tracks) != count {
		return kind, facts
	}
	var total time.Duration
	for i := range pl.Tracks {
		if d := pl.Tracks[i].Length(); d > 0 {
			total += d
		} else {
			return kind, facts
		}
	}
	if total >= time.Minute {
		facts = append(facts, listened(total))
	} else {
		facts = append(facts, fmt.Sprintf(l10n.T("%d s"), max(1, int(total.Seconds()))))
	}
	return kind, facts
}
