// Typed setters and getters for the screen class properties.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package screen

import "github.com/emad-elsaid/bui-go/kit"

// ScreenSetOps sets the pending screen operation.
func ScreenSetOps(n *kit.Node, ops string) {
	kit.SetPropStr(n, "ops", ops)
}

// ScreenSetLayout stores a layout and reports whether it parsed.
func ScreenSetLayout(n *kit.Node, layout string) bool {
	return kit.SetPropStr(n, "layout", layout)
}

// ScreenSetTransparent makes the screen's window transparent.
func ScreenSetTransparent(n *kit.Node, on bool) {
	kit.SetPropNum(n, "transparent", kit.Btof(on))
}

// AreaSetEditor names the area's editor.
func AreaSetEditor(n *kit.Node, editor string) {
	kit.SetPropStr(n, "editor", editor)
}

// AreaSetFull sets the area's full mode ("", "focus", "maximized").
func AreaSetFull(n *kit.Node, mode string) {
	kit.SetPropStr(n, "full", mode)
}

// RegionSetName names a region.
func RegionSetName(n *kit.Node, name string) {
	kit.SetPropStr(n, "region", name)
}

// RegionSetSide sets a region's side.
func RegionSetSide(n *kit.Node, side string) {
	kit.SetPropStr(n, "side", side)
}

// RegionSetHotkey sets a region's hotkey.
func RegionSetHotkey(n *kit.Node, hotkey string) {
	kit.SetPropStr(n, "hotkey", hotkey)
}

// RegionSetSize sets a region's size in pixels.
func RegionSetSize(n *kit.Node, px int) {
	kit.SetPropNum(n, "size", float64(px))
}

// RegionSetMaxSize caps a region's size in pixels.
func RegionSetMaxSize(n *kit.Node, px int) {
	kit.SetPropNum(n, "maxsize", float64(px))
}

// RegionSetHidden hides or shows a region.
func RegionSetHidden(n *kit.Node, on bool) {
	kit.SetPropNum(n, "hidden", kit.Btof(on))
}

// RegionSetOverlap lets a region overlap the window.
func RegionSetOverlap(n *kit.Node, on bool) {
	kit.SetPropNum(n, "overlap", kit.Btof(on))
}

// RegionSetResizable allows resizing a region.
func RegionSetResizable(n *kit.Node, on bool) {
	kit.SetPropNum(n, "resizable", kit.Btof(on))
}

// ScreenLayout returns the stored layout text.
func ScreenLayout(n *kit.Node) string {
	if n == nil {
		return ""
	}
	s, _ := kit.GetPropStr(n, "layout")

	return s
}

// RegionSize is a region's current size in pixels.
func RegionSize(n *kit.Node) int {
	if n == nil {
		return 0
	}

	return int(kit.GetPropNum(n, "size"))
}

// RegionHidden reports whether a region is hidden.
func RegionHidden(n *kit.Node) bool {
	if n == nil {
		return false
	}

	return kit.GetPropNum(n, "hidden") != 0
}

// RegionOverlap reports whether a region overlaps.
func RegionOverlap(n *kit.Node) bool {
	if n == nil {
		return false
	}

	return kit.GetPropNum(n, "overlap") != 0
}

// RegionResizable reports whether a region is resizable.
func RegionResizable(n *kit.Node) bool {
	if n == nil {
		return false
	}

	return kit.GetPropNum(n, "resizable") != 0
}

// RegionMaxSize is a region's resize limit.
func RegionMaxSize(n *kit.Node) int {
	if n == nil {
		return 0
	}

	return int(kit.GetPropNum(n, "maxsize"))
}

// RegionGetName returns the region type name or an empty string for a nil node.
func RegionGetName(n *kit.Node) string {
	if n == nil {
		return ""
	}
	s, _ := kit.GetPropStr(n, "region")

	return s
}

// RegionGetSide returns the alignment name or an empty string for a nil node.
func RegionGetSide(n *kit.Node) string {
	if n == nil {
		return ""
	}
	s, _ := kit.GetPropStr(n, "side")

	return s
}

// RegionGetHotkey returns the region shortcut or an empty string for a nil node.
func RegionGetHotkey(n *kit.Node) string {
	if n == nil {
		return ""
	}
	s, _ := kit.GetPropStr(n, "hotkey")

	return s
}

// AreaEditorName is the area's editor name.
func AreaEditorName(n *kit.Node) string {
	if n == nil {
		return ""
	}
	s, _ := kit.GetPropStr(n, "editor")

	return s
}

// AreaFullMode is the area's full mode ("" when normal).
func AreaFullMode(n *kit.Node) string {
	if n == nil {
		return ""
	}
	s, _ := kit.GetPropStr(n, "full")

	return s
}
