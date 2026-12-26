package app

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const memberFixtureArt = "https://i.scdn.co/image/ab67616d00001e02112233445566778899001122"

func TestFolderCoverPromotionRequiresARealRegularAlias(t *testing.T) {
	mosaic := "https://mosaic.scdn.co/640/ab67616d00001e02112233445566778899001122"
	want := map[string]string{
		memberFixtureArt: "https://i.scdn.co/image/ab67616d0000b273112233445566778899001122#320",
		mosaic:           mosaic + "#320",
	}
	for source, key := range want {
		if got, ok := spotify.FolderCoverUpgrade(source, 320); !ok || got != key {
			t.Fatalf("changed art identity or missed an eligible tier: %s %t", got, ok)
		}
	}
	for _, source := range []string{
		"https://i.scdn.co/image/ab67706c0000da84112233445566778899001122", // supplied playlist art, no known aliases
		"https://i.scdn.co/image/ab6761610000e5eb112233445566778899001122", // artist, not album
		"https://cdn.example.test/cover.png",
		"https://i.scdn.co.another.test/image/ab67616d00001e02112233445566778899001122",
		strings.Replace(memberFixtureArt, "https:", "http:", 1),
		strings.Replace(memberFixtureArt, "i.scdn.co/", "i.scdn.co:443/", 1),
		strings.Replace(memberFixtureArt, "i.scdn.co/", "who@i.scdn.co/", 1),
		memberFixtureArt + "?anything=1", memberFixtureArt + "#128", memberFixtureArt + "garbage",
		strings.Replace(mosaic, "/640/", "/300/", 1),
	} {
		if got, ok := spotify.FolderCoverUpgrade(source, 640); ok || got != "" {
			t.Fatalf("unexpected cover promotion for %q: %q", source, got)
		}
	}
	if _, ok := spotify.FolderCoverUpgrade(memberFixtureArt, 1400); ok {
		t.Fatal("folder grid requested a master rendition")
	}
	if tier, visible := folderCoverQualityTier(207, 1); tier != 320 || visible != 207 {
		t.Fatalf("1× member density: %d / %d", tier, visible)
	}
	if tier, visible := folderCoverQualityTier(207, 2); tier != 480 || visible != 414 {
		t.Fatalf("2× member density: %d / %d", tier, visible)
	}
}

type folderCoverTransport func(*http.Request) (*http.Response, error)

func (f folderCoverTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestFolderCoverFetchCannotFollowARedirectOrChangeIdentity(t *testing.T) {
	for _, mode := range []string{"normal", "redirect", "changed-identity", "byte-cap"} {
		t.Run(mode, func(t *testing.T) {
			calls := 0
			client := &http.Client{Transport: folderCoverTransport(func(req *http.Request) (*http.Response, error) {
				calls++
				want, _, _ := strings.Cut(regularCoverRequest(memberFixtureArt, 320), "#")
				if got := req.URL.String(); got != want {
					t.Fatalf("non-canonical fetch: %s", got)
				}
				resp := &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader("cover")),
					Request: req, ContentLength: 5}
				switch mode {
				case "redirect":
					resp.StatusCode = 302
					resp.Header.Set("Location", "https://elsewhere.test/redirect")
				case "changed-identity":
					resp.Request = req.Clone(req.Context())
					resp.Request.URL, _ = url.Parse(strings.TrimSuffix(want, "22") + "FF")
				case "byte-cap":
					resp.ContentLength = folderCoverMaxBytes + 1
				}
				return resp, nil
			})}
			data, err := fetchMemberFolderCover(context.Background(), client, memberFixtureArt, 320)
			if calls != 1 || (err == nil) != (mode == "normal") || (err == nil && string(data) != "cover") {
				t.Fatalf("unexpected fetch result: %d calls, %v, %q", calls, err, data)
			}
			if _, err := fetchMemberFolderCover(context.Background(), client, "https://elsewhere.test/user-image.png", 320); err == nil || calls != 1 {
				t.Fatal("the folder loader attempted a request to an unsupported host")
			}
		})
	}
}

