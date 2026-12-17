// The screen's interactive operators.
// Faithful port of upstream kit/intern/screen/screen_ops.c
// (screen_ops.cc: area_move, actionzone, area_join, area_swap,
// area_close, region_scale, the area/header menus, screen_full_area and
// edge_merge).
//
// Blender's WM cursors map onto the kit's: X/Y move to EW/NS, the split
// and arrow cursors to NS/EW/move, swap to move, stop to not-allowed,
// pick-area and edit to crosshair.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package screen

import (
	"math"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
)

func eventSpace(space kit.Rect, e *kit.InputEvent) (x, y int) {
	return spaceFromWindow(space, e.X, e.Y)
}

func (screen *Screen) bounds() kit.Rect {
	return screen.windowRect()
}

func (screen *Screen) edgeAt(x, y int) *scrEdge {
	rect := screen.bounds()

	return screen.activeEdge(&rect,
		x,
		y,
		int(borderPadding(kit.RendererOf(screen))),
	)
}

// areasAtEdge is screen_area_edge_from_cursor: the areas on
// both sides of the edge under the cursor.
func (screen *Screen) areasAtEdge(x, y int) (actedge *scrEdge, sa1, sa2 *Area) {
	rect := screen.bounds()
	actedge = screen.activeEdge(&rect, x, y, 2)
	if actedge == nil {
		return nil, nil, nil
	}
	borderWidth := int(4 * kit.RendererOf(screen).Scale())
	if screenGeomEdgeIsHorizontal(actedge) {
		sa1 = screen.areaAt(x, y+borderWidth)
		sa2 = screen.areaAt(x, y-borderWidth)
	} else {
		sa1 = screen.areaAt(x+borderWidth, y)
		sa2 = screen.areaAt(x-borderWidth, y)
	}

	return actedge, sa1, sa2
}

func (screen *Screen) redraw() {
	kit.Relayout(screen)
	kit.Invalidate(screen)
}

// -- move area edge (SCREEN_OT_area_move) ------------------------------

func (screen *Screen) areaMoveLimits(dirAxis int) (bigger, smaller int) {
	// we check all areas and test for free space with MINSIZE
	bigger, smaller = 100000, 100000

	for _, area := range screen.areas {
		if dirAxis == AxisH {
			y1 := area.winY - screenHeadersize(kit.RendererOf(screen))
			// if top or down edge selected, test height
			if area.v1.editflag && area.v4.editflag {
				bigger = min(bigger, y1)
			} else if area.v2.editflag && area.v3.editflag {
				smaller = min(smaller, y1)
			}
			continue
		}
		x1 := area.winX - int(areaMinX*kit.RendererOf(screen).Scale()) - 1
		// if left or right edge selected, test width
		if area.v1.editflag && area.v2.editflag {
			bigger = min(bigger, x1)
		} else if area.v3.editflag && area.v4.editflag {
			smaller = min(smaller, x1)
		}
	}

	return bigger, smaller
}

func (screen *Screen) areaMoveSelect(actedge *scrEdge, extend bool) {
	rd := kit.RendererOf(screen)
	screen.md.canExtend = screen.edgeCanExtend(rd, actedge)
	if screen.md.canExtend && extend {
		screen.selectExtendedEdge(rd, actedge)
		screen.md.extending = true
	} else {
		screen.selectConnectedEdge(actedge)
		screen.md.extending = false
	}
	// vertices with flag == 1 are the ones that can be moved: to editflag
	for _, v := range screen.verts {
		v.editflag = v.flag
	}
	screen.md.bigger, screen.md.smaller = screen.areaMoveLimits(screen.md.dirAxis)
}

func (screen *Screen) areaMoveInit(x, y int, extend, snap bool) bool {
	actedge := screen.edgeAt(x, y)
	if actedge == nil {
		return false
	}
	_, screen.md.area1, screen.md.area2 = screen.areasAtEdge(x, y)
	if screenGeomEdgeIsHorizontal(actedge) {
		screen.md.dirAxis = AxisH
	} else {
		screen.md.dirAxis = AxisV
	}
	screen.md.origval = actedge.v1.y
	if screen.md.dirAxis == AxisV {
		screen.md.origval = actedge.v1.x
	}
	screen.md.x = x
	screen.md.y = y
	screen.areaMoveSelect(actedge, extend)
	if snap {
		screen.md.snapType = snapFractionAndAdjacent
	} else {
		screen.md.snapType = snapAreaGrid
	}
	screen.op = opMove
	screen.fadeAxis = screen.md.dirAxis
	if ctx := screen.Ctx(); ctx != nil {
		ctx.AnimBegin(screen) // AREA_MOVE_LINE_FADEIN
	}

	return true
}

// areaMoveReinit is area_move_reinit: changing to/from edge extension
// reinitializes everything.
func (screen *Screen) areaMoveReinit(extend bool, x, y int) {
	for _, v := range screen.verts {
		v.editflag = false
	}
	actedge := screen.edgeAt(x, y)
	if actedge == nil {
		screen.md.canExtend, screen.md.extending = false, false

		return
	}
	screen.md.x = x
	screen.md.y = y
	screen.md.origval = actedge.v1.y
	if screen.md.dirAxis == AxisV {
		screen.md.origval = actedge.v1.x
	}
	screen.areaMoveSelect(actedge, extend)
}

