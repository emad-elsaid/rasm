// The "screen" and "area" node classes, region properties and the C API.
// Faithful port of upstream kit/intern/screen/screen_node.c.
//
// A screen lays its areas out from their vertices (area_calc_totrct) and
// each area its regions (region_rect_recursive), every layout pass. Drawing
// follows wm_draw_window: the areas and their regions, then the screen's
// edges and the operators' overlays on top.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package screenmodel

import (
	"slices"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/areaheader"
	"github.com/emad-elsaid/bui-go/kit/widgets/sidebar"
)

// Screen states (bScreen.state).
const (
	ScreenNormal    = 0
	ScreenMaximized = 1
	ScreenFull      = 2
)

// Screen directions (eScreenDir).
const (
	dirNone = -1
	dirW    = 0
	dirN    = 1
	dirE    = 2
	dirS    = 3
)

// Screen layout axes (BK_AXIS_H / BK_AXIS_V).
const (
	AxisH int = 'h'
	AxisV int = 'v'
)

// Dock targets (BK_DOCK_*).
const (
	DockLeft = iota
	DockRight
	DockTop
	DockBottom
	DockCenter
)

const dockNone = -1

// Area events (BK_AREA_*).
const (
	AreaNew    = 1 + iota // a new area (a split): fill it for its "editor"
	AreaClosed            // the area is about to leave the screen
	AreaWindow            // dragged out of the window: open it in one
)

// AreaDockTarget is the C's enum; dockNone is DOCK_NONE.
type areaDockTarget = int

// The screen's operator in progress.
const (
	opNone = iota
	opMove
	opJoin
	opSwap
	opWindow
	opSplit
)

// Edge snapping modes (eSnapMode).
const (
	snapNone = iota
	snapAreaGrid
	snapFractionAndAdjacent
	snapBiggerSmallerOnly
)

// Action zones (AZONE_*).
const (
	azoneArea = 1 + iota
	azoneRegion
	azoneFullscreen
	azoneRegionQuad
)

// AZEdge: which edge of the region an action zone belongs to.
const (
	aeRightToTopLeft = iota
	aeLeftToTopRight
	aeTopToBottomRight
	aeBottomToTopLeft
)

// areaMaxAZones is AREA_MAX_AZONES.
const areaMaxAZones = 20

// screenMoveData is sAreaMoveData.
type screenMoveData struct {
	bigger, smaller, origval int
	dirAxis                  int
	snapType                 int
	canExtend, extending     bool
	x, y                     int
	area1, area2             *Area
}

// screenJoinData is sActionzoneData + sAreaJoinData.
type screenJoinData struct {
	sa1, sa2           *Area
	modifier           int
	dir                int
	splitDir           int
	dockTarget         areaDockTarget
	factor, splitFac   float32
	currentX, currentY int
	startX, startY     int
	outside            bool
	modal              bool
}

// aZone is AZone: an action zone in an area.
type aZone struct {
	Type   int
	Edge   int // AZEdge, AZONE_REGION
	Region *kit.Base
	Rect   kit.Rect
	Alpha  float32
}

// regionMoveData is the area's ciRegionScaleData (rmd).
type regionMoveData struct {
	region      *kit.Base
	edge        int
	origval     int
	maxSize     int
	origXY      [2]int
	active      bool
	hiddenStart bool // pressed on a hidden region: its saved size resets once a drag starts
}

// regionRecord is BKRegionRecord: saved region state waiting for its region.
type regionRecord struct {
	typ    int
	size   int
	hidden int
	side   string
}

var areaNextID uint32

// uiHeaderOffset is UI_HEADER_OFFSET: 8 * scale (USER_AREA_CORNER_HANDLE off).
func uiHeaderOffset(rd *kit.Renderer) float32 {
	return 8 * rd.Scale()
}

// editorRadius is EDITORRADIUS.
func editorRadius(rd *kit.Renderer) float32 {
	return 6 * rd.Scale()
}

