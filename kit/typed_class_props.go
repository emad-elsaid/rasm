// Typed setters for the class-specific properties that used to be
// string keys. Each delegates to the property layer, so the relayout,
// invalidate and undo rules stay the same.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

// -- screens, areas and regions ----------------------------------------

// ScreenSetOps sets the pending screen operation.
func ScreenSetOps(n *Node, ops string) { SetPropStr(n, "ops", ops) }

// ScreenSetLayout stores a layout and reports whether it parsed.
func ScreenSetLayout(n *Node, layout string) bool { return SetPropStr(n, "layout", layout) }

// ScreenSetTransparent makes the screen's window transparent.
func ScreenSetTransparent(n *Node, on bool) { SetPropNum(n, "transparent", Btof(on)) }

// AreaSetEditor names the area's editor.
func AreaSetEditor(n *Node, editor string) { SetPropStr(n, "editor", editor) }

// AreaSetFull sets the area's full mode ("", "focus", "maximized").
func AreaSetFull(n *Node, mode string) { SetPropStr(n, "full", mode) }

// RegionSetName names a region.
func RegionSetName(n *Node, name string) { SetPropStr(n, "region", name) }

// RegionSetSide sets a region's side.
func RegionSetSide(n *Node, side string) { SetPropStr(n, "side", side) }

// RegionSetHotkey sets a region's hotkey.
func RegionSetHotkey(n *Node, hotkey string) { SetPropStr(n, "hotkey", hotkey) }

// RegionSetSize sets a region's size in pixels.
func RegionSetSize(n *Node, px int) { SetPropNum(n, "size", float64(px)) }

// RegionSetMaxSize caps a region's size in pixels.
func RegionSetMaxSize(n *Node, px int) { SetPropNum(n, "maxsize", float64(px)) }

// RegionSetHidden hides or shows a region.
func RegionSetHidden(n *Node, on bool) { SetPropNum(n, "hidden", Btof(on)) }

// RegionSetOverlap lets a region overlap the window.
func RegionSetOverlap(n *Node, on bool) { SetPropNum(n, "overlap", Btof(on)) }

// RegionSetResizable allows resizing a region.
func RegionSetResizable(n *Node, on bool) { SetPropNum(n, "resizable", Btof(on)) }

// -- file browser ------------------------------------------------------

// FBSetMode sets the browser mode (file, dir, save ...).
func FBSetMode(n *Node, mode int) { SetPropNum(n, "mode", float64(mode)) }

// FBSetMultiple allows multi-selection.
func FBSetMultiple(n *Node, on bool) { SetPropNum(n, "multiple", Btof(on)) }

// FBSetFilters sets the extension filters.
func FBSetFilters(n *Node, filters []string) { SetPropStrs(n, "filters", filters) }

// FBSetButton sets the operator button's text.
func FBSetButton(n *Node, text string) { SetPropStr(n, "button", text) }

// FBSetDir sets the browser's directory.
func FBSetDir(n *Node, path string) { SetPropStr(n, "dir", path) }

// FBSetFile sets the selected file name.
func FBSetFile(n *Node, name string) { SetPropStr(n, "file", name) }

// FBExecute confirms the browser.
func FBExecute(n *Node) { SetPropNum(n, "execute", 1) }

// FBCancel closes the browser without a result.
func FBCancel(n *Node) { SetPropNum(n, "cancel", 1) }

// FBRefresh rescans the directory.
func FBRefresh(n *Node) { SetPropNum(n, "refresh", 1) }

// -- meter -------------------------------------------------------------

// MeterSetBounds sets the meter's low, high and optimum marks.
func MeterSetBounds(n *Node, low, high, optimum float64) {
	SetPropNum(n, "low", low)
	SetPropNum(n, "high", high)
	SetPropNum(n, "optimum", optimum)
}

// MeterSetRange sets the meter's first and last values.
func MeterSetRange(n *Node, first, last float64) {
	SetPropNum(n, "first", first)
	SetPropNum(n, "last", last)
}

// MeterSetLow, MeterSetHigh and MeterSetOptimum set one mark each.
func MeterSetLow(n *Node, v float64)     { SetPropNum(n, "low", v) }
func MeterSetHigh(n *Node, v float64)    { SetPropNum(n, "high", v) }
func MeterSetOptimum(n *Node, v float64) { SetPropNum(n, "optimum", v) }

// MeterSetFirst and MeterSetLast set one range end each.
func MeterSetFirst(n *Node, v float64) { SetPropNum(n, "first", v) }
func MeterSetLast(n *Node, v float64)  { SetPropNum(n, "last", v) }

// NodeEditorSetActive marks a graph node active.
func NodeEditorSetActive(n *Node, on bool) { SetPropNum(n, "active", Btof(on)) }

// NodeEditorSetPan moves the editor's view.
func NodeEditorSetPan(n *Node, x, y float64) {
	SetPropNum(n, "panx", x)
	SetPropNum(n, "pany", y)
}

// CanvasSetHitItems makes each canvas item pickable.
func CanvasSetHitItems(n *Node, on bool) { SetPropNum(n, "hititems", Btof(on)) }

// -- typed getters -----------------------------------------------------

