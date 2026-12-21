package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"vinyl/internal/l10n"
)

func TestRetireDotMatrixAndAlbumSleeveWithoutChangingOtherPreferences(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "APPDATA", "LOCALAPPDATA"} {
		t.Setenv(name, dir)
	}
	path, err := settingsPath()
	if err != nil {
		t.Fatal(err)
	}
	relative, err := filepath.Rel(dir, path)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		t.Fatalf("fixture outside its own profile: %q, %v", path, err)
	}
	s := defaultSettings()
	s.AppTheme, s.MiniTheme, s.LyricsVisualizer, s.IconPack, s.path = dotMatrixTheme, dotMatrixTheme, sleeveMode, "rounded", path
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	got := loadSettings()
	if got.AppTheme != "" || got.MiniTheme != "" || got.LyricsVisualizer != "" || got.IconPack != "rounded" {
		t.Fatalf("did not return just retired selections to defaults: %q %q %q %q", got.AppTheme, got.MiniTheme, got.LyricsVisualizer, got.IconPack)
	}
	if selectedAppTheme(dotMatrixTheme) != nil ||
		slices.ContainsFunc(appearanceThemeOptions, func(t appColorTheme) bool { return t.id == dotMatrixTheme }) ||
		slices.ContainsFunc(selectableAppThemes, func(t appColorTheme) bool { return t.id == dotMatrixTheme }) ||
		albumVisualizerModeAllowed(sleeveMode) {
		t.Fatal("retired theme or visualizer is still available")
	}
	if theme := selectedAppTheme(carbonThemeID); theme == nil || theme.name != "Nothing" {
		t.Fatal("renaming Carbon lost the existing saved identity")
	}
	a, b := "spotify:album:abcdefghijklmnopqrstuv", "spotify:album:bcdefghijklmnopqrstuvw"
	file := filepath.Join(dir, "retired-albums.json")
	if err := os.WriteFile(file, []byte("{\"version\":1,\"modes\":{\""+a+"\":\"album-sleeve\",\""+b+"\":\"disc\"}}"), 0600); err != nil {
		t.Fatal(err)
	}
	albums, err := readAlbumVisualizers(file)
	if err != nil || len(albums) != 1 || albums[b] != "disc" {
		t.Fatalf("removing sleeve overrode another album’s saved visualizer: %v / %v", albums, err)
	}
	testLanguage(t, "en")
	if l10n.T("Simple") != "Simple" || l10n.T("CD-DVD") != "CD-DVD" {
		t.Fatal("visualizer or default theme shown under the wrong name")
	}
}