// borderPadding is BORDERPADDING.
func borderPadding(rd *kit.Renderer) float32 {
	return uBorderWidth*rd.Scale() + 3*rd.Scale()
}

// edgeAlignTolerance is EDGE_ALIGN_TOLERANCE.
func edgeAlignTolerance(rd *kit.Renderer) float32 {
	return 7 * rd.Scale()
}

// -- screen -----------------------------------------------------------

// Screen tiles editor areas with shared, draggable edges.
type Screen struct {
	newArea func(string) *Area
	kit.Base
	kit.AnimationProgress

	verts []*scrVert
	edges []*scrEdge

	state       int
	resizeOnly  bool
	hostContent bool
	geomSig     uint64
	active      *Area
	layout      string
	fadeAxis    int

	op int
	md screenMoveData
	jd screenJoinData

	menuX, menuY     int
	menuSA1, menuSA2 *Area
}

// InitScreen supplies the area factory used for splits and saved layouts.
func InitScreen(s *Screen, create func(string) *Area) {
	s.newArea = create
}

// Destroy releases the screen’s vertices and edges.
func (screen *Screen) Destroy() {
	screen.freeGeometry()
}

// Measure returns the pixel size of a 30 by 20 UI unit screen.
func (screen *Screen) Measure(rd *kit.Renderer) (int, int) {
	return 30 * rd.Unit(), 20 * rd.Unit()
}

// Arrange fits the area layout to the current window rectangle.
func (screen *Screen) Arrange(rd *kit.Renderer) {
	if len(screen.Kids) == 0 || screen.W < 2 || screen.H < 2 {
		return
	}
	rect := screen.windowRect()
	screen.ensureVerts(rd)
	screen.scaleVertices(&rect)

	for _, area := range screen.areas {
		if !area.Visible() {
			kit.Arrange(area, screen.X, screen.Y, 0, 0, rd)
			continue
		}
		area.calcTotalRect(screen, &rect)
		r := spaceToWindow(kit.NodeRect(screen), &area.totrct)
		kit.Arrange(area, r.Xmin, r.Ymin, r.W(), r.H(), rd)
	}
	if screen.Transparent() {
		// The host lays the region contents out: tell it when something moved.
		sig := uint64(1469598103934665603)

		for _, a := range screen.Kids {
			rects := 1 + len(a.Kids)
			for k := range rects {
				c := a
				if k > 0 {
					c = a.Kids[k-1]
				}

				for _, v := range [4]int{c.X, c.Y, c.W, c.H} {
					sig = (sig ^ uint64(uint32(v))) * 1099511628211
				}
			}
		}
		if sig != screen.geomSig {
			screen.geomSig = sig
			kit.Emit(screen, kit.EvConfigure, nil, float64(screen.W), float64(screen.H))
		}
	}
}

// DrawTree draws visible areas, borders and active operation previews.
func (screen *Screen) DrawTree(rd *kit.Renderer) {
	if !screen.Visible() {
		return
	}
	r := kit.R(screen.X-3, screen.Y-3, screen.W+6, screen.H+6)
	if !rd.ClipVisible(r) {
		return
	}

	for _, k := range screen.areas {
		kit.DrawTree(k, rd)
	}
	rd.ClipPush(screen.X, screen.Y, screen.W, screen.H)
	screen.drawEdges(rd)
	if screen.op == opMove || screen.Anim > 0 {
		// AREA_MOVE_LINE_FADEIN / _FADEOUT: squared in, squared out
		t := screen.Anim
		factor := 1 - (1-t)*(1-t)
		if screen.op == opMove {
			factor = t * t
		}
		screen.drawMoveHighlight(rd, screen.fadeAxis, factor)
	}
	sa1, sa2 := screen.jd.sa1, screen.jd.sa2

	switch {
	case screen.op == opJoin && sa1 != nil && sa1 == sa2 && screen.jd.splitFac > 0:

		screen.drawSplitPreview(rd, sa1, screen.jd.splitDir, screen.jd.splitFac)
	case screen.op == opJoin && sa1 != nil && sa2 != nil && sa1 != sa2:
		screen.drawJoinHighlight(rd, sa1, sa2, screen.jd.dir)
		if screen.jd.dir == dirNone {
			screen.drawDockPreview(rd, sa1, sa2, screen.jd.dockTarget, screen.jd.factor)
		}

	case screen.op == opSplit && sa1 != nil && screen.jd.splitFac > 0:
		screen.drawSplitPreview(rd, sa1, screen.jd.splitDir, screen.jd.splitFac)
	}
	rd.ClipPop()
}

