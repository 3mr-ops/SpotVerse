package app

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAppIconRegistryFrozenIDsAndAliases(t *testing.T) {
	if len(iconRegistry) != 92 || len(iconDefaultsByID) != len(iconRegistry) {
		t.Fatalf("app-owned icon denominator changed: %d / %d", len(iconRegistry), len(iconDefaultsByID))
	}
	seen := map[*ui.SVG]bool{}
	for _, def := range iconRegistry {
		if def.id == "" || def.mark == nil || seen[def.mark] {
			t.Fatalf("duplicate or empty default mark for %q", def.id)
		}
		seen[def.mark] = true
		if id, ok := iconIDForSVG(def.mark); !ok || id != def.id {
			t.Fatalf("default %q resolves to %q", def.id, id)
		}
	}
	for mark, want := range map[*ui.SVG]IconID{
		deckPlay: iconIDPlay, deckPause: iconIDPause, deckPrev: iconIDPrev, deckNext: iconIDNext,
		matrixFolderIcon: iconIDFolder, matrixSearchIcon: iconIDSearch, matrixSettingsIcon: iconIDSettings,
		matrixRoutingIcon: iconIDListeningConsole, matrixTransportIcon: iconIDOpenNowPlaying,
	} {
		if got, ok := iconIDForSVG(mark); !ok || got != want {
			t.Fatalf("default alias changed from %q to %q", want, got)
		}
	}
	for _, mark := range []*ui.SVG{artistInstagramIcon, artistXIcon, artistFacebookIcon, artistWikipediaIcon} {
		if _, ok := iconIDForSVG(mark); ok || iconForPack("instrument", mark) != mark {
			t.Fatal("fixed external brand mark is subject to theming")
		}
	}
}

func TestEffectiveIconPackPreservesExplicitSelection(t *testing.T) {
	s := defaultSettings()
	if got := effectiveIconPack(&s); got != "" {
		t.Fatalf("normal default changed to %q", got)
	}
	s.AppTheme = dotMatrixTheme
	if got := effectiveIconPack(&s); got != dotMatrixTheme {
		t.Fatalf("Dot Matrix default changed to %q", got)
	}
	s.IconPack = photographicIconPack
	if got := effectiveIconPack(&s); got != photographicIconPack {
		t.Fatalf("theme overrode explicit icon choice: %q", got)
	}
}

func TestIconRegistryKeepsExistingPackVariants(t *testing.T) {
	for pack, minVariants := range map[string]int{
		"rounded": 25, "studio-line": 25, "instrument": 44, presscutIconPack: 32,
		lensIconPack: 20, pinpointIconPack: 20, dotMatrixTheme: 8,
	} {
		t.Run(pack, func(t *testing.T) {
			count := 0
			for _, def := range iconRegistry {
				r := resolveAppIcon(pack, def.id, iconUse{})
				if r.svg == nil {
					t.Fatalf("%q has no contrast fallback in %s", def.id, pack)
				}
				if r.fallback == iconNoFallback {
					count++
					if r.svg == def.mark {
						t.Fatalf("%q is counted as a custom symbol despite using the standard image", def.id)
					}
				} else if r.fallback != iconFallbackUnmapped || r.svg != def.mark {
					t.Fatalf("%q silently changed fallback behavior in %s", def.id, pack)
				}
			}
			if count < minVariants {
				t.Fatalf("lost existing authored variants: %d < %d", count, minVariants)
			}
		})
	}
}

