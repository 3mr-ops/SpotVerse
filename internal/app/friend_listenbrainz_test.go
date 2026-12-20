package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

type friendListenTestTransport func(*http.Request) (*http.Response, error)

func (f friendListenTestTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func friendListenTestResponse(r *http.Request, code int, headers http.Header, body string) *http.Response {
	return &http.Response{StatusCode: code, Header: headers, Body: io.NopCloser(strings.NewReader(body)), Request: r}
}

func TestFriendListenBrainzOnlyAnonymousBoundedTimes(t *testing.T) {
	now := time.Date(2026, time.December, 20, 12, 0, 0, 0, time.UTC)
	const username = "José Example"
	calls := 0
	client := newFriendListenClient(friendListenTestTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != http.MethodGet || r.URL.Scheme != "https" || r.URL.Host != friendListenHost ||
			r.URL.EscapedPath() != "/1/user/Jos%C3%A9%20Example/listens" || r.URL.User != nil ||
			r.URL.Query().Get("count") != "5" ||
			r.URL.Query().Get("min_ts") != fmt.Sprint(now.Add(-friendListenLookback).Unix()) ||
			len(r.URL.Query()) != 2 || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" ||
			r.Header.Get("Referer") != "" || r.Header.Get("User-Agent") != friendListenUserAgent ||
			r.Header.Get("Accept") != "application/json" || r.Body != nil {
			t.Fatalf("unsafe or unexpected request: %s %s %v", r.Method, r.URL, r.Header)
		}
		raw := fmt.Sprintf(`{"payload":{"user_id":"José Example","listens":[
			{"listened_at":%d,"track_metadata":{"track_name":"unclassified track data","artist_name":"unclassified artist data","additional_info":{"origin_url":"https://unrelated.invalid"}}},
			{"listened_at":%d},{"listened_at":%d},{"listened_at":0}]}}`,
			now.Add(-2*time.Minute).Unix(), now.Add(time.Hour).Unix(), now.Add(-time.Minute).Unix())
		return friendListenTestResponse(r, http.StatusOK, http.Header{
			"X-Ratelimit-Remaining": {"0"}, "X-Ratelimit-Reset-In": {"7"},
		}, raw), nil
	}), func() time.Time { return now })
	ctx := context.Background()
	stamps, err := client.recent(ctx, username)
	if err != nil || len(stamps) != 2 || !stamps[0].Equal(now.Add(-time.Minute)) ||
		!stamps[1].Equal(now.Add(-2*time.Minute)) || calls != 1 {
		t.Fatalf("expected only valid sorted timestamps: %v / %v / %d", stamps, err, calls)
	}
	now = now.Add(6 * time.Second)
	if _, err := client.recent(ctx, username); err != errFriendListenWait || calls != 1 {
		t.Fatal("ignored provider rate headers or retried on its own")
	}
	now = now.Add(time.Second)
	if _, err := client.recent(ctx, username); err != nil || calls != 2 {
		t.Fatal("an explicit request did not resume after the provider's window")
	}
	for _, bad := range []string{"", "..", "%2e%2e", "a/b", "a\\b", "https://listenbrainz.org/user/a/", "a@b", "a\u202Eb", "a\nadmin"} {
		if friendListenProfileURL(bad) != "" {
			t.Fatalf("invalid input escaped its profile path: %q", bad)
		}
		if _, err := client.recent(ctx, bad); err != errFriendListenUnavailable || calls != 2 {
			t.Fatalf("invalid username resulted in a request: %q", bad)
		}
	}
	if got := friendListenProfileURL(username); got != "https://listenbrainz.org/user/Jos%C3%A9%20Example/" {
		t.Fatalf("incorrect canonical profile URL: %q", got)
	}
}

