package app

import (
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const (
	friendLibraryScanLimit = 1024
	friendCreatorLimit     = 12
	friendKnownListLimit   = 8
)

type friendIdentity struct {
	id, name, spotifyName, avatar string
}

type friendCreator struct {
	id, name string
}

func (a *app) knownFriendProfile(id string) *spotify.UserPage {
	if a.friendPicksAccount() == "" || !validFriendID(id) {
		return nil
	}
	pg := a.users[id]
	if pg != nil && pg.ID == id {
		return pg
	}
	return nil
}

func (a *app) friendIdentity(saved friendShortcut, libraryName string) friendIdentity {
	id := friendIdentity{id: saved.ID, spotifyName: normalizedFriendAlias(libraryName)}
	if pg := a.knownFriendProfile(saved.ID); pg != nil {
		if name := normalizedFriendAlias(pg.Name); name != "" {
			id.spotifyName = name
		}
		id.avatar = pg.Image
	}
	id.name = normalizedFriendAlias(saved.Alias)
	if id.name == "" {
		id.name = id.spotifyName
	}
	if id.name == "" {
		id.name = id.id
	}
	return id
}

// No profile resolution or media request is initiated here. Old account
// email/gravatar fallback is intentionally not used for a friend's image.
func (a *app) cachedFriendAvatar(source string) *ui.Bitmap {
	if a.art == nil || source == "" || len(source) > 1024 {
		return nil
	}
	u, err := url.Parse(source)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || u.Opaque != "" {
		return nil
	}
	host := strings.ToLower(u.Hostname())
	if !strings.HasSuffix(host, ".scdn.co") && !strings.HasSuffix(host, ".spotifycdn.com") {
		return nil
	}
	for _, key := range [...]string{source, spotify.Sized(source, 540)} {
		if bmp := bitmap(a.art.art[key]); bmp != nil {
			return bmp
		}
	}
	return bitmap(a.cachedFolderArtwork(source))
}

func (a *app) friendIdentityAvatar(c *ui.Context, id friendIdentity, side float32) {
	p := a.pal
	bmp := a.cachedFriendAvatar(id.avatar)
	box := ui.Box(c).Size(side, side).Shrink(0).Radius(side / 2).Clip().Center().Background(p.press)
	if bmp != nil {
		box.Role(ui.RoleImage).Label(l10n.T("Profile picture") + ": " + id.name)
	} else {
		box.AccessHidden(true)
	}
	if c.Preferences().HighContrast {
		box.Border(1, p.text)
	}
	box.Children(func() {
		if bmp != nil {
			ui.Image(c, bmp).Absolute().Top(0).Left(0).Right(0).Bottom(0).
				Fit(ui.Cover).PassThrough().AccessHidden(true)
			return
		}
		if r, _ := utf8.DecodeRuneInString(id.name); r != utf8.RuneError {
			ui.Text(c, string(unicode.ToUpper(r))).FontSize(side * .43).FontWeight(700).TextColor(p.text)
		}
	})
}

func (a *app) friendIdentityLabel(c *ui.Context, id friendIdentity, large bool) {
	p := a.pal
	ui.Row(c).Grow(1).MinWidth(0).Gap(10).AlignItems(ui.Center).Children(func() {
		side, font := float32(38), float32(15)
		if large {
			side, font = 60, 25
		}
		a.friendIdentityAvatar(c.Key("avatar"), id, side)
		ui.Column(c.Key("name")).Grow(1).MinWidth(0).Gap(3).Children(func() {
			name := metadataText(c.Key("display-name"), id.name).FontSize(font).TextColor(p.text).
				FontWeight(700).MaxLines(2).MinWidth(0)
			if large {
				name.Role(ui.RoleHeading).Level(1)
			}
			if id.spotifyName != "" && id.spotifyName != id.name && id.spotifyName != id.id {
				metadataText(c.Key("spotify-name"), id.spotifyName).FontSize(12).TextColor(p.muted).SingleLine().MinWidth(0)
			}
			metadataText(c.Key("handle"), "@"+id.id).FontSize(12).TextColor(p.muted).SingleLine().MinWidth(0)
		})
	})
}

// Following a person's playlist does not mean following their Spotify
// profile. These source records are suggestions only, never automatic adds.
func (a *app) libraryFriendCreators() ([]friendCreator, map[string]string) {
	account := a.friendPicksAccount()
	if account == "" || len(a.saved) == 0 {
		return nil, nil
	}
	suggestions := make([]friendCreator, 0, friendCreatorLimit)
	names := make(map[string]string)
	for i := 0; i < min(friendLibraryScanLimit, len(a.saved)); i++ {
		pl := &a.saved[i]
		id := pl.Owner
		if id == account || id == "spotify" || !validFriendID(id) || !validFolderPlaylist(pl.ID) {
			continue
		}
		known, seen := names[id]
		name := normalizedFriendAlias(pl.Creator.Nickname)
		if !seen || known == "" && name != "" {
			names[id] = name
		}
		if !seen && len(suggestions) < friendCreatorLimit {
			suggestions = append(suggestions, friendCreator{id: id})
		}
	}
	for i := range suggestions {
		suggestions[i].name = names[suggestions[i].id]
	}
	return suggestions, names
}

func (a *app) knownFriendPlaylists(friend string) []*spotify.Playlist {
	if a.friendPicksAccount() == "" || !validFriendID(friend) {
		return nil
	}
	var out []*spotify.Playlist
	add := func(pl *spotify.Playlist) {
		if pl.Owner != friend || !validFolderPlaylist(pl.ID) {
			return
		}
		for _, cached := range out {
			if cached.ID == pl.ID {
				return
			}
		}
		out = append(out, pl)
	}
	for i := 0; i < min(friendLibraryScanLimit, len(a.saved)) && len(out) < friendKnownListLimit; i++ {
		add(&a.saved[i])
	}
	if pg := a.knownFriendProfile(friend); pg != nil {
		for i := 0; i < min(friendLibraryScanLimit, len(pg.Playlists)) && len(out) < friendKnownListLimit; i++ {
			add(&pg.Playlists[i])
		}
	}
	return out
}

func (a *app) knownFriendPlaylistByURI(friend, uri string) *spotify.Playlist {
	for _, pl := range a.knownFriendPlaylists(friend) {
		if pl.ID == uri {
			return pl
		}
	}
	return nil
}

func (a *app) friendProfileButton(c *ui.Context, id friendIdentity) {
	if !validFriendID(id.id) {
		return
	}
	label := l10n.T("View profile")
	if motionButton(c, label).Label(label + ": " + id.name).FocusRing(true).Clicked() {
		a.goTo(route{page: pageUser, user: id.id})
	}
}

func (a *app) friendCreatorSuggestions(c *ui.Context, candidates []friendCreator) {
	p := a.pal
	shown := false
	for _, person := range candidates {
		if !a.isSavedFriend(person.id) {
			shown = true
			break
		}
	}
	if !shown {
		return
	}
	ui.Column(c).FillWidth().MaxWidth(780).Margin(12, 0, 0, 0).Gap(8).Children(func() {
		ui.Text(c.Key("title"), l10n.T("Creators from saved playlists")).Role(ui.RoleHeading).Level(2).
			FontSize(18).FontWeight(700).TextColor(p.text)
		ui.Text(c.Key("scope"), l10n.T("These people made playlists you saved. This is not your Spotify following list.")).
			FillWidth().MinWidth(0).TextColor(p.muted).FontSize(13)
		for _, person := range candidates {
			if a.isSavedFriend(person.id) {
				continue
			}
			id := a.friendIdentity(friendShortcut{ID: person.id}, person.name)
			ui.Row(c.Key(person.id)).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).
				Padding(8, 10).Radius(10).Background(p.sidebar).Border(1, p.hairline).Children(func() {
				a.friendIdentityLabel(c.Key("identity"), id, false)
				a.friendProfileButton(c.Key("in-app-profile"), id)
				view := l10n.T("Open in Spotify")
				if motionButton(c.Key("view"), view).Label(view + ": " + id.name).FocusRing(true).Clicked() {
					a.openFriend(id.id)
				}
				save := l10n.T("Add to Friends")
				if motionPrimaryButton(c.Key("add"), save).Label(save + ": " + id.name).FocusRing(true).Clicked() {
					a.addFriendShortcut(id.id, "")
				}
			})
		}
	})
}
