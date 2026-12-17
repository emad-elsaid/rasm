// Editing the screen layout: split, join, close, swap, dock, maximize.
// Faithful port of upstream kit/intern/screen/screen_edit.c
// (screen_edit.cc and screen_ops.cc's area_docking_apply).
//
// Where Blender copies or swaps an area's space data, the kit moves the
// area nodes instead: their contents belong to the host, which fills new
// areas when told (BK_EV_AREA).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package screen

import (
	"math"

	"github.com/emad-elsaid/bui-go/kit"
)

func screenHeadersize(rd *kit.Renderer) int {
	// ED_area_headersize: accommodate widget and padding
	return rd.Unit() + int(rd.Scale()*headerPaddingY)
}

// screenWindowRect is screen_window_rect.
func screenWindowRect(screenNode *kit.Node) kit.Rect {
	w, h := screenNode.W, screenNode.H
	if w < 2 || h < 2 { // not laid out yet: the size the vertices were made at
		w, h = 0, 0
		for _, v := range screenDataOf(screenNode).verts {
			w = max(w, v.x+1)
			h = max(h, v.y+1)
		}
	}

	return kit.Rect{Xmin: 0, Xmax: w, Ymin: 0, Ymax: h}
}

// screenChanged is screen_changed: relayout, then BK_EV_AREA for the areas
// the edit made, then BK_EV_CHANGE.
func screenChanged(screenNode *kit.Node) {
	kit.Relayout(screenNode)
	kit.Invalidate(screenNode)
	// Each notice is taken before it is sent; the areas are looked at again
	// after each one (a handler may edit the screen again).
	for i := 0; i < len(screenNode.Kids); i++ {
		area := areaOf(screenNode.Kids[i])
		if area.newPending {
			area.newPending = false
			kit.Emit(screenNode, kit.EvArea, nil, float64(i), AreaNew)
			i = -1
		}
	}
	kit.Emit(screenNode, kit.EvChange, nil, 0, 0)
}

func areaIndex(screenNode *kit.Node, areaNode *kit.Node) int {
	for i, c := range screenNode.Kids {
		if c == areaNode {
			return i
		}
	}

	return -1
}

func screenAreaAttach(screenNode *kit.Node, areaNode *kit.Node, v1, v2, v3, v4 *scrVert) {
	area := areaOf(areaNode)
	area.v1, area.v2, area.v3, area.v4 = v1, v2, v3, v4
	if areaNode.Parent != screenNode {
		screenNode.Add(areaNode)
	}
}

// screenAddarea is screen_addarea + ED_area_data_copy: a new area showing
// the same editor, which the host fills.
func screenAddarea(screenNode *kit.Node, src *kit.Node, v1, v2, v3, v4 *scrVert) *kit.Node {
	newa := NewArea("").BaseWidget()
	newa.Text = src.Text
	screenAreaAttach(screenNode, newa, v1, v2, v3, v4)

	return newa
}

// screenAreaFree is screen_area_free: the area left the screen.
func screenAreaFree(screenNode *kit.Node, areaNode *kit.Node) {
	screen := screenDataOf(screenNode)
	area := areaOf(areaNode)
	if screen.active == areaNode {
		screen.active = nil
	}
	if screen.jd.sa1 == areaNode {
		screen.jd.sa1 = nil
	}
	if screen.jd.sa2 == areaNode {
		screen.jd.sa2 = nil
	}
	if area.closing {
		return // the host is removing it, or a close handler is closing it already
	}
	index := areaIndex(screenNode, areaNode)
	ref := areaNode.Ref
	// the close handler may drop the host's last hold
	attached := areaNode.Parent == screenNode
	area.closing = true
	if index >= 0 && !area.newPending { // the host never heard of one made now
		kit.Emit(areaNode, kit.EvArea, nil, float64(index), AreaClosed)
	}
	area.newPending = false
	if attached && areaNode.Parent == screenNode {
		screenNode.Remove(areaNode)
	}
	area.closing = false
	if attached && ref == nil {
		areaNode.Free() // made here (a split): nobody else holds it
	}
}

