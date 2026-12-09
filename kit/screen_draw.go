// Drawing screens: area borders, edge and region highlights, the split,
// join and dock previews, the drag hint, and the action zones' tabs.
// Faithful port of upstream kit/intern/screen/screen_draw.c
// (screen_draw.cc and area.cc's action-zone drawing).
//
// Blender draws in y-up window pixels; these convert at each primitive.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"github.com/emad-elsaid/bui-go/core"
	"github.com/emad-elsaid/bui-go/gpu"
)

// -- primitives in screen space ----------------------------------------

// rctfFromRcti is rctf_from_rcti: an inclusive pixel rect covers
// [xmin, xmax + 1) x [ymin, ymax + 1).
func rctfFromRcti(src *Rect) core.Rctf {
	return core.Rctf{
		Xmin: float32(src.Xmin),
		Xmax: float32(src.Xmax) + 1,
		Ymin: float32(src.Ymin),
		Ymax: float32(src.Ymax) + 1,
	}
}

func rctfPad(r *core.Rctf, x, y float32) {
	r.Xmin -= x
	r.Xmax += x
	r.Ymin -= y
	r.Ymax += y
}

func wx(space *Node, x float32) float32 { return float32(space.X) + x }
func wy(space *Node, y float32) float32 { return float32(space.Y+space.H) - y }

// roundbox is ui::draw_roundbox_4fv_ex: inner and outline may be nil.
func (rd *Renderer) roundbox(space *Node, r *core.Rctf, inner, outline *[4]float32,
	outlineWidth, rad float32, corners int) {
	w, h := r.Xmax-r.Xmin, r.Ymax-r.Ymin
	if w <= 0 || h <= 0 {
		return
	}
	wb := gpu.WidgetBase{}
	wb.Rect = [4]float32{wx(space, r.Xmin), wy(space, r.Ymax), w, h}
	wb.Rad = fminf(rad, 0.5*fminf(w, h))
	wb.Radi = fmaxf(0, wb.Rad-outlineWidth)
	wb.Corners = corners
	if inner != nil {
		wb.Inner1 = *inner
		wb.Inner2 = *inner
	}
	if outline != nil {
		wb.Outline = *outline
	}
	wb.Pixelsize = outlineWidth
	rd.R.WidgetBase(&wb)
}

func (rd *Renderer) screenFill(space *Node, xmin, xmax, ymin, ymax float32, c [4]float32) {
	if xmax > xmin && ymax > ymin {
		rd.FillF(wx(space, xmin), wy(space, ymax), xmax-xmin, ymax-ymin, c)
	}
}

// roundedCorners fills the outside of rounded corners (rounded_corners).
func (rd *Renderer) roundedCorners(space *Node, rect *core.Rctf, color [4]float32, corners int) {
	rad := editorRadius()
	vec := [4][2]float32{{0.195, 0.02}, {0.55, 0.169}, {0.831, 0.45}, {0.98, 0.805}}
	for a := 0; a < 4; a++ {
		vec[a][0] *= rad
		vec[a][1] *= rad
	}
	var pts [7][2]float32
	pt := func(i int, x, y float32) {
		pts[i][0] = wx(space, x)
		pts[i][1] = wy(space, y)
	}
	poly := func() {
		out := make([][2]float32, 7)
		copy(out, pts[:])
		rd.R.Polygon(out, color)
	}
	if corners&CnrTL != 0 {
		pt(0, rect.Xmin-1, rect.Ymax)
		pt(1, rect.Xmin, rect.Ymax-rad)
		for a := 0; a < 4; a++ {
			pt(2+a, rect.Xmin+vec[a][1], rect.Ymax-rad+vec[a][0])
		}
		pt(6, rect.Xmin+rad, rect.Ymax)
		poly()
	}
	if corners&CnrTR != 0 {
		pt(0, rect.Xmax+1, rect.Ymax)
		pt(1, rect.Xmax-rad, rect.Ymax)
		for a := 0; a < 4; a++ {
			pt(2+a, rect.Xmax-rad+vec[a][0], rect.Ymax-vec[a][1])
		}
		pt(6, rect.Xmax, rect.Ymax-rad)
		poly()
	}
	if corners&CnrBR != 0 {
		pt(0, rect.Xmax+1, rect.Ymin)
		pt(1, rect.Xmax, rect.Ymin+rad)
		for a := 0; a < 4; a++ {
			pt(2+a, rect.Xmax-vec[a][1], rect.Ymin+rad-vec[a][0])
		}
		pt(6, rect.Xmax-rad, rect.Ymin)
		poly()
	}
	if corners&CnrBL != 0 {
		pt(0, rect.Xmin-1, rect.Ymin)
		pt(1, rect.Xmin+rad, rect.Ymin)
		for a := 0; a < 4; a++ {
			pt(2+a, rect.Xmin+rad-vec[a][0], rect.Ymin+vec[a][1])
		}
		pt(6, rect.Xmin, rect.Ymin+rad)
		poly()
	}
}

