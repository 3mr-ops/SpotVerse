package spotify

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func TestArtistGuestCreditsRequireSecondarySpotifyID(t *testing.T) {
	credit := func(id string) Artist { return Artist{ID: id, Name: "Same label"} }
	for _, tc := range []struct {
		tr   Track
		want bool
	}{
		{Track{ID: "guest", Artists: []Artist{credit("host"), credit("artist")}}, true},
		{Track{ID: "primary", Artists: []Artist{credit("artist"), credit("other")}}, false},
		{Track{ID: "same-name", Name: "(feat. artist)", Artists: []Artist{credit("host"), credit("not-artist")}}, false},
		{Track{ID: "unknown-primary", Artists: []Artist{credit(""), credit("artist")}}, false},
		{Track{ID: "only", Artists: []Artist{credit("artist")}}, false},
	} {
		if got := guestCredit(tc.tr, "spotify:artist:artist"); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.tr.ID, got, tc.want)
		}
	}
}

func TestArtistSocialLinkDomainBoundaries(t *testing.T) {
	var source gqlArtistExternalLinks
	for _, u := range []string{"https://de-de.facebook.com/artist", "https://en.m.wikipedia.org/wiki/Artist", "https://facebook.com.attacker.invalid/a", "https://fakewikipedia.org/a", "https://facebook.com@attacker.invalid/"} {
		source.Items = append(source.Items, struct{ Name, URL string }{URL: u})
	}
	got := source.socials()
	want := []string{"Facebook", "Wikipedia", "Website", "Website"}
	if len(got) != len(want) {
		t.Fatalf("unexpected links: %+v", got)
	}
	for i, label := range want {
		if got[i].Label != label {
			t.Errorf("%s classified %s, want %s", got[i].URL, got[i].Label, label)
		}
	}
}

// Verify against the same album page used by Featured Tracks. The reference
// release and credit are public Spotify catalog IDs, never production fixtures.
func TestLiveCharliGuestTrackCredit(t *testing.T) {
	if os.Getenv("SPOTVERSE_LIVE_GUEST_TRACK") == "" {
		t.Skip("public Spotify smoke test is opt-in")
	}
	SetIdentity(Identity{})
	SignOut()
	old := RenewGuest
	RenewGuest = AnonymousIdentity
	defer func() { RenewGuest = old; SignOut() }()
	const artist = "spotify:artist:25uiPmTg16RbhZWAqwLBy5"
	const iconapop = "spotify:album:5hf74KpfuwSJXVs85k3dVI"
	got, err := ScanGuestTracks(artist, Releases{Kind: KindAppearsOn, Items: []Playlist{{ID: iconapop}}}, GuestTrackScan{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tr := range got.Tracks {
		if strings.Contains(strings.ToLower(tr.Name), "i love it") && len(tr.Artists) > 1 && tr.Artists[0].Name == "Icona Pop" {
			t.Logf("%s: %s (%s)", tr.Name, tr.ArtistNamesOf(), tr.URI())
			return
		}
	}
	t.Fatalf("missing Icona Pop track with Charli xcx guest credit: %+v", got.Tracks)
}

func TestArtistGuestTrackScanFillsGridThenResumes(t *testing.T) {
	old := Client
	idMu.Lock()
	oldIdentity := current
	current = Identity{Token: "fixture", Expires: time.Now().Add(time.Hour)}
	idMu.Unlock()
	defer func() { Client = old; idMu.Lock(); current = oldIdentity; idMu.Unlock() }()
	var releases Releases
	for i := 0; i < 20; i++ {
		releases.Items = append(releases.Items, Playlist{ID: fmt.Sprintf("spotify:album:r%02d", i)})
	}
	var requests []string
	sparse := false
	Client = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		var req struct {
			Variables struct {
				URI    string
				Offset int
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			return nil, err
		}
		id := req.Variables.URI
		requests = append(requests, id)
		guest := "guest"
		if sparse {
			guest = "different"
		}
		doc := fmt.Sprintf(`{"data":{"albumUnion":{"uri":"%s","name":"Fixture album","tracksV2":{"totalCount":1,"items":[{"track":{"uri":"spotify:track:%s","name":"Fixture song","artists":{"items":[{"uri":"spotify:artist:host"},{"uri":"spotify:artist:%s"}]},"playability":{"playable":true}}}]}}}}`, id, idOf(id), guest)
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(doc))}, nil
	})}
	got, err := ScanGuestTracks("spotify:artist:guest", releases, GuestTrackScan{})
	if err != nil || len(got.Tracks) != 12 || got.ReleaseIndex != 12 || len(requests) != 12 {
		t.Fatalf("first artist grid batch: tracks=%d cursor=%d requests=%d error=%v", len(got.Tracks), got.ReleaseIndex, len(requests), err)
	}
	more, err := ScanGuestTracks("spotify:artist:guest", releases, got)
	if err != nil || len(more.Tracks) != 20 || more.HasMore(releases) || requests[12] != releases.Items[12].ID {
		t.Fatalf("artist grid batch did not resume: %+v error=%v", more, err)
	}
	sparse = true
	requests = nil
	empty, err := ScanGuestTracks("spotify:artist:guest", releases, GuestTrackScan{})
	if err != nil || len(empty.Tracks) != 0 || empty.ReleaseIndex != 14 || len(requests) != 14 || !empty.HasMore(releases) {
		t.Fatalf("sparse scan did not stop at request budget: %+v requests=%d error=%v", empty, len(requests), err)
	}
}
