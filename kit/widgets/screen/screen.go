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

import "github.com/emad-elsaid/bui-go/kit"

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
	x, y               int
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
	quadviewRatio  [2]float32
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
	if s, ok := n.Ext.(*screenData); ok {
		return s
	}
	return nil
}

func areaOf(n *kit.Node) *areaData {
	if n == nil {
		return nil
	}
	if a, ok := n.Ext.(*areaData); ok {
		return a
	}
	return nil
}

// areaScreen is AREA_SCREEN.
func areaScreen(n *kit.Node) *kit.Node {
	if n != nil && n.Parent != nil && n.Parent.Class == screenClass {
		return n.Parent
	}
	return nil
}

// uiHeaderOffset is UI_HEADER_OFFSET: 8 * scale (USER_AREA_CORNER_HANDLE off).
func uiHeaderOffset() float32 { return 8 * kit.Scale() }

// editorRadius is EDITORRADIUS.
func editorRadius() float32 { return 6 * kit.Scale() }

// borderPadding is BORDERPADDING.
func borderPadding() float32 { return uBorderWidth*kit.Scale() + 3*kit.Scale() }

// edgeAlignTolerance is EDGE_ALIGN_TOLERANCE.
func edgeAlignTolerance() float32 { return 7 * kit.Scale() }

// -- screen -----------------------------------------------------------

func screenInit(n *kit.Node) { n.Ext = &screenData{} }

func screenFree(n *kit.Node) {
	if screen := screenDataOf(n); screen != nil {
		screenGeomFree(screen)
		n.Ext = nil
	}
}

func screenHostContent(n *kit.Node) bool { return screenDataOf(n).hostContent }

func screenMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return 30 * kit.Unit(), 20 * kit.Unit()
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