// GraphNodePos is a graph node's position.
func GraphNodePos(n *Node) (x, y float64) {
	if n == nil {
		return 0, 0
	}
	return GetPropNum(n, "nx"), GetPropNum(n, "ny")
}

// GraphNodeSelected reports the node's selection.
func GraphNodeSelected(n *Node) bool {
	if n == nil {
		return false
	}
	return GetPropNum(n, "selected") != 0
}

// GraphNodeActive reports the node's active state.
func GraphNodeActive(n *Node) bool {
	if n == nil {
		return false
	}
	return GetPropNum(n, "active") != 0
}

// GraphNodeCollapsed reports the node's collapsed state.
func GraphNodeCollapsed(n *Node) bool {
	if n == nil {
		return false
	}
	return GetPropNum(n, "collapsed") != 0
}

// NodeEditorZoom is the editor's zoom factor.
func NodeEditorZoom(n *Node) float64 {
	if n == nil {
		return 0
	}
	return GetPropNum(n, "zoom")
}

// NodeEditorPan is the editor's pan offset.
func NodeEditorPan(n *Node) (x, y float64) { return GetPropNum(n, "panx"), GetPropNum(n, "pany") }

// RampInterpolation is the band's interpolation mode.
func RampInterpolation(n *Node) int {
	if n == nil {
		return 0
	}
	return int(GetPropNum(n, "interpolation"))
}

// CurveChannel is the curve editor's active channel.
func CurveChannel(n *Node) int {
	if n == nil {
		return 0
	}
	return int(GetPropNum(n, "channel"))
}

// ScreenLayout returns the stored layout text.
func ScreenLayout(n *Node) string {
	if n == nil {
		return ""
	}
	s, _ := GetPropStr(n, "layout")
	return s
}

// FBDir is the browser's directory.
func FBDir(n *Node) string {
	if n == nil {
		return ""
	}
	s, _ := GetPropStr(n, "dir")
	return s
}

// FBFile is the browser's selected file name.
func FBFile(n *Node) string {
	if n == nil {
		return ""
	}
	s, _ := GetPropStr(n, "file")
	return s
}

// FBIsHidden reports the browser region's hidden state.
func FBIsHidden(n *Node) bool {
	if n == nil {
		return false
	}
	return GetPropNum(n, "hidden") != 0
}

// FBStateValue is the browser's state machine value.
func FBStateValue(n *Node) float64 {
	if n == nil {
		return 0
	}
	return GetPropNum(n, "state")
}

// FBResultCount is how many results the browser lists.
func FBResultCount(n *Node) int {
	if n == nil {
		return 0
	}
	return PropStrsCount(n, "result")
}

// FBResultAt is one result path.
func FBResultAt(n *Node, i int) (string, bool) {
	if n == nil {
		return "", false
	}
	return PropStrsAt(n, "result", i)
}

// FBSelectedIndex is the browser's selection.
func FBSelectedIndex(n *Node) int {
	if n == nil {
		return 0
	}
	return int(GetPropNum(n, "selected"))
}

// FBCount is the browser's entry count.
func FBCount(n *Node) int {
	if n == nil {
		return 0
	}
	return int(GetPropNum(n, "count"))
}

// RegionSize is a region's current size in pixels.
func RegionSize(n *Node) int {
	if n == nil {
		return 0
	}
	return int(GetPropNum(n, "size"))
}

// RegionHidden reports whether a region is hidden.
func RegionHidden(n *Node) bool {
	if n == nil {
		return false
	}
	return GetPropNum(n, "hidden") != 0
}

// RegionOverlap reports whether a region overlaps.
func RegionOverlap(n *Node) bool {
	if n == nil {
		return false
	}
	return GetPropNum(n, "overlap") != 0
}

// RegionResizable reports whether a region is resizable.
func RegionResizable(n *Node) bool {
	if n == nil {
		return false
	}
	return GetPropNum(n, "resizable") != 0
}

// RegionMaxSize is a region's resize limit.
func RegionMaxSize(n *Node) int {
	if n == nil {
		return 0
	}
	return int(GetPropNum(n, "maxsize"))
}

// RegionGetName, RegionGetSide and RegionGetHotkey read the string keys.
func RegionGetName(n *Node) string {
	if n == nil {
		return ""
	}
	s, _ := GetPropStr(n, "region")
	return s
}

func RegionGetSide(n *Node) string {
	if n == nil {
		return ""
	}
	s, _ := GetPropStr(n, "side")
	return s
}

func RegionGetHotkey(n *Node) string {
	if n == nil {
		return ""
	}
	s, _ := GetPropStr(n, "hotkey")
	return s
}

// AreaEditorName is the area's editor name.
func AreaEditorName(n *Node) string {
	if n == nil {
		return ""
	}
	s, _ := GetPropStr(n, "editor")
	return s
}

// AreaFullMode is the area's full mode ("" when normal).
func AreaFullMode(n *Node) string {
	if n == nil {
		return ""
	}
	s, _ := GetPropStr(n, "full")
	return s
}

// FBGetMode is the browser's mode.
func FBGetMode(n *Node) int {
	if n == nil {
		return 0
	}
	return int(GetPropNum(n, "mode"))
}

// FBIsMultiple reports whether the browser selects several files.
func FBIsMultiple(n *Node) bool {
	if n == nil {
		return false
	}
	return GetPropNum(n, "multiple") != 0
}
