package l10n

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/egoist/mygo/i18n"
)

// Every app-owned English label and literal translation call must have an
// Arabic counterpart. Keep dynamic messages covered by their catalog keys.
func TestArabicReleaseCatalogCoverage(t *testing.T) {
	ar, en := readCatalog(t, "ar"), readCatalog(t, "en")
	for key := range en {
		if strings.HasPrefix(key, "@") {
			continue
		}
		if strings.TrimSpace(ar[key]) == "" {
			t.Errorf("Arabic catalog lacks English key %q", key)
		}
	}
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		set := token.NewFileSet()
		f, err := parser.ParseFile(set, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || (sel.Sel.Name != "T" && sel.Sel.Name != "Count") {
				return true
			}
			pkg, ok := sel.X.(*ast.Ident)
			if !ok || pkg.Name != "l10n" {
				return true
			}
			arg, ok := call.Args[0].(*ast.BasicLit)
			if !ok || arg.Kind != token.STRING {
				return true
			}
			key, err := strconv.Unquote(arg.Value)
			if err != nil {
				t.Error(err)
				return true
			}
			if strings.TrimSpace(key) != "" && strings.TrimSpace(ar[key]) == "" {
				t.Errorf("%s: Arabic translation missing for %q", set.Position(arg.Pos()), key)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	testCatalog(t, "ar")
}

// MyGo's native menu and control catalog otherwise falls back to English.
// SpotVerse overrides it in ar.json rather than changing the vendored
// toolkit files. Ensure interface and accessibility placeholders survive.
func TestArabicNativeControlCatalog(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "third_party", "mygo", "internal", "l10n", "messages", "en.json"))
	if err != nil {
		t.Fatal(err)
	}
	var source map[string]string
	if err = json.Unmarshal(b, &source); err != nil {
		t.Fatal(err)
	}
	ar := readCatalog(t, "ar")
	args := func(message *i18n.Message) []string {
		var names []string
		for _, arg := range message.Args() {
			names = append(names, arg.Name)
		}
		slices.Sort(names)
		return names
	}
	for key, en := range source {
		if strings.HasPrefix(key, "@") {
			continue
		}
		translated := ar["mygo."+key]
		if strings.TrimSpace(translated) == "" {
			t.Errorf("Missing native Arabic label: %s", key)
			continue
		}
		expected, err := i18n.ParseMessage(en)
		if err != nil {
			t.Fatalf("%s English: %v", key, err)
		}
		got, err := i18n.ParseMessage(translated)
		if err != nil {
			t.Errorf("%s Arabic: %v", key, err)
			continue
		}
		if !reflect.DeepEqual(args(expected), args(got)) {
			t.Errorf("%s mismatched native control arguments: %v / %v", key, args(expected), args(got))
		}
	}
	lib, err := i18n.NewLibraryCatalog(fstest.MapFS{"en.json": &fstest.MapFile{Data: b}}, "en", "mygo")
	if err != nil {
		t.Fatal(err)
	}
	for _, loc := range []string{"ar", "ar-EG", "ar-SA"} {
		if got := lib.Format(loc, "copy", nil); got != "\u0646\u0633\u062e" {
			t.Errorf("%s native Copy = %q", loc, got)
		}
		if got := lib.Format(loc, "menuQuitApp", map[string]any{"app": "SpotVerse"}); got != "\u0625\u0646\u0647\u0627\u0621 SpotVerse" {
			t.Errorf("%s native Quit = %q", loc, got)
		}
	}
	if got := lib.Format("en", "copy", nil); got != "Copy" {
		t.Errorf("English native Copy = %q", got)
	}
}
