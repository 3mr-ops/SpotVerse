package app

import (
	"fmt"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"log"
	"slices"
	"strconv"
	"strings"
	"time"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const (
	statsWeek = iota
	statsMonth
	statsYear
	statsCustom
	statsAll
)

type statsDateRange struct{ from, until time.Time }

func (r statsDateRange) contains(at time.Time) bool {
	return !at.IsZero() && (r.from.IsZero() || !at.Before(r.from)) && (r.until.IsZero() || at.Before(r.until))
}

func statsMidnight(day time.Time) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
}

func statsPeriod(period int, anchor, start, end time.Time) (statsDateRange, bool) {
	day := statsMidnight(anchor)
	switch period {
	case statsWeek:
		first := day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7))
		return statsDateRange{first, first.AddDate(0, 0, 7)}, true
	case statsMonth:
		first := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, day.Location())
		return statsDateRange{first, first.AddDate(0, 1, 0)}, true
	case statsYear:
		first := time.Date(day.Year(), 1, 1, 0, 0, 0, 0, day.Location())
		return statsDateRange{first, first.AddDate(1, 0, 0)}, true
	case statsCustom:
		if start.IsZero() || end.IsZero() || statsMidnight(end).Before(statsMidnight(start)) {
			return statsDateRange{}, false
		}
		return statsDateRange{statsMidnight(start), statsMidnight(end).AddDate(0, 0, 1)}, true
	default:
		return statsDateRange{}, true
	}
}

type listeningStatsView struct {
	capsuleOpen                    bool
	capsule                        capsuleCache
	trackingStartPending           bool
	receipt                        listeningReceiptView
	receiptSaving                  bool
	period, sort, tab              int
	anchor, customStart, customEnd time.Time
	history                        *listeningHistory
	readGeneration                 uint64
	failed                         bool
	cache                          struct {
		history     *listeningHistory
		dates       statsDateRange
		recent      bool
		ranked      stats
		albumTotal  int
		albums      []albumStatsRow
		firstAlbum  time.Time
		songHeard   map[string]time.Duration
		artistHeard map[string]time.Duration
	}
}

func (v *listeningStatsView) calculate(r statsDateRange) {
	recent := v.sort == 1
	if v.cache.history == v.history && v.cache.dates == r && v.cache.recent == recent {
		return
	}
	v.cache.history, v.cache.dates, v.cache.recent = v.history, r, recent
	v.cache.songHeard = make(map[string]time.Duration)
	v.cache.artistHeard = make(map[string]time.Duration)
	var plays []playNote
	var albums []albumListenNote
	v.cache.firstAlbum = time.Time{}
	if v.history != nil {
		for _, n := range v.history.plays {
			if r.contains(n.At) {
				plays = append(plays, n)
				v.cache.songHeard[n.Track.ID] += n.Heard
				for i, artist := range n.Track.Artists {
					if artist.ID == "" {
						continue
					}
					id := artistURI(artist.ID)
					if slices.ContainsFunc(n.Track.Artists[:i], func(prev spotify.Artist) bool {
						return prev.ID != "" && artistURI(prev.ID) == id
					}) {
						continue
					}
					v.cache.artistHeard[id] += n.Heard
				}
			}
		}
		albums = v.history.albums
		for _, n := range albums {
			if v.cache.firstAlbum.IsZero() || n.At.Before(v.cache.firstAlbum) {
				v.cache.firstAlbum = n.At
			}
		}
	}
	v.cache.ranked = tallyBy(plays, time.Time{}, recent)
	v.cache.albumTotal, v.cache.albums = rankAlbumSessions(albums, r, recent)
}

func (a *app) loadStats() {
	v := &a.statsView
	v.receipt = listeningReceiptView{}
	v.readGeneration++
	generation := v.readGeneration
	path := a.playsFile
	v.failed = false
	if path == "" {
		v.history = &listeningHistory{}
		return
	}
	go func() {
		h, err := readListeningHistory(path)
		a.post(func() {
			if v.readGeneration != generation {
				return
			}
			if err != nil {
				log.Printf("plays: %v", err)
				v.failed = true
				return
			}
			v.history = &h
		})
	}()
}

