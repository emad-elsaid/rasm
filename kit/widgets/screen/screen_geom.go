// Screen vertices and edges: the graph a screen's layout lives on.
// Faithful port of upstream kit/intern/screen/screen_geometry.c
// (screen_geometry.cc and the ScrVert/ScrEdge part of
// blenkernel/intern/screen.cc).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package screen

import (
	"math"

	"github.com/emad-elsaid/bui-go/kit"
)

// scrVert is ScrVert: a corner the areas share.
type scrVert struct {
	// id orders the endpoints where the C compares pointers
	id       int
	x, y     int
	flag     bool
	editflag bool
	newv     *scrVert
}

// scrEdge is ScrEdge: the line between two shared vertices.
type scrEdge struct {
	v1, v2 *scrVert
	flag   bool
}

var scrVertNext int

func newScrVert(x, y int) *scrVert {
	scrVertNext++

	return &scrVert{id: scrVertNext, x: x, y: y}
}

func screenGeomAreaHeight(area *areaData) int {
	return area.v2.y - area.v1.y + 1
}

func screenGeomAreaWidth(area *areaData) int {
	return area.v4.x - area.v1.x + 1
}

func screenGeomVertexAdd(screen *screenData, x, y int) *scrVert {
	sv := newScrVert(x, y)
	screen.verts = append(screen.verts, sv)

	return sv
}

func sortScrVert(v1, v2 **scrVert) {
	if (*v1).id > (*v2).id {
		*v1, *v2 = *v2, *v1
	}
}

func screenGeomEdgeAdd(screen *screenData, v1, v2 *scrVert) {
	sortScrVert(&v1, &v2)
	se := &scrEdge{v1: v1, v2: v2}
	screen.edges = append(screen.edges, se)
}

func screenGeomEdgeIsHorizontal(se *scrEdge) bool {
	return se.v1.y == se.v2.y
}

func screenGeomFindActiveScredge(screen *screenData, bounds *kit.Rect, mx, my, safety int) *scrEdge {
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

func screenFindEdge(screen *screenData, v1, v2 *scrVert) *scrEdge {
	sortScrVert(&v1, &v2)

	for _, se := range screen.edges {
		if se.v1 == v1 && se.v2 == v2 {
			return se
		}
	}

	return nil
}

// verticesScalePass is screen_geom_vertices_scale_pass: one pass moving
// every vertex into screenRect; true when another pass should run.
func verticesScalePass(screenNode *kit.Node, screenRect *kit.Rect) bool {
	screen := screenDataOf(screenNode)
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
		sv.x = screenRect.Xmin + kit.IRound((float32(sv.x)-lo[0])*facx)
		sv.x = kit.ClampI(sv.x, screenRect.Xmin, screenRect.Xmax-1)
		sv.y = screenRect.Ymin + kit.IRound((float32(sv.y)-lo[1])*facy)
		sv.y = kit.ClampI(sv.y, screenRect.Ymin, screenRect.Ymax-1)
	}

	return enforceAreaHeights(screenNode, screenRect)
}

func enforceAreaHeights(screenNode *kit.Node, screenRect *kit.Rect) bool {
	screen := screenDataOf(screenNode)
	needsAnotherPass := false

	borderWidth := int(math.Ceil(float64(uBorderWidth * kit.RendererOf(screenNode).Scale())))
	for _, areaNode := range screenNode.Kids {
		area := areaOf(areaNode)
		amin := screenHeadersize(
			kit.RendererOf(screenNode),
		) + borderWidth + borderWidth - int(
			kit.RendererOf(screenNode).Px(),
		)
		if area.v3.y >= screenRect.Ymax-1 {
			amin = screenHeadersize(kit.RendererOf(screenNode)) + borderWidth
		} else if area.v4.y <= screenRect.Ymin+1 {
			amin = screenHeadersize(kit.RendererOf(screenNode)) + borderWidth + 1
		}
		if screenGeomAreaHeight(area) >= amin {
			continue
		}
		se := screenFindEdge(screen, area.v4, area.v1)
		if se == nil || area.v1 == area.v2 {
			continue
		}
		yval := area.v2.y - amin
		screenGeomSelectConnectedEdge(screen, se)

		for _, sv := range screen.verts {
			if sv != area.v2 && sv != area.v3 && sv.flag {
				sv.y = yval
				needsAnotherPass = true
			}
		}
	}

	return needsAnotherPass
}