// Hit prioritizes action zones over shared edges and area contents.
func (screen *Screen) Hit(x, y int) *kit.Base {
	sx, sy := spaceFromWindow(kit.NodeRect(screen), x, y)
	for _, area := range screen.areas {
		if !area.Visible() {
			continue
		}
		if az := area.actionZoneAt(sx, sy); az != nil {
			// Favor action zones over the edge zone.
			if az.Type == azoneArea {
				return &screen.Base
			}

			return &area.Base
		}
	}
	if screen.state == ScreenNormal {
		rect := screen.windowRect()
		if screen.activeEdge(&rect, sx, sy, int(borderPadding(kit.RendererOf(screen)))) != nil {
			return &screen.Base
		}
	}

	for _, v := range slices.Backward(screen.Kids) {
		if f := kit.Hit(v, x, y); f != nil {
			return f
		}
	}

	return nil
}

// PointerMove updates the highlighted area under the pointer.
func (screen *Screen) PointerMove(e *kit.InputEvent) int {
	// the area under the pointer gets the brighter outline
	x, y := spaceFromWindow(kit.NodeRect(screen), e.X, e.Y)
	area := screen.areaAt(x, y)
	if area != screen.active {
		screen.active = area
		kit.Invalidate(screen)

		return 1
	}

	return 0
}

// AnimTarget returns one during an edge move and zero otherwise.
func (screen *Screen) AnimTarget() float32 {
	if screen.op == opMove {
		return 1
	}

	return 0
}

// Accept permits the first area or another area already placed by the screen.
func (screen *Screen) Accept(child *kit.Base) bool {
	// only areas; past the first, only those the screen placed
	area := AreaOf(child)
	if area == nil {
		return false
	}

	return len(screen.Kids) == 0 || area.v1 != nil
}

// Detach closes a host-removed area before unlinking its geometry.
func (screen *Screen) Detach(child *kit.Base) {
	area := AreaOf(child)
	if area == nil {
		return
	}
	if area.closing || area.v1 == nil {
		return // the screen is closing it, or never placed it
	}
	nested := screen.closing() // from a close handler: that close cleans up
	area.closing = true

	for _, other := range screen.areas {
		if other.full != 0 {
			screen.stateApply(other, other.full)
			break
		}
	}
	if len(screen.Kids) == 1 {
		screen.freeGeometry() // the last one: the screen starts over
	} else if screen.closeArea(area, nil) && !nested {
		screen.removeUnusedEdges()
		screen.removeUnusedVertices()
	}
	area.closing = false // closed: its unlink comes next
}

// Detached clears placement and reports host removals after unlinking.
func (screen *Screen) Detached(child *kit.Base) {
	area := AreaOf(child)
	if area == nil {
		return
	}
	byHost := area.v1 != nil && !area.closing
	area.v1, area.v2, area.v3, area.v4 = nil, nil, nil, nil
	area.full = 0
	area.newPending = false
	if byHost && !screen.closing() {
		screen.changed()
	}
}

// SetTransparent lets the host draw the screen contents.
func (screen *Screen) SetTransparent(on bool) {
	kit.Stale(screen)
	screen.hostContent = on
	kit.Invalidate(screen)
}

