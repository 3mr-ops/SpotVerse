package app

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
)

var lyricQuoteIcon = strokeIcon(`<rect x="3" y="4" width="18" height="16" rx="3"/><path d="M8 13h3v-3H8v3l-1 2m7-2h3v-3h-3v3l-1 2"/>`)

func (a *app) lyricQuoteButton(c *ui.Context) {
	tr := a.pl.Current()
	lines, loaded := a.pl.Lyrics()
	if !a.nowPlaying || a.npPane != paneLyrics || tr == nil || tr.Episode || !loaded || len(lines) < 2 {
		return
	}
	label := l10n.T("Lyric Quote Studio")
	if !iconButton(c.Key("lyric-quote"), lyricQuoteIcon, 17, white.Alpha(.86), label).Expanded(a.lyricQuote.open).Clicked() {
		return
	}
	total := 0
	for _, line := range lines {
		if strings.TrimSpace(line.Text) != "" {
			total++
		}
	}
	if total < 2 {
		a.toast = l10n.T("No lyric excerpt is available")
		return
	}
	start := 0
	if !lines[0].Unsynced {
		start = max(0, lyrics.Index(lines, a.pl.SongPosition())) / quotePageSize
	}
	a.lyricsFind.open = false
	a.lyricQuote = lyricQuoteState{open: true, first: &lines[0], songID: tr.ID, total: total, page: start, dirty: true}
}

func (a *app) lyricQuoteCurrent() bool {
	tr := a.pl.Current()
	lines, loaded := a.pl.Lyrics()
	return a.nowPlaying && a.npPane == paneLyrics && tr != nil && !tr.Episode &&
		loaded && len(lines) > 0 && tr.ID == a.lyricQuote.songID && &lines[0] == a.lyricQuote.first
}

