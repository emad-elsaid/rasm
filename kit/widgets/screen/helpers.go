// SPDX-License-Identifier: GPL-3.0-or-later

package screen

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/area"
	"github.com/emad-elsaid/bui-go/kit/widgets/areaheader"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/screenmodel"
)

// HeaderH returns the scaled default editor header height.
func HeaderH() int {
	return areaheader.HeaderH()
}

// Region holds the geometry and visibility of a child.
type Region = screenmodel.Region

// RegionOpts configures an editor region.
type RegionOpts = screenmodel.RegionOpts

// Region names as upstream sets them.
const (
	RegionHeader  = screenmodel.RegionHeader
	RegionToolbar = screenmodel.RegionToolbar
	RegionSidebar = screenmodel.RegionSidebar
	RegionFooter  = screenmodel.RegionFooter
	RegionWindow  = screenmodel.RegionWindow
)

// ScreenAreas is upstream's Screen.areas.
func ScreenAreas(s *Screen) []*area.Area {
	if s == nil {
		return nil
	}

	var areas []*area.Area

	for _, child := range s.Kids {
		a := kit.As[*area.Area](child)
		areas = append(areas, a)
	}

	return areas
}

// AreaByEditor is the first area showing editor, or nil.
func AreaByEditor(s *Screen, editor string) *area.Area {
	if s == nil {
		return nil
	}

	for _, child := range s.Kids {
		a := kit.As[*area.Area](child)
		if a.Editor() == editor {
			return a
		}
	}

	return nil
}

// AreasByEditor is every area showing editor.
func AreasByEditor(s *Screen, editor string) []*area.Area {
	if s == nil {
		return nil
	}

	var out []*area.Area

	for _, child := range s.Kids {
		a := kit.As[*area.Area](child)
		if a.Editor() == editor {
			out = append(out, a)
		}
	}

	return out
}

// SplitArea splits an area at factor and returns the new area.
func SplitArea(a *area.Area, axis int, factor float32) *area.Area {
	return kit.As[*area.Area](screenmodel.SplitArea(screenmodel.AreaOf(a), axis, factor))
}

// CreateArea makes an area showing editor: the first area on an empty screen, else a split of the last one.
func CreateArea(s *Screen, editor string, axis int, factor float32) *area.Area {
	return kit.As[*area.Area](screenmodel.CreateArea(screenmodel.ScreenOf(s), editor, axis, factor))
}

// JoinArea makes gone join into keep along their shared edge.
func JoinArea(first, second *area.Area) bool {
	return AreaJoin(first, second)
}

// DockArea moves area beside target (or into it with DockCenter).
func DockArea(area, dest *area.Area, where int, factor float32) bool {
	return AreaDock(area, dest, where, factor)
}

// SwapArea trades the two areas' places.
func SwapArea(first, second *area.Area) bool {
	return AreaSwap(first, second)
}

// CloseArea lets a neighbor take the area's place.
func CloseArea(area *area.Area) bool {
	return AreaClose(area)
}

// ApplyRegion applies o to node and returns it. One region of each type per area; "window" is the area's main region.
func ApplyRegion(child kit.Widget, o RegionOpts) kit.Widget {
	return screenmodel.ApplyRegion(child, o)
}

// AreaScreen is the screen the area is on, or nil.
func AreaScreen(a *area.Area) *Screen {
	return kit.As[*Screen](screenmodel.AreaScreen(screenmodel.AreaOf(a)))
}

// AreaRegionOf is the area's child of a region type ("window" for main).
func AreaRegionOf(a *area.Area, region string) kit.Widget {
	return screenmodel.AreaRegionOf(screenmodel.AreaOf(a), region)
}

// AreaFull is "", "maximized" or "focus".
func AreaFull(a *area.Area) string {
	return screenmodel.AreaFull(screenmodel.AreaOf(a))
}

// MaximizeArea enters Ctrl+Space maximized mode.
func MaximizeArea(a *area.Area) {
	if a != nil {
		a.SetFullMode(ScreenMaximized)
	}
}

// FocusArea enters Ctrl+Alt+Space focus mode.
func FocusArea(a *area.Area) {
	if a != nil {
		a.SetFullMode(ScreenFull)
	}
}

// RestoreArea leaves maximized/focus mode.
func RestoreArea(a *area.Area) {
	if a != nil {
		a.SetFullMode(ScreenNormal)
	}
}

// Screen states (bScreen.state).
const (
	ScreenNormal    = screenmodel.ScreenNormal
	ScreenMaximized = screenmodel.ScreenMaximized
	ScreenFull      = screenmodel.ScreenFull
)

// Screen layout axes (BK_AXIS_H / BK_AXIS_V).
const (
	AxisH = screenmodel.AxisH
	AxisV = screenmodel.AxisV
)

// Dock targets (BK_DOCK_*).
const (
	DockLeft   = screenmodel.DockLeft
	DockRight  = screenmodel.DockRight
	DockTop    = screenmodel.DockTop
	DockBottom = screenmodel.DockBottom
	DockCenter = screenmodel.DockCenter
)

// Area events identify splits, closures and drags outside the window.
const (
	AreaNew    = screenmodel.AreaNew
	AreaClosed = screenmodel.AreaClosed
	AreaWindow = screenmodel.AreaWindow
)

