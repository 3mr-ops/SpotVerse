package app

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const coverWallFacet = "cover-wall"
const coverWallLimit = 10

// Cover Wall is a bounded projection of existing Home albums and playlists.
// It keeps the same deduplication order and uses the ordinary Home image path.
func (a *app) coverWallItems() []spotify.HomeItem {
	out := make([]spotify.HomeItem, 0, coverWallLimit)
	seen := make(map[string]bool, coverWallLimit)
	add := func(it spotify.HomeItem) {
		id := it.ID()
		if it.List == nil || seen[id] || len(out) >= coverWallLimit ||
			(!strings.HasPrefix(id, "spotify:album:") && !strings.HasPrefix(id, "spotify:playlist:") && !it.List.Liked()) ||
			(it.List.Cover() == "" && !it.List.Liked()) {
			return
		}
		seen[id] = true
		out = append(out, it)
	}
	if !a.settings.HideHomeShortcuts {
		for _, it := range a.gridItems() {
			add(it)
		}
	}
	for i := range a.homeSections {
		s := &a.homeSections[i]
		if slices.Contains(a.settings.HiddenHomeShelves, sectionKey(s)) {
			continue
		}
		for _, it := range s.Items {
			add(it)
			if len(out) == coverWallLimit {
				return out
			}
		}
	}
	return out
}

func (a *app) coverWall(c *ui.Context) {
	items := a.coverWallItems()
	a.heading(c, l10n.T("Cover Wall"), l10n.T("Albums and playlists from Home"))
	if len(items) == 0 {
		ui.Text(c, l10n.T("No covers on Home yet")).FontSize(14).TextColor(a.pal.muted)
		return
	}
	w, _ := c.Size()
	inner := w - a.sidebarSize() - 2*pagePad
	if inner >= 530 && len(items) >= 3 {
		height := min(360, inner*.43)
		stacks := 1
		if inner >= 660 && len(items) >= 5 {
			stacks = 2
		}
		ui.Row(c).Gap(8).Height(height).Margin(0, 0, 8, 0).Children(func() {
			ui.Box(c).Grow(1).MinWidth(0).FillHeight().Children(func() {
				a.coverWallTile(c, &items[0], true)
			})
			for stack := range stacks {
				ui.Column(c.Key(stack)).Width(height * .64).FillHeight().Gap(8).Children(func() {
					for i := 1 + stack*2; i < 3+stack*2; i++ {
						ui.Box(c).Grow(1).MinHeight(0).Children(func() {
							a.coverWallTile(c, &items[i], false)
						})
					}
				})
			}
		})
		items = items[1+stacks*2:]
	}
	if len(items) > 0 {
		ui.Grid(c).Columns(min(5, a.columns(c, 140))).Gap(8).Children(func() {
			for i := range items {
				ui.Box(c).AspectRatio(1).MinWidth(0).Children(func() {
					a.coverWallTile(c, &items[i], false)
				})
			}
		})
	}
}

func (a *app) coverWallTile(c *ui.Context, it *spotify.HomeItem, hero bool) {
	const radius = 11
	name := itemName(it)
	b := ui.ButtonBase(c.Key(it.ID())).Fill().Column().Justify(ui.End).AlignItems(ui.Stretch).
		Radius(radius).Clip().FocusRing(false).Label(name)
	focused := b.FocusVisible() || b.Hovered()
	edge := white.Alpha(.12)
	if focused {
		edge = white.Alpha(.88)
	}
	b.Background(a.pal.text.Alpha(.07)).Children(func() {
		if it.List.Liked() {
			likedArt(c, radius, 38)
		} else {
			art := a.art.getCover(it.List.Cover(), 240, false)
			ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Radius(radius).PassThrough().
				Children(func() {
					img := bitmap(art)
					if hero && img != nil {
						ui.Box(c).Absolute().Top(0).Left(0).Bottom(0).Right(0).
							Gradient(art.tint.Mix(ui.Hex("#141422"), .74), art.tint.Mix(ui.Hex("#0a0a13"), .88), 132)
						ui.Image(c, img).Absolute().Top(0).Left(0).Right(0).Bottom(0).Fit(ui.Contain).PassThrough()
					} else {
						artImage(c, img, radius, 1)
					}
				})
		}
		size := float32(13)
		if hero {
			size = 24
		}
		shade := ui.RGBA(6, 6, 9, .92)
		if focused {
			shade = ui.RGBA(6, 6, 9, .99)
		}
		ui.Column(c).Absolute().Bottom(0).Left(0).Right(0).Padding(15, 11, 9, 11).PassThrough().
			LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: ui.Transparent, At: 0}, {Color: shade, At: .42}, {Color: shade, At: 1},
			}}).Children(func() {
			ui.Text(c, name).FillWidth().FontSize(size).FontWeight(700).SingleLine().MinWidth(0).TextColor(white)
		})
		ui.Box(c).Absolute().Top(0).Bottom(0).Left(0).Right(0).Radius(radius).Border(1.5, edge).PassThrough()
	})
	if b.Clicked() {
		a.openItem(it)
	}
}
