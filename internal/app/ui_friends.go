package app

import (
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

const maxFriendShortcuts = 128

type friendShortcut struct {
	ID    string `json:"id"`
	Alias string `json:"alias,omitempty"`
}

type friendsPanel struct {
	link, alias, editID, editAlias string
	returnFriend                   string
	returnFocusAt                  time.Time
	notice                         string
	query                          string
	shared                         friendPicksPanel
	listen                         friendListenView
}

var openFriendExternal = mygo.Shell.OpenExternal

// Parse first-party Spotify share URLs without following redirects. Share
// parameters and fragments are never used or kept.
func spotifyShareParts(raw string) []string {
	raw = strings.TrimSpace(raw)
	if len(raw) == 0 || len(raw) > 1024 {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || !strings.EqualFold(u.Host, "open.spotify.com") || u.User != nil || u.Opaque != "" {
		return nil
	}
	parts := strings.Split(strings.TrimSuffix(strings.TrimPrefix(u.Path, "/"), "/"), "/")
	if len(parts) == 3 && strings.HasPrefix(parts[0], "intl-") {
		tag := strings.TrimPrefix(parts[0], "intl-")
		if len(tag) < 2 || len(tag) > 12 || strings.ContainsFunc(tag, func(r rune) bool { return r != '-' && (r < 'A' || r > 'Z') && (r < 'a' || r > 'z') }) {
			return nil
		}
		parts = parts[1:]
	}
	if len(parts) != 2 {
		return nil
	}
	return parts
}

func friendProfileID(raw string) string {
	parts := spotifyShareParts(raw)
	if len(parts) != 2 || parts[0] != "user" || !validFriendID(parts[1]) {
		return ""
	}
	return parts[1]
}

func validFriendID(id string) bool {
	return id != "" && id != "." && id != ".." && len(id) <= 128 && utf8.ValidString(id) && !strings.ContainsFunc(id, func(r rune) bool {
		return r != '.' && r != '_' && r != '-' && !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}
func normalizedFriendAlias(raw string) string {
	r := []rune(strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf) {
			return -1
		}
		return r
	}, raw)), " "))
	return string(r[:min(len(r), 64)])
}

func (a *app) applyFriends(next []friendShortcut) bool {
	s := a.settings
	s.Friends = next
	if s.save() != nil {
		a.friends.notice = "Could not save your profile shortcuts."
		a.redraw()
		return false
	}
	a.settings.Friends = next
	a.friends.notice = ""
	a.redraw()
	return true
}
func (a *app) addFriend() {
	f := &a.friends
	id := friendProfileID(f.link)
	if id == "" {
		f.notice = "Paste an official Spotify profile link."
		a.redraw()
		return
	}
	if a.addFriendShortcut(id, f.alias) {
		f.link, f.alias = "", ""
	}
}

func (a *app) addFriendShortcut(id, alias string) bool {
	f := &a.friends
	if !validFriendID(id) {
		return false
	}
	if a.isSavedFriend(id) {
		f.notice = "That profile is already saved."
		a.redraw()
		return false
	}
	if len(a.settings.Friends) >= maxFriendShortcuts {
		f.notice = "Your profile shortcut list is full."
		a.redraw()
		return false
	}
	next := append(slices.Clone(a.settings.Friends), friendShortcut{ID: id, Alias: normalizedFriendAlias(alias)})
	return a.applyFriends(next)
}

func (a *app) openLocalFriend(id string, addPlaylist bool) {
	a.pageScroll = ui.ScrollState{}
	a.loadFriendPicks(id)
	if addPlaylist && a.friendPicksActive(id) {
		a.friends.shared.playlistEditing = true
	}
}

func (a *app) updateFriend(id, alias string, remove bool) {
	next := slices.Clone(a.settings.Friends)
	idx := slices.IndexFunc(next, func(f friendShortcut) bool { return f.ID == id })
	if idx == -1 {
		return
	}
	if remove {
		next = slices.Delete(next, idx, idx+1)
	} else {
		next[idx].Alias = normalizedFriendAlias(alias)
	}
	if a.applyFriends(next) {
		a.friends.editID, a.friends.editAlias = "", ""
		if remove {
			a.removeFriendListenSetting(id)
			if a.friends.shared.friend == id {
				a.friends.shared = friendPicksPanel{}
			}
		}
	}
}

func friendProfileURL(id string) string {
	if !validFriendID(id) {
		return ""
	}
	return (&url.URL{Scheme: "https", Host: "open.spotify.com", Path: "/user/" + id}).String()
}

func (a *app) openFriend(id string) {
	link := friendProfileURL(id)
	if link == "" {
		return
	}
	if err := openFriendExternal(link); err != nil {
		a.friends.notice = "Could not open Spotify."
	} else {
		a.friends.notice = ""
	}
	a.redraw()
}