// screenGeomVerticesScale is screen_geom_vertices_scale.
func screenGeomVerticesScale(screenNode *kit.Node, screenRect *kit.Rect) {
	maxPassesLeft := 10

	for {
		needsAnotherPass := verticesScalePass(screenNode, screenRect)
		maxPassesLeft--
		if !needsAnotherPass || maxPassesLeft <= 0 {
			break
		}
	}
}

// screenGeomFindAreaSplitPoint is screen_geom_find_area_split_point.
func screenGeomFindAreaSplitPoint(
	screenNode *kit.Node,
	area *areaData,
	windowRect *kit.Rect,
	dirAxis int,
	fac float32,
) int {
	curAreaWidth := screenGeomAreaWidth(area)
	curAreaHeight := screenGeomAreaHeight(area)
	areaMinXs := int(areaMinX * kit.RendererOf(screenNode).Scale())
	areaMinYs := screenHeadersize(kit.RendererOf(screenNode))

	if dirAxis == AxisV {
		if curAreaWidth <= 2*areaMinXs {
			return 0
		}
	} else if curAreaHeight <= 2*areaMinYs {
		return 0
	}

	fac = kit.ClampF(fac, 0, 1)

	if dirAxis == AxisH {
		y := area.v1.y + kit.IRound(fac*float32(curAreaHeight))
		areaMin := areaMinYs
		if area.v1.y > windowRect.Ymin {
			areaMin += int(kit.RendererOf(screenNode).Px())
		}
		if area.v2.y < windowRect.Ymax-1 {
			areaMin += int(kit.RendererOf(screenNode).Px())
		}

		return clampSplitPoint(y, area.v1.y, area.v2.y, areaMin)
	}

	x := area.v1.x + kit.IRound(fac*float32(curAreaWidth))
	areaMin := areaMinXs
	if area.v1.x > windowRect.Xmin {
		areaMin += int(kit.RendererOf(screenNode).Px())
	}
	if area.v4.x < windowRect.Xmax-1 {
		areaMin += int(kit.RendererOf(screenNode).Px())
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

func vertsFlagClear(screen *screenData) {
	for _, sv := range screen.verts {
		sv.flag = false
	}
}

// screenGeomSelectConnectedEdge is screen_geom_select_connected_edge.
func screenGeomSelectConnectedEdge(screen *screenData, edge *scrEdge) {
	dirAxis := AxisH
	if edge.v1.x == edge.v2.x {
		dirAxis = AxisV
	}
	vertsFlagClear(screen)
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

// screenGeomEdgeCanExtend is screen_geom_edge_can_extend.
func screenGeomEdgeCanExtend(rd *kit.Renderer, screen *screenData, edge *scrEdge) bool {
	canExtend := false
	dirAxis := AxisH
	if edge.v1.x == edge.v2.x {
		dirAxis = AxisV
	}
	screenGeomSelectConnectedEdge(screen, edge)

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
					(float32(kit.AbsInt(v.y-se.v1.y)) < edgeAlignTolerance(rd) || float32(kit.AbsInt(v.y-se.v2.y)) < edgeAlignTolerance(rd))
			} else {
				aligned = v.y == se.v1.y &&
					(float32(kit.AbsInt(v.x-se.v1.x)) < edgeAlignTolerance(rd) || float32(kit.AbsInt(v.x-se.v2.x)) < edgeAlignTolerance(rd))
			}
			if v.flag && aligned {
				se.v1.flag = true
				se.v2.flag = true
				canExtend = true
				break
			}
		}
	}
	vertsFlagClear(screen)

	return canExtend
}