func TestFriendListenBrainzRejectsRedirectsErrorsAndUnboundedResponses(t *testing.T) {
	cases := []struct {
		name      string
		code      int
		heads     http.Header
		body      string
		transport error
		want      error
	}{
		{name: "unknown", code: 404, want: errFriendListenUnknown},
		{name: "redirect", code: 302, heads: http.Header{"Location": {"https://unrelated.invalid/user/a"}}, want: errFriendListenUnavailable},
		{name: "mismatch", code: 200, body: `{"payload":{"user_id":"Different","listens":[]}}`, want: errFriendListenUnavailable},
		{name: "malformed", code: 200, body: `{"payload":{"user_id":"Fixture","listens":[{}`, want: errFriendListenUnavailable},
		{name: "oversized", code: 200, body: strings.Repeat("x", friendListenBodyLimit+1), want: errFriendListenUnavailable},
		{name: "rate limited", code: 429, heads: http.Header{"Retry-After": {"15"}}, want: errFriendListenWait},
		{name: "timeout", transport: context.DeadlineExceeded, want: errFriendListenUnavailable},
		{name: "empty", code: 200, body: `{"payload":{"user_id":"Fixture","listens":[]}}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Date(2026, time.December, 20, 12, 0, 0, 0, time.UTC)
			calls := 0
			client := newFriendListenClient(friendListenTestTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.URL.Host != friendListenHost {
					t.Fatalf("requested redirect origin %s", r.URL)
				}
				if tc.transport != nil {
					return nil, tc.transport
				}
				return friendListenTestResponse(r, tc.code, tc.heads, tc.body), nil
			}), func() time.Time { return now })
			alreadyCancelled, cancel := context.WithCancel(context.Background())
			cancel()
			if _, err := client.recent(alreadyCancelled, "Fixture"); !errors.Is(err, context.Canceled) || calls != 0 {
				t.Fatal("cancelled click attempted a request")
			}
			if items, err := client.recent(context.Background(), "Fixture"); err != tc.want || len(items) != 0 || calls != 1 {
				t.Fatalf("wanted only one safe request: %v / %v / %d", items, err, calls)
			}
			if _, err := client.recent(context.Background(), "Fixture"); err != errFriendListenWait || calls != 1 {
				t.Fatal("failed to cap calls at one per second")
			}
			if tc.code == http.StatusTooManyRequests {
				now = now.Add(10 * time.Second)
				if _, err := client.recent(context.Background(), "Fixture"); err != errFriendListenWait || calls != 1 {
					t.Fatal("ignored Retry-After")
				}
			}
		})
	}
}

func TestFriendListenBrainzActivityNeverPersistsProviderData(t *testing.T) {
	temp := t.TempDir()
	path := filepath.Join(temp, "local-friend-listenbrainz.json")
	if err := changeFriendListenLink(path, "fixture", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("declining or removing a missing link created tracking state")
	}
	if err := changeFriendListenLink(path, "fixture", "Sample Public"); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(path)
	if err != nil || string(first) != `{"version":1,"profiles":{"fixture":"Sample Public"}}` {
		t.Fatalf("sidecar kept more than the manually selected handle: %s / %v", first, err)
	}
	corrupt := []byte(`{"version":1,"profiles":{},"listens":[]}`)
	if err := os.WriteFile(path, corrupt, 0600); err != nil {
		t.Fatal(err)
	}
	if err := changeFriendListenLink(path, "fixture", "Other"); err != errFriendListenLinks {
		t.Fatal("unknown data was not treated as an incompatible sidecar")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, corrupt) {
		t.Fatal("invalid sidecar was overwritten")
	}
}

func TestFriendListenBrainzOptInNativeENAR(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			picks := friendPicksFixture(t)
			paths := t.TempDir()
			path := func(owner string) string { return filepath.Join(paths, friendPicksFilename(owner)+".public") }
			oldPath, oldFetch, oldOpen := friendListenLinksPath, fetchFriendPublicListens, openFriendExternal
			t.Cleanup(func() {
				friendListenLinksPath, fetchFriendPublicListens, openFriendExternal = oldPath, oldFetch, oldOpen
			})
			friendListenLinksPath = func(owner string) (string, error) {
				if owner == "" {
					t.Fatal("signed-out detail tried to read local tracking settings")
				}
				return path(owner), nil
			}
			var calls, opens []string
			var pending context.Context
			var finish func([]time.Time, error)
			fetchFriendPublicListens = func(_ *app, ctx context.Context, name string, done func([]time.Time, error)) {
				calls = append(calls, name)
				pending, finish = ctx, done
			}
			openFriendExternal = func(target string) error { opens = append(opens, target); return nil }
			const friend, alias, handle = "public-fixture", "Mira", "Public Fixture"
			const actor, other = "activity-owner-one", "activity-owner-two"
			a := newTestApp()
			a.profile.UserID = actor
			a.settings = defaultSettings()
			a.settings.path = filepath.Join(paths, "settings-fixture.json")
			a.settings.Language = lang
			a.settings.Friends = []friendShortcut{{ID: friend, Alias: alias}}
			a.route = route{page: pageFriends}
			v := ui.NewTester(a.view, 1120, 1000)
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			if lang == "ar" {
				v.SetSize(796, 1000)
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			view := l10n.T("View friend") + ": " + alias
			add, input, refresh := l10n.T("Add ListenBrainz profile"), l10n.T("ListenBrainz username"), l10n.T("Refresh public listen times")
			click(t, v, view)
			if v.HasText(refresh) || len(calls) != 0 {
				t.Fatal("viewing a friend implicitly fetched provider history")
			}
			click(t, v, add)
			click(t, v, input)
			v.Type("not-a-username@example.invalid")
			click(t, v, l10n.T("Save"))
			if !v.HasText(l10n.T("Enter a public ListenBrainz username, not a link or email.")) || len(calls) != 0 {
				t.Fatal("invalid input reached the provider or lacked feedback")
			}
			click(t, v, l10n.T("Cancel"))
			if _, err := os.Stat(path(actor)); !os.IsNotExist(err) {
				t.Fatal("cancel persisted a provider link")
			}
			click(t, v, add)
			click(t, v, input)
			v.Type(handle)
			click(t, v, l10n.T("Save"))
			v.Advance(10 * time.Second)
			if !v.HasText(refresh) || len(calls) != 0 || a.pl.Current() != nil {
				t.Fatal("saving a link, elapsed time or redraw automatically loaded listens")
			}
			disk, err := readFriendListenLinks(path(actor))
			if err != nil || len(disk.Profiles) != 1 || disk.Profiles[friend] != handle {
				t.Fatalf("missing account-local, explicitly entered association: %+v / %v", disk, err)
			}
			click(t, v, refresh)
			if len(calls) != 1 || calls[0] != handle || !v.HasText(l10n.T("Loading… [2]")) {
				t.Fatalf("explicit click did not send exactly the selected public handle: %v", calls)
			}
			stamp := time.Date(2026, time.December, 20, 10, 10, 10, 0, time.UTC)
			finish([]time.Time{stamp}, nil)
			v.Frame()
			if !v.HasText(formatFriendListenTime(stamp)) || !v.HasText(l10n.T("Latest public listen times")) ||
				a.nowPlaying || a.pl.Current() != nil || len(a.art.busy) != 0 || len(a.loadingPl) != 0 {
				t.Fatal("provider time was missing or attempted to advance playback, navigate, or fetch artwork")
			}
			click(t, v, l10n.T("Open public ListenBrainz profile"))
			if len(opens) != 1 || opens[0] != "https://listenbrainz.org/user/Public%20Fixture/" || len(calls) != 1 {
				t.Fatal("explicit profile handoff used a noncanonical destination or read more data")
			}
			click(t, v, refresh)
			click(t, v, l10n.T("Back to Friends"))
			if pending.Err() != context.Canceled {
				t.Fatal("leaving the friend did not cancel its async read")
			}
			finish([]time.Time{stamp}, nil)
			click(t, v, view)
			if len(calls) != 2 || v.HasText(formatFriendListenTime(stamp)) {
				t.Fatal("late callback or reopening revealed old listen data")
			}
			click(t, v, refresh)
			a.profile = &spotify.Profile{UserID: other}
			v.Frame()
			if pending.Err() != context.Canceled {
				t.Fatal("switching account did not cancel its async read")
			}
			finish([]time.Time{stamp}, nil)
			click(t, v, view)
			if v.HasText(refresh) || v.HasText(formatFriendListenTime(stamp)) || len(calls) != 3 {
				t.Fatal("another account inherited the linked provider or latest response")
			}
			a.profile = &spotify.Profile{UserID: actor}
			v.Frame()
			click(t, v, view)
			click(t, v, refresh)
			click(t, v, l10n.T("Remove ListenBrainz profile"))
			if pending.Err() != context.Canceled {
				t.Fatal("unlinking did not cancel the provider read")
			}
			finish([]time.Time{stamp}, nil)
			v.Frame()
			disk, err = readFriendListenLinks(path(actor))
			if err != nil || len(disk.Profiles) != 0 || v.HasText(refresh) || v.HasText(formatFriendListenTime(stamp)) || len(calls) != 4 {
				t.Fatal("unlink failed closed or performed an implicit provider request")
			}
			if _, err := os.Stat(picks(actor)); !os.IsNotExist(err) {
				t.Fatal("public activity modified the shared Spotify picks store")
			}
		})
	}
}
