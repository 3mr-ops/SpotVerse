package app

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"path/filepath"
	"slices"
	"testing"
	"vinyl/internal/l10n"
)

func TestRecentSearchHistoryPersistsAndClears(t *testing.T) {
	p := filepath.Join(t.TempDir(), searchHistoryFile)
	var h []string
	for i := range 12 {
		h = rememberSearch(h, fmt.Sprintf("Query %d", i))
	}
	h = rememberSearch(h, "  query  5  ")
	if len(h) != 10 || h[0] != "query 5" {
		t.Fatal(h)
	}
	n := 0
	for _, s := range h {
		if s == "query 5" || s == "Query 5" {
			n++
		}
	}
	if n != 1 {
		t.Fatal(h)
	}
	if err := writeSearchHistory(p, h); err != nil {
		t.Fatal(err)
	}
	if got := readSearchHistory(p); !slices.Equal(got, h) {
		t.Fatal(got)
	}
	if err := writeSearchHistory(p, nil); err != nil {
		t.Fatal(err)
	}
	if got := readSearchHistory(p); len(got) != 0 {
		t.Fatal(got)
	}
}
func TestRecentSearchSidebarClickDownEnterAndClear(t *testing.T) {
	old := startSidebarSearch
	t.Cleanup(func() { startSidebarSearch = old })
	var ran []string
	startSidebarSearch = func(a *app, q string) { a.searched = q; ran = append(ran, q) }
	a := newTestApp()
	a.searchHistory = []string{"Lana Del Rey", "Charli XCX"}
	tt := ui.NewTester(a.view, 1200, 820)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Charli XCX"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !slices.Equal(ran, []string{"Charli XCX"}) || a.searchHistory[0] != "Charli XCX" {
		t.Fatalf("ran=%v history=%v", ran, a.searchHistory)
	}
	a.query = ""
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if !tt.HasText("Clear recent searches") {
		t.Fatal("Down did not open recent searches")
	}
	tt.Type("Lan")
	tt.Frame()
	if tt.HasText("Clear recent searches") {
		t.Fatal("recent options stayed open while typing")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(ran) != 2 || ran[1] != "Lan" {
		t.Fatal(ran)
	}
	a.query = ""
	tt.Frame()
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Clear recent searches"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(a.searchHistory) != 0 || len(ran) != 2 {
		t.Fatalf("ran=%v history=%v", ran, a.searchHistory)
	}
}

func TestArabicRecentSearchLocallyClears(t *testing.T) {
	testLanguage(t, "ar")
	a := newTestApp()
	a.settings.Language = "ar"
	a.searchHistory = []string{"لوجي Live 2026"}
	tr := ui.NewTester(a.view, 1200, 820)
	tr.SetDirection(ui.RightToLeft)
	tr.SetPreferences(ui.Preferences{ReduceMotion: true})
	tr.Frame()
	if err := tr.Click(l10n.T("Search")); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	label := l10n.T("Clear recent searches")
	if label == "Clear recent searches" || !tr.HasText("لوجي Live 2026") || !tr.HasText(label) {
		t.Fatal("Arabic history or local clear label not rendered")
	}
	if err := tr.Click(label); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if len(a.searchHistory) != 0 {
		t.Fatal(a.searchHistory)
	}
}