func themeColor(c [4]uint8, alphaFac float32) [4]float32 {
	out := RGBA(c)
	out[3] *= alphaFac
	return out
}

// -- edges -------------------------------------------------------------

// screenDrawEdges is screen_draw_edges.
func (rd *Renderer) screenDrawEdges(screenNode *Node) {
	screen := screenDataOf(screenNode)
	if screen.state != ScreenNormal || len(screenNode.Kids) < 2 {
		return // no edges on a screen with only one editor
	}
	border := RGBA(rd.Theme.EditorBorder)
	outline1 := RGBA(rd.Theme.EditorOutline)
	outline2 := RGBA(rd.Theme.EditorOutlineActive)
	edgeThickness := float32(uBorderWidth) * settingsNow().scale

	// The border color between the area's rect and its rect grown by the
	// edge thickness.
	for _, areaNode := range screenNode.Kids {
		area := areaOf(areaNode)
		in := rctfFromRcti(&area.totrct)
		out := in
		rctfPad(&out, edgeThickness, edgeThickness)
		rd.screenFill(screenNode, out.Xmin, out.Xmax, in.Ymax, out.Ymax, border)
		rd.screenFill(screenNode, out.Xmin, out.Xmax, out.Ymin, in.Ymin, border)
		rd.screenFill(screenNode, out.Xmin, in.Xmin, in.Ymin, in.Ymax, border)
		rd.screenFill(screenNode, in.Xmax, out.Xmax, in.Ymin, in.Ymax, border)
		rd.roundedCorners(screenNode, &in, border, CnrAll)
	}
	// Outset by 1/2 pixel, regardless of UI scale or pixel size.
	for _, areaNode := range screenNode.Kids {
		area := areaOf(areaNode)
		bounds := rctfFromRcti(&area.totrct)
		rctfPad(&bounds, 0.5, 0.5)
		line := outline1
		if areaNode == screen.active {
			line = outline2
		}
		rd.roundbox(screenNode, &bounds, nil, &line, Px(), editorRadius(), CnrAll)
	}
}

// screenDrawMoveHighlight is screen_draw_move_highlight.
func (rd *Renderer) screenDrawMoveHighlight(screenNode *Node, dirAxis int, animFactor float32) {
	screen := screenDataOf(screenNode)
	rect := core.Rctf{Xmin: 32767, Xmax: -32768, Ymin: 32767, Ymax: -32768}
	any := false
	for _, edge := range screen.edges {
		if edge.v1.editflag && edge.v2.editflag {
			any = true
			if dirAxis == AxisH {
				rect.Xmin = fminf(rect.Xmin, fminf(float32(edge.v1.x), float32(edge.v2.x)))
				rect.Xmax = fmaxf(rect.Xmax, fmaxf(float32(edge.v1.x), float32(edge.v2.x)))
				rect.Ymin = float32(edge.v1.y)
				rect.Ymax = rect.Ymin
			} else {
				rect.Ymin = fminf(rect.Ymin, fminf(float32(edge.v1.y), float32(edge.v2.y)))
				rect.Ymax = fmaxf(rect.Ymax, fmaxf(float32(edge.v1.y), float32(edge.v2.y)))
				rect.Xmin = float32(edge.v1.x)
				rect.Xmax = rect.Xmin
			}
		}
	}
	if !any {
		return
	}
	offset := float32(uBorderWidth) * settingsNow().scale
	width := fminf(2*offset, 5*settingsNow().scale)
	if dirAxis == AxisH {
		rctfPad(&rect, -offset, width)
	} else {
		rctfPad(&rect, width, -offset)
	}
	// the edge is the pixel at vert x/y: center the bar on it
	if dirAxis == AxisV {
		rect.Xmin += 0.5
		rect.Xmax += 0.5
	} else {
		rect.Ymin += 0.5
		rect.Ymax += 0.5
	}
	inner := [4]float32{1, 1, 1, 0.4 * animFactor}
	outline := themeColor(rd.Theme.EditorBorder, animFactor)
	rd.roundbox(screenNode, &rect, &inner, &outline, width-Px(), 2.5*settingsNow().scale, CnrAll)
}

