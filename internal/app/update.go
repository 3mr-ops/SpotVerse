package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

// Vynero updates itself with MyGo's signed updates. mygo build signs each
// platform's archive and manifest with the release key, and they go up with
// the GitHub release; mygo.json names the repository and holds the public
// key. The app reads its platform's manifest in the latest release, and
// downloads, checks and swaps in a newer version, then starts it. A build of
// go build, or a copy where it cannot write (still in the disk image), can
// only point to the releases page.

type updateStage int

const (
	updateIdle updateStage = iota // not asked yet, or up to date
	updateChecking
	updateAvailable
	updateDownloading
	updateReady // the new version is in place, to start
)

// release is a newer version, and how to install it.
type release struct {
	Version, Notes string
	install        func(ctx context.Context, progress func(done, total int64)) error
}

// updates is where updating is at. Like the rest of app it belongs to the
// main thread: checks and downloads run with spawn and come back with post.
type updates struct {
	enabled  bool
	check    func(context.Context) (*release, error) // nil when up to date
	relaunch func()
	spawn    func(func()) // runs off the main thread
	post     func(func()) // runs on it

	stage    updateStage
	found    *release
	progress float64 // of the download, 0–1
	err      string  // why the last check or download the listener asked for failed
	detail   string  // and what it said
	checked  time.Time
	latest   bool // the last check found nothing newer
}

// myGoUpdates is the updater of a build of mygo build.
func myGoUpdates(post func(func())) updates {
	return updates{
		enabled: mygo.Updater.Enabled(),
		check: func(ctx context.Context) (*release, error) {
			u, err := mygo.Updater.Check(ctx)
			if err != nil || u == nil {
				return nil, err
			}
			return &release{Version: u.Version, Notes: u.Notes, install: u.Install}, nil
		},
		relaunch: func() { mygo.App.Relaunch() },
		spawn:    func(fn func()) { go fn() },
		post:     post,
	}
}

// checkUpdate asks whether there is a newer version. manual is the listener
// asking, who is told why it failed; a check of the app's own fails quietly.
func (a *app) checkUpdate(manual bool) {
	u := &a.upd
	if !u.enabled || u.stage == updateChecking || u.stage == updateDownloading || u.stage == updateReady {
		return
	}
	before, check := u.stage, u.check
	u.stage, u.err, u.detail = updateChecking, "", ""
	u.spawn(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		found, err := check(ctx)
		u.post(func() {
			u.checked = time.Now()
			switch {
			case err != nil:
				u.stage = before // a version found before is still there
				if manual {
					u.err, u.detail = l10n.T("Could not check for updates: ")+updateError(err), err.Error()
				}
			case found == nil:
				u.stage, u.found, u.latest = updateIdle, nil, true
			default:
				u.stage, u.found, u.latest = updateAvailable, found, false
			}
		})
	})
}

// installUpdate downloads the update, checks its signature and puts it in
// place of this copy on the disk, then starts it.
func (a *app) installUpdate() {
	u := &a.upd
	found := u.found
	if u.stage != updateAvailable || found == nil {
		return
	}
	u.stage, u.progress, u.err, u.detail = updateDownloading, 0, "", ""
	check := u.check
	u.spawn(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
		defer cancel()
		// What was found may be hours old, with a later version out since:
		// asking again installs the latest at once, not one to update from.
		cctx, ccancel := context.WithTimeout(ctx, 30*time.Second)
		if latest, err := check(cctx); err == nil && latest != nil {
			found = latest
			u.post(func() { u.found = latest })
		}
		ccancel()
		shown := -1
		err := found.install(ctx, func(done, total int64) {
			if total <= 0 {
				return
			}
			if pct := int(done * 100 / total); pct != shown { // a frame a percent, not a chunk
				shown = pct
				u.post(func() {
					if u.stage == updateDownloading {
						u.progress = float64(pct) / 100
					}
				})
			}
		})
		u.post(func() {
			if err != nil {
				u.stage, u.err, u.detail = updateAvailable, l10n.T("Could not install the update: ")+updateError(err), err.Error()
				return
			}
			u.stage = updateReady
			// Quitting keeps the settings, where playback was, and closes
			// the player's page (OnBeforeQuit), as quitting from the menu
			// does; the new version picks up from there.
			u.relaunch()
		})
	})
}

// watchUpdates checks a while after opening and every 12 hours after,
// unless the settings say not to.
func (a *app) watchUpdates() {
	u := &a.upd
	if !u.enabled {
		return
	}
	u.spawn(func() {
		time.Sleep(10 * time.Second)
		for {
			u.post(func() {
				if a.settings.AutoUpdate {
					a.checkUpdate(false)
				}
			})
			time.Sleep(12 * time.Hour)
		}
	})
}

// updateError says why, for people.
func updateError(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return l10n.T("Connection to GitHub timed out")
	case strings.Contains(err.Error(), "404"):
		return l10n.T("The latest GitHub release has no update package yet")
	}
	return l10n.T("Could not connect to GitHub. Check your connection or proxy.")
}