// areaSnapCalcLocation is area_snap_calc_location.
func (screen *Screen) areaSnapCalcLocation(delta int) int {
	origval, bigger, smaller := screen.md.origval, screen.md.bigger, screen.md.smaller
	mCursorFinal := -1
	mCursor := origval + delta
	mSpan := bigger + smaller
	mMin := origval - smaller

	switch screen.md.snapType {
	case snapAreaGrid:
		mCursorFinal = mCursor
		if delta != bigger && delta != -smaller {
			mCursorFinal -= mCursor % areaGrid
			mCursorFinal = kit.ClampI(mCursorFinal, origval-smaller, origval+bigger)
		}
		// Slight snap to vertical minimum and maximum.
		snapThreshold := int(float32(screenHeadersize(kit.RendererOf(screen))) * 0.6)

		snaps := [2]int{mMin, origval + bigger}
		for i := range 2 {
			if kit.AbsInt(mCursorFinal-snaps[i]) < snapThreshold {
				mCursorFinal = snaps[i]
				break
			}
		}
	case snapBiggerSmallerOnly:
		if mCursor >= bigger {
			mCursorFinal = bigger
		} else {
			mCursorFinal = smaller
		}
	case snapFractionAndAdjacent:
		axis := 1
		if screen.md.dirAxis == AxisV {
			axis = 0
		}
		mCursorFinal, snapDistBest := screen.snapFractions(axis, mCursor, mMin, mSpan)

		return screen.snapAdjacent(axis, mCursor, mMin, mSpan, mCursorFinal, snapDistBest)
	}

	return mCursorFinal
}

// areaMoveApply is area_move_apply_do: move the selected screen edge.
func (screen *Screen) areaMoveApply(delta int) {
	if screen.md.snapType != snapBiggerSmallerOnly {
		delta = kit.ClampI(delta, -screen.md.smaller, screen.md.bigger)
	}
	finalLoc := screen.md.origval + delta
	if screen.md.snapType != snapNone {
		finalLoc = screen.areaSnapCalcLocation(delta)
	}
	xAxis := screen.md.dirAxis == AxisV
	doredraw := false

	for _, v := range screen.verts {
		if !v.editflag {
			continue
		}
		c := &v.y
		if xAxis {
			c = &v.x
		}
		if *c == finalLoc {
			break // nothing changes for the other vertices either
		}
		*c = finalLoc
		doredraw = true
	}
	if doredraw {
		screen.redraw()
	}
}

func (screen *Screen) areaMoveDrag(e *kit.InputEvent, x, y int) {
	// Shift toggles extending to every aligned edge, Ctrl snapping.
	if kit.EvShift(e) != screen.md.extending && screen.md.canExtend {
		screen.areaMoveReinit(kit.EvShift(e), screen.md.x, screen.md.y)
	}
	if screen.md.snapType != snapBiggerSmallerOnly {
		if kit.EvCtrl(e) {
			screen.md.snapType = snapFractionAndAdjacent
		} else {
			screen.md.snapType = snapAreaGrid
		}
	}
	delta := y - screen.md.y
	if screen.md.dirAxis == AxisV {
		delta = x - screen.md.x
	}
	screen.areaMoveApply(delta)
}

func (screen *Screen) areaMoveExit(changed bool) {
	screen.op = opNone
	if ctx := screen.Ctx(); ctx != nil {
		ctx.AnimBegin(screen) // AREA_MOVE_LINE_FADEOUT
	}
	screen.removeDuplicateEdges()
	if changed {
		screen.changed()
	}
	screen.redraw()
}

// -- corner gestures: split, join, dock, swap, new window --------------

func areaDockingSnap(pos float32, e *kit.InputEvent) float32 {
	alt, ctrl := kit.EvAlt(e), kit.EvCtrl(e)
	accel := float32(2.0)
	if alt || ctrl {
		accel = 2.5
	}
	factor := pos * accel
	if !alt {
		if factor >= 0.4375 && factor < 0.5 {
			factor = 0.499999
		} else if factor >= 0.5 && factor < 0.5625 {
			factor = 0.500001
		}
	}
	if ctrl {
		switch {
		case factor < 0.1875:
			factor = 0.125
		case factor < 0.3125:
			factor = 0.25
		case factor < 0.4375:
			factor = 0.375
		case factor >= 0.5625 && factor < 0.6875:
			factor = 0.625
		case factor >= 0.6875 && factor < 0.8125:
			factor = 0.75
		case factor > 0.8125:
			factor = 0.875
		}
	}

	return factor
}

func areaCanJoinAt(jd *screenJoinData, ex, ey, minX, minY int) bool {
	sa1, sa2 := jd.sa1, jd.sa2
	scale := kit.RendererOf(sa2).Scale()

	switch jd.dir {
	case dirN, dirS:
		if ex < sa1.totrct.Xmin || ex > sa1.totrct.Xmax {
			return false
		}
		y := ey - sa2.totrct.Ymin
		if jd.dir == dirS {
			y = sa2.winY - y
		}
		joinY := int(min(float32(sa2.winY)*0.25, 5*headerYUnscaled*scale))

		return sa2.winY < minY || y < joinY
	case dirW, dirE:
		if ey < sa1.totrct.Ymin || ey > sa1.totrct.Ymax {
			return false
		}
		x := ex - sa2.totrct.Xmin
		if jd.dir == dirW {
			x = sa2.winX - x
		}
		joinX := int(min(float32(sa2.winX)*0.25, 5*areaMinX*scale))

		return sa2.winX < minX || x < joinX
	}

	return false
}