// screenDrawRegionScaleHighlight is screen_draw_region_scale_highlight.
func (rd *Renderer) screenDrawRegionScaleHighlight(space *Node, region *Region) {
	rect := rctfFromRcti(&region.WinRct)
	px := float32(Px())
	switch region.Alignment {
	case RgnAlignRight:
		rect.Xmax = rect.Xmin - px
		rect.Xmin = rect.Xmax - 4*px
		rect.Ymax -= editorRadius()
		rect.Ymin += editorRadius()
	case RgnAlignLeft:
		rect.Xmin = rect.Xmax + px
		rect.Xmax = rect.Xmin + 4*px
		rect.Ymax -= editorRadius()
		rect.Ymin += editorRadius()
	case RgnAlignTop:
		rect.Ymax = rect.Ymin - px
		rect.Ymin = rect.Ymax - 4*px
		rect.Xmax -= editorRadius()
		rect.Xmin += editorRadius()
	case RgnAlignBottom:
		rect.Ymin = rect.Ymax + px
		rect.Ymax = rect.Ymin + 4*px
		rect.Xmax -= editorRadius()
		rect.Xmin += editorRadius()
	default:
		return
	}
	inner := [4]float32{1, 1, 1, 0.4}
	outline := [4]float32{0, 0, 0, 0.3}
	rd.roundbox(space, &rect, &inner, &outline, 1*px, 2.5*settingsNow().scale, CnrAll)
}

// -- split, join and dock previews -------------------------------------

// screenDrawAreaDragTip is screen_draw_area_drag_tip.
func (rd *Renderer) screenDrawAreaDragTip(screenNode *Node, x, y int, hint string, source *areaData) {
	areaName := source.node.Text
	margin := 4 * settingsNow().scale
	lineGap := 5 * settingsNow().scale
	lheight := rd.LineHeight()
	width := margin + fmaxf(rd.TextWidth(hint, false), rd.TextWidth(areaName, false)) + margin
	height := margin + lheight + lineGap + lheight + margin
	// Position of this hint relative to the mouse position (window pixels, y down).
	left := min(x+int(5*settingsNow().scale), screenNode.X+screenNode.W-int(width))
	top := max(y+int(7*settingsNow().scale), screenNode.Y)
	back := R(left, top, int(width), int(height))
	rd.WidgetTooltipBack(back)
	line1 := R(left+int(margin), top+int(margin), int(width-2*margin), int(lheight))
	line2 := R(left+int(margin), top+int(margin+lheight+lineGap), int(width-2*margin), int(lheight))
	rd.TextInPad(line1, hint, rd.Theme.Tooltip.Text, AlignLeft, false, 0)
	rd.TextInPad(line2, areaName, rd.Theme.Tooltip.Text, AlignLeft, false, 0)
}

func (rd *Renderer) screenDrawAreaClosed(space *Node, xmin, xmax, ymin, ymax, animFactor float32) {
	// Darken the area.
	rect := core.Rctf{Xmin: xmin, Xmax: xmax, Ymin: ymin, Ymax: ymax}
	darken := [4]float32{0, 0, 0, 0.7 * animFactor}
	rd.roundbox(space, &rect, &darken, nil, Px(), editorRadius(), CnrAll)
}

