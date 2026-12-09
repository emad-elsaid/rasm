// Typed setters for the class-specific properties that used to be
// string keys. Each delegates to the property layer, so the relayout,
// invalidate and undo rules stay the same.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

// -- color ramp band ---------------------------------------------------

// RampSetActive selects the active stop.
func RampSetActive(n *Node, i int) { setPropNum(n, "active", float64(i)) }

// RampSetActivePos moves the active stop.
func RampSetActivePos(n *Node, pos float64) { setPropNum(n, "active_pos", pos) }

// RampAddStopAt inserts a stop at pos.
func RampAddStopAt(n *Node, pos float64) { setPropNum(n, "add", pos) }

// RampRemoveActive deletes the active stop.
func RampRemoveActive(n *Node) { setPropNum(n, "remove", 1) }

// RampSetInterpolation selects the interpolation mode.
func RampSetInterpolation(n *Node, mode int) { setPropNum(n, "interpolation", float64(mode)) }

// -- curve mapping -----------------------------------------------------

// CurveSetChannel selects the active channel.
func CurveSetChannel(n *Node, channel int) { setPropNum(n, "channel", float64(channel)) }

// CurveSetChannelCount sets how many channels there are.
func CurveSetChannelCount(n *Node, count int) { setPropNum(n, "channels", float64(count)) }

// CurveRemoveSelected deletes the selected point.
func CurveRemoveSelected(n *Node) { setPropNum(n, "remove_selected", 1) }

// -- graph nodes and the node editor -----------------------------------

// GraphNodeSetPos moves a node in graph space.
func GraphNodeSetPos(n *Node, x, y float64) {
	setPropNum(n, "nx", x)
	setPropNum(n, "ny", y)
}

// GraphNodeSetWidth sets a node's width.
func GraphNodeSetWidth(n *Node, w float64) { setPropNum(n, "nwidth", w) }

// GraphNodeSetSelected marks a node selected.
func GraphNodeSetSelected(n *Node, on bool) { setPropNum(n, "selected", boolNum(on)) }

// NodeEditorSetZoom sets the editor's zoom.
func NodeEditorSetZoom(n *Node, z float64) { setPropNum(n, "zoom", z) }

// -- screens, areas and regions ----------------------------------------

// ScreenSetOps sets the pending screen operation.
func ScreenSetOps(n *Node, ops string) { setPropStr(n, "ops", ops) }

// ScreenSetLayout stores a layout and reports whether it parsed.
func ScreenSetLayout(n *Node, layout string) bool { return setPropStr(n, "layout", layout) }

// ScreenSetTransparent makes the screen's window transparent.
func ScreenSetTransparent(n *Node, on bool) { setPropNum(n, "transparent", boolNum(on)) }

// AreaSetEditor names the area's editor.
func AreaSetEditor(n *Node, editor string) { setPropStr(n, "editor", editor) }

// AreaSetFull sets the area's full mode ("", "focus", "maximized").
func AreaSetFull(n *Node, mode string) { setPropStr(n, "full", mode) }

// RegionSetName names a region.
func RegionSetName(n *Node, name string) { setPropStr(n, "region", name) }

// RegionSetSide sets a region's side.
func RegionSetSide(n *Node, side string) { setPropStr(n, "side", side) }

// RegionSetHotkey sets a region's hotkey.
func RegionSetHotkey(n *Node, hotkey string) { setPropStr(n, "hotkey", hotkey) }

// RegionSetSize sets a region's size in pixels.
func RegionSetSize(n *Node, px int) { setPropNum(n, "size", float64(px)) }

// RegionSetMaxSize caps a region's size in pixels.
func RegionSetMaxSize(n *Node, px int) { setPropNum(n, "maxsize", float64(px)) }

// RegionSetHidden hides or shows a region.
func RegionSetHidden(n *Node, on bool) { setPropNum(n, "hidden", boolNum(on)) }

// RegionSetOverlap lets a region overlap the window.
func RegionSetOverlap(n *Node, on bool) { setPropNum(n, "overlap", boolNum(on)) }

// RegionSetResizable allows resizing a region.
func RegionSetResizable(n *Node, on bool) { setPropNum(n, "resizable", boolNum(on)) }

