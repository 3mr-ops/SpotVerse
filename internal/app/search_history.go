package app

import (
	"encoding/json"
	"github.com/egoist/mygo/ui"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
	"vinyl/internal/l10n"
)

// Adapted from MySpotify #81 by enricoottavoita. History is local only.
const maxSearches = 10
const clearSearchHistoryOption = "\x00clear-search-history"
const searchHistoryFile = "searches.json"

var startSidebarSearch = (*app).runSearch

func loadSearchHistory() []string {
	p, err := playedPath(searchHistoryFile)
	if err != nil {
		return nil
	}
	return readSearchHistory(p)
}
func readSearchHistory(path string) []string {
	b, err := os.ReadFile(path)
	if err != nil || len(b) > 1024*1024 {
		return nil
	}
	var saved []string
	if json.Unmarshal(b, &saved) != nil {
		return nil
	}
	var clean []string
	for i := len(saved) - 1; i >= 0; i-- {
		clean = rememberSearch(clean, saved[i])
	}
	return clean
}
func rememberSearch(history []string, q string) []string {
	q = strings.Join(strings.Fields(q), " ")
	if q == "" || strings.ContainsRune(q, 0) {
		return history
	}
	out := []string{q}
	for _, prev := range history {
		if !strings.EqualFold(prev, q) {
			out = append(out, prev)
		}
		if len(out) == maxSearches {
			break
		}
	}
	return out
}
func writeSearchHistory(path string, history []string) error {
	if history == nil {
		history = []string{}
	}
	b, err := json.Marshal(history)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".searches-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
func (a *app) saveSearchHistory() {
	if a.settings.path == "" {
		return
	}
	p, err := playedPath(searchHistoryFile)
	if err == nil {
		err = writeSearchHistory(p, a.searchHistory)
	}
	if err != nil {
		log.Printf("Could not save search history: %v", err)
	}
}

var recentSearchTransition = ui.ElementTransition{Duration: 145 * time.Millisecond, Enter: &ui.Motion{Y: 3}}

func (a *app) sidebarSearchInput(c *ui.Context) {
	cb := ui.ComboboxBase(c.Key("search"), &a.query)
	in := cb.Input.Bind(&a.searchBox).Grow(1).Placeholder(l10n.T("Search songs and artists")).FontSize(13).Label(l10n.T("Search"))
	if a.searchFocus {
		in.Focus()
		a.searchFocus = false
	}
	cb.Popup(func(panel ui.Element) {
		// Clear the combobox options as soon as the user begins typing.
		if strings.TrimSpace(a.query) != "" || len(a.searchHistory) == 0 {
			return
		}
		p := popoverColors(a.pal.dark)
		panel.Margin(6, 0, 0, 0).MinWidth(215).Padding(5).Gap(2).Radius(12).Background(p.fill).Border(0.5, p.edge)
		if !c.Preferences().ReduceMotion {
			panel.Transition(recentSearchTransition)
		}
		item := func(value, text string, icon *ui.SVG) {
			row := cb.Item(value).Row().Height(30).PaddingX(8).Gap(8).Radius(6).AlignItems(ui.Center)
			if row.Highlighted() {
				row.Background(a.pal.hover)
			}
			row.Children(func() {
				ui.Icon(c, icon).Size(14, 14).TextColor(a.pal.muted)
				ui.Text(c, text).Direction(lyricDirection(text)).Grow(1).MinWidth(0).TextAlign(ui.Start).FontSize(13).TextColor(a.pal.text).SingleLine()
			})
		}
		for _, q := range a.searchHistory {
			item(q, q, iconRecent)
		}
		item(clearSearchHistoryOption, l10n.T("Clear recent searches"), iconX)
	})
	if value, ok := cb.Chosen(); ok {
		a.suggestions.open = false
		if value == clearSearchHistoryOption {
			a.searchHistory = nil
			a.saveSearchHistory()
		} else if strings.TrimSpace(a.query) == "" {
			a.query = value
			a.search(value)
		}
		return
	}
	if in.Submitted() && strings.TrimSpace(a.query) != "" {
		cb.SetOpen(false)
		a.suggestions.open = false
		a.search(a.query)
	}
}
