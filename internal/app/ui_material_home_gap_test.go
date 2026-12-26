package app

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestMaterialHomeCompanionShortBannerENAR(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			const w, h = 1910, 1080
			rtl := lang == "ar"
			a, out := materialExpandedFixture(rtl)
			a.settings.HideHomeShortcuts = false
			a.homeLayoutState().saved.setShown(homeCollectionsID, false)
			const shelf = "Synthetic recommended shelf"
			a.homeSections[0].Title = shelf
			name := "Last light"
			names := [...]string{"Morning", "Night walk", "On the road", "After dinner", "Deep focus", "The archive", "Quiet hour"}
			if rtl {
				name = "الضوء الأخير"
				names = [...]string{"الصباح", "نزهة ليلية", "على الطريق", "بعد العشاء", "تركيز عميق", "الأرشيف", "ساعة هادئة"}
			}

			const leadURI = "spotify:playlist:material-banner-lead"
			const artSource = "spotverse-fixture:material-banner-cover"
			photo := image.NewRGBA(image.Rect(0, 0, 64, 64))
			center := color.RGBA{R: 215, G: 35, B: 130, A: 255}
			for y := range 64 {
				for x := range 64 {
					pixel := color.RGBA{R: 31, G: 160, B: 215, A: 255}
					if x < 32 {
						pixel = color.RGBA{R: 237, G: 122, B: 38, A: 255}
					}
					if x >= 23 && x <= 40 && y >= 23 && y <= 40 {
						pixel = center
					}
					photo.SetRGBA(x, y, pixel)
				}
			}
			tones := paletteOf(photo)
			art := &artwork{bmp: ui.NewBitmap(photo), tint: tones.c1, pal: &tones, used: a.art.now()}
			for _, px := range []int{120, artPixels(a.homeShortcutHeight()-12, 1)} {
				a.art.art[regularCoverRequest(artSource, px)] = art
			}

			lead := &spotify.Playlist{ID: leadURI, Name: name, CoverURL: artSource, Tracks: []spotify.Track{*a.pl.Current()}}
			a.setCachedPlaylist(lead.ID, lead)
			a.playedFrom = []spotify.HomeItem{{List: lead}}
			a.settings.HomeResume = &homeResumeEntry{Account: a.profile.UserID, URI: lead.ID}
			ids := make([]string, len(names))
			for i, title := range names {
				ids[i] = fmt.Sprintf("spotify:playlist:material-banner-peer-%d", i)
				pl := &spotify.Playlist{ID: ids[i], Name: title, Tracks: []spotify.Track{*a.pl.Current()}}
				a.setCachedPlaylist(pl.ID, pl)
				a.homeShortcuts = append(a.homeShortcuts, spotify.HomeItem{List: pl})
			}

			v := materialExpandedTester(a, w, h, rtl, true)
			stable := func() { v.Frame(); v.Advance(time.Second); v.Frame() }
			bounds := func(role ui.Role, label string) ui.Rect {
				t.Helper()
				el, ok := v.AccessByRole(role, label)
				if !ok || el.Offscreen || el.Bounds.W < 2 || el.Bounds.H < 2 || (role == ui.RoleButton && !el.Focusable) {
					t.Fatalf("no visible %q with role %v: %+v", label, role, el)
				}
				return el.Bounds
			}
			near := func(a, b float32) bool { return max(a-b, b-a) < 2 }
			heroLabel := l10n.T("Jump back in") + " · " + name
			closed := bounds(ui.RoleButton, heroLabel)
			firstClosed := bounds(ui.RoleButton, names[0])
			lastClosed := bounds(ui.RoleButton, names[6])
			if !near(closed.Y, firstClosed.Y) || !near(firstClosed.W, lastClosed.W) || closed.H < firstClosed.H*3 {
				t.Fatalf("ordinary wide Home no longer uses the approved paired layout: %v / %v / %v", closed, firstClosed, lastClosed)
			}
			saveTestFrame(t, v, "material-home-gap-closed-"+lang+".png")

			opener := l10n.T("Listening panel")
			click(t, v, opener)
			stable()
			if a.materialCompanion.width == 0 {
				t.Fatal("fixture did not open the actual companion")
			}
			hero := bounds(ui.RoleButton, heroLabel)
			// A temporary overlay of the delivered surface can render the
			// predecessor with precisely the same pane, data and window.
			if os.Getenv("NM_HOME_GAP_BEFORE") == "1" {
				first, last := bounds(ui.RoleButton, names[0]), bounds(ui.RoleButton, names[6])
				if hero.H <= 110 || !near(first.W, last.W) {
					t.Fatalf("the before overlay did not reproduce the original gap: %v / %v / %v", hero, first, last)
				}
				t.Logf("before: banner %.0f px high, final shortcut %.0f px wide", hero.H, last.W)
				saveTestFrame(t, v, "material-home-gap-before-"+lang+".png")
				return
			}
			if hero.H < 90 || hero.H > 110 || hero.H*2 >= closed.H {
				t.Fatalf("open-panel feature did not become a short banner: %v (from %v)", hero, closed)
			}
			saveTestFrame(t, v, "material-home-gap-open-"+lang+".png")
			// The collection button supplies the combined accessible name.
			// Inspect its actual painted child text rather than expecting two
			// additional platform accessibility nodes inside the button.
			title, titleOK := v.Find(name)
			caption, captionOK := v.Find(l10n.T("Jump back in"))
			if !titleOK || !captionOK || title.H < 2 || caption.H < 2 {
				t.Fatalf("the banner caption is not laid out: %v / %v", title, caption)
			}
			if !near((title.Y+caption.Y+caption.H)/2, hero.Y+hero.H/2) || title.Y+title.H > caption.Y+1 {
				t.Fatalf("cover-side text is not vertically centered in the banner: %v / %v / %v", title, caption, hero)
			}
			cover := min(float32(72), hero.H-24)
			x := hero.X + 16 + cover/2
			if rtl {
				x = hero.X + hero.W - 16 - cover/2
			}
			pixel := v.Image().RGBAAt(int(x), int(hero.Y+hero.H/2))
			if pixel != center || (!rtl && title.X < x+cover/2) || (rtl && title.X+title.W > x-cover/2) {
				t.Fatalf("leading cover is not centered, intact, and separate from the title: %v / %v", pixel, title)
			}

			var peers [7]ui.Rect
			for i, label := range names {
				peers[i] = bounds(ui.RoleButton, label)
			}
			for i := 0; i < len(peers)-1; i += 2 {
				a, b := peers[i], peers[i+1]
				if !near(a.Y, b.Y) || !near(a.W, b.W) || (rtl && b.X+b.W > a.X+1) || (!rtl && a.X+a.W > b.X+1) ||
					(i > 0 && a.Y < peers[i-2].Y+peers[i-2].H) {
					t.Fatalf("real shortcut order or paired row %d changed: %v and %v", i/2, a, b)
				}
			}
			left, right := min(peers[0].X, peers[1].X), max(peers[0].X+peers[0].W, peers[1].X+peers[1].W)
			last := peers[6]
			if hero.Y+hero.H >= peers[0].Y || !near(hero.X, left) || !near(hero.X+hero.W, right) ||
				!near(last.X, left) || !near(last.X+last.W, right) || last.Y < peers[5].Y+peers[5].H {
				t.Fatalf("stack or final full-width shortcut left a hole: %v / %v / %v", hero, peers, last)
			}
			if section, ok := v.Find(shelf); !ok || section.Y+section.H >= float32(h-playerBarHeight) {
				t.Fatalf("the next useful section is not visible above the dock: %v", section)
			}
			if a.route.page != pageHome || a.pl.Playing() || out.playCalls != 0 || len(a.art.busy) != 0 {
				t.Fatal("banner reflow changed route/playback or requested new art")
			}
			t.Logf("after: banner %.0f px high, final shortcut %.0f px wide", hero.H, last.W)

			v.SetSize(920, h)
			stable()
			small := bounds(ui.RoleButton, heroLabel)
			if a.materialCompanion.width != 0 || v.HasText(opener) || small.H >= hero.H || small.X < 0 || small.X+small.W > 921 {
				t.Fatalf("tall compact fallback changed: %v, panel=%v", small, a.materialCompanion.width)
			}
			saveTestFrame(t, v, "material-home-gap-compact-"+lang+".png")
			v.SetSize(w, h)
			stable()
			if got := bounds(ui.RoleButton, names[6]); got != last {
				t.Fatalf("wide-to-narrow-to-wide did not restore the real full-width row: %v", got)
			}
			v.ClickAt(last.X+last.W*.5, last.Y+last.H*.5)
			stable()
			if a.route.page != pagePlaylist || a.route.playlist != ids[6] || a.pl.Playing() || out.playCalls != 0 {
				t.Fatalf("full-width shortcut changed its real open action: %+v", a.route)
			}
		})
	}
}