// noteLines puts the Markdown release notes in a few lines of plain text:
// no headings or emphasis, items as bullets, the rest cut.
func noteLines(md string, max int) []string {
	var out []string
	for _, line := range strings.Split(md, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		for _, bullet := range []string{"- ", "* "} {
			if rest, ok := strings.CutPrefix(line, bullet); ok {
				line = "· " + rest
			}
		}
		out = append(out, strings.NewReplacer("**", "", "`", "").Replace(line))
	}
	if max > 0 && len(out) > max {
		out = append(out[:max-1], "…")
	}
	return out
}

// releaseVersion is shared by the app and its version label.
const releaseVersion = "1.3.5"

var PrivatePreview bool      // set before app startup for the isolated Windows preview
var ReusePreviewProfile bool // explicit official Windows launch against the existing isolated profile

// Keep experimental utility availability consistent for an explicitly reused
// preview profile. Ordinary official installs keep the original restrictions.
func previewUtilitiesEnabled() bool { return PrivatePreview || ReusePreviewProfile }

// appVersion is the user-facing release label.

func appVersion() string {
	if PrivatePreview {
		return "Preview"
	}
	return releaseVersion
}

// aboutRows are the settings' 关于: the version, and updating. row is the
// settings' row: a label, what it says below it, and its control.
func (a *app) aboutRows(c *ui.Context, row func(label, desc string, control func())) {
	p := a.pal
	u := &a.upd
	row(l10n.T("Vynero")+" "+appVersion(), l10n.T("A Spotify desktop player. Not affiliated with Spotify."), func() { brandMark(c.Key("about-brand"), 44) })
	row(l10n.T("Credits"), l10n.T("Original project and third-party notices are included with the source."), func() {})
	switch {
	case !u.enabled:
		row(l10n.T("This copy cannot update itself"), l10n.T("Use an updated Vynero package from your verified release source."), func() {})
	case u.stage == updateAvailable:
		row(l10n.T("New version ")+u.found.Version, l10n.T("Current: ")+appVersion()+l10n.T(". Vynero will restart during the update."), func() {
			if motionPrimaryButton(c.Key("install-update"), l10n.T("Update and restart")).Clicked() {
				a.installUpdate()
			}
		})
		if lines := noteLines(u.found.Notes, 8); len(lines) > 0 {
			ui.Column(c).Padding(10, 16).Gap(4).Children(func() {
				for _, line := range lines {
					ui.Text(c, line).FontSize(12).TextColor(p.muted).LineHeight(1.4)
				}
			})
		}
	case u.stage == updateDownloading:
		row(l10n.T("Downloading ")+u.found.Version, fmt.Sprintf(l10n.T("%d%%. Vynero will restart when ready."), int(u.progress*100)), func() {
			ui.Progress(c, u.progress).Width(140)
		})
	case u.stage == updateReady:
		row(u.found.Version+l10n.T(" is installed"), l10n.T("Restart Vynero to use it"), func() {
			if motionPrimaryButton(c.Key("restart-update"), l10n.T("Restart now")).Clicked() {
				u.relaunch()
			}
		})
	default: // not asked, up to date, asking
		title, desc := l10n.T("Check for a new version"), l10n.T("Not checked yet")
		if u.latest {
			now := time.Now()
			at := u.checked.Format("15:04")
			if y, m, d := u.checked.Date(); y != now.Year() || m != now.Month() || d != now.Day() {
				at = u.checked.Format("01-02 15:04")
			}
			title, desc = l10n.T("Up to date"), fmt.Sprintf(l10n.T("Last checked %s"), at)
		}
		row(title, desc, func() {
			label := l10n.T("Check for updates")
			if u.stage == updateChecking {
				label = l10n.T("Checking…")
			}
			if motionButton(c.Key("check-update"), label).Disabled(u.stage == updateChecking).Clicked() {
				a.checkUpdate(true)
			}
		})
	}
	if u.err != "" {
		ui.Text(c, u.err).FontSize(12).TextColor(ui.RGB(229, 72, 77)).Padding(10, 16).Tooltip(u.detail)
	}
	if u.enabled {
		row(l10n.T("Check automatically"), l10n.T("Check GitHub at launch and every 12 hours. Notify only; updates are installed manually."), func() {
			if ui.Switch(c.Key("auto-update"), &a.settings.AutoUpdate).Label(l10n.T("Check automatically")).Changed() {
				a.settings.save()
				if a.settings.AutoUpdate {
					a.checkUpdate(false)
				}
			}
		})
	}
}

// updateBadge sits over the account row when there is a new version, and
// opens the settings, where it is installed.
func (a *app) updateBadge(c *ui.Context) {
	u := &a.upd
	if u.found == nil || u.stage != updateAvailable && u.stage != updateDownloading && u.stage != updateReady {
		return
	}
	p := a.pal
	text := l10n.T("New version  [2]") + u.found.Version
	b := ui.ButtonBase(c.Key("update-badge")).Height(30).PaddingX(10).Radius(9).AlignItems(ui.Center).Justify(ui.Start).
		Label(text).Tooltip(l10n.T("Open settings to update Vynero")).FocusRing(false)
	if b.Hovered() {
		b.Background(p.hover)
	}
	b.Children(func() {
		ui.Box(c).Size(7, 7).Radius(3.5).Background(p.accent).Shrink(0)
		ui.Text(c, text).FontSize(12.5).FontWeight(600).TextColor(p.accent).SingleLine().Margin(0, 0, 0, 8)
	})
	if b.Clicked() {
		a.openSettings()
	}
}