func (a *app) copyFriend(id string) {
	link := friendProfileURL(id)
	if link == "" {
		return
	}
	if err := copyText(link); err != nil {
		a.friends.notice = "Could not copy profile link."
	} else {
		a.friends.notice = "Profile link copied."
	}
	a.redraw()
}

func matchesFriend(saved friendShortcut, query string) bool {
	query = strings.ToLower(strings.Join(strings.Fields(query), " "))
	usernameQuery := strings.TrimPrefix(query, "@")
	return query == "" ||
		strings.Contains(strings.ToLower(normalizedFriendAlias(saved.Alias)), query) ||
		(usernameQuery != "" && strings.Contains(strings.ToLower(saved.ID), usernameQuery))
}

func (a *app) friendsPage(c *ui.Context) {
	p, f := a.pal, &a.friends
	if f.shared.account != a.friendPicksAccount() {
		f.shared = friendPicksPanel{}
	}
	if f.shared.friend != "" {
		if i := slices.IndexFunc(a.settings.Friends, func(saved friendShortcut) bool { return saved.ID == f.shared.friend }); i >= 0 {
			a.friendDetail(c, a.settings.Friends[i])
			return
		}
		f.shared = friendPicksPanel{}
	}
	a.scrollPage(c, "friends", func() {
		creators, names := a.libraryFriendCreators()
		a.heading(c, l10n.T("Friends"), "")
		ui.Row(c.Key("scope")).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).Margin(0, 0, 12, 0).Children(func() {
			ui.Text(c, l10n.T("SpotVerse shows saved profiles and creators from your library. Open Spotify to see your following list.")).
				Grow(1).MinWidth(0).TextColor(p.muted).FontSize(14)
			if id := a.friendPicksAccount(); validFriendID(id) &&
				motionButton(c.Key("open-own-profile"), l10n.T("Open my Spotify profile")).FocusRing(true).Clicked() {
				a.openFriend(id)
			}
		})
		ui.Column(c.Key("friend-add")).FillWidth().MaxWidth(780).Padding(14).Gap(9).Radius(12).Background(p.hover).Border(1, p.hairline).Children(func() {
			linkLabel := l10n.T("Spotify profile link")
			link := ui.TextInput(c.Key("friend-link"), &f.link).Direction(ui.LeftToRight).Label(linkLabel).Placeholder("https://open.spotify.com/user/…").FillWidth()
			ui.Row(c.Key("friend-add-actions")).FillWidth().Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
				aliasLabel := l10n.T("Alias (optional)")
				alias := ui.TextInput(c.Key("friend-alias"), &f.alias).Placeholder(aliasLabel).Label(aliasLabel).MinWidth(165).Grow(1)
				if motionPrimaryButton(c.Key("friend-add-button"), l10n.T("Save profile")).Clicked() || link.Submitted() || alias.Submitted() {
					a.addFriend()
				}
			})
		})
		if f.notice != "" {
			ui.Text(c.Key("friend-notice"), l10n.T(f.notice)).TextColor(p.text).FontSize(13).Margin(10, 0, 0, 0)
		}
		if len(a.settings.Friends) == 0 {
			ui.Text(c, l10n.T("No saved profiles yet.")).TextColor(p.muted).FontSize(13).Margin(18, 0, 0, 0)
			a.friendCreatorSuggestions(c.Key("creator-suggestions"), creators)
			return
		}
		a.section(c, l10n.T("Saved profiles"))
		filter := l10n.T("Find by alias or username")
		ui.TextInput(c.Key("friend-filter"), &f.query).Label(filter).Placeholder(filter).FillWidth().MaxWidth(780).Margin(0, 0, 8, 0)
		shown := false
		for _, saved := range a.settings.Friends {
			if !validFriendID(saved.ID) {
				continue
			}
			id := a.friendIdentity(saved, names[saved.ID])
			if !matchesFriend(saved, f.query) &&
				!strings.Contains(strings.ToLower(id.spotifyName), strings.ToLower(strings.TrimSpace(f.query))) {
				continue
			}
			shown = true
			a.friendRow(c.Key(saved.ID), saved, id)
		}
		if !shown {
			ui.Text(c, l10n.T("No matching profiles.")).TextColor(p.muted).FontSize(13)
		}
		a.friendCreatorSuggestions(c.Key("creator-suggestions"), creators)
	})
}