// This explicit settings action retains its confirmation; the redesigned
// stats page itself only reads existing history and appends future sessions.
func (a *app) forgetPlays() {
	path := a.playsFile
	go func() {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: a.win, Type: mygo.MessageWarning, Message: l10n.T("Clear listening stats?"),
			Detail:  l10n.T("Every play noted on this computer will be deleted. This cannot be undone."),
			Buttons: []string{l10n.T("Cancel"), l10n.T("Clear")}, CancelButton: 0, DestructiveButtons: []int{1},
		})
		if err != nil || res.Button != 1 {
			return
		}
		err = clearPlays(path)
		a.post(func() {
			if err != nil {
				log.Printf("plays: %v", err)
				a.toast = l10n.T("Could not clear them. Please try again later.")
				return
			}
			a.statsView.receipt = listeningReceiptView{}
			a.statsView.readGeneration++
			a.statsView.history = &listeningHistory{}
			a.statsView.failed = false
			a.resetAlbumTracking()
			a.ensureAlbumTrackingStart()
			a.toast = l10n.T("Listening stats cleared")
		})
	}()
}

func statsLabel(key string) string {
	if l10n.Language() == l10n.LangAR {
		switch key {
		case "Date range":
			return "الفترة"
		case "Rank":
			return "الترتيب"
		case "Name":
			return "الاسم"
		case "Sort by":
			return "الفرز حسب"
		case "Week":
			return "أسبوع"
		case "Month":
			return "شهر"
		case "Year":
			return "سنة"
		case "Custom":
			return "مخصص"
		case "All time":
			return "كل الوقت"
		case "Start date":
			return "تاريخ البداية"
		case "End date":
			return "تاريخ النهاية"
		case "Previous period":
			return "الفترة السابقة"
		case "Next period":
			return "الفترة التالية"
		case "Time listened":
			return "مدة الاستماع"
		case "Track plays":
			return "مرات تشغيل الأغاني"
		case "Album sessions":
			return "جلسات استماع الألبومات"
		case "Songs":
			return "الأغاني"
		case "Artists":
			return "الفنانون"
		case "Albums":
			return "الألبومات"
		case "Ranked listening activity on this device":
			return "إحصاءات الاستماع على هذا الجهاز"
		case "Choose an end date on or after the start date.":
			return "اختر تاريخ نهاية يوافق تاريخ البداية أو يأتي بعده."
		case "No listening activity in this date range.":
			return "لا يوجد نشاط استماع في هذه الفترة."
		case "No album sessions recorded in this date range.":
			return "لم تُسجّل جلسات استماع للألبومات في هذه الفترة."
		case "An album session counts once after 30 seconds actually listened in album playback on this device. Playlist listens and previous song history do not count.":
			return "تُحسب جلسة الألبوم مرة واحدة بعد ٣٠ ثانية من الاستماع الفعلي من الألبوم على هذا الجهاز. لا يُحسب تشغيل قوائم التشغيل أو سجل الأغاني السابق."
		case "Album tracking began: %s":
			return "بدأ تتبع الألبومات في: %s"
		case "First recorded album session: %s":
			return "أول جلسة استماع مسجّلة لألبوم: %s"
		}
	}
	return l10n.T(key)
}

func statsDateCaption(r statsDateRange) string {
	if r.from.IsZero() || r.until.IsZero() {
		return statsLabel("All time")
	}
	last := r.until.AddDate(0, 0, -1)
	if r.from.Equal(last) {
		return shortDate(last, true)
	}
	return shortDate(r.from, r.from.Year() != last.Year()) + " – " + shortDate(last, true)
}

func statsOptionSelect(c *ui.Context, selected *int, label string, width float32, choices []string) bool {
	picked := choices[*selected]
	if !ui.Select(c, &picked, choices).Label(label).MinWidth(width).Width(width).Changed() {
		return false
	}
	for i, choice := range choices {
		if choice == picked && i != *selected {
			*selected = i
			return true
		}
	}
	return false
}

