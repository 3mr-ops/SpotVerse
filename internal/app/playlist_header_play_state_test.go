package app

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/spotify"
)

func TestPlaylistHeaderPlayPausesAndResumesOnlyItsCollection(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	source := &spotify.Playlist{ID: "spotify:playlist:first", Name: "First List", Tracks: []spotify.Track{{ID: "one", Name: "First Song"}, {ID: "second", Name: "Second Song"}}}
	other := &spotify.Playlist{ID: "spotify:playlist:other", Name: "Other List", Tracks: source.Tracks}
	a.playlists[source.ID], a.playlists[other.ID] = source, other
	a.route = route{page: pagePlaylist, playlist: source.ID}
	view := ui.NewTester(a.playlistPage, 1200, 800)
	view.Frame()
	click(t, view, "Play")
	if a.activeCollectionURI() != source.ID || !a.pl.Playing() {
		t.Fatal("header did not start its playlist")
	}
	view.Frame()
	click(t, view, "Pause")
	if a.pl.Playing() || a.activeCollectionURI() != source.ID {
		t.Fatal("header did not pause its playlist without replacing it")
	}
	view.Frame()
	click(t, view, "Play")
	if !a.pl.Playing() || a.activeCollectionURI() != source.ID {
		t.Fatal("header Play did not resume its own playlist")
	}
	a.route = route{page: pagePlaylist, playlist: other.ID}
	view.Frame()
	if _, ok := view.Find("Pause"); ok {
		t.Fatal("inactivity cannot be inferred from equal playlist track lists")
	}
	click(t, view, "Play")
	if a.activeCollectionURI() != other.ID || !a.pl.Playing() {
		t.Fatal("other playlist Play did not start a fresh context")
	}
}

func TestPlaylistHeaderWaitsForConnectContextAndControlsIt(t *testing.T) {
	testLanguage(t, "en")
	a := testConnectApp(t)
	a.pl.Changed = a.playbackChanged
	list := &spotify.Playlist{ID: "spotify:playlist:remote", Name: "Remote List", Tracks: []spotify.Track{{ID: "one", Name: "Shared Song"}}}
	a.playlists[list.ID] = list
	a.route = route{page: pagePlaylist, playlist: list.ID}
	view := ui.NewTester(a.playlistPage, 1200, 800)
	snapshot := func(context string, at int, paused bool) {
		raw := fmt.Sprintf("{\"active_device_id\":\"phone\",\"server_timestamp_ms\":\"%d\",\"player_state\":{\"is_playing\":true,\"is_paused\":%t,\"context_uri\":\"%s\",\"track\":{\"uri\":\"spotify:track:one\",\"metadata\":{\"title\":\"Shared Song\"}}}}", at, paused, context)
		a.connectEvent(spotify.ConnectEvent{Kind: "cluster", Data: json.RawMessage(raw)})
		view.Frame()
	}
	snapshot("spotify:playlist:different", 1, false)
	click(t, view, "Play")
	view.Frame()
	if _, ok := view.Find("Pause"); ok {
		t.Fatal("pending request showed Pause before exact Connect context")
	}
	snapshot(list.ID, 2, false)
	click(t, view, "Pause")
	if len(a.connect.jobs) != 2 {
		t.Fatalf("expected one play and one pause command, got %d", len(a.connect.jobs))
	}
	snapshot(list.ID, 3, true)
	click(t, view, "Play")
	if len(a.connect.jobs) != 3 || a.queuedFrom != nil {
		t.Fatal("remote resume started a new queue instead of controlling current playlist")
	}
}
