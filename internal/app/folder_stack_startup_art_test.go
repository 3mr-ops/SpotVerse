package app

import (
	"fmt"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

func TestFolderStackStartupKey(t *testing.T) {
	const custom = "https://image-cdn-ak.spotifycdn.com/image/ab67706c0000da84112233445566778899001122"
	if key, ok := folderStackStartupKey(custom); !ok || key != spotify.Sized(custom, 128) {
		t.Fatalf("valid uploaded playlist art not accepted: %q, %t", key, ok)
	}
	for _, source := range []string{"http://i.scdn.co/image/ab67706c0000da84112233445566778899001122", "https://evil.example/image/ab67706c0000da84112233445566778899001122", custom + "?private=1", custom + "#fragment", "https://i.scdn.co:444/image/ab67706c0000da84112233445566778899001122"} {
		if _, ok := folderStackStartupKey(source); ok {
			t.Fatalf("unapproved source: %q", source)
		}
	}
}

func TestHomeFolderStartupArtworkLoadsWithoutNavigation(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.route = route{page: pageHome}
	a.folders.loaded = true
	a.folders.account = a.profile.UserID
	f := playlistFolder{ID: 1, Name: "Cold folder", ShowOnHome: true}
	known := map[string]*spotify.Playlist{}
	for i := range 3 {
		uri := fmt.Sprintf("spotify:playlist:coldfixture%d", i)
		source := fmt.Sprintf("https://i.scdn.co/image/ab67706c0000da84%024x", i+1)
		f.Playlists = append(f.Playlists, folderEntry{URI: uri})
		known[uri] = &spotify.Playlist{ID: uri, CoverURL: source, Name: uri}
	}
	post := make(chan func(), 4)
	a.art.post = func(f func()) { post <- f }
	a.art.folderStackLoader = func(_ string, key, source string) (*ui.Bitmap, image.Image, error) {
		img := memberCoverPixels(128, color.RGBA{150, 55, 90, 255})
		return ui.NewBitmap(img), img, nil
	}
	a.homeLayout.editing = true
	v := ui.NewTester(func(c *ui.Context) {
		a.pal = paletteFor(c.Theme())
		ui.Column(c).Width(178).Children(func() { a.folderCard(c.Key("pin"), f, known, func() { t.Fatal("navigation was not requested") }) })
	}, 900, 550)
	v.SetDark(true)
	v.SetPreferences(ui.Preferences{ReduceMotion: true})
	a.homeLayout.editing = true
	v.Frame()
	v.Frame()
	if len(a.art.busy) != 0 {
		t.Fatal("the Home layout editor started artwork requests")
	}
	a.homeLayout.editing = false
	a.folders.homeScrollMoving = true
	v.Frame()
	v.Frame()
	if len(a.art.busy) != 0 {
		t.Fatal("the scrolling shelf started artwork requests")
	}
	a.folders.homeScrollMoving = false
	for i := range 3 {
		v.Frame()
		v.Frame()
		if len(a.art.busy) != 1 {
			t.Fatalf("cold shelf should have one bounded request, got %v", a.art.busy)
		}
		select {
		case complete := <-post:
			complete()
		case <-time.After(2 * time.Second):
			t.Fatal("startup artwork loader did not finish")
		}
		_, n, _ := a.folderGalleryStack(f, known)
		if n != i+1 {
			t.Fatalf("expected %d artwork layers without navigation, got %d", i+1, n)
		}
	}
	v.Frame()
	if len(a.art.busy) != 0 {
		t.Fatal("fully loaded folder triggered repeat requests")
	}
	if a.route.page != pageHome {
		t.Fatal("route changed during cold load")
	}
}