func (a *app) statsPeriodStrip(c *ui.Context, v *listeningStatsView, now time.Time, compact bool) {
	p := a.pal
	periods := []string{statsLabel("Week"), statsLabel("Month"), statsLabel("Year"), statsLabel("Custom"), statsLabel("All time")}
	ui.Row(c.Key("stats-date-controls")).Wrap().FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).
		Gap(8).Padding(7, 9).Margin(0, 0, 9, 0).Radius(10).
		Background(p.text.Alpha(.035)).Border(1, p.hairline).Children(func() {
		var changed bool
		if compact {
			changed = statsOptionSelect(c.Key("stats-period"), &v.period, statsLabel("Date range"), 104, periods)
		} else {
			changed = segmented(c.Key("stats-period"), &v.period, periods...)
		}
		if changed {
			v.anchor = now
		}
		if v.period == statsCustom {
			ui.Row(c.Key("custom-date-fields")).Wrap().Gap(8).Children(func() {
				for i, f := range []struct {
					name string
					date *time.Time
				}{{"Start date", &v.customStart}, {"End date", &v.customEnd}} {
					ui.Column(c.Key(i)).Gap(2).Children(func() {
						ui.Text(c, statsLabel(f.name)).FontSize(11).TextColor(p.text.Mix(p.muted, .4))
						ui.DateInput(c.Key("date"), f.date).Label(statsLabel(f.name)).Width(148)
					})
				}
			})
		} else if v.period != statsAll {
			active, _ := statsPeriod(v.period, v.anchor, time.Time{}, time.Time{})
			current, _ := statsPeriod(v.period, now, time.Time{}, time.Time{})
			ui.Row(c.Key("calendar-navigation")).AlignItems(ui.Center).Gap(4).Children(func() {
				back, next := iconBack, iconForward
				if c.Direction() == ui.RightToLeft {
					back, next = next, back
				}
				if iconButton(c.Key("previous-period"), back, 15, p.text, statsLabel("Previous period")).Size(27, 27).Clicked() {
					v.anchor = active.from.AddDate(0, 0, -1)
				}
				ui.Text(c, statsDateCaption(active)).FontSize(13).FontWeight(650).TextColor(p.text)
				if iconButton(c.Key("next-period"), next, 15, p.text, statsLabel("Next period")).Size(27, 27).Disabled(!active.from.Before(current.from)).Clicked() {
					v.anchor = active.until
				}
			})
		}
	})
}