func TestPhotoIconRegistryDistinguishesNativeTinyAndContrast(t *testing.T) {
	full := resolveAppIcon(photographicIconPack, iconIDPlay, iconUse{})
	if full.bitmap == nil || full.svg != nil || full.fallback != iconNoFallback {
		t.Fatal("regular View cannot use cached photographic Play")
	}
	hosted := resolveAppIcon(photographicIconPack, iconIDPlay, iconUse{native: true})
	if hosted.raster == nil || hosted.bitmap != nil || hosted.fallback != iconNoFallback {
		t.Fatal("native host cannot obtain its photographic PNG source")
	}
	b := hosted.raster.Bounds()
	if b.Dx() != photoTileSide || b.Dy() != photoTileSide {
		t.Fatalf("wrong native photo geometry: %v", b)
	}
	if _, _, _, alpha := hosted.raster.At(b.Min.X,b.Min.Y).RGBA(); alpha != 0 {
		t.Fatal("native photo has lost its transparent edges")
	}
	for _, tt := range []struct{use iconUse; want iconFallback}{
		{iconUse{highContrast:true,native:true},iconFallbackContrast},
		{iconUse{tiny:true},iconFallbackTiny},
	} {
		r := resolveAppIcon(photographicIconPack,iconIDPlay,tt.use)
		if r.svg != iconPlay || r.bitmap != nil || r.raster != nil || r.fallback != tt.want {
			t.Fatalf("incorrect safety fallback: %+v", r)
		}
	}
}

func TestInstrumentCompleteWhenAssetSetIsLinked(t *testing.T) {
	if len(appIconExtras["instrument"]) == 0 {
		t.Skip("the separate Instrument asset completion has not been linked to this registry-only checkpoint")
	}
	if n := len(instrumentMarks)+len(appIconExtras["instrument"]); n != len(iconRegistry) {
		t.Fatalf("Instrument expected %d symbols, got %d map entries",len(iconRegistry),n)
	}
	for _, def := range iconRegistry {
		r := resolveAppIcon("instrument",def.id,iconUse{})
		if r.svg == nil || r.svg == def.mark || r.fallback != iconNoFallback {
			t.Errorf("Instrument is missing original %s",def.id)
		}
	}
}

// A transition budget, not a completion claim. Each surface-wiring change
// reduces the debt instead of silently routing new app symbols around the
// registry. The source guard checks syntax, not comments or documentation.
func TestNoNewAppIconBypasses(t *testing.T) {
	budget := map[string]int{
		"equalizer.go":1, "lyric_quote_card.go":1, "search_history.go":1, "sidebar_library.go":2,
		"sleep_timer.go":1, "taskbar_settings_windows.go":6, "taskbar_widget_windows.go":3,
		"ui_account.go":1, "ui_daily.go":1, "ui_home.go":1, "ui_home_cover_wall.go":2,
		"ui_kit.go":1, "ui_nowplaying_prism.go":1, "ui_nowplaying_sleeve.go":1,
		"ui_nowplaying_studio_paper.go":1, "ui_pixel_deck.go":1, "ui_playlist_folder_stack.go":1,
		"ui_playlist_folders.go":1, "ui_queue_cover_strip.go":3, "ui_stats.go":1,
		"ui_theme_color_well.go":1, "visualizer_gallery.go":2,
	}
	menuFactoryBudget := map[string]int{"smart_shuffle.go":1,"ui_songmenu.go":1}
	files, err := os.ReadDir(".")
	if err != nil { t.Fatal(err) }
	fs := token.NewFileSet()
	for _, entry := range files {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name,".go") || strings.HasSuffix(name,"_test.go") || name == "icon_pack.go" {
			continue
		}
		f, err := parser.ParseFile(fs,name,nil,0)
		if err != nil { t.Fatal(err) }
		raw, menu := 0,0
		ast.Inspect(f,func(node ast.Node) bool{
			call, ok := node.(*ast.CallExpr)
			if !ok { return true }
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok { return true }
			pkg, ok := sel.X.(*ast.Ident)
			if !ok { return true }
			if pkg.Name == "ui" && sel.Sel.Name == "Icon" { raw++ }
			if pkg.Name == "mygo" && sel.Sel.Name == "NewMenuIconSVG" { menu++ }
			return true
		})
		if raw > budget[name] {
			t.Errorf("%s has %d direct ui.Icon paths (known migration debt %d); use the shared renderer",name,raw,budget[name])
		}
		if menu > menuFactoryBudget[name] {
			t.Errorf("%s introduced another native menu glyph factory instead of using the app resolver",name)
		}
	}
}
