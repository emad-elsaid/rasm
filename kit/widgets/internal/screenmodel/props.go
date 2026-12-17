// SPDX-License-Identifier: GPL-3.0-or-later

package screenmodel

import "github.com/emad-elsaid/bui-go/kit"

func regionForUpdate(w kit.Widget) (*kit.Base, *Region) {
	n := kit.BaseOf(w)
	kit.Stale(n)

	return n, regionProps(n)
}

// RegionName returns the node's region type, or an empty string for a non-region.
func RegionName(w kit.Widget) string {
	n := kit.BaseOf(w)
	if r := regionProps(n); r != nil {
		return regionTypeInfo(r.Type).Name
	}
	if n != nil && rgnOf(n) != nil {
		return RegionWindow
	}

	return ""
}

// RegionSetSide aligns a region to a side supported by its type.
func RegionSetSide(w kit.Widget, side string) bool {
	n, r := regionForUpdate(w)
	alignment := sideFromName(side)
	if r == nil || alignment < 0 || regionTypeInfo(r.Type).AlignMask&(1<<alignment) == 0 {
		return false
	}
	r.Alignment = alignment
	regionPropsChanged(n)

	return true
}

// RegionSide returns the region's alignment name.
func RegionSide(w kit.Widget) string {
	if r := regionProps(kit.BaseOf(w)); r != nil {
		return sideName(r.Alignment)
	}

	return ""
}

// RegionSetHotkey binds a toggle shortcut or clears it with an empty string.
func RegionSetHotkey(w kit.Widget, hotkey string) bool {
	n, r := regionForUpdate(w)
	if r == nil {
		return false
	}
	if _, keysym := kit.ComboParse(hotkey); hotkey != "" && keysym == "" {
		return false
	}
	r.Key = hotkey[:min(len(hotkey), 23)] // char key[24]
	regionPropsChanged(n)

	return true
}

// RegionHotkey returns the region's toggle shortcut.
func RegionHotkey(w kit.Widget) string {
	if r := regionProps(kit.BaseOf(w)); r != nil {
		return r.Key
	}

	return ""
}

// RegionSetSize sets the region's thickness in pixels, respecting fixed heights.
func RegionSetSize(w kit.Widget, px int) bool {
	n, r := regionForUpdate(w)
	if r == nil || px < 0 || px > 10000 || r.Alignment == RgnAlignFloat {
		return false
	}
	if regionAxisX(r) {
		r.SizeX = px
	} else if !regionTypeInfo(r.Type).FixedHeight {
		r.SizeY = px
	}
	regionPropsChanged(n)

	return true
}

// RegionSize returns the region's current thickness in pixels.
func RegionSize(w kit.Widget) int {
	r := regionProps(kit.BaseOf(w))
	if r == nil {
		return 0
	}
	if regionAxisX(r) {
		return r.SizeX
	}

	return r.SizeY
}

// RegionSetMaxSize caps a region's size in pixels.
func RegionSetMaxSize(w kit.Widget, px int) bool {
	n, r := regionForUpdate(w)
	if r == nil || px < 0 || px > 10000 {
		return false
	}
	r.MaxSize = px
	regionPropsChanged(n)

	return true
}

// RegionMaxSize returns the region's resize limit in pixels.
func RegionMaxSize(w kit.Widget) int {
	if r := regionProps(kit.BaseOf(w)); r != nil {
		return r.MaxSize
	}

	return 0
}

// RegionSetHidden hides or shows a region.
func RegionSetHidden(w kit.Widget, hidden bool) bool {
	n, r := regionForUpdate(w)
	if r == nil {
		return false
	}
	if hidden {
		r.Flag |= RgnFlagHidden
	} else {
		r.Flag &^= RgnFlagHidden
	}
	regionPropsChanged(n)

	return true
}

// RegionHidden reports whether a region is hidden.
func RegionHidden(w kit.Widget) bool {
	r := regionProps(kit.BaseOf(w))

	return r != nil && regionIsHidden(r)
}

// RegionSetOverlap enables overlap only for region types that support it.
func RegionSetOverlap(w kit.Widget, on bool) bool {
	n, r := regionForUpdate(w)
	if r == nil || on && !regionTypeInfo(r.Type).Overlap {
		return false
	}
	r.OverlapOff = !on
	regionPropsChanged(n)

	return true
}

// RegionOverlap reports whether the region is configured to overlap the window.
func RegionOverlap(w kit.Widget) bool {
	r := regionProps(kit.BaseOf(w))

	return r != nil && regionTypeInfo(r.Type).Overlap && !r.OverlapOff
}

// RegionSetResizable allows or prevents user resizing.
func RegionSetResizable(w kit.Widget, on bool) bool {
	n, r := regionForUpdate(w)
	if r == nil {
		return false
	}
	if on {
		r.Flag &^= RgnFlagNoUserResize
	} else {
		r.Flag |= RgnFlagNoUserResize
	}
	regionPropsChanged(n)

	return true
}

// RegionResizable reports whether the user can resize the region.
func RegionResizable(w kit.Widget) bool {
	r := regionProps(kit.BaseOf(w))

	return r != nil && r.Flag&RgnFlagNoUserResize == 0
}