// Transparent reports whether the host draws the screen contents.
func (screen *Screen) Transparent() bool {
	return screen.hostContent
}

// SetResizeOnly restricts screen editing to dragging edges.
func (screen *Screen) SetResizeOnly(on bool) {
	kit.Stale(screen)
	screen.resizeOnly = on
	screen.changed()
}

// ResizeOnly reports whether only edge drags are enabled.
func (screen *Screen) ResizeOnly() bool {
	return screen.resizeOnly
}

// SetLayout restores a serialized layout and reports whether it parsed.
func (screen *Screen) SetLayout(layout string) bool {
	if screen == nil {
		return false
	}

	kit.Stale(screen)

	return screen.restoreLayout(layout)
}

// Layout serializes the current arrangement of areas and regions.
func (screen *Screen) Layout() string {
	if screen == nil {
		return ""
	}

	return screen.serializeLayout()
}

// WidgetInfo identifies an interactive screen with a 0.1-second animation.
func (*Screen) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "screen", Flags: kit.ClsInteractive, AnimTime: 0.1}
}

// firstArea is screen_add: the first area takes the whole screen.
func (screen *Screen) firstArea(rect *kit.Rect) {
	sv1 := screen.addVertex(rect.Xmin, rect.Ymin)
	sv2 := screen.addVertex(rect.Xmin, rect.Ymax-1)
	sv3 := screen.addVertex(rect.Xmax-1, rect.Ymax-1)
	sv4 := screen.addVertex(rect.Xmax-1, rect.Ymin)

	screen.addEdge(sv1, sv2)
	screen.addEdge(sv2, sv3)
	screen.addEdge(sv3, sv4)
	screen.addEdge(sv4, sv1)
	screen.attachArea(screen.area(0), sv1, sv2, sv3, sv4)
}

func (screen *Screen) ensureVerts(rd *kit.Renderer) {
	if len(screen.verts) != 0 || len(screen.Kids) == 0 {
		return
	}
	// Before the first layout the screen has no size yet: its natural one.
	w, h := screen.W, screen.H
	if w < 2 || h < 2 {
		w, h = kit.Natural(screen, rd)
	}
	rect := kit.Rect{Xmin: 0, Xmax: w, Ymin: 0, Ymax: h}
	screen.firstArea(&rect)
}

// closing is screen_closing: an area's close handler is running.
func (screen *Screen) closing() bool {
	for _, area := range screen.areas {
		if area.closing {
			return true
		}
	}

	return false
}

// -- area -------------------------------------------------------------

type areaGeometry struct {
	v1, v2, v3, v4 *scrVert
}

// Area hosts one main view and auxiliary editor regions.
type Area struct {
	kit.Base
	areaGeometry

	editor     string
	id         uint32 // stable for the area's life, never reused: saved as "id"
	totrct     kit.Rect
	winX, winY int
	azones     []aZone
	full       int

	rmd        regionMoveData
	menuRegion *kit.Base

	pendingRegions []regionRecord
	newPending     bool
	closing        bool
}

// InitArea assigns a stable identity and the initial editor.
func InitArea(a *Area, editor string) {
	areaNextID++
	a.id = areaNextID
	a.editor = editor
}

// Destroy discards pending region settings.
func (area *Area) Destroy() {
	area.freePendingRegions()
}

