package spotify

import (
	"os"
	"strings"
	"testing"
)

// The actual public Charli xcx artist overview exposes both shelves.
func TestLiveCharliArtistShelf(t *testing.T) {
	if os.Getenv("SPOTVERSE_LIVE_ARTIST_SHELF") == "" {
		t.Skip("live catalog smoke test is opt-in")
	}
	SetIdentity(Identity{})
	SignOut()
	old := RenewGuest
	RenewGuest = AnonymousIdentity
	defer func() { RenewGuest = old; SignOut() }()
	pg, err := ArtistDetail("spotify:artist:25uiPmTg16RbhZWAqwLBy5")
	if err != nil {
		t.Fatal(err)
	}
	if len(pg.FeaturedOn) == 0 || len(pg.AppearsOn.Items) == 0 {
		t.Fatalf("shelves empty: %d playlist features, %d appearances", len(pg.FeaturedOn), len(pg.AppearsOn.Items))
	}
	for _, pl := range pg.FeaturedOn {
		if !strings.HasPrefix(pl.ID, "spotify:playlist:") {
			t.Fatalf("featured release is not a playlist: %s", pl.ID)
		}
		t.Logf("featured playlist: %s", pl.Name)
	}
	t.Logf("guest releases: %d of %d", len(pg.AppearsOn.Items), pg.AppearsOn.Total)
	radio, e := ArtistRadioCard(pg.ID)
	if e != nil {
		t.Fatal(e)
	}
	const expected = "spotify:playlist:37i9dQZF1E4n5NkrPpNjuC"
	if radio.ID != expected || radio.Name == "" || radio.Cover() == "" {
		t.Fatalf("wrong radio metadata: %s %s", radio.ID, radio.Name)
	}
	t.Logf("real named radio card: %s (%s)", radio.Name, radio.ID)
}