func (screen *Screen) areaDockingTarget(e *kit.InputEvent, ex, ey int) int {
	if screen.jd.sa2 == nil || screen.jd.sa1 == screen.jd.sa2 {
		return dockNone
	}
	sa2 := screen.jd.sa2
	scale := kit.RendererOf(sa2).Scale()
	minX := int(2 * areaMinX * scale)
	minY := int(2 * headerYUnscaled * scale)
	if areaCanJoinAt(&screen.jd, ex, ey, minX, minY) {
		return dockNone
	}

	screen.jd.dir = dirNone
	screen.jd.factor = 0.5
	x := ex - sa2.totrct.Xmin
	y := ey - sa2.totrct.Ymin
	facX := float32(x) / float32(sa2.winX)
	facY := float32(y) / float32(sa2.winY)
	minFacX := 1.5 * areaMinX * scale / float32(sa2.winX)
	minFacY := 1.5 * headerYUnscaled * scale / float32(sa2.winY)

	// if the area is narrow then there are only two docking targets.
	if float32(sa2.winX) < float32(minX*3) {
		return screen.dockAlongAxis(e, y, sa2.winY, facY, minFacY, DockBottom, DockTop)
	}
	if float32(sa2.winY) < float32(minY*3) {
		return screen.dockAlongAxis(e, x, sa2.winX, facX, minFacX, DockLeft, DockRight)
	}

	// Are we in the center? But not in the same area!
	if facX > 0.4 && facX < 0.6 && facY > 0.4 && facY < 0.6 {
		return DockCenter
	}

	// Area is large enough for four docking targets.
	areaRatio := float32(sa2.winX) / float32(sa2.winY)
	// Split the area diagonally from top-right to bottom-left.
	upperLeft := float32(x)/float32(y+1) < areaRatio
	// Split the area diagonally from top-left to bottom-right.
	lowerLeft := float32(x)/float32(sa2.winY-y+1) < areaRatio
	if upperLeft && !lowerLeft {
		screen.jd.factor = areaDockingSnap(max(1-facY, minFacY), e)

		return DockTop
	}
	if !upperLeft && lowerLeft {
		screen.jd.factor = areaDockingSnap(max(facY, minFacY), e)

		return DockBottom
	}
	if upperLeft && lowerLeft {
		screen.jd.factor = areaDockingSnap(max(facX, minFacX), e)

		return DockLeft
	}
	screen.jd.factor = areaDockingSnap(max(1-facX, minFacX), e)

	return DockRight
}

func (screen *Screen) areaSplitSnap(vertical bool, pos, origin, span int, fac float32) float32 {
	dist, loc := math.MaxInt32, 0

	for _, vertex := range screen.verts {
		coord := vertex.y
		if vertical {
			coord = vertex.x
		}
		if d := kit.AbsInt(coord - pos); d < dist {
			loc, dist = coord, d
		}
	}

	nearFac := float32(loc-origin) / float32(span)
	fracFac := float32(math.Round(float64(fac)*12)) / 12
	if kit.FAbs(nearFac-fac) < kit.FAbs(fracFac-fac) {
		return nearFac
	}

	return fracFac
}

func (screen *Screen) areaSplitFactor(e *kit.InputEvent, ex, ey int) float32 {
	sa1 := screen.jd.sa1
	vertical := screen.jd.splitDir == AxisV
	pos, origin, span := ey, sa1.totrct.Ymin, sa1.winY+1
	if vertical {
		pos, origin, span = ex, sa1.totrct.Xmin, sa1.winX+1
	}

	fac := float32(pos-origin) / float32(span)
	switch {
	case kit.EvCtrl(e):
		fac = screen.areaSplitSnap(vertical, pos, origin, span, fac)
	case fac >= 0.48 && fac < 0.5:
		fac = 0.499999
	case fac >= 0.5 && fac < 0.52:
		fac = 0.500001
	}

	// Don't allow a new area to be created that is very small.
	minSize := 2 * float32(screenHeadersize(kit.RendererOf(screen)))
	minFac := minSize / float32(span)
	if minFac < 0.5 {
		return kit.ClampF(fac, minFac, 1-minFac)
	}

	return 0.5
}

func (screen *Screen) areaJoinUpdateData(e *kit.InputEvent) {
	x, y := eventSpace(kit.NodeRect(screen), e)
	screen.jd.currentX = e.X
	screen.jd.currentY = e.Y
	rect := screen.bounds()
	screen.jd.outside = !rect.IsectPt(x, y)
	var area *Area
	if !screen.jd.outside {
		area = screen.areaAt(x, y)
	}

	screen.jd.dir = dirNone
	screen.jd.dockTarget = dockNone
	if screen.jd.sa1 == area {
		dragThreshold := int(20 * kit.RendererOf(screen).Scale())
		screen.jd.sa2 = area
		if kit.AbsInt(screen.jd.startX-x) <= dragThreshold && kit.AbsInt(screen.jd.startY-y) <= dragThreshold {
			// We haven't moved enough to start a split.
			screen.jd.splitFac = 0

			return
		}
		if kit.AbsInt(x-screen.jd.startX) > kit.AbsInt(y-screen.jd.startY) {
			screen.jd.splitDir = AxisV
		} else {
			screen.jd.splitDir = AxisH
		}
		screen.jd.splitFac = screen.areaSplitFactor(e, x, y)

		return
	}
	screen.jd.sa2 = area
	screen.jd.dir = screen.jd.sa1.orientationTo(area)
	screen.jd.dockTarget = screen.areaDockingTarget(e, x, y)
}

func (screen *Screen) areaJoinCursor() int {
	if screen.jd.sa2 == nil && screen.jd.dockTarget == dockNone {
		if screen.jd.outside {
			return kit.CursorCrosshair
		}

		return kit.CursorNotAllowed
	}
	if screen.jd.sa1 != nil && screen.jd.sa1 == screen.jd.sa2 {
		if screen.jd.splitFac >= 0.0001 {
			if screen.jd.splitDir == AxisV {
				return kit.CursorEW
			}

			return kit.CursorNS
		}

		return kit.CursorCrosshair
	}
	if screen.jd.dir != dirNone {
		if dirIsVertical(screen.jd.dir) {
			return kit.CursorNS
		}

		return kit.CursorEW
	}
	if screen.jd.dockTarget != dockNone {
		return kit.CursorMove
	}

	return kit.CursorCrosshair
}

