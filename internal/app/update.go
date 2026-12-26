package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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
	portable       *portableUpdateAsset
}

// updates is where updating is at. Like the rest of app it belongs to the
// main thread: checks and downloads run with spawn and come back with post.
type updates struct {
	enabled           bool
	check             func(context.Context) (*release, error) // nil when up to date
	relaunch          func()
	spawn             func(func()) // runs off the main thread
	post              func(func()) // runs on it
	chooseDownload    func(string) (string, error)
	revealDownload    func(string) error
	downloadPath      string
	installPortable   func(context.Context, *release, func(int64, int64)) error
	portableInstalled bool

	stage    updateStage
	found    *release
	progress float64 // of the download, 0–1
	err      string  // why the last check or download the listener asked for failed
	detail   string  // and what it said
	notice   string  // a changed release must be reviewed again
	checked  time.Time
	latest   bool // the last check found nothing newer
}

// myGoUpdates is the updater of a build of mygo build.
func myGoUpdates(post func(func()), parent *mygo.Window) updates {
	if !mygo.Updater.Enabled() && runtime.GOOS == "windows" && runtime.GOARCH == "amd64" && !PrivatePreview {
		client := officialUpdateClient()
		u := updates{
			enabled: true,
			check:   func(ctx context.Context) (*release, error) { return checkPortableUpdate(ctx, client, releaseVersion) },
			spawn:   func(fn func()) { go fn() }, post: post,
			chooseDownload: func(name string) (string, error) {
				return mygo.Dialog.Save(mygo.SaveDialogOptions{
					Parent: parent, Title: l10n.T("Save verified Windows update"), DefaultPath: name,
					Filters: []mygo.FileFilter{{Name: "ZIP", Extensions: []string{"zip"}}},
				})
			},
			revealDownload: func(path string) error {
				// Reveal a selected local file; never invoke/open executable content.
				system := os.Getenv("SystemRoot")
				if !filepath.IsAbs(system) {
					return errors.New("Windows system directory unavailable")
				}
				cmd := exec.Command(filepath.Join(system, "explorer.exe"), "/select,", path)
				if err := cmd.Start(); err != nil {
					return err
				}
				return cmd.Process.Release()
			},
		}
		if portableInstallCandidate() {
			u.installPortable = installCurrentVerifiedPortable
			u.relaunch = func() { mygo.App.Relaunch() }
		}
		return u
	}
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
	if !u.enabled || u.stage == updateChecking || u.stage == updateDownloading ||
		u.stage == updateReady && (u.found == nil || u.found.portable == nil || u.portableInstalled) {
		return
	}
	before, check, prior := u.stage, u.check, u.found
	u.stage, u.err, u.detail, u.notice = updateChecking, "", "", ""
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
				if before == updateReady && prior != nil && prior.portable != nil && found.portable != nil &&
					prior.Version == found.Version && prior.portable.sha256 == found.portable.sha256 {
					u.stage, u.found, u.latest = updateReady, found, false
					return
				}
				u.stage, u.found, u.latest = updateAvailable, found, false
				u.downloadPath = ""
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
	if found.portable != nil {
		if u.installPortable != nil {
			a.installSignedPortable(found)
		} else {
			a.downloadPortable(found)
		}
		return
	}
	u.stage, u.progress, u.err, u.detail, u.notice = updateDownloading, 0, "", "", ""
	check := u.check
	u.spawn(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
		defer cancel()
		// Check freshness as before, but never silently substitute a
		// different release or revised notes for the one the listener saw.
		cctx, ccancel := context.WithTimeout(ctx, 30*time.Second)
		latest, err := check(cctx)
		ccancel()
		if err == nil && latest != nil {
			if latest.Version != found.Version || latest.Notes != found.Notes || latest.portable != nil {
				u.post(func() {
					u.stage, u.found = updateAvailable, latest
					u.notice = l10n.T("The available update changed. Review its release notes, then choose the update again.")
				})
				return
			}
			found = latest
			u.post(func() { u.found = latest })
		}
		shown := -1
		err = found.install(ctx, func(done, total int64) {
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

// A single-asset release has no signed MyGo installer. Download only after
// the listener picks a destination; verification completes before showing
// the local ZIP. Do not silently overwrite app files or switch profiles.
func (a *app) downloadPortable(found *release) {
	u := &a.upd
	if u.chooseDownload == nil || found.portable.download == nil {
		return
	}
	path, err := u.chooseDownload(found.portable.name)
	if err != nil {
		u.err, u.detail = l10n.T("Could not save the update."), err.Error()
		return
	}
	if path == "" {
		return
	}
	if filepath.Ext(path) == "" {
		path += ".zip"
	}
	u.stage, u.progress, u.err, u.detail, u.downloadPath, u.notice = updateDownloading, 0, "", "", "", ""
	u.spawn(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
		defer cancel()
		shown := -1
		err := found.portable.download(ctx, path, func(done, total int64) {
			if total <= 0 {
				return
			}
			pct := int(done * 100 / total)
			if pct == shown {
				return
			}
			shown = pct
			u.post(func() {
				if u.stage == updateDownloading {
					u.progress = float64(pct) / 100
				}
			})
		})
		u.post(func() {
			if err != nil {
				u.stage, u.err, u.detail = updateAvailable, l10n.T("Could not save the update."), err.Error()
				if errors.Is(err, errPortableIntegrity) {
					u.err = l10n.T("Update verification failed. Nothing was installed.")
				}
				return
			}
			u.stage, u.downloadPath = updateReady, path
		})
	})
}

// Signed installation is reachable only through the user's explicit
// Update and restart button on a native-qualified, pinned-key build.
func (a *app) installSignedPortable(found *release) {
	u := &a.upd
	install := u.installPortable
	u.stage, u.progress, u.err, u.detail, u.downloadPath, u.notice = updateDownloading, 0, "", "", "", ""
	u.spawn(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
		defer cancel()
		shown := -1
		err := install(ctx, found, func(done, total int64) {
			if total <= 0 {
				return
			}
			pct := int(done * 100 / total)
			if pct == shown {
				return
			}
			shown = pct
			u.post(func() {
				if u.stage == updateDownloading {
					u.progress = float64(pct) / 100
				}
			})
		})
		u.post(func() {
			if err != nil {
				u.stage, u.err, u.detail = updateAvailable, l10n.T("Could not install the update: ")+updateError(err), err.Error()
				// Leave the existing app alone; offer the listener the
				// verified manual ZIP action instead of retrying a swap.
				u.installPortable = nil
				return
			}
			u.stage, u.portableInstalled = updateReady, true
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
	case errors.Is(err, errPortableIntegrity):
		return l10n.T("Update verification failed. Nothing was installed.")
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

// Prefer the actual changelog section to the package manifest/checksum
// text appended by GitHub release tooling. Other releases retain their
// existing plain-text summary.
func updateReviewLines(md string) []string {
	var body []string
	depth := 0
	for _, line := range strings.Split(md, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "#") {
			head := strings.ToLower(strings.TrimSpace(strings.TrimLeft(t, "#")))
			level := len(t) - len(strings.TrimLeft(t, "#"))
			if depth != 0 {
				if level <= depth {
					break
				}
				continue
			}
			if strings.HasPrefix(head, "what's new") || strings.HasPrefix(head, "what’s new") || strings.HasPrefix(head, "changes") || strings.HasPrefix(head, "highlights") || strings.HasPrefix(head, "changelog") || strings.HasPrefix(head, "release notes") {
				depth = level
			}
			continue
		}
		if depth != 0 {
			body = append(body, line)
		}
	}
	if lines := noteLines(strings.Join(body, "\n"), 8); len(lines) > 0 {
		return lines
	}
	return noteLines(md, 8)
}

// Search uses translated aliases as well as common English update terms;
// matching opens the complete review, not a detached install action.
func (a *app) aboutSettingsMatch(query string) bool {
	for _, term := range []string{"About & Updates", "About", "Updates", "What's new", "Release notes", "Credits", "Version", "Vynero", "Check for updates", "Check for a new version", "Check automatically", "Update and restart", "Download update", "Restart now", "Install update", "New version "} {
		if strings.Contains(strings.ToLower(term), query) || strings.Contains(strings.ToLower(l10n.T(term)), query) {
			return true
		}
	}
	return strings.Contains(strings.ToLower(appVersion()), query) || a.upd.found != nil && strings.Contains(strings.ToLower(a.upd.found.Version), query)
}

// releaseVersion is shared by the app and its version label.
const releaseVersion = "1.3.10"

var PrivatePreview bool      // set before app startup for the isolated Windows preview
var ReusePreviewProfile bool // explicit official Windows launch against the existing isolated profile

// LocalCandidate identifies an unreleased, same-profile build for private testing.
// Set by the build linker, not by a user setting; the official version remains unchanged.
var LocalCandidate string

// Keep experimental utility availability consistent for an explicitly reused
// preview profile. Ordinary official installs keep the original restrictions.
func previewUtilitiesEnabled() bool { return PrivatePreview || ReusePreviewProfile }

// appVersion is the user-facing release label.

func appVersion() string {
	if PrivatePreview {
		return "Preview"
	}
	if LocalCandidate == "1" || LocalCandidate == "2" || LocalCandidate == "3" || LocalCandidate == "4" || LocalCandidate == "5" || LocalCandidate == "6" || LocalCandidate == "7" {
		label := releaseVersion + " · " + l10n.T("Local preview")
		if LocalCandidate != "1" {
			label += " " + LocalCandidate
		}
		return label
	}
	return releaseVersion
}

// aboutRows identifies the installed application and credits. Update actions
// appear separately below it in the same About & Updates tab.
func (a *app) aboutRows(c *ui.Context, row func(label, desc string, control func())) {
	row(l10n.T("Vynero")+" "+appVersion(), l10n.T("A Spotify desktop player. Not affiliated with Spotify."), func() { brandMark(c.Key("about-brand"), 44) })
	row(l10n.T("Credits"), l10n.T("Original project and third-party notices are included with the source."), func() {})
}

func (a *app) updateRows(c *ui.Context, row func(label, desc string, control func())) {
	p := a.pal
	u := &a.upd
	switch {
	case !u.enabled:
		row(l10n.T("This copy cannot update itself"), l10n.T("Use an updated Vynero package from your verified release source."), func() {})
	case u.stage == updateAvailable:
		found := u.found
		if found == nil {
			return
		}
		// Keep the version, summary, and explicit action in the same card.
		// The notes come first, even on a narrow scrolling page. Changing
		// the release changes the button identity as well.
		ui.Column(c.Key("update-review")).Padding(14, 16).Gap(8).Children(func() {
			ui.Text(c, l10n.T("New version ")+found.Version).FontSize(18).FontWeight(750).TextColor(p.text).Role(ui.RoleHeading).Level(3)
			ui.Text(c, l10n.T("What's new")).FontSize(13.5).FontWeight(650).TextColor(p.accent).Role(ui.RoleHeading).Level(4)
			lines := updateReviewLines(found.Notes)
			if len(lines) == 0 {
				ui.Text(c, l10n.T("No release notes were provided.")).FontSize(12).TextColor(p.muted)
			} else {
				for _, line := range lines {
					metadataText(c, line).FontSize(12.5).TextColor(p.text.Mix(p.muted, .30)).LineHeight(1.45)
				}
			}
			if u.notice != "" {
				ui.Text(c, u.notice).FontSize(12.5).TextColor(p.accent).LineHeight(1.4)
			}
		})
		manual := found.portable != nil && u.installPortable == nil
		desc, action := l10n.T("Current: ")+appVersion()+l10n.T(". Vynero will restart during the update."), l10n.T("Update and restart")
		if manual {
			desc, action = l10n.T("Download a verified Windows ZIP. Your current app and profile stay unchanged."), l10n.T("Download update")
		}
		row(l10n.T("Install update"), desc, func() {
			if motionPrimaryButton(c.Key(found), action).Clicked() && u.found == found {
				a.installUpdate()
			}
		})
	case u.stage == updateDownloading:
		desc := fmt.Sprintf(l10n.T("%d%%. Vynero will restart when ready."), int(u.progress*100))
		if u.found.portable != nil && u.installPortable == nil {
			desc = fmt.Sprintf(l10n.T("%d%%. Verifying Windows update."), int(u.progress*100))
		}
		row(l10n.T("Downloading ")+u.found.Version, desc, func() {
			ui.Progress(c, u.progress).Width(140)
		})
	case u.stage == updateReady:
		if u.found.portable != nil && !u.portableInstalled {
			row(l10n.T("Verified update downloaded"), l10n.T("Quit Vynero, extract the complete ZIP to a new folder, then open Vynero.exe. Your existing official profile is retained."), func() {
				if motionPrimaryButton(c.Key("open-update-download"), l10n.T("Show downloaded ZIP")).Clicked() && u.revealDownload != nil {
					if err := u.revealDownload(u.downloadPath); err != nil {
						u.err, u.detail = l10n.T("Could not open the download folder."), err.Error()
					}
				}
			})
			ui.Text(c, u.downloadPath).FontSize(11).TextColor(p.muted).Padding(8, 16).Direction(ui.LeftToRight)
			if ReusePreviewProfile {
				ui.Text(c, l10n.T("To retain your isolated Preview profile, launch the new Vynero.exe with --reuse-preview-profile.")).FontSize(12).TextColor(p.muted).Padding(8, 16)
			}
		} else {
			row(u.found.Version+l10n.T(" is installed"), l10n.T("Restart Vynero to use it"), func() {
				if motionPrimaryButton(c.Key("restart-update"), l10n.T("Restart now")).Clicked() {
					u.relaunch()
				}
			})
		}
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
		a.openUpdateSettings()
	}
}

func (a *app) compactUpdateBadge(c *ui.Context) {
	u := &a.upd
	if u.found == nil || u.stage != updateAvailable && u.stage != updateDownloading && u.stage != updateReady {
		return
	}
	text := l10n.T("New version  [2]") + u.found.Version
	b := ui.ButtonBase(c.Key("compact-update-badge")).Size(32, 32).AlignSelf(ui.Center).Center().Label(text).Tooltip(text).Radius(8)
	if b.Hovered() {
		b.Background(a.pal.hover)
	}
	b.Children(func() { ui.Box(c).Size(10, 10).Radius(5).Background(a.pal.accent) })
	if b.Clicked() {
		a.openUpdateSettings()
	}
}

func (a *app) openUpdateSettings() {
	a.settingsQuery = ""
	a.settingsSection = settingsAbout
	a.settingsGroup = ""
	a.settingsColorOpen = false
	a.openSettings()
	a.settingsTabMoved = true
	a.pageScroll = ui.ScrollState{}
}