func (a *app) statsPage(c *ui.Context) {
	p := a.pal
	v := &a.statsView
	now := c.Now().In(time.Local)
	w, _ := c.Size()
	compact := w-a.sidebarSize()-2*pagePad < 650
	top, bottom := a.insets(c)
	ui.Scroll(c.Key("listening-stats-dashboard")).TrackScroll(&a.pageScroll).Grow(1).
		Padding(top+pageGap, pagePad, bottom+36, pagePad).ScrollbarInsets(top, 0, bottom, 0).
		Children(func() {
			a.startMark(c)
			defer a.endMark(c)
			if v.capsuleOpen && !v.failed && v.history != nil {
				a.listeningCapsule(c.Key("time-capsule"), v, now, compact)
				return
			}
			if v.anchor.IsZero() {
				v.anchor = now
			}
			if v.customStart.IsZero() {
				v.customStart = statsMidnight(now).AddDate(0, 0, -6)
				v.customEnd = statsMidnight(now)
			}
			ui.Row(c.Key("stats-heading")).FillWidth().Wrap().AlignItems(ui.Center).Justify(ui.SpaceBetween).
				Gap(8).Margin(0, 0, 12, 0).Children(func() {
				ui.Column(c.Key("title")).Gap(3).Children(func() {
					ui.Text(c, l10n.T("Listening stats")).FontSize(26).FontWeight(770).LetterSpacing(-.4).TextColor(p.text)
					ui.Text(c, statsLabel("Ranked listening activity on this device")).FontSize(12).TextColor(p.text.Mix(p.muted, .58))
				})
				if !v.failed && v.history != nil {
					if motionButton(c.Key("open-time-capsule"), l10n.T("Listening Time Capsule")).Clicked() {
						v.capsuleOpen = true
						a.redraw()
					}
				}
				dates, valid := statsPeriod(v.period, v.anchor, v.customStart, v.customEnd)
				if valid && !v.failed && v.history != nil {
					v.calculate(dates)
					if motionButton(c.Key("open-listening-receipt"), l10n.T("Listening receipt")).Clicked() {
						a.openListeningReceipt(c, dates, v.cache.ranked.heard, v.cache.ranked.plays)
					}
					label := l10n.T("Copy summary")
					if motionButton(c.Key("copy-stats-summary"), label).Label(label).Clicked() {
						if err := copyText(statsPlainSummary(dates, v.cache.ranked, v.cache.albumTotal)); err != nil {
							a.toast = l10n.T("Could not copy summary")
						} else {
							a.toast = l10n.T("Summary copied")
						}
					}
				}
			})
			a.statsPeriodStrip(c, v, now, compact)
			dates, valid := statsPeriod(v.period, v.anchor, v.customStart, v.customEnd)
			if !valid {
				ui.Text(c, statsLabel("Choose an end date on or after the start date.")).Padding(8, 3).TextColor(p.text)
				return
			}
			if v.failed {
				ui.Text(c, l10n.T("Could not load. Please try again later.")).Padding(8, 3).TextColor(p.text)
				if motionButton(c, l10n.T("Retry")).Clicked() {
					a.loadStats()
				}
				if v.history == nil {
					return
				}
			}
			if v.history == nil {
				ui.Text(c, l10n.T("Loading.")).Padding(8, 3).TextColor(p.muted)
				return
			}
			v.calculate(dates)
			s := v.cache.ranked
			ui.Grid(c.Key("stats-summary")).Columns(3).Gap(4).FillWidth().Padding(8, 9).Margin(0, 0, 11, 0).
				Radius(10).Background(p.text.Alpha(.045)).Border(1, p.hairline).Children(func() {
				for i, k := range [][2]string{{statsSummaryTime(s.heard, compact), statsLabel("Time listened")}, {strconv.Itoa(s.plays), statsLabel("Track plays")}, {strconv.Itoa(v.cache.albumTotal), statsLabel("Album sessions")}} {
					ui.Column(c.Key(i)).MinWidth(0).Padding(3, 7).Gap(2).Children(func() {
						value := metadataText(c, k[0]).FontSize(19).FontWeight(720).FontFeatures("tnum").TextColor(p.accent.Mix(p.text, .28))
						if i == 0 && compact {
							value.Tooltip(statsListened(s.heard))
						}
						ui.Text(c, k[1]).FontSize(11).TextColor(p.text.Mix(p.muted, .42))
					})
				}
			})
			ui.Column(c.Key("stats-leaderboard")).FillWidth().Radius(10).
				Background(p.text.Alpha(.023)).Border(1, p.hairline).Children(func() {
				ui.Row(c.Key("leaderboard-tools")).AlignItems(ui.Center).Justify(ui.SpaceBetween).
					Wrap().Gap(6).Padding(8, 9).Children(func() {
					segmented(c.Key("stats-category"), &v.tab, statsLabel("Songs"), statsLabel("Artists"), statsLabel("Albums"))
					sort := []string{l10n.T("Most played"), l10n.T("Most recent")}
					if compact {
						statsOptionSelect(c.Key("stats-sort"), &v.sort, statsLabel("Sort by"), 130, sort)
					} else {
						segmented(c.Key("stats-sort"), &v.sort, sort...)
					}
				})
				v.calculate(dates)
				a.statsRankings(c, v)
			})
			if v.tab == 2 {
				a.statsAlbumFootnote(c, v)
			}
		})
	a.listeningReceiptDialog(c)
}