// splitScreenArea is area_split.
func splitScreenArea(screenNode *kit.Node, areaNode *kit.Node, dirAxis int, fac float32) *kit.Node {
	if areaNode == nil {
		return nil
	}
	screen := screenDataOf(screenNode)
	area := areaOf(areaNode)
	windowRect := screenWindowRect(screenNode)

	split := screenGeomFindAreaSplitPoint(screenNode, area, &windowRect, dirAxis, fac)
	if split == 0 {
		return nil
	}

	var newa *kit.Node
	if dirAxis == AxisH {
		newa = splitHorizontal(screenNode, areaNode, split, fac)
	} else {
		sv1 := screenGeomVertexAdd(screen, split, area.v1.y)
		sv2 := screenGeomVertexAdd(screen, split, area.v2.y)
		screenGeomEdgeAdd(screen, area.v1, sv1)
		screenGeomEdgeAdd(screen, sv1, area.v4)
		screenGeomEdgeAdd(screen, area.v2, sv2)
		screenGeomEdgeAdd(screen, sv2, area.v3)
		screenGeomEdgeAdd(screen, sv1, sv2)
		if fac > 0.5 {
			// new areas: right
			newa = screenAddarea(screenNode, areaNode, sv1, sv2, area.v3, area.v4)
			// area left
			area.v3 = sv2
			area.v4 = sv1
		} else {
			// new areas: left
			newa = screenAddarea(screenNode, areaNode, area.v1, area.v2, sv2, sv1)
			// area right
			area.v1 = sv1
			area.v2 = sv2
		}
	}

	screenRemoveDoubleScredges(screen)
	screenRemoveUnusedScredges(screenNode)
	areaOf(newa).newPending = true // the host hears of it once the edit is done

	return newa
}

// areaGetorientation is area_getorientation: how b sits around a.
func areaGetorientation(saA, saB *areaData) int {
	if saA == nil || saB == nil || saA == saB {
		return dirNone
	}
	leftA, rightA := saA.v1.x, saA.v3.x
	topA, bottomA := saA.v3.y, saA.v1.y
	leftB, rightB := saB.v1.x, saB.v3.x
	topB, bottomB := saB.v3.y, saB.v1.y

	// How much these areas share a common edge.
	overlapX := min(rightA, rightB) - max(leftA, leftB)
	overlapY := min(topA, topB) - max(bottomA, bottomB)

	// Minimum overlap required.
	minX := min(min(int(areaJointolenceX(kit.RendererOf(saA.node))), rightA-leftA), rightB-leftB)
	minY := min(min(int(areaJointolenceY(kit.RendererOf(saA.node))), topA-bottomA), topB-bottomB)

	if topA == bottomB && overlapX >= minX {
		return dirN // saA to bottom of saB
	}
	if bottomA == topB && overlapX >= minX {
		return dirS // saA on top of saB
	}
	if leftA == rightB && overlapY >= minY {
		return dirW // saA to right of saB
	}
	if rightA == leftB && overlapY >= minY {
		return dirE // saA to left of saB
	}

	return dirNone
}

func areaJointolenceX(rd *kit.Renderer) float32 {
	return areaMinX * rd.Scale()
}

func areaJointolenceY(rd *kit.Renderer) float32 {
	return headerYUnscaled * rd.Scale()
}

func dirIsVertical(dir int) bool {
	return dir == dirN || dir == dirS
}

func dirIsHorizontal(dir int) bool {
	return dir == dirW || dir == dirE
}

// areaGetoffsets is area_getoffsets.
func areaGetoffsets(saA, saB *areaData, dir int) (offset1, offset2 int) {
	if saA == nil || saB == nil {
		return math.MaxInt32, math.MaxInt32
	}

	switch dir {
	case dirW: // West: sa on right and sa_b to the left.
		offset1 = saB.v3.y - saA.v2.y
		offset2 = saB.v4.y - saA.v1.y
	case dirN: // North: sa below and sa_b above.
		offset1 = saA.v2.x - saB.v1.x
		offset2 = saA.v3.x - saB.v4.x
	case dirE: // East: sa on left and sa_b to the right.
		offset1 = saB.v2.y - saA.v3.y
		offset2 = saB.v1.y - saA.v4.y
	case dirS: // South: sa above and sa_b below.
		offset1 = saA.v1.x - saB.v2.x
		offset2 = saA.v4.x - saB.v3.x
	default:
		offset1, offset2 = math.MaxInt32, math.MaxInt32
	}

	return offset1, offset2
}

// screenVertsAlign is screen_verts_halign / _valign: verts on one
// coordinate move to the other.
func screenVertsAlign(screen *screenData, horizontal bool, from, to int) {
	for _, v := range screen.verts {
		if horizontal {
			if v.x == from {
				v.x = to
			}
		} else if v.y == from {
			v.y = to
		}
	}
}

