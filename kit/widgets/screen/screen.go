// The "screen" and "area" node classes, region properties and the C API.
// Faithful port of upstream kit/intern/screen/screen_node.c.
//
// A screen lays its areas out from their vertices (area_calc_totrct) and
// each area its regions (region_rect_recursive), every layout pass. Drawing
// follows wm_draw_window: the areas and their regions, then the screen's
// edges and the operators' overlays on top.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package screen

import (
	"slices"

	"github.com/emad-elsaid/bui-go/kit"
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

// screenData is BKScreen.
type screenData struct {
	verts []*scrVert
	edges []*scrEdge

	state       int
	resizeOnly  bool
	hostContent bool
	geomSig     uint64
	active      *kit.Node
	layout      string
	fadeAxis    int

	op int
	md screenMoveData
	jd screenJoinData

	menuX, menuY     int
	menuSA1, menuSA2 *kit.Node
}

// screenMoveData is sAreaMoveData.
type screenMoveData struct {
	bigger, smaller, origval int
	dirAxis                  int
	snapType                 int
	canExtend, extending     bool
	x, y                     int
	area1, area2             *kit.Node
}

// screenJoinData is sActionzoneData + sAreaJoinData.
type screenJoinData struct {
	sa1, sa2           *kit.Node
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
	Region *kit.Node
	Rect   kit.Rect
	Alpha  float32
}

// areaData is BKArea.
type areaData struct {
	node           *kit.Node
	id             uint32 // stable for the area's life, never reused: saved as "id"
	v1, v2, v3, v4 *scrVert
	totrct         kit.Rect
	WinX, WinY     int
	azones         []aZone
	full           int

	rmd        regionMoveData
	menuRegion *kit.Node

	pendingRegions []regionRecord
	newPending     bool
	closing        bool
}

// regionMoveData is the area's ciRegionScaleData (rmd).
type regionMoveData struct {
	region      *kit.Node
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

func screenDataOf(n *kit.Node) *screenData {
	if n == nil {
		return nil
	}
	if s, ok := n.Widget.(*Screen); ok {
		return &s.data
	}

	return nil
}

func areaOf(n *kit.Node) *areaData {
	if n == nil {
		return nil
	}
	if a, ok := n.Widget.(*Area); ok {
		return &a.data
	}

	return nil
}

// areaScreen is AREA_SCREEN.
func areaScreen(n *kit.Node) *kit.Node {
	if n != nil && n.Parent != nil && kit.Is[*Screen](n.Parent) {
		return n.Parent
	}

	return nil
}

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
	kit.Base
	data screenData
}

// NewScreen is a new "screen" node (empty; add an area and lay it out).
func NewScreen() *Screen {
	w := &Screen{}
	kit.InitBase(w)

	return w
}

// Destroy releases the screen’s vertices and edges.
func (widget *Screen) Destroy() {
	n := widget.BaseWidget()
	if screen := screenDataOf(n); screen != nil {
		screenGeomFree(screen)
	}
}

func screenHostContent(n *kit.Node) bool {
	return screenDataOf(n).hostContent
}

// Measure returns the pixel size of a 30 by 20 UI unit screen.
func (widget *Screen) Measure(rd *kit.Renderer) (int, int) {
	return 30 * rd.Unit(), 20 * rd.Unit()
}

// screenFirstArea is screen_add: the first area takes the whole screen.
func screenFirstArea(n *kit.Node, rect *kit.Rect) {
	screen := screenDataOf(n)
	sv1 := screenGeomVertexAdd(screen, rect.Xmin, rect.Ymin)
	sv2 := screenGeomVertexAdd(screen, rect.Xmin, rect.Ymax-1)
	sv3 := screenGeomVertexAdd(screen, rect.Xmax-1, rect.Ymax-1)
	sv4 := screenGeomVertexAdd(screen, rect.Xmax-1, rect.Ymin)

	screenGeomEdgeAdd(screen, sv1, sv2)
	screenGeomEdgeAdd(screen, sv2, sv3)
	screenGeomEdgeAdd(screen, sv3, sv4)
	screenGeomEdgeAdd(screen, sv4, sv1)
	screenAreaAttach(n, n.Kids[0], sv1, sv2, sv3, sv4)
}

func screenEnsureVerts(rd *kit.Renderer, n *kit.Node) {
	if len(screenDataOf(n).verts) != 0 || len(n.Kids) == 0 {
		return
	}
	// Before the first layout the screen has no size yet: its natural one.
	w, h := n.W, n.H
	if w < 2 || h < 2 {
		w, h = kit.Natural(n, rd)
	}
	rect := kit.Rect{Xmin: 0, Xmax: w, Ymin: 0, Ymax: h}
	screenFirstArea(n, &rect)
}

// Arrange fits the area layout to the current window rectangle.
func (widget *Screen) Arrange(rd *kit.Renderer) {
	n := widget.BaseWidget()
	if len(n.Kids) == 0 || n.W < 2 || n.H < 2 {
		return
	}
	rect := screenWindowRect(n)
	screenEnsureVerts(rd, n)
	screenGeomVerticesScale(n, &rect)

	for _, areaNode := range n.Kids {
		if !areaNode.Visible() {
			kit.Arrange(areaNode, n.X, n.Y, 0, 0, rd)
			continue
		}
		area := areaOf(areaNode)
		areaCalcTotrct(n, area, &rect)
		r := spaceToWindow(n, &area.totrct)
		kit.Arrange(areaNode, r.Xmin, r.Ymin, r.W(), r.H(), rd)
	}
	if screenHostContent(n) {
		// The host lays the region contents out: tell it when something moved.
		sig := uint64(1469598103934665603)

		for _, a := range n.Kids {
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
		if sig != screenDataOf(n).geomSig {
			screenDataOf(n).geomSig = sig
			kit.Emit(n, kit.EvConfigure, nil, float64(n.W), float64(n.H))
		}
	}
}

// DrawTree draws visible areas, borders and active operation previews.
func (widget *Screen) DrawTree(rd *kit.Renderer) {
	n := widget.BaseWidget()
	if !n.Visible() {
		return
	}
	r := kit.R(n.X-3, n.Y-3, n.W+6, n.H+6)
	if !rd.ClipVisible(r) {
		return
	}

	screen := screenDataOf(n)
	for _, k := range n.Kids {
		kit.DrawTree(k, rd)
	}
	rd.ClipPush(n.X, n.Y, n.W, n.H)
	screenDrawEdges(rd, n)
	if screen.op == opMove || n.Anim > 0 {
		// AREA_MOVE_LINE_FADEIN / _FADEOUT: squared in, squared out
		t := n.Anim
		factor := 1 - (1-t)*(1-t)
		if screen.op == opMove {
			factor = t * t
		}
		screenDrawMoveHighlight(rd, n, screen.fadeAxis, factor)
	}
	var sa1, sa2 *areaData
	if screen.jd.sa1 != nil {
		sa1 = areaOf(screen.jd.sa1)
	}
	if screen.jd.sa2 != nil {
		sa2 = areaOf(screen.jd.sa2)
	}

	switch {
	case screen.op == opJoin && sa1 != nil && sa1 == sa2 && screen.jd.splitFac > 0:

		screenDrawSplitPreview(rd, n, sa1, screen.jd.splitDir, screen.jd.splitFac)
	case screen.op == opJoin && sa1 != nil && sa2 != nil && sa1 != sa2:
		screenDrawJoinHighlight(rd, n, sa1, sa2, screen.jd.dir)
		if screen.jd.dir == dirNone {
			screenDrawDockPreview(rd, n, sa1, sa2, screen.jd.dockTarget, screen.jd.factor)
		}

	case screen.op == opSplit && sa1 != nil && screen.jd.splitFac > 0:
		screenDrawSplitPreview(rd, n, sa1, screen.jd.splitDir, screen.jd.splitFac)
	}
	rd.ClipPop()
}

// Hit prioritizes action zones over shared edges and area contents.
func (widget *Screen) Hit(x, y int) *kit.Node {
	n := widget.BaseWidget()
	screen := screenDataOf(n)

	sx, sy := spaceFromWindow(n, x, y)
	for _, areaNode := range n.Kids {
		if !areaNode.Visible() {
			continue
		}
		area := areaOf(areaNode)
		if az := areaActionzoneFindXY(area, sx, sy); az != nil {
			// Favor action zones over the edge zone.
			if az.Type == azoneArea {
				return n
			}

			return areaNode
		}
	}
	if screen.state == ScreenNormal {
		rect := screenWindowRect(n)
		if screenGeomFindActiveScredge(screen, &rect, sx, sy, int(borderPadding(kit.RendererOf(n)))) != nil {
			return n
		}
	}

	for _, v := range slices.Backward(n.Kids) {
		if f := kit.Hit(v, x, y); f != nil {
			return f
		}
	}

	return nil
}

// PointerMove updates the highlighted area under the pointer.
func (widget *Screen) PointerMove(e *kit.InputEvent) int {
	n := widget.BaseWidget()
	// the area under the pointer gets the brighter outline
	screen := screenDataOf(n)
	x, y := spaceFromWindow(n, e.X, e.Y)
	area := screenFindAreaXY(n, x, y)
	if area != screen.active {
		screen.active = area
		kit.Invalidate(n)

		return 1
	}

	return 0
}

// AnimTarget returns one during an edge move and zero otherwise.
func (widget *Screen) AnimTarget() float32 {
	n := widget.BaseWidget()
	if screenDataOf(n).op == opMove {
		return 1
	}

	return 0
}

// Accept permits the first area or another area already placed by the screen.
func (widget *Screen) Accept(child *kit.Node) bool {
	n := widget.BaseWidget()
	// only areas; past the first, only those the screen placed
	if !kit.Is[*Area](child) {
		return false
	}

	return len(n.Kids) == 0 || areaOf(child).v1 != nil
}

// screenClosing is screen_closing: an area's close handler is running.
func screenClosing(screenNode *kit.Node) bool {
	for _, areaNode := range screenNode.Kids {
		if areaOf(areaNode).closing {
			return true
		}
	}

	return false
}

// Detach closes a host-removed area before unlinking its geometry.
func (widget *Screen) Detach(child *kit.Node) {
	n := widget.BaseWidget()
	screen := screenDataOf(n)
	if !kit.Is[*Area](child) {
		return
	}
	area := areaOf(child)
	if area.closing || area.v1 == nil {
		return // the screen is closing it, or never placed it
	}
	nested := screenClosing(n) // from a close handler: that close cleans up
	area.closing = true

	for _, otherNode := range n.Kids {
		other := areaOf(otherNode)
		if other.full != 0 {
			screenStateApply(n, other.node, other.full)
			break
		}
	}
	if len(n.Kids) == 1 {
		screenGeomFree(screen) // the last one: the screen starts over
	} else if screenAreaClose(n, child, nil) && !nested {
		screenRemoveUnusedScredges(n)
		screenRemoveUnusedScrverts(screen)
	}
	area.closing = false // closed: its unlink comes next
}

// Detached clears placement and reports host removals after unlinking.
func (widget *Screen) Detached(child *kit.Node) {
	n := widget.BaseWidget()
	if !kit.Is[*Area](child) {
		return
	}
	area := areaOf(child)
	byHost := area.v1 != nil && !area.closing
	area.v1, area.v2, area.v3, area.v4 = nil, nil, nil, nil
	area.full = 0
	area.newPending = false
	if byHost && !screenClosing(n) {
		screenChanged(n)
	}
}

// SetNum toggles host-drawn content through the transparent property.
func (widget *Screen) SetNum(key string, v float64) bool {
	n := widget.BaseWidget()

	if key == "transparent" {
		screenDataOf(n).hostContent = v != 0
		kit.Invalidate(n)

		return true
	}

	return false
}

// GetNum reads the transparent property as zero or one.
func (widget *Screen) GetNum(key string) (float64, bool) {
	n := widget.BaseWidget()

	if key == "transparent" {
		return boolFloat(screenDataOf(n).hostContent), true
	}

	return 0, false
}

// SetStr restores a layout or limits operations to resizing.
func (widget *Screen) SetStr(key, v string) bool {
	n := widget.BaseWidget()

	switch key {
	case "layout":
		return screenLayoutSet(n, v)
	case "ops":
		if v != "all" && v != "resize" {
			return false
		}
		screenDataOf(n).resizeOnly = v == "resize"
		screenChanged(n)

		return true
	}

	return false
}

// GetStr returns the serialized layout or the allowed operation mode.
func (widget *Screen) GetStr(key string) (string, bool) {
	n := widget.BaseWidget()

	switch key {
	case "layout":
		return screenLayoutGet(n), true
	case "ops":
		if screenDataOf(n).resizeOnly {
			return "resize", true
		}

		return "all", true
	}

	return "", false
}

// WidgetInfo identifies an interactive screen with a 0.1-second animation.
func (*Screen) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "screen", Flags: kit.ClsInteractive, AnimTime: 0.1}
}

