package spotify

import (
	"encoding/json"
	"testing"
)

// Preserve the actual precision of artist-overview release dates; a year
// with an ISO default of January 1 must not become a dated single.
func TestArtistOverviewReleaseDatePrecision(t *testing.T) {
	for _, tc := range []struct{ date, want string }{
		{`{"year":2024}`, "2024"},
		{`{"year":2026,"month":6,"day":12}`, "2026-06-12"},
		{`{"isoString":"2025-01-01T00:00:00Z","precision":"YEAR"}`, "2025"},
		{`{}`, ""},
	} {
		var release gqlRelease
		if err := json.Unmarshal([]byte(`{"uri":"spotify:album:fixture","name":"Fixture","date":`+tc.date+`}`), &release); err != nil {
			t.Fatal(err)
		}
		if got := release.playlist(nil).ReleaseDate; got != tc.want {
			t.Fatalf("date %s: got %q; want %q", tc.date, got, tc.want)
		}
	}
}