// Measure combines the main view with visible nonoverlapping regions.
func (area *Area) Measure(rd *kit.Renderer) (int, int) {
	// the main region's natural size plus the regions around it
	w, h, sideW, sideH := 0, 0, 0, 0

	for _, c := range area.Kids {
		r := regionOf(c)
		cw, ch := kit.Natural(c, rd)
		if r == nil {
			w = max(w, cw)
			h = max(h, ch)
			continue
		}
		if regionIsHidden(r) || r.Overlap || r.Alignment == RgnAlignFloat {
			continue
		}

		switch {
		case r.Alignment == RgnAlignLeft || r.Alignment == RgnAlignRight:

			if r.SizeX > 1 {
				sideW += int(float32(r.SizeX) * rd.Scale())
			} else {
				sideW += int(float32(regionTypeInfo(r.Type).PrefSizeX) * rd.Scale())
			}
		case regionTypeInfo(r.Type).FixedHeight:
			sideH += screenHeadersize(rd)
		default:
			sideH += ch
		}
	}

	return max(w+sideW, 4*rd.Unit()), max(h+sideH, 2*screenHeadersize(rd))
}

// Arrange restores pending regions and updates their rectangles and action zones.
func (area *Area) Arrange(rd *kit.Renderer) {
	if len(area.pendingRegions) > 0 {
		area.restoreRegions() // the host has had its chance to create them
	}
	screen := area.screen()
	var rect kit.Rect
	if screen != nil {
		rect = screen.windowRect()
	}
	if area.W <= 0 || area.H <= 0 {
		for _, c := range area.Kids {
			kit.Arrange(c, area.X, area.Y, 0, 0, rd)
		}
		area.azones = area.azones[:0]

		return
	}
	if screen != nil {
		area.updateRegionSizes(rd, screen, &rect)
	} else {
		area.updateRegionSizes(rd, nil, nil)
	}
}

// DrawTree paints the main view beneath auxiliary regions and any lifted panel.
func (area *Area) DrawTree(rd *kit.Renderer) {
	if !area.Visible() || area.W <= 0 || area.H <= 0 {
		return
	}
	r := kit.R(area.X-3, area.Y-3, area.W+6, area.H+6)
	if !rd.ClipVisible(r) {
		return
	}
	space := area.space()
	rd.ClipPush(area.X, area.Y, area.W, area.H)
	area.drawRegionBackgrounds(rd)
	// the main region first, regions over it (overlapping ones float above)
	var lifted *kit.Base
	if rd.Ctx != nil {
		lifted = rd.Ctx.DragLift
	}
	var deferred *kit.Base

	for pass := range 2 {
		for _, c := range area.Kids {
			if (regionOf(c) != nil) == (pass == 1) {
				if lifted != nil && lifted.IsWithin(c) {
					deferred = c // a dragged panel goes above every region
					continue
				}
				kit.DrawTree(c, rd)
			}
		}
	}
	if deferred != nil {
		kit.DrawTree(deferred, rd)
	}
	area.drawActionZones(rd, space)
	if area.rmd.active {
		screenDrawRegionScaleHighlight(rd, space, rgnOf(area.rmd.region))
	}
	rd.ClipPop()
}

// Hit tests action zones and auxiliary regions before the main view.
func (area *Area) Hit(x, y int) *kit.Base {
	sx, sy := spaceFromWindow(area.space(), x, y)
	if area.actionZoneAt(sx, sy) != nil {
		return &area.Base
	}
	// regions over the main region first
	for pass := 1; pass >= 0; pass-- {
		for _, c := range slices.Backward(area.Kids) {
			if (regionOf(c) != nil) != (pass == 1) {
				continue
			}
			if f := kit.Hit(c, x, y); f != nil {
				return f
			}
		}
	}
	// a header's empty space takes the right button, unless the host draws
	// what is in the regions
	screen := area.screen()
	if screen != nil && screen.Transparent() {
		return nil
	}

	for _, c := range area.Kids {
		r := regionOf(c)
		if r != nil && r.Visible && c.Contains(x, y) &&
			regionHasMenu(r.Type) {
			return &area.Base
		}
	}

	return nil
}

// SetEditor names the editor displayed in the area.
func (area *Area) SetEditor(editor string) {
	if area == nil {
		return
	}

	kit.Stale(area)
	area.editor = editor
}

// Editor returns the name of the displayed editor.
func (area *Area) Editor() string {
	if area == nil {
		return ""
	}

	return area.editor
}

