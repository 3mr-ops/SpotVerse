package app

import (
	"fmt"
	"image"
	"image/color"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestFolderFrontTierUsesOnlyARealDeficit(t *testing.T) {
	for _, tt := range []struct {
		side, scale  float32
		cached, want int
	}{
		{100, 1, 48, 128}, {132, 1, 48, 160}, {132, 1, 120, 0},
		{132, 2, 120, 320}, {100, 2, 120, 256}, {132, 3, 48, 0},
		{100, 1, 81, 0}, {100, 1, 0, 0},
	} {
		if got := folderFrontTier(tt.side, tt.scale, tt.cached); got != tt.want {
			t.Fatalf("side=%.1f scale=%g native=%d: tier=%d, want %d", tt.side, tt.scale, tt.cached, got, tt.want)
		}
	}
	face := folderFrontBounds(ui.Rect{X: 20, Y: 40, W: 200, H: 200})
	if face != (ui.Rect{X: 64, Y: 84, W: 112, H: 112}) ||
		folderCoverVisible(face, 620, 160, 32, 84) ||
		!folderCoverVisible(face, 620, 205, 32, 84) {
		t.Fatalf("demand ignores the painted front or footer: %+v", face)
	}
}

func TestFolderFrontArtworkGalleryAndHome(t *testing.T) {
	// Even an unrelated production thumbnail must not escape this fixture.
	previousClient := spotify.Client
	var unexpectedHTTP atomic.Int32
	spotify.Client = &http.Client{Transport: folderCoverTransport(func(*http.Request) (*http.Response, error) {
		unexpectedHTTP.Add(1)
		return nil, fmt.Errorf("network disabled in folder front fixtures")
	})}
	t.Cleanup(func() {
		spotify.Client = previousClient
		if got := unexpectedHTTP.Load(); got != 0 {
			t.Errorf("%d ordinary art operations tried to leave the synthetic fixture", got)
		}
	})
	for _, lang := range []string{"en", "ar"} {
		for _, routeID := range []pageKind{pagePlaylistFolders, pageHome} {
			mode := "gallery"
			if routeID == pageHome {
				mode = "home"
			}
			t.Run(lang+"/"+mode, func(t *testing.T) {
				testLanguage(t, lang)
				rtl := lang == "ar"
				a := newTestApp()
				a.settings = defaultSettings()
				a.settings.Language, a.settings.HideHomeShortcuts = lang, true
				a.settings.GlassIntensity = 1
				owner := a.profile.UserID
				a.route = route{page: routeID}
				a.homeLayout = homeLayoutPanel{account: owner, loaded: true}
				a.folders.account, a.folders.loaded = owner, true
				frontInk := color.RGBA{R: 189, G: 65, B: 36, A: 255}
				upsampledInk := color.RGBA{R: 49, G: 135, B: 224, A: 255}
				rearInk := color.RGBA{R: 53, G: 182, B: 102, A: 255}
				thumb := ui.NewBitmap(memberCoverPixels(48, frontInk))
				back := ui.NewBitmap(memberCoverPixels(48, rearInk))
				adequate := ui.NewBitmap(memberCoverPixels(120, frontInk))
				frost := liquidFrostFixture(true)
				var frontSources [9]string
				var rearSources [9]string
				for i := range frontSources {
					id := i + 1
					f := playlistFolder{ID: id, Name: fmt.Sprintf("Set %02d", id), ShowOnHome: true}
					for j := range 3 {
						uri := fmt.Sprintf("spotify:playlist:frontFixture%02d%02d", id, j)
						source := fmt.Sprintf("https://i.scdn.co/image/ab67616d00001e02%024x", id*3+j)
						image := &artwork{bmp: back, tint: ui.Hex("#287A55"), used: a.art.now()}
						// The user-chosen second member leads. No changes to
						// album ordering or glass source are needed to load it.
						if j == 1 {
							image.bmp, image.backdrop, image.tint = thumb, frost, ui.Hex("#634033")
							frontSources[i] = source
							if i == 1 || (routeID == pagePlaylistFolders && i > 0 && i < 8) {
								image.bmp = adequate
							}
							if i == 2 && routeID == pageHome {
								source = "https://cdn.example.test/not-a-rendition.png"
								frontSources[i] = source
							}
							if a.folders.covers == nil {
								a.folders.covers = make(map[int]string)
							}
							a.folders.covers[id] = uri
						} else if j == 0 {
							rearSources[i] = source
						}
						a.setCachedPlaylist(uri, &spotify.Playlist{ID: uri, Name: fmt.Sprintf("Member %02d-%d", id, j+1), CoverURL: source})
						f.Playlists = append(f.Playlists, folderEntry{URI: uri})
						a.art.art[regularCoverRequest(source, 48)] = image
					}
					a.folders.store.Folders = append(a.folders.store.Folders, f)
				}
				type artDone struct {
					f func()
				}
				post := make(chan artDone, 4)
				a.art.post = func(f func()) { post <- artDone{f} }
				a.art.folderCoverLoader = func(_ string, key, _ string) (*ui.Bitmap, image.Image, error) {
					_, s, _ := strings.Cut(key, "#")
					n, err := strconv.Atoi(s)
					if err != nil {
						return nil, nil, err
					}
					img := memberCoverPixels(n, upsampledInk)
					return ui.NewBitmap(img), img, nil
				}
				if routeID == pageHome {
					a.homeLayout.saved.Visible = map[string]bool{homePinnedID: false}
				}
				const width, height = 1080, 494
				v := ui.NewTesterWith(a.view, width, height, ui.TesterOptions{
					Dark: true, Preferences: ui.Preferences{ReduceMotion: true}, Now: time.Unix(1_700_000_000, 0),
				})
				if rtl {
					v.SetDirection(ui.RightToLeft)
				}
				twoFrames := func() { v.Frame(); v.Frame() }
				request := func(source string) bool {
					for _, tier := range []int{128, 160, 192, 256, 320} {
						if key, ok := spotify.FolderCoverUpgrade(source, tier); ok && a.art.busy[key+folderFrontKey] {
							return true
						}
					}
					return false
				}
				if routeID == pageHome {
					twoFrames()
					if len(a.art.busy) != 0 || v.HasText("Set 01") {
						t.Fatalf("a hidden Home section rendered or fetched front covers: exists=%t, busy=%v", v.HasText("Set 01"), a.art.busy)
					}
					click(t, v, l10n.T("Edit Home"))
					if !a.homeLayout.editing || v.HasText("Set 01") {
						t.Fatal("opening the editor changed the saved hidden section")
					}
					// Show the real Home shelf through its draft disclosure.
					// Set 01's cached small sleeve should paint without a
					// larger download; Set 04's cache miss must stay quiet.
					missing := regularCoverRequest(frontSources[3], 48)
					cachedFourth := a.art.art[missing]
					delete(a.art.art, missing)
					click(t, v, l10n.T("Hidden sections"))
					click(t, v, l10n.T("Show section")+": "+l10n.T("Pinned folders"))
					twoFrames()
					firstDraft, firstSeen := v.Find("Set 01")
					fourthDraft, fourthSeen := v.Find("Set 04")
					editFront := func(b ui.Rect) color.RGBA {
						return v.Image().RGBAAt(int(b.X+b.W*.5), int(b.Y+b.W*.45))
					}
					if !firstSeen || firstDraft.W < 100 || !fourthSeen || fourthDraft.W < 100 ||
						editFront(firstDraft) != frontInk || editFront(fourthDraft) == frontInk {
						t.Fatalf("wrong cached/missing art in the actual draft: first=%+v rgba=%v; fourth=%+v rgba=%v",
							firstDraft, editFront(firstDraft), fourthDraft, editFront(fourthDraft))
					}
					if _, interactive := v.AccessByRole(ui.RoleButton, "Set 01"); interactive ||
						len(a.art.busy) != 0 || a.art.art[missing] != nil {
						t.Fatalf("the draft activated a folder or requested art: button=%t, busy=%v", interactive, a.art.busy)
					}
					click(t, v, l10n.T("Cancel"))
					if a.homeLayout.editing || v.HasText("Set 01") || len(a.art.busy) != 0 {
						t.Fatal("Cancel failed to restore the previous hidden section")
					}
					a.art.art[missing] = cachedFourth
					delete(a.homeLayout.saved.Visible, homePinnedID)
				}
				twoFrames()
				if len(a.art.busy) != 1 || !request(frontSources[0]) || request(frontSources[1]) ||
					request(rearSources[0]) || request(frontSources[8]) {
					t.Fatalf("first-window demand is not one eligible visible front: %v", a.art.busy)
				}
				first, ok := v.AccessByRole(ui.RoleButton, "Set 01")
				if !ok || first.Offscreen || first.Bounds.W < 100 {
					t.Fatalf("missing working folder target: %+v", first)
				}
				sample := func(x, y float32) color.RGBA {
					if rtl {
						x = 1 - x
					}
					b := first.Bounds
					return v.Image().RGBAAt(int(b.X+b.W*x), int(b.Y+b.W*y))
				}
				oldFront, oldBack, oldFrost := sample(.50, .45), sample(.16, .47), sample(.50, .10)
				if oldFront != frontInk {
					t.Fatalf("upgrade changed a cover before pixels arrived: %v", oldFront)
				}
				finish := func() {
					select {
					case result := <-post:
						result.f()
					case <-time.After(2 * time.Second):
						t.Fatal("in-memory front loader never finished")
					}
				}
				finish()
				twoFrames()
				if got := sample(.50, .45); got != upsampledInk || sample(.16, .47) != oldBack ||
					sample(.50, .10) != oldFrost || !v.HasText("Set 01") {
					t.Fatalf("unexpected cover/frost/caption swap: front=%v rear=%v frost=%v", got, sample(.16, .47), sample(.50, .10))
				}
				if after, ok := v.AccessByRole(ui.RoleButton, "Set 01"); !ok || after.Bounds != first.Bounds {
					t.Fatal("higher resolution changed folder geometry or target")
				}
				saveTestFrame(t, v, "folder-front-sharp-"+lang+"-"+mode+".png")
				if routeID == pagePlaylistFolders {
					if len(a.art.busy) != 0 {
						t.Fatalf("adequate thumbnails or hidden rear/offscreen covers requested art: %v", a.art.busy)
					}
					v.Scroll(width/2, height/2, 0, a.pageScroll.MaxY+20)
					twoFrames()
					if len(a.art.busy) != 1 || !request(frontSources[8]) {
						t.Fatalf("visible after scroll did not gain exclusive demand: %v", a.art.busy)
					}
					finish()
					twoFrames()
				} else {
					// The fourth visible pin can use the next slot after
					// the first; custom art and page two must remain quiet.
					if len(a.art.busy) != 1 || !request(frontSources[3]) ||
						request(frontSources[1]) || request(frontSources[2]) || request(frontSources[8]) {
						t.Fatalf("pinned shelf did not defer or skip exact sources: %v", a.art.busy)
					}
					finish()
					twoFrames()
				}
				v.Advance(2 * time.Second)
				if len(a.art.busy) != 0 || v.FramePending() {
					t.Fatalf("settled fronts scheduled extra work: %v", a.art.busy)
				}
			})
		}
	}
}
