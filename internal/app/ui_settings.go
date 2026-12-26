package app

import (
	"cmp"
	"fmt"
	"runtime"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// Only the Windows player has been tried with two protected streams at once.
var crossfadeHere = runtime.GOOS == "windows"

type settingsSection int

const (
	settingsAppearance settingsSection = iota
	settingsLyrics
	settingsAudio
	settingsSystem
	settingsTaskbar
	settingsAbout
)

const settingsControls = settingsAudio

type settingsTab struct {
	section settingsSection
	title   string
	icon    *ui.SVG
}

// Explicit tab IDs keep the About page distinct on platforms which do
// not offer the Windows taskbar/macOS menu bar integration.
func settingsTabs() []settingsTab {
	tabs := []settingsTab{
		{settingsAppearance, "Appearance", iconBrowse},
		{settingsLyrics, "Lyrics", iconLyrics},
		{settingsAudio, "Playback & controls", iconVolume},
		{settingsSystem, "Account & system", iconUser},
	}
	switch runtime.GOOS {
	case "windows":
		tabs = append(tabs, settingsTab{settingsTaskbar, "Taskbar player", iconTaskbarPlayer})
	case "darwin":
		tabs = append(tabs, settingsTab{settingsTaskbar, "Menu bar player", iconTaskbarPlayer})
	}
	return append(tabs, settingsTab{settingsAbout, "About & Updates", iconInfoSettings})
}

func (a *app) settingsNavStack(c *ui.Context) bool {
	w, _ := c.Size()
	return a.materialSettingsStack(c) || a.carbonSettingsStack(c) || a.pixelSettingsStack(c) ||
		w-a.sidebarSize()-2*pagePad < 560
}

func (a *app) openTaskbarSettings() {
	a.settingsSection = settingsTaskbar
	a.settingsTabMoved = true
	a.pageScroll = ui.ScrollState{}
	a.openSettings()
}

// openSettings goes to the settings page. The main window comes up first,
// for the menu's sake: its accelerators reach the app while it lies hidden.
func (a *app) openSettings() {
	a.showMain()
	a.open(route{page: pageSettings})
}

// changed applies the settings everywhere and keeps them.
func (a *app) changed() {
	a.settings.save()
	if a.win != nil {
		a.settings.applyAppearance()
	}
	if a.notch != nil {
		a.notch.setEnabled(a.settings.Notch)
	}
	a.syncMiniPlayer()
	a.syncTaskbarWidget()
	a.redraw()
}

// settingsPage is the settings, a page of the main window like the others.
// The theme and the palette are the window's, which view set.
func (a *app) settingsPage(c *ui.Context) {
	p := a.pal
	s := &a.settings
	groupBg := p.text.Alpha(0.065)
	groupRadius := float32(12)
	if m := p.identity; m != nil {
		groupBg, groupRadius = m.raised, m.panelRadius
	}
	settingsSecondary := p.text.Mix(p.muted, 0.30)

	top, bottom := a.insets(c)
	material, carbon := a.materialTheme() && p.identity != nil, a.carbonActive()
	pixel := a.pixelThemeActive()
	stack := a.settingsNavStack(c)
	shell := ui.Row(c.Key("settings-shell")).Grow(1).AlignItems(ui.Stretch).Padding(top+pageGap, pagePad, 0, pagePad).Gap(16)
	if stack {
		shell.Column().Gap(10)
	}
	shell.Children(func() {
		navigation := ui.Column(c.Key("settings-sections")).Shrink(0).Padding(3, 0).Gap(5)
		if !stack {
			navigation.Width(154)
		} else {
			navigation.FillWidth()
		}
		if a.y2kActive() {
			a.y2kWindow(c, navigation, p.identity.raised).Padding(7)
		} else if a.chromeActive() {
			navigation.Padding(7).Radius(13).Background(p.sidebar)
			chromeTrim(navigation, 13, c.Preferences().HighContrast)
		} else if material {
			a.materialSettingsNav(c, navigation)
		} else if carbon {
			a.carbonSheet(c, navigation, p.sidebar, 18).AlignSelf(ui.Start).Padding(8)
		} else if pixel {
			a.pixelFrame(c, navigation, p.sidebar, true).AlignSelf(ui.Start).Padding(7)
		}
		navigation.Children(func() {
			if a.y2kActive() {
				a.y2kTitleBar(c.Key("settings-caption"), l10n.T("Settings"), y2kLime, iconSettings, nil)
			}
			if ui.TextInput(c.Key("settings-search"), &a.settingsQuery).Placeholder(l10n.T("Search settings")).Label(l10n.T("Search settings")).Changed() {
				a.pageScroll = ui.ScrollState{}
			}
			tabs := settingsTabs()
			sectionButtons := func() {
				for _, tab := range tabs {
					section, label := tab.section, l10n.T(tab.title)
					b := ui.ButtonBase(c.Key(section)).Label(label).MinHeight(44).Padding(6, 8).Radius(9).
						AlignItems(ui.Center).Justify(ui.Start).Gap(7).Role(ui.RoleTab).AccessSelected(a.settingsSection == section).FocusRing(true)
					if material || carbon || pixel {
						b.Radius(p.identity.navRadius).FocusRing(true).MinHeight(38).Padding(5, 9).
							Role(ui.RoleTab).AccessSelected(a.settingsSection == section)
					} else if p.liquidGlassSelected() {
						b.Role(ui.RoleTab).AccessSelected(a.settingsSection == section).FocusRing(true)
					}
					bg, ink, mark := ui.Transparent, settingsSecondary, ui.Transparent
					if a.settingsSection == section {
						bg, ink, mark = p.press, p.accent, p.accent
						if p.identity != nil {
							bg, ink, mark = p.identity.selected, p.identity.onSelected, ui.Transparent
							b.Radius(p.identity.navRadius).FocusRing(true)
						} else if a.settings.GlassIntensity > 0 {
							mark = ui.Transparent
							bg = p.press.Alpha(0.35)
						}
					} else if b.Hovered() {
						bg = p.hover
					}
					if material {
						a.materialSettingsTab(c, b, a.settingsSection == section, bg)
					} else if carbon {
						b.Background(bg)
						if a.settingsSection == section && c.Preferences().HighContrast {
							b.Border(1, ink)
						}
					} else if a.chromeActive() {
						b.Background(bg).FocusRing(true)
						if a.settingsSection == section && !c.Preferences().HighContrast {
							b.LinearGradient(chromePressedMetal)
						}
						if a.settingsSection == section || b.Hovered() {
							chromeTrim(b, p.identity.navRadius, c.Preferences().HighContrast)
						}
					} else if pixel {
						a.pixelNavPlate(c, b, bg, a.settingsSection == section)
					} else if p.liquidGlassSelected() {
						if a.settingsSection == section {
							ink = p.text
						}
						a.frostedAppChoice(b, p, bg, a.settingsSection == section)
					} else {
						a.glassHighlight(b, b.AnimateColor("highlight", bg, ui.Snappy))
					}
					b.Children(func() {
						if !material && !carbon && !pixel {
							ui.Box(c).Size(3, 20).Radius(2).Background(mark).Shrink(0)
						}
						identityIcon(c, tab.icon).Size(15, 15).TextColor(ink).Shrink(0)
						ui.Text(c, label).FontSize(12).FontWeight(600).TextColor(ink).Shrink(1).MinWidth(0)
					})
					if b.Clicked() && (a.settingsSection != section || a.settingsQuery != "") {
						a.settingsSection = section
						a.settingsGroup = ""
						a.settingsColorOpen = false
						a.settingsQuery = ""
						a.settingsTabMoved = true
						a.pageScroll = ui.ScrollState{}
					}
				}
			}
			if stack {
				ui.Row(c.Key("material-settings-tabs")).FillWidth().Wrap().Gap(4).Role(ui.RoleTabList).
					FocusGroup(ui.Horizontal | ui.Vertical).Children(sectionButtons)
			} else if material || carbon || pixel {
				ui.Column(c.Key("material-settings-tabs")).FillWidth().Gap(4).Role(ui.RoleTabList).
					FocusGroup(ui.Vertical).Children(sectionButtons)
			} else {
				ui.Column(c.Key("settings-tab-list")).FillWidth().Gap(5).Role(ui.RoleTabList).
					FocusGroup(ui.Vertical).Children(sectionButtons)
			}
		})
		pane := ui.Scroll(c.Key(a.settingsSection)).TrackScroll(&a.pageScroll).Grow(1).
			Padding(0, 0, bottom+30, 0).MinWidth(0).Gap(8)
		if a.settingsTabMoved && !c.Preferences().ReduceMotion {
			pane.Transition(ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{Y: 7}})
		}
		pane.Children(func() {
			a.startMark(c)
			defer a.endMark(c)
			query := strings.ToLower(strings.TrimSpace(a.settingsQuery))
			if a.settingsSection == settingsTaskbar && query == "" {
				a.taskbarSettingsPage(c, p)
				return
			}
			if query == "" {
				for _, tab := range settingsTabs() {
					if a.settingsSection != tab.section {
						continue
					}
					label := l10n.T(tab.title)
					head := p.identityHeading(c, ui.Text(c, label).TextColor(p.text).LetterSpacing(-0.45), 25, 750).
						Margin(2, 1, 8, 1).Role(ui.RoleHeading).Level(1)
					if carbon {
						carbonDisplay(c, head, label, 28)
					}
					break
				}
			}
			matches := 0
			proxyDrawn := false
			// A tab, disclosure, or search change can remove the field without
			// building a blur frame. Commit in that case just like normal blur.
			defer func() {
				if !proxyDrawn && a.proxyTyping {
					a.proxyTyping = false
					if a.proxyText != a.settings.Proxy && a.proxyErr == "" {
						a.setProxy()
					}
				}
			}()
			cards := make([]settingsCard, 0, 6)
			halfCard := false
			var drawGroup func(string, func())
			group := func(title string, rows func()) {
				if query != "" {
					rows()
					return
				}
				wide := title == l10n.T("Equalizer") || title == l10n.T("About") || title == l10n.T("Updates") || title == l10n.T("Global shortcuts")
				cards = append(cards, settingsCard{key: title, fullWidth: wide, draw: func(half bool) {
					halfCard = half
					defer func() { halfCard = false }()
					drawGroup(title, rows)
				}})
			}
			drawGroup = func(title string, rows func()) {
				glyph := iconSettings
				switch title {
				case l10n.T("Appearance"):
					glyph = iconBrowse
				case l10n.T("Glass"):
					glyph = iconCoverMode
				case l10n.T("Experimental"):
					glyph = iconSparkleSettings
				case l10n.T("Lyrics"):
					glyph = iconLyrics
				case l10n.T("Desktop lyrics"):
					glyph = iconDesk
				case l10n.T("Notch player"):
					glyph = iconMini
				case l10n.T("Equalizer"), l10n.T("Playback"):
					glyph = iconVolume
				case l10n.T("Sidebar items"), l10n.T("Window"):
					glyph = iconSidebar
				case l10n.T("Account [2]"):
					glyph = iconUser
				case l10n.T("Listening stats"):
					glyph = iconCharts
				case l10n.T("System settings"):
					glyph = iconTuneSettings
				case l10n.T("Cache"):
					glyph = iconDatabaseSettings
				case l10n.T("About"), l10n.T("Updates"):
					glyph = iconInfoSettings
				case l10n.T("Global shortcuts"):
					glyph = iconKeyboardSettings
				}
				ui.Row(c.Key("settings-heading-"+title)).Margin(12, 0, 3, 0).Gap(8).AlignItems(ui.Center).Children(func() {
					if carbon {
						a.carbonHeading(c, title, 17)
						return
					}
					identityIcon(c, glyph).Size(17, 17).TextColor(p.accent).Shrink(0)
					heading := ui.Text(c, title).FontSize(15).FontWeight(700).TextColor(p.text)
					if material || pixel {
						heading.FontSize(17).Role(ui.RoleHeading).Level(2)
					}
				})
				sheet := ui.Column(c.Key("settings-rows-"+title)).Dividers(1, p.hairline)
				if p.liquidGlassSelected() {
					a.frostedAppPane(sheet, groupBg, groupRadius, frostedAppPanel)
				} else if a.chromeActive() {
					sheet.Radius(groupRadius).Background(groupBg)
					chromeTrim(sheet, groupRadius, c.Preferences().HighContrast)
				} else if material {
					a.materialSettingsSheet(c, sheet)
				} else if carbon {
					a.carbonSheet(c, sheet, p.identity.raised, 17).Clip()
				} else if pixel {
					a.pixelFrame(c, sheet, p.identity.raised, true).Clip()
				} else {
					sheet.Radius(groupRadius).Background(groupBg).Border(1, p.hairline)
				}
				sheet.Children(rows)
			}
			sectionGroup := func(section settingsSection, title string, rows func()) {
				if a.settingsSection == section || query != "" {
					group(title, rows)
				}
			}
			drawRow := func(icon *ui.SVG, label, desc string, control func()) {
				matches++
				labelBlock := func() {
					ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(3).Children(func() {
						ui.Text(c, label).FontSize(13.5).FontWeight(600).TextColor(p.text)
						if desc != "" {
							ui.Text(c, desc).FontSize(12).TextColor(settingsSecondary).LineHeight(1.4)
						}
					})
				}
				// Wide compound controls get their own line inside a half-card.
				// Toggles and short fields stay inline rather than wasting space.
				if query == "" && a.settingsSection == settingsAbout && a.settingsContentWidth(c) < 420 || halfCard && (label == l10n.T("Style") || label == l10n.T("Text size") || label == l10n.T("Second line") ||
					label == l10n.T("Color of words sung") || label == l10n.T("Highlight color") || label == l10n.T("Translation server") ||
					label == l10n.T("Progress bar trails") || label == l10n.T("Fog background") ||
					label == l10n.T("Cache location") || label == l10n.T("Network proxy address")) {
					ui.Column(c).Padding(11, 14).Gap(7).Children(func() {
						labelBlock()
						ui.Row(c).AlignItems(ui.Center).Gap(8).Wrap().Children(control)
					})
					return
				}
				ui.Row(c).Padding(11, 14).Gap(12).AlignItems(ui.Center).MinHeight(46).Children(func() {
					if icon != nil {
						identityIcon(c, icon).Size(17, 17).TextColor(p.accent).Shrink(0)
					}
					labelBlock()
					control()
				})
			}

			rowWithIcon := func(icon *ui.SVG, label, desc string, control func()) {
				if query != "" && !strings.Contains(strings.ToLower(label+" "+desc), query) {
					return
				}
				drawRow(icon, label, desc, control)
			}
			row := func(label, desc string, control func()) { rowWithIcon(nil, label, desc, control) }

			sectionGroup(settingsSystem, l10n.T("Account [2]"), func() {
				if a.profile == nil {
					row(l10n.T("Not signed in"), l10n.T("Sign in to Spotify to listen. Free accounts can play full songs too. [2]"), func() {
						// In the main window already, which the login
						// window opens over.
						if motionPrimaryButton(c.Key("login"), l10n.T("Sign in")).Clicked() {
							a.openLogin()
						}
					})
					return
				}
				if query != "" {
					row(l10n.T("Sign out"), "", func() {
						if motionButton(c.Key("logout"), l10n.T("Sign out")).Clicked() {
							a.signOut()
						}
					})
					return
				}
				prof := a.profile
				ui.Row(c).Padding(12, 16).Gap(12).AlignItems(ui.Center).Children(func() {
					a.profileAvatar(c, prof, 36)
					ui.Column(c).Grow(1).Gap(2).Children(func() {
						ui.Text(c, prof.Nickname).FontSize(13.5).FontWeight(600)
						ui.Text(c, cmp.Or(prof.Email, l10n.T("Signed in to Spotify"))).FontSize(12).TextColor(settingsSecondary)
					})
					if motionButton(c.Key("logout"), l10n.T("Sign out")).Clicked() {
						a.signOut()
					}
				})
			})

			// Only on macOS, the one with a notch player.
			if a.notch != nil {
				sectionGroup(settingsLyrics, l10n.T("Notch player"), func() {
					row(l10n.T("Show notch player"), l10n.T("Show a mini player at the top of the screen. Hover to expand it."), func() {
						if ui.Switch(c.Key("notch"), &s.Notch).Label(l10n.T("Show notch player")).Changed() {
							a.changed()
						}
					})
					row(l10n.T("Show activity during playback"), l10n.T("Show the cover and animated levels beside the notch. This may cover menu bar icons."), func() {
						if ui.Switch(c.Key("activity"), &s.NotchActivity).Label(l10n.T("Show activity during playback")).Disabled(!s.Notch).Changed() {
							a.changed()
						}
					})
					row(l10n.T("Resting width"), l10n.T("How far the notch reaches out on each side during playback. Narrower covers fewer menu bar icons."), func() {
						wing := float64(a.notch.wing())
						ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
							ui.Text(c, fmt.Sprint(wing)).FontSize(12).FontFeatures("tnum").TextColor(settingsSecondary).Width(44).TextAlign(ui.End)
							if ui.Slider(c.Key("notch-wing"), &wing, notchWingMin, notchWingMax).Width(140).Step(2).Label(l10n.T("Resting width")).Disabled(!s.Notch || !s.NotchActivity).Changed() {
								s.NotchWing = wing
								s.save()
								a.redraw()
							}
						})
					})
					row(l10n.T("Expanded width"), l10n.T("How wide the mini player is when it expands on hover."), func() {
						width := float64(a.notch.openW())
						ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
							ui.Text(c, fmt.Sprint(width)).FontSize(12).FontFeatures("tnum").TextColor(settingsSecondary).Width(44).TextAlign(ui.End)
							if ui.Slider(c.Key("notch-width"), &width, notchOpenMin, notchOpenMax).Width(140).Step(10).Label(l10n.T("Expanded width")).Disabled(!s.Notch).Changed() {
								s.NotchWidth = width
								s.save()
								a.notch.preview()
							}
						})
					})
					row(l10n.T("Keep visible on screens without a notch"), l10n.T("When off, move the pointer to the top center to reveal it without covering the menu bar."), func() {
						if ui.Switch(c.Key("virtual"), &s.NotchVirtual).Label(l10n.T("Keep visible on screens without a notch")).Disabled(!s.Notch).Changed() {
							a.changed()
						}
					})
				})
			}

			sectionGroup(settingsAppearance, l10n.T("Appearance"), func() {
				row(l10n.T("Language"), l10n.T("Change the interface language instantly."), func() {
					labels := make([]string, len(languageOptions))
					tags := make([]string, len(languageOptions))
					for i, opt := range languageOptions {
						tags[i] = opt.tag
						labels[i] = opt.label
					}
					chosen := labels[0]
					for i, tag := range tags {
						if tag == s.Language {
							chosen = labels[i]
						}
					}
					if ui.Select(c.Key("language"), &chosen, labels).Label(l10n.T("Interface language")).Width(160).Changed() {
						for i, label := range labels {
							if label == chosen {
								a.chooseLanguage(tags[i])
								break
							}
						}
					}
				})
				if s.AppTheme == "" {
					row(l10n.T("Appearance"), "", func() {
						modes := []string{"system", "light", "dark"}
						i := 0
						for k, m := range modes {
							if m == s.Appearance {
								i = k
							}
						}
						if segmented(c.Key("appearance"), &i, l10n.T("System"), l10n.T("Light"), l10n.T("Dark")) {
							s.Appearance = modes[i]
							a.changed()
						}
					})
				}
				zoomIn, zoomOut, zoomReset := zoomKeys()
				row(l10n.T("Interface zoom"), fmt.Sprintf(l10n.T("Follow the system text size or choose a zoom. The interface fits the available window space. %s and %s adjust zoom; %s restores System."), zoomIn, zoomOut, zoomReset), func() {
					labels := []string{l10n.T("System")}
					chosen := labels[0]
					for _, z := range zoomSteps {
						label := fmt.Sprintf("%.0f%%", z*100)
						labels = append(labels, label)
						if z == s.Zoom {
							chosen = label
						}
					}
					if ui.Select(c.Key("interface-zoom"), &chosen, labels).Label(l10n.T("Interface zoom")).Width(160).Changed() {
						z := 0.0
						if i := slices.Index(labels, chosen); i > 0 {
							z = zoomSteps[i-1]
						}
						a.setZoom(c, z)
					}
				})
				themeColorControls := func() {
					colorsLabel := l10n.T("Theme colors")
					row(colorsLabel, "", func() {
						label := l10n.T("Edit")
						if a.settingsColorOpen {
							label = l10n.T("Done")
						}
						if motionButton(c.Key("edit-theme-colors"), label).Clicked() {
							a.settingsColorOpen = !a.settingsColorOpen
							if !a.settingsColorOpen {
								a.themeColorPicker.open = false
							}
						}
					})
					if a.settingsColorOpen && (query == "" || strings.Contains(strings.ToLower(colorsLabel), query)) {
						matches++
						a.themeColorEditor(c)
					}
				}
				row(l10n.T("App theme"), a.savedAppThemeNotice(), func() { a.appThemeSelector(c) })
				if a.materialTheme() {
					themeColorControls()
				}
				if a.settingsThemePreviewOpen && (query == "" || strings.Contains(strings.ToLower(l10n.T("App theme")), query)) {
					a.themeComparison(c.Key("theme-comparison"))
				}
				row(l10n.T("Icon pack"), l10n.T("Change the navigation and playback icons independently of the theme."), func() {
					a.iconPackControls(c.Key("icon-pack-controls"), p.text, settingsSecondary)
				})
				if !a.materialTheme() {
					themeColorControls()
				}
				if p.identity == nil {
					row(l10n.T("Cover art colors [2]"), l10n.T("Tint album pages with their cover art. Turn off to keep your theme colors on every album page."), func() {
						on := !s.FixedAlbumColors
						if ui.Switch(c.Key("album-colors"), &on).Label(l10n.T("Cover art colors [2]")).Changed() {
							s.FixedAlbumColors = !on
							a.changed()
						}
					})
				}
				row(l10n.T("Home shortcuts"), "", func() {
					on := !s.HideHomeShortcuts
					if ui.Switch(c.Key("home-shortcuts"), &on).Label(l10n.T("Home shortcuts")).Changed() {
						s.HideHomeShortcuts = !on
						a.changed()
					}
				})
				row(l10n.T("Restore sidebar items"), "", func() {
					if motionButton(c.Key("restore-sidebar"), l10n.T("Restore sidebar items")).Disabled(len(s.HiddenSidebar) == 0).Clicked() {
						s.HiddenSidebar = nil
						a.changed()
					}
				})
			})

			sectionGroup(settingsAppearance, l10n.T("Glass"), func() {
				if p.identity != nil {
					row(l10n.T("Glass intensity"), l10n.T("This theme uses opaque surfaces. Switch to a color theme to use Glass."), func() {})
					return
				}
				before := matches
				row(l10n.T("Glass intensity"), l10n.T("Adjust how strongly the glass blurs and refracts the background.")+"\n"+effectGlassMax.text(), func() {
					ui.Text(c, fmt.Sprintf("%d%%", int(s.GlassIntensity*100+0.5))).FontSize(12).TextColor(settingsSecondary)
					if ui.Slider(c.Key("glass-strength"), &s.GlassIntensity, 0, 1).Step(0.05).Width(165).Label(l10n.T("Glass intensity")).Changed() {
						a.changed()
					}
				})
				if matches > before {
					a.settingsGlassPreview(c.Key("glass-preview"))
				}
			})

			sectionGroup(settingsLyrics, l10n.T("Lyrics"), func() {
				apply := func() {
					s.save()
					a.pl.SetLyricsOptions(s.lyricsOptions())
					a.redraw()
				}
				selectOption := func(key, label, description string, value *string, codes, labels []string) {
					chosen := labels[0]
					for i, code := range codes {
						if *value == code {
							chosen = labels[i]
						}
					}
					row(label, description, func() {
						if ui.Select(c.Key(key), &chosen, labels).Label(label).Width(180).Changed() {
							for i, name := range labels {
								if chosen == name {
									*value = codes[i]
									apply()
									break
								}
							}
						}
					})
				}
				selectOption("lyrics-source", l10n.T("Preferred lyrics provider"), "", &s.LyricsProvider,
					[]string{"", "netease", "lrclib"}, []string{"Spotify", "NetEase", "LRCLIB"})
				selectOption("lyrics-style", l10n.T("Lyrics style"), l10n.T("Classic uses a standard scrolling list. Focused enlarges the lyrics and draws attention to the current line."), &s.LyricsStyle,
					[]string{"", "focused"}, []string{l10n.T("Classic lyrics"), l10n.T("Focused lyrics")})
				selectOption("lyrics-theme", l10n.T("Lyrics background"), l10n.T("Automatic follows the app theme, or the cover colors with Simple. Dark uses a plain dark background; Cover art colors always uses the artwork."), &s.LyricsTheme,
					[]string{"", "dark", "cover"},
					[]string{l10n.T("Automatic"), l10n.T("Dark"), l10n.T("Cover art colors")})
				if s.usesM2M() {
					codes, labels := m2mLanguageOptions("off", l10n.T("Off [2]"))
					selectOption("lyrics-translation", l10n.T("Lyrics translation"), "", &s.LyricsLanguage, codes, labels)
					codes, labels = m2mLanguageOptions("", l10n.T("Automatic"))
					selectOption("m2m-source", l10n.T("Lyrics source language"), "", &s.LyricsSourceLanguage, codes, labels)
				} else {
					selectOption("lyrics-translation", l10n.T("Lyrics translation"), "", &s.LyricsLanguage,
						[]string{"off", "ar", "en", "fr", "es", "de", "it", "ja"},
						[]string{l10n.T("Off [2]"), "العربية", "English", "Français", "Español", "Deutsch", "Italiano", "日本語"})
				}
				if tr := a.translationLifecycle; bundledTranslationSupported && tr != nil {
					label := l10n.T("Experimental M2M100 translation")
					if s.m2mInstalled {
						row(label, l10n.T("CPU only. No account needed. Some dialects may translate poorly."), func() {
							on := s.usesM2M()
							if ui.Switch(c.Key("m2m-use"), &on).Label(label).Changed() {
								if on {
									s.LyricsEngine = "m2m"
								} else {
									s.LyricsEngine = "argos"
								}
								apply()
							}
						})
					} else {
						hint := l10n.T("Download once, then translate offline. About 545 MB.")
						if tr.installNote != "" {
							hint = l10n.T(tr.installNote)
						}
						row(label, hint, func() {
							if motionButton(c.Key("m2m-install"), l10n.T("Download M2M100")).Disabled(tr.installing).Clicked() {
								a.installM2M()
							}
						})
					}
				}
				if a.translationSetup != "" && a.translationEnabled() {
					ui.Text(c, l10n.T(a.translationSetup)).FontSize(12).TextColor(settingsSecondary).Margin(6, 16)
				}
				if !s.usesM2M() && s.LyricsLanguage != "" && s.LyricsLanguage != "off" {
					label := l10n.T("Translation server")
					row(label, l10n.T("Lyrics are sent to this LibreTranslate server. Press Enter to save."), func() {
						if ui.TextInput(c.Key("lyrics-server"), &a.lyricsEndpointText).Label(label).Width(220).Submitted() {
							s.LyricsEndpoint = a.lyricsEndpointText
							apply()
						}
					})
				}
			})

			if deskHere && (a.settingsSection == settingsLyrics || query != "") {
				a.deskSettings(c, group, row)
			}

			sectionGroup(settingsAppearance, l10n.T("Sidebar items"), func() {
				for _, item := range []struct {
					id, label string
					icon      *ui.SVG
				}{
					{"daily", "Daily picks", iconDaily}, {"charts", "Charts", iconCharts}, {"browse", "Browse", iconBrowse},
					{"recent", "Recently played", iconRecent}, {"song-id", "Song ID", iconListen},
					{"mine", "My playlists", iconQueue}, {"saved", "Your Library", iconBrowse},
					{"artists", "Followed artists", iconUser},
				} {
					label := l10n.T(item.label)
					on := !slices.Contains(s.HiddenSidebar, item.id)
					rowWithIcon(item.icon, label, "", func() {
						if ui.Switch(c.Key("sidebar-"+item.id), &on).Label(label).Changed() {
							if on {
								s.HiddenSidebar = slices.DeleteFunc(s.HiddenSidebar, func(id string) bool { return id == item.id })
							} else {
								s.HiddenSidebar = append(s.HiddenSidebar, item.id)
							}
							a.changed()
						}
					})
				}
				if len(s.HiddenPlaylists) > 0 {
					label := l10n.T("Restore hidden playlists")
					row(label, "", func() {
						names := []string{label}
						ids := []string{""}
						for _, id := range s.HiddenPlaylists {
							name := id
							for _, lists := range [][]spotify.Playlist{a.mine, a.saved} {
								if i := slices.IndexFunc(lists, func(pl spotify.Playlist) bool { return pl.ID == id }); i >= 0 {
									name = lists[i].DisplayName()
									break
								}
							}
							if slices.Contains(names, name) {
								name += " · " + id
							}
							names, ids = append(names, name), append(ids, id)
						}
						chosen := label
						if ui.Select(c.Key("restore-hidden-playlist"), &chosen, names).Label(label).Width(210).Changed() {
							if i := slices.Index(names, chosen); i > 0 {
								s.HiddenPlaylists = slices.DeleteFunc(s.HiddenPlaylists, func(id string) bool { return id == ids[i] })
								a.changed()
							}
						}
					})
				}
			})

			sectionGroup(settingsControls, l10n.T("Window"), func() {
				row(l10n.T("Quit when closing the window"), l10n.T("Stop playback when the window closes. When off, hide the window and keep playing."), func() {
					if ui.Switch(c.Key("quit-on-close"), &s.QuitOnClose).Label(l10n.T("Quit when closing the window")).Changed() {
						a.changed()
					}
				})
			})

			sectionGroup(settingsControls, l10n.T("Global shortcuts"), func() {
				label := l10n.T("Single-key shortcuts work in other apps")
				row(label, l10n.T("Turning this on can take your assigned single keys away from typing in other apps."), func() {
					if ui.Switch(c.Key("global-single-key-shortcuts"), &s.GlobalSingleKeyShortcuts).Label(label).Changed() {
						a.applyHotkeys()
						a.changed()
					}
				})
				shortcutIcons := map[string]*ui.SVG{"play": iconPlay, "next": iconNext, "prev": iconPrev, "desk": iconDesk}
				for _, act := range hotkeyActions {
					if act.id == "desk" && !deskHere {
						continue
					}
					desc := ""
					if a.hotkeyErr[act.id] {
						desc = l10n.T("Already in use. Try another shortcut.")
					}
					row(l10n.T(act.label), desc, func() {
						identityIcon(c, shortcutIcons[act.id]).Size(14, 14).TextColor(settingsSecondary).Shrink(0)
						a.hotkeyButton(c, act.id, l10n.T(act.label))
					})
				}
			})
			if a.settingsSection == settingsControls && query == "" {
				ui.Text(c, l10n.T("Modifier combinations and function keys work globally. Single keys stay in Vynero unless enabled above. Esc cancels.")).
					FontSize(12).TextColor(settingsSecondary).LineHeight(1.4).Margin(2, 4, 0, 4)
			}

			sectionGroup(settingsSystem, l10n.T("System settings"), func() {
				row(l10n.T("Vynero tour"), l10n.T("Learn where to find the main controls."), func() {
					if motionButton(c.Key("onboarding-replay"), l10n.T("Replay tour")).FocusRing(true).Clicked() {
						a.tour.begin()
						c.AnimationFrame()
					}
				})
				label := l10n.T("Track listening stats")
				enabled := !s.DisableStats
				row(label, l10n.T("Listening history is stored on this device for stats only."), func() {
					if ui.Switch(c.Key("stats-recording"), &enabled).Label(label).Changed() {
						s.DisableStats = !enabled
						a.hear = hearing{}
						a.resetAlbumTracking()
						if enabled {
							a.ensureAlbumTrackingStart()
							a.heardNow()
						}
						a.changed()
					}
				})
				if query == "" {
					rowWithIcon(iconTuneSettings, l10n.T("Network proxy"), "", func() {
						label := l10n.T("Edit")
						if a.settingsGroup == "network" {
							label = l10n.T("Done")
						}
						if motionButton(c.Key("show-network"), label).Label(l10n.T("Network proxy settings")).Clicked() {
							if a.settingsGroup == "network" {
								a.settingsGroup = ""
							} else {
								a.settingsGroup = "network"
							}
						}
					})
					if a.settingsGroup != "network" {
						return
					}
				}
				desc := l10n.T("Leave blank for the system proxy, or enter an HTTP, HTTPS or SOCKS5 proxy, such as 127.0.0.1:7890") + l10n.T(webProxyNote)
				if a.proxyErr != "" {
					desc = a.proxyErr
				}
				row(l10n.T("Network proxy address"), desc, func() {
					proxyDrawn = true
					in := ui.TextInput(c.Key("proxy"), &a.proxyText).Placeholder(l10n.T("System")).Label(l10n.T("Proxy address")).
						Width(200).MaxWidthPercent(100).Direction(ui.LeftToRight).Error(a.proxyErr)
					// Save on Enter or blur, never while a port is half typed.
					if in.Submitted() || a.proxyTyping && !in.Focused() && a.proxyText != a.settings.Proxy {
						a.setProxy()
					}
					a.proxyTyping = in.Focused()
					// New typing clears a stale error so hiding the field
					// also recognizes the replacement as a new edit.
					if in.Changed() && !in.Submitted() {
						a.proxyErr = ""
					}
				})
			})

			sectionGroup(settingsAppearance, l10n.T("Experimental"), func() {
				row(l10n.T("Progress bar trails"), l10n.T("A glowing trail follows the playhead. Click or hover over the sample to see it move.")+"\n"+effectTrail.text(), func() {
					a.settingsEffectPreview(c.Key("trail-sample"), "trail")
					if ui.Switch(c.Key("smoke"), &s.Smoke).Label(l10n.T("Progress bar trails")).Changed() {
						a.changed()
					}
				})
				row(l10n.T("Fog background"), l10n.T("Moving fog fills Now Playing with the cover's colors. Click or hover over the sample to see it move.")+"\n"+effectFog.text(), func() {
					a.settingsEffectPreview(c.Key("fog-sample"), "fog")
					if ui.Switch(c.Key("fog"), &s.Fog).Label(l10n.T("Fog background")).Changed() {
						a.changed()
					}
				})
				row(l10n.T("Fog motion speed"), "", func() {
					if ui.Slider(c.Key("fog-speed"), &s.FogSpeed, 0, 1).Width(150).Step(0.05).
						Label(l10n.T("Fog motion speed")).Disabled(!s.Fog).Changed() {
						a.changed()
					}
					ui.Text(c, fmt.Sprintf("%d%%", int(s.FogSpeed*100+0.5))).FontSize(12).TextColor(settingsSecondary)
				})
				row(l10n.T("Visual effects performance"), effectBenchmarkComparison(), func() {})
			})

			if eqHere {
				sectionGroup(settingsAudio, l10n.T("Equalizer"), func() {
					row(l10n.T("Equalizer"), l10n.T("Adjust the volume of each frequency band, up to 12 dB either way"), func() {
						if ui.Switch(c.Key("eq"), &s.EQ).Label(l10n.T("Equalizer")).Changed() {
							a.applyEqualizer()
							a.changed()
						}
					})
					if s.EQ {
						row(l10n.T("Preset"), "", func() {
							labels := make([]string, len(eqPresets))
							for i, p := range eqPresets {
								labels[i] = l10n.T(p.name)
							}
							chosen := eqPresetName(s.EQGains)
							if chosen == l10n.T("Custom") {
								labels = append(labels, chosen)
							}
							if a.presetSelect(c.Key("eq-preset"), &chosen, labels) {
								for _, p := range eqPresets {
									if l10n.T(p.name) == chosen {
										s.EQGains = p.gains
									}
								}
								a.applyEqualizer()
								a.changed()
							}
						})
						if query == "" {
							a.eqGraph(c)
						}
						row(l10n.T("Reset"), "", func() {
							if motionButton(c.Key("eq-reset"), l10n.T("Reset")).Clicked() {
								s.EQGains = [6]float64{}
								a.applyEqualizer()
								a.changed()
							}
						})
					}
				})
			}

			if crossfadeHere {
				sectionGroup(settingsAudio, l10n.T("Playback"), func() {
					row(l10n.T("Crossfade between songs"), l10n.T("The end of a song overlaps the start of the next; songs that follow each other on an album don't overlap"), func() {
						ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
							ui.Text(c, crossfadeLabel(s.Crossfade)).FontSize(12).FontFeatures("tnum").TextColor(settingsSecondary).Width(44).TextAlign(ui.End)
							if ui.Slider(c.Key("crossfade"), &s.Crossfade, 0, 12).Width(140).Step(1).Label(l10n.T("Crossfade between songs")).Changed() {
								a.pl.SetCrossfade(s.Crossfade)
								a.changed()
							}
						})
					})
				})
			}

			sectionGroup(settingsSystem, l10n.T("Cache"), func() {
				row(l10n.T("Song cache"), l10n.T("Keep encrypted song segments on this device for faster replay with less data. Online authorization is still required. ")+a.cacheUsage(), func() {
					a.requestCacheUsage()
					labels := make([]string, len(cacheLimits))
					chosen := l10n.T(cacheLimits[2].label)
					for i, l := range cacheLimits {
						labels[i] = l10n.T(l.label)
						if l.mb == s.CacheMB {
							chosen = l10n.T(l.label)
						}
					}
					if ui.Select(c.Key("cache"), &chosen, labels).Label(l10n.T("Song cache")).Width(150).Changed() {
						for _, l := range cacheLimits {
							if l10n.T(l.label) == chosen {
								s.CacheMB = l.mb
							}
						}
						s.save()
						a.applyCacheLimit()
					}
				})
				if cache := a.partCache(); cache != nil {
					row(l10n.T("Cache location"), cmp.Or(a.cacheDirErr, cache.Dir()), func() {
						if s.CacheDir != "" && motionButton(c.Key("cache-dir-default"), l10n.T("Reset to default")).Clicked() {
							a.moveCache("")
						}
						if motionButton(c.Key("cache-dir"), l10n.T("Change…")).Clicked() {
							a.chooseCacheDir()
						}
					})
				}
				row(l10n.T("Clear cache"), l10n.T("Delete all locally cached songs"), func() {
					a.requestCacheUsage()
					if motionButton(c.Key("clear-cache"), l10n.T("Clear")).Disabled(a.cacheUsed <= 0).Clicked() {
						a.clearCache()
					}
				})
				row(l10n.T("Clear listening stats"), l10n.T("Delete the plays noted on this computer and start the stats again"), func() {
					if motionButton(c.Key("clear-plays"), l10n.T("Clear")).Clicked() {
						a.forgetPlays()
					}
				})
			})

			// Do not surface install controls or unfiltered release notes in
			// search results. The result below opens the dedicated review page.
			if query == "" {
				sectionGroup(settingsAbout, l10n.T("About"), func() { a.aboutRows(c, row) })
				sectionGroup(settingsAbout, l10n.T("Updates"), func() { a.updateRows(c, row) })
			}
			if query == "" {
				switch a.settingsSection {
				case settingsAppearance:
					cards = orderSettingsCards(cards, l10n.T("Appearance"), l10n.T("Sidebar items"), l10n.T("Glass"), l10n.T("Experimental"))
				case settingsLyrics:
					cards = orderSettingsCards(cards, l10n.T("Lyrics"), l10n.T("Desktop lyrics"), l10n.T("Notch player"))
				case settingsAudio:
					cards = orderSettingsCards(cards, l10n.T("Playback"), l10n.T("Window"), l10n.T("Global shortcuts"), l10n.T("Equalizer"))
				case settingsSystem:
					cards = orderSettingsCards(cards, l10n.T("Account [2]"), l10n.T("System settings"), l10n.T("Cache"))
				case settingsAbout:
					cards = orderSettingsCards(cards, l10n.T("About"), l10n.T("Updates"))
				}
				settingsCards(c, a.settingsContentWidth(c), cards)
			}
			if query != "" {
				if a.aboutSettingsMatch(query) {
					drawRow(iconInfoSettings, l10n.T("About & Updates"), l10n.T("Version, release notes, credits and update controls."), func() {
						if motionButton(c.Key("open-about-settings"), l10n.T("Open")).Label(l10n.T("Open About & Updates")).Clicked() {
							a.openUpdateSettings()
						}
					})
				}
				if runtime.GOOS == "windows" {
					for _, key := range []string{"Taskbar player", "Taskbar position", "Widget theme", "Widget layout", "Color palette", "Corner radius", "Taskbar lyrics", "Show taskbar lyrics", "Lyrics position", "Lyrics strip width", "Lyrics monitor", "Lyrics background", "Lyrics presentation", "Lyrics font"} {
						label := l10n.T(key)
						row(label, "", func() {
							if motionButton(c.Key(key), l10n.T("Open")).Clicked() {
								a.settingsQuery = ""
								switch key {
								case "Taskbar lyrics", "Show taskbar lyrics", "Lyrics position", "Lyrics strip width", "Lyrics monitor", "Lyrics background", "Lyrics presentation", "Lyrics font":
									a.taskbarTab = 2
								case "Taskbar position", "Corner radius":
									a.taskbarTab = 1
								default:
									a.taskbarTab = 0
								}
								a.openTaskbarSettings()
							}
						})
					}
				}
				if runtime.GOOS == "darwin" {
					for _, key := range []string{"Menu bar player", "Show menu bar player"} {
						label := l10n.T(key)
						row(label, "", func() {
							if motionButton(c.Key(key), l10n.T("Open")).Clicked() {
								a.settingsQuery = ""
								a.openTaskbarSettings()
							}
						})
					}
				}
				if matches == 0 {
					ui.Text(c, l10n.T("No matching settings")).TextColor(settingsSecondary).Padding(12, 16)
				}
			}
		})
	})
}
