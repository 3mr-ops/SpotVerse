package app

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestMaterialCompanionTrackInfoAndQueueGeometry(t *testing.T) {
	cases := []struct {
		name, locale string
		w, h         int
		high         bool
		scale        float32
	}{
		{"wide-light-en", "en", 1910, 1080, false, 1},
		{"wide-dark-rtl", "ar", 1910, 1080, false, 1},
		{"minimum-rtl-high-contrast", "ar", materialShellMinWidth, 740, true, 1.5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testLanguage(t, tc.locale)
			rtl := tc.locale == "ar"
			a, out := materialExpandedFixture(rtl)
			current := *a.pl.Current()
			current.Name, current.Album.Name, current.Duration = "Midnight on the Platform", "The Station Sessions", 247000
			a.homeSections[0].Title = "Listening favorites"
			if rtl {
				current.Name, current.Album.Name = "منتصف الليل على الرصيف", "جلسات المحطة"
				current.Artists = []spotify.Artist{{Name: "فريق أضواء المدينة"}}
				a.homeSections[0].Title = "مختارات للاستماع"
			}
			one := spotify.Track{ID: "next-one", Name: "Morning Signals", Artists: []spotify.Artist{{Name: "Sable Keys"}},
				Album: spotify.Album{PicURL: current.Album.PicURL}, Duration: 175000}
			two := spotify.Track{ID: "next-two", Name: "Last Tram", Artists: []spotify.Artist{{Name: "West Circuit"}},
				Album: spotify.Album{PicURL: testArtPrefix + "b2734cacd8997b3641fca4bbff98"}, Duration: 193000}
			tracks := []spotify.Track{current, one, two}
			for i := 3; i <= 36; i++ {
				tracks = append(tracks, spotify.Track{
					ID: fmt.Sprintf("queue-fixture-%02d", i), Name: fmt.Sprintf("Archive mix %02d", i),
					Artists: []spotify.Artist{{Name: "Night bus radio"}}, Album: one.Album, Duration: 158000,
				})
			}
			tail := tracks[len(tracks)-1].Name
			a.pl.Cue(tracks)
			v := materialExpandedTester(a, tc.w, tc.h, rtl, true)
			v.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: tc.high})
			v.SetScale(tc.scale)
			v.Frame()
			stable := func() { v.Frame(); v.Advance(300 * time.Millisecond); v.Frame() }
			bounds := func(role ui.Role, name string) ui.AccessInfo {
				t.Helper()
				el, ok := v.AccessByRole(role, name)
				if !ok || el.Offscreen || el.Bounds.W < 2 || el.Bounds.H < 2 {
					t.Fatalf("no visible %q with role %v: %+v", name, role, el)
				}
				return el
			}
			find := func(name string) ui.Rect {
				t.Helper()
				r, ok := v.Find(name)
				if !ok || r.W < 2 || r.H < 2 {
					t.Fatalf("no visible %q: %+v", name, r)
				}
				return r
			}
			inside := func(outer, inner ui.Rect) bool {
				return inner.X >= outer.X-1 && inner.Y >= outer.Y-1 &&
					inner.X+inner.W <= outer.X+outer.W+1 && inner.Y+inner.H <= outer.Y+outer.H+1
			}

			opener, infoLabel, queueLabel := l10n.T("Listening panel"), l10n.T("Track info"), l10n.T("Queue")
			click(t, v, opener)
			stable()
			info := bounds(ui.RoleTabPanel, infoLabel).Bounds
			infoTab := bounds(ui.RoleTab, infoLabel)
			lyricTab := bounds(ui.RoleTab, l10n.T("Lyrics"))
			queueTab := bounds(ui.RoleTab, queueLabel)
			if !infoTab.Selected || !infoTab.Focused || !lyricTab.Focusable || !queueTab.Focusable ||
				infoTab.Bounds.H < 32 || infoTab.Bounds.Y+infoTab.Bounds.H >= info.Y ||
				(!rtl && (infoTab.Bounds.X+infoTab.Bounds.W > lyricTab.Bounds.X ||
					lyricTab.Bounds.X+lyricTab.Bounds.W > queueTab.Bounds.X)) ||
				(rtl && (queueTab.Bounds.X+queueTab.Bounds.W > lyricTab.Bounds.X ||
					lyricTab.Bounds.X+lyricTab.Bounds.W > infoTab.Bounds.X)) {
				t.Fatalf("bad segmented labels, order or focus: %+v / %+v / %+v", infoTab, lyricTab, queueTab)
			}
			if (!rtl && (info.X+info.W > float32(tc.w)-15 || info.X < float32(tc.w)-350)) ||
				(rtl && (info.X < 15 || info.X+info.W > 350)) {
				t.Fatalf("panel lost its reserved outer gutter: %+v", info)
			}
			cover := find(l10n.T("Album cover"))
			name := bounds(ui.RoleHeading, current.Name).Bounds
			playback := bounds(ui.RoleGroup, l10n.T("Playback")+": "+l10n.T("Paused")).Bounds
			album := bounds(ui.RoleGroup, l10n.T("Album")+": "+current.Album.Name).Bounds
			duration := bounds(ui.RoleGroup, l10n.T("Duration")+": "+clock(current.Length())).Bounds
			if info.H > 258 || !inside(info, cover) || !inside(info, name) || !inside(info, duration) ||
				cover.W < 69 || cover.W > 85 || cover.W < cover.H-.5 || cover.W > cover.H+.5 ||
				name.Y+name.H < cover.Y || name.Y > cover.Y+cover.H ||
				(!rtl && cover.X+cover.W+6 > name.X) || (rtl && name.X+name.W+6 > cover.X) ||
				playback.Y < cover.Y+cover.H+8 || album.Y < playback.Y+playback.H || duration.Y < album.Y+album.H ||
				playback.X != album.X || album.X != duration.X ||
				playback.W != album.W || album.W != duration.W {
				t.Fatalf("track information lost compact ordered hierarchy: cover=%+v title=%+v playback=%+v album=%+v duration=%+v",
					cover, name, playback, album, duration)
			}
			saveTestFrame(t, v, "material-companion-polished-info-"+tc.name+".png")
			song := a.pl.Current()
			song.Album.Name, song.Duration = "", 0
			v.Frame()
			for _, field := range []string{
				l10n.T("Album") + ": " + current.Album.Name,
				l10n.T("Album") + ": ",
				l10n.T("Duration") + ": " + clock(current.Length()),
				l10n.T("Duration") + ": 0:00",
			} {
				if got, ok := v.AccessByRole(ui.RoleGroup, field); ok && inside(info, got.Bounds) {
					t.Fatalf("unknown scoped metadata retained a row: %+v", got)
				}
			}
			song.Album.Name, song.Duration = current.Album.Name, current.Duration
			v.Frame()

			beforeRoute, beforeAccount := a.route, a.accountGen
			beforeBack, beforeForward := slices.Clone(a.history), slices.Clone(a.forward)
			beforeOrder, beforeAt := a.pl.PlayOrder()
			beforeOrder = slices.Clone(beforeOrder)
			beforeVersion, beforePos, beforeCalls := a.pl.QueueOrderVersion(), out.position, out.playCalls
			unchanged := func() {
				t.Helper()
				order, at := a.pl.PlayOrder()
				if a.route != beforeRoute || a.accountGen != beforeAccount || !slices.Equal(a.history, beforeBack) ||
					!slices.Equal(a.forward, beforeForward) || at != beforeAt || !slices.Equal(order, beforeOrder) || a.pl.Current() != song ||
					a.pl.QueueOrderVersion() != beforeVersion || a.pl.Playing() || out.position != beforePos ||
					out.playCalls != beforeCalls || len(a.art.busy) != 0 {
					t.Fatal("the read-only companion changed playback, route or queue, or started new artwork work")
				}
			}
			q := queueTab.Bounds
			v.ClickAt(q.X+q.W/2, q.Y+q.H/2)
			stable()
			queue := bounds(ui.RoleTabPanel, queueLabel).Bounds
			now := bounds(ui.RoleHeading, l10n.T("Now Playing")).Bounds
			up := bounds(ui.RoleHeading, l10n.T("Up next")).Bounds
			first := bounds(ui.RoleListItem, one.Name)
			second := bounds(ui.RoleListItem, two.Name)
			open := bounds(ui.RoleButton, l10n.T("Open full queue"))
			if !inside(queue, now) || !inside(queue, up) || !inside(queue, first.Bounds) ||
				!inside(queue, second.Bounds) || !inside(queue, open.Bounds) || now.Y >= up.Y || up.Y >= first.Bounds.Y ||
				first.Bounds.Y+first.Bounds.H > second.Bounds.Y || second.Bounds.Y+second.Bounds.H > open.Bounds.Y ||
				first.PosInSet != 1 || second.PosInSet != 2 || !open.Focusable ||
				!v.HasText("Sable Keys") || !v.HasText("West Circuit") {
				t.Fatalf("queue should separate current, named upcoming rows and action: now=%+v up=%+v first=%+v second=%+v open=%+v",
					now, up, first, second, open)
			}
			saveTestFrame(t, v, "material-companion-polished-queue-"+tc.name+".png")
			v.ClickAt(first.Bounds.X+first.Bounds.W/2, first.Bounds.Y+first.Bounds.H/2)
			v.Frame()
			unchanged()
			if a.nowPlaying {
				t.Fatal("a companion row opened the full queue")
			}
			if v.HasText(tail) {
				t.Fatal("the last track was built in the first queue viewport")
			}
			r := first.Bounds
			v.Scroll(r.X+r.W/2, r.Y+r.H/2, 0, 10000)
			stable()
			last := bounds(ui.RoleListItem, tail)
			if last.PosInSet != len(tracks)-1 || v.HasText(one.Name) ||
				bounds(ui.RoleHeading, l10n.T("Now Playing")).Bounds != now ||
				bounds(ui.RoleButton, l10n.T("Open full queue")).Bounds != open.Bounds {
				t.Fatal("queue scrolling did not reach actual order or keep its current/action anchors")
			}
			unchanged()
			click(t, v, l10n.T("Open full queue"))
			stable()
			if !a.nowPlaying || a.npPane != paneQueue || a.materialCompanion.width != 0 {
				t.Fatal("explicit full-queue action did not open the existing expanded queue")
			}
			unchanged()
			click(t, v, l10n.T("Close Now Playing"))
			stable()
			if a.nowPlaying || !v.Focused(queueLabel) || a.materialCompanion.tab != materialCompanionQueue {
				t.Fatal("leaving the full queue lost focus or the rail's tab")
			}
			unchanged()
			a.pl.Cue([]spotify.Track{current})
			stable()
			if !v.HasText(l10n.T("No upcoming tracks.")) || v.HasText(one.Name) || v.HasText(two.Name) ||
				!v.HasText(l10n.T("Open full queue")) || len(a.art.busy) != 0 {
				t.Fatal("the existing track's end-of-queue state is not distinct and real")
			}
			saveTestFrame(t, v, "material-companion-polished-queue-end-"+tc.name+".png")
		})
	}
}

func TestMaterialCompanionDoesNotOfferFullQueueWithoutTrack(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.AppTheme = "material-light"
	a.settings.HideHomeShortcuts = true
	a.route = route{page: pageHome}
	a.homeSections = testSections(1)
	blockThemeFixtureArtwork(a)
	v := materialExpandedTester(a, materialShellMinWidth, 720, false, true)
	click(t, v, l10n.T("Listening panel"))
	if !v.HasText(l10n.T("Not playing")) {
		t.Fatal("missing empty track info")
	}
	tab, ok := v.AccessByRole(ui.RoleTab, l10n.T("Queue"))
	if !ok {
		t.Fatal("missing Queue tab")
	}
	r := tab.Bounds
	v.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	v.Frame()
	if !v.HasText(l10n.T("The queue is empty")) || v.HasText(l10n.T("Open full queue")) || a.nowPlaying ||
		len(a.art.busy) != 0 {
		t.Fatal("empty queue claims an existing full queue or has started artwork work")
	}
}
