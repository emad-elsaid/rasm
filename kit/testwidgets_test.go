// External-test widget bundle; Phase D imports the widget plugins here.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/leaf"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/meter"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/number"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/picker"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/text"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/textarea"
	"github.com/stretchr/testify/require"
)

var builtinWidgets = []string{
	"button", "checkbox", "toggle", "decorator", "progress",
	"text", "search", "hotkey", "textarea", "number", "slider", "meter",
	"dropdown", "enum", "swatch", "menubutton", "popover", "tabs",
	"label", "separator", "box", "list", "tree", "gridview", "image", "video",
}

// registerBuiltinWidgets makes the leaf classes available to kit_test.
func registerBuiltinWidgets(t testing.TB) {
	t.Helper()
	for _, name := range builtinWidgets {
		require.NotNil(t, kit.ClassFind(name), name)
	}
}

func TestBuiltinWidgetBundle(t *testing.T) {
	registerBuiltinWidgets(t)
	for _, name := range builtinWidgets {
		require.NotNil(t, kit.NewNode(name), name)
	}
}
