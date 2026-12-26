package spotify

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Album pages reuse the release metadata already present in their response;
// the presence of track data does not by itself establish a release date.
func TestAlbumDetailPassesThroughReleaseNote(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			Operation string `json:"operationName"`
			Variables struct {
				URI string `json:"uri"`
			} `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&q); err != nil || q.Operation != "getAlbum" {
			http.Error(w, "unexpected test query", http.StatusBadRequest)
			return
		}
		note := ""
		if q.Variables.URI == "spotify:album:timecapsule" {
			note = `,"type":"EP","date":{"year":2008}`
		}
		fmt.Fprintf(w, `{"data":{"albumUnion":{"uri":%q,"name":"Time capsule","tracksV2":{"totalCount":0}%s}}}`, q.Variables.URI, note)
	}))
	defer srv.Close()
	prev := pathfinderURL
	pathfinderURL = srv.URL
	SetIdentity(Identity{Token: "test", Expires: time.Now().Add(time.Hour)})
	defer func() { pathfinderURL = prev; SetIdentity(Identity{}) }()
	for _, tc := range []struct{ id, note string }{{"timecapsule", "2008 · EP"}, {"unknown", ""}} {
		pl, err := PlaylistDetail("spotify:album:" + tc.id)
		if err != nil {
			t.Fatal(err)
		}
		if pl.Note != tc.note {
			t.Fatalf("%s: note %q, want %q", tc.id, pl.Note, tc.note)
		}
	}
}

// Album headers must not fabricate a missing month or day.
func TestAlbumReleaseDateRetainsSourcePrecision(t *testing.T) {
	for _, tc := range []struct {
		iso, precision   string
		year, month, day int
		want             string
	}{
		{"2021-06-03T00:00:00Z", "day", 0, 0, 0, "2021-06-03"},
		{"2021-06-01T00:00:00Z", "month", 0, 0, 0, "2021-06"},
		{"2021-01-01", "year", 0, 0, 0, "2021"},
		{"", "", 2021, 0, 0, "2021"},
		{"", "", 2021, 4, 31, "2021-04"},
		{"", "", 0, 0, 0, ""},
	} {
		if got := albumReleaseDate(tc.iso, tc.precision, tc.year, tc.month, tc.day); got != tc.want {
			t.Errorf("%+v => %q", tc, got)
		}
	}
}