// AreaJoin is BK_area_join: gone joins into keep along an edge.
func AreaJoin(keep, gone *area.Area) bool {
	return screenmodel.AreaJoin(screenmodel.AreaOf(keep), screenmodel.AreaOf(gone))
}

// AreaDock moves an area beside the target or replaces it with DockCenter.
func AreaDock(area, target *area.Area, where int, factor float32) bool {
	return screenmodel.AreaDock(screenmodel.AreaOf(area), screenmodel.AreaOf(target), where, factor)
}

// AreaSwap is BK_area_swap: the two areas trade places.
func AreaSwap(a, b *area.Area) bool {
	return screenmodel.AreaSwap(screenmodel.AreaOf(a), screenmodel.AreaOf(b))
}

// AreaClose is BK_area_close: a neighbor takes its place; false with none.
func AreaClose(area *area.Area) bool {
	return screenmodel.AreaClose(screenmodel.AreaOf(area))
}

// RegionSetName assigns a region type unless the area already has one of that type.
func RegionSetName(w kit.Widget, v string) bool {
	return screenmodel.RegionSetName(w, v)
}

// Region types (eRegion_Type), in the order regions lay out.
const (
	RgnHeader     = screenmodel.RgnHeader
	RgnToolHeader = screenmodel.RgnToolHeader
	RgnFooter     = screenmodel.RgnFooter
	RgnAssetShelf = screenmodel.RgnAssetShelf
	RgnChannels   = screenmodel.RgnChannels
	RgnNavBar     = screenmodel.RgnNavBar
	RgnTools      = screenmodel.RgnTools
	RgnUI         = screenmodel.RgnUI
	RgnExecute    = screenmodel.RgnExecute
	RgnHUD        = screenmodel.RgnHUD
	RgnWindow     = screenmodel.RgnWindow
	RgnNum        = screenmodel.RgnNum
)

// Region alignments (eRegion_Type's ARegion.alignment).
const (
	RgnAlignNone   = screenmodel.RgnAlignNone
	RgnAlignTop    = screenmodel.RgnAlignTop
	RgnAlignBottom = screenmodel.RgnAlignBottom
	RgnAlignLeft   = screenmodel.RgnAlignLeft
	RgnAlignRight  = screenmodel.RgnAlignRight
	RgnAlignFloat  = screenmodel.RgnAlignFloat
)

// Region flags (RGN_FLAG_*).
const (
	RgnFlagHidden       = screenmodel.RgnFlagHidden
	RgnFlagTooSmall     = screenmodel.RgnFlagTooSmall
	RgnFlagNoUserResize = screenmodel.RgnFlagNoUserResize
	RgnFlagSizeClampX   = screenmodel.RgnFlagSizeClampX
	RgnFlagSizeClampY   = screenmodel.RgnFlagSizeClampY
)

// RegionName returns the node's region type, or an empty string for a non-region.
func RegionName(w kit.Widget) string {
	return screenmodel.RegionName(w)
}

// RegionSetSide aligns a region to a side supported by its type.
func RegionSetSide(w kit.Widget, side string) bool {
	return screenmodel.RegionSetSide(w, side)
}

// RegionSide returns the region's alignment name.
func RegionSide(w kit.Widget) string {
	return screenmodel.RegionSide(w)
}

// RegionSetHotkey binds a toggle shortcut or clears it with an empty string.
func RegionSetHotkey(w kit.Widget, hotkey string) bool {
	return screenmodel.RegionSetHotkey(w, hotkey)
}

// RegionHotkey returns the region's toggle shortcut.
func RegionHotkey(w kit.Widget) string {
	return screenmodel.RegionHotkey(w)
}

// RegionSetSize sets the region's thickness in pixels, respecting fixed heights.
func RegionSetSize(w kit.Widget, px int) bool {
	return screenmodel.RegionSetSize(w, px)
}

// RegionSize returns the region's current thickness in pixels.
func RegionSize(w kit.Widget) int {
	return screenmodel.RegionSize(w)
}

// RegionSetMaxSize caps a region's size in pixels.
func RegionSetMaxSize(w kit.Widget, px int) bool {
	return screenmodel.RegionSetMaxSize(w, px)
}

// RegionMaxSize returns the region's resize limit in pixels.
func RegionMaxSize(w kit.Widget) int {
	return screenmodel.RegionMaxSize(w)
}

// RegionSetHidden hides or shows a region.
func RegionSetHidden(w kit.Widget, hidden bool) bool {
	return screenmodel.RegionSetHidden(w, hidden)
}

// RegionHidden reports whether a region is hidden.
func RegionHidden(w kit.Widget) bool {
	return screenmodel.RegionHidden(w)
}

// RegionSetOverlap enables overlap only for region types that support it.
func RegionSetOverlap(w kit.Widget, on bool) bool {
	return screenmodel.RegionSetOverlap(w, on)
}

// RegionOverlap reports whether the region is configured to overlap the window.
func RegionOverlap(w kit.Widget) bool {
	return screenmodel.RegionOverlap(w)
}

// RegionSetResizable allows or prevents user resizing.
func RegionSetResizable(w kit.Widget, on bool) bool {
	return screenmodel.RegionSetResizable(w, on)
}

// RegionResizable reports whether the user can resize the region.
func RegionResizable(w kit.Widget) bool {
	return screenmodel.RegionResizable(w)
}
