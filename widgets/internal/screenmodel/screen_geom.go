// SPDX-License-Identifier: GPL-3.0-or-later

package screenmodel

import (
	"math"

	"github.com/emad-elsaid/rasm"
)

// scrVert represents a corner shared by areas.
type scrVert struct {
	// Vertex IDs give the endpoints a stable order.
	id       int
	x, y     int
	flag     bool
	editflag bool
	newv     *scrVert
}

type scrEdge struct {
	v1, v2 *scrVert
	flag   bool
}

// shared: vertex IDs give edge endpoints a stable order across geometry edits.
var scrVertNext int

func newScrVert(x, y int) *scrVert {
	scrVertNext++

	return &scrVert{id: scrVertNext, x: x, y: y}
}

func (area *areaGeometry) geometryHeight() int {
	return area.v2.y - area.v1.y + 1
}

func (area *areaGeometry) geometryWidth() int {
	return area.v4.x - area.v1.x + 1
}

func (screen *Screen) addVertex(x, y int) *scrVert {
	sv := newScrVert(x, y)

	screen.verts = append(screen.verts, sv)

	return sv
}

func sortScrVert(v1, v2 **scrVert) {
	if (*v1).id > (*v2).id {
		*v1, *v2 = *v2, *v1
	}
}

func (screen *Screen) addEdge(v1, v2 *scrVert) {
	sortScrVert(&v1, &v2)

	se := &scrEdge{v1: v1, v2: v2}

	screen.edges = append(screen.edges, se)
}

func screenGeomEdgeIsHorizontal(se *scrEdge) bool {
	return se.v1.y == se.v2.y
}

func (screen *Screen) activeEdge(bounds *rasm.Rect, mx, my, safety int) *scrEdge {
	if safety < 2 {
		safety = 2
	}

	for _, se := range screen.edges {
		if screenGeomEdgeIsHorizontal(se) {
			if edgeHit(se.v1.y, bounds.Ymin, bounds.Ymax, se.v1.x, se.v2.x, my, mx, safety) {
				return se
			}
		} else if edgeHit(se.v1.x, bounds.Xmin, bounds.Xmax, se.v1.y, se.v2.y, mx, my, safety) {
			return se
		}
	}

	return nil
}

func (screen *Screen) findEdge(v1, v2 *scrVert) *scrEdge {
	sortScrVert(&v1, &v2)

	for _, se := range screen.edges {
		if se.v1 == v1 && se.v2 == v2 {
			return se
		}
	}

	return nil
}

// verticesScalePass moves vertices into screenRect and reports whether another pass is needed.
func (screen *Screen) verticesScalePass(screenRect *rasm.Rect) bool {
	screenSizeX := screenRect.SizeX()
	screenSizeY := screenRect.SizeY()

	lo := [2]float32{20000, 20000}
	hi := [2]float32{0, 0}

	for _, sv := range screen.verts {
		lo[0] = min(lo[0], float32(sv.x))
		lo[1] = min(lo[1], float32(sv.y))
		hi[0] = max(hi[0], float32(sv.x))
		hi[1] = max(hi[1], float32(sv.y))
	}

	screenSizeXPrev := int(hi[0]-lo[0]) + 1
	screenSizeYPrev := int(hi[1]-lo[1]) + 1

	if screenSizeXPrev == screenSizeX && screenSizeYPrev == screenSizeY {
		return false
	}

	facx := float32(screenSizeX-1) / float32(screenSizeXPrev-1)
	facy := float32(screenSizeY-1) / float32(screenSizeYPrev-1)

	for _, sv := range screen.verts {
		sv.x = screenRect.Xmin + rasm.IRound((float32(sv.x)-lo[0])*facx)
		sv.x = rasm.ClampI(sv.x, screenRect.Xmin, screenRect.Xmax-1)
		sv.y = screenRect.Ymin + rasm.IRound((float32(sv.y)-lo[1])*facy)
		sv.y = rasm.ClampI(sv.y, screenRect.Ymin, screenRect.Ymax-1)
	}

	return screen.enforceAreaHeights(screenRect)
}

func (screen *Screen) enforceAreaHeights(screenRect *rasm.Rect) bool {
	needsAnotherPass := false

	borderWidth := int(math.Ceil(float64(uBorderWidth * rasm.RendererOf(screen).Scale())))
	for _, area := range screen.areas {
		amin := screenHeadersize(
			rasm.RendererOf(screen),
		) + borderWidth + borderWidth - int(
			rasm.RendererOf(screen).Px(),
		)
		if area.v3.y >= screenRect.Ymax-1 {
			amin = screenHeadersize(rasm.RendererOf(screen)) + borderWidth
		} else if area.v4.y <= screenRect.Ymin+1 {
			amin = screenHeadersize(rasm.RendererOf(screen)) + borderWidth + 1
		}

		if area.geometryHeight() >= amin {
			continue
		}

		se := screen.findEdge(area.v4, area.v1)
		if se == nil || area.v1 == area.v2 {
			continue
		}

		yval := area.v2.y - amin

		screen.selectConnectedEdge(se)

		for _, sv := range screen.verts {
			if sv != area.v2 && sv != area.v3 && sv.flag {
				sv.y = yval
				needsAnotherPass = true
			}
		}
	}

	return needsAnotherPass
}

