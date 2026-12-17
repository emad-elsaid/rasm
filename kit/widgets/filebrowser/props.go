// Typed setters and getters for file browser properties.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import "github.com/emad-elsaid/bui-go/kit"

// FBSetMode sets the browser mode (file, dir, save ...).
func FBSetMode(n *kit.Node, mode int) {
	kit.SetPropNum(n, "mode", float64(mode))
}

// FBSetMultiple allows multi-selection.
func FBSetMultiple(n *kit.Node, on bool) {
	kit.SetPropNum(n, "multiple", kit.Btof(on))
}

// FBSetFilters sets the extension filters.
func FBSetFilters(n *kit.Node, filters []string) {
	kit.SetPropStrs(n, "filters", filters)
}

// FBSetButton sets the operator button's text.
func FBSetButton(n *kit.Node, text string) {
	kit.SetPropStr(n, "button", text)
}

// FBSetDir sets the browser's directory.
func FBSetDir(n *kit.Node, path string) {
	kit.SetPropStr(n, "dir", path)
}

// FBSetFile sets the selected file name.
func FBSetFile(n *kit.Node, name string) {
	kit.SetPropStr(n, "file", name)
}

// FBExecute confirms the browser.
func FBExecute(n *kit.Node) {
	kit.SetPropNum(n, "execute", 1)
}

// FBCancel closes the browser without a result.
func FBCancel(n *kit.Node) {
	kit.SetPropNum(n, "cancel", 1)
}

// FBRefresh rescans the directory.
func FBRefresh(n *kit.Node) {
	kit.SetPropNum(n, "refresh", 1)
}

// FBDir is the browser's directory.
func FBDir(n *kit.Node) string {
	if n == nil {
		return ""
	}
	s, _ := kit.GetPropStr(n, "dir")

	return s
}

// FBFile is the browser's selected file name.
func FBFile(n *kit.Node) string {
	if n == nil {
		return ""
	}
	s, _ := kit.GetPropStr(n, "file")

	return s
}

// FBIsHidden reports the browser region's hidden state.
func FBIsHidden(n *kit.Node) bool {
	if n == nil {
		return false
	}

	return kit.GetPropNum(n, "hidden") != 0
}

// FBStateValue is the browser's state machine value.
func FBStateValue(n *kit.Node) float64 {
	if n == nil {
		return 0
	}

	return kit.GetPropNum(n, "state")
}

// FBResultCount is how many results the browser lists.
func FBResultCount(n *kit.Node) int {
	if n == nil {
		return 0
	}

	return kit.PropStrsCount(n, "result")
}

// FBResultAt is one result path.
func FBResultAt(n *kit.Node, i int) (string, bool) {
	if n == nil {
		return "", false
	}

	return kit.PropStrsAt(n, "result", i)
}

// FBSelectedIndex is the browser's selection.
func FBSelectedIndex(n *kit.Node) int {
	if n == nil {
		return 0
	}

	return int(kit.GetPropNum(n, "selected"))
}

// FBCount is the browser's entry count.
func FBCount(n *kit.Node) int {
	if n == nil {
		return 0
	}

	return int(kit.GetPropNum(n, "count"))
}

// FBGetMode is the browser's mode.
func FBGetMode(n *kit.Node) int {
	if n == nil {
		return 0
	}

	return int(kit.GetPropNum(n, "mode"))
}

// FBIsMultiple reports whether the browser selects several files.
func FBIsMultiple(n *kit.Node) bool {
	if n == nil {
		return false
	}

	return kit.GetPropNum(n, "multiple") != 0
}
