package player

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

func TestLyricsTranslationDemandCancelsWithoutLosingText(t *testing.T) {
	started := make(chan struct{}, 2)
	canceled := make(chan struct{}, 2)
	respond := make(chan struct{}, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		started <- struct{}{}
		select {
		case <-r.Context().Done():
			canceled <- struct{}{}
		case <-respond:
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, "{\"translatedText\":[\"Visible translation.\"]}")
		}
	}))
	defer server.Close()
	posted := make(chan func(), 4)
	tr := spotify.Track{ID: "test-song"}
	p := &Player{post: func(f func()) { posted <- f }, track: &tr, lyricsLoaded: true,
		lyrics:        []lyrics.Line{{Text: "The original song."}},
		lyricsOptions: LyricsOptions{Language: "en", Endpoint: server.URL}}
	await := func(ch <-chan struct{}, msg string) {
		t.Helper()
		select {
		case <-ch:
		case <-time.After(time.Second):
			t.Fatal(msg)
		}
	}
	flush := func() {
		t.Helper()
		select {
		case fn := <-posted:
			fn()
		case <-time.After(time.Second):
			t.Fatal("translation completion not posted")
		}
	}
	p.SetLyricsTranslationDemand(false, false)
	p.translateCurrentLyrics()
	if p.lyricsTranslating {
		t.Fatal("translation ran without a displayed surface")
	}
	p.SetLyricsTranslationDemand(true, false)
	await(started, "displaying lyrics did not start a configured external request")
	p.SetLyricsTranslationDemand(false, false)
	await(canceled, "last surface closing did not cancel its request")
	flush()
	if p.lyrics[0].Text != "The original song." || p.HasLyricsTranslation() {
		t.Fatal("cancel lost original lyrics or applied a stale result")
	}
	p.SetLyricsTranslationDemand(true, false)
	await(started, "opening lyrics again did not restart translation")
	respond <- struct{}{}
	flush()
	if !p.HasLyricsTranslation() || len(p.lyricsCache) != 1 {
		t.Fatal("translation did not cache")
	}
	p.SetLyricsTranslationDemand(false, false)
	p.SetLyricsTranslationDemand(true, false)
	if p.lyricsTranslating || !p.HasLyricsTranslation() || len(p.lyricsCache) != 1 {
		t.Fatal("surface toggle discarded or refetched the cache")
	}
}

func TestBundledLyricsDemandWaitsForRuntimeReadiness(t *testing.T) {
	tr := spotify.Track{ID: "test-local"}
	p := &Player{track: &tr, lyricsLoaded: true, lyrics: []lyrics.Line{{Text: "Local fixture"}},
		lyricsOptions: LyricsOptions{Language: "en", Endpoint: BundledTranslationURL}}
	p.SetLyricsTranslationDemand(true, false)
	if p.lyricsTranslating || p.lyricsTranslationTried {
		t.Fatal("bundled request started before the job became ready")
	}
}