func (screen *Screen) scaleVertices(screenRect *rasm.Rect) {
	maxPassesLeft := 10

	for {
		needsAnotherPass := screen.verticesScalePass(screenRect)
		maxPassesLeft--

		if !needsAnotherPass || maxPassesLeft <= 0 {
			break
		}
	}
}

func (screen *Screen) splitPoint(area *areaGeometry, windowRect *rasm.Rect, dirAxis int, fac float32) int {
	curAreaWidth := area.geometryWidth()
	curAreaHeight := area.geometryHeight()
	areaMinXs := int(areaMinX * rasm.RendererOf(screen).Scale())
	areaMinYs := screenHeadersize(rasm.RendererOf(screen))

	if dirAxis == AxisV {
		if curAreaWidth <= 2*areaMinXs {
			return 0
		}
	} else if curAreaHeight <= 2*areaMinYs {
		return 0
	}

	fac = rasm.ClampF(fac, 0, 1)

	if dirAxis == AxisH {
		y := area.v1.y + rasm.IRound(fac*float32(curAreaHeight))
		areaMin := areaMinYs

		if area.v1.y > windowRect.Ymin {
			areaMin += int(rasm.RendererOf(screen).Px())
		}

		if area.v2.y < windowRect.Ymax-1 {
			areaMin += int(rasm.RendererOf(screen).Px())
		}

		return clampSplitPoint(y, area.v1.y, area.v2.y, areaMin)
	}

	x := area.v1.x + rasm.IRound(fac*float32(curAreaWidth))
	areaMin := areaMinXs

	if area.v1.x > windowRect.Xmin {
		areaMin += int(rasm.RendererOf(screen).Px())
	}

	if area.v4.x < windowRect.Xmax-1 {
		areaMin += int(rasm.RendererOf(screen).Px())
	}

	return clampSplitPoint(x, area.v1.x, area.v4.x, areaMin)
}

func clampSplitPoint(value, start, end, minimum int) int {
	if value-start < minimum {
		return start + minimum
	}

	if end-value < minimum {
		return end - minimum
	}

	return value
}

func (screen *Screen) vertsFlagClear() {
	for _, sv := range screen.verts {
		sv.flag = false
	}
}

func (screen *Screen) selectConnectedEdge(edge *scrEdge) {
	dirAxis := AxisH
	if edge.v1.x == edge.v2.x {
		dirAxis = AxisV
	}

	screen.vertsFlagClear()

	edge.v1.flag = true
	edge.v2.flag = true

	oneselected := true
	for oneselected {
		oneselected = false

		for _, se := range screen.edges {
			f1, f2 := 0, 0
			if se.v1.flag {
				f1 = 1
			}

			if se.v2.flag {
				f2 = 1
			}

			if f1+f2 == 1 {
				if (dirAxis == AxisH && se.v1.y == se.v2.y) ||
					(dirAxis == AxisV && se.v1.x == se.v2.x) {
					se.v1.flag = true
					se.v2.flag = true
					oneselected = true
				}
			}
		}
	}
}

func (screen *Screen) edgeCanExtend(rd *rasm.Renderer, edge *scrEdge) bool {
	canExtend := false
	dirAxis := AxisH

	if edge.v1.x == edge.v2.x {
		dirAxis = AxisV
	}

	screen.selectConnectedEdge(edge)

	for _, se := range screen.edges {
		f := 0
		if se.v1.flag {
			f++
		}

		if se.v2.flag {
			f++
		}

		if f != 0 {
			continue
		}

		for _, v := range screen.verts {
			var aligned bool

			if dirAxis == AxisH {
				aligned = v.x == se.v1.x &&
					(float32(rasm.AbsInt(v.y-se.v1.y)) < edgeAlignTolerance(rd) || float32(rasm.AbsInt(v.y-se.v2.y)) < edgeAlignTolerance(rd))
			} else {
				aligned = v.y == se.v1.y &&
					(float32(rasm.AbsInt(v.x-se.v1.x)) < edgeAlignTolerance(rd) || float32(rasm.AbsInt(v.x-se.v2.x)) < edgeAlignTolerance(rd))
			}

			if v.flag && aligned {
				se.v1.flag = true
				se.v2.flag = true
				canExtend = true

				break
			}
		}
	}

	screen.vertsFlagClear()

	return canExtend
}