// isHeaderAzoneLocation is the header's left corner, where a click opens
// the area menu.
func (area *Area) isHeaderAzoneLocation(x, y int) bool {
	if float32(x) > float32(area.totrct.Xmin)+uiHeaderOffset(kit.RendererOf(area)) {
		return false
	}
	header := area.region(RgnHeader)
	if header == nil || rgnOf(header).Flag&RgnFlagHidden != 0 {
		return false
	}
	height := screenHeadersize(kit.RendererOf(area))

	return (rgnOf(header).Alignment == RgnAlignTop && y > area.totrct.Ymax-height) ||
		(rgnOf(header).Alignment == RgnAlignBottom && y < area.totrct.Ymin+height)
}

func (screen *Screen) areaWindowRequest(area *Area) {
	for i, c := range screen.areas {
		if c == area {
			kit.Emit(area, kit.EvArea, nil, float64(i), AreaWindow)
		}
	}
}

// areaJoinApply is LEFTMOUSE release in area_join_modal.
func (screen *Screen) areaJoinApply(x, y int) {
	sa1, sa2 := screen.jd.sa1, screen.jd.sa2
	switch {
	case screen.jd.outside:
		// Break out into a new window: the host opens it.
		screen.areaWindowRequest(sa1)
		screen.closeArea(sa1, nil)
	case sa1 != nil && sa1 == sa2:
		// Same area so split.
		if screen.jd.splitFac > 0.0001 {
			newa := screen.splitArea(sa1, screen.jd.splitDir, screen.jd.splitFac)
			if newa != nil {
				f := screen.jd.splitFac
				largeV := screen.jd.splitDir == AxisV &&
					((screen.jd.startX < x && f > 0.5) || (screen.jd.startX > x && f < 0.5))
				largeH := screen.jd.splitDir == AxisH &&
					((screen.jd.startY < y && f > 0.5) || (screen.jd.startY > y && f < 0.5))
				if largeV || largeH {
					// The new area goes where the drag came from.
					screen.swapAreas(sa1, newa)
				}
			}
		}
	case sa1 != nil && sa2 != nil && screen.jd.dockTarget != dockNone:
		screen.areaDockingApply(sa1, sa2, screen.jd.dockTarget, screen.jd.factor)
	case sa1 != nil && sa2 != nil && screen.jd.dir != dirNone:
		screen.joinAreas(sa1, sa2)
	default:
		return
	}
	screen.removeDuplicateEdges()
	screen.removeUnusedEdges()
	screen.removeUnusedVertices()
	screen.changed()
}

// -- the screen's pointer handling -------------------------------------

func cornerModifier(e *kit.InputEvent) int {
	// the actionzone keymap: Shift-drag duplicates into a new window,
	// Ctrl-drag swaps
	if kit.EvShift(e) {
		return 1
	}
	if kit.EvCtrl(e) {
		return 2
	}

	return 0
}

// Press is screen_op_press.
func (screen *Screen) Press(e *kit.InputEvent) int {
	x, y := eventSpace(kit.NodeRect(screen), e)
	screen.op = opNone
	if !screen.resizeOnly && screen.state == ScreenNormal {
		for _, area := range screen.areas {
			az := area.actionZoneAt(x, y)
			if az != nil && az.Type == azoneArea {
				screen.jd = screenJoinData{}
				screen.jd.sa1 = area
				screen.jd.startX = x
				screen.jd.startY = y
				screen.jd.currentX = e.X
				screen.jd.currentY = e.Y
				screen.jd.dockTarget = dockNone

				screen.jd.modifier = cornerModifier(e)
				switch screen.jd.modifier {
				case 1:
					screen.op = opWindow
				case 2:
					screen.op = opSwap
				default:
					screen.op = opJoin
				}

				return 1
			}
		}
	}
	if screen.areaMoveInit(x, y, kit.EvShift(e), kit.EvCtrl(e)) {
		return 1
	}

	return 0
}

// Drag is screen_op_drag.
func (screen *Screen) Drag(e *kit.InputEvent) int {
	x, y := eventSpace(kit.NodeRect(screen), e)

	switch screen.op {
	case opMove:
		screen.areaMoveDrag(e, x, y)

		return 1
	case opJoin:
		screen.areaJoinUpdateData(e)
		screen.redraw()

		return 1
	case opSwap:
		screen.jd.sa2 = screen.areaAt(x, y)
		screen.jd.currentX = e.X
		screen.jd.currentY = e.Y

		return 1
	}

	return 0
}

// Release is screen_op_release.
func (screen *Screen) Release(e *kit.InputEvent) int {
	x, y := eventSpace(kit.NodeRect(screen), e)
	op := screen.op

	screen.op = opNone
	switch op {
	case opMove:
		screen.op = opMove
		screen.areaMoveExit(true)
	case opJoin:
		if !e.Dragged {
			if screen.jd.sa1.isHeaderAzoneLocation(x, y) {
				screen.areaTouchMenu(screen.jd.sa1, e.X, e.Y)
			}
			break
		}
		screen.areaJoinUpdateData(e)
		screen.areaJoinApply(x, y)
	case opSwap:
		if screen.jd.sa2 != nil && screen.jd.sa1 != screen.jd.sa2 {
			screen.swapAreas(screen.jd.sa1, screen.jd.sa2)
			screen.changed()
		}
	case opWindow:
		// the gesture: dragged off the corner far enough
		if e.Dragged {
			screen.areaWindowRequest(screen.jd.sa1)
		}
	}
	screen.redraw()

	return 1
}