// screenGeomSelectExtendedEdge is screen_geom_select_extended_edge.
func screenGeomSelectExtendedEdge(rd *kit.Renderer, screen *screenData, edge *scrEdge) {
	dirAxis := AxisH
	if edge.v1.x == edge.v2.x {
		dirAxis = AxisV
	}
	vertsFlagClear(screen)

	for _, v := range screen.verts {
		if (dirAxis == AxisH && float32(kit.AbsInt(v.y-edge.v1.y)) < edgeAlignTolerance(rd)) ||
			(dirAxis == AxisV && float32(kit.AbsInt(v.x-edge.v1.x)) < edgeAlignTolerance(rd)) {
			v.flag = true
		}
	}
}

// vertsReplaceNewv replaces vertices with their newv in edges and areas,
// then drops them (BKE_screen's verts_replace_newv).
func vertsReplaceNewv(screenNode *kit.Node) {
	screen := screenDataOf(screenNode)
	for _, se := range screen.edges {
		if se.v1.newv != nil {
			se.v1 = se.v1.newv
		}
		if se.v2.newv != nil {
			se.v2 = se.v2.newv
		}
		sortScrVert(&se.v1, &se.v2)
	}

	for _, areaNode := range screenNode.Kids {
		area := areaOf(areaNode)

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

// screenGeomEdgeAlignedMerge is screen_geom_edge_aligned_merge.
func screenGeomEdgeAlignedMerge(screenNode *kit.Node, edge *scrEdge) {
	screen := screenDataOf(screenNode)
	rd := kit.RendererOf(screenNode)
	screenGeomSelectExtendedEdge(rd, screen, edge)
	dirAxis := AxisH
	if edge.v1.x == edge.v2.x {
		dirAxis = AxisV
	}

	for _, v := range screen.verts {
		if dirAxis == AxisV && float32(kit.AbsInt(v.x-edge.v2.x)) < edgeAlignTolerance(rd) {
			v.x = edge.v2.x
		} else if dirAxis == AxisH && float32(kit.AbsInt(v.y-edge.v2.y)) < edgeAlignTolerance(rd) {
			v.y = edge.v2.y
		}
	}

	for _, v := range screen.verts {
		if v.flag && v.newv == nil {
			for _, v1 := range screen.verts {
				if v1.id <= v.id {
					continue
				}
				if v1.newv == nil && float32(kit.AbsInt(v1.x-v.x)) < edgeAlignTolerance(rd) &&
					float32(kit.AbsInt(v1.y-v.y)) < edgeAlignTolerance(rd) {
					v1.newv = v
				}
			}
		}
	}
	vertsReplaceNewv(screenNode)
	vertsFlagClear(screen)
}

// screenRemoveDoubleScredges is screen_remove_double_scredges.
func screenRemoveDoubleScredges(screen *screenData) {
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

// screenRemoveUnusedScredges is screen_remove_unused_scredges.
func screenRemoveUnusedScredges(screenNode *kit.Node) {
	screen := screenDataOf(screenNode)
	for _, areaNode := range screenNode.Kids {
		area := areaOf(areaNode)
		if area.closing {
			continue
		}

		loop := [5]*scrVert{area.v1, area.v2, area.v3, area.v4, area.v1}
		for i := range 4 {
			if se := screenFindEdge(screen, loop[i], loop[i+1]); se != nil {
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

// screenRemoveUnusedScrverts is screen_remove_unused_scrverts.
func screenRemoveUnusedScrverts(screen *screenData) {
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

func screenGeomFree(screen *screenData) {
	screen.verts = nil
	screen.edges = nil
}

// screenFindAreaXY is BKE_screen_find_area_xy: the area's outer screen
// verts, not the inner totrct.
func screenFindAreaXY(screenNode *kit.Node, x, y int) *kit.Node {
	for _, areaNode := range screenNode.Kids {
		area := areaOf(areaNode)
		if !areaNode.Visible() {
			continue
		}
		if x >= area.v1.x && x <= area.v4.x && y >= area.v1.y && y <= area.v2.y {
			return areaNode
		}
	}

	return nil
}

func edgeHit(pos, low, high, a, b, across, along, safety int) bool {
	if pos <= low || pos >= high-1 {
		return false
	}

	return kit.AbsInt(across-pos) <= safety && along >= min(a, b) && along <= max(a, b)
}