// -- file browser ------------------------------------------------------

// FBSetMode sets the browser mode (file, dir, save ...).
func FBSetMode(n *Node, mode int) { setPropNum(n, "mode", float64(mode)) }

// FBSetMultiple allows multi-selection.
func FBSetMultiple(n *Node, on bool) { setPropNum(n, "multiple", boolNum(on)) }

// FBSetFilters sets the extension filters.
func FBSetFilters(n *Node, filters []string) { setPropStrs(n, "filters", filters) }

// FBSetButton sets the operator button's text.
func FBSetButton(n *Node, text string) { setPropStr(n, "button", text) }

// FBSetDir sets the browser's directory.
func FBSetDir(n *Node, path string) { setPropStr(n, "dir", path) }

// FBSetFile sets the selected file name.
func FBSetFile(n *Node, name string) { setPropStr(n, "file", name) }

// FBExecute confirms the browser.
func FBExecute(n *Node) { setPropNum(n, "execute", 1) }

// FBCancel closes the browser without a result.
func FBCancel(n *Node) { setPropNum(n, "cancel", 1) }

// FBRefresh rescans the directory.
func FBRefresh(n *Node) { setPropNum(n, "refresh", 1) }

// -- meter -------------------------------------------------------------

// MeterSetBounds sets the meter's low, high and optimum marks.
func MeterSetBounds(n *Node, low, high, optimum float64) {
	setPropNum(n, "low", low)
	setPropNum(n, "high", high)
	setPropNum(n, "optimum", optimum)
}

// MeterSetRange sets the meter's first and last values.
func MeterSetRange(n *Node, first, last float64) {
	setPropNum(n, "first", first)
	setPropNum(n, "last", last)
}

// MeterSetLow, MeterSetHigh and MeterSetOptimum set one mark each.
func MeterSetLow(n *Node, v float64)     { setPropNum(n, "low", v) }
func MeterSetHigh(n *Node, v float64)    { setPropNum(n, "high", v) }
func MeterSetOptimum(n *Node, v float64) { setPropNum(n, "optimum", v) }

// MeterSetFirst and MeterSetLast set one range end each.
func MeterSetFirst(n *Node, v float64) { setPropNum(n, "first", v) }
func MeterSetLast(n *Node, v float64)  { setPropNum(n, "last", v) }

// NodeEditorSetActive marks a graph node active.
func NodeEditorSetActive(n *Node, on bool) { setPropNum(n, "active", boolNum(on)) }

// NodeEditorSetPan moves the editor's view.
func NodeEditorSetPan(n *Node, x, y float64) {
	setPropNum(n, "panx", x)
	setPropNum(n, "pany", y)
}

// CanvasSetHitItems makes each canvas item pickable.
func CanvasSetHitItems(n *Node, on bool) { setPropNum(n, "hititems", boolNum(on)) }

// -- typed getters -----------------------------------------------------

// GraphNodePos is a graph node's position.
func GraphNodePos(n *Node) (x, y float64) {
	if n == nil {
		return 0, 0
	}
	return getPropNum(n, "nx"), getPropNum(n, "ny")
}

// GraphNodeSelected reports the node's selection.
func GraphNodeSelected(n *Node) bool {
	if n == nil {
		return false
	}
	return getPropNum(n, "selected") != 0
}

// GraphNodeActive reports the node's active state.
func GraphNodeActive(n *Node) bool {
	if n == nil {
		return false
	}
	return getPropNum(n, "active") != 0
}

// GraphNodeCollapsed reports the node's collapsed state.
func GraphNodeCollapsed(n *Node) bool {
	if n == nil {
		return false
	}
	return getPropNum(n, "collapsed") != 0
}

// NodeEditorZoom is the editor's zoom factor.
func NodeEditorZoom(n *Node) float64 {
	if n == nil {
		return 0
	}
	return getPropNum(n, "zoom")
}

// NodeEditorPan is the editor's pan offset.
func NodeEditorPan(n *Node) (x, y float64) { return getPropNum(n, "panx"), getPropNum(n, "pany") }