// Cancel is screen_op_cancel.
func (screen *Screen) Cancel() {
	if screen.op == opMove {
		// area_move_cancel: back where it started, exactly
		screen.md.snapType = snapNone
		screen.areaMoveApply(0)
		screen.areaMoveExit(false)
	}
	screen.op = opNone
	screen.redraw()
}

// CursorAt chooses the pointer for the current screen operation or hit location.
func (screen *Screen) CursorAt(wxp, wyp int) int {
	switch screen.op {
	case opMove:
		if screen.md.dirAxis == AxisV {
			return kit.CursorEW
		}

		return kit.CursorNS
	case opJoin:
		return screen.areaJoinCursor()
	case opSwap:
		if screen.jd.sa2 != nil {
			return kit.CursorMove
		}

		return kit.CursorNotAllowed
	case opWindow:
		return kit.CursorCrosshair
	}

	x, y := spaceFromWindow(kit.NodeRect(screen), wxp, wyp)
	for _, area := range screen.areas {
		if az := area.actionZoneAt(x, y); az != nil && az.Type == azoneArea {
			return kit.CursorCrosshair // WM_CURSOR_EDIT
		}
	}
	if actedge := screen.edgeAt(x, y); actedge != nil {
		if screenGeomEdgeIsHorizontal(actedge) {
			return kit.CursorNS
		}

		return kit.CursorEW
	}

	return kit.CursorDefault
}

// -- menu-started operators (modal: bk_begin_modal) --------------------

// PointerMove updates the split or join preview under the pointer.
func (widget *ScreenModal) PointerMove(e *kit.InputEvent) int {
	screen := widget.screen
	x, y := eventSpace(kit.NodeRect(screen), e)

	switch screen.op {
	case opSplit:
		// area_split modal: the split line follows the pointer
		area := screen.areaAt(x, y)
		screen.jd.sa1 = area
		screen.jd.sa2 = area
		if area != nil {
			screen.jd.splitFac = screen.areaSplitFactor(e, x, y)
		}
	case opJoin:
		screen.areaJoinUpdateData(e)
	}
	screen.redraw()

	return 1
}

// Press applies the pending operation and ends modal input.
func (widget *ScreenModal) Press(e *kit.InputEvent) int {
	screen := widget.screen
	x, y := eventSpace(kit.NodeRect(screen), e)
	op := screen.op
	screen.op = opNone
	if op == opSplit && screen.jd.sa1 != nil && screen.jd.splitFac > 0.0001 {
		if screen.splitArea(screen.jd.sa1, screen.jd.splitDir, screen.jd.splitFac) != nil {
			screen.changed()
		}
	} else if op == opJoin {
		screen.areaJoinUpdateData(e)
		screen.areaJoinApply(x, y)
	}
	if ctx := screen.Ctx(); ctx != nil {
		ctx.EndModal()
	}

	return 1
}

// Destroy clears modal operation state and redraws the screen.
func (widget *ScreenModal) Destroy() {
	screen := widget.screen
	widget.screen = nil
	if screen != nil {
		screen.op = opNone
		screen.jd.modal = false
		screen.redraw()
	}
}

// ScreenModal tracks a menu-initiated split or join until confirmation.
type ScreenModal struct {
	kit.Base

	screen *Screen
}

// WidgetInfo requests a crosshair for interactive placement.
func (*ScreenModal) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "screen_modal", Cursor: kit.CursorCrosshair}
}

func (screen *Screen) modalBegin(op int) {
	ctx := screen.Ctx()
	if ctx == nil {
		return
	}
	tool := kit.InitBase(&ScreenModal{screen: screen})
	screen.op = op
	screen.jd.modal = true
	ctx.BeginModal(tool)
}

// -- context menus -----------------------------------------------------

func (screen *Screen) menuSplit(dir int) {
	screen.jd = screenJoinData{}
	screen.jd.splitDir = dir
	screen.jd.dockTarget = dockNone
	screen.modalBegin(opSplit)
}

func (screen *Screen) menuJoinInto(keep, gone *Area) {
	if screen.joinAreas(keep, gone) {
		screen.removeDuplicateEdges()
		screen.removeUnusedEdges()
		screen.removeUnusedVertices()
		screen.changed()
	}
}

func (area *Area) menuAreaSplit(dir int) {
	screen := area.screen()
	if screen != nil && screen.splitArea(area, dir, 0.49999) != nil {
		screen.changed()
	}
}

func (area *Area) menuAreaMaximize() {
	area.screen().stateToggle(area, ScreenMaximized)
}

func (area *Area) menuAreaFocus() {
	area.screen().stateToggle(area, ScreenFull)
}

func (area *Area) canClose() bool {
	screen := area.screen()
	for _, other := range screen.areas {
		if other.orientationTo(area) != dirNone {
			return true
		}
	}

	return false
}

func menuItem(label string, icon int, fn func()) kit.MenuItem {
	return kit.MenuItem{Text: label, Icon: icon, Checked: -1, Enabled: 1, Fn: func(any) { fn() }}
}