func statsPlainSummary(dates statsDateRange, s stats, albumTotal int) string {
	// Only explicitly selected dates and totals are exported. No identifiers,
	// history entries, artwork, service links or ranking rows enter the clipboard.
	return strings.Join([]string{
		l10n.T("Listening stats"),
		statsLabel("Date range") + ": " + statsDateCaption(dates),
		statsLabel("Time listened") + ": " + statsListened(s.heard),
		statsLabel("Track plays") + ": " + strconv.Itoa(s.plays),
		statsLabel("Album sessions") + ": " + strconv.Itoa(albumTotal),
	}, "\n")
}
func (a *app) statsAlbumFootnote(c *ui.Context, v *listeningStatsView) {
	p := a.pal
	ui.Column(c.Key("album-session-footnote")).Gap(4).Padding(9, 3).Children(func() {
		ui.Text(c, statsLabel("An album session counts once after 30 seconds actually listened in album playback on this device. Playlist listens and previous song history do not count.")).FontSize(12).TextColor(p.text.Mix(p.muted, .6)).LineHeight(1.38)
		if v.history != nil && !v.history.albumTrackingStart.IsZero() {
			ui.Text(c, fmt.Sprintf(statsLabel("Album tracking began: %s"), shortDate(v.history.albumTrackingStart.In(time.Local), true))).FontSize(11).TextColor(p.muted)
		} else if !v.cache.firstAlbum.IsZero() {
			ui.Text(c, fmt.Sprintf(statsLabel("First recorded album session: %s"), shortDate(v.cache.firstAlbum.In(time.Local), true))).FontSize(11).TextColor(p.muted)
		}
	})
}

type statsRankItem struct {
	id, title, art string
	heard          time.Duration
	count          int
	kind           int
	open           func()
}

func statsRankCount(n, kind int) string {
	if l10n.Language() == l10n.LangAR {
		if kind == 2 {
			return fmt.Sprintf("%d جلسة", n)
		}
		return fmt.Sprintf("%d تشغيل", n)
	}
	if kind == 2 {
		if n == 1 {
			return l10n.T("1 session")
		}
		return fmt.Sprintf(l10n.T("%d sessions"), n)
	}
	if n == 1 {
		return l10n.T("1 play")
	}
	return fmt.Sprintf(l10n.T("%d plays"), n)
}

func (a *app) statsArtistCover(ar spotify.ArtistCard) string {
	if ar.Avatar != "" {
		return ar.Avatar
	}
	if pg := a.artists[ar.ID]; pg != nil && pg.Avatar != "" {
		return pg.Avatar
	}
	for _, list := range [][]spotify.ArtistCard{a.followed, a.recentArtists, a.found} {
		for _, known := range list {
			if artistURI(known.ID) == ar.ID && known.Avatar != "" {
				return known.Avatar
			}
		}
	}
	for _, s := range a.homeSections {
		for _, it := range s.Items {
			if it.Artist != nil && artistURI(it.Artist.ID) == ar.ID && it.Artist.Avatar != "" {
				return it.Artist.Avatar
			}
		}
	}
	return ""
}

