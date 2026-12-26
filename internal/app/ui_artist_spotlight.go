package app

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// The overview supplies the newest entry of each category first. A year-only
// tie (or missing date) cannot prove which release won, so label it a feature.
func spotlightRelease(pg *spotify.ArtistPage) (best *spotify.Playlist, latest bool) {
	var candidates [3]*spotify.Playlist
	incomplete := false
	for i, r := range []*spotify.Releases{&pg.Albums, &pg.Singles, &pg.Compilations} {
		if len(r.Items) == 0 || r.Items[0].ID == "" || r.Items[0].Name == "" {
			incomplete = incomplete || r.Total > 0 || len(r.Items) > 0
			continue
		}
		pl := &r.Items[0]
		candidates[i] = pl
		if best == nil || pl.ReleaseDate > best.ReleaseDate {
			best = pl
		}
	}
	if best == nil {
		for i := range pg.Popular {
			if pg.Popular[i].ID != "" && pg.Popular[i].Name != "" {
				return &pg.Popular[i], false
			}
		}
		return nil, false
	}
	if incomplete || best.ReleaseDate == "" {
		return best, false
	}
	for _, other := range candidates {
		if other == nil || other.ID == best.ID {
			continue
		}
		if strings.HasPrefix(best.ReleaseDate, other.ReleaseDate) {
			return best, false
		}
	}
	return best, true
}

// A desktop spread has room for three columns of three hits. Compact and
// Studio Paper views retain their existing five-row disclosure.
func (a *app) artistCollapsedCount(c *ui.Context) int {
	w, _ := c.Size()
	if a.settings.AppTheme != "studio-paper" && w-a.sidebarSize()-a.materialCompanion.width >= 1160 {
		return 9
	}
	return 5
}

// The artist canvas starts under the title bar. The List keeps long discographies
// out of view when the user is at the top and retains back-navigation scroll.
func (a *app) artistSpotlightPage(c *ui.Context, pg *spotify.ArtistPage) {
	w, h := c.Size()
	w = max(1, w-a.sidebarSize()-a.materialCompanion.width)
	top, bottom := a.insets(c)
	pad := min(float32(38), max(14, w*.034))
	count := min(a.artistCollapsedCount(c), len(pg.TopTracks))
	if a.artistPopularExpanded {
		count = min(10, len(pg.TopTracks))
	}
	keys := func() []string {
		result := make([]string, count)
		for i := range result {
			result[i] = chosenKey(&pg.TopTracks[i], i)
		}
		return result
	}
	a.trackList.Reorder = nil
	a.chooseKeys(c, keys)
	a.underTop, a.underBottom = true, true
	ui.List(c.Key(a.route), &a.trackList, 2, func(index int) {
		if index == 1 {
			ui.Column(c).PaddingX(max(0, pad-12)).Children(func() {
				a.artistFooter(c, pg)
				a.endMark(c)
			})
			return
		}
		ui.Column(c.Key("artist-spotlight")).FillWidth().Children(func() {
			a.startMark(c)
			var art *artwork
			banner := a.appearanceArt(pg.ID, pg.Banner)
			widePhoto := banner != ""
			if a.art != nil && widePhoto {
				// Artist headers are not square album covers. Keep one bounded
				// landscape rendition; this is a cached decode, not a per-frame blur.
				art = a.art.get(spotify.Sized(banner, min(1400, artPixels(w, c.PixelScale()))), false)
			}
			if art != nil && art.failed {
				widePhoto = false
			}
			if a.art != nil && !widePhoto && pg.Avatar != "" {
				art = a.art.get(spotify.Sized(pg.Avatar, 600), false)
			}
			tint := a.pal.accent
			if art != nil && art.tint.A != 0 {
				tint = art.tint
			}
			bed := paletteSurface(a.pal.bg, tint, a.pal.text, .24)
			if c.Preferences().HighContrast {
				bed = a.pal.bg
			}
			height := artistHeaderHeight(w, h, widePhoto)
			a.spotlightHero(c, pg, art, widePhoto, bed, tint, w, height, pad, top)
			a.spotlightSongs(c, pg, bed, w, pad, count, keys)
		})
	}).Grow(1).Padding(0, 0, bottom+32, 0).ScrollbarInsets(top, 0, bottom, 0)
}

