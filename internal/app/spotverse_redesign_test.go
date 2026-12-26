package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

// Changing the filter swaps the cards rather than appending another release shelf.
func TestArtistDiscographyFilterSwapsCards(t *testing.T) {
	testLanguage(t, "en")
	a := artistApp()
	a.route = route{page: pageArtist, artist: easonURI}
	pg := a.artists[easonURI]
	// Keep the independent hero feature distinct from the cards under test.
	pg.Compilations = spotify.Releases{Items: []spotify.Playlist{{ID: "spotify:album:feature", Name: "Separate feature", ReleaseDate: "2026-03-01"}}}
	pg.Popular = []spotify.Playlist{{ID: "spotify:album:one", Name: "Popular test release"}}
	pg.Albums = spotify.Releases{Kind: spotify.KindAlbums, Items: []spotify.Playlist{{ID: "spotify:album:two", Name: "Album test release"}}}
	pg.Singles = spotify.Releases{Kind: spotify.KindSingles, Items: []spotify.Playlist{{ID: "spotify:album:three", Name: "Single test release"}}}
	tt := ui.NewTester(a.view, 1200, 1300)
	tt.Frame()
	if err := tt.Click("Albums"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Album test release") || tt.HasText("Popular test release") || tt.HasText("Single test release") {
		t.Fatal("Albums did not replace the other release cards")
	}
	if err := tt.Click("Singles and EPs"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Single test release") || tt.HasText("Album test release") {
		t.Fatal("Singles did not replace the album cards")
	}
}

// Escape closes the preview after the return animation instead of abandoning the overlay.
func TestCoverPreviewEscapeReturnsToPage(t *testing.T) {
	a := newTestApp()
	a.openListCoverPreview("Cover", "test-cover", ui.Rect{X: 28, Y: 40, W: 212, H: 212})
	tt := ui.NewTester(a.coverPreviewLayer, 1200, 800)
	tt.Frame()
	tt.Advance(350 * time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.coverPreview.closing.IsZero() {
		t.Fatal("Escape did not start the return animation")
	}
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	if a.coverPreview.open || a.coverPreview.cover != "" {
		t.Fatal("the cover overlay stayed open after its return animation")
	}
}

// The color editor stays closed until asked for and can be tucked away again.
func TestSettingsCustomColorOpensOnDemand(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	a.route = route{page: pageSettings}
	tt := ui.NewTester(a.view, 1200, 900)
	tt.Frame()
	if a.settingsColorOpen {
		t.Fatal("color editor began open")
	}
	if err := tt.Click("Edit"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.settingsColorOpen {
		t.Fatal("Edit did not open the color editor")
	}
	if err := tt.Click("Done"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.settingsColorOpen {
		t.Fatal("Done did not close the color editor")
	}
}
