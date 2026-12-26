package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

const (
	materialLightAppID = "material-light"
	materialDarkAppID  = "material-dark"
)

func materialAppVariant(id string) bool {
	return id == materialLightAppID || id == materialDarkAppID
}

// The App chooser groups two existing renderer IDs, without migrating any
// settings or merging their independently saved palette edits.
func appThemeChoiceID(id string) string {
	if materialAppVariant(id) {
		return materialLightAppID
	}
	return id
}

func (s *settings) preferredMaterialVariant() string {
	if materialAppVariant(s.AppTheme) {
		return s.AppTheme
	}
	if materialAppVariant(s.MaterialVariant) {
		return s.MaterialVariant
	}
	if s.Appearance == "dark" {
		return materialDarkAppID
	}
	return materialLightAppID
}

func (a *app) applyAppAppearanceTheme(next string) {
	s := &a.settings
	if s.AppTheme == next {
		return
	}
	if materialAppVariant(next) {
		s.MaterialVariant = next
	} else if materialAppVariant(s.AppTheme) {
		s.MaterialVariant = s.AppTheme
	}
	// The draft for one palette must not apply to a different theme or
	// Material tone. The saved primary/secondary values are not touched.
	a.themeColorPicker.open = false
	if !materialAppVariant(s.AppTheme) || !materialAppVariant(next) {
		a.settingsColorOpen = false
	}
	s.AppTheme = next
	a.appThemeBackdrop.requested = true
	a.changed()
}

func (a *app) savedAppThemeNotice() string {
	id := a.settings.AppTheme
	if !hiddenAppPalette(id) {
		return ""
	}
	if t := selectedAppTheme(id); t != nil {
		return fmt.Sprintf(l10n.T("Using %s until you choose another theme."), l10n.T(t.name))
	}
	return ""
}

// Apply the family choice without changing the saved Material light/dark tone.
func (a *app) chooseAppTheme(id string) {
	if id == materialLightAppID {
		id = a.settings.preferredMaterialVariant()
	}
	a.applyAppAppearanceTheme(id)
}

// Keep the original accessible select behavior and value, but show the
// renderer's appearance right on the trigger and on every selectable option.
// The small native drawings are static, synthetic and need no artwork fetch or
// effect instance. A retired saved palette is represented only on the trigger.
func (a *app) appThemeSelector(c *ui.Context) {
	s, p := &a.settings, a.pal
	chosenID := appThemeChoiceID(s.AppTheme)
	chosen := l10n.T("Simple")
	if hiddenAppPalette(s.AppTheme) {
		chosen = l10n.T("Saved theme")
	}
	for _, theme := range appearanceThemeOptions {
		if chosenID == theme.id {
			chosen = l10n.T(theme.name)
		}
	}

	ui.Column(c.Key("theme-options")).Gap(5).AlignItems(ui.End).Children(func() {
		w, h := c.Size()
		// The trigger still fits narrow Settings cards; the popup is allowed
		// to use the available window instead of squeezing those cards.
		triggerWidth := min(float32(180), max(float32(135), a.settingsContentWidth(c)*.56))
		selectTheme := ui.SelectBase(c.Key("app-theme"), &chosen)
		trigger := selectTheme.Trigger.Width(triggerWidth).MinHeight(42).Padding(5, 6).Gap(6).
			AlignItems(ui.Center).Radius(9).Border(1, p.hairline).Background(p.sidebar).
			FocusRing(true).Label(l10n.T("App theme"))
		if c.Preferences().HighContrast {
			trigger.Border(1, p.text)
		} else if trigger.Hovered() {
			trigger.Background(p.press)
		}
		trigger.Children(func() {
			a.themeThumbnail(c.Key("current-sample"), chosenID, 49, 29)
			ui.Text(c.Key("current-name"), chosen).TextColor(p.text).FontSize(12).FontWeight(650).
				Grow(1).MinWidth(0).MaxLines(2)
			identityIconAt(c.Key("open"), iconDown, 13).TextColor(p.text).Shrink(0).PassThrough().AccessHidden(true)
		})
		selectTheme.Popup(func(panel ui.Element) {
			popupWidth := min(float32(468), max(triggerWidth+2, w-24))
			cols := 2
			if popupWidth < 390 {
				cols = 1
				popupWidth = min(popupWidth, 270)
			}
			panel.Width(popupWidth).MaxWidth(max(1, w-10)).Margin(4, 0, 0, 0).Padding(6).
				Radius(12).Background(p.bg).Border(1, p.text.Alpha(.32)).
				Shadow(0, 5, 14, 0, ui.RGBA(0, 0, 0, .28))
			if c.Preferences().HighContrast {
				panel.Border(1, p.text)
			}
			// Bound the thumbnail area in short windows. SelectBase's native
			// highlighted option scrolls into view while navigating by keys.
			ui.Scroll(c.Key("theme-gallery-scroll")).FillWidth().MaxHeight(max(110, min(398, h*.70))).Children(func() {
				ui.Row(c.Key("theme-gallery")).FillWidth().Wrap().Gap(4).Children(func() {
					itemWidth := (popupWidth - 12 - 10 - 4*float32(cols-1)) / float32(cols)
					option := func(theme appColorTheme) {
						label := l10n.T(theme.name)
						item := selectTheme.Item(label).Width(itemWidth).MinHeight(57).Padding(5).Gap(8).
							Radius(8).AlignItems(ui.Center).Label(label)
						active := theme.id == chosenID
						switch {
						case item.Highlighted():
							item.Background(p.text.Alpha(.12)).Border(1, p.text)
						case active:
							item.Background(p.accent.Alpha(.12)).Border(1, p.accent)
						default:
							item.Background(p.sidebar).Border(1, p.hairline)
						}
						item.Children(func() {
							a.themeThumbnail(c.Key("sample-"+theme.id), theme.id, 78, 44)
							ui.Text(c, label).TextColor(p.text).FontSize(12.5).FontWeight(650).
								Grow(1).Shrink(1).MinWidth(0).MaxLines(2)
							if active {
								identityIconAt(c, iconCheck, 13).TextColor(p.text).Shrink(0).PassThrough().AccessHidden(true)
							}
						})
					}
					option(appColorTheme{name: "Simple"})
					for _, theme := range appearanceThemeOptions {
						option(theme)
					}
				})
			})
		})
		if trigger.Changed() {
			if chosen == l10n.T("Simple") {
				a.chooseAppTheme("")
			} else {
				for _, theme := range appearanceThemeOptions {
					if chosen == l10n.T(theme.name) {
						a.chooseAppTheme(theme.id)
						break
					}
				}
			}
		}

		if materialAppVariant(s.AppTheme) {
			tone := 0
			if s.AppTheme == materialDarkAppID {
				tone = 1
			}
			if ui.Segmented(c.Key("material-appearance"), &tone, l10n.T("Light"), l10n.T("Dark")).
				Label(l10n.T("Material 3 appearance")).Changed() {
				next := materialLightAppID
				if tone == 1 {
					next = materialDarkAppID
				}
				a.applyAppAppearanceTheme(next)
			}
		}

		previewLabel := l10n.T("Compare themes")
		if a.settingsThemePreviewOpen {
			previewLabel = l10n.T("Hide theme previews")
		}
		if motionButton(c.Key("compare-themes"), previewLabel).Clicked() {
			a.settingsThemePreviewOpen = !a.settingsThemePreviewOpen
		}
	})
}
