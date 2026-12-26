package app

import "github.com/egoist/mygo/ui"

const lensIconPack = "lens"

// Lens is a drawn material, not a backdrop sample. Its solid currentColor
// rim carries contrast at control size; the slanted reflection and tinted
// lower plane are authored into the same cached SVG. There are no filters,
// redraw requests or separate hover textures.
const lensSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">
	<defs><linearGradient id="glass" x1="0%" y1="0%" x2="95%" y2="100%">
		<stop offset="0" stop-color="currentColor" stop-opacity=".44"/>
		<stop offset=".46" stop-color="currentColor" stop-opacity=".08"/>
		<stop offset=".58" stop-color="currentColor" stop-opacity=".24"/>
		<stop offset="1" stop-color="currentColor" stop-opacity=".52"/>
	</linearGradient></defs>`

const (
	lensTriangle = `M6 4.5Q6 2.8 7.7 3.8L20 10.1Q23 12 20 13.9L7.7 20.2Q6 21.2 6 19.5Z`
	lensStep     = `M4 5.5Q4 4.2 5.4 5L15 10.6Q17.3 12 15 13.4L5.4 19Q4 19.8 4 18.5Z M19 6Q19 4.5 20.5 4.5Q22 4.5 22 6V18Q22 19.5 20.5 19.5Q19 19.5 19 18Z`
	lensHorn     = `M3 9H6L10 5Q12 3 12 5.8V18.2Q12 21 10 19L6 15H3Q2 15 2 14V10Q2 9 3 9Z`
	lensHeart    = `M12 20.5Q10.6 20 5.8 15.5Q2.7 12.6 2.7 9.4Q2.7 4.7 7.1 4.7Q10 4.7 12 7.2Q14 4.7 16.9 4.7Q21.3 4.7 21.3 9.4Q21.3 12.6 18.2 15.5Q13.4 20 12 20.5Z`
)

func lensMark(face, detail, glint string, mirror bool) *ui.SVG {
	d := lensSVG
	if mirror {
		d += `<g transform="matrix(-1 0 0 1 24 0)">`
	}
	d += `<path d="` + face + `" fill="url(#glass)" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>`
	if detail != "" {
		d += `<path d="` + detail + `" fill="none" stroke="currentColor" stroke-width="1.85" stroke-linecap="round" stroke-linejoin="round"/>`
	}
	if glint != "" {
		d += `<path d="` + glint + `" fill="none" stroke="currentColor" stroke-width="1.25" stroke-opacity=".68" stroke-linecap="round"/>`
	}
	if mirror {
		d += `</g>`
	}
	return ui.MustParseSVG([]byte(d + `</svg>`))
}

var lensGlyphs = map[*ui.SVG]*ui.SVG{
	iconPlay:      lensMark(lensTriangle, "", `M8.8 6.9L15.9 10.6`, false),
	iconPause:     lensMark(`M6.7 4Q4 4 4 6.7V17.3Q4 20 6.7 20H7.3Q10 20 10 17.3V6.7Q10 4 7.3 4Z M16.7 4Q14 4 14 6.7V17.3Q14 20 16.7 20H17.3Q20 20 20 17.3V6.7Q20 4 17.3 4Z`, "", `M7 6.5V10M17 6.5V10`, false),
	iconNext:      lensMark(lensStep, "", `M6 8.3L11.5 11.5`, false),
	iconPrev:      lensMark(lensStep, "", `M6 8.3L11.5 11.5`, true),
	iconStop:      lensMark(`M7 4H17Q21 4 21 8V16Q21 20 17 20H7Q3 20 3 16V8Q3 4 7 4Z`, "", `M6.3 11V8.6Q6.3 7 8.1 7H12`, false),
	iconVolume:    lensMark(lensHorn, `M15.5 8.5Q19.5 12 15.5 15.5M18.5 5Q25 12 18.5 19`, `M6.5 11L9.2 8.5`, false),
	iconVolumeLow: lensMark(lensHorn, `M16 8.5Q20 12 16 15.5`, `M6.5 11L9.2 8.5`, false),
	iconMute:      lensMark(lensHorn, `M16.5 9.3L21.5 14.7M21.5 9.3L16.5 14.7`, `M6.5 11L9.2 8.5`, false),
	iconHome:      lensMark(`M3.3 10.2L10.3 4.5Q12 3 13.7 4.5L20.7 10.2Q21.4 10.8 21.4 12V17.8Q21.4 20.5 18.7 20.5H5.3Q2.6 20.5 2.6 17.8V12Q2.6 10.8 3.3 10.2Z`, `M9 20V16.5Q9 13.5 12 13.5Q15 13.5 15 16.5V20`, `M5.2 11.7L10.7 7.1`, false),
	iconSearch:    lensMark(`M16.8 10A6.8 6.8 0 1 1 3.2 10A6.8 6.8 0 1 1 16.8 10Z M15.1 15.1L16.3 14.2L21.5 18.9Q22.9 20.4 21.5 21.6Q20.3 22.8 18.9 21.5L14.2 16.3Z`, "", `M6.5 9.9Q6.7 7.1 9.3 6.5`, false),
	folderIcon:    lensMark(`M3 9.8V7Q3 5.2 5 5.2H9.4L12 8H17.4Q20 8 20 10.5 M2.8 12.1Q2.8 10.3 4.5 10.3H20.3Q22 10.3 21.5 12L19.6 18.6Q19.2 20.1 17.5 20.1H5.9Q4.2 20.1 3.8 18.5Z`, "", `M5.5 13.1H12.8`, false),
	iconQueue:     lensMark(`M6.6 3.6H18.8Q21.4 3.6 21.4 6.2V16 M4.7 7.1H16.8Q19.3 7.1 19.3 9.6V18.4Q19.3 21 16.8 21H4.7Q2.1 21 2.1 18.4V9.6Q2.1 7.1 4.7 7.1Z`, `M6.2 11.2H15M6.2 15H15M6.2 18.1H10.6`, "", false),
	iconLyrics:    lensMark(`M5.2 4H18.8Q22 4 22 7.2V15.9Q22 19 18.8 19H10L5.9 22V19H5.2Q2 19 2 15.9V7.2Q2 4 5.2 4Z`, `M6 9H17.6M6 12.8H15`, `M4.6 6.5H9.4`, false),
	iconDevice:    lensMark(`M4.7 4.7H16Q18.6 4.7 18.6 7.2V10M11.5 16.7H4.7Q2.2 16.7 2.2 14.2V7.2Q2.2 4.7 4.7 4.7Z M14.8 9.5H19.7Q22 9.5 22 11.8V18.6Q22 21 19.7 21H14.8Q12.4 21 12.4 18.6V11.8Q12.4 9.5 14.8 9.5Z`, `M17.2 17.8H17.3`, `M5.5 7.4H10`, false),
	iconSettings:  lensMark(`M3.5 7.4Q3.5 5.2 5.7 5.2H18.3Q20.5 5.2 20.5 7.4V16.6Q20.5 18.8 18.3 18.8H5.7Q3.5 18.8 3.5 16.6Z`, `M7 9H16.8M7 15H16.8M10 7.2V10.8M14 13.2V16.8`, `M6.2 7.1H8.4`, false),
	iconSpectrum:  lensMark(`M6 9Q4 9 4 11V14Q4 16 6 16Q8 16 8 14V11Q8 9 6 9Z M12 4Q10 4 10 6V17.8Q10 20 12 20Q14 20 14 17.8V6Q14 4 12 4Z M18 7Q16 7 16 9V15Q16 17 18 17Q20 17 20 15V9Q20 7 18 7Z`, "", `M12.1 6.7V10.4`, false),
	iconListen:    lensMark(`M4.9 6.5Q2.5 6.5 2.5 9V15Q2.5 17.5 4.9 17.5H19.1Q21.5 17.5 21.5 15V9Q21.5 6.5 19.1 6.5Z`, `M6 11.3V12.7M9 9.6V14.4M12 8.7V15.3M15 10.3V13.7M18 11.2V12.8`, `M4.7 8.8H7.3`, false),
	iconHeart:     lensMark(lensHeart, "", `M5.4 9.4Q5.5 7.6 7.5 7.4`, false),
	iconHeartFill: lensMark(lensHeart, `M6.5 10.8Q8.3 12.3 10.6 11.5L17.6 9.5Q18.7 9.2 19.5 9.6`, `M5.4 8.7Q6.3 7.2 7.8 7.5`, false),
	iconMore:      lensMark(`M5.5 7H18.5Q22 7 22 10.5V13.5Q22 17 18.5 17H5.5Q2 17 2 13.5V10.5Q2 7 5.5 7Z`, `M7 12H7.2M12 12H12.2M17 12H17.2`, `M6 9H10`, false),
}
