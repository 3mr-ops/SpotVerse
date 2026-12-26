package app

import (
	"context"
	"io/fs"
	"strings"

	"github.com/egoist/mygo"

	"vinyl/internal/player"
)

type translationCycle struct {
	cancel context.CancelFunc
	m2m    bool
}

type bundledTranslationLifecycle struct {
	assets        fs.FS
	cycle         *translationCycle
	ready, failed bool
	installing    bool
	installCancel context.CancelFunc
	installNote   string
	lastM2M       bool
}

type lyricSurfaceDemand struct{ main, desktop, mini bool }

func (s lyricSurfaceDemand) wantsTranslation(enabled, song bool) bool {
	return enabled && song && (s.main || s.desktop || s.mini)
}

func shownLyricsWindow(w *mygo.Window) bool {
	return w != nil && w.IsVisible() && !w.IsMinimized()
}

func (a *app) syncTranslationDemand() {
	tr := a.translationLifecycle
	if tr == nil || a.pl == nil {
		return
	}
	mainLyrics := false
	if a.nowPlaying && shownLyricsWindow(a.win) {
		mainLyrics = a.npPane == paneLyrics || a.npPane == paneStage
		// Theater replaces those panes; only its optional captions use lyrics.
		if a.theater() {
			mainLyrics = a.settings.MVLyrics
		}
	}
	surfaces := lyricSurfaceDemand{
		main:    mainLyrics,
		desktop: a.desk != nil && a.desk.shown && a.settings.DeskUnder == "" && a.settings.deskStyle().under,
		mini:    a.settings.MiniVisible && a.miniExpanded && a.miniPage == miniLyrics && shownLyricsWindow(a.mini),
	}
	track := a.pl.Current()
	wanted := !a.quitting && surfaces.wantsTranslation(a.translationEnabled(), track != nil && !track.Episode)
	endpoint := strings.TrimRight(strings.TrimSpace(a.settings.lyricsOptions().Endpoint), "/")
	m2m := endpoint == player.M2MTranslationURL
	if m2m != tr.lastM2M {
		tr.failed = false
		tr.lastM2M = m2m
	}
	managed := managedTranslationEndpoint(endpoint)
	local := bundledTranslationSupported && managed
	if !wanted || !local || (tr.cycle != nil && tr.cycle.m2m != m2m) {
		if tr.cycle != nil {
			tr.cycle.cancel()
		}
		tr.ready, tr.failed = false, false
		a.translationSetup = ""
	}
	if wanted && managed && !bundledTranslationSupported {
		a.translationSetup = "Offline translation could not start."
	}
	a.pl.SetLyricsTranslationDemand(wanted, !managed || tr.ready)
	if wanted && local && tr.cycle == nil && !tr.failed {
		a.beginBundledTranslation(tr, m2m)
	}
}

func (a *app) beginBundledTranslation(tr *bundledTranslationLifecycle, m2m bool) {
	ctx, cancel := context.WithCancel(context.Background())
	cycle := &translationCycle{cancel: cancel, m2m: m2m}
	tr.cycle = cycle
	a.translationSetup = "Starting offline lyrics translation."
	go func() {
		status := func(message string, ready bool) {
			mygo.RunOnMain(func() {
				if a.translationLifecycle != tr || tr.cycle != cycle || ctx.Err() != nil {
					return
				}
				a.translationSetup, tr.ready = message, ready
				a.redraw()
			})
		}
		if m2m {
			runM2MTranslation(ctx, status)
		} else {
			runBundledTranslation(ctx, tr.assets, status)
		}
		mygo.RunOnMain(func() {
			if a.translationLifecycle != tr || tr.cycle != cycle {
				return
			}
			tr.cycle, tr.ready = nil, false
			// A quick off/on waits for the canceled job before starting
			// its replacement. A server failure does not spawn a loop.
			tr.failed = ctx.Err() == nil
			cancel()
			a.redraw()
		})
	}()
}

func (a *app) stopTranslation() {
	if tr := a.translationLifecycle; tr != nil {
		if tr.cycle != nil {
			tr.cycle.cancel()
		}
		if tr.installCancel != nil {
			tr.installCancel()
		}
	}
	a.translationLifecycle = nil
	if a.pl != nil {
		a.pl.SetLyricsTranslationDemand(false, false)
	}
}

func (a *app) watchLyricsWindow(w *mygo.Window) {
	w.OnShow(a.syncTranslationDemand)
	w.OnHide(a.syncTranslationDemand)
	w.OnMinimize(a.syncTranslationDemand)
	w.OnRestore(a.syncTranslationDemand)
}