func TestFolderCoverPromotionFailureDoesNotPoisonOtherSurfaces(t *testing.T) {
	a := newTestApp()
	cache := a.art
	key, ok := spotify.FolderCoverUpgrade(memberFixtureArt, 320)
	if !ok {
		t.Fatal("broken synthetic cover")
	}
	done := make(chan func(), 1)
	cache.post = func(f func()) { done <- f }
	wait := func() {
		t.Helper()
		select {
		case f := <-done:
			f()
		case <-time.After(2 * time.Second):
			t.Fatal("synthetic decoder did not finish")
		}
	}
	const folder = "#folder-member"
	reject := func(_, _, _ string) (*ui.Bitmap, image.Image, error) {
		return nil, nil, fmt.Errorf("strict rendition unavailable")
	}
	if got := cache.getWithLoader(key, false, memberFixtureArt, reject, folder); got != nil {
		t.Fatal("failed upgrade appeared before completion")
	}
	wait()
	if cache.art[key] != nil || len(cache.busy) != 0 {
		t.Fatal("strict rejection altered the shared regular cover entry")
	}
	if got := cache.getWithLoader(key, false, memberFixtureArt, reject, folder); got == nil || !got.failed || len(cache.busy) != 0 {
		t.Fatal("strict failures should not retry every frame")
	}
	regularArt := memberCoverPixels(320, color.RGBA{R: 80, G: 160, B: 200, A: 255})
	succeed := func(_, _, _ string) (*ui.Bitmap, image.Image, error) {
		return ui.NewBitmap(regularArt), regularArt, nil
	}
	if got := cache.getWithLoader(key, false, memberFixtureArt, succeed, ""); got != nil || !cache.busy[key] {
		t.Fatal("strict failure blocked the ordinary loader")
	}
	wait()
	if got := cache.getWithLoader(key, false, memberFixtureArt, reject, folder); got == nil || bitmap(got) == nil || len(cache.busy) != 0 {
		t.Fatal("the folder didn't reuse an arriving existing successful cover")
	}
}

func memberCoverPixels(side int, ink color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, side, side))
	draw.Draw(img, img.Bounds(), image.NewUniform(ink), image.Point{}, draw.Src)
	return img
}

func TestFolderCoverDecodeChecksMetadataBeforeDecoding(t *testing.T) {
	var good bytes.Buffer
	if err := png.Encode(&good, memberCoverPixels(640, color.RGBA{R: 36, G: 172, B: 219, A: 255})); err != nil {
		t.Fatal(err)
	}
	if bmp, _, err := decodeMemberFolderCover(good.Bytes(), 320); err != nil || bmp == nil {
		t.Fatalf("normal bounded art rejected: %v", err)
	} else if w, h := bmp.Size(); w != 320 || h != 320 {
		t.Fatalf("bounded rendition has unexpected size: %dx%d", w, h)
	}
	for _, size := range []uint32{120, 100000} {
		data := bytes.Clone(good.Bytes())
		binary.BigEndian.PutUint32(data[16:20], size) // PNG IHDR width, without allocating its pixels.
		binary.BigEndian.PutUint32(data[29:33], crc32.ChecksumIEEE(data[12:29]))
		if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil || cfg.Width != int(size) {
			t.Fatalf("invalid synthetic metadata: %+v %v", cfg, err)
		}
		if bmp, _, err := decodeMemberFolderCover(data, 320); err == nil || bmp != nil {
			t.Fatalf("decoded insufficient or unbounded dimensions: %d", size)
		}
	}
	if bmp, _, err := decodeMemberFolderCover(make([]byte, folderCoverMaxBytes+1), 320); err == nil || bmp != nil {
		t.Fatal("over-budget payload reached the artwork decoder")
	}
}

