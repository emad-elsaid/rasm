// External-test widget bundle; imports the standard builtin set.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit_test

import (
	"testing"

	_ "github.com/emad-elsaid/bui-go/builtin"
	"github.com/emad-elsaid/bui-go/kit"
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
