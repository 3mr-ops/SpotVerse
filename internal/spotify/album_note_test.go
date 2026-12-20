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
