package app

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

type friendListenRead struct{ cancel context.CancelFunc }

type friendListenView struct {
	account, friend, path  string
	generation             int
	username, input, error string
	editing                bool
	checked                time.Time
	recent                 []time.Time
	pending                *friendListenRead
	focus                  ui.Handle
}

var fetchFriendPublicListens = func(a *app, ctx context.Context, username string, done func([]time.Time, error)) {
	go func() {
		recent, err := publicFriendListenClient.recent(ctx, username)
		a.post(func() { done(recent, err) })
	}()
}

func (v *friendListenView) stop() {
	if v.pending != nil {
		v.pending.cancel()
		v.pending = nil
	}
	v.checked, v.recent, v.error = time.Time{}, nil, ""
}

func (a *app) resetFriendListenView() {
	a.friends.listen.stop()
	a.friends.listen = friendListenView{}
}

func (a *app) friendListenCurrent(friend string) bool {
	v := &a.friends.listen
	return !a.nowPlaying && a.route.page == pageFriends && v.account != "" &&
		v.account == a.friendPicksAccount() && v.generation == a.accountGen &&
		friend != "" && v.friend == friend && a.friends.shared.friend == friend && a.isSavedFriend(friend)
}

func (a *app) friendListenOwnsSpace(c *ui.Context) bool {
	v := &a.friends.listen
	return a.friendListenCurrent(v.friend) && c.FocusWithin(v.focus)
}

func (a *app) prepareFriendListenView(friend string) bool {
	account := a.friendPicksAccount()
	if a.nowPlaying || a.route.page != pageFriends || account == "" || !a.isSavedFriend(friend) || friend != a.friends.shared.friend {
		return false
	}
	if a.friendListenCurrent(friend) {
		return true
	}
	a.resetFriendListenView()
	v := &a.friends.listen
	v.account, v.friend, v.generation = account, friend, a.accountGen
	path, err := friendListenLinksPath(account)
	if err == nil {
		var stored friendListenLinks
		stored, err = readFriendListenLinks(path)
		if err == nil {
			v.path, v.username = path, stored.Profiles[friend]
		}
	}
	if err != nil {
		v.error = "Could not read the local ListenBrainz link."
	}
	return true
}

func (a *app) saveFriendListenUsername(friend, username string) {
	v := &a.friends.listen
	if !a.friendListenCurrent(friend) || v.path == "" {
		return
	}
	v.stop()
	if err := changeFriendListenLink(v.path, friend, username); err != nil {
		v.error = "Could not save the local ListenBrainz link."
		a.redraw()
		return
	}
	v.username, v.input, v.editing = username, "", false
	a.redraw()
}

func (a *app) removeFriendListenSetting(friend string) {
	v := &a.friends.listen
	if v.friend == friend {
		a.resetFriendListenView()
	}
	account := a.friendPicksAccount()
	if account == "" {
		return
	}
	path, err := friendListenLinksPath(account)
	if err == nil {
		err = changeFriendListenLink(path, friend, "")
	}
	if err != nil {
		a.friends.notice = "Could not save the local ListenBrainz link."
		a.redraw()
	}
}

func (a *app) refreshFriendListenTimes(friend string) {
	v := &a.friends.listen
	if !a.friendListenCurrent(friend) || v.path == "" || v.editing || v.pending != nil ||
		!validListenBrainzUsername(v.username) {
		return
	}
	v.stop()
	ctx, cancel := context.WithCancel(context.Background())
	job := &friendListenRead{cancel: cancel}
	v.pending = job
	username := v.username
	fetchFriendPublicListens(a, ctx, username, func(recent []time.Time, err error) {
		v := &a.friends.listen
		if v.pending != job || v.username != username || !a.friendListenCurrent(friend) {
			return
		}
		v.pending = nil
		cancel()
		switch {
		case err == nil:
			v.recent, v.checked = recent, time.Now()
		case errors.Is(err, errFriendListenUnknown):
			v.error = "ListenBrainz did not find that username."
		case errors.Is(err, errFriendListenWait):
			v.error = "ListenBrainz is limiting requests. Try again later."
		default:
			v.error = "Could not load public listen times."
		}
		a.redraw()
	})
	a.redraw()
}

func formatFriendListenTime(stamp time.Time) string {
	return i18n.FormatDate(l10n.Language(), stamp.Local(), i18n.DateOptions{Date: i18n.MediumStyle, Time: i18n.MediumStyle})
}

