package app

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"testing"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestHomeShelfRangeBoundsWarmOffscreenWork(t *testing.T) {
	for _, tt := range []struct {
		n           int
		x, w, card  float32
		first, last int
	}{
		{0, 0, 500, 100, 0, 0},
		{4, 0, 500, 100, 0, 4},
		{120, 0, 500, 100, 0, 7},
		{120, 4950, 500, 100, 47, 57},
		{120, 11500, 500, 100, 113, 120},
		{120, 50000, 500, 100, 117, 120},
	} {
		first, last := homeShelfRange(tt.n, tt.x, tt.w, tt.card)
		if first != tt.first || last != tt.last {
			t.Fatalf("%+v => %d–%d", tt, first, last)
		}
	}
}

func TestHomeShelfVirtualRangeKeepsFarCardsInBothDirections(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprint(rtl), func(t *testing.T) {
			a := newTestApp()
			a.settings = defaultSettings()
			s := spotify.HomeSection{URI: "spotify:section:warm", Title: "Warm shelf", Total: 60}
			for i := range 60 {
				p := &spotify.Playlist{ID: fmt.Sprintf("spotify:playlist:item%d", i), Name: fmt.Sprintf("Warm %02d", i)}
				s.Items = append(s.Items, spotify.HomeItem{List: p})
			}
			v := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Padding(15, 270).Children(func() { a.shelf(c.Key("test"), &s) })
			}, 1100, 600)
			if rtl {
				v.SetDirection(ui.RightToLeft)
			}
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			v.Frame()
			v.Frame()
			state := a.homeShelves[":"+sectionKey(&s)]
			if !v.HasText("Warm 00") || v.HasText("Warm 59") || state.MaxX <= 0 {
				t.Fatal("wrong initial shelf range")
			}
			extent := state.MaxX
			state.X = extent
			v.Frame()
			v.Frame()
			if !v.HasText("Warm 59") || v.HasText("Warm 00") || state.MaxX != extent {
				t.Fatalf("far card missing or shelf extent changed: %v / %v", state.MaxX, extent)
			}
			if err := v.Click("Warm 59"); err != nil || a.next == nil {
				t.Fatalf("far card could not open: %v", err)
			}
		})
	}
}

func TestHomeShelfArabicHeaderArrowsFollowPhysicalDirection(t *testing.T) {
	testLanguage(t, "ar")
	back, forward, backKey, forwardKey := homeShelfArrowDirections(ui.RightToLeft)
	if back != iconForward || forward != iconBack || backKey != ": scroll right" || forwardKey != ": scroll left" {
		t.Fatal("Arabic arrows do not point in the direction they scroll")
	}
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.Language = "ar"
	s := spotify.HomeSection{URI: "spotify:section:rtl-arrows", Title: "استمعت إليها مؤخرًا", Total: 20}
	for i := range 20 {
		p := &spotify.Playlist{ID: fmt.Sprintf("spotify:playlist:rtl%d", i), Name: fmt.Sprintf("Playlist %d", i)}
		s.Items = append(s.Items, spotify.HomeItem{List: p})
	}
	v := ui.NewTester(func(c *ui.Context) { a.shelf(c.Key("rtl"), &s) }, 1100, 500)
	v.SetDirection(ui.RightToLeft)
	v.SetPreferences(ui.Preferences{ReduceMotion: true})
	v.Frame()
	v.Frame()
	title := l10n.T(s.Title)
	previous := title + l10n.T(backKey)
	next := title + l10n.T(forwardKey)
	prevRect, hasPrev := v.Find(previous)
	nextRect, hasNext := v.Find(next)
	allRect, hasAll := v.Find(l10n.T("Show all"))
	if !hasPrev || !hasNext || !hasAll || allRect.X >= nextRect.X || nextRect.X >= prevRect.X {
		t.Fatalf("RTL order from left should be Show all, left arrow, right arrow: %+v %+v %+v", allRect, nextRect, prevRect)
	}
	state := a.homeShelves[":"+sectionKey(&s)]
	if state.X != 0 || state.MaxX <= 0 {
		t.Fatalf("incorrect starting scroll %v/%v", state.X, state.MaxX)
	}
	if err := v.Click(next); err != nil {
		t.Fatal(err)
	}
	v.Frame()
	if state.X <= 0 {
		t.Fatal("left arrow did not advance right-to-left")
	}
	if err := v.Click(previous); err != nil {
		t.Fatal(err)
	}
	v.Frame()
	if state.X != 0 {
		t.Fatal("right arrow did not return to start", state.X)
	}
	if err := v.Click(l10n.T("Show all")); err != nil {
		t.Fatal(err)
	}
	v.Frame()
	if a.next == nil || a.next.page != pageSection {
		t.Fatal("Show all did not open the section")
	}
}
