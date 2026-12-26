package app

import (
	"bytes"
	"image"
	"image/png"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

type appearanceEditor struct {
	key, uri, original, title, picture, problem string
	wordmark                                    string
	wordmarkPicked                              []byte
	wordmarkThumb                               *ui.Bitmap
	wordmarkInk                                 ui.Color
	wordmarkBounds                              ui.Rect
	photoLayout, titleLayout                    artistPlacement
	layout, layoutTitle                         bool
	open, choosing                              bool
	picked                                      []byte
	thumb                                       *ui.Bitmap
}

func (a *app) canCustomize(uri string) bool {
	return validAppearanceURI(uri) && a.playlistFolderAccount() != ""
}
func (a *app) beginAppearance(uri, name string) {
	k := appearanceKey(a.playlistFolderAccount(), uri)
	if k == "" {
		return
	}
	o := a.appearanceFor(uri)
	a.appearanceEditor = &appearanceEditor{key: k, uri: uri, original: name, title: o.Title, picture: o.Picture, wordmark: o.Wordmark, photoLayout: o.PhotoLayout, titleLayout: o.TitleLayout, open: true}
}
func (a *app) collectionAppearanceMenu(m *ui.Menu, pl *spotify.Playlist) {
	if pl == nil || !a.canCustomize(pl.ID) {
		return
	}
	b := a.nativeMenu(m)
	b.separator()
	if b.item(l10n.T("Customize appearance"), iconEdit) {
		a.beginAppearance(pl.ID, pl.Name)
	}
}
func (a *app) finishAppearance(d *appearanceEditor) {
	if !d.open || d.choosing || d != a.appearanceEditor {
		return
	}
	if d.key != appearanceKey(a.playlistFolderAccount(), d.uri) {
		d.open = false
		return
	}
	t := strings.TrimSpace(d.title)
	if !validAppearanceTitle(t) {
		d.problem = l10n.T("Use 120 characters or fewer without control characters.")
		return
	}
	if t == d.original {
		t = ""
	}
	if err := a.saveAppearanceImages(d.key, collectionAppearance{Title: t, Picture: d.picture, Wordmark: d.wordmark, PhotoLayout: d.photoLayout, TitleLayout: d.titleLayout}, d.picked, d.wordmarkPicked); err != nil {
		d.problem = l10n.T("Could not save appearance")
		return
	}
	d.open = false
}

// Called only by the explicit button, never from a provider-supplied path.
func (a *app) chooseAppearancePicture(d *appearanceEditor) {
	if d.choosing {
		return
	}
	d.choosing = true
	d.problem = ""
	requestAppearancePicture(a, func(b []byte, thumb *ui.Bitmap, err error) {
		if a.appearanceEditor != d || !d.open || d.key != appearanceKey(a.playlistFolderAccount(), d.uri) {
			return
		}
		d.choosing = false
		if err != nil {
			d.problem = l10n.T("Choose a PNG or JPEG under 12 MB and 16 megapixels.")
			return
		}
		if len(b) > 0 {
			d.picked = b
			d.thumb = thumb
			d.picture = ""
			d.photoLayout = artistPlacement{}
		}
	})
}

var requestAppearancePicture = func(a *app, got func([]byte, *ui.Bitmap, error)) {
	parent := a.win
	title := l10n.T("Choose picture")
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: parent, Title: title, Filters: []mygo.FileFilter{{Name: "PNG / JPEG", Extensions: []string{"png", "jpg", "jpeg"}}}})
		var b []byte
		var thumb *ui.Bitmap
		if err == nil && len(paths) == 1 {
			b, err = normalizeChosenPicture(paths[0])
			if err == nil {
				thumb, _, err = decodeArt(b, 640)
			}
		}
		a.post(func() { got(b, thumb, err) })
	}()
}