// ContextItems is screen_context_items: the menu over an edge.
func (screen *Screen) ContextItems() []kit.MenuItem {
	ctx := screen.Ctx()
	if ctx == nil || screen.resizeOnly || screen.state != ScreenNormal {
		return nil
	}
	x, y := spaceFromWindow(kit.NodeRect(screen), ctx.PointerX, ctx.PointerY)
	edge, sa1, sa2 := screen.areasAtEdge(x, y)
	if edge == nil {
		return nil
	}
	screen.menuX = x
	screen.menuY = y
	screen.menuSA1 = sa1
	screen.menuSA2 = sa2
	var items []kit.MenuItem
	items = append(items, menuItem("Vertical Split", kit.IconsLookup("SPLIT_VERTICAL"),
		func() { screen.menuSplit(AxisV) }))
	items = append(items, menuItem("Horizontal Split", kit.IconsLookup("SPLIT_HORIZONTAL"),
		func() { screen.menuSplit(AxisH) }))
	if sa1 != nil && sa2 != nil {
		items = append(items, kit.MenuItem{Text: "-"})
		// Join needs two very similar areas.
		dir := sa1.orientationTo(sa2)
		if dir != dirNone {
			first, second := "Join Right", "Join Left"
			icon1, icon2 := "AREA_JOIN", "AREA_JOIN_LEFT"
			if dir == dirN || dir == dirS {
				first, second = "Join Up", "Join Down"
				icon1, icon2 = "AREA_JOIN_UP", "AREA_JOIN_DOWN"
			}

			items = append(items,
				menuItem(first, kit.IconsLookup(icon1), func() {
					screen.menuJoinInto(screen.menuSA2, screen.menuSA1)
				}),
				menuItem(second, kit.IconsLookup(icon2), func() {
					screen.menuJoinInto(screen.menuSA1, screen.menuSA2)
				}))
			items = append(items, kit.MenuItem{Text: "-"})
		}
		// Swap just needs two areas.
		items = append(items, menuItem("Swap Areas", kit.IconsLookup("AREA_SWAP"),
			func() {
				screen.swapAreas(screen.menuSA1, screen.menuSA2)
				screen.changed()
			}))
	}

	if screen.edgeCanExtend(kit.RendererOf(screen), edge) {
		items = append(items, kit.MenuItem{Text: "-"})
		items = append(items, menuItem("Merge Edge", 0, func() {
			if e := screen.edgeAt(screen.menuX, screen.menuY); e != nil {
				screen.mergeAlignedEdge(e)
				screen.removeDuplicateEdges()
				screen.changed()
			}
		}))
	}

	return items
}

func regionHasMenu(typ int) bool {
	return regionIsHeaderAny(typ) || typ == RgnNavBar
}

// menuItems is screen_area_menu_items: what every area menu ends with.
func (area *Area) menuItems(items []kit.MenuItem, touch bool) []kit.MenuItem {
	screen := area.screen()
	if screen == nil || screen.resizeOnly {
		return items
	}
	if touch {
		items = append(items,
			menuItem("Horizontal Split", kit.IconsLookup("SPLIT_HORIZONTAL"),
				func() { area.menuAreaSplit(AxisH) }),
			menuItem("Vertical Split", kit.IconsLookup("SPLIT_VERTICAL"),
				func() { area.menuAreaSplit(AxisV) }),
			kit.MenuItem{Text: "-"})
	}
	if area.full == 0 {
		label := "Move/Split Area"
		if touch {
			label = "Move/Join/Dock Area"
		}
		items = append(items, menuItem(label, kit.IconsLookup("AREA_DOCK"), func() {
			// area_join_invoke from a menu: the area follows the pointer

			screen := area.screen()

			rect := area.totrct
			screen.jd = screenJoinData{
				sa1:        area,
				sa2:        area,
				startX:     rect.Xmin,
				startY:     rect.Ymax,
				dockTarget: dockNone,
			}
			screen.modalBegin(opJoin)
		}))
		items = append(items, kit.MenuItem{Text: "-"})
	}

	label := "Maximize Area"
	if area.full != 0 {
		label = "Restore Areas"
	}
	items = append(items, menuItem(label, 0, area.menuAreaMaximize))
	if area.full == 0 {
		items = append(items, menuItem("Focus Mode", 0, area.menuAreaFocus))
	}
	items = append(items, menuItem("Duplicate Area into New Window", 0, func() {
		area.screen().areaWindowRequest(area)
	}))
	if area.canClose() && area.full == 0 {
		items = append(items, kit.MenuItem{Text: "-"})
		items = append(items, menuItem("Close Area", kit.IconsLookup("X"), func() {
			screen := area.screen()
			if screen.closeArea(area, nil) {
				screen.removeUnusedEdges()
				screen.removeUnusedVertices()
				screen.changed()
			}
		}))
	}

	return items
}

func (screen *Screen) areaTouchMenu(area *Area, wx, wy int) {
	items := area.menuItems(nil, true)
	ctx := screen.Ctx()
	if ctx == nil || len(items) == 0 {
		return
	}
	if open := ctx.ContextMenuOpener; open != nil {
		open(ctx, &area.Base, items, "Area Options", "", wx, wy)

		return
	}
	menus.OpenMenu(ctx, area, items, "Area Options", "", wx, wy)
}

// ContextItems is area_context_items: the header's tools menu and the
// navigation bar's menu, shown when right-clicking a region.
func (area *Area) ContextItems() []kit.MenuItem {
	ctx := area.Ctx()
	if ctx == nil {
		return nil
	}
	area.menuRegion = nil

	for _, c := range area.Kids {
		if r := regionOf(c); r != nil && r.Visible && c.Contains(ctx.PointerX, ctx.PointerY) {
			area.menuRegion = c
		}
	}
	var region *Region
	if area.menuRegion != nil {
		region = rgnOf(area.menuRegion)
	}
	if region == nil || !regionHasMenu(region.Type) {
		return nil
	}
	label := regionHideLabel(region.Type)

	var items []kit.MenuItem
	items = append(items, menuItem(label, 0, func() {
		if area.menuRegion != nil {
			area.regionToggleHidden(area.menuRegion)
		}
	}))
	var flip string

	switch region.Alignment {
	case RgnAlignLeft:
		flip = "Flip to Right"
	case RgnAlignRight:
		flip = "Flip to Left"
	case RgnAlignBottom:
		flip = "Flip to Top"
	default:
		flip = "Flip to Bottom"
	}
	items = append(items, menuItem(flip, 0, func() {
		if area.menuRegion != nil {
			area.regionFlip(area.menuRegion)
		}
	}))
	if region.Type != RgnNavBar && area.screen() != nil {
		items = append(items, kit.MenuItem{Text: "-"})
		items = area.menuItems(items, false)
	}

	return items
}

