package app

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
)

// updateApp is newTestApp with an updater that answers found, or fails with
// fail, without the network, and runs what it would run off the main thread
// at once.
func updateApp(found *release, fail error) (*app, *int) {
	a := newTestApp()
	a.settings = defaultSettings()
	relaunched := new(int)
	a.upd = updates{
		enabled:  true,
		check:    func(context.Context) (*release, error) { return found, fail },
		relaunch: func() { *relaunched++ },
		spawn:    func(f func()) { f() },
		post:     func(f func()) { f() },
	}
	return a, relaunched
}

func settingsTester(a *app, sections ...settingsSection) *ui.Tester {
	a.open(route{page: pageSettings})
	if len(sections) > 0 {
		a.settingsSection = sections[0]
	}
	tt := ui.NewTester(a.view, 1200, 2600)
	tt.Frame()
	return tt
}

func updateSettingsTester(a *app) *ui.Tester {
	return settingsTester(a, settingsAbout)
}

func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
}

// A new version shows over the account row; in the settings, 更新并重启
// installs it, showing how far it got, and starts it.
func TestUpdateInstalls(t *testing.T) {
	var reports []float64
	found := &release{Version: "9.9.0", Notes: "## 9.9.0\n\n- **更快**的换歌\n- 新的 `MV` 小标"}
	a, relaunched := updateApp(found, nil)
	found.install = func(_ context.Context, progress func(done, total int64)) error {
		for _, n := range []int64{0, 10, 11, 50, 100} {
			progress(n, 100)
			reports = append(reports, a.upd.progress)
		}
		return nil
	}
	main := ui.NewTester(a.view, 1000, 700)
	main.Frame()
	if main.HasText("New version 9.9.0") {
		t.Fatal("a new version shows before any check")
	}
	a.checkUpdate(false)
	main.Frame()
	if !main.HasText("New version 9.9.0") {
		t.Fatal("no New version 9.9.0 over the account row")
	}

	tt := updateSettingsTester(a)
	for _, s := range []string{"New version 9.9.0", "· 更快的换歌", "· 新的 MV 小标"} {
		if !tt.HasText(s) {
			t.Fatalf("the settings show no %q", s)
		}
	}
	click(t, tt, "Update and restart")
	if want := []float64{0, 0.1, 0.11, 0.5, 1}; !reflect.DeepEqual(reports, want) {
		t.Fatalf("progress %v, want %v", reports, want)
	}
	if a.upd.stage != updateReady || *relaunched != 1 {
		t.Fatalf("stage %v, relaunched %d times", a.upd.stage, *relaunched)
	}
}

// A release that changes during the legacy install-time freshness
// check is reviewed before a second click. An offline recheck still
// uses the previously reviewed signed release.
func TestUpdateRequiresReviewOfChangedRelease(t *testing.T) {
	var installed []string
	rel := func(v, notes string) *release {
		r := &release{Version: v, Notes: notes}
		r.install = func(context.Context, func(int64, int64)) error {
			installed = append(installed, v+":"+notes)
			return nil
		}
		return r
	}
	for _, latest := range []*release{rel("9.9.1", "Newer notes"), rel("9.9.0", "Revised notes")} {
		installed = nil
		a, relaunched := updateApp(rel("9.9.0", "Original notes"), nil)
		a.checkUpdate(false)
		a.upd.check = func(context.Context) (*release, error) { return latest, nil }
		tt := updateSettingsTester(a)
		click(t, tt, "Update and restart")
		if len(installed) != 0 || *relaunched != 0 || a.upd.stage != updateAvailable || a.upd.found != latest {
			t.Fatalf("changed release was not held for review: installed=%v found=%v", installed, a.upd.found)
		}
		if !tt.HasText(latest.Notes) || tt.HasText("Original notes") || !tt.HasText("The available update changed.") {
			t.Fatal("the new release review was not displayed")
		}
		click(t, tt, "Update and restart")
		if !reflect.DeepEqual(installed, []string{latest.Version + ":" + latest.Notes}) || *relaunched != 1 {
			t.Fatalf("reviewed release was not installed: %v", installed)
		}
	}
	installed = nil
	a, _ := updateApp(rel("9.9.0", "Original notes"), nil)
	a.checkUpdate(false)
	a.upd.check = func(context.Context) (*release, error) { return nil, errors.New("offline") }
	tt := updateSettingsTester(a)
	click(t, tt, "Update and restart")
	if !reflect.DeepEqual(installed, []string{"9.9.0:Original notes"}) {
		t.Fatalf("offline refresh did not retain the reviewed release: %v", installed)
	}
}

