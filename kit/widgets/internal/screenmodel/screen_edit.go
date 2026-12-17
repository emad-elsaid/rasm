// Editing the screen layout: split, join, close, swap, dock, maximize.
// Faithful port of upstream kit/intern/screen/screen_edit.c
// (screen_edit.cc and screen_ops.cc's area_docking_apply).
//
// Where Blender copies or swaps an area's space data, the kit moves the
// area nodes instead: their contents belong to the host, which fills new
// areas when told (BK_EV_AREA).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package screenmodel

import (
	"math"

	"github.com/emad-elsaid/bui-go/kit"
)

func screenHeadersize(rd *kit.Renderer) int {
	// ED_area_headersize: accommodate widget and padding
	return rd.Unit() + int(rd.Scale()*headerPaddingY)
}

// windowRect is screen_window_rect.
func (screen *Screen) windowRect() kit.Rect {
	w, h := screen.W, screen.H
	if w < 2 || h < 2 { // not laid out yet: the size the vertices were made at
		w, h = 0, 0
		for _, v := range screen.verts {
			w = max(w, v.x+1)
			h = max(h, v.y+1)
		}
	}

	return kit.Rect{Xmin: 0, Xmax: w, Ymin: 0, Ymax: h}
}

// changed is screen_changed: relayout, then BK_EV_AREA for the areas
// the edit made, then BK_EV_CHANGE.
func (screen *Screen) changed() {
	kit.Relayout(screen)
	kit.Invalidate(screen)
	// Each notice is taken before it is sent; the areas are looked at again
	// after each one (a handler may edit the screen again).
	for i := 0; i < len(screen.Kids); i++ {
		area := screen.area(i)
		if area.newPending {
			area.newPending = false
			kit.Emit(screen, kit.EvArea, nil, float64(i), AreaNew)
			i = -1
		}
	}
	kit.Emit(screen, kit.EvChange, nil, 0, 0)
}

func (screen *Screen) areaIndex(area *Area) int {
	for i, c := range screen.areas {
		if c == area {
			return i
		}
	}

	return -1
}

func (screen *Screen) attachArea(area *Area, v1, v2, v3, v4 *scrVert) {
	area.v1, area.v2, area.v3, area.v4 = v1, v2, v3, v4
	if area.Parent != &screen.Base {
		screen.Add(area)
	}
}

// addArea is screen_addarea + ED_area_data_copy: a new area showing
// the same editor, which the host fills.
func (screen *Screen) addArea(src *Area, v1, v2, v3, v4 *scrVert) *Area {
	newa := screen.newArea(src.Editor())
	screen.attachArea(newa, v1, v2, v3, v4)

	return newa
}

// freeArea is screen_area_free: the area left the screen.
func (screen *Screen) freeArea(area *Area) {
	if screen.active == area {
		screen.active = nil
	}
	if screen.jd.sa1 == area {
		screen.jd.sa1 = nil
	}
	if screen.jd.sa2 == area {
		screen.jd.sa2 = nil
	}
	if area.closing {
		return // the host is removing it, or a close handler is closing it already
	}
	index := screen.areaIndex(area)
	retained := area.Retained
	// the close handler may drop the host's last hold
	attached := area.Parent == &screen.Base
	area.closing = true
	if index >= 0 && !area.newPending { // the host never heard of one made now
		kit.Emit(area, kit.EvArea, nil, float64(index), AreaClosed)
	}
	area.newPending = false
	if attached && area.Parent == &screen.Base {
		screen.Remove(area)
	}
	area.closing = false
	if attached && !retained {
		area.Free() // made here (a split): nobody else holds it
	}
}

// splitArea is area_split.
func (screen *Screen) splitArea(area *Area, dirAxis int, fac float32) *Area {
	if area == nil {
		return nil
	}
	windowRect := screen.windowRect()

	split := screen.splitPoint(&area.areaGeometry, &windowRect, dirAxis, fac)
	if split == 0 {
		return nil
	}

	var newa *Area
	if dirAxis == AxisH {
		newa = screen.splitHorizontal(area, split, fac)
	} else {
		sv1 := screen.addVertex(split, area.v1.y)
		sv2 := screen.addVertex(split, area.v2.y)
		screen.addEdge(area.v1, sv1)
		screen.addEdge(sv1, area.v4)
		screen.addEdge(area.v2, sv2)
		screen.addEdge(sv2, area.v3)
		screen.addEdge(sv1, sv2)
		if fac > 0.5 {
			// new areas: right
			newa = screen.addArea(area, sv1, sv2, area.v3, area.v4)
			// area left
			area.v3 = sv2
			area.v4 = sv1
		} else {
			// new areas: left
			newa = screen.addArea(area, area.v1, area.v2, sv2, sv1)
			// area right
			area.v1 = sv1
			area.v2 = sv2
		}
	}

	screen.removeDuplicateEdges()
	screen.removeUnusedEdges()
	newa.newPending = true // the host hears of it once the edit is done

	return newa
}

