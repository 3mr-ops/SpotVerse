package spotify

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// The live catalog can return appearance credits without using a saved account.
func TestLiveGuestArtistAppearances(t *testing.T) {
	if os.Getenv("SPOTVERSE_LIVE_APPEARANCES") == "" {
		t.Skip("public Spotify catalog smoke test is opt-in")
	}
	SetIdentity(Identity{})
	SignOut()
	old := RenewGuest
	RenewGuest = AnonymousIdentity
	defer func() { RenewGuest = old; SignOut() }()
	rs, err := ArtistReleases("spotify:artist:2QcZxAgcs2I1q7CtCkl6MI", "Eason Chan", KindAppearsOn)
	if err != nil {
		t.Fatal(err)
	}
	if len(rs.Items) == 0 {
		t.Fatal("no appearance credits returned")
	}
}

// The separate Features feed requests the right release group, pages it, and does not show compilations as features.
func TestArtistAppearancePages(t *testing.T) {
	old := Client
	idMu.Lock()
	oldIdentity := current
	current = Identity{Token: "fixture", Expires: time.Now().Add(time.Hour)}
	idMu.Unlock()
	defer func() {
		Client = old
		idMu.Lock()
		current = oldIdentity
		idMu.Unlock()
	}()
	pages := 0
	limited := false
	Client = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "api.spotify.com" || r.URL.Path != "/v1/artists/test-artist/albums" || r.URL.Query().Get("include_groups") != "appears_on" || r.URL.Query().Get("limit") != "10" {
			return nil, fmt.Errorf("unexpected request %s", r.URL)
		}
		pages++
		var data string
		switch r.URL.Query().Get("offset") {
		case "0":
			data = `{"next":"https://api.spotify.com/v1/artists/test-artist/albums?offset=10&limit=10","total":22,"items":[{"uri":"spotify:album:first","name":"First feature","album_group":"appears_on","artists":[{"id":"host","name":"Host Artist"}]},{"uri":"spotify:album:compilation","name":"Unrelated","album_group":"compilation"}]}`
		case "10":
			if !limited {
				limited = true
				h := make(http.Header)
				h.Set("Retry-After", "90")
				return &http.Response{StatusCode: http.StatusTooManyRequests, Header: h, Body: io.NopCloser(strings.NewReader(""))}, nil
			}
			data = `{"next":null,"items":[{"uri":"spotify:album:first","name":"Duplicate","album_group":"appears_on"},{"uri":"spotify:album:second","name":"Second feature","album_group":"appears_on"}]}`
		default:
			return nil, fmt.Errorf("wrong offset: %s", r.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(data))}, nil
	})}
	partial, err := ArtistReleases("spotify:artist:test-artist", "Artist", KindAppearsOn)
	var throttled *Throttled
	if !errors.As(err, &throttled) || len(partial.Items) != 1 || partial.Total != 22 || partial.nextOffset != 10 {
		t.Fatalf("partial results lost: %+v, error %v", partial, err)
	}
	got, err := MoreArtistAppearances("spotify:artist:test-artist", partial)
	if err != nil {
		t.Fatal(err)
	}
	if pages != 3 || got.Total != 2 || len(got.Items) != 2 || got.Items[0].Creator.Nickname != "Host Artist" || got.Items[1].Name != "Second feature" {
		t.Fatalf("wrong releases after %d pages: %+v", pages, got)
	}
}