// CursorAt chooses a pointer for the current screen operation or hit location.
func (widget *Screen) CursorAt(x, y int) int {
	n := widget.BaseWidget()

	return screenCursorAt(n, x, y)
}

// -- area -------------------------------------------------------------

// Area hosts one main view and auxiliary editor regions.
type Area struct {
	kit.Base
	data areaData
}

// NewArea is a new "area" node showing editor.
func NewArea(editor string) *Area {
	a := &Area{}
	n := kit.InitBase(a)
	areaNextID++
	a.data = areaData{id: areaNextID, node: &a.Base}
	n.Text = editor

	return a
}

// Destroy discards pending region settings.
func (widget *Area) Destroy() {
	n := widget.BaseWidget()
	if area := areaOf(n); area != nil {
		areaFreePendingRegions(area)
	}
}

// Measure combines the main view with visible nonoverlapping regions.
func (widget *Area) Measure(rd *kit.Renderer) (int, int) {
	n := widget.BaseWidget()
	// the main region's natural size plus the regions around it
	w, h, sideW, sideH := 0, 0, 0, 0

	for _, c := range n.Kids {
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
func (widget *Area) Arrange(rd *kit.Renderer) {
	n := widget.BaseWidget()
	area := areaOf(n)
	if len(area.pendingRegions) > 0 {
		areaRestoreRegions(n) // the host has had its chance to create them
	}
	screenNode := areaScreen(n)
	var rect kit.Rect
	if screenNode != nil {
		rect = screenWindowRect(screenNode)
	}
	if n.W <= 0 || n.H <= 0 {
		for _, c := range n.Kids {
			kit.Arrange(c, n.X, n.Y, 0, 0, rd)
		}
		area.azones = area.azones[:0]

		return
	}
	if screenNode != nil {
		areaUpdateRegionSizes(rd, n, screenNode, &rect)
	} else {
		areaUpdateRegionSizes(rd, n, nil, nil)
	}
}

// DrawTree paints the main view beneath auxiliary regions and any lifted panel.
func (widget *Area) DrawTree(rd *kit.Renderer) {
	n := widget.BaseWidget()
	if !n.Visible() || n.W <= 0 || n.H <= 0 {
		return
	}
	r := kit.R(n.X-3, n.Y-3, n.W+6, n.H+6)
	if !rd.ClipVisible(r) {
		return
	}
	area := areaOf(n)
	space := areaSpace(n)
	rd.ClipPush(n.X, n.Y, n.W, n.H)
	areaDrawRegionsBack(rd, n)
	// the main region first, regions over it (overlapping ones float above)
	var lifted *kit.Node
	if rd.Ctx != nil {
		lifted = rd.Ctx.DragLift
	}
	var deferred *kit.Node

	for pass := range 2 {
		for _, c := range n.Kids {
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
	areaDrawAzones(rd, space, area)
	if area.rmd.active {
		screenDrawRegionScaleHighlight(rd, space, rgnOf(area.rmd.region))
	}
	rd.ClipPop()
}

// Hit tests action zones and auxiliary regions before the main view.
func (widget *Area) Hit(x, y int) *kit.Node {
	n := widget.BaseWidget()
	area := areaOf(n)
	sx, sy := spaceFromWindow(areaSpace(n), x, y)
	if areaActionzoneFindXY(area, sx, sy) != nil {
		return n
	}
	// regions over the main region first
	for pass := 1; pass >= 0; pass-- {
		for _, c := range slices.Backward(n.Kids) {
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
	screenNode := areaScreen(n)
	if screenNode != nil && screenHostContent(screenNode) {
		return nil
	}

	for _, c := range n.Kids {
		r := regionOf(c)
		if r != nil && r.Visible && c.Contains(x, y) &&
			regionHasMenu(r.Type) {
			return n
		}
	}

	return nil
}

// SetStr assigns an editor name or switches between normal, maximized and focus modes.
func (widget *Area) SetStr(key, v string) bool {
	n := widget.BaseWidget()

	switch key {
	case "editor":
		n.Text = v

		return true
	case "full":
		screenNode := areaScreen(n)
		var state int

		switch v {
		case "maximized":
			state = ScreenMaximized
		case "focus":
			state = ScreenFull
		case "":
			state = ScreenNormal
		default:
			state = -1
		}
		if state < 0 || screenNode == nil {
			return false
		}
		area := areaOf(n)
		if area.full != state {
			cur := state
			if area.full != 0 {
				cur = area.full
			}
			screenStateToggle(screenNode, n, cur)
			if state != ScreenNormal && area.full != state {
				screenStateToggle(screenNode, n, state)
			}
		}

		return true
	}

	return false
}

// GetStr reads the editor name or full-screen mode, empty in normal mode.
func (widget *Area) GetStr(key string) (string, bool) {
	n := widget.BaseWidget()

	switch key {
	case "editor":
		return n.Text, true
	case "full":
		switch areaOf(n).full {
		case ScreenMaximized:
			return "maximized", true
		case ScreenFull:
			return "focus", true
		}

		return "", true
	}

	return "", false
}

// Accept permits auxiliary regions and at most one main view.
func (widget *Area) Accept(child *kit.Node) bool {
	n := widget.BaseWidget()
	// one main region: other children say which region they are first
	if regionWanted(child) {
		return true
	}

	for _, c := range n.Kids {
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
func (widget *Area) ForwardEvent() *kit.Node {
	return areaScreen(&widget.Base)
}

// Key dispatches area and region shortcuts.
func (widget *Area) Key(e *kit.InputEvent) int {
	return areaKey(&widget.Base, e)
}

// -- region properties -------------------------------------------------

// regionProps is region_props: the region state of a node that is one.
func regionProps(n *kit.Node) *Region {
	if rgnOf(n) != nil {
		if rgnOf(n).Type == RgnWindow {
			return nil
		}

		return rgnOf(n)
	}
	if kit.Is[*Areaheader](n) || kit.Is[*Sidebar](n) {
		return regionEnsure(n)
	}

	return nil
}

func regionPropsChanged(n *kit.Node) {
	if n.Parent != nil && kit.Is[*Area](n.Parent) {
		kit.Relayout(n.Parent)
		kit.Invalidate(n.Parent)
	}
}

func regionAxisX(r *Region) bool {
	return r.Alignment == RgnAlignLeft || r.Alignment == RgnAlignRight
}

// regionSetNum is bk_region_set_num: 1 applied, 0 not this node's key,
// -1 a value it does not take.
func regionSetNum(n *kit.Node, key string, v float64) int {
	r := regionProps(n)
	if r == nil {
		return 0
	}

	switch key {
	case "size":
		if !(v >= 0 && v <= 10000) || r.Alignment == RgnAlignFloat { // NaN fails too
			return -1
		}
		if regionAxisX(r) {
			r.SizeX = int(v)
		} else if !regionTypeInfo(r.Type).FixedHeight {
			r.SizeY = int(v)
		}
	case "hidden":
		if v != 0 {
			r.Flag |= RgnFlagHidden
		} else {
			r.Flag &^= RgnFlagHidden
		}
	case "overlap":
		if v != 0 && !regionTypeInfo(r.Type).Overlap {
			return -1 // this type of region never overlaps
		}
		r.OverlapOff = v == 0
	case "resizable":
		if v != 0 {
			r.Flag &^= RgnFlagNoUserResize
		} else {
			r.Flag |= RgnFlagNoUserResize
		}
	case "maxsize":
		if v < 0 || v > 10000 {
			return -1
		}
		r.MaxSize = int(v)
	default:
		return 0
	}
	regionPropsChanged(n)

	return 1
}

// regionGetNum is bk_region_get_num.
func regionGetNum(n *kit.Node, key string) (float64, bool) {
	r := regionProps(n)
	if r == nil {
		return 0, false
	}

	switch key {
	case "size":
		if regionAxisX(r) {
			return float64(r.SizeX), true
		}

		return float64(r.SizeY), true
	case "hidden":
		return boolFloat(regionIsHidden(r)), true
	case "overlap":
		return boolFloat(regionTypeInfo(r.Type).Overlap && !r.OverlapOff), true
	case "resizable":
		return boolFloat(r.Flag&RgnFlagNoUserResize == 0), true
	case "maxsize":
		return float64(r.MaxSize), true
	}

	return 0, false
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

// regionSetStr is bk_region_set_str: 1 applied, 0 not this node's key,
// -1 a value it does not take.
func regionSetStr(n *kit.Node, key, v string) int {
	if key == "region" {
		return regionSetType(n, v)
	}
	r := regionProps(n)
	if r == nil {
		return 0
	}

	switch key {
	case "side":
		side := sideFromName(v)
		if side < 0 || regionTypeInfo(r.Type).AlignMask&(1<<side) == 0 {
			return -1
		}
		r.Alignment = side
	case "hotkey":
		_, keysym := kit.ComboParse(v)
		if v != "" && keysym == "" {
			return -1
		}
		if len(v) > 23 { // char key[24]
			v = v[:23]
		}
		r.Key = v
	default:
		return 0
	}
	regionPropsChanged(n)

	return 1
}

// regionGetStr is bk_region_get_str.
func regionGetStr(n *kit.Node, key string) (string, bool) {
	if key == "region" {
		if r := regionProps(n); r != nil {
			return regionTypeInfo(r.Type).Name, true
		}
		if rgnOf(n) != nil {
			return "window", true
		}

		return "", false
	}
	r := regionProps(n)
	if r == nil {
		return "", false
	}

	switch key {
	case "side":
		return sideName(r.Alignment), true
	case "hotkey":
		return r.Key, true
	}

	return "", false
}

// regionOverlaps is bk_region_overlaps: drawn over the main region, no background.
func regionOverlaps(n *kit.Node) bool {
	r := regionOf(n)

	return r != nil && r.Overlap
}

// -- the C API ---------------------------------------------------------

func apiScreen(rd *kit.Renderer, area *kit.Node) *kit.Node {
	screenNode := areaScreen(area)
	if screenNode != nil {
		screenEnsureVerts(rd, screenNode) // operations before the first layout
	}
	if screenNode != nil && areaOf(area).v1 != nil && !areaOf(area).closing {
		return screenNode
	}

	return nil
}

func apiDone(screenNode *kit.Node) {
	if screenClosing(screenNode) {
		return // an edit from a close handler: the close cleans up
	}
	screen := screenDataOf(screenNode)
	screenRemoveDoubleScredges(screen)
	screenRemoveUnusedScredges(screenNode)
	screenRemoveUnusedScrverts(screen)
	screenChanged(screenNode)
}

// AreaSplit is BK_area_split: split area at factor (0..1, from the left
// or bottom); the new area, or nil when it is too small.
func AreaSplit(area *kit.Node, axis int, factor float32) *kit.Node {
	rd := kit.RendererOf(area)
	screenNode := apiScreen(rd, area)
	validAxis := axis == AxisH || axis == AxisV
	if screenNode == nil || !validAxis || !(factor > 0 && factor < 1) {
		return nil
	}
	newa := splitScreenArea(screenNode, area, axis, factor)
	if newa == nil {
		return nil
	}
	// its BK_AREA_NEW handler may close it: found by its id, which is never reused
	id := areaOf(newa).id
	apiDone(screenNode)

	for _, c := range screenNode.Kids {
		if areaOf(c).id == id {
			return c
		}
	}

	return nil
}

// AreaJoin is BK_area_join: gone joins into keep along an edge.
func AreaJoin(keep, gone *kit.Node) bool {
	rd := kit.RendererOf(keep)
	screenNode := apiScreen(rd, keep)
	if screenNode == nil || apiScreen(rd, gone) != screenNode || keep == gone ||
		areaGetorientation(areaOf(keep), areaOf(gone)) == dirNone {
		return false
	}
	if !screenAreaJoin(screenNode, keep, gone) {
		return false
	}
	apiDone(screenNode)

	return true
}

// AreaDock is BK_area_dock: move area beside target (factor) or into its
// place (DockCenter).
func AreaDock(area, target *kit.Node, where int, factor float32) bool {
	rd := kit.RendererOf(area)
	screenNode := apiScreen(rd, area)
	if screenNode == nil || apiScreen(rd, target) != screenNode || area == target {
		return false
	}
	if where < DockLeft || where > DockCenter || !(factor > 0 && factor < 1) {
		return false
	}
	if !areaDockingApply(screenNode, area, target, where, factor) {
		return false
	}
	apiDone(screenNode)

	return true
}

// AreaSwap is BK_area_swap: the two areas trade places.
func AreaSwap(a, b *kit.Node) bool {
	rd := kit.RendererOf(a)
	screenNode := apiScreen(rd, a)
	if screenNode == nil || apiScreen(rd, b) != screenNode || a == b {
		return false
	}
	areaSwapspace(screenNode, a, b)
	screenChanged(screenNode)

	return true
}

// AreaClose is BK_area_close: a neighbor takes its place; false with none.
func AreaClose(area *kit.Node) bool {
	rd := kit.RendererOf(area)
	screenNode := apiScreen(rd, area)
	if screenNode == nil || !screenAreaClose(screenNode, area, nil) {
		return false
	}
	apiDone(screenNode)

	return true
}

// ScreenOf is AREA_SCREEN: the screen an area is on, or nil.
func ScreenOf(area *kit.Node) *kit.Node {
	return areaScreen(area)
}

// AreaRegion returns the area's child node of a region type ("window" for
// the main region), or nil.
func AreaRegion(area *kit.Node, region string) *kit.Node {
	typ := regionTypeFromName(region)
	if typ < 0 {
		return nil
	}

	return areaRegionFind(area, typ)
}

func init() {
}

func init() {
	kit.RegionSetNum = regionSetNum
	kit.RegionGetNum = regionGetNum
	kit.RegionSetStr = regionSetStr
	kit.RegionGetStr = regionGetStr
	kit.SidebarTabsVisible = SidebarTabsVisible
}

func regionSetType(n *kit.Node, v string) int {
	typ := regionTypeFromName(v)
	if typ < 0 {
		return -1
	}
	var area *kit.Node
	if n.Parent != nil && kit.Is[*Area](n.Parent) {
		area = n.Parent
	}
	if area != nil && typ != RgnWindow {
		other := areaRegionFind(area, typ)
		if other != nil && other != n {
			return -1 // one region of each type
		}
	}
	r := regionEnsure(n)
	if r.Type != typ {
		r.Type = typ
		r.Alignment = regionTypeInfo(typ).Alignment
	}
	regionPropsChanged(n)

	return 1
}
