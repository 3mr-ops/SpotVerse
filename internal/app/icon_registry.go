package app

import (
	"image"

	"github.com/egoist/mygo/ui"
)

// IconID identifies an app-owned mark by what it means rather than the
// SVG pointer or the surface that happens to carry it. Existing persisted
// pack strings are kept; none of these IDs replace a user's settings.
type IconID string

const (
	iconIDPlay              IconID = "play"
	iconIDPause             IconID = "pause"
	iconIDNext              IconID = "next"
	iconIDPrev              IconID = "prev"
	iconIDSmartShuffle      IconID = "smartShuffle"
	iconIDShuffle           IconID = "shuffle"
	iconIDRepeat            IconID = "repeat"
	iconIDRepeat1           IconID = "repeat1"
	iconIDVolume            IconID = "volume"
	iconIDVolumeLow         IconID = "volumeLow"
	iconIDMute              IconID = "mute"
	iconIDSearch            IconID = "search"
	iconIDSort              IconID = "sort"
	iconIDHome              IconID = "home"
	iconIDDaily             IconID = "daily"
	iconIDCharts            IconID = "charts"
	iconIDQueue             IconID = "queue"
	iconIDDevice            IconID = "device"
	iconIDLyrics            IconID = "lyrics"
	iconIDDesk              IconID = "desk"
	iconIDLock              IconID = "lock"
	iconIDUnlock            IconID = "unlock"
	iconIDDown              IconID = "down"
	iconIDBack              IconID = "back"
	iconIDForward           IconID = "forward"
	iconIDNote              IconID = "note"
	iconIDHeart             IconID = "heart"
	iconIDHeartFill         IconID = "heartFill"
	iconIDUser              IconID = "user"
	iconIDListen            IconID = "listen"
	iconIDStop              IconID = "stop"
	iconIDHeadset           IconID = "headset"
	iconIDBrowse            IconID = "browse"
	iconIDRecent            IconID = "recent"
	iconIDRadio             IconID = "radio"
	iconIDTrash             IconID = "trash"
	iconIDThumb             IconID = "thumb"
	iconIDComment           IconID = "comment"
	iconIDPlus              IconID = "plus"
	iconIDCheck             IconID = "check"
	iconIDX                 IconID = "x"
	iconIDMore              IconID = "more"
	iconIDExpand            IconID = "expand"
	iconIDMini              IconID = "mini"
	iconIDTaskbarPlayer     IconID = "taskbarPlayer"
	iconIDSidebar           IconID = "sidebar"
	iconIDShrink            IconID = "shrink"
	iconIDFullScreen        IconID = "fullScreen"
	iconIDMinus             IconID = "minus"
	iconIDExitFullScreen    IconID = "exitFullScreen"
	iconIDUpDown            IconID = "upDown"
	iconIDSettings          IconID = "settings"
	iconIDSignOut           IconID = "signOut"
	iconIDComputer          IconID = "computer"
	iconIDPhone             IconID = "phone"
	iconIDTablet            IconID = "tablet"
	iconIDSpeaker           IconID = "speaker"
	iconIDTV                IconID = "tv"
	iconIDCoverMode         IconID = "coverMode"
	iconIDTurntableMode     IconID = "turntableMode"
	iconIDCassetteMode      IconID = "cassetteMode"
	iconIDRecordMode        IconID = "recordMode"
	iconIDDiscMode          IconID = "discMode"
	iconIDCopy              IconID = "copy"
	iconIDLink              IconID = "link"
	iconIDMoveUp            IconID = "moveUp"
	iconIDMoveDown          IconID = "moveDown"
	iconIDEdit              IconID = "edit"
	iconIDSpectrum          IconID = "spectrum"
	iconIDSidebarArrowLeft  IconID = "sidebarArrowLeft"
	iconIDSidebarArrowRight IconID = "sidebarArrowRight"
	iconIDSidebarRecentDown IconID = "sidebarRecentDown"
	iconIDSidebarRecentUp   IconID = "sidebarRecentUp"
	iconIDSleepTimer        IconID = "sleepTimer"
	iconIDArtistWebsite     IconID = "artistWebsite"
	iconIDListeningConsole  IconID = "listeningConsole"
	iconIDOpenNowPlaying    IconID = "openNowPlaying"
	iconIDLyricQuote        IconID = "lyricQuote"
	iconIDDeepGlassMode     IconID = "deepGlassMode"
	iconIDPrismMode         IconID = "prismMode"
	iconIDSleeveMode        IconID = "sleeveMode"
	iconIDEtchedDeck        IconID = "etchedDeck"
	iconIDFolder            IconID = "folder"
	iconIDSparkleSettings   IconID = "sparkleSettings"
	iconIDTuneSettings      IconID = "tuneSettings"
	iconIDDatabaseSettings  IconID = "databaseSettings"
	iconIDInfoSettings      IconID = "infoSettings"
	iconIDKeyboardSettings  IconID = "keyboardSettings"
	iconIDTrackMoment       IconID = "trackMoment"
	iconIDMaterialDeck      IconID = "materialDeck"
	iconIDPlayingIndicator  IconID = "playingIndicator"
	iconIDResizeGrip        IconID = "resizeGrip"
	iconIDReorderGrip       IconID = "reorderGrip"
)