// screenDrawJoinHighlight is screen_draw_join_highlight.
func (rd *Renderer) screenDrawJoinHighlight(screenNode *Node, sa1, sa2 *areaData, dir int) {
	r1 := rctfFromRcti(&sa1.totrct)
	if dir == dirNone || sa2 == nil {
		// Darken source if docking.
		rd.screenDrawAreaClosed(screenNode, r1.Xmin, r1.Xmax, r1.Ymin, r1.Ymax, 1)
		return
	}
	r2 := rctfFromRcti(&sa2.totrct)
	animFactor := float32(1)
	// Rect of the combined areas.
	vertical := dirIsVertical(dir)
	var combined core.Rctf
	if vertical {
		combined.Xmin = fmaxf(r1.Xmin, r2.Xmin)
		combined.Xmax = fminf(r1.Xmax, r2.Xmax)
		combined.Ymin = fminf(r1.Ymin, r2.Ymin)
		combined.Ymax = fmaxf(r1.Ymax, r2.Ymax)
	} else {
		combined.Xmin = fminf(r1.Xmin, r2.Xmin)
		combined.Xmax = fmaxf(r1.Xmax, r2.Xmax)
		combined.Ymin = fmaxf(r1.Ymin, r2.Ymin)
		combined.Ymax = fminf(r1.Ymax, r2.Ymax)
	}

	offset1, offset2 := areaGetoffsets(sa1, sa2, dir)
	if offset1 < 0 || offset2 > 0 {
		// Show partial areas that will be closed.
		rs := [2]*core.Rctf{&r1, &r2}
		for i := 0; i < 2; i++ {
			r := rs[i]
			if vertical {
				if r.Xmin < combined.Xmin {
					rd.screenDrawAreaClosed(screenNode, r.Xmin, combined.Xmin, r.Ymin, r.Ymax, animFactor)
				}
				if r.Xmax > combined.Xmax {
					rd.screenDrawAreaClosed(screenNode, combined.Xmax, r.Xmax, r.Ymin, r.Ymax, animFactor)
				}
			} else {
				if r.Ymin < combined.Ymin {
					rd.screenDrawAreaClosed(screenNode, r.Xmin, r.Xmax, r.Ymin, combined.Ymin, animFactor)
				}
				if r.Ymax > combined.Ymax {
					rd.screenDrawAreaClosed(screenNode, r.Xmin, r.Xmax, combined.Ymax, r.Ymax, animFactor)
				}
			}
		}
	}
	// Outline the combined area.
	outline := [4]float32{1, 1, 1, 0.4 * animFactor}
	inner := [4]float32{1, 1, 1, 0.10 * animFactor}
	rd.roundbox(screenNode, &combined, &inner, &outline, Px(), editorRadius(), CnrAll)
	screen := screenDataOf(screenNode)
	rd.screenDrawAreaDragTip(screenNode, screen.jd.currentX, screen.jd.currentY, "Join Areas", sa1)
}