func (a *app) friendDetail(c *ui.Context, saved friendShortcut) {
	_, names := a.libraryFriendCreators()
	id := a.friendIdentity(saved, names[saved.ID])
	name := id.name
	a.scrollPage(c, "friends-detail:"+saved.ID, func() {
		ui.Row(c.Key("friend-detail-navigation")).FillWidth().AlignItems(ui.Center).Wrap().Gap(8).Children(func() {
			if back := motionButton(c.Key("back"), l10n.T("Back to Friends")).FocusRing(true); back.Clicked() {
				a.friends.returnFriend = saved.ID
				a.friends.returnFocusAt = c.Now()
				a.resetFriendListenView()
				a.friends.shared = friendPicksPanel{}
				a.pageScroll = ui.ScrollState{}
				a.redraw()
			}
			a.friendProfileButton(c.Key("in-app-profile"), id)
			if motionButton(c.Key("spotify-profile"), l10n.T("Open in Spotify")).Label(l10n.T("Open in Spotify") + ": " + name).FocusRing(true).Clicked() {
				a.openFriend(saved.ID)
			}
		})
		if a.friends.shared.friend != saved.ID {
			return
		}
		ui.Column(c.Key("friend-heading")).FillWidth().MaxWidth(780).Padding(12, 0, 8, 0).Children(func() {
			a.friendIdentityLabel(c.Key("identity"), id, true)
		})
		if a.friends.notice != "" {
			ui.Text(c.Key("detail-notice"), l10n.T(a.friends.notice)).TextColor(a.pal.muted).FontSize(13)
		}
		a.friendPicksView(c.Key("friend-detail-links"), saved.ID)
		a.friendListenSummary(c.Key("friend-listen-summary"), saved.ID)
	})
}

func (a *app) friendRow(c *ui.Context, saved friendShortcut, identity friendIdentity) {
	p, f := a.pal, &a.friends
	id, name := saved.ID, identity.name
	ui.Column(c).FillWidth().MaxWidth(780).Margin(0, 0, 8, 0).Padding(11, 14).Gap(7).Radius(10).Background(p.hover).Border(1, p.hairline).Children(func() {
		ui.Row(c.Key("profile-actions")).FillWidth().AlignItems(ui.Center).Gap(11).Wrap().Children(func() {
			ui.Column(c.Key("profile-name")).Grow(1).MinWidth(168).Children(func() {
				a.friendIdentityLabel(c.Key("identity"), identity, false)
			})
			a.friendProfileButton(c.Key("in-app-profile"), identity)
			label := l10n.T("View friend")
			detail := motionButton(c.Key("friend-detail"), label).Label(label + ": " + name).FocusRing(true)
			if f.returnFriend == id {
				// Return focus after the list commits, not within the detail view's closing frame.
				if !c.Now().After(f.returnFocusAt) {
					c.AnimationFrame()
				} else {
					detail.Focus(ui.FocusOptions{})
					f.returnFriend, f.returnFocusAt = "", time.Time{}
				}
			}
			if detail.Clicked() {
				a.openLocalFriend(id, false)
			}
			if a.friendPicksAccount() != "" {
				add := l10n.T("Add friend playlist")
				if motionPrimaryButton(c.Key("add-playlist"), add).Label(add + ": " + name).FocusRing(true).Clicked() {
					a.openLocalFriend(id, true)
				}
			}
			if motionButton(c.Key("friend-open"), l10n.T("Open in Spotify")).Label(l10n.T("Open in Spotify") + ": " + name).Clicked() {
				a.openFriend(id)
			}
			if iconButton(c.Key("friend-copy"), iconCopy, 16, p.muted, l10n.T("Copy link")+": "+name).Clicked() {
				a.copyFriend(id)
			}
			if motionButton(c.Key("friend-edit"), l10n.T("Edit alias")).Label(l10n.T("Edit alias") + ": " + name).Clicked() {
				f.editID, f.editAlias = id, saved.Alias
			}
			if iconButton(c.Key("friend-remove"), iconTrash, 16, p.muted, l10n.T("Remove profile")+": "+name).Clicked() {
				a.updateFriend(id, "", true)
			}
		})

		if f.editID == id {
			ui.Row(c.Key("friend-edit-actions")).FillWidth().AlignItems(ui.Center).Gap(8).Wrap().Children(func() {
				label := l10n.T("Profile alias")
				input := ui.TextInput(c.Key("edit-alias"), &f.editAlias).Label(label).Placeholder(label).MinWidth(165).Grow(1)
				if motionPrimaryButton(c.Key("save-alias"), l10n.T("Save alias")).Clicked() || input.Submitted() {
					a.updateFriend(id, f.editAlias, false)
				}
				if motionButton(c.Key("cancel-alias"), l10n.T("Cancel")).Clicked() {
					f.editID, f.editAlias = "", ""
				}
			})
		}
	})
}