// screenAreasCanAlign is screen_areas_can_align.
func screenAreasCanAlign(screenNode *kit.Node, sa1, sa2 *areaData, dir int) bool {
	return screenAreasCanAlignGeom(screenNode, sa1, sa2, sa1, sa2, dir)
}

// screenAreasCanAlignGeom measures g1/g2 (maybe trimmed copies) against every area but skip1/skip2.
func screenAreasCanAlignGeom(screenNode *kit.Node, g1, g2, skip1, skip2 *areaData, dir int) bool {
	sa1, sa2 := g1, g2
	if dir == dirNone {
		return false
	}
	offset1, offset2 := areaGetoffsets(sa1, sa2, dir)
	tolerance := int(areaJointolenceX(kit.RendererOf(screenNode))) // the C casts the join tolerances
	if dirIsHorizontal(dir) {
		tolerance = int(areaJointolenceY(kit.RendererOf(screenNode)))
	}
	if kit.AbsInt(offset1) >= tolerance || kit.AbsInt(offset2) >= tolerance {
		return false // misalignment is too great
	}
	// Areas that are smaller than minimum sizes, sharing an edge to be moved.
	vertical := dirIsVertical(dir)
	lo, hi := min(sa1.v1.y, sa2.v1.y), max(sa1.v3.y, sa2.v3.y)
	if vertical {
		lo, hi = min(sa1.v1.x, sa2.v1.x), max(sa1.v3.x, sa2.v3.x)
	}

	for _, otherNode := range screenNode.Kids {
		area := areaOf(otherNode)
		if area == skip1 || area == skip2 {
			continue
		}
		a1, a3 := area.v1.y, area.v3.y
		if vertical {
			a1, a3 = area.v1.x, area.v3.x
		}
		if a3-a1 < tolerance && (a1 == lo || a3 == hi) {
			return false // a narrow area interferes
		}
	}

	return true
}

// screenAreasAlign is screen_areas_align: adjust all screen edges to allow
// joining two areas.
func screenAreasAlign(screenNode *kit.Node, sa1, sa2 *areaData, dir int) bool {
	if !screenAreasCanAlign(screenNode, sa1, sa2, dir) {
		return false
	}
	screen := screenDataOf(screenNode)
	if dirIsHorizontal(dir) {
		// horizontal join, use average for new top and bottom.
		top := (sa1.v2.y + sa2.v2.y) / 2
		bottom := (sa1.v4.y + sa2.v4.y) / 2
		screenVertsAlign(screen, false, sa1.v2.y, top)
		screenVertsAlign(screen, false, sa1.v4.y, bottom)
		screenVertsAlign(screen, false, sa2.v2.y, top)
		screenVertsAlign(screen, false, sa2.v4.y, bottom)
	} else {
		// Vertical join, use averages for new left and right.
		left := (sa1.v1.x + sa2.v1.x) / 2
		right := (sa1.v3.x + sa2.v3.x) / 2
		screenVertsAlign(screen, true, sa1.v1.x, left)
		screenVertsAlign(screen, true, sa1.v3.x, right)
		screenVertsAlign(screen, true, sa2.v1.x, left)
		screenVertsAlign(screen, true, sa2.v3.x, right)
	}

	return true
}

// screenAreaJoinAligned is screen_area_join_aligned: a simple join of two
// aligned areas.
func screenAreaJoinAligned(screenNode *kit.Node, n1, n2 *kit.Node) bool {
	screen := screenDataOf(screenNode)
	sa1, sa2 := areaOf(n1), areaOf(n2)
	dir := areaGetorientation(sa1, sa2)
	if !screenAreasAlign(screenNode, sa1, sa2, dir) {
		return false
	}

	switch dir {
	case dirW: // sa1 to right of sa2 = West.
		sa1.v1 = sa2.v1
		sa1.v2 = sa2.v2
		screenGeomEdgeAdd(screen, sa1.v2, sa1.v3)
		screenGeomEdgeAdd(screen, sa1.v1, sa1.v4)
	case dirN: // sa1 to bottom of sa2 = North.
		sa1.v2 = sa2.v2
		sa1.v3 = sa2.v3
		screenGeomEdgeAdd(screen, sa1.v1, sa1.v2)
		screenGeomEdgeAdd(screen, sa1.v3, sa1.v4)
	case dirE: // sa1 to left of sa2 = East.
		sa1.v3 = sa2.v3
		sa1.v4 = sa2.v4
		screenGeomEdgeAdd(screen, sa1.v2, sa1.v3)
		screenGeomEdgeAdd(screen, sa1.v1, sa1.v4)
	case dirS: // sa1 on top of sa2 = South.
		sa1.v1 = sa2.v1
		sa1.v4 = sa2.v4
		screenGeomEdgeAdd(screen, sa1.v1, sa1.v2)
		screenGeomEdgeAdd(screen, sa1.v3, sa1.v4)
	}
	screenAreaFree(screenNode, n2)

	return true
}