// screenDrawDockPreview is screen_draw_dock_preview.
func (rd *Renderer) screenDrawDockPreview(screenNode *Node, source, target *areaData, dockTarget int, factor float32) {
	if dockTarget == dockNone {
		return
	}
	animFactor := float32(1)
	outline := [4]float32{1, 1, 1, 0.4 * animFactor}
	inner := [4]float32{1, 1, 1, 0.1 * animFactor}
	border := themeColor(rd.Theme.EditorBorder, animFactor)
	halfLineWidth := float32(uBorderWidth) * settingsNow().scale

	dest := rctfFromRcti(&target.totrct)
	split := float32(0)
	corners := 0
	switch dockTarget {
	case DockRight:
		split = fminf(dest.Xmin+float32(target.WinX)*(1-factor),
			dest.Xmax-areaMinX*settingsNow().scale)
		dest.Xmin = split + halfLineWidth
		corners = CnrTL | CnrBL
	case DockLeft:
		split = fmaxf(dest.Xmax-float32(target.WinX)*(1-factor),
			dest.Xmin+areaMinX*settingsNow().scale)
		dest.Xmax = split - halfLineWidth
		corners = CnrTR | CnrBR
	case DockTop:
		split = fminf(dest.Ymin+float32(target.WinY)*(1-factor),
			dest.Ymax-headerYUnscaled*settingsNow().scale)
		dest.Ymin = split + halfLineWidth
		corners = CnrBR | CnrBL
	case DockBottom:
		split = fmaxf(dest.Ymax-float32(target.WinY)*(1-factor),
			dest.Ymin+headerYUnscaled*settingsNow().scale)
		dest.Ymax = split - halfLineWidth
		corners = CnrTR | CnrTL
	}
	rd.roundedCorners(screenNode, &dest, border, corners)
	rd.roundbox(screenNode, &dest, &inner, nil, Px(), editorRadius(), CnrAll)
	rd.roundbox(screenNode, &dest, nil, &outline, Px(), editorRadius(), CnrAll)

	if dockTarget != DockCenter {
		// Darken the split position itself.
		if dockTarget == DockRight || dockTarget == DockLeft {
			dest.Xmin = split - halfLineWidth
			dest.Xmax = split + halfLineWidth
		} else {
			dest.Ymin = split - halfLineWidth
			dest.Ymax = split + halfLineWidth
		}
		rd.screenFill(screenNode, dest.Xmin, dest.Xmax, dest.Ymin, dest.Ymax, border)
	}
	screen := screenDataOf(screenNode)
	hint := "Move area here"
	if dockTarget == DockCenter {
		hint = "Replace this area"
	}
	rd.screenDrawAreaDragTip(screenNode, screen.jd.currentX, screen.jd.currentY, hint, source)
}

// screenDrawSplitPreview is screen_draw_split_preview.
func (rd *Renderer) screenDrawSplitPreview(screenNode *Node, area *areaData, dirAxis int, factor float32) {
	outline := [4]float32{1, 1, 1, 0.4}
	inner := [4]float32{1, 1, 1, 0.10}
	border := RGBA(rd.Theme.EditorBorder)
	rect := rctfFromRcti(&area.totrct)
	if factor < 0.0001 || factor > 0.9999 {
		rd.roundbox(screenNode, &rect, &inner, &outline, Px(), editorRadius(), CnrAll)
		return
	}
	whole := rect
	x := (1-factor)*rect.Xmin + factor*rect.Xmax
	y := (1-factor)*rect.Ymin + factor*rect.Ymax
	x = clampf(x, rect.Xmin, rect.Xmax)
	y = clampf(y, rect.Ymin, rect.Ymax)
	halfLineWidth := float32(uBorderWidth) * settingsNow().scale

	// Outlined rectangle to left/below the split position.
	if dirAxis == AxisV {
		rect.Xmax = x - halfLineWidth
		rd.roundedCorners(screenNode, &rect, border, CnrBR|CnrTR)
	} else {
		rect.Ymax = y - halfLineWidth
		rd.roundedCorners(screenNode, &rect, border, CnrTR|CnrTL)
	}
	rd.roundbox(screenNode, &rect, &inner, &outline, Px(), editorRadius(), CnrAll)

	// Outlined rectangle to right/above the split position.
	rect = whole
	if dirAxis == AxisH {
		rect.Ymin = y + halfLineWidth
		rd.roundedCorners(screenNode, &rect, border, CnrBR|CnrBL)
	} else {
		rect.Xmin = x + halfLineWidth
		rd.roundedCorners(screenNode, &rect, border, CnrBL|CnrTL)
	}
	rd.roundbox(screenNode, &rect, &inner, &outline, Px(), editorRadius(), CnrAll)

	// Darken the split position itself.
	rect = whole
	if dirAxis == AxisH {
		rect.Ymin = y - halfLineWidth
		rect.Ymax = y + halfLineWidth
	} else {
		rect.Xmin = x - halfLineWidth
		rect.Xmax = x + halfLineWidth
	}
	rd.screenFill(screenNode, rect.Xmin, rect.Xmax, rect.Ymin, rect.Ymax, border)
}

// -- action zones and region backgrounds -------------------------------

