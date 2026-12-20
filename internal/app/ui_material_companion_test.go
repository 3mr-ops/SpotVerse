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

func TestMaterialCompanionReadsHomePlaybackWithoutChangingIt(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			const w, h = 1320, 900
			rtl := lang == "ar"
			a, out := materialExpandedFixture(rtl)
			a.settings.HideHomeShortcuts = false
			lead := spotify.Playlist{ID: "spotify:playlist:material-companion-home", Name: "Resume collection",
				CoverURL: a.pl.Current().Album.PicURL}
			a.setCachedPlaylist(lead.ID, &lead)
			a.playedFrom = []spotify.HomeItem{{List: &lead}}
			a.settings.HomeResume = &homeResumeEntry{Account: a.profile.UserID, URI: lead.ID}
			var names []string
			for i := 1; i < shortcutsMax; i++ {
				name := fmt.Sprintf("Material shortcut %d", i)
				pl := spotify.Playlist{ID: fmt.Sprintf("spotify:playlist:material-companion-%d", i), Name: name}
				names = append(names, name)
				a.homeShortcuts = append(a.homeShortcuts, spotify.HomeItem{List: &pl})
			}
			a.homeSections[0].Title = "Synthetic Home shelf"
			name := a.pl.Current().Name
			v := materialExpandedTester(a, w, h, rtl, true)
			if rtl {
				v.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: true})
				v.SetScale(1.5)
				v.Frame()
			}
			stable := func() { v.Frame(); v.Advance(300 * time.Millisecond); v.Frame() }
			bounds := func(role ui.Role, label string) ui.Rect {
				t.Helper()
				el, ok := v.AccessByRole(role, label)
				if !ok || el.Offscreen || el.Bounds.W < 2 || el.Bounds.H < 2 {
					t.Fatalf("no visible %q with role %v: %+v", label, role, el)
				}
				return el.Bounds
			}
			heroLabel := l10n.T("Jump back in") + " · " + lead.Name
			opener := l10n.T("Listening panel")
			infoTab, lyricTab, queueTab := l10n.T("Track info"), l10n.T("Lyrics"), l10n.T("Queue")
			heroClosed := bounds(ui.RoleButton, heroLabel)
			firstClosed := bounds(ui.RoleButton, names[0])
			dock := bounds(ui.RoleButton, l10n.T("Play/Pause"))
			if heroClosed.Y != firstClosed.Y || (!rtl && heroClosed.X+heroClosed.W > firstClosed.X) ||
				(rtl && firstClosed.X+firstClosed.W > heroClosed.X) || v.HasText(infoTab) {
				t.Fatalf("closed Home lost its original paired arrangement: %+v and %+v", heroClosed, firstClosed)
			}
			saveTestFrame(t, v, "material-companion-closed-"+lang+".png")
			beforeOrder, beforeAt := a.pl.PlayOrder()
			beforeOrder = slices.Clone(beforeOrder)
			beforeTracks := slices.Clone(a.pl.Queue())
			beforeRoute, beforeHistory, beforeForward := a.route, slices.Clone(a.history), slices.Clone(a.forward)
			beforePos, beforeCalls, beforeAccount := out.position, out.playCalls, a.accountGen
			checkUntouched := func() {
				t.Helper()
				order, at := a.pl.PlayOrder()
				tracks := a.pl.Queue()
				sameTracks := slices.EqualFunc(beforeTracks, tracks, func(a, b spotify.Track) bool { return a.ID == b.ID })
				if a.route != beforeRoute || !slices.Equal(a.history, beforeHistory) || !slices.Equal(a.forward, beforeForward) ||
					a.nowPlaying || a.pl.Playing() || out.position != beforePos || out.playCalls != beforeCalls ||
					at != beforeAt || !slices.Equal(order, beforeOrder) || !sameTracks || a.accountGen != beforeAccount ||
					a.settings.HomeResume == nil || a.settings.HomeResume.URI != lead.ID || len(a.art.busy) != 0 {
					t.Fatalf("read-only panel changed playback, route, account, art demand or saved lead: %+v, %+v", a.route, a.art.busy)
				}
			}
			click(t, v, opener)
			stable()
			if !v.Focused(infoTab) {
				t.Fatal("opening the companion did not focus the selected tab")
			}
			openButton := bounds(ui.RoleButton, opener)
			if (!rtl && openButton.X+openButton.W > w-142) || (rtl && openButton.X < 142) {
				t.Fatalf("opening the companion overlaps native caption controls: %+v", openButton)
			}
			heroOpen := bounds(ui.RoleButton, heroLabel)
			firstOpen := bounds(ui.RoleButton, names[0])
			info := bounds(ui.RoleTabPanel, infoTab)
			lastOpen := bounds(ui.RoleButton, names[len(names)-1])
			if a.materialCompanion.width < 300 || a.materialCompanion.width > 370 ||
				heroOpen.Y+heroOpen.H > firstOpen.Y+1 || heroOpen.W < 1.8*firstOpen.W ||
				lastOpen.W > firstOpen.W+1 || lastOpen.W < firstOpen.W-1 ||
				(!rtl && heroOpen.X+heroOpen.W > info.X) || (rtl && info.X+info.W > heroOpen.X) ||
				!v.HasText(name) || !v.HasText("Material artist") {
				t.Fatalf("open companion did not reflow the actual cards and read real data: hero=%+v grid=%+v last=%+v panel=%+v",
					heroOpen, firstOpen, lastOpen, info)
			}
			if got := bounds(ui.RoleButton, l10n.T("Play/Pause")); got != dock {
				t.Fatalf("companion moved the shell-wide dock: %+v to %+v", dock, got)
			}
			saveTestFrame(t, v, "material-companion-info-"+lang+".png")
			checkUntouched()
			// A cold image uses the existing placeholder without requesting
			// a new rendition or falling through to the expanded cover.
			art, ok := v.Find(l10n.T("Album cover"))
			if !ok || art.X < info.X || art.X+art.W > info.X+info.W {
				t.Fatalf("the companion's cached cover is missing: %+v", art)
			}
			scale := float32(1)
			if rtl {
				scale = 1.5
			}
			artX, artY := int((art.X+art.W/2)*scale), int((art.Y+art.H/2)*scale)
			cachedPixel := v.Image().RGBAAt(artX, artY)
			originalURL := a.pl.Current().Album.PicURL
			a.pl.Current().Album.PicURL = testArtPrefix + "b273" + "4cacd8997b3641fca4bbff98"
			v.Frame()
			if len(a.art.busy) != 0 || !v.HasText(l10n.T("Album cover")) ||
				cachedPixel == v.Image().RGBAAt(artX, artY) {
				t.Fatal("the read-only detail did not swap cached artwork for a no-fetch placeholder")
			}
			a.pl.Current().Album.PicURL = originalURL
			click(t, v, lyricTab)
			stable()
			lines, _ := a.pl.Lyrics()
			line := bounds(ui.RoleListItem, lines[1].Text)
			active, found := v.AccessByRole(ui.RoleText, lines[1].Text)
			if line.X < info.X-1 || line.X+line.W > info.X+info.W+1 || a.npPane != paneLyrics ||
				!found || active.Current != ui.CurrentItem || active.Description != lines[1].Translation ||
				a.materialCompanion.activeLine != 1 {
				t.Fatalf("wrong scoped lyric semantics: row=%+v panel=%+v active=%+v index=%d translated=%q",
					line, info, active, a.materialCompanion.activeLine, lines[1].Translation)
			}
			saveTestFrame(t, v, "material-companion-lyrics-"+lang+".png")
			checkUntouched()
			// The dock Queue button keeps its original action; select
			// the peer TAB by role to avoid exercising the dock by name.
			q := bounds(ui.RoleTab, queueTab)
			if lyric := bounds(ui.RoleTab, lyricTab); rtl && q.W < lyric.W+15 {
				t.Fatalf("the longer Arabic queue title was not given room at 150%% scaling: queue=%+v lyrics=%+v", q, lyric)
			}
			v.ClickAt(q.X+q.W/2, q.Y+q.H/2)
			stable()
			next := bounds(ui.RoleListItem, "Material queue next")
			v.ClickAt(next.X+next.W/2, next.Y+next.H/2)
			v.Frame()
			checkUntouched()
			saveTestFrame(t, v, "material-companion-queue-"+lang+".png")
			// Focus an actual pane control before testing local Escape.
			q = bounds(ui.RoleTab, queueTab)
			v.ClickAt(q.X+q.W/2, q.Y+q.H/2)
			v.Frame()
			v.Key(0, ui.KeyEscape)
			stable()
			if a.materialCompanion.open || !v.Focused(opener) {
				t.Fatal("Escape did not dismiss the companion and restore the opener's focus")
			}
			if got := bounds(ui.RoleButton, heroLabel); got != heroClosed {
				t.Fatalf("closed Jump back in width or position changed: %+v -> %+v", heroClosed, got)
			}
			if got := bounds(ui.RoleButton, names[0]); got != firstClosed {
				t.Fatalf("closed shortcut geometry changed: %+v -> %+v", firstClosed, got)
			}
			checkUntouched()

			click(t, v, opener)
			stable()
			v.SetSize(950, h)
			stable()
			if a.materialCompanion.width != 0 || v.HasText(opener) {
				t.Fatal("narrow window did not preserve the ordinary Material shell")
			}
			v.SetSize(w, h)
			stable()
			if a.materialCompanion.width == 0 || !v.HasText("Material queue next") {
				t.Fatal("returning to wide Home lost the existing companion tab")
			}
			click(t, v, l10n.T("Edit Home"))
			stable()
			if !a.homeLayout.editing || a.materialCompanion.width != 0 {
				t.Fatal("companion intruded on the ordinary Edit Home draft")
			}
			click(t, v, l10n.T("Cancel"))
			stable()
			if a.homeLayout.editing || a.materialCompanion.width == 0 {
				t.Fatal("leaving Edit Home did not restore the listening panel")
			}
			checkUntouched()
			click(t, v, l10n.T("Settings"))
			stable()
			if a.route.page != pageSettings || a.materialCompanion.width != 0 || v.HasText(opener) {
				t.Fatal("the Home companion narrowed an unrelated route")
			}
			click(t, v, l10n.T("Back"))
			stable()
			if a.route.page != pageHome || a.materialCompanion.width == 0 || !v.HasText("Material queue next") {
				t.Fatal("returning to Home did not restore its last read-only tab")
			}
			// A new account generation must never inherit the tab or
			// content state, even in a fixture with an unchanged track.
			a.accountGen++
			stable()
			if a.materialCompanion.open || a.materialCompanion.width != 0 ||
				a.materialCompanion.tab != materialCompanionInfo || a.materialCompanion.account != a.accountGen {
				t.Fatal("a companion state survived an account change")
			}
		})
	}
}