func (a *app) spotlightHero(c *ui.Context, pg *spotify.ArtistPage, art *artwork, widePhoto bool, bed, tint ui.Color, w, h, pad, top float32) {
	p := a.pal
	high := c.Preferences().HighContrast
	appearance := a.appearanceFor(pg.ID)
	ui.Box(c.Key("artist-panorama")).FillWidth().Height(h).Background(bed).Clip().Children(func() {
		overlay := func(stops []ui.GradientStop, angle float32) {
			ui.Box(c).Absolute().Top(0).Left(0).Bottom(0).Right(0).LinearGradient(ui.LinearGradient{Angle: angle, Stops: stops}).PassThrough()
		}
		bmp := bitmap(art)
		if widePhoto && bmp != nil {
			if appearance.Picture != "" && appearance.PhotoLayout.Set && !a.art.badAppearances[appearancePrefix+appearance.Picture] {
				iw, ih := bmp.Size()
				geom := artistPhotoGeometry(w, h, iw, ih, appearance.PhotoLayout, c.Direction() == ui.RightToLeft)
				paintArtistLayer(c.Key("artist-custom-picture"), bmp, geom.rect)
			} else {
				ui.Image(c, bmp).Absolute().Top(0).Bottom(0).Left(0).Right(0).Fit(ui.Cover).PassThrough()
			}
		} else {
			angle := float32(90)
			if c.Direction() == ui.RightToLeft {
				angle = 270
			}
			overlay([]ui.GradientStop{{Color: bed, At: 0}, {Color: bed.Mix(tint, .34), At: .66}, {Color: bed, At: 1}}, angle)
			if bmp != nil {
				s := min(h-top-24, w*.33)
				ui.Image(c, bmp).Absolute().Top(top+8).End(pad).Size(s, s).Fit(ui.Cover).Radius(14).PassThrough()
			}
		}
		// The horizontal scrim protects the name without darkening the face
		// at the opposite edge. The vertical one meets the exact shelf color.
		angle := float32(90)
		if c.Direction() == ui.RightToLeft {
			angle = 270
		}
		ink := paletteReadableOn(bed)
		shade := ui.RGB(4, 9, 15)
		if ink.R == 0 {
			shade = ui.RGB(248, 249, 250)
		}
		overlay([]ui.GradientStop{{Color: shade.Alpha(.72), At: 0}, {Color: shade.Alpha(.38), At: .4}, {Color: shade.Alpha(0), At: .82}}, angle)
		overlay([]ui.GradientStop{{Color: bed.Alpha(0), At: 0}, {Color: bed.Alpha(.08), At: .26}, {Color: bed.Alpha(.78), At: .79}, {Color: bed, At: 1}}, 180)
		var controls ui.Rect
		placedTitle := false
		if appearance.TitleLayout.Set && appearance.Wordmark != "" {
			logo := a.collectionWordmarkArt(c, pg.ID, min(1400, w))
			if bm := bitmap(logo); bm != nil {
				iw, ih := bm.Size()
				controls = artistTitleControlRegion(c, pg, w, h, pad)
				geom := artistTitleGeometry(w, h, top, iw, ih, appearance.TitleLayout, c.Direction() == ui.RightToLeft, logo.wordmarkBounds, controls)
				placedTitle = artistPositionedTitle(c, bm, logo.wordmarkInk, bed, high, geom, a.appearanceTitle(pg.ID, pg.Name))
			}
		}
		box := ui.Column(c.Key("artist-identity")).Absolute().Start(pad).Bottom(16).AlignItems(ui.Start).Gap(5)
		if placedTitle {
			box.Width(controls.W)
		} else {
			box.End(pad)
		}
		if high {
			box.Background(p.bg).Radius(9).Padding(8)
			ink = p.text
		}
		box.Children(func() {
			kind := l10n.T("Artist")
			if pg.Verified {
				kind += "  ·  " + l10n.T("Verified")
			}
			ui.Text(c, kind).FontSize(12).FontWeight(700).TextColor(ink)
			size := artistTitleSize(w, h)
			title := a.appearanceTitle(pg.ID, pg.Name)
			if !placedTitle && !a.collectionTitleWordmark(c, pg.ID, title, min(570, max(60, w*.62)), min(112, size*1.35), bed) {
				metadataText(c, a.appearanceTitle(pg.ID, pg.Name)).Role(ui.RoleHeading).Level(1).FontSize(size).FontWeight(800).LetterSpacing(-.7).LineHeight(1.02).MaxLines(2).TextColor(ink)
			}
			if facts := artistAudience(pg); len(facts) > 0 {
				ui.Text(c, strings.Join(facts, " · ")).FontSize(13).FontWeight(550).SingleLine().TextColor(ink)
			}
			// Compact circular controls retain actual actions, labels and keyboard focus.
			ui.Row(c).AlignItems(ui.Center).Gap(8).Margin(7, 0, 0, 0).Children(func() {
				action := func(k, label string, ic *ui.SVG, primary, active bool) bool {
					side := float32(36)
					if primary {
						side = 44
					}
					bg := bed.Mix(ink, .12)
					fg := ink
					if primary {
						bg, fg = ink, bed
					}
					if active {
						bg, fg = p.accent, p.onAccent
					}
					b := ui.ButtonBase(c.Key(k)).Size(side, side).Shrink(0).Radius(999).Center().Label(label).Tooltip(label).FocusRing(true)
					if b.Hovered() {
						bg = bg.Mix(fg, .14)
					}
					b.Background(bg).Border(1, ink.Alpha(.16)).Children(func() { identityIcon(c, ic).Size(17, 17).TextColor(fg) })
					return b.Clicked()
				}
				if len(pg.TopTracks) > 0 {
					if action("play", l10n.T("Play"), iconPlay, true, false) {
						a.playFrom(spotify.HomeItem{Artist: &pg.ArtistCard}, pg.TopTracks, a.playStart(pg.TopTracks))
					}
					label := l10n.T("Enable shuffle")
					if a.pl.Shuffle() {
						label = l10n.T("Disable shuffle")
					}
					if action("shuffle", label, iconShuffle, false, a.pl.Shuffle()) {
						a.pl.ToggleShuffle()
					}
					label = l10n.T("Artist Radio")
					if a.radioStarting == radioName(pg.ID, pg.Name) {
						label = l10n.T("Starting…")
					}
					if action("radio", label, iconRadio, false, false) {
						a.startRadio(pg.ID, pg.Name)
					}
				}
				ic, label := iconPlus, l10n.T("Follow")
				if pg.Followed {
					ic, label = iconCheck, l10n.T("Following")
				}
				if action("follow", label, ic, false, pg.Followed) {
					a.toggleFollow(pg)
				}
				if a.canCustomize(pg.ID) && action("customize", l10n.T("Customize appearance"), iconEdit, false, false) {
					a.beginAppearance(pg.ID, pg.Name)
				}
			})
		})
	})
}

