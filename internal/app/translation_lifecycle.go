package app

import (
	"context"
	"io/fs"
	"strings"

	"github.com/egoist/mygo"

	"vinyl/internal/player"
)

type translationCycle struct{ cancel context.CancelFunc }

type bundledTranslationLifecycle struct {
	assets        fs.FS
	cycle         *translationCycle
	ready, failed bool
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
	local := bundledTranslationSupported && strings.TrimRight(strings.TrimSpace(a.settings.LyricsEndpoint), "/") == player.BundledTranslationURL
	if !wanted || !local {
		if tr.cycle != nil {
			tr.cycle.cancel()
		}
		tr.ready, tr.failed = false, false
		a.translationSetup = ""
	}
	a.pl.SetLyricsTranslationDemand(wanted, !local || tr.ready)
	if wanted && local && tr.cycle == nil && !tr.failed {
		a.beginBundledTranslation(tr)
	}
}

func (a *app) beginBundledTranslation(tr *bundledTranslationLifecycle) {
	ctx, cancel := context.WithCancel(context.Background())
	cycle := &translationCycle{cancel: cancel}
	tr.cycle = cycle
	a.translationSetup = "Starting offline lyrics translation."
	go func() {
		runBundledTranslation(ctx, tr.assets, func(message string, ready bool) {
			mygo.RunOnMain(func() {
				if a.translationLifecycle != tr || tr.cycle != cycle || ctx.Err() != nil {
					return
				}
				a.translationSetup, tr.ready = message, ready
				a.redraw()
			})
		})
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
	if tr := a.translationLifecycle; tr != nil && tr.cycle != nil {
		tr.cycle.cancel()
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