// The PNG chooser shares the native file-picker boundary, but keeps this
// title image independent of the hero picture and the editable display name.
var requestAppearanceWordmark = func(a *app, got func([]byte, *ui.Bitmap, error)) {
	parent := a.win
	title := l10n.T("Choose title image (PNG)")
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: parent, Title: title, Filters: []mygo.FileFilter{{Name: "PNG", Extensions: []string{"png", "PNG"}, MIMETypes: []string{"image/png"}}}})
		var b []byte
		var thumb *ui.Bitmap
		if err == nil && len(paths) == 1 {
			b, err = normalizeChosenWordmark(paths[0])
			if err == nil {
				var img image.Image
				img, err = png.Decode(bytes.NewReader(b))
				if err == nil {
					thumb = ui.BitmapFromDecoded(img, b)
				}
			}
		}
		a.post(func() { got(b, thumb, err) })
	}()
}

func (a *app) chooseAppearanceWordmark(d *appearanceEditor) {
	if d.choosing {
		return
	}
	d.choosing = true
	d.problem = ""
	requestAppearanceWordmark(a, func(b []byte, thumb *ui.Bitmap, err error) {
		if a.appearanceEditor != d || !d.open || d.key != appearanceKey(a.playlistFolderAccount(), d.uri) {
			return
		}
		d.choosing = false
		if err != nil {
			d.problem = l10n.T("Choose a PNG under 12 MB and 16 megapixels.")
			return
		}
		if len(b) > 0 {
			d.wordmarkPicked, d.wordmarkThumb, d.wordmark = b, thumb, ""
			d.titleLayout = artistPlacement{}
			if img, _, e := image.Decode(bytes.NewReader(b)); e == nil {
				d.wordmarkInk, d.wordmarkBounds, _ = wordmarkDetails(img)
			}
		}
	})
}
func (a *app) collectionAppearanceDialog(c *ui.Context) {
	d := a.appearanceEditor
	if d == nil {
		return
	}
	if !d.open || d.key != appearanceKey(a.playlistFolderAccount(), d.uri) {
		a.appearanceEditor = nil
		return
	}
	p := a.pal
	ui.DialogBase(c.Key("collection-appearance-editor"), &d.open, func(bg, panel ui.Element) {
		bg.Background(ui.RGBA(0, 0, 0, .42))
		w, h := c.Size()
		maxWidth := float32(450)
		if d.layout {
			maxWidth = 640
		}
		panel.Width(min(maxWidth, max(200, w-24))).MaxHeight(max(160, h-24)).Padding(18).Gap(9).Radius(16).Background(p.bg).Border(1, p.hairline)
		a.materialDialogPanel(c, panel)
		if a.y2kActive() {
			a.y2kWindow(c, panel, p.identity.raised)
		}
		ui.Text(c, l10n.T("Customize appearance")).Role(ui.RoleHeading).Level(2).FontSize(18).FontWeight(700)
		ui.Text(c, l10n.T("Only on this device. Spotify’s artwork and titles stay unchanged.")).FontSize(13).TextColor(p.muted)
		button := func(key, label string, primary, disabled bool) bool {
			fill, fg := p.hover.Over(p.bg), p.text
			if primary {
				fill, fg = p.accent, p.onAccent
			}
			b := pillButton(c.Key(key), nil, l10n.T(label), fill, fg).Label(l10n.T(label)).FocusRing(true).Disabled(disabled)
			return b.Clicked() && !disabled
		}
		isArtist := strings.HasPrefix(d.uri, "spotify:artist:")
		hasPic := d.picture != "" || len(d.picked) > 0
		hasTitle := d.wordmark != "" || len(d.wordmarkPicked) > 0
		if isArtist && (hasPic || hasTitle) && !d.layout {
			if button("layout", "Artist layout", false, d.choosing) {
				d.layout = true
				d.layoutTitle = !hasPic
			}
		}
		ui.Scroll(c.Key("appearance-editor-form")).FillWidth().Shrink(1).MinHeight(0).Gap(8).Children(func() {
			if d.layout {
				if button("back-layout", "Back", false, false) {
					d.layout = false
				}
				a.artistCompositionEditor(c.Key("artist-composition-editor"), d, button)
				return
			}
			caption := ui.Text(c, l10n.T("Display title")).FontSize(13).FontWeight(650)
			in := ui.TextInput(c.Key("display-title"), &d.title).LabelledBy(caption).Placeholder(d.original).FillWidth().AutoFocus()
			if in.Submitted() {
				a.finishAppearance(d)
			}
			thumb := d.thumb
			if thumb == nil && d.picture != "" && a.art != nil {
				a.art.appearanceDir = appearanceDir(a.settings.path)
				thumb = bitmap(a.art.getCover(appearancePrefix+d.picture, 128, false))
			}
			if thumb != nil {
				ui.Image(c.Key("picture-preview"), thumb).Height(70).FillWidth().Fit(ui.Contain).PassThrough()
			}
			if button("picture", "Choose picture", false, d.choosing) {
				a.chooseAppearancePicture(d)
			}
			if len(d.picked) > 0 || d.picture != "" {
				if button("original-picture", "Use original picture", false, d.choosing) {
					d.picked = nil
					d.photoLayout = artistPlacement{}
					d.picture = ""
					d.thumb = nil
					d.problem = ""
				}
			}
			ui.Text(c, l10n.T("Title image")).FontSize(13).FontWeight(650)
			logo := d.wordmarkThumb
			if logo == nil && d.wordmark != "" && a.art != nil {
				a.art.appearanceDir = appearanceDir(a.settings.path)
				logo = bitmap(a.art.appearanceWordmark(appearanceWordmarkPrefix + d.wordmark))
			}
			if logo != nil {
				// Picker preview alternates light and dark surfaces side by side so
				// black and white transparent artwork are both discernible.
				ui.Row(c.Key("wordmark-previews")).FillWidth().Gap(4).Children(func() {
					for i, surface := range []ui.Color{ui.RGB(246, 246, 246), ui.RGB(24, 24, 24)} {
						ui.Box(c.Key(i)).Height(50).Grow(1).Basis(0).MinWidth(0).Radius(6).Padding(6).Background(surface).Children(func() {
							ui.Image(c, logo).FillWidth().FillHeight().Fit(ui.Contain).PassThrough()
						})
					}
				})
			}
			if button("wordmark", "Choose title image (PNG)", false, d.choosing) {
				a.chooseAppearanceWordmark(d)
			}
			if len(d.wordmarkPicked) > 0 || d.wordmark != "" {
				if button("original-wordmark", "Use text title", false, d.choosing) {
					d.wordmark = ""
					d.titleLayout = artistPlacement{}
					d.wordmarkPicked = nil
					d.wordmarkThumb = nil
					d.problem = ""
				}
			}
			ui.Text(c, l10n.T("Your display title is still used for navigation and accessibility.")).FontSize(12).TextColor(p.muted)
			if d.title != "" || d.picture != "" || len(d.picked) > 0 || d.wordmark != "" || len(d.wordmarkPicked) > 0 {
				if button("reset", "Reset to original", false, d.choosing) {
					d.title = ""
					d.photoLayout, d.titleLayout = artistPlacement{}, artistPlacement{}
					d.wordmark = ""
					d.titleLayout = artistPlacement{}
					d.wordmarkPicked = nil
					d.wordmarkThumb = nil
					d.picture = ""
					d.picked = nil
					d.thumb = nil
					d.problem = ""
				}
			}
			if d.problem != "" {
				ui.Text(c, d.problem).Role(ui.RoleAlert).TextColor(p.text).FontSize(13)
			}
		})
		ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
			if button("cancel", "Cancel", false, false) {
				d.open = false
			}
			if button("save", "Save [2]", true, d.choosing) {
				a.finishAppearance(d)
			}
		})
	})
}