// -- region scale (SCREEN_OT_region_scale) -----------------------------

func edgeIsX(edge int) bool {
	return edge == aeLeftToTopRight || edge == aeRightToTopLeft
}

func (area *Area) regionScaleValidateSize() {
	region := rgnOf(area.rmd.region)
	if region.Flag&RgnFlagHidden == 0 {
		size := &region.SizeY
		if edgeIsX(area.rmd.edge) {
			size = &region.SizeX
		}
		maxsize := area.rmd.maxSize - int(float32(kit.RendererOf(area).Unit())/kit.RendererOf(area).Scale())
		if *size > maxsize && maxsize > 0 {
			*size = maxsize
		}
	}
}

func (area *Area) regionScaleToggleHidden() {
	rgnOf(area.rmd.region).Flag ^= RgnFlagHidden
	area.regionScaleValidateSize()
}

// Press is area_op_press.
func (area *Area) Press(e *kit.InputEvent) int {
	space := area.space()
	x, y := eventSpace(space, e)
	az := area.actionZoneAt(x, y)
	area.rmd.active = false
	if az == nil {
		return 0
	}
	if az.Type == azoneFullscreen {
		area.screen().stateToggle(area, ScreenFull)

		return 1
	}
	if az.Type != azoneRegion {
		return 0
	}
	region := rgnOf(az.Region)
	area.rmd.region = az.Region
	area.rmd.edge = az.Edge
	area.rmd.origXY[0] = x
	area.rmd.origXY[1] = y
	area.rmd.maxSize = area.maxRegionSize(az.Region, area.rmd.edge)
	// if not set we do now, otherwise it uses type
	if region.SizeX == 0 {
		region.SizeX = int(float32(region.WinX) / kit.RendererOf(area).Scale())
	}
	if region.SizeY == 0 {
		region.SizeY = int(float32(region.WinY) / kit.RendererOf(area).Scale())
	}
	// A hidden region's saved size resets only once the user drags.
	area.rmd.hiddenStart = region.Flag&RgnFlagHidden != 0
	if edgeIsX(area.rmd.edge) {
		area.rmd.origval = region.SizeX
	} else {
		area.rmd.origval = region.SizeY
	}
	area.rmd.maxSize = kit.ClampI(area.rmd.maxSize, 0, 1000)
	area.rmd.active = true
	kit.Invalidate(area)

	return 1
}

// Drag is area_op_drag.
func (area *Area) Drag(e *kit.InputEvent) int {
	if !area.rmd.active {
		return 0
	}
	region := rgnOf(area.rmd.region)
	info := regionTypeInfo(region.Type)
	delta, xAxis := area.regionDragDelta(e)

	size := &region.SizeY
	if xAxis {
		size = &region.SizeX
	}
	if area.rmd.hiddenStart {
		area.rmd.hiddenStart = false
		if xAxis {
			region.WinX = 0
		} else {
			region.WinY = 0
		}
		*size = 0
		area.rmd.origval = 0
	}

	sizeNoSnap := area.rmd.origval + delta
	// Clamp before snapping, so the snapping doesn't use an invalid size.
	*size = kit.ClampI(sizeNoSnap, 0, area.rmd.maxSize)
	snapSizeThreshold := kit.RendererOf(area).Unit() * 2
	if info.SnapSize != nil {
		axis := 1
		if xAxis {
			axis = 0
		}
		test := info.SnapSize(region, *size, axis)
		if kit.AbsInt(*size-test) < snapSizeThreshold && test <= area.rmd.maxSize {
			*size = test
		}
	}

	// `Unit()/4` means you need to drag the footer and execute region almost
	// all the way down for it to become hidden.
	hideBelow := kit.RendererOf(area).Unit() / 4
	if xAxis {
		hideBelow = kit.RendererOf(area).Unit()
	}
	if sizeNoSnap < hideBelow {
		*size = area.rmd.origval
		if region.Flag&RgnFlagHidden == 0 {
			area.regionScaleToggleHidden()
		}
	} else if region.Flag&RgnFlagHidden != 0 {
		area.regionScaleToggleHidden()
	}
	// Hiding/unhiding is handled above, but still fix the size as requested.
	if region.Flag&RgnFlagNoUserResize != 0 || info.FixedHeight {
		*size = area.rmd.origval
	}
	kit.Relayout(area)
	kit.Invalidate(area)

	return 1
}

// Release is area_op_release.
func (area *Area) Release(e *kit.InputEvent) int {
	if !area.rmd.active {
		return 0
	}
	area.rmd.active = false
	region := rgnOf(area.rmd.region)
	if !e.Dragged {
		if region.Flag&RgnFlagHidden != 0 {
			area.regionScaleToggleHidden() // a click on the tab shows it
		} else if region.Flag&RgnFlagTooSmall != 0 {
			area.regionScaleValidateSize()
		}
	}
	area.regionChanged(area.rmd.region)

	return 1
}

// Cancel is area_op_cancel.
func (area *Area) Cancel() {
	if area.rmd.active {
		// region_scale_modal on Escape: the operator ends where the region is
		area.rmd.active = false
		kit.Invalidate(area)
	}
}

