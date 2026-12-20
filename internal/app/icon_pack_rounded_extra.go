package app

import "github.com/egoist/mygo/ui"

// Extend the original 25 Rounded marks without changing them. The added
// drawings use soft filled shells or broad, round-ended ribbons: one ink,
// generous open space, and no bevels, texture, or photographic shading.
func roundedMold(path string) *ui.SVG {
	return fillIcon(`<path fill-rule="evenodd" d="` + path + `"/>`)
}

func roundedRibbon(paths string) *ui.SVG {
	return strokeIcon(`<g stroke-width="2.75">` + paths + `</g>`)
}

var roundedExtraGlyphs = map[IconID]*ui.SVG{
	// Transport states and navigation keep the original Rounded visual weight.
	iconIDSmartShuffle:      roundedRibbon(`<path d="M3.5 18h2.3c3.1 0 4.5-2.7 6.1-5.3M3.5 6h2.3c1.9 0 3 1 4.2 2.5m4.2 6.5c1 1.8 2.1 3 4 3H21m-3-3 3 3-3 3"/><g fill="currentColor" stroke="none"><path d="M17.5 2c.65 0 .94 1.9 1.56 2.52C19.68 5.14 21.6 5.42 21.6 6.1S19.68 7.07 19.06 7.7c-.62.62-.91 2.5-1.56 2.5-.67 0-.94-1.88-1.56-2.5-.63-.63-2.54-.92-2.54-1.6s1.91-.96 2.54-1.58C16.56 3.9 16.83 2 17.5 2Z"/></g>`),
	iconIDShuffle:           roundedRibbon(`<path d="M3.5 17.5h2.1c4.8 0 6-11 10.9-11H21m-3.5-3.2L21 6.5l-3.5 3.3M3.5 6.5h2.1c1.9 0 3.2 1.5 4.2 3.1m4.3 5.2c.8 1.5 2 2.7 3.7 2.7H21m-3.5-3.3 3.5 3.3-3.5 3.3"/>`),
	iconIDRepeat:            roundedRibbon(`<path d="M3.8 10.3C3.8 8 5.5 6.4 8 6.4h12.1m-3.2-3.2 3.2 3.2-3.2 3.2M20.2 13.7c0 2.3-1.7 3.9-4.2 3.9H3.9m3.2-3.2-3.2 3.2 3.2 3.2"/>`),
	iconIDRepeat1:           roundedRibbon(`<path d="M3.8 10.3C3.8 8 5.5 6.4 8 6.4h12.1m-3.2-3.2 3.2 3.2-3.2 3.2M20.2 13.7c0 2.3-1.7 3.9-4.2 3.9H3.9m3.2-3.2-3.2 3.2 3.2 3.2m3.5-9.6 1.5-1v4.7" stroke-width="2.45"/>`),
	iconIDVolumeLow:         fillIcon(`<path d="M3.4 8.3h3.2l4.7-3.8c1-.8 2.3-.1 2.3 1.1v12.8c0 1.2-1.3 1.9-2.3 1.1l-4.7-3.8H3.4c-.9 0-1.5-.6-1.5-1.5V9.8c0-.9.6-1.5 1.5-1.5Z"/><path d="M17 8.3c.4-.5 1.3-.6 1.8-.2a5 5 0 0 1 0 7.8c-.5.4-1.4.3-1.8-.2-.4-.5-.3-1.2.2-1.7a2.6 2.6 0 0 0 0-4c-.5-.5-.6-1.2-.2-1.7Z"/>`),
	iconIDMute:              fillIcon(`<path d="M3.4 8.3h3.2l4.7-3.8c1-.8 2.3-.1 2.3 1.1v12.8c0 1.2-1.3 1.9-2.3 1.1l-4.7-3.8H3.4c-.9 0-1.5-.6-1.5-1.5V9.8c0-.9.6-1.5 1.5-1.5Z"/><path fill="none" stroke="currentColor" stroke-width="2.35" stroke-linecap="round" d="m17.3 9.7 4.6 4.6m0-4.6-4.6 4.6"/>`),
	iconIDSort:              fillIcon(`<rect x="3" y="5" width="12" height="3" rx="1.5"/><rect x="3" y="10.5" width="10" height="3" rx="1.5"/><rect x="3" y="16" width="6.5" height="3" rx="1.5"/><path fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" d="M18 10v9m-3-3 3 3 3-3"/>`),
	iconIDLock:              roundedMold(`M7 10V7.5a5 5 0 0 1 10 0V10a3.5 3.5 0 0 1 3.5 3.5v4A3.5 3.5 0 0 1 17 21H7a3.5 3.5 0 0 1-3.5-3.5v-4A3.5 3.5 0 0 1 7 10Zm2.7 0h4.6V7.5a2.3 2.3 0 0 0-4.6 0Zm2.3 3a1.7 1.7 0 0 0-.9 3.15v1.2a.9.9 0 0 0 1.8 0v-1.2A1.7 1.7 0 0 0 12 13Z`),
	iconIDUnlock:            roundedMold(`M7 10V7.6a5.1 5.1 0 0 1 9.8-2 1.35 1.35 0 0 1-2.5 1 2.4 2.4 0 0 0-4.6 1v2.4H17a3.5 3.5 0 0 1 3.5 3.5v4A3.5 3.5 0 0 1 17 21H7a3.5 3.5 0 0 1-3.5-3.5v-4A3.5 3.5 0 0 1 7 10Zm5 3a1.7 1.7 0 0 0-.9 3.15v1.2a.9.9 0 0 0 1.8 0v-1.2A1.7 1.7 0 0 0 12 13Z`),
	iconIDDown:              roundedRibbon(`<path d="m5.5 9.4 5.2 5.2c.72.72 1.88.72 2.6 0l5.2-5.2" stroke-width="3.1"/>`),
	iconIDBack:              roundedRibbon(`<path d="m14.7 5.6-5.3 5.2a1.7 1.7 0 0 0 0 2.4l5.3 5.2" stroke-width="3.1"/>`),
	iconIDForward:           roundedRibbon(`<path d="m9.3 5.6 5.3 5.2a1.7 1.7 0 0 1 0 2.4l-5.3 5.2" stroke-width="3.1"/>`),
	iconIDNote:              fillIcon(`<ellipse cx="7.5" cy="17.4" rx="4" ry="3.1"/><ellipse cx="17.1" cy="15.1" rx="4" ry="3.1"/><path d="M9 6.1c0-.73.47-1.36 1.16-1.53l9-2.2c.97-.24 1.94.48 1.94 1.48v11.2H18.5V7.8L11.6 9.5V17H9Z"/>`),
	iconIDListen:            fillIcon(`<rect x="2.5" y="9.5" width="3.2" height="5" rx="1.6"/><rect x="7.7" y="6.5" width="3.2" height="11" rx="1.6"/><rect x="12.9" y="3.5" width="3.2" height="17" rx="1.6"/><rect x="18.1" y="8" width="3.2" height="8" rx="1.6"/>`),
	iconIDStop:              fillIcon(`<rect x="4.3" y="4.3" width="15.4" height="15.4" rx="4.3"/>`),
	iconIDHeadset:           roundedRibbon(`<path d="M4.6 15.6v-3.8a7.4 7.4 0 0 1 14.8 0v3.8"/><g stroke="none" fill="currentColor"><rect x="3.2" y="12.6" width="5.6" height="8.1" rx="2.7"/><rect x="15.2" y="12.6" width="5.6" height="8.1" rx="2.7"/></g>`),

	// Actions, window controls, and devices retain large optical landmarks.
	iconIDRadio:             roundedRibbon(`<path d="M7.7 8.2a5.9 5.9 0 0 0 0 7.6m8.6-7.6a5.9 5.9 0 0 1 0 7.6M4.5 5.5a10 10 0 0 0 0 13m15-13a10 10 0 0 1 0 13" stroke-width="2.05"/><circle cx="12" cy="12" r="2.2" fill="currentColor" stroke="none"/>`),
	iconIDTrash:             roundedMold(`M7.5 5.5v-.7A2.8 2.8 0 0 1 10.3 2h3.4a2.8 2.8 0 0 1 2.8 2.8v.7h3.2a1.4 1.4 0 0 1 0 2.8h-.9l-.7 10.2a3.4 3.4 0 0 1-3.4 3.2H9.3a3.4 3.4 0 0 1-3.4-3.2L5.2 8.3h-.9a1.4 1.4 0 0 1 0-2.8Zm2.5 0h4v-.7c0-.2-.1-.3-.3-.3h-3.4c-.2 0-.3.1-.3.3Zm-.5 5.5a1 1 0 0 0-1 1l.36 5.6a1 1 0 0 0 2 0l-.36-5.6a1 1 0 0 0-1-1Zm5 0a1 1 0 0 0-1 1l-.36 5.6a1 1 0 0 0 2 0l.36-5.6a1 1 0 0 0-1-1Z`),
	iconIDThumb:             fillIcon(`<rect x="2.5" y="10" width="4.2" height="10.3" rx="2"/><path d="M8.1 10.5c2-1.6 2.9-3.7 3.5-6.1.3-1.1 1.1-1.7 2-1.6 1.3.15 2.3 1.2 2.3 2.8 0 1-.2 2.5-.5 3.9h3.2a3 3 0 0 1 2.9 3.8l-1.2 4.6a3.4 3.4 0 0 1-3.3 2.6h-6.1c-1.5 0-2.8-.7-2.8-2.1Z"/>`),
	iconIDComment:           roundedMold(`M12 3.9c5.35 0 9.3 3.15 9.3 7.9s-3.95 8.1-9.3 8.1c-1 0-2-.12-2.9-.35l-4.2 1.45c-.8.28-1.5-.42-1.3-1.2l.8-3.15a7.5 7.5 0 0 1-1.7-4.85c0-4.75 4-7.9 9.3-7.9ZM8 10.7a1.2 1.2 0 1 0 0 2.4 1.2 1.2 0 1 0 0-2.4ZM12 10.7a1.2 1.2 0 1 0 0 2.4 1.2 1.2 0 1 0 0-2.4ZM16 10.7a1.2 1.2 0 1 0 0 2.4 1.2 1.2 0 1 0 0-2.4Z`),
	iconIDCheck:             roundedRibbon(`<path d="m5 12.5 4.1 4.1c.57.57 1.5.57 2.1 0l7.8-8.3" stroke-width="3.15"/>`),
	iconIDX:                 roundedRibbon(`<path d="m6.8 6.8 10.4 10.4m0-10.4L6.8 17.2" stroke-width="3.05"/>`),
	iconIDExpand:            roundedRibbon(`<path d="M15.2 4h3.3A1.5 1.5 0 0 1 20 5.5v3.3m0-4.8-5.7 5.7M8.8 20H5.5A1.5 1.5 0 0 1 4 18.5v-3.3m0 4.8 5.7-5.7"/>`),
	iconIDTaskbarPlayer:     roundedMold(`M6 4.9h12a4 4 0 0 1 4 4V15a4 4 0 0 1-4 4H6a4 4 0 0 1-4-4V8.9a4 4 0 0 1 4-4Zm-.8 8.8v1.6a.95.95 0 0 0 1.9 0v-1.6a.95.95 0 0 0-1.9 0Zm3.9-2.4v4a.95.95 0 0 0 1.9 0v-4a.95.95 0 0 0-1.9 0Zm3.9-1.6v5.6a.95.95 0 0 0 1.9 0V9.7a.95.95 0 0 0-1.9 0Zm3.9 3.1v2.5a.95.95 0 0 0 1.9 0v-2.5a.95.95 0 0 0-1.9 0Z`),
	iconIDShrink:            roundedRibbon(`<path d="M14.4 5.3v2.9c0 .78.62 1.4 1.4 1.4h2.9M14.4 9.6 20 4M9.6 18.7v-2.9c0-.78-.62-1.4-1.4-1.4H5.3m4.3 0L4 20"/>`),
	iconIDMinus:             fillIcon(`<rect x="3" y="10.25" width="18" height="3.5" rx="1.75"/>`),
	iconIDExitFullScreen:    roundedRibbon(`<path d="M4 8.5h3A1.5 1.5 0 0 0 8.5 7V4m7 0v3A1.5 1.5 0 0 0 17 8.5h3M4 15.5h3A1.5 1.5 0 0 1 8.5 17v3m7 0v-3a1.5 1.5 0 0 1 1.5-1.5h3" stroke-width="3"/>`),
	iconIDUpDown:            roundedRibbon(`<path d="m7.4 8.7 3.5-3.5c.6-.6 1.6-.6 2.2 0l3.5 3.5m-9.2 6.6 3.5 3.5c.6.6 1.6.6 2.2 0l3.5-3.5"/>`),
	iconIDSignOut:           roundedRibbon(`<path d="M9 4.4H6.5a2.6 2.6 0 0 0-2.6 2.6v10a2.6 2.6 0 0 0 2.6 2.6H9m2-7.6h9.2m-3.5-3.5 3.5 3.5-3.5 3.5"/>`),
	iconIDComputer:          fillIcon(`<path fill-rule="evenodd" d="M6.5 3.2h11a3.5 3.5 0 0 1 3.5 3.5v7.5a3.5 3.5 0 0 1-3.5 3.5h-11A3.5 3.5 0 0 1 3 14.2V6.7a3.5 3.5 0 0 1 3.5-3.5Zm0 2.8a.7.7 0 0 0-.7.7v7.5c0 .4.3.7.7.7h11a.7.7 0 0 0 .7-.7V6.7a.7.7 0 0 0-.7-.7Z"/><rect x="2.4" y="19.1" width="19.2" height="2.8" rx="1.4"/>`),
	iconIDPhone:             roundedMold(`M9 2.2h6a4 4 0 0 1 4 4v11.6a4 4 0 0 1-4 4H9a4 4 0 0 1-4-4V6.2a4 4 0 0 1 4-4Zm-.9 4.3v9.8h7.8V6.5Zm2.4 12.5a.9.9 0 0 0 .9.9h1.2a.9.9 0 0 0 0-1.8h-1.2a.9.9 0 0 0-.9.9Z`),
	iconIDTablet:            roundedMold(`M7.2 3.3h9.6A4.2 4.2 0 0 1 21 7.5v9a4.2 4.2 0 0 1-4.2 4.2H7.2A4.2 4.2 0 0 1 3 16.5v-9a4.2 4.2 0 0 1 4.2-4.2ZM6 7.4v8h12v-8Zm4.7 10.8a.9.9 0 0 0 .9.9h.8a.9.9 0 0 0 0-1.8h-.8a.9.9 0 0 0-.9.9Z`),
	iconIDSpeaker:           roundedMold(`M9 2.3h6a4.2 4.2 0 0 1 4.2 4.2v11a4.2 4.2 0 0 1-4.2 4.2H9a4.2 4.2 0 0 1-4.2-4.2v-11A4.2 4.2 0 0 1 9 2.3Zm3 3.1a1.45 1.45 0 1 0 0 2.9 1.45 1.45 0 0 0 0-2.9Zm0 5.2a4 4 0 1 0 0 8 4 4 0 0 0 0-8Zm0 2a2 2 0 1 1 0 4 2 2 0 0 1 0-4Z`),
	iconIDTV:                fillIcon(`<path fill-rule="evenodd" d="M6.8 4.2h10.4A4.8 4.8 0 0 1 22 9v4.2a4.8 4.8 0 0 1-4.8 4.8H6.8A4.8 4.8 0 0 1 2 13.2V9a4.8 4.8 0 0 1 4.8-4.8Zm0 2.8a2 2 0 0 0-2 2v4.2a2 2 0 0 0 2 2h10.4a2 2 0 0 0 2-2V9a2 2 0 0 0-2-2Z"/><path d="M7 16h3.2L8 21H5.1Zm6.8 0H17l1.9 5H16Z"/>`),

	// Media modes use distinct apertures rather than a repeated player badge.
	iconIDCoverMode:         roundedMold(`M7 3h10a4 4 0 0 1 4 4v10a4 4 0 0 1-4 4H7a4 4 0 0 1-4-4V7a4 4 0 0 1 4-4Zm1.9 3.6a1.8 1.8 0 1 0 0 3.6 1.8 1.8 0 0 0 0-3.6ZM6.1 16.3a.8.8 0 0 0 .65 1.3h10.5a.8.8 0 0 0 .65-1.3l-2.6-3.7a.8.8 0 0 0-1.3 0l-2.3 3.0-1.5-1.4a.8.8 0 0 0-1.1.04Z`),
	iconIDTurntableMode:     roundedMold(`M6.8 4h10.4A4.8 4.8 0 0 1 22 8.8v6.4a4.8 4.8 0 0 1-4.8 4.8H6.8A4.8 4.8 0 0 1 2 15.2V8.8A4.8 4.8 0 0 1 6.8 4Zm2.9 2.9a5.1 5.1 0 1 0 0 10.2 5.1 5.1 0 0 0 0-10.2Zm0 3.5a1.6 1.6 0 1 1 0 3.2 1.6 1.6 0 0 1 0-3.2Zm8-2a1 1 0 0 0-1 1v3.4l-1.2 1.9a1 1 0 0 0 1.7 1.1l1.5-2.4v-4a1 1 0 0 0-1-1Z`),
	iconIDCassetteMode:      roundedMold(`M6 5h12a4 4 0 0 1 4 4v6a4 4 0 0 1-4 4H6a4 4 0 0 1-4-4V9a4 4 0 0 1 4-4Zm1.6 2.8a2.3 2.3 0 0 0 0 4.6h8.8a2.3 2.3 0 0 0 0-4.6Zm.9 1.2a1.1 1.1 0 1 1 0 2.2 1.1 1.1 0 0 1 0-2.2Zm7 0a1.1 1.1 0 1 1 0 2.2 1.1 1.1 0 0 1 0-2.2ZM8 15 6.8 17h10.4L16 15Z`),
	iconIDRecordMode:        roundedMold(`M12 2.5a9.5 9.5 0 1 1 0 19 9.5 9.5 0 0 1 0-19Zm0 6.5a3 3 0 1 0 0 6 3 3 0 0 0 0-6Zm0-3.7a6.7 6.7 0 0 0-6.7 6.7h1.55a5.15 5.15 0 0 1 5.15-5.15Zm5.15 6.7A5.15 5.15 0 0 1 12 17.15v1.55a6.7 6.7 0 0 0 6.7-6.7Z`),
	iconIDDiscMode:          roundedMold(`M12 2.5a9.5 9.5 0 1 1 0 19 9.5 9.5 0 0 1 0-19Zm0 6.9a2.6 2.6 0 1 0 0 5.2 2.6 2.6 0 0 0 0-5.2Zm4.15-3.8-2.1 2.4 2 1.9 2.4-2.1a6.3 6.3 0 0 0-2.3-2.2ZM7.85 18.4l2.1-2.4-2-1.9-2.4 2.1a6.3 6.3 0 0 0 2.3 2.2Z`),
	iconIDCopy:              roundedRibbon(`<rect x="8.2" y="8.2" width="11.9" height="11.9" rx="3"/><path d="M15.1 5a2.5 2.5 0 0 0-2.2-1.35H7a3.4 3.4 0 0 0-3.4 3.4v5.9A2.5 2.5 0 0 0 5 15.2"/>`),
	iconIDLink:              roundedRibbon(`<path d="m9.5 14.5 5-5m1.5 3.8 2.75-2.75a4.2 4.2 0 0 0-5.94-5.94l-2.75 2.75m-2.1 3.3-2.75 2.75a4.2 4.2 0 0 0 5.94 5.94l2.75-2.75" stroke-width="2.6"/>`),
	iconIDMoveUp:            roundedRibbon(`<path d="M12 19.4V5m-5.4 5.2 4.5-4.5c.5-.5 1.3-.5 1.8 0l4.5 4.5"/>`),
	iconIDMoveDown:          roundedRibbon(`<path d="M12 4.6V19m-5.4-5.2 4.5 4.5c.5.5 1.3.5 1.8 0l4.5-4.5"/>`),
	iconIDEdit:              roundedMold(`M4.1 15.5 15.5 4.1a3 3 0 0 1 4.2 0l.2.2a3 3 0 0 1 0 4.2L8.5 19.9c-.35.35-.8.55-1.3.6l-3.55.34a.8.8 0 0 1-.88-.88l.34-3.55c.05-.35.16-.62.99-.91Zm10-9.2 3.6 3.6 1.3-1.3-3.6-3.6Z`),
	iconIDSidebarArrowLeft:  roundedMold(`M6.2 3.7h11.6a4.2 4.2 0 0 1 4.2 4.2v8.2a4.2 4.2 0 0 1-4.2 4.2H6.2A4.2 4.2 0 0 1 2 16.1V7.9a4.2 4.2 0 0 1 4.2-4.2Zm.1 2.8a1.2 1.2 0 0 0-1.2 1.2v8.6a1.2 1.2 0 0 0 1.2 1.2h2V6.5Zm8.2 1.8-3.1 2.9a1 1 0 0 0 0 1.6l3.1 2.9a1.05 1.05 0 1 0 1.45-1.52L13.8 12l2.15-2.16a1.05 1.05 0 1 0-1.45-1.54Z`),

	// Physical directions, panel entry points, and surface choices.
	iconIDSidebarArrowRight: fillIcon(`<g transform="translate(24 0) scale(-1 1)"><path fill-rule="evenodd" d="M6.2 3.7h11.6a4.2 4.2 0 0 1 4.2 4.2v8.2a4.2 4.2 0 0 1-4.2 4.2H6.2A4.2 4.2 0 0 1 2 16.1V7.9a4.2 4.2 0 0 1 4.2-4.2Zm.1 2.8a1.2 1.2 0 0 0-1.2 1.2v8.6a1.2 1.2 0 0 0 1.2 1.2h2V6.5Zm8.2 1.8-3.1 2.9a1 1 0 0 0 0 1.6l3.1 2.9a1.05 1.05 0 1 0 1.45-1.52L13.8 12l2.15-2.16a1.05 1.05 0 1 0-1.45-1.54Z"/></g>`),
	iconIDSidebarRecentDown: roundedRibbon(`<path d="m6.9 10.6 4.1 4.1a1.4 1.4 0 0 0 2 0l4.1-4.1" stroke-width="3.15"/><rect x="9.3" y="5.7" width="5.4" height="2.4" rx="1.2" fill="currentColor" stroke="none"/>`),
	iconIDSidebarRecentUp:   roundedRibbon(`<path d="m6.9 13.4 4.1-4.1a1.4 1.4 0 0 1 2 0l4.1 4.1" stroke-width="3.15"/><rect x="9.3" y="15.9" width="5.4" height="2.4" rx="1.2" fill="currentColor" stroke="none"/>`),
	iconIDSleepTimer:        roundedMold(`M10 2h4a1.3 1.3 0 1 1 0 2.6h-4A1.3 1.3 0 0 1 10 2Zm2 4.1a7.9 7.9 0 1 1 0 15.8 7.9 7.9 0 0 1 0-15.8Zm.1 3.3a1.1 1.1 0 0 0-1.1 1.1v3.8l3 2.1a1.1 1.1 0 1 0 1.25-1.8l-2.05-1.43V10.5a1.1 1.1 0 0 0-1.1-1.1ZM18.3 5.2a1.2 1.2 0 0 1 1.7 0l1 1a1.2 1.2 0 0 1-1.7 1.7l-1-1a1.2 1.2 0 0 1 0-1.7Z`),
	iconIDArtistWebsite:     roundedRibbon(`<circle cx="12" cy="12" r="8.2"/><path d="M4.3 12h15.4M12 3.8c-2.2 1.85-3.25 4.9-3.25 8.2s1.05 6.35 3.25 8.2c2.2-1.85 3.25-4.9 3.25-8.2S14.2 5.65 12 3.8Z" stroke-width="2"/>`),
	iconIDListeningConsole:  roundedMold(`M6.3 3.8h11.4a4 4 0 0 1 4 4v8.4a4 4 0 0 1-4 4H6.3a4 4 0 0 1-4-4V7.8a4 4 0 0 1 4-4ZM6 6.8a.9.9 0 0 0-.9.9v2a.9.9 0 0 0 .9.9h11.9a.9.9 0 0 0 .9-.9v-2a.9.9 0 0 0-.9-.9Zm.2 6.4a1.9 1.9 0 1 0 0 3.8 1.9 1.9 0 0 0 0-3.8Zm5.8 0a1.9 1.9 0 1 0 0 3.8 1.9 1.9 0 0 0 0-3.8Zm5.8 0a1.9 1.9 0 1 0 0 3.8 1.9 1.9 0 0 0 0-3.8Z`),
	iconIDOpenNowPlaying:    roundedMold(`M6.4 4h11.2A4.4 4.4 0 0 1 22 8.4v7.2a4.4 4.4 0 0 1-4.4 4.4H6.4A4.4 4.4 0 0 1 2 15.6V8.4A4.4 4.4 0 0 1 6.4 4Zm1.9 4.2v7.6c0 .7.8 1.12 1.35.74l5.3-3.8a.9.9 0 0 0 0-1.48l-5.3-3.8c-.55-.38-1.35.04-1.35.74Zm9 .25v7.1a.9.9 0 0 0 1.8 0v-7.1a.9.9 0 0 0-1.8 0Z`),
	iconIDLyricQuote:        roundedMold(`M7 3.7h10A4.7 4.7 0 0 1 21.7 8.4v7.2a4.7 4.7 0 0 1-4.7 4.7H7a4.7 4.7 0 0 1-4.7-4.7V8.4A4.7 4.7 0 0 1 7 3.7Zm.9 4.7a1 1 0 0 0-1 1v2.5c0 .55.45 1 1 1h1.3l-.9 1.9a.75.75 0 0 0 1.4.52l1.3-2.7c.08-.2.1-.35.1-.62V9.4a1 1 0 0 0-1-1Zm6 0a1 1 0 0 0-1 1v2.5c0 .55.45 1 1 1h1.3l-.9 1.9a.75.75 0 0 0 1.4.52l1.3-2.7c.08-.2.1-.35.1-.62V9.4a1 1 0 0 0-1-1Z`),
	iconIDDeepGlassMode:     roundedRibbon(`<rect x="3.2" y="5.1" width="13.7" height="14.1" rx="4" stroke-width="2.35"/><path d="M15.8 3.8h1.7a3.9 3.9 0 0 1 3.9 3.9v6a3.9 3.9 0 0 1-2.2 3.5M7.3 12.7l4.2-4.1m-2.4 7.4 3.8-3.7" stroke-width="2.25"/>`),
	iconIDPrismMode:         roundedRibbon(`<path d="M10.45 5.4a1.8 1.8 0 0 1 3.1 0l6.58 11a1.8 1.8 0 0 1-1.55 2.72H5.42a1.8 1.8 0 0 1-1.55-2.72Z"/><path d="m8.1 15.5 3.1-3.2 4.7 2.8" stroke-width="2.2"/>`),
	iconIDSleeveMode:        roundedRibbon(`<path d="M6.8 4.2h8.9a3 3 0 0 1 3 3v2.1M6.8 4.2a3 3 0 0 0-3 3v9.6a3 3 0 0 0 3 3h7a3 3 0 0 0 3-3V9.3H9.1a2.3 2.3 0 0 0-2.3 2.3v1.9"/><path d="M19.2 11.6a3 3 0 0 1 .3 5.5" stroke-width="2.2"/><circle cx="10.1" cy="16.3" r="1.3" fill="currentColor" stroke="none"/>`),
	iconIDEtchedDeck:        roundedRibbon(`<rect x="2.9" y="5.3" width="18.2" height="13.4" rx="3.7" stroke-width="2.4"/><circle cx="9.2" cy="12" r="3.1" stroke-width="2.2"/><path d="M16.4 9.4v5.2m-7.2-2.6h.01" stroke-width="2.2"/>`),
	iconIDFolder:            roundedMold(`M5.8 4.5h4.6a2.8 2.8 0 0 1 2 .8l2.1 2H18a3.8 3.8 0 0 1 3.8 3.8v5a3.8 3.8 0 0 1-3.8 3.8H6a3.8 3.8 0 0 1-3.8-3.8V8.2a3.6 3.6 0 0 1 3.6-3.7Zm.2 7.2a.85.85 0 0 0 0 1.7h12a.85.85 0 0 0 0-1.7Z`),
	iconIDSparkleSettings:   fillIcon(`<path d="M11 3.4c.95 0 1.4 3.35 2.7 4.6 1.25 1.28 4.6 1.75 4.6 2.7 0 .95-3.35 1.4-4.6 2.7-1.3 1.25-1.75 4.6-2.7 4.6-.95 0-1.43-3.35-2.7-4.6-1.3-1.3-4.6-1.75-4.6-2.7 0-.95 3.3-1.42 4.6-2.7 1.27-1.25 1.75-4.6 2.7-4.6Z"/><path d="M19.4 14.2c.54 0 .69 1.56 1.31 2.18.6.6 2.18.78 2.18 1.32 0 .54-1.58.72-2.18 1.32-.62.62-.77 2.18-1.31 2.18-.54 0-.72-1.56-1.32-2.18-.62-.6-2.18-.78-2.18-1.32 0-.54 1.56-.72 2.18-1.32.6-.62.78-2.18 1.32-2.18Z"/>`),
	iconIDTuneSettings:      fillIcon(`<rect x="3" y="5" width="18" height="2.2" rx="1.1"/><rect x="3" y="10.9" width="18" height="2.2" rx="1.1"/><rect x="3" y="16.8" width="18" height="2.2" rx="1.1"/><rect x="6.2" y="3.5" width="3.7" height="5.2" rx="1.85"/><rect x="14" y="9.4" width="3.7" height="5.2" rx="1.85"/><rect x="8.3" y="15.3" width="3.7" height="5.2" rx="1.85"/>`),

	// Settings and painted affordances have their own simple silhouettes.
	iconIDDatabaseSettings:  fillIcon(`<ellipse cx="12" cy="6.5" rx="8.8" ry="3.55"/><path d="M3.2 9.45C5.5 11 8.8 11.65 12 11.65s6.5-.65 8.8-2.2v3.1c0 1.9-4.05 3.4-8.8 3.4s-8.8-1.5-8.8-3.4Zm0 6.05c2.3 1.55 5.6 2.2 8.8 2.2s6.5-.65 8.8-2.2v2.1c0 1.95-4.05 3.5-8.8 3.5s-8.8-1.55-8.8-3.5Z"/>`),
	iconIDInfoSettings:      roundedMold(`M12 2.6a9.4 9.4 0 1 1 0 18.8 9.4 9.4 0 0 1 0-18.8Zm0 4.05a1.35 1.35 0 1 0 0 2.7 1.35 1.35 0 0 0 0-2.7Zm0 3.95a1.25 1.25 0 0 0-1.25 1.25v4a1.25 1.25 0 0 0 2.5 0v-4A1.25 1.25 0 0 0 12 10.6Z`),
	iconIDKeyboardSettings:  roundedMold(`M6.5 5h11A4.5 4.5 0 0 1 22 9.5v5a4.5 4.5 0 0 1-4.5 4.5h-11A4.5 4.5 0 0 1 2 14.5v-5A4.5 4.5 0 0 1 6.5 5Zm.1 3.4a1 1 0 0 0 0 2h.9a1 1 0 0 0 0-2Zm5 0a1 1 0 0 0 0 2h.8a1 1 0 0 0 0-2Zm4.9 0a1 1 0 0 0 0 2h.9a1 1 0 0 0 0-2ZM8.1 13a1.25 1.25 0 0 0 0 2.5h7.8a1.25 1.25 0 0 0 0-2.5Z`),
	iconIDTrackMoment:       roundedMold(`M9 3h6a4 4 0 0 1 4 4v12.1a1.43 1.43 0 0 1-2.15 1.24L12 17.55l-4.85 2.79A1.43 1.43 0 0 1 5 19.1V7a4 4 0 0 1 4-4Zm3 4.8a2.4 2.4 0 1 0 0 4.8 2.4 2.4 0 0 0 0-4.8Z`),
	iconIDMaterialDeck:      roundedMold(`M6.8 3.7h10.4A4.8 4.8 0 0 1 22 8.5v7a4.8 4.8 0 0 1-4.8 4.8H6.8A4.8 4.8 0 0 1 2 15.5v-7a4.8 4.8 0 0 1 4.8-4.8Zm-.35 3.1a1.5 1.5 0 0 0-1.5 1.5v7.4a1.5 1.5 0 0 0 1.5 1.5h5.15a1.5 1.5 0 0 0 1.5-1.5V8.3a1.5 1.5 0 0 0-1.5-1.5Zm9.7.9a1.05 1.05 0 1 0 0 2.1h1.9a1.05 1.05 0 1 0 0-2.1Zm0 3.25a1.05 1.05 0 1 0 0 2.1h1.9a1.05 1.05 0 1 0 0-2.1Zm0 3.25a1.05 1.05 0 1 0 0 2.1h1.9a1.05 1.05 0 1 0 0-2.1Z`),
	iconIDPlayingIndicator:  fillIcon(`<rect x="3.2" y="11.5" width="4.1" height="8" rx="2.05"/><rect x="9.95" y="7.5" width="4.1" height="12" rx="2.05"/><rect x="16.7" y="4.5" width="4.1" height="15" rx="2.05"/>`),
	iconIDResizeGrip:        fillIcon(`<rect x="3" y="9.2" width="18" height="2" rx="1"/><rect x="5.2" y="12.8" width="13.6" height="2" rx="1"/>`),
	iconIDReorderGrip:       fillIcon(`<circle cx="9" cy="5.5" r="1.65"/><circle cx="15" cy="5.5" r="1.65"/><circle cx="9" cy="12" r="1.65"/><circle cx="15" cy="12" r="1.65"/><circle cx="9" cy="18.5" r="1.65"/><circle cx="15" cy="18.5" r="1.65"/>`),
}

func init() {
	registerAppIconExtras("rounded", roundedExtraGlyphs)
}
