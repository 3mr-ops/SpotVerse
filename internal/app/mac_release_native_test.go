//go:build darwin

package app

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

func TestMacMenuBarSettingsNavigationENAR(t *testing.T) {
	old := i18n.Locale()
	t.Cleanup(func() { i18n.SetLocaleFunc(func() string { return old }) })
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			i18n.SetLocaleFunc(func() string { return lang })
			a := newTestApp()
			a.settings = defaultSettings()
			a.route = route{page: pageSettings}
			v := ui.NewTester(a.view, 1200, 820)
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			click(t, v, l10n.T("Menu bar player"))
			v.Frame()
			if a.settingsSection != settingsTaskbar {
				t.Fatal("menu bar settings not opened from its tab")
			}
			sw, ok := v.AccessByRole(ui.RoleSwitch, l10n.T("Show menu bar player"))
			if !ok || sw.Checked {
				t.Fatal("off-by-default toggle missing")
			}
			v.ClickAt(sw.Bounds.X+sw.Bounds.W/2, sw.Bounds.Y+sw.Bounds.H/2)
			v.Frame()
			if !a.settings.MiniTaskbar || a.tray != nil {
				t.Fatal("isolated UI settings did not enable the persisted setting")
			}
		})
	}
}

func TestMacTranslationLockExclusive(t *testing.T) {
	dir := t.TempDir()
	first, err := macM2MLock(dir, "fixture.lock")
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	if second, err := macM2MLock(dir, "fixture.lock"); err == nil {
		second.Close()
		t.Fatal("two model processes received the same lock")
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	locked, err := macM2MLock(dir, "fixture.lock")
	if err != nil {
		t.Fatalf("lock did not release: %v", err)
	}
	locked.Close()
}

func TestMacTranslationCommandPrivateEnvironmentAndCancellation(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PYTHONPATH", "untrusted")
	t.Setenv("SPOTVERSE_PARENT_FD", "bad-fixture")
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	cmd := macTranslationCommand(ctx, dir, io.Discard, "/bin/sleep", "10")
	for _, v := range cmd.Env {
		if strings.HasPrefix(v, "PYTHONPATH=") || strings.HasPrefix(v, "SPOTVERSE_PARENT_FD=") {
			t.Fatal("inherited external Python configuration")
		}
	}
	if err := cmd.Run(); err == nil || ctx.Err() != context.DeadlineExceeded {
		t.Fatalf("owned synthetic process was not canceled: %v", err)
	}
}