// screenAreaTrim is screen_area_trim: slice off and return a new area.
// reverse gives right/bottom rather than left/top.
func screenAreaTrim(screenNode *kit.Node, area **kit.Node, size int, dir int, reverse bool) *kit.Node {
	vertical := dirIsVertical(dir)
	tolerance := areaJointolenceX(kit.RendererOf(screenNode))
	if !vertical {
		tolerance = areaJointolenceY(kit.RendererOf(screenNode))
	}
	if float32(kit.AbsInt(size)) < tolerance {
		return nil
	}
	a := areaOf(*area)
	span := a.v3.y - a.v1.y
	if vertical {
		span = a.v3.x - a.v1.x
	}
	fac := float32(kit.AbsInt(size)) / float32(span)
	if reverse == vertical {
		fac = 1 - fac
	}
	axis := AxisH
	if vertical {
		axis = AxisV
	}
	newsa := splitScreenArea(screenNode, *area, axis, fac)
	if newsa == nil {
		return nil // too narrow to slice: nothing to swap
	}
	// area_split always returns the smallest of the two: maybe swap.
	if ((fac > 0.5) == vertical) != reverse {
		*area, newsa = newsa, *area
	}

	return newsa
}

// screenAreaTrimmedCopy is the geometry screenAreaTrim would leave the area with, without touching the screen.
func screenAreaTrimmedCopy(screenNode *kit.Node, a *areaData, size, dir int, reverse bool) *areaData {
	c := *a
	v := [4]scrVert{*a.v1, *a.v2, *a.v3, *a.v4}
	c.v1, c.v2, c.v3, c.v4 = &v[0], &v[1], &v[2], &v[3]
	vertical := dirIsVertical(dir)
	tolerance := areaJointolenceX(kit.RendererOf(screenNode))
	if !vertical {
		tolerance = areaJointolenceY(kit.RendererOf(screenNode))
	}
	if float32(kit.AbsInt(size)) < tolerance {
		return &c
	}
	span := a.v3.y - a.v1.y
	if vertical {
		span = a.v3.x - a.v1.x
	}
	fac := float32(kit.AbsInt(size)) / float32(span)
	if reverse == vertical {
		fac = 1 - fac
	}
	axis := AxisH
	if vertical {
		axis = AxisV
	}
	windowRect := screenWindowRect(screenNode)
	split := screenGeomFindAreaSplitPoint(screenNode, a, &windowRect, axis, fac)
	if split == 0 {
		return &c
	}

	keepLower := (fac > 0.5) != (((fac > 0.5) == vertical) != reverse)
	switch {
	case vertical && keepLower:
		c.v3.x, c.v4.x = split, split
	case vertical:
		c.v1.x, c.v2.x = split, split
	case keepLower:
		c.v2.y, c.v3.y = split, split
	default:
		c.v1.y, c.v4.y = split, split
	}

	return &c
}

// screenAreaJoinCanAlign is whether the trimmed areas will align, checked before anything is split.
func screenAreaJoinCanAlign(screenNode *kit.Node, sa1, sa2 *kit.Node, dir, offset1, offset2 int) bool {
	g1, g2 := areaOf(sa1), areaOf(sa2)
	if offset1 > 0 {
		g2 = screenAreaTrimmedCopy(screenNode, g2, offset1, dir, false)
	} else {
		g1 = screenAreaTrimmedCopy(screenNode, g1, offset1, dir, false)
	}
	if offset2 > 0 {
		g1 = screenAreaTrimmedCopy(screenNode, g1, offset2, dir, true)
	} else {
		g2 = screenAreaTrimmedCopy(screenNode, g2, offset2, dir, true)
	}

	return screenAreasCanAlignGeom(screenNode, g1, g2, areaOf(sa1), areaOf(sa2), areaGetorientation(g1, g2))
}