func (screen *Screen) selectExtendedEdge(rd *rasm.Renderer, edge *scrEdge) {
	dirAxis := AxisH
	if edge.v1.x == edge.v2.x {
		dirAxis = AxisV
	}

	screen.vertsFlagClear()

	for _, v := range screen.verts {
		if (dirAxis == AxisH && float32(rasm.AbsInt(v.y-edge.v1.y)) < edgeAlignTolerance(rd)) ||
			(dirAxis == AxisV && float32(rasm.AbsInt(v.x-edge.v1.x)) < edgeAlignTolerance(rd)) {
			v.flag = true
		}
	}
}

// vertsReplaceNewv redirects edge and area references before dropping replaced vertices.
func (screen *Screen) vertsReplaceNewv() {
	for _, se := range screen.edges {
		if se.v1.newv != nil {
			se.v1 = se.v1.newv
		}

		if se.v2.newv != nil {
			se.v2 = se.v2.newv
		}

		sortScrVert(&se.v1, &se.v2)
	}

	for _, area := range screen.areas {
		vs := [4]**scrVert{&area.v1, &area.v2, &area.v3, &area.v4}
		for _, p := range vs {
			if (*p).newv != nil {
				*p = (*p).newv
			}
		}
	}

	kept := screen.verts[:0]
	for _, v := range screen.verts {
		if v.newv == nil {
			kept = append(kept, v)
		}
	}

	screen.verts = kept
}

func (screen *Screen) mergeAlignedEdge(edge *scrEdge) {
	rd := rasm.RendererOf(screen)
	screen.selectExtendedEdge(rd, edge)

	dirAxis := AxisH
	if edge.v1.x == edge.v2.x {
		dirAxis = AxisV
	}

	for _, v := range screen.verts {
		if dirAxis == AxisV && float32(rasm.AbsInt(v.x-edge.v2.x)) < edgeAlignTolerance(rd) {
			v.x = edge.v2.x
		} else if dirAxis == AxisH && float32(rasm.AbsInt(v.y-edge.v2.y)) < edgeAlignTolerance(rd) {
			v.y = edge.v2.y
		}
	}

	for _, v := range screen.verts {
		if v.flag && v.newv == nil {
			for _, v1 := range screen.verts {
				if v1.id <= v.id {
					continue
				}

				if v1.newv == nil && float32(rasm.AbsInt(v1.x-v.x)) < edgeAlignTolerance(rd) &&
					float32(rasm.AbsInt(v1.y-v.y)) < edgeAlignTolerance(rd) {
					v1.newv = v
				}
			}
		}
	}

	screen.vertsReplaceNewv()
	screen.vertsFlagClear()
}

func (screen *Screen) removeDuplicateEdges() {
	seen := make(map[[2]int]bool, len(screen.edges))

	out := screen.edges[:0]
	for _, se := range screen.edges {
		k := [2]int{se.v1.id, se.v2.id}
		if seen[k] {
			continue
		}

		seen[k] = true

		out = append(out, se)
	}

	screen.edges = out
}

func (screen *Screen) removeUnusedEdges() {
	for _, area := range screen.areas {
		if area.closing {
			continue
		}

		loop := [5]*scrVert{area.v1, area.v2, area.v3, area.v4, area.v1}
		for i := range 4 {
			if se := screen.findEdge(loop[i], loop[i+1]); se != nil {
				se.flag = true
			}
		}
	}

	out := screen.edges[:0]
	for _, se := range screen.edges {
		if se.flag {
			se.flag = false
			out = append(out, se)
		}
	}

	screen.edges = out
}

func (screen *Screen) removeUnusedVertices() {
	for _, se := range screen.edges {
		se.v1.flag = true
		se.v2.flag = true
	}

	out := screen.verts[:0]
	for _, sv := range screen.verts {
		if sv.flag {
			sv.flag = false
			out = append(out, sv)
		}
	}

	screen.verts = out
}

func (screen *Screen) freeGeometry() {
	screen.verts = nil
	screen.edges = nil
}

// areaAt tests the outer vertices rather than the inset content bounds.
func (screen *Screen) areaAt(x, y int) *Area {
	for _, area := range screen.areas {
		if !area.Visible() {
			continue
		}

		if x >= area.v1.x && x <= area.v4.x && y >= area.v1.y && y <= area.v2.y {
			return area
		}
	}

	return nil
}

func edgeHit(pos, low, high, a, b, across, along, safety int) bool {
	if pos <= low || pos >= high-1 {
		return false
	}

	return rasm.AbsInt(across-pos) <= safety && along >= min(a, b) && along <= max(a, b)
}