// DisplayText supplies the editor name to accessibility readers.
func (area *Area) DisplayText() string {
	return area.Editor()
}

// SetFullMode switches an attached area to ScreenNormal, ScreenMaximized or ScreenFull.
func (area *Area) SetFullMode(state int) bool {
	kit.Stale(area)
	screen := area.screen()
	if screen == nil || state < ScreenNormal || state > ScreenFull {
		return false
	}
	if area.full == state {
		return true
	}
	if area.full != ScreenNormal {
		screen.stateToggle(area, area.full)
	}
	if state != ScreenNormal && area.full != state {
		screen.stateToggle(area, state)
	}

	return true
}

// FullMode returns ScreenNormal, ScreenMaximized or ScreenFull.
func (area *Area) FullMode() int {
	return area.full
}

// Accept permits auxiliary regions and at most one main view.
func (area *Area) Accept(child *kit.Base) bool {
	// one main region: other children say which region they are first
	if regionWanted(child) {
		return true
	}

	for _, c := range area.Kids {
		if regionOf(c) == nil {
			return false
		}
	}

	return true
}

// WidgetInfo exposes the area as an interactive pane.
func (*Area) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "area", A11yRole: kit.RolePane, Flags: kit.ClsInteractive}
}

// ForwardEvent returns the enclosing screen or nil for a standalone area.
func (area *Area) ForwardEvent() *kit.Base {
	return kit.BaseOf(area.screen())
}

// -- region properties -------------------------------------------------

// regionProps is region_props: the region state of a node that is one.
func regionProps(n *kit.Base) *Region {
	if n == nil {
		return nil
	}
	if rgnOf(n) != nil {
		if rgnOf(n).Type == RgnWindow {
			return nil
		}

		return rgnOf(n)
	}
	if kit.Is[*areaheader.Areaheader](n) || kit.Is[*sidebar.Sidebar](n) {
		return regionEnsure(n)
	}

	return nil
}

func regionPropsChanged(n *kit.Base) {
	if n.Parent != nil && AreaOf(n.Parent) != nil {
		kit.Relayout(n.Parent)
		kit.Invalidate(n.Parent)
	}
}

func regionAxisX(r *Region) bool {
	return r.Alignment == RgnAlignLeft || r.Alignment == RgnAlignRight
}

func sideFromName(v string) int {
	switch v {
	case "top":
		return RgnAlignTop
	case "bottom":
		return RgnAlignBottom
	case "left":
		return RgnAlignLeft
	case "right":
		return RgnAlignRight
	case "float":
		return RgnAlignFloat
	}

	return -1
}

func sideName(alignment int) string {
	switch alignment {
	case RgnAlignTop:
		return "top"
	case RgnAlignBottom:
		return "bottom"
	case RgnAlignLeft:
		return "left"
	case RgnAlignRight:
		return "right"
	}

	return "float"
}

// RegionOverlaps reports whether a child floats over the main region.
func (*Area) RegionOverlaps(n *kit.Base) bool {
	r := regionOf(n)

	return r != nil && r.Overlap
}

// -- the C API ---------------------------------------------------------

func (area *Area) editableScreen(rd *kit.Renderer) *Screen {
	screen := area.screen()
	if screen == nil {
		return nil
	}
	screen.ensureVerts(rd) // operations before the first layout
	if area.v1 != nil && !area.closing {
		return screen
	}

	return nil
}

func (screen *Screen) finishEdit() {
	if screen.closing() {
		return // an edit from a close handler: the close cleans up
	}
	screen.removeDuplicateEdges()
	screen.removeUnusedEdges()
	screen.removeUnusedVertices()
	screen.changed()
}