func (a *app) statsRankings(c *ui.Context, v *listeningStatsView) {
	p := a.pal
	s := v.cache.ranked
	var items []statsRankItem
	switch v.tab {
	case 2:
		for _, r := range v.cache.albums {
			items = append(items, statsRankItem{id: r.list.ID, title: r.list.Name, art: r.list.Cover(), count: r.sessions, kind: 2,
				open: func() { a.goTo(route{page: pagePlaylist, playlist: r.list.ID}) }})
		}
	case 1:
		for _, ar := range s.artists {
			items = append(items, statsRankItem{id: ar.ID, title: ar.Name, art: a.statsArtistCover(ar), count: s.artistPlays[ar.ID], heard: v.cache.artistHeard[ar.ID], kind: 1,
				open: func() { a.openArtist(ar.ID) }})
		}
	default:
		for i, tr := range s.songs {
			items = append(items, statsRankItem{id: tr.ID, title: tr.Name, art: tr.Album.PicURL, count: s.songPlays[tr.ID], heard: v.cache.songHeard[tr.ID],
				open: func() {
					if tr.Playable() {
						a.playQueue(s.songs, i)
					}
				}})
		}
	}
	ui.Box(c).FillWidth().Height(1).Background(p.hairline)
	if len(items) == 0 {
		label := "No listening activity in this date range."
		if v.tab == 2 {
			label = "No album sessions recorded in this date range."
		}
		ui.Text(c, statsLabel(label)).FontSize(14).TextColor(p.text).Padding(15, 13)
		return
	}
	w, _ := c.Size()
	available := w - a.sidebarSize() - 2*pagePad - 16
	columns := min(7, max(1, int((available+12)/153)))
	ui.Grid(c.Key("stats-rank-grid")).Columns(columns).Gap(8).FillWidth().Padding(8).Children(func() {
		for _, it := range items {
			a.statsRankCard(c.Key(it.id), it)
		}
	})
}

func (a *app) statsRankCard(c *ui.Context, it statsRankItem) {
	p := a.pal
	card := ui.ButtonBase(c).Label(it.title).Column().MinWidth(0).Padding(7).Gap(6).Radius(8).
		AlignItems(ui.Stretch).Justify(ui.Start)
	bg := p.text.Alpha(.024)
	if card.Hovered() || card.Focused() {
		bg = p.text.Alpha(.075)
	}
	card.Background(bg)
	card.Children(func() {
		radius := float32(7)
		icon := iconNote
		switch it.kind {
		case 1:
			radius, icon = 999, iconUser
		case 2:
			icon = iconDiscMode
		}
		ui.Box(c).AspectRatio(1).Radius(radius).Background(p.text.Alpha(.06)).Center().Children(func() {
			if it.art != "" {
				a.coverFill(c, it.art, 320, radius)
			} else {
				ui.Icon(c, icon).Size(32, 32).TextColor(p.text.Alpha(.43))
			}
		})
		ui.Column(c).MinWidth(0).Gap(4).Children(func() {
			title := strings.TrimSpace(it.title)
			if title != "" {
				metadataText(c, title).MaxLines(2).FontSize(13.5).FontWeight(670).TextColor(p.text).LineHeight(1.15)
			}
			metadataText(c.Key("count"), statsRankMeta(it)).SingleLine().
				FontSize(12).FontWeight(600).TextColor(p.text.Mix(p.muted, .56))
		})
	})
	if card.Clicked() && it.open != nil {
		it.open()
	}
}

func statsRankMeta(it statsRankItem) string {
	count := statsRankCount(it.count, it.kind)
	if it.kind == 2 || it.heard <= 0 {
		// The album journal records sessions, not listened durations.
		return count
	}
	if it.heard < time.Minute {
		if l10n.Language() == l10n.LangAR {
			return count + " · أقل من دقيقة"
		}
		return count + " · <" + listened(time.Minute)
	}
	return count + " · " + listened(it.heard)
}

func statsSummaryTime(d time.Duration, compact bool) string {
	if !compact {
		return statsListened(d)
	}
	n := max(0, int(d.Seconds()))
	if n >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", n/3600, n/60%60, n%60)
	}
	return fmt.Sprintf("%d:%02d", n/60, n%60)
}

func statsListened(d time.Duration) string {
	seconds := int(d.Seconds()) % 60
	if d < time.Minute {
		return fmt.Sprintf(l10n.T("%d s"), seconds)
	}
	if seconds == 0 {
		return listened(d)
	}
	return listened(d) + " " + fmt.Sprintf(l10n.T("%d s"), seconds)
}

// listened says how long, as hours and minutes.
func listened(d time.Duration) string {
	h, m := int(d.Hours()), int(d.Minutes())%60
	if h == 0 {
		return fmt.Sprintf(l10n.T("%d min"), m)
	}
	return fmt.Sprintf(l10n.T("%d hr %d min"), h, m)
}