// A failed download says so and offers the update again.
func TestUpdateInstallFails(t *testing.T) {
	found := &release{Version: "9.9.0"}
	found.install = func(context.Context, func(int64, int64)) error { return errors.New("signature mismatch") }
	a, relaunched := updateApp(found, nil)
	a.checkUpdate(false)
	tt := updateSettingsTester(a)
	click(t, tt, "Update and restart")
	if a.upd.stage != updateAvailable || *relaunched != 0 {
		t.Fatalf("stage %v, relaunched %d times", a.upd.stage, *relaunched)
	}
	if !tt.HasText("Could not install the update: Could not connect to GitHub. Check your connection or proxy.") || !tt.HasText("Update and restart") {
		t.Fatal("the failure is not told, or the update not offered again")
	}
}

// Asking finds it up to date, or says why it could not tell; a check of
// the app's own that fails says nothing.
func TestUpdateCheck(t *testing.T) {
	a, _ := updateApp(nil, nil)
	tt := updateSettingsTester(a)
	click(t, tt, "Check for updates")
	if !tt.HasText("Up to date") || !a.upd.latest || a.upd.checked.IsZero() {
		t.Fatal("not up to date after checking")
	}

	a, _ = updateApp(nil, context.DeadlineExceeded)
	a.checkUpdate(false)
	if a.upd.err != "" {
		t.Fatalf("a check of its own told: %q", a.upd.err)
	}
	tt = updateSettingsTester(a)
	click(t, tt, "Check for updates")
	if !tt.HasText("Could not check for updates: Connection to GitHub timed out") {
		t.Fatal("no Could not check for updates: Connection to GitHub timed out")
	}

	// A version found before stays found when a later check fails.
	found := &release{Version: "9.9.0"}
	a, _ = updateApp(found, nil)
	a.checkUpdate(false)
	a.upd.check = func(context.Context) (*release, error) { return nil, errors.New("offline") }
	a.checkUpdate(false)
	if a.upd.stage != updateAvailable || a.upd.found != found {
		t.Fatalf("stage %v, found %v after a failed check", a.upd.stage, a.upd.found)
	}
}

// A copy that cannot update itself points to the releases, and checks
// nothing.
func TestUpdateDisabled(t *testing.T) {
	a, _ := updateApp(&release{Version: "9.9.0"}, nil)
	a.upd.enabled = false
	a.checkUpdate(true)
	a.watchUpdates()
	if a.upd.stage != updateIdle || !a.upd.checked.IsZero() {
		t.Fatal("a copy that cannot update checked")
	}
	tt := updateSettingsTester(a)
	for _, s := range []string{"This copy cannot update itself", "Use an updated Vynero package from your verified release source."} {
		if !tt.HasText(s) {
			t.Fatalf("no %q", s)
		}
	}
	if tt.HasText("Check automatically") || tt.HasText("Open downloads") {
		t.Fatal("自动检查更新 shows where nothing updates")
	}
}

// 自动检查更新 is saved as it is switched, and on by default, also for
// settings kept before there was one.
func TestAutoUpdateSetting(t *testing.T) {
	a, _ := updateApp(nil, nil)
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	tt := updateSettingsTester(a)
	// The switch, at the end of its row: its label is the row's too.
	label, ok1 := tt.Find("Check automatically")
	desc, ok2 := tt.Find("Check GitHub at launch and every 12 hours. Notify only; updates are installed manually.")
	if !ok1 || !ok2 {
		t.Fatal("no row for 自动检查更新")
	}
	// The switch, at the end of its row: its label is the row's too, so the
	// press goes by where the row ends, at the window's right edge.
	tt.ClickAt(1200-pagePad-16-18, (label.Y+desc.Y+desc.H)/2)
	tt.Frame()
	b, err := os.ReadFile(a.settings.path)
	if err != nil {
		t.Fatal(err)
	}
	var saved settings
	if err := json.Unmarshal(b, &saved); err != nil || saved.AutoUpdate {
		t.Fatalf("saved AutoUpdate %v, %v", saved.AutoUpdate, err)
	}

	old := defaultSettings()
	if err := json.Unmarshal([]byte(`{"cacheMB": 512, "volume": 0.5}`), &old); err != nil || !old.AutoUpdate {
		t.Fatalf("settings of 0.3.0 load with AutoUpdate %v, %v", old.AutoUpdate, err)
	}
}

func TestNoteLines(t *testing.T) {
	got := noteLines("## 0.4.0\n\n- 不登录也能**逛**\n* `⌘,` 打开设置\n\n一段话\n- 四\n- 五", 4)
	want := []string{"· 不登录也能逛", "· ⌘, 打开设置", "一段话", "…"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// ⌘, on the settings, with Now Playing over them, shows them: open went
// back for a page open already and left Now Playing up, so the shortcut did
// nothing that could be seen.
func TestSettingsShowFromUnderNowPlaying(t *testing.T) {
	a := newTestApp()
	tt := updateSettingsTester(a)
	a.nowPlaying = true
	tt.Frame()
	a.openSettings()
	if a.nowPlaying || a.route.page != pageSettings {
		t.Fatalf("now playing %v, page %v", a.nowPlaying, a.route.page)
	}
}