// screenAreaJoinEx is screen_area_join_ex: join any two neighboring
// areas, keeping the remainders that are over the minimum.
// Go addition: false without splitting anything when the trimmed areas cannot align.
func screenAreaJoinEx(screenNode *kit.Node, sa1, sa2 *kit.Node, closeAllRemainders bool) bool {
	dir := areaGetorientation(areaOf(sa1), areaOf(sa2))
	if dir == dirNone {
		return false
	}
	offset1, offset2 := areaGetoffsets(areaOf(sa1), areaOf(sa2), dir)
	if !screenAreaJoinCanAlign(screenNode, sa1, sa2, dir, offset1, offset2) {
		return false
	}

	// Split Left/Top into a new area if overhanging.
	var side1, side2 *kit.Node
	if offset1 > 0 {
		side1 = screenAreaTrim(screenNode, &sa2, offset1, dir, false)
	} else {
		side1 = screenAreaTrim(screenNode, &sa1, offset1, dir, false)
	}
	// Split Right/Bottom into a new area if overhanging.
	if offset2 > 0 {
		side2 = screenAreaTrim(screenNode, &sa1, offset2, dir, true)
	} else {
		side2 = screenAreaTrim(screenNode, &sa2, offset2, dir, true)
	}

	// The two areas now line up, so join them.
	if !screenAreaJoinAligned(screenNode, sa1, sa2) {
		return false
	}

	if closeAllRemainders || offset1 < 0 || offset2 > 0 {
		if side1 != nil {
			screenAreaClose(screenNode, side1, sa1)
		}
		if side2 != nil {
			screenAreaClose(screenNode, side2, sa1)
		}
	}
	if screenDataOf(screenNode).active == sa2 {
		screenDataOf(screenNode).active = nil
	}

	return true
}

// screenAreaJoin is screen_area_join.
func screenAreaJoin(screenNode *kit.Node, sa1, sa2 *kit.Node) bool {
	return screenAreaJoinEx(screenNode, sa1, sa2, false)
}

// screenAreaClose is screen_area_close.
func screenAreaClose(screenNode *kit.Node, areaNode *kit.Node, notArea *kit.Node) bool {
	if areaNode == nil {
		return false
	}
	area := areaOf(areaNode)
	var sa2 *kit.Node
	bestAlignment := float32(0)

	for _, n := range screenNode.Kids {
		if n == areaNode || n == notArea || areaOf(n).closing {
			continue
		}
		neighbor := areaOf(n)
		dir := areaGetorientation(area, neighbor)
		if dir != dirNone {
			vertical := dirIsVertical(dir)
			areaLength := area.v3.y - area.v1.y
			arLength := neighbor.v3.y - neighbor.v1.y
			if vertical {
				areaLength = area.v3.x - area.v1.x
				arLength = neighbor.v3.x - neighbor.v1.x
			}
			alignment := float32(min(areaLength, arLength)) / float32(max(areaLength, arLength))
			if alignment > bestAlignment {
				bestAlignment = alignment
				sa2 = n
			}
		}
	}
	// Join from neighbor into this area to close it.
	return sa2 != nil && screenAreaJoinEx(screenNode, sa2, areaNode, true)
}

// areaSwapspace is area_swapspace: the kit swaps where the two areas are.
func areaSwapspace(screenNode *kit.Node, n1, n2 *kit.Node) {
	a, b := areaOf(n1), areaOf(n2)
	a.v1, b.v1 = b.v1, a.v1
	a.v2, b.v2 = b.v2, a.v2
	a.v3, b.v3 = b.v3, a.v3
	a.v4, b.v4 = b.v4, a.v4
	a.totrct, b.totrct = b.totrct, a.totrct
	kit.Relayout(screenNode)
}

// areaDockingApply is area_docking_apply.
func areaDockingApply(screenNode *kit.Node, sa1, sa2 *kit.Node, dockTarget int, factor float32) bool {
	offset1, offset2 := areaGetoffsets(areaOf(sa1), areaOf(sa2),
		areaGetorientation(areaOf(sa1), areaOf(sa2)))
	// Check before making changes.
	alignedNeighbors := offset1 == 0 && offset2 == 0
	sameArea := sa1 == sa2

	if dockTarget != DockCenter {
		dir, fac, farSide := dockSplit(dockTarget, factor)

		newa := splitScreenArea(screenNode, sa2, dir, fac)
		if newa == nil {
			return false
		}
		// area_split hands back the right/top part when fac > 0.5 and the
		// left/bottom one otherwise: pick the half on the docked side.
		if (fac > 0.5) == farSide {
			sa2 = newa
		}
	}
	if sameArea {
		return true
	}
	if !alignedNeighbors || !screenAreaJoin(screenNode, sa1, sa2) {
		// Move the source into the target's place and close what is left.
		areaSwapspace(screenNode, sa2, sa1)
		screenAreaClose(screenNode, sa2, nil)
	}

	return true
}

