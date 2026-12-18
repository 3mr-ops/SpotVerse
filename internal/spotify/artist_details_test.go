package spotify

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Artist overview supplies playlist features and public links separately from release credits.
func TestArtistDetailFeaturesAndSocialLinks(t *testing.T) {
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
	const payload = `{"data":{"artistUnion":{"__typename":"Artist","uri":"spotify:artist:demo","profile":{"name":"Fixture","externalLinks":{"items":[{"url":"https://www.instagram.com/fixture"},{"url":"https://x.com/fixture"},{"url":"https://fixture.com"},{"url":"https://fixture.com"},{"url":"javascript:alert(1)"}]}},"relatedContent":{"appearsOn":{"totalCount":34,"items":[{"releases":{"items":[{"uri":"spotify:album:guest","name":"Real guest album","artists":{"items":[{"uri":"spotify:artist:host","profile":{"name":"Host artist"}}]}}]}}]},"featuringV2":{"items":[{"data":{"__typename":"Playlist","uri":"spotify:playlist:feat","name":"Feature"}},{"data":{"__typename":"Album","uri":"spotify:album:guest","name":"Not a playlist"}}]},"featuredOn":{"items":[{"item":{"data":{"__typename":"Playlist","uri":"spotify:playlist:nested","name":"Nested Feature"}}}]}}}}}`
	Client = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(payload))}, nil
	})}
	pg, err := ArtistDetail("spotify:artist:demo")
	if err != nil {
		t.Fatal(err)
	}
	if len(pg.FeaturedOn) != 2 || pg.FeaturedOn[0].Name != "Feature" || pg.FeaturedOn[1].Name != "Nested Feature" || len(pg.AppearsOn.Items) != 1 || pg.AppearsOn.Items[0].Creator.Nickname != "Host artist" || pg.AppearsOn.Total != 34 || pg.AppearsOnLoaded {
		t.Fatalf("invalid Featured On lists: %+v", pg.FeaturedOn)
	}
	if len(pg.SocialLinks) != 3 || pg.SocialLinks[0].Label != "Instagram" || pg.SocialLinks[1].Label != "X" || pg.SocialLinks[2].Label != "Website" {
		t.Fatalf("invalid social links: %+v", pg.SocialLinks)
	}
}