var (
	// App-painted affordances have stable IDs too. The resize nib keeps
	// its prior horizontal silhouette; reorder has six tactile dots.
	iconPlayingIndicator = fillIcon(`<path d="M3 9h3v6H3zM8 5h3v14H8zM13 2h3v20h-3zM18 7h3v10h-3z"/>`)
	iconResizeGrip       = fillIcon(`<rect x="2" y="10" width="20" height="4" rx="2"/>`)
	iconReorderGrip      = strokeIcon(`<path d="M9 5h.01M15 5h.01M9 12h.01M15 12h.01M9 19h.01M15 19h.01" stroke-width="3" stroke-linecap="round"/>`)
)

// Order is intentional: it supplies a deterministic all-icons contact
// sheet and coverage denominator. Brand marks, album images, and system
// controls are not registry entries; there is no pack override for them.
type iconDefinition struct {
	id   IconID
	mark *ui.SVG
}

var iconRegistry = [...]iconDefinition{
	{iconIDPlay, iconPlay},
	{iconIDPause, iconPause},
	{iconIDNext, iconNext},
	{iconIDPrev, iconPrev},
	{iconIDSmartShuffle, iconSmartShuffle},
	{iconIDShuffle, iconShuffle},
	{iconIDRepeat, iconRepeat},
	{iconIDRepeat1, iconRepeat1},
	{iconIDVolume, iconVolume},
	{iconIDVolumeLow, iconVolumeLow},
	{iconIDMute, iconMute},
	{iconIDSearch, iconSearch},
	{iconIDSort, iconSort},
	{iconIDHome, iconHome},
	{iconIDDaily, iconDaily},
	{iconIDCharts, iconCharts},
	{iconIDQueue, iconQueue},
	{iconIDDevice, iconDevice},
	{iconIDLyrics, iconLyrics},
	{iconIDDesk, iconDesk},
	{iconIDLock, iconLock},
	{iconIDUnlock, iconUnlock},
	{iconIDDown, iconDown},
	{iconIDBack, iconBack},
	{iconIDForward, iconForward},
	{iconIDNote, iconNote},
	{iconIDHeart, iconHeart},
	{iconIDHeartFill, iconHeartFill},
	{iconIDUser, iconUser},
	{iconIDListen, iconListen},
	{iconIDStop, iconStop},
	{iconIDHeadset, iconHeadset},
	{iconIDBrowse, iconBrowse},
	{iconIDRecent, iconRecent},
	{iconIDRadio, iconRadio},
	{iconIDTrash, iconTrash},
	{iconIDThumb, iconThumb},
	{iconIDComment, iconComment},
	{iconIDPlus, iconPlus},
	{iconIDCheck, iconCheck},
	{iconIDX, iconX},
	{iconIDMore, iconMore},
	{iconIDExpand, iconExpand},
	{iconIDMini, iconMini},
	{iconIDTaskbarPlayer, iconTaskbarPlayer},
	{iconIDSidebar, iconSidebar},
	{iconIDShrink, iconShrink},
	{iconIDFullScreen, iconFullScreen},
	{iconIDMinus, iconMinus},
	{iconIDExitFullScreen, iconExitFullScreen},
	{iconIDUpDown, iconUpDown},
	{iconIDSettings, iconSettings},
	{iconIDSignOut, iconSignOut},
	{iconIDComputer, iconComputer},
	{iconIDPhone, iconPhone},
	{iconIDTablet, iconTablet},
	{iconIDSpeaker, iconSpeaker},
	{iconIDTV, iconTV},
	{iconIDCoverMode, iconCoverMode},
	{iconIDTurntableMode, iconTurntableMode},
	{iconIDCassetteMode, iconCassetteMode},
	{iconIDRecordMode, iconRecordMode},
	{iconIDDiscMode, iconDiscMode},
	{iconIDCopy, iconCopy},
	{iconIDLink, iconLink},
	{iconIDMoveUp, iconMoveUp},
	{iconIDMoveDown, iconMoveDown},
	{iconIDEdit, iconEdit},
	{iconIDSpectrum, iconSpectrum},
	{iconIDSidebarArrowLeft, sidebarArrowLeft},
	{iconIDSidebarArrowRight, sidebarArrowRight},
	{iconIDSidebarRecentDown, sidebarRecentDown},
	{iconIDSidebarRecentUp, sidebarRecentUp},
	{iconIDSleepTimer, sleepTimerIcon},
	{iconIDArtistWebsite, artistWebsiteIcon},
	{iconIDListeningConsole, matrixRoutingIcon},
	{iconIDOpenNowPlaying, matrixTransportIcon},
	{iconIDLyricQuote, lyricQuoteIcon},
	{iconIDDeepGlassMode, iconDeepGlassMode},
	{iconIDPrismMode, iconPrismMode},
	{iconIDSleeveMode, iconSleeveMode},
	{iconIDEtchedDeck, iconEtchedDeck},
	{iconIDFolder, folderIcon},
	{iconIDSparkleSettings, iconSparkleSettings},
	{iconIDTuneSettings, iconTuneSettings},
	{iconIDDatabaseSettings, iconDatabaseSettings},
	{iconIDInfoSettings, iconInfoSettings},
	{iconIDKeyboardSettings, iconKeyboardSettings},
	{iconIDTrackMoment, trackMomentIcon},
	{iconIDMaterialDeck, iconMaterialDeck},
	{iconIDPlayingIndicator, iconPlayingIndicator},
	{iconIDResizeGrip, iconResizeGrip},
	{iconIDReorderGrip, iconReorderGrip},
}