func (a *app) friendListenSummary(c *ui.Context, friend string) {
	if !a.prepareFriendListenView(friend) {
		return
	}
	v, p := &a.friends.listen, a.pal
	ui.Column(c).FillWidth().MaxWidth(780).MinWidth(0).Padding(12).Gap(8).Radius(10).
		Background(p.bg.Mix(p.sidebar, .58)).Border(1, p.hairline).Bind(&v.focus).
		Children(func() {
			ui.Row(c.Key("section")).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).
				Justify(ui.SpaceBetween).Children(func() {
				ui.Text(c, l10n.T("Public listening on ListenBrainz")).Role(ui.RoleHeading).Level(2).
					FontSize(16).FontWeight(700).TextColor(p.text)
				if v.path != "" && v.username == "" && !v.editing &&
					motionButton(c.Key("add"), l10n.T("Add ListenBrainz profile")).FocusRing(true).Clicked() {
					v.editing = true
				}
			})
			if v.editing || v.username != "" {
				ui.Text(c.Key("public-notice"), l10n.T("Only use a username your friend shared. ListenBrainz histories are public and can arrive late. Refresh sends only this public username. SpotVerse shows listen times and never shares what you play.")).
					FillWidth().MinWidth(0).TextColor(p.muted).FontSize(13)
			}
			if v.editing {
				title := l10n.T("ListenBrainz username")
				field := ui.TextInput(c.Key("username"), &v.input).Direction(ui.LeftToRight).
					Label(title).Placeholder(title).FillWidth().MaxLength(128).AutoFocus()
				ui.Row(c.Key("edit-actions")).FillWidth().Wrap().Gap(7).AlignItems(ui.Center).Children(func() {
					if motionPrimaryButton(c.Key("save"), l10n.T("Save")).FocusRing(true).Clicked() || field.Submitted() {
						if username := strings.TrimSpace(v.input); validListenBrainzUsername(username) {
							a.saveFriendListenUsername(friend, username)
						} else {
							v.error = "Enter a public ListenBrainz username, not a link or email."
						}
					}
					if motionButton(c.Key("cancel"), l10n.T("Cancel")).FocusRing(true).Clicked() {
						v.input, v.error, v.editing = "", "", false
					}
				})
			} else if v.username != "" {
				ui.Row(c.Key("profile-actions")).FillWidth().Wrap().Gap(7).AlignItems(ui.Center).Children(func() {
					refresh := motionPrimaryButton(c.Key("refresh"), l10n.T("Refresh public listen times")).FocusRing(true).
						Disabled(v.pending != nil)
					if refresh.Clicked() || refresh.Shortcut(0, ui.KeySpace) {
						a.refreshFriendListenTimes(friend)
					}
					if motionButton(c.Key("open"), l10n.T("Open public ListenBrainz profile")).FocusRing(true).Clicked() {
						if target := friendListenProfileURL(v.username); target != "" && a.friendListenCurrent(friend) {
							if openFriendExternal(target) != nil {
								v.error = "Could not open the ListenBrainz profile."
							}
						}
					}
					if motionButton(c.Key("edit"), l10n.T("Edit ListenBrainz profile")).FocusRing(true).Clicked() {
						v.stop()
						v.input, v.editing = v.username, true
					}
					if motionButton(c.Key("remove"), l10n.T("Remove ListenBrainz profile")).FocusRing(true).Clicked() {
						a.saveFriendListenUsername(friend, "")
					}
				})
			}
			switch {
			case v.error != "":
				ui.Text(c.Key("error"), l10n.T(v.error)).Role(ui.RoleStatus).FillWidth().TextColor(p.text).FontSize(13)
			case v.pending != nil:
				ui.Text(c.Key("loading"), l10n.T("Loading… [2]")).Role(ui.RoleStatus).TextColor(p.muted).FontSize(13)
			case !v.checked.IsZero():
				ui.Text(c.Key("checked"), l10n.T("Last checked")+": "+formatFriendListenTime(v.checked)).
					Role(ui.RoleStatus).FillWidth().TextColor(p.muted).FontSize(12)
				if len(v.recent) == 0 {
					ui.Text(c.Key("no-listens"), l10n.T("No recent public listen times were returned.")).TextColor(p.muted).FontSize(13)
					return
				}
				ui.Text(c.Key("latest"), l10n.T("Latest public listen times")).Role(ui.RoleHeading).Level(3).
					TextColor(p.text).FontSize(13).FontWeight(700)
				for i, stamp := range v.recent {
					ui.Text(c.Key(i), formatFriendListenTime(stamp)).TextColor(p.text).FontSize(13).
						Tooltip(stamp.UTC().Format(time.RFC3339))
				}
			}
		})
}
