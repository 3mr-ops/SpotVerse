package app

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

// The release badge and localized settings search must open one dedicated
// tab; only there is a version-specific, explicit update action available.
func TestAboutUpdatesRoutesAndReview(t *testing.T) {
	for _, tc := range []struct {
		lang, theme string
		w, h        int
		compact     bool
	}{
		{"en", "midnight", 1240, 880, false},
		{"en", "midnight", 640, 920, true},
		{"ar", "midnight", 760, 880, true},
		{"ar", "material-light", 850, 880, true},
	} {
		t.Run(fmt.Sprintf("%s-%s-%d", tc.lang, tc.theme, tc.w), func(t *testing.T) {
			testLanguage(t, tc.lang)
			r := &release{Version: "9.9.8", Notes: "## What's new\n- Fixture change one\n- Fixture change two\n## Verification\nchecksum details"}
			a, _ := updateApp(r, nil)
			a.settings.Language = tc.lang
			a.settings.AppTheme = tc.theme
			a.settings.SidebarCollapsed = tc.compact
			a.checkUpdate(false)
			tt := ui.NewTester(a.view, tc.w, tc.h)
			if tc.lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			// The update badge on all sidebar variants, not a direct state edit.
			click(t, tt, l10n.T("New version  [2]")+r.Version)
			tt.Advance(700 * time.Millisecond)
			tt.Frame()
			if a.route.page != pageSettings || a.settingsSection != settingsAbout {
				t.Fatal("update badge routed to the wrong tab")
			}
			tab, ok := tt.AccessByRole(ui.RoleTab, l10n.T("About & Updates"))
			if !ok || !tab.Selected || !tab.Focusable {
				t.Fatalf("inaccessible selected tab: %+v", tab)
			}
			first, fok := tt.Find("· Fixture change one")
			last, lok := tt.Find("· Fixture change two")
			action, aok := tt.Find(l10n.T("Update and restart"))
			if !fok || !lok || !aok || first.Y >= last.Y || last.Y+last.H > action.Y+1 {
				t.Fatalf("release notes are not above the update action: %+v %+v %+v", first, last, action)
			}
			if tt.HasText("checksum details") {
				t.Fatal("machine metadata was shown as a changelog item")
			}
			saveTestFrame(t, tt, fmt.Sprintf("settings-about-updates-%s-%d.png", tc.lang, tc.w))
			click(t, tt, l10n.T("Account & system"))
			if a.settingsSection != settingsSystem || tt.HasText(l10n.T("Credits")) || tt.HasText(l10n.T("Update and restart")) {
				t.Fatal("About/update controls are still in system settings")
			}
			// Use the real search box; do not install or render detached update
			// controls in a result listing.
			click(t, tt, l10n.T("Search settings"))
			tt.Type(l10n.T("Update and restart"))
			tt.Advance(250 * time.Millisecond)
			tt.Frame()
			if tt.HasText(l10n.T("Update and restart")) && tt.HasText("· Fixture change one") {
				t.Fatal("search leaked update review into another tab")
			}
			click(t, tt, l10n.T("Open About & Updates"))
			if a.settingsSection != settingsAbout || a.settingsQuery != "" || a.route.page != pageSettings {
				t.Fatal("search result did not open full update review")
			}
			if a.upd.stage != updateAvailable || a.upd.found != r {
				t.Fatal("navigation changed the reviewed release")
			}
		})
	}
}

// A long official release body keeps the seven actual changelog bullets,
// instead of filling the review with appended verification metadata.
func TestUpdateReviewNotesPreferChangelog(t *testing.T) {
	body := "# Vynero 9.9.8\nOfficial release.\n## What's new\n- First\n- Second\n- Third\n### More detail\n- Fourth\n- Fifth\n- Sixth\n- Seventh\n## Verification\n- ZIP digest: fixture"
	want := []string{"· First", "· Second", "· Third", "· Fourth", "· Fifth", "· Sixth", "· Seventh"}
	if got := updateReviewLines(body); !reflect.DeepEqual(got, want) {
		t.Fatalf("review lines=%q", got)
	}
	if got := updateReviewLines("- Plain notes"); !reflect.DeepEqual(got, []string{"· Plain notes"}) {
		t.Fatalf("plain review=%q", got)
	}
}