// orientationTo is area_getorientation: how b sits around a.
func (saA *Area) orientationTo(saB *Area) int {
	if saA == nil || saB == nil || saA == saB {
		return dirNone
	}

	return saA.orientation(&saB.areaGeometry, kit.RendererOf(saA))
}

func (saA *areaGeometry) orientation(saB *areaGeometry, rd *kit.Renderer) int {
	leftA, rightA := saA.v1.x, saA.v3.x
	topA, bottomA := saA.v3.y, saA.v1.y
	leftB, rightB := saB.v1.x, saB.v3.x
	topB, bottomB := saB.v3.y, saB.v1.y

	// How much these areas share a common edge.
	overlapX := min(rightA, rightB) - max(leftA, leftB)
	overlapY := min(topA, topB) - max(bottomA, bottomB)

	// Minimum overlap required.
	minX := min(min(int(areaJointolenceX(rd)), rightA-leftA), rightB-leftB)
	minY := min(min(int(areaJointolenceY(rd)), topA-bottomA), topB-bottomB)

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

// offsetsTo is area_getoffsets.
func (saA *Area) offsetsTo(saB *Area, dir int) (offset1, offset2 int) {
	if saA == nil || saB == nil {
		return math.MaxInt32, math.MaxInt32
	}

	return saA.offsets(&saB.areaGeometry, dir)
}

func (saA *areaGeometry) offsets(saB *areaGeometry, dir int) (offset1, offset2 int) {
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

// vertsAlign is screen_verts_halign / _valign: verts on one
// coordinate move to the other.
func (screen *Screen) vertsAlign(horizontal bool, from, to int) {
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

// areasCanAlign is screen_areas_can_align.
func (screen *Screen) areasCanAlign(sa1, sa2 *Area, dir int) bool {
	return screen.areasCanAlignGeom(&sa1.areaGeometry, &sa2.areaGeometry, sa1, sa2, dir)
}

// areasCanAlignGeom compares the proposed geometry with the unaffected neighbors.
func (screen *Screen) areasCanAlignGeom(sa1, sa2 *areaGeometry, skip1, skip2 *Area, dir int) bool {
	if dir == dirNone {
		return false
	}
	offset1, offset2 := sa1.offsets(sa2, dir)
	tolerance := int(areaJointolenceX(kit.RendererOf(screen))) // the C casts the join tolerances
	if dirIsHorizontal(dir) {
		tolerance = int(areaJointolenceY(kit.RendererOf(screen)))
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

	for _, area := range screen.areas {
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

// areasAlign is screen_areas_align: adjust all screen edges to allow
// joining two areas.
func (screen *Screen) areasAlign(sa1, sa2 *Area, dir int) bool {
	if !screen.areasCanAlign(sa1, sa2, dir) {
		return false
	}
	if dirIsHorizontal(dir) {
		// horizontal join, use average for new top and bottom.
		top := (sa1.v2.y + sa2.v2.y) / 2
		bottom := (sa1.v4.y + sa2.v4.y) / 2
		screen.vertsAlign(false, sa1.v2.y, top)
		screen.vertsAlign(false, sa1.v4.y, bottom)
		screen.vertsAlign(false, sa2.v2.y, top)
		screen.vertsAlign(false, sa2.v4.y, bottom)
	} else {
		// Vertical join, use averages for new left and right.
		left := (sa1.v1.x + sa2.v1.x) / 2
		right := (sa1.v3.x + sa2.v3.x) / 2
		screen.vertsAlign(true, sa1.v1.x, left)
		screen.vertsAlign(true, sa1.v3.x, right)
		screen.vertsAlign(true, sa2.v1.x, left)
		screen.vertsAlign(true, sa2.v3.x, right)
	}

	return true
}

// areaJoinAligned is screen_area_join_aligned: a simple join of two
// aligned areas.
func (screen *Screen) areaJoinAligned(sa1, sa2 *Area) bool {
	dir := sa1.orientationTo(sa2)
	if !screen.areasAlign(sa1, sa2, dir) {
		return false
	}

	switch dir {
	case dirW: // sa1 to right of sa2 = West.
		sa1.v1 = sa2.v1
		sa1.v2 = sa2.v2
		screen.addEdge(sa1.v2, sa1.v3)
		screen.addEdge(sa1.v1, sa1.v4)
	case dirN: // sa1 to bottom of sa2 = North.
		sa1.v2 = sa2.v2
		sa1.v3 = sa2.v3
		screen.addEdge(sa1.v1, sa1.v2)
		screen.addEdge(sa1.v3, sa1.v4)
	case dirE: // sa1 to left of sa2 = East.
		sa1.v3 = sa2.v3
		sa1.v4 = sa2.v4
		screen.addEdge(sa1.v2, sa1.v3)
		screen.addEdge(sa1.v1, sa1.v4)
	case dirS: // sa1 on top of sa2 = South.
		sa1.v1 = sa2.v1
		sa1.v4 = sa2.v4
		screen.addEdge(sa1.v1, sa1.v2)
		screen.addEdge(sa1.v3, sa1.v4)
	}
	screen.freeArea(sa2)

	return true
}

// trimArea is screen_area_trim: slice off and return a new area.
// reverse gives right/bottom rather than left/top.
func (screen *Screen) trimArea(area **Area, size int, dir int, reverse bool) *Area {
	vertical := dirIsVertical(dir)
	tolerance := areaJointolenceX(kit.RendererOf(screen))
	if !vertical {
		tolerance = areaJointolenceY(kit.RendererOf(screen))
	}
	if float32(kit.AbsInt(size)) < tolerance {
		return nil
	}
	a := *area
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
	newsa := screen.splitArea(*area, axis, fac)
	if newsa == nil {
		return nil // too narrow to slice: nothing to swap
	}
	// area_split always returns the smallest of the two: maybe swap.
	if ((fac > 0.5) == vertical) != reverse {
		*area, newsa = newsa, *area
	}

	return newsa
}

// trimmedCopy previews a trim without modifying shared vertices.
func (screen *Screen) trimmedCopy(a *areaGeometry, size, dir int, reverse bool) *areaGeometry {
	v := [4]scrVert{*a.v1, *a.v2, *a.v3, *a.v4}
	c := areaGeometry{&v[0], &v[1], &v[2], &v[3]}
	vertical := dirIsVertical(dir)
	tolerance := areaJointolenceX(kit.RendererOf(screen))
	if !vertical {
		tolerance = areaJointolenceY(kit.RendererOf(screen))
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
	windowRect := screen.windowRect()
	split := screen.splitPoint(a, &windowRect, axis, fac)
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

// areaJoinCanAlign is whether the trimmed areas will align, checked before anything is split.
func (screen *Screen) areaJoinCanAlign(sa1, sa2 *Area, dir, offset1, offset2 int) bool {
	g1, g2 := &sa1.areaGeometry, &sa2.areaGeometry
	if offset1 > 0 {
		g2 = screen.trimmedCopy(g2, offset1, dir, false)
	} else {
		g1 = screen.trimmedCopy(g1, offset1, dir, false)
	}
	if offset2 > 0 {
		g1 = screen.trimmedCopy(g1, offset2, dir, true)
	} else {
		g2 = screen.trimmedCopy(g2, offset2, dir, true)
	}

	return screen.areasCanAlignGeom(g1, g2, sa1, sa2, g1.orientation(g2, kit.RendererOf(sa1)))
}

// joinAreasEx is screen_area_join_ex: join any two neighboring
// areas, keeping the remainders that are over the minimum.
// Go addition: false without splitting anything when the trimmed areas cannot align.
func (screen *Screen) joinAreasEx(sa1, sa2 *Area, closeAllRemainders bool) bool {
	dir := sa1.orientationTo(sa2)
	if dir == dirNone {
		return false
	}
	offset1, offset2 := sa1.offsetsTo(sa2, dir)
	if !screen.areaJoinCanAlign(sa1, sa2, dir, offset1, offset2) {
		return false
	}

	// Split Left/Top into a new area if overhanging.
	var side1, side2 *Area
	if offset1 > 0 {
		side1 = screen.trimArea(&sa2, offset1, dir, false)
	} else {
		side1 = screen.trimArea(&sa1, offset1, dir, false)
	}
	// Split Right/Bottom into a new area if overhanging.
	if offset2 > 0 {
		side2 = screen.trimArea(&sa1, offset2, dir, true)
	} else {
		side2 = screen.trimArea(&sa2, offset2, dir, true)
	}

	// The two areas now line up, so join them.
	if !screen.areaJoinAligned(sa1, sa2) {
		return false
	}

	if closeAllRemainders || offset1 < 0 || offset2 > 0 {
		if side1 != nil {
			screen.closeArea(side1, sa1)
		}
		if side2 != nil {
			screen.closeArea(side2, sa1)
		}
	}
	if screen.active == sa2 {
		screen.active = nil
	}

	return true
}

// joinAreas is screen_area_join.
func (screen *Screen) joinAreas(sa1, sa2 *Area) bool {
	return screen.joinAreasEx(sa1, sa2, false)
}

// closeArea is screen_area_close.
func (screen *Screen) closeArea(area *Area, notArea *Area) bool {
	if area == nil {
		return false
	}
	var sa2 *Area
	bestAlignment := float32(0)

	for _, neighbor := range screen.areas {
		if neighbor == area || neighbor == notArea || neighbor.closing {
			continue
		}
		dir := area.orientationTo(neighbor)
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
				sa2 = neighbor
			}
		}
	}
	// Join from neighbor into this area to close it.
	return sa2 != nil && screen.joinAreasEx(sa2, area, true)
}

// swapAreas is area_swapspace: the kit swaps where the two areas are.
func (screen *Screen) swapAreas(a, b *Area) {
	a.v1, b.v1 = b.v1, a.v1
	a.v2, b.v2 = b.v2, a.v2
	a.v3, b.v3 = b.v3, a.v3
	a.v4, b.v4 = b.v4, a.v4
	a.totrct, b.totrct = b.totrct, a.totrct
	kit.Relayout(screen)
}

// areaDockingApply is area_docking_apply.
func (screen *Screen) areaDockingApply(sa1, sa2 *Area, dockTarget int, factor float32) bool {
	offset1, offset2 := sa1.offsetsTo(sa2,
		sa1.orientationTo(sa2))
	// Check before making changes.
	alignedNeighbors := offset1 == 0 && offset2 == 0
	sameArea := sa1 == sa2

	if dockTarget != DockCenter {
		dir, fac, farSide := dockSplit(dockTarget, factor)

		newa := screen.splitArea(sa2, dir, fac)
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
	if !alignedNeighbors || !screen.joinAreas(sa1, sa2) {
		// Move the source into the target's place and close what is left.
		screen.swapAreas(sa2, sa1)
		screen.closeArea(sa2, nil)
	}

	return true
}

// regionHiddenInFocus is region_hidden_in_focus: the regions focus mode hides.
func regionHiddenInFocus(typ int) bool {
	return typ == RgnUI || typ == RgnHeader || typ == RgnToolHeader || typ == RgnFooter ||
		typ == RgnTools || typ == RgnNavBar || typ == RgnExecute || typ == RgnAssetShelf
}

// stateApply is screen_state_apply: maximize or focus.
func (screen *Screen) stateApply(area *Area, state int) {
	if area.full == ScreenFull {
		for _, c := range area.Kids {
			if region := regionOf(c); region != nil {
				region.Flag = region.FlagFullscreen
			}
		}
	}
	if area.full != 0 {
		area.full = 0
		screen.state = ScreenNormal
	} else {
		screen.setAreaFullState(area, state)
	}

	for _, n := range screen.areas {
		shown := screen.state == ScreenNormal || n.full != 0
		n.SetLayoutVisible(shown)
	}
}

// stateToggle is screen_state_toggle: ED_screen_state_toggle, then
// tell the host.
func (screen *Screen) stateToggle(area *Area, state int) {
	screen.stateApply(area, state)
	screen.changed()
}

func (screen *Screen) splitHorizontal(area *Area, split int, fac float32) *Area {
	var newa *Area
	sv1 := screen.addVertex(area.v1.x, split)
	sv2 := screen.addVertex(area.v4.x, split)

	screen.addEdge(area.v1, sv1)
	screen.addEdge(sv1, area.v2)
	screen.addEdge(area.v3, sv2)
	screen.addEdge(sv2, area.v4)
	screen.addEdge(sv1, sv2)
	if fac > 0.5 {
		// new areas: top
		newa = screen.addArea(area, sv1, area.v2, area.v3, sv2)
		// area below
		area.v2 = sv1
		area.v3 = sv2
	} else {
		// new areas: bottom
		newa = screen.addArea(area, area.v1, sv1, sv2, area.v4)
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

func (screen *Screen) setAreaFullState(area *Area, state int) {
	for _, other := range screen.areas {
		if other.full != 0 {
			screen.stateApply(other, other.full) // one at a time
		}
	}
	if state == ScreenFull {
		// temporarily hide the side panels/header
		for _, c := range area.Kids {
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