func TestFolderMemberPromotesOnlyTheVisibleMatchedCover(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language, a.settings.GlassIntensity = lang, 0
			owner := a.profile.UserID
			a.route = route{page: pagePlaylistFolders, folderID: 1, folderAccount: owner}
			a.folders.account, a.folders.loaded, a.folders.current = owner, true, 1
			a.folders.store = playlistFolderStore{Version: 1, NextID: 2, Folders: []playlistFolder{{ID: 1, Name: "Artwork fixtures"}}}
			const total = 10
			sources := make([]string, total)
			names := make([]string, total)
			startInk, highInk := color.RGBA{R: 209, G: 59, B: 31, A: 255}, color.RGBA{R: 45, G: 141, B: 231, A: 255}
			thumb := ui.NewBitmap(memberCoverPixels(48, startInk))
			for i := range sources {
				uri := fmt.Sprintf("spotify:playlist:coverFixture%02d", i)
				source := fmt.Sprintf("https://i.scdn.co/image/ab67616d00001e02%024x", i+1)
				if i == 1 {
					source = "https://cdn.example.test/no-native-larger-rendition.png"
				}
				sources[i], names[i] = source, fmt.Sprintf("Cover %02d", i+1)
				a.setCachedPlaylist(uri, &spotify.Playlist{ID: uri, Name: names[i], CoverURL: source})
				a.folders.store.Folders[0].Playlists = append(a.folders.store.Folders[0].Playlists, folderEntry{URI: uri, Name: names[i]})
				a.art.art[regularCoverRequest(source, 120)] = &artwork{bmp: thumb, used: a.art.now()}
			}
			complete := make(chan func(), 16)
			a.art.post = func(f func()) { complete <- f }
			a.art.folderCoverLoader = func(_ string, key, _ string) (*ui.Bitmap, image.Image, error) {
				_, raw, _ := strings.Cut(key, "#")
				var tier int
				_, _ = fmt.Sscanf(raw, "%d", &tier)
				img := memberCoverPixels(tier, highInk)
				return ui.NewBitmap(img), img, nil
			}
			const w, h = 1080, 455
			view := ui.NewTesterWith(a.view, w, h, ui.TesterOptions{
				Dark: true, Preferences: ui.Preferences{ReduceMotion: true}, Now: time.Unix(1_700_000_000, 0),
			})
			if lang == "ar" {
				view.SetDirection(ui.RightToLeft)
			}
			view.Frame()
			view.Frame()
			initial := maps.Clone(a.art.busy)
			requested := func(art map[string]bool, index int) bool {
				for _, tier := range []int{256, 320, 480, 640} {
					key, _ := spotify.FolderCoverUpgrade(sources[index], tier)
					if key != "" && art[key] {
						return true
					}
				}
				return false
			}
			if !requested(initial, 0) || len(initial) > 4 || requested(initial, 1) || requested(initial, 8) {
				t.Fatalf("wrong first-window demand, including below/page/stand-in art: %v", initial)
			}
			label := l10n.T("Open playlist") + ": " + names[0]
			info, ok := view.AccessByRole(ui.RoleButton, label)
			b := info.Bounds
			if !ok || info.Offscreen || b.W <= 50 || b.H <= 35 {
				t.Fatalf("fixture's first cover isn't visible: %+v", info)
			}
			sample := func() color.RGBA {
				return view.Image().RGBAAt(int(b.X+b.W*.5), int(b.Y+min(b.H*.40, 40)))
			}
			if got := sample(); got != startInk {
				t.Fatalf("missing thumbnail while the verified larger art was pending: %v", got)
			}
			for range initial {
				select {
				case done := <-complete:
					done()
				case <-time.After(2 * time.Second):
					t.Fatal("inert artwork loader did not complete")
				}
			}
			view.Frame()
			if got := sample(); got != highInk || len(a.art.busy) != 0 {
				t.Fatalf("did not preserve the exact card while the native artwork changed: %v / %v", got, a.art.busy)
			}
			if updated, ok := view.AccessByRole(ui.RoleButton, label); !ok || updated.Bounds != b {
				t.Fatal("art promotion moved or replaced the real folder member target")
			}
			saveTestFrame(t, view, "folder-member-sharp-"+lang+".png")
			view.Scroll(w/2, h/2, 0, a.pageScroll.MaxY+20)
			view.Frame()
			view.Frame()
			later := maps.Clone(a.art.busy)
			if !requested(later, 4) || requested(later, 0) || requested(later, 8) {
				t.Fatalf("newly visible members didn't gain exclusive demand: %v", later)
			}
		})
	}
}