// RampInterpolation is the band's interpolation mode.
func RampInterpolation(n *Node) int {
	if n == nil {
		return 0
	}
	return int(getPropNum(n, "interpolation"))
}

// CurveChannel is the curve editor's active channel.
func CurveChannel(n *Node) int {
	if n == nil {
		return 0
	}
	return int(getPropNum(n, "channel"))
}

// ScreenLayout returns the stored layout text.
func ScreenLayout(n *Node) string {
	if n == nil {
		return ""
	}
	s, _ := getPropStr(n, "layout")
	return s
}

// FBDir is the browser's directory.
func FBDir(n *Node) string {
	if n == nil {
		return ""
	}
	s, _ := getPropStr(n, "dir")
	return s
}

// FBFile is the browser's selected file name.
func FBFile(n *Node) string {
	if n == nil {
		return ""
	}
	s, _ := getPropStr(n, "file")
	return s
}

// FBIsHidden reports the browser region's hidden state.
func FBIsHidden(n *Node) bool {
	if n == nil {
		return false
	}
	return getPropNum(n, "hidden") != 0
}

// FBStateValue is the browser's state machine value.
func FBStateValue(n *Node) float64 {
	if n == nil {
		return 0
	}
	return getPropNum(n, "state")
}

// FBResultCount is how many results the browser lists.
func FBResultCount(n *Node) int {
	if n == nil {
		return 0
	}
	return propStrsCount(n, "result")
}

// FBResultAt is one result path.
func FBResultAt(n *Node, i int) (string, bool) {
	if n == nil {
		return "", false
	}
	return propStrsAt(n, "result", i)
}

// FBSelectedIndex is the browser's selection.
func FBSelectedIndex(n *Node) int {
	if n == nil {
		return 0
	}
	return int(getPropNum(n, "selected"))
}

// FBCount is the browser's entry count.
func FBCount(n *Node) int {
	if n == nil {
		return 0
	}
	return int(getPropNum(n, "count"))
}

// RegionSize is a region's current size in pixels.
func RegionSize(n *Node) int {
	if n == nil {
		return 0
	}
	return int(getPropNum(n, "size"))
}

// RegionHidden reports whether a region is hidden.
func RegionHidden(n *Node) bool {
	if n == nil {
		return false
	}
	return getPropNum(n, "hidden") != 0
}

// RegionOverlap reports whether a region overlaps.
func RegionOverlap(n *Node) bool {
	if n == nil {
		return false
	}
	return getPropNum(n, "overlap") != 0
}

// RegionResizable reports whether a region is resizable.
func RegionResizable(n *Node) bool {
	if n == nil {
		return false
	}
	return getPropNum(n, "resizable") != 0
}

// RegionMaxSize is a region's resize limit.
func RegionMaxSize(n *Node) int {
	if n == nil {
		return 0
	}
	return int(getPropNum(n, "maxsize"))
}

// RegionGetName, RegionGetSide and RegionGetHotkey read the string keys.
func RegionGetName(n *Node) string {
	if n == nil {
		return ""
	}
	s, _ := getPropStr(n, "region")
	return s
}

func RegionGetSide(n *Node) string {
	if n == nil {
		return ""
	}
	s, _ := getPropStr(n, "side")
	return s
}

func RegionGetHotkey(n *Node) string {
	if n == nil {
		return ""
	}
	s, _ := getPropStr(n, "hotkey")
	return s
}

// AreaEditorName is the area's editor name.
func AreaEditorName(n *Node) string {
	if n == nil {
		return ""
	}
	s, _ := getPropStr(n, "editor")
	return s
}

// AreaFullMode is the area's full mode ("" when normal).
func AreaFullMode(n *Node) string {
	if n == nil {
		return ""
	}
	s, _ := getPropStr(n, "full")
	return s
}

// FBGetMode is the browser's mode.
func FBGetMode(n *Node) int {
	if n == nil {
		return 0
	}
	return int(getPropNum(n, "mode"))
}

// FBIsMultiple reports whether the browser selects several files.
func FBIsMultiple(n *Node) bool {
	if n == nil {
		return false
	}
	return getPropNum(n, "multiple") != 0
}
