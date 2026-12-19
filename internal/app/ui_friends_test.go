package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

func TestFriendsOfficialProfileLinksOnly(t *testing.T) {
	cases := map[string]string{
		" https://open.spotify.com/user/spotverse-demo?si=ignored#share ": "spotverse-demo",
		"https://open.spotify.com/intl-pt-BR/user/demo_99/":               "demo_99",
		"https://open.spotify.com/user/demo%20name":                       "",
		"https://open.spotify.com/user/demo%2fother":                      "",
		"https://open.spotify.com/user/..":                                "",
		"https://open.spotify.com/user/demo//":                            "",
		"https://open.spotify.com/user/demo/open":                         "",
		"https://open.spotify.com/artist/demo":                            "",
		"https://spotify.link/redirect":                                   "",
		"http://open.spotify.com/user/demo":                               "",
		"https://open.spotify.com:444/user/demo":                          "",
		"https://open.spotify.com@other.example/user/demo":                "",
		"https://open.spotify.com.other.example/user/demo":                "",
	}
	for link, want := range cases {
		if got := friendProfileID(link); got != want {
			t.Errorf("%q => %q, want %q", link, got, want)
		}
	}
	if got := normalizedFriendAlias(" \u202e test  friend "); got != "test friend" {
		t.Fatalf("alias = %q", got)
	}
}

func TestFriendsUIIsLocalInEnglishAndArabic(t *testing.T) {
	oldOpen := openFriendExternal
	t.Cleanup(func() { openFriendExternal = oldOpen })
	for _, locale := range []string{"en", "ar"} {
		t.Run(locale, func(t *testing.T) {
			oldLocale := i18n.Locale()
			i18n.SetLocaleFunc(func() string { return locale })
			t.Cleanup(func() { i18n.SetLocaleFunc(func() string { return oldLocale }) })
			var links []string
			openFriendExternal = func(link string) error { links = append(links, link); return nil }
			a := newTestApp()
			a.profile = nil // No Spotify sign-in is needed to store or open a shortcut.
			a.settings = defaultSettings()
			a.settings.path = filepath.Join(t.TempDir(), "preview-settings.json")
			v := ui.NewTester(a.view, 1200, 820)
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			if locale == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			click(t, v, l10n.T("Friends"))
			if a.route.page != pageFriends {
				t.Fatal("Friends did not open from the sidebar")
			}
			click(t, v, l10n.T("Spotify profile link"))
			raw := "https://open.spotify.com/user/sample-local?si=not-stored"
			v.Type(raw)
			click(t, v, l10n.T("Alias (optional)"))
			name := "Test Friend"
			if locale == "ar" {
				name = "\u0635\u062f\u064a\u0642 \u062a\u062c\u0631\u064a\u0628\u064a"
			}
			v.Type(name)
			click(t, v, l10n.T("Save profile"))
			if f := a.settings.Friends; len(f) != 1 || f[0].ID != "sample-local" || f[0].Alias != name {
				t.Fatalf("unexpected shortcuts: %+v", f)
			}
			b, err := os.ReadFile(a.settings.path)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(b), "not-stored") {
				t.Fatal("persisted link query")
			}
			var loaded settings
			if err := json.Unmarshal(b, &loaded); err != nil || len(loaded.Friends) != 1 {
				t.Fatalf("saved shortcuts = %+v (%v)", loaded.Friends, err)
			}
			click(t, v, l10n.T("Open in Spotify")+": "+name)
			if len(links) != 1 || links[0] != "https://open.spotify.com/user/sample-local" {
				t.Fatalf("unexpected links: %v", links)
			}
			click(t, v, l10n.T("Edit alias")+": "+name)
			a.friends.editAlias = "Changed"
			v.Frame()
			click(t, v, l10n.T("Save alias"))
			if a.settings.Friends[0].Alias != "Changed" {
				t.Fatal("alias did not update")
			}
			click(t, v, l10n.T("Remove profile")+": Changed")
			if len(a.settings.Friends) != 0 {
				t.Fatal("remove did not update the local list")
			}
		})
	}
}