func screenArrange(rd *kit.Renderer, n *kit.Node) {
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
			for k := 0; k < rects; k++ {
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

func screenDrawTree(rd *kit.Renderer, n *kit.Node) {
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
	if screen.op == opJoin && sa1 != nil {
		if sa1 == sa2 && screen.jd.splitFac > 0 {
			screenDrawSplitPreview(rd, n, sa1, screen.jd.splitDir, screen.jd.splitFac)
		} else if sa2 != nil && sa1 != sa2 {
			screenDrawJoinHighlight(rd, n, sa1, sa2, screen.jd.dir)
			if screen.jd.dir == dirNone {
				screenDrawDockPreview(rd, n, sa1, sa2, screen.jd.dockTarget, screen.jd.factor)
			}
		}
	} else if screen.op == opSplit && sa1 != nil && screen.jd.splitFac > 0 {
		screenDrawSplitPreview(rd, n, sa1, screen.jd.splitDir, screen.jd.splitFac)
	}
	rd.ClipPop()
}

func screenHit(n *kit.Node, x, y int) *kit.Node {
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
		if screenGeomFindActiveScredge(screen, &rect, sx, sy, int(borderPadding())) != nil {
			return n
		}
	}
	for i := len(n.Kids) - 1; i >= 0; i-- {
		if f := kit.Hit(n.Kids[i], x, y); f != nil {
			return f
		}
	}
	return nil
}

func screenMove(n *kit.Node, e *kit.InputEvent) int {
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

func screenAnimTarget(n *kit.Node) float32 {
	if screenDataOf(n).op == opMove {
		return 1
	}
	return 0
}

func screenAccept(n *kit.Node, child *kit.Node) bool {
	// only areas; past the first, only those the screen placed
	if child.Class != areaClass {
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

func screenDetach(n *kit.Node, child *kit.Node) {
	screen := screenDataOf(n)
	if child.Class != areaClass {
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

func screenDetached(n *kit.Node, child *kit.Node) {
	if child.Class != areaClass {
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

func screenSetNum(n *kit.Node, key string, v float64) bool {
	switch key {
	case "transparent":
		screenDataOf(n).hostContent = v != 0
		kit.Invalidate(n)
		return true
	}
	return false
}

func screenGetNum(n *kit.Node, key string) (float64, bool) {
	switch key {
	case "transparent":
		return boolFloat(screenDataOf(n).hostContent), true
	}
	return 0, false
}

func screenSetStr(n *kit.Node, key, v string) bool {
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

func screenGetStr(n *kit.Node, key string) (string, bool) {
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

var screenClass *kit.Class

// screenBehaviour is the screen class.
type screenBehaviour struct{}

func (screenBehaviour) ClassName() string { return "screen" }
func (screenBehaviour) Init(n *kit.Node)  { screenInit(n) }
func (screenBehaviour) Free(n *kit.Node)  { screenFree(n) }
func (screenBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return screenMeasure(rd, n)
}
func (screenBehaviour) Arrange(rd *kit.Renderer, n *kit.Node)  { screenArrange(rd, n) }
func (screenBehaviour) DrawTree(rd *kit.Renderer, n *kit.Node) { screenDrawTree(rd, n) }
func (screenBehaviour) Hit(n *kit.Node, x, y int) *kit.Node    { return screenHit(n, x, y) }
func (screenBehaviour) Press(n *kit.Node, e *kit.InputEvent) int {
	return screenOpPress(n, e)
}
func (screenBehaviour) Drag(n *kit.Node, e *kit.InputEvent) int {
	return screenOpDrag(n, e)
}
func (screenBehaviour) Release(n *kit.Node, e *kit.InputEvent) int {
	return screenOpRelease(n, e)
}
func (screenBehaviour) Cancel(n *kit.Node)                      { screenOpCancel(n) }
func (screenBehaviour) Move(n *kit.Node, e *kit.InputEvent) int { return screenMove(n, e) }
func (screenBehaviour) CursorAt(n *kit.Node, x, y int) int      { return screenCursorAt(n, x, y) }
func (screenBehaviour) ContextItems(n *kit.Node) []kit.MenuItem {
	return screenContextItems(n)
}
func (screenBehaviour) SetNum(n *kit.Node, key string, v float64) bool {
	return screenSetNum(n, key, v)
}
func (screenBehaviour) GetNum(n *kit.Node, key string) (float64, bool) { return screenGetNum(n, key) }
func (screenBehaviour) SetStr(n *kit.Node, key, v string) bool         { return screenSetStr(n, key, v) }
func (screenBehaviour) GetStr(n *kit.Node, key string) (string, bool)  { return screenGetStr(n, key) }
func (screenBehaviour) AnimTarget(n *kit.Node) float32                 { return screenAnimTarget(n) }
func (screenBehaviour) Accept(n *kit.Node, child *kit.Node) bool       { return screenAccept(n, child) }
func (screenBehaviour) Detach(n *kit.Node, child *kit.Node)            { screenDetach(n, child) }
func (screenBehaviour) Detached(n *kit.Node, child *kit.Node)          { screenDetached(n, child) }

// -- area -------------------------------------------------------------

func areaInit(n *kit.Node) {
	areaNextID++
	area := &areaData{id: areaNextID, node: n}
	n.Ext = area
}

func areaFree(n *kit.Node) {
	if area := areaOf(n); area != nil {
		areaFreePendingRegions(area)
		n.Ext = nil
	}
}

func areaMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	// the main region's natural size plus the regions around it
	w, h, sideW, sideH := 0, 0, 0, 0
	for _, c := range n.Kids {
		r := regionOf(c)
		cw, ch := kit.Natural(c, rd)
		if r == nil {
			w = max(w, cw)
			h = max(h, ch)
		} else if !regionIsHidden(r) && !r.Overlap && r.Alignment != RgnAlignFloat {
			if r.Alignment == RgnAlignLeft || r.Alignment == RgnAlignRight {
				if r.SizeX > 1 {
					sideW += int(float32(r.SizeX) * kit.Scale())
				} else {
					sideW += int(float32(regionTypeInfo(r.Type).PrefSizeX) * kit.Scale())
				}
			} else if regionTypeInfo(r.Type).FixedHeight {
				sideH += screenHeadersize()
			} else {
				sideH += ch
			}
		}
	}
	return max(w+sideW, 4*kit.Unit()), max(h+sideH, 2*screenHeadersize())
}

func areaArrange(rd *kit.Renderer, n *kit.Node) {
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

func areaDrawTree(rd *kit.Renderer, n *kit.Node) {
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
	for pass := 0; pass < 2; pass++ {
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

func areaHit(n *kit.Node, x, y int) *kit.Node {
	area := areaOf(n)
	sx, sy := spaceFromWindow(areaSpace(n), x, y)
	if areaActionzoneFindXY(area, sx, sy) != nil {
		return n
	}
	// regions over the main region first
	for pass := 1; pass >= 0; pass-- {
		for i := len(n.Kids) - 1; i >= 0; i-- {
			c := n.Kids[i]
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
			(r.Type == RgnHeader || r.Type == RgnToolHeader ||
				r.Type == RgnFooter || r.Type == RgnNavBar) {
			return n
		}
	}
	return nil
}

func areaSetStr(n *kit.Node, key, v string) bool {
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

func areaGetStr(n *kit.Node, key string) (string, bool) {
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

func areaAccept(n *kit.Node, child *kit.Node) bool {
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

var areaClass *kit.Class

// areaBehaviour is the area class.
type areaBehaviour struct{}

func (areaBehaviour) ClassName() string { return "area" }
func (areaBehaviour) Init(n *kit.Node)  { areaInit(n) }
func (areaBehaviour) Free(n *kit.Node)  { areaFree(n) }
func (areaBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return areaMeasure(rd, n)
}
func (areaBehaviour) Arrange(rd *kit.Renderer, n *kit.Node)  { areaArrange(rd, n) }
func (areaBehaviour) DrawTree(rd *kit.Renderer, n *kit.Node) { areaDrawTree(rd, n) }
func (areaBehaviour) Hit(n *kit.Node, x, y int) *kit.Node    { return areaHit(n, x, y) }
func (areaBehaviour) Press(n *kit.Node, e *kit.InputEvent) int {
	return areaOpPress(n, e)
}
func (areaBehaviour) Drag(n *kit.Node, e *kit.InputEvent) int {
	return areaOpDrag(n, e)
}
func (areaBehaviour) Release(n *kit.Node, e *kit.InputEvent) int {
	return areaOpRelease(n, e)
}
func (areaBehaviour) ForwardEvent(n *kit.Node) *kit.Node     { return areaScreen(n) }
func (areaBehaviour) Cancel(n *kit.Node)                     { areaOpCancel(n) }
func (areaBehaviour) Key(n *kit.Node, e *kit.InputEvent) int { return areaKey(n, e) }
func (areaBehaviour) CursorAt(n *kit.Node, x, y int) int     { return areaCursorAt(n, x, y) }
func (areaBehaviour) SetStr(n *kit.Node, key, v string) bool {
	return areaSetStr(n, key, v)
}
func (areaBehaviour) GetStr(n *kit.Node, key string) (string, bool) { return areaGetStr(n, key) }
func (areaBehaviour) Accept(n *kit.Node, child *kit.Node) bool      { return areaAccept(n, child) }
func (areaBehaviour) ContextItems(n *kit.Node) []kit.MenuItem       { return areaContextItems(n) }

// -- region properties -------------------------------------------------

// regionProps is region_props: the region state of a node that is one.
func regionProps(n *kit.Node) *Region {
	if rgnOf(n) != nil {
		if rgnOf(n).Type == RgnWindow {
			return nil
		}
		return rgnOf(n)
	}
	if n.Class == areaheaderClass || n.Class == sidebarClass {
		return regionEnsure(n)
	}
	return nil
}

func regionPropsChanged(n *kit.Node) {
	if n.Parent != nil && n.Parent.Class == areaClass {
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
		typ := regionTypeFromName(v)
		if typ < 0 {
			return -1
		}
		var area *kit.Node
		if n.Parent != nil && n.Parent.Class == areaClass {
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
	if screenNode == nil || (axis != AxisH && axis != AxisV) || !(factor > 0) || !(factor < 1) {
		return nil
	}
	newa := areaSplit(screenNode, area, axis, factor)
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
	screenAreaJoin(screenNode, keep, gone)
	apiDone(screenNode)
	return true
}

// AreaDock is BK_area_dock: move area beside target (factor) or into its
// place (DockCenter).
func AreaDock(area, target *kit.Node, where int, factor float32) bool {
	rd := kit.RendererOf(area)
	screenNode := apiScreen(rd, area)
	if screenNode == nil || apiScreen(rd, target) != screenNode || area == target ||
		where < DockLeft || where > DockCenter || !(factor > 0) || !(factor < 1) {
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

// NewScreen is a new "screen" node (empty; add an area and lay it out).
func NewScreen() *kit.Node { return kit.NewNodeOfClass(screenClass) }

// NewArea is a new "area" node showing editor.
func NewArea(editor string) *kit.Node {
	n := kit.NewNodeOfClass(areaClass)
	n.Text = editor
	return n
}

// ScreenOf is AREA_SCREEN: the screen an area is on, or nil.
func ScreenOf(area *kit.Node) *kit.Node { return areaScreen(area) }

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
	screenClass = kit.NewClass(screenBehaviour{},
		kit.ClassMeta{Flags: kit.ClsInteractive, AnimTime: 0.1}) // AREA_MOVE_LINE_FADEIN
	areaClass = kit.NewClass(areaBehaviour{},
		kit.ClassMeta{A11yRole: kit.RolePane, Flags: kit.ClsInteractive})
	kit.RegisterClass(screenClass)
	kit.RegisterClass(areaClass)
}

func init() {
	kit.RegionSetNum = regionSetNum
	kit.RegionGetNum = regionGetNum
	kit.RegionSetStr = regionSetStr
	kit.RegionGetStr = regionGetStr
	kit.SidebarTabsVisible = SidebarTabsVisible
}