func (area *Area) split(axis int, factor float32) *Area {
	rd := kit.RendererOf(area)
	screen := area.editableScreen(rd)
	validAxis := axis == AxisH || axis == AxisV
	if screen == nil || !validAxis || !(factor > 0 && factor < 1) {
		return nil
	}
	newa := screen.splitArea(area, axis, factor)
	if newa == nil {
		return nil
	}
	// its BK_AREA_NEW handler may close it: found by its id, which is never reused
	id := newa.id
	screen.finishEdit()

	for _, c := range screen.areas {
		if c.id == id {
			return c
		}
	}

	return nil
}

// AreaJoin is BK_area_join: gone joins into keep along an edge.
func AreaJoin(keep, gone *Area) bool {
	rd := kit.RendererOf(keep)
	screen := keep.editableScreen(rd)
	if screen == nil || gone.editableScreen(rd) != screen || keep == gone ||
		keep.orientationTo(gone) == dirNone {
		return false
	}
	if !screen.joinAreas(keep, gone) {
		return false
	}
	screen.finishEdit()

	return true
}

// AreaDock is BK_area_dock: move area beside target (factor) or into its
// place (DockCenter).
func AreaDock(area, target *Area, where int, factor float32) bool {
	rd := kit.RendererOf(area)
	screen := area.editableScreen(rd)
	if screen == nil || target.editableScreen(rd) != screen || area == target {
		return false
	}
	if where < DockLeft || where > DockCenter || !(factor > 0 && factor < 1) {
		return false
	}
	if !screen.areaDockingApply(area, target, where, factor) {
		return false
	}
	screen.finishEdit()

	return true
}

// AreaSwap is BK_area_swap: the two areas trade places.
func AreaSwap(a, b *Area) bool {
	rd := kit.RendererOf(a)
	screen := a.editableScreen(rd)
	if screen == nil || b.editableScreen(rd) != screen || a == b {
		return false
	}
	screen.swapAreas(a, b)
	screen.changed()

	return true
}

// AreaClose is BK_area_close: a neighbor takes its place; false with none.
func AreaClose(area *Area) bool {
	rd := kit.RendererOf(area)
	screen := area.editableScreen(rd)
	if screen == nil || !screen.closeArea(area, nil) {
		return false
	}
	screen.finishEdit()

	return true
}

// RegionSetName assigns a region type unless the area already has one of that type.
func RegionSetName(w kit.Widget, v string) bool {
	n := kit.BaseOf(w)
	kit.Stale(n)
	typ := regionTypeFromName(v)
	if n == nil || typ < 0 {
		return false
	}
	area := AreaOf(n.Parent)
	if area != nil && typ != RgnWindow {
		other := area.region(typ)
		if other != nil && other != n {
			return false // one region of each type
		}
	}
	r := regionEnsure(n)
	if r.Type != typ {
		r.Type = typ
		r.Alignment = regionTypeInfo(typ).Alignment
	}
	regionPropsChanged(n)

	return true
}

func (screen *Screen) area(i int) *Area {
	return AreaOf(screen.Kids[i])
}

func (screen *Screen) areas(yield func(int, *Area) bool) {
	for i, child := range screen.Kids {
		if !yield(i, AreaOf(child)) {
			return
		}
	}
}

func (area *Area) screen() *Screen {
	if area == nil {
		return nil
	}

	return ScreenOf(area.Parent)
}

func (screen *Screen) screenState() *Screen {
	return screen
}

func (area *Area) areaState() *Area {
	return area
}

type areaOwner interface {
	kit.Widget
	areaState() *Area
}

type screenOwner interface {
	kit.Widget
	screenState() *Screen
}

// AreaOf finds the embedded area state of a widget or its base.
func AreaOf(w kit.Widget) *Area {
	if owner := kit.As[areaOwner](w); owner != nil {
		return owner.areaState()
	}

	return nil
}

// ScreenOf finds the embedded screen state of a widget or its base.
func ScreenOf(w kit.Widget) *Screen {
	if owner := kit.As[screenOwner](w); owner != nil {
		return owner.screenState()
	}

	return nil
}
