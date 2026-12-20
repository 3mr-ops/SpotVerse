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

func (a *app) appThemeSelector(c *ui.Context) {
	s := &a.settings
	standard := l10n.T("Standard colors")
	chosen := standard
	if hiddenAppPalette(s.AppTheme) {
		// A status value only. A retired palette is not a popup option.
		chosen = l10n.T("Saved theme")
	}
	names := make([]string, 1, len(appearanceThemeOptions)+1)
	names[0] = standard
	for _, theme := range appearanceThemeOptions {
		name := l10n.T(theme.name)
		names = append(names, name)
		if appThemeChoiceID(s.AppTheme) == theme.id {
			chosen = name
		}
	}

	ui.Column(c.Key("theme-options")).Gap(5).AlignItems(ui.End).Children(func() {
		if ui.Select(c.Key("app-theme"), &chosen, names).Label(l10n.T("App theme")).Width(180).Changed() {
			if chosen == standard {
				a.applyAppAppearanceTheme("")
			} else {
				for _, theme := range appearanceThemeOptions {
					if chosen == l10n.T(theme.name) {
						next := theme.id
						if next == materialLightAppID {
							next = s.preferredMaterialVariant()
						}
						a.applyAppAppearanceTheme(next)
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