// CursorAt is area_cursor_at.
func (area *Area) CursorAt(wxp, wyp int) int {
	if area.rmd.active {
		if edgeIsX(area.rmd.edge) {
			return kit.CursorEW
		}

		return kit.CursorNS
	}
	x, y := spaceFromWindow(area.space(), wxp, wyp)
	az := area.actionZoneAt(x, y)
	if az != nil && az.Type == azoneRegion {
		if rgnOf(az.Region).Flag&(RgnFlagHidden|RgnFlagTooSmall) != 0 {
			return kit.CursorDefault // a tab: click to show
		}
		if edgeIsX(az.Edge) {
			return kit.CursorEW
		}

		return kit.CursorNS
	}

	return kit.CursorDefault
}

// -- keys: maximize, focus, region toggles -----------------------------

// Key dispatches area and region shortcuts.
func (area *Area) Key(e *kit.InputEvent) int {
	screen := area.screen()
	maximize := kit.KeysymIs(e.Keysym, "space") && kit.EvCtrl(e) && !kit.EvShift(e)
	if screen != nil && !screen.resizeOnly && maximize {
		// SCREEN_OT_screen_full_area: Ctrl+Space maximizes, Ctrl+Alt+Space focus
		state := ScreenMaximized
		if kit.EvAlt(e) {
			state = ScreenFull
		}
		if area.full != 0 {
			state = area.full
		}
		screen.stateToggle(area, state)

		return 1
	}

	for _, c := range area.Kids {
		r := regionOf(c)
		if r != nil && r.Key != "" && kit.ComboMatches(r.Key, e.Mods, e.Keysym) {
			area.regionToggleHidden(c) // SCREEN_OT_region_toggle

			return 1
		}
	}

	return 0
}

func (screen *Screen) snapFractions(axis, mCursor, mMin, mSpan int) (int, int) {
	mCursorFinal := -1
	snapDistBest := math.MaxInt32
	rect := screen.bounds()
	screenSize := rect.SizeY()
	screenMin := rect.Ymin
	if axis == 0 {
		screenSize = rect.SizeX()
		screenMin = rect.Xmin
	}
	// Number of snap sections between the end-snap points.
	const interiorSnapDivisor = 24
	// Minimum snap culls any too close to the endpoint snaps.
	minSnap := int(float32(screenSize) / float32(interiorSnapDivisor) / 4)
	for i := 0; i <= interiorSnapDivisor; i++ {
		var mCursorTest int

		switch i {
		case 0:
			mCursorTest = mMin
		case interiorSnapDivisor:
			mCursorTest = mMin + mSpan
		default:
			mCursorTest = screenMin + int(math.Floor(float64(float32(screenSize)*float32(i)/
				float32(interiorSnapDivisor)+0.5)))
		}
		if mCursorTest < mMin || (mCursorTest > mMin && mCursorTest < mMin+minSnap) {
			continue
		}
		if mCursorTest > mMin+mSpan ||
			(mCursorTest < mMin+mSpan && mCursorTest > mMin+mSpan-minSnap) {
			continue
		}
		snapDistTest := kit.AbsInt(mCursor - mCursorTest)
		if snapDistBest >= snapDistTest {
			snapDistBest = snapDistTest
			mCursorFinal = mCursorTest
		}
	}

	return mCursorFinal, snapDistBest
}

func (screen *Screen) snapAdjacent(axis, mCursor, mMin, mSpan, mCursorFinal, snapDistBest int) int {
	for _, v1 := range screen.verts {
		if !v1.editflag {
			continue
		}
		vLoc := v1.x
		if axis == 0 {
			vLoc = v1.y
		}

		for _, v2 := range screen.verts {
			v2Loc := v2.x
			if axis == 0 {
				v2Loc = v2.y
			}
			if v2.editflag || vLoc != v2Loc {
				continue
			}
			loc2 := v2.y
			if axis == 0 {
				loc2 = v2.x
			}
			// Do not snap to the vertices at the ends.
			if loc2 <= mMin || loc2 >= mMin+mSpan {
				continue
			}
			snapDistTest := kit.AbsInt(mCursor - loc2)
			if snapDistBest >= snapDistTest {
				snapDistBest = snapDistTest
				mCursorFinal = loc2
			}
		}
	}

	return mCursorFinal
}

func (screen *Screen) dockAlongAxis(e *kit.InputEvent, pos, size int, fac, minimum float32, near, far int) int {
	if fac > 0.4 && fac < 0.6 {
		return DockCenter
	}
	if float32(pos) > float32(size)/2 {
		screen.jd.factor = areaDockingSnap(max(1-fac, minimum), e)

		return far
	}
	screen.jd.factor = areaDockingSnap(max(fac, minimum), e)

	return near
}

func regionHideLabel(typ int) string {
	switch typ {
	case RgnFooter:
		return "Hide Footer"
	case RgnNavBar:
		return "Hide"
	case RgnHeader:
		return "Hide Header"
	default:
		return "Hide Tool Settings"
	}
}

func (area *Area) regionDragDelta(e *kit.InputEvent) (int, bool) {
	x, y := eventSpace(area.space(), e)

	xAxis := edgeIsX(area.rmd.edge)
	delta := y - area.rmd.origXY[1]
	if xAxis {
		delta = x - area.rmd.origXY[0]
	}
	if area.rmd.edge == aeLeftToTopRight || area.rmd.edge == aeBottomToTopLeft {
		delta = -delta
	}
	delta = int(float32(delta) / kit.RendererOf(area).Scale()) // region sizes now get multiplied

	return delta, xAxis
}
