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

// The cover and recording identity are the page introduction. In narrow
// windows the same actions move below them, rather than crowding the title.
func (a *app) studioPaperRelease(c *ui.Context, pl *spotify.Playlist, orig []int, width float32) {
	p := a.pal
	mat, rule := ui.Hex("#fffaf3"), p.hairline
	ink, muted := studioPaperInk, studioPaperMuted
	if c.Preferences().HighContrast {
		mat, rule, ink, muted = p.bg, p.text, p.text, p.text
	}
	const cover = 212 // keep the existing thumbnail tier at every DPI
	wide := width >= 705
	kind, facts := studioPaperReleaseFacts(pl)
	actions := func() { a.playlistActions(c, pl, orig) }
	ui.Column(c.Key("paper-release")).FillWidth().Gap(10).Margin(0, 0, 10, 0).Children(func() {
		ui.Row(c.Key("paper-release-meta")).FillWidth().AlignItems(ui.Center).Gap(20).Padding(3, 0, 0, 0).Children(func() {
			ui.Box(c.Key("paper-mat")).Size(cover+10, cover+10).Shrink(0).Padding(5).
				Radius(4).Background(mat).Border(1, rule).Children(func() { a.playlistHeaderArt(c, pl, cover, 2) })
			ui.Column(c.Key("paper-credits")).Grow(1).Basis(0).MinWidth(0).Gap(5).Children(func() {
				if !a.collectionTitleWordmark(c, pl.ID, a.appearanceTitle(pl.ID, pl.DisplayName()), min(510, max(64, width-250)), 64, mat) {
					studioPaperPageTitle(c, a.appearanceTitle(pl.ID, pl.DisplayName()), min(45, max(32, width*.047)), ink)
				}
				if len(pl.Artists) > 0 {
					a.artistLinks(c.Key("by"), pl.Artists, 15, ink, p.accent)
				} else if pl.Creator.Nickname != "" {
					metadataText(c, pl.Creator.Nickname).FontSize(15).FontWeight(600).TextColor(ink)
				}
				studioPaperPageFacts(c, append([]string{kind}, facts...), muted)
				if d := strings.TrimSpace(pl.Description); d != "" {
					metadataText(c, strings.ReplaceAll(d, "\n", " ")).FontSize(12.5).TextColor(muted).MaxLines(2).LineHeight(1.4)
				}
				if wide {
					actions()
				}
			})
		})
		if !wide {
			actions()
		}
	})
}

func studioPaperPageTitle(c *ui.Context, name string, size float32, ink ui.Color) ui.Element {
	title := metadataText(c, name).FontSize(size).FontWeight(700).LineHeight(1.13).TextColor(ink).
		Role(ui.RoleHeading).Level(1)
	if c.Direction() != ui.RightToLeft && lyricDirection(name) != ui.RightToLeft {
		title.Font("Georgia, Times New Roman, " + appFont()).LetterSpacing(-.45)
	}
	return title
}

func studioPaperPageFacts(c *ui.Context, facts []string, ink ui.Color) {
	if len(facts) == 0 {
		return
	}
	metadataText(c, strings.Join(facts, " · ")).FontSize(12.5).LineHeight(1.4).FontFeatures("tnum").TextColor(ink)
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
	if pl.ReleaseDate != "" {
		facts = append(facts, pl.ReleaseDate)
	} else if y, err := strconv.Atoi(year); err == nil && len(year) == 4 && y > 0 {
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