func (a *app) lyricQuoteStudio(c *ui.Context) {
	s := &a.lyricQuote
	if !s.open || !a.lyricQuoteCurrent() {
		if s.first != nil {
			*s = lyricQuoteState{}
		}
		return
	}
	tr := a.pl.Current()
	lines, _ := a.pl.Lyrics()
	ui.DialogBase(c.Key("lyric-quote-dialog"), &s.open, func(backdrop, panel ui.Element) {
		p := a.pal
		w, h := c.Size()
		backdrop.Background(ui.RGBA(0, 0, 0, .56))
		width := min(830, max(0, w-28))
		panel.Direction(c.Direction()).Width(width).MaxHeight(max(0, h-26)).Padding(15).Radius(19).Gap(8).
			Background(p.bg).Border(1, p.hairline).Label(l10n.T("Lyric Quote Studio"))
		a.liquidDialogSurface(panel)
		ui.Row(c.Key("head")).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, l10n.T("Lyric Quote Studio")).Grow(1).MinWidth(0).FontSize(20).FontWeight(750)
			if motionButton(c.Key("close"), l10n.T("Close quote studio")).AutoFocus().Clicked() {
				s.open = false
			}
		})
		if !s.open {
			return
		}

		var cover *ui.Bitmap
		var albumTint ui.Color
		if art := a.lyricQuoteCachedCover(tr.Album.PicURL); art != nil {
			cover, albumTint = art.bmp, art.tint
		}
		dir := c.Direction()
		var card lyricQuoteCard
		ui.Scroll(c.Key("body")).Shrink(1).MinHeight(0).Padding(3, 5).Gap(15).Children(func() {
			ui.Row(c.Key("track-credit")).FillWidth().AlignItems(ui.Center).Gap(13).
				Background(p.sidebar).Border(1, p.hairline).Radius(12).Padding(9, 12).Children(func() {
				quoteArtwork(c.Key("album-art"), cover, 58, 6, p.sidebar.Mix(p.accent, .14), p.accent, false)
				ui.Column(c.Key("track-info")).Grow(1).Basis(0).MinWidth(0).Gap(2).Children(func() {
					ui.Text(c.Key("title"), tr.Name).FillWidth().Direction(lyricDirection(tr.Name)).
						TextAlign(quoteTextAlign(tr.Name, ui.Start, dir)).FontSize(19).FontWeight(750).TextColor(p.text)
					artist := tr.ArtistNames()
					ui.Text(c.Key("artist"), artist).FillWidth().Direction(lyricDirection(artist)).
						TextAlign(quoteTextAlign(artist, ui.Start, dir)).FontSize(13).TextColor(p.muted)
				})
			})
			var layout ui.Element
			if width < 670 {
				layout = ui.Column(c.Key("layout")).FillWidth().Gap(10)
			} else {
				layout = ui.Row(c.Key("layout")).FillWidth().Gap(12).AlignItems(ui.Start)
			}
			layout.Children(func() {
				left := ui.Column(c.Key("select")).Grow(1).MinWidth(0).Gap(7)
				if width < 670 {
					left.FillWidth()
				} else {
					left.Basis(0)
				}
				left.Children(func() {
					ui.Text(c, l10n.T("Pick up to 4 lines (160 characters)")).FontSize(13).FontWeight(650)
					for i := s.page * quotePageSize; i < min(len(lines), (s.page+1)*quotePageSize); i++ {
						line := lines[i].Text
						chosen := slices.Contains(s.selected, i)
						if strings.TrimSpace(line) == "" {
							continue
						}
						d := lyricDirection(line)
						row := ui.ButtonBase(c.Key(i)).Role(ui.RoleCheckBox).Checked(chosen).Label(line).FillWidth().
							MinHeight(34).Padding(7, 9).Gap(8).AlignItems(ui.Center).Radius(7).FocusRing(true).
							Disabled(!quoteEligible(line))
						if chosen || row.Hovered() {
							row.Background(p.accent.Alpha(.14).Over(p.bg))
						}
						row.Children(func() {
							mark := ui.Box(c).Size(13, 13).Radius(3).Shrink(0).Border(1, p.muted)
							if chosen {
								mark.Background(p.accent).Border(1, p.accent)
							}
							align := ui.Start
							if d != c.Direction() {
								align = ui.End
							}
							ui.Text(c, line).Direction(d).TextAlign(align).Grow(1).MinWidth(0).MaxLines(2).FontSize(13)
						})
						if row.Clicked() {
							s.choose(lines, i)
						}
					}
					prev, next := navChevrons(c)
					ui.Row(c.Key("pages")).Gap(4).AlignItems(ui.Center).Children(func() {
						if iconButton(c, prev, 14, p.text, l10n.T("Previous lyric lines")).Disabled(s.page == 0).Clicked() {
							s.page--
						}
						if iconButton(c, next, 14, p.text, l10n.T("Next lyric lines")).Disabled((s.page+1)*quotePageSize >= len(lines)).Clicked() {
							s.page++
						}
						if motionButton(c.Key("clear"), l10n.T("Clear selection")).Disabled(len(s.selected) == 0).Clicked() {
							s.selected, s.limitHit, s.dirty = nil, false, true
						}
					})
					if s.limitHit {
						ui.Text(c, l10n.T("Choose a shorter excerpt, not the whole track.")).FontSize(12).TextColor(p.text)
					}
					styleName := l10n.T(lyricQuoteStyles[s.style].name)
					names := make([]string, len(lyricQuoteStyles))
					for i := range lyricQuoteStyles {
						names[i] = l10n.T(lyricQuoteStyles[i].name)
					}
					if ui.Select(c.Key("style"), &styleName, names).Label(l10n.T("Quote style")).FillWidth().Changed() {
						if i := slices.Index(names, styleName); i >= 0 {
							s.style, s.dirty = i, true
						}
					}
					s.chooseTypography(c.Key("typography"), p)
					square, story := l10n.T("Square"), l10n.T("Story")
					format := square
					if s.story {
						format = story
					}
					if ui.Select(c.Key("format"), &format, []string{square, story}).Label(l10n.T("Image format")).FillWidth().Changed() {
						s.story, s.dirty = format == story, true
					}
				})
				card = lyricQuoteCard{
					title: tr.Name, artist: tr.ArtistNames(), style: s.style, cover: cover,
					palette: s.palette, typeface: s.typeface, alignment: s.alignment,
					mark: s.watermarkMode == quoteWatermarkBrand, story: s.story, rtl: dir == ui.RightToLeft,
				}
				if s.palette == quoteAlbumPalette {
					card.albumTint = albumTint
				}
				if s.watermarkMode == quoteWatermarkCustom {
					card.watermark = strings.TrimSpace(s.customWatermark)
				}
				for _, i := range s.selected {
					card.lines = append(card.lines, lines[i].Text)
				}
				specChanged := card.title != s.previewTitle || card.artist != s.previewArtist || card.rtl != s.previewRTL ||
					card.albumTint != s.previewTint || card.cover != s.previewCover
				if s.dirty || specChanged {
					s.preview = nil
					s.previewTitle, s.previewArtist, s.previewRTL, s.previewTint = card.title, card.artist, card.rtl, card.albumTint
					s.previewCover = card.cover
					if img, err := card.renderFrame(1, true); err == nil {
						s.preview = ui.NewBitmap(img)
					}
					s.dirty = false
				}
				right := ui.Column(c.Key("preview-col")).Gap(7).AlignItems(ui.Center)
				if width < 670 {
					right.FillWidth()
				} else {
					right.Width(317).Shrink(0)
				}
				right.Children(func() {
					if s.preview != nil {
						frame := max(1, min(292, width-64))
						if s.story {
							frame = min(frame, 234)
						}
						ui.Image(c.Key("preview"), s.preview).Size(frame, frame*float32(card.height())/quoteWidth).
							Fit(ui.Contain).Radius(4).Label(l10n.T("Quote preview"))

					} else if strings.TrimSpace(card.title) == "" || strings.TrimSpace(card.artist) == "" {
						ui.Text(c, l10n.T("Track and artist credits are required.")).FontSize(13).TextColor(p.muted).Padding(12)
					} else {
						ui.Text(c, l10n.T("This text does not fit. Try a shorter excerpt or Story format.")).FontSize(13).TextColor(p.muted).Padding(12)
					}
					if len(card.lines) == 0 && s.preview != nil {
						ui.Text(c, l10n.T("Pick lines to preview a quote card.")).FontSize(12).TextColor(p.muted)
					}
					s.customization(c.Key("customization"), p, albumTint)
					if s.dirty {
						c.AnimationFrame()
					}
				})
			})
		})
		ui.Row(c.Key("export")).FillWidth().Wrap().Gap(6).Justify(ui.End).Children(func() {
			disabled := len(card.lines) == 0 || s.preview == nil || s.dirty || a.quoteExporting
			if motionButton(c.Key("copy"), l10n.T("Copy quote image")).Disabled(disabled).Clicked() {
				a.exportLyricQuote(card, false)
			}
			if motionPrimaryButton(c.Key("save"), l10n.T("Save quote PNG")).Disabled(disabled).Clicked() {
				a.exportLyricQuote(card, true)
			}
		})
	})
}
