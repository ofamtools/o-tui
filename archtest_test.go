package archtest_test

import (
	"testing"

	"ofam.dev/o-archtest"
)

func TestEncapsulation(t *testing.T) {
	registry := map[string][]string{
		"screen/screen.go":       {"Screen"},
		"keymap/keymap.go":       {"Resolver"},
		"motion/grid.go":         {"Grid"},
		"markdown/parse.go":      {"Fence"},
		"presenter/list.go":      {"List"},
		"host/host.go":           {"Host"},
		"confirm/confirm.go":     {"Dialog"},
		"contextmenu/menu.go":    {"Menu"},
		"codeform/widget.go":     {"Session"},
		"formnav/formnav.go":     {"Nav"},
		"searchbox/searchbox.go": {"Box"},
		"composer/composer.go":   {"Box"},
		"input/input.go":         {"Dialog"},
		"reader/reader.go":       {"View"},
		"colorpick/colorpick.go": {"Picker"},
		"themepick/themepick.go": {"Picker"},
		"editor/editor.go":       {"Editor"},
		"editor/file.go":         {"file"},
		"editor/tree.go":         {"treeLens"},
		"editor/sheet.go":        {"sheetLens"},
		"editor/outline.go":      {"headLens"},
		"editor/text.go":         {"textLens"},
		"editor/preview.go":      {"previewLens"},
	}
	v1, err := archtest.CheckStatefulStructs(".", registry)
	if err != nil {
		t.Fatal(err)
	}
	v2, err := archtest.CheckPrivateAccess(".", registry)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range append(v1, v2...) {
		t.Errorf("%s:%d [%s] %s", v.File, v.Line, v.Rule, v.Message)
	}
}