// drawAzoneArrow is draw_azone_arrow: the arrow on a hidden region's tab.
func (rd *Renderer) drawAzoneArrow(space *Node, r *Rect, edge int) {
	size := 0.2 * float32(Unit())
	l, s := float32(1), float32(0.25)
	hl := l / 2
	points := [6][2]float32{{0, -hl}, {l, hl}, {l - s, hl + s}, {0, s + s - hl},
		{s - l, hl + s}, {-l, hl}}
	center := [2]float32{float32(r.Xmin+r.Xmax) / 2, float32(r.Ymin+r.Ymax) / 2}
	var axis, sign int
	switch edge {
	case aeBottomToTopLeft:
		axis, sign = 0, 1
	case aeTopToBottomRight:
		axis, sign = 0, -1
	case aeLeftToTopRight:
		axis, sign = 1, 1
	default:
		axis, sign = 1, -1
	}
	var pts [6][2]float32
	for i := 0; i < 6; i++ {
		var px, py float32
		if axis == 0 {
			px = center[0] + points[i][0]*size
			py = center[1] + points[i][1]*float32(sign)*size
		} else {
			px = center[0] + points[i][1]*float32(sign)*size
			py = center[1] + points[i][0]*size
		}
		pts[i][0] = wx(space, px)
		pts[i][1] = wy(space, py)
	}
	color := [4]float32{0.8, 0.8, 0.8, 0.4}
	out := make([][2]float32, 6)
	copy(out, pts[:])
	rd.R.Polygon(out, color)
}

// areaDrawAzones is area_draw_azones.
func (rd *Renderer) areaDrawAzones(space *Node, area *areaData) {
	for i := range area.azones {
		az := &area.azones[i]
		if az.Type == azoneRegion {
			region := az.Region.Rgn
			// only display tab or icons when the region is hidden
			if region.Flag&(RgnFlagHidden|RgnFlagTooSmall) == 0 {
				continue
			}
			corners := CnrTR | CnrBR
			switch az.Edge {
			case aeTopToBottomRight:
				corners = CnrTL | CnrTR
			case aeBottomToTopLeft:
				corners = CnrBR | CnrBL
			case aeLeftToTopRight:
				corners = CnrTL | CnrBL
			}
			color := [4]float32{0.05, 0.05, 0.05, 0.4}
			// Hit size is a bit larger than visible background.
			px := Px()
			rect := core.Rctf{Xmin: float32(az.Rect.Xmin) + px,
				Xmax: float32(az.Rect.Xmax) - px + 1,
				Ymin: float32(az.Rect.Ymin) + px, Ymax: float32(az.Rect.Ymax) - px + 1}
			rd.roundbox(space, &rect, &color, nil, 0, 4, corners)
			rd.drawAzoneArrow(space, &az.Rect, az.Edge)
		} else if az.Type == azoneFullscreen {
			// the corner icon that leaves focus mode
			u := float32(Unit())
			rd.Icon(IconsLookup("FULLSCREEN_EXIT"),
				wx(space, float32(az.Rect.Xmax)-u*0.5),
				wy(space, float32(az.Rect.Ymax)-u*0.5), nil, 0.75, 0)
		}
	}
}

// areaDrawRegionsBack is area_draw_regions_back.
func (rd *Renderer) areaDrawRegionsBack(areaNode *Node) {
	screenNode := areaScreen(areaNode)
	if screenNode != nil && screenHostContent(screenNode) {
		return
	}
	for _, c := range areaNode.Kids {
		region := regionOf(c)
		if c.W <= 0 || c.H <= 0 || c.Class == areaheaderClass || c.Class == sidebarClass {
			continue // hidden, or a region class that draws its own background
		}
		if region != nil && region.Overlap {
			continue // drawn over the main region, without a background
		}
		header := region != nil && (region.Type == RgnHeader ||
			region.Type == RgnToolHeader || region.Type == RgnFooter)
		col := rd.Theme.RegionBg
		if header {
			col = rd.Theme.AreaHeader
		}
		rd.Fill(float32(c.X), float32(c.Y), float32(c.W), float32(c.H), col)
	}
}