func (a *app) spotlightSongs(c *ui.Context, pg *spotify.ArtistPage, bed ui.Color, w, pad float32, count int, keys func() []string) {
	p := a.pal
	release, latest := spotlightRelease(pg)
	horizontal := w >= 820 && release != nil && count > 0
	featureWidth := min(float32(338), max(230, w*.27))
	available := w - 2*pad
	if horizontal {
		available -= featureWidth + 24
	}
	cols := max(1, min(4, int((available+12)/(238+12))))
	cols = min(cols, max(1, (count+2)/3))
	ui.Column(c.Key("artist-music-shelf")).FillWidth().LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{{Color: bed, At: 0}, {Color: bed, At: .12}, {Color: p.bg, At: 1}}}).Padding(10, pad, 4, pad).Children(func() {
		build := func() {
			if release != nil {
				f := ui.Column(c.Key("feature")).Gap(8).MinWidth(0)
				if horizontal {
					f.Width(featureWidth).Shrink(0)
				}
				f.Children(func() {
					title := "Featured release"
					if latest {
						title = "Latest release"
					}
					a.spotlightSection(c, l10n.T(title))
					cvr := min(float32(134), max(68, w*.09))
					if !horizontal {
						cvr = min(90, cvr)
					}
					card := ui.ButtonBase(c.Key("open-release")).Label(a.appearanceTitle(release.ID, release.Name)).AlignItems(ui.Center).Justify(ui.Start).Gap(13).MinWidth(0).Radius(9)
					if card.Hovered() {
						card.Background(p.hover)
					}
					clicked, handled := card.Clicked(), false
					card.Children(func() {
						art := ui.Box(c).Size(cvr, cvr).Radius(8).Shrink(0)
						m, used := a.collectionArtworkSource(c, release, art, 8, clicked, true)
						handled = used
						art.Children(func() { a.listArt(c, release, int(cvr), 8, m) })
						ui.Column(c).MinWidth(0).Grow(1).Basis(0).Gap(5).Children(func() {
							metadataText(c, a.appearanceTitle(release.ID, release.Name)).FontSize(16).FontWeight(700).MaxLines(2).TextColor(p.text)
							if info := release.DisplayNote(); info != "" {
								ui.Text(c, info).FontSize(12).TextColor(p.muted).SingleLine()
							}
						})
					})
					if clicked && !handled {
						a.goTo(route{page: pagePlaylist, playlist: release.ID})
					}
				})
			}
			if count == 0 {
				return
			}
			s := ui.Column(c.Key("songs")).Gap(8).MinWidth(0)
			if horizontal {
				s.Grow(1).Basis(0)
			}
			s.Children(func() {
				a.spotlightSection(c, l10n.T("Top songs"))
				ui.Row(c.Key("track-columns")).Gap(12).AlignItems(ui.Start).Children(func() {
					rows := (count + cols - 1) / cols
					for j := 0; j < cols; j++ {
						col := j
						ui.Column(c.Key(col)).Grow(1).Basis(0).MinWidth(0).Gap(3).Children(func() {
							for i := col * rows; i < min(count, (col+1)*rows); i++ {
								a.spotlightTrack(c.Key(i), pg, i, keys)
							}
						})
					}
				})
			})
		}
		if horizontal {
			ui.Row(c).FillWidth().Gap(24).AlignItems(ui.Start).Children(build)
		} else {
			ui.Column(c).FillWidth().Gap(15).Children(build)
		}
	})
}