// regionHiddenInFocus is region_hidden_in_focus: the regions focus mode hides.
func regionHiddenInFocus(typ int) bool {
	return typ == RgnUI || typ == RgnHeader || typ == RgnToolHeader || typ == RgnFooter ||
		typ == RgnTools || typ == RgnNavBar || typ == RgnExecute || typ == RgnAssetShelf
}

// screenStateApply is screen_state_apply: maximize or focus.
func screenStateApply(screenNode *kit.Node, areaNode *kit.Node, state int) {
	screen := screenDataOf(screenNode)
	area := areaOf(areaNode)
	if area.full == ScreenFull {
		for _, c := range areaNode.Kids {
			if region := regionOf(c); region != nil {
				region.Flag = region.FlagFullscreen
			}
		}
	}
	if area.full != 0 {
		area.full = 0
		screen.state = ScreenNormal
	} else {
		maximizeArea(screenNode, areaNode, state)
	}

	for _, n := range screenNode.Kids {
		shown := screen.state == ScreenNormal || areaOf(n).full != 0
		if shown {
			n.Flags |= kit.NFVisible
		} else {
			n.Flags &^= kit.NFVisible
		}
	}
}

// screenStateToggle is screen_state_toggle: ED_screen_state_toggle, then
// tell the host.
func screenStateToggle(screenNode *kit.Node, areaNode *kit.Node, state int) {
	screenStateApply(screenNode, areaNode, state)
	screenChanged(screenNode)
}

func splitHorizontal(screenNode, areaNode *kit.Node, split int, fac float32) *kit.Node {
	screen := screenDataOf(screenNode)
	area := areaOf(areaNode)
	var newa *kit.Node
	sv1 := screenGeomVertexAdd(screen, area.v1.x, split)
	sv2 := screenGeomVertexAdd(screen, area.v4.x, split)

	screenGeomEdgeAdd(screen, area.v1, sv1)
	screenGeomEdgeAdd(screen, sv1, area.v2)
	screenGeomEdgeAdd(screen, area.v3, sv2)
	screenGeomEdgeAdd(screen, sv2, area.v4)
	screenGeomEdgeAdd(screen, sv1, sv2)
	if fac > 0.5 {
		// new areas: top
		newa = screenAddarea(screenNode, areaNode, sv1, area.v2, area.v3, sv2)
		// area below
		area.v2 = sv1
		area.v3 = sv2
	} else {
		// new areas: bottom
		newa = screenAddarea(screenNode, areaNode, area.v1, sv1, sv2, area.v4)
		// area above
		area.v1 = sv1
		area.v4 = sv2
	}

	return newa
}

func dockSplit(dockTarget int, factor float32) (int, float32, bool) {
	dir := AxisH
	if dockTarget == DockLeft || dockTarget == DockRight {
		dir = AxisV
	}
	farSide := dockTarget == DockRight || dockTarget == DockTop
	fac := factor
	if farSide {
		fac = 1 - factor
	}
	if farSide && fac == 0.5 {
		fac = math.Nextafter32(0.5, 1) // a tie would hand back the near half
	}

	return dir, fac, farSide
}

func maximizeArea(screenNode, areaNode *kit.Node, state int) {
	screen := screenDataOf(screenNode)

	area := areaOf(areaNode)
	for _, otherNode := range screenNode.Kids {
		other := areaOf(otherNode)
		if other.full != 0 {
			screenStateApply(screenNode, other.node, other.full) // one at a time
		}
	}
	if state == ScreenFull {
		// temporarily hide the side panels/header
		for _, c := range areaNode.Kids {
			region := regionOf(c)
			if region == nil {
				continue
			}
			region.FlagFullscreen = region.Flag
			if regionHiddenInFocus(region.Type) {
				region.Flag |= RgnFlagHidden
			}
		}
	}
	area.full = state
	screen.state = state
}