var (
	iconDefaultsByID = func() map[IconID]*ui.SVG {
		m := make(map[IconID]*ui.SVG, len(iconRegistry))
		for _, d := range iconRegistry {
			m[d.id] = d.mark
		}
		return m
	}()
	iconIDsBySVG = func() map[*ui.SVG]IconID {
		m := make(map[*ui.SVG]IconID, len(iconRegistry)+7)
		for _, d := range iconRegistry {
			m[d.mark] = d.id
		}
		// Theme drawings are alternate default artwork, not extra pack
		// obligations. The real Console and Now Playing actions above
		// are independent, even when a theme also uses their outlines.
		m[deckPlay], m[deckPause], m[deckPrev], m[deckNext] = iconIDPlay, iconIDPause, iconIDPrev, iconIDNext
		m[matrixSearchIcon], m[matrixFolderIcon], m[matrixSettingsIcon] = iconIDSearch, iconIDFolder, iconIDSettings
		return m
	}()
	appIconExtras = make(map[string]map[IconID]*ui.SVG)
)

func iconIDForSVG(mark *ui.SVG) (IconID, bool) {
	id, ok := iconIDsBySVG[mark]
	return id, ok
}

func effectiveIconPack(s *settings) string {
	if s == nil {
		return ""
	}
	if s.IconPack == "" && s.AppTheme == dotMatrixTheme {
		return dotMatrixTheme
	}
	return s.IconPack
}

// Called only from pack source init functions. It is not a plugin hook:
// selected packs do not mutate global asset tables or parse icons at runtime.
func registerAppIconExtras(pack string, symbols map[IconID]*ui.SVG) {
	if pack == "" || appIconExtras[pack] != nil {
		panic("invalid or duplicate app icon pack extensions: " + pack)
	}
	for id, mark := range symbols {
		if iconDefaultsByID[id] == nil || mark == nil || mark == iconDefaultsByID[id] {
			panic("invalid app icon override: " + pack + "/" + string(id))
		}
	}
	appIconExtras[pack] = symbols
}

// tiny selects a readability fallback in physically tiny controls. Native
// consumers need image.Image for their own PNG encoding; painted views use
// the same cell's cached toolkit bitmap, never encode or decode per frame.
type iconUse struct{ highContrast, tiny, native bool }

type iconFallback uint8

const (
	iconNoFallback iconFallback = iota
	iconFallbackDefault
	iconFallbackUnmapped
	iconFallbackContrast
	iconFallbackTiny
	iconFallbackAsset
	iconFallbackUnregistered
)

type iconResolution struct {
	svg      *ui.SVG
	bitmap   *ui.Bitmap
	raster   image.Image
	fallback iconFallback
}

func iconVectorVariant(pack string, id IconID) *ui.SVG {
	if mark := appIconExtras[pack][id]; mark != nil {
		return mark
	}
	return vectorIconPack(pack)[iconDefaultsByID[id]]
}

func resolveAppIcon(pack string, id IconID, use iconUse) iconResolution {
	mark := iconDefaultsByID[id]
	v := iconResolution{svg: mark, fallback: iconFallbackDefault}
	if mark == nil {
		v.fallback = iconFallbackUnregistered
		return v
	}
	if pack == "" {
		return v
	}
	if pack == photographicIconPack {
		// High Contrast must never depend on the material color of a PNG.
		if use.highContrast {
			v.fallback = iconFallbackContrast
			return v
		}
		if use.tiny {
			v.fallback = iconFallbackTiny
			return v
		}
		i, ok := photoTiles[mark]
		if !ok {
			v.fallback = iconFallbackUnmapped
			return v
		}
		if use.native {
			if raster := nativePhotoIconImage(i); raster != nil {
				return iconResolution{raster: raster}
			}
		} else if tiles := photoIconBitmaps(); tiles != nil {
			if bitmap := tiles[i]; bitmap != nil {
				return iconResolution{bitmap: bitmap}
			}
		}
		v.fallback = iconFallbackAsset
		return v
	}
	if alt := iconVectorVariant(pack, id); alt != nil {
		return iconResolution{svg: alt}
	}
	v.fallback = iconFallbackUnmapped
	return v
}