func (a *app) spotlightSection(c *ui.Context, title string) {
	ui.Text(c, title).Role(ui.RoleHeading).Level(2).FontSize(17).FontWeight(750).TextColor(a.pal.text)
}

func (a *app) spotlightTrack(c *ui.Context, pg *spotify.ArtistPage, i int, keys func() []string) {
	tr := &pg.TopTracks[i]
	p := a.pal
	key := chosenKey(tr, i)
	row := ui.ButtonBase(c).Height(48).FillWidth().Gap(9).PaddingX(4).MinWidth(0).Radius(7).AlignItems(ui.Center).Label(tr.Name).PopoverMenu(a.rowItems(pg.TopTracks, "", i, key), a.frostedContextMenu())
	playing := isCurrentTrackRow(a.pl.Current(), tr, false)
	switch {
	case a.chosen.Has(key):
		row.Background(p.accent.Alpha(.16))
	case playing:
		row.Background(p.accent.Alpha(.09))
	case row.Hovered():
		row.Background(p.hover)
	}
	if !tr.Playable() {
		row.Opacity(.48)
	}
	row.Children(func() {
		art := ui.Box(c.Key("art")).Size(37, 37).Shrink(0)
		art.Children(func() {
			a.cover(c, tr.Album.PicURL, 64, 37, 5)
			if playing {
				ui.Box(c).Absolute().Top(0).Left(0).Bottom(0).Right(0).Center().Radius(5).Background(ui.RGBA(0, 0, 0, .58)).PassThrough().Children(func() { a.nowPlayingBars(c) })
			}
		})
		album, count := a.trackRowMetadata(tr)
		ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(2).Children(func() {
			fg := p.text
			if playing {
				fg = p.accent
			}
			metadataText(c, tr.Name).SingleLine().FontSize(13.5).FontWeight(650).TextColor(fg)
			ui.Row(c).MinWidth(0).Gap(5).AlignItems(ui.Center).Children(func() {
				if album.Name != "" {
					if album.ID == "" {
						metadataText(c, album.Name).SingleLine().FontSize(11).TextColor(p.muted)
					} else {
						clicked := link(c.Key("album"), album.Name, 11, p.muted, p.text).Clicked()
						if clicked || a.collectionMotion != nil {
							pl := &spotify.Playlist{ID: album.ID, Name: album.Name, CoverURL: tr.Album.PicURL}
							if !a.collectionOpenFromArtwork(c, pl, art, 5, clicked, nil, false, false) && clicked {
								a.goTo(route{page: pagePlaylist, playlist: album.ID})
							}
						}
					}
				} else if len(tr.Artists) > 0 {
					a.artistLinks(c.Key("by"), tr.Artists, 11, p.muted, p.text)
				}
				if count != "" {
					ui.Text(c, count).Direction(ui.LeftToRight).SingleLine().FontFeatures("tnum").FontSize(10).TextColor(p.muted)
				} else if album.Name == "" && len(tr.Artists) == 0 && tr.Length() > 0 {
					ui.Text(c, clock(tr.Length())).FontSize(11).TextColor(p.muted)
				}
			})
		})
		if tr.Video && tr.Playable() && a.mvTag(c.Key("mv"), tr).Clicked() {
			a.playMV(a.routeItem(), pg.TopTracks, i)
		}
		if a.liked[libraryID(tr)] || row.Hovered() {
			a.likeButton(c.Key("like"), tr, 13, p.muted)
		}
		m := iconButton(c.Key("menu"), iconMore, 14, p.muted, l10n.T("More")).Shrink(0)
		m.Menu(a.rowItems(pg.TopTracks, "", i, key))
	})
	if row.Clicked() && a.pick(row.ClickModifiers(), key, keys) && tr.Playable() {
		a.playFrom(spotify.HomeItem{Artist: &pg.ArtistCard}, pg.TopTracks, i)
	}
}
