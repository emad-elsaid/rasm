// SPDX-License-Identifier: GPL-3.0-or-later

// Package screen manages tiled editor areas and interactive splits.
package screen

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/orderedjson"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/screenmodal"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

type screenMoveData struct {
	bigger, smaller, origval int
	dirAxis                  int
	snapType                 int
	canExtend, extending     bool
	x, y                     int
}

type screenJoinData struct {
	sa1, sa2           *area.Area
	modifier           int
	dir                int
	splitDir           int
	dockTarget         int
	factor, splitFac   float32
	currentX, currentY int
	startX, startY     int
	outside            bool
}

// Screen tiles editor areas with shared, draggable edges.
type Screen struct {
	rasm.Base
	rasm.Container
	rasm.AnimationProgress

	Areas    []*area.Area
	Axis     int
	Factor   float32
	Saved    string
	OnArea   func(*area.Area, int, int)
	OnWindow func(*area.Area)
	OnChange func(string)
	tiles    map[*area.Area]*tile

	verts      []*scrVert
	edges      []*scrEdge
	nextVertex int
	nextArea   uint32

	state       int
	EdgesOnly   bool
	HostContent bool
	geomSig     uint64
	active      *area.Area
	fadeAxis    int

	op      int
	md      screenMoveData
	jd      screenJoinData
	dragTip *column.Column

	menuX, menuY     int
	menuSA1, menuSA2 *area.Area
}

// -- area -------------------------------------------------------------

type areaGeometry struct {
	v1, v2, v3, v4 *scrVert
}

type tile struct {
	areaGeometry

	id                  uint32
	newPending, closing bool
}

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

type modalHost struct{ *Screen }

type savedLayout struct {
	vertices []image.Point
	areas    []savedArea
}

type savedArea struct {
	vertices [4]int
	editor   *string
	full     int
	regions  []savedRegion
}

type savedRegion struct {
	name, side   string
	size, hidden int
}

// Screen directions.
const (
	dirNone = -1
	dirW    = 0
	dirN    = 1
	dirE    = 2
	dirS    = 3
)

// Screen split axes.
const (
	AxisH = area.AxisH
	AxisV = area.AxisV
)

// Dock targets.
const (
	DockLeft = iota
	DockRight
	DockTop
	DockBottom
	DockCenter
)

const dockNone = -1

// Area events.
const (
	AreaNew    = 1 + iota // a new area (a split): fill it for its "editor"
	AreaClosed            // the area is about to leave the screen
	AreaWindow            // dragged out of the window: open it in one
)

// The screen's operator in progress.
const (
	opNone = iota
	opMove
	opJoin
	opSwap
	opWindow
	opSplit
)

// Edge snapping modes.
const (
	snapNone = iota
	snapAreaGrid
	snapFractionAndAdjacent
	snapBiggerSmallerOnly
)

// Screen display modes.
const (
	ScreenNormal    = area.ScreenNormal
	ScreenMaximized = area.ScreenMaximized
	ScreenFull      = area.ScreenFull
)

// SplitArea splits an area at factor and returns the new area.
func SplitArea(region *area.Area, axis int, factor float32) *area.Area {
	rd := rasm.RendererOf(region)
	screen := editableScreen(region, rd)
	validAxis := axis == AxisH || axis == AxisV

	if screen == nil || !validAxis || !(factor > 0 && factor < 1) {
		return nil
	}

	newa := screen.splitArea(region, axis, factor)
	if newa == nil {
		return nil
	}

	screen.finishEdit()

	if screen.areaIndex(newa) < 0 {
		return nil
	}

	return newa
}

// JoinArea merges gone into keep along their shared edge.
func JoinArea(keep, gone *area.Area) bool {
	rd := rasm.RendererOf(keep)
	screen := editableScreen(keep, rd)

	if screen == nil || editableScreen(gone, rd) != screen || keep == gone ||
		screen.orientationTo(keep, gone) == dirNone {
		return false
	}

	if !screen.joinAreas(keep, gone) {
		return false
	}

	screen.finishEdit()

	return true
}

// DockArea moves area beside target at the given split factor or replaces it for DockCenter.
func DockArea(region, target *area.Area, where int, factor float32) bool {
	rd := rasm.RendererOf(region)
	screen := editableScreen(region, rd)

	if screen == nil || editableScreen(target, rd) != screen || region == target {
		return false
	}

	if where < DockLeft || where > DockCenter || !(factor > 0 && factor < 1) {
		return false
	}

	if !screen.areaDockingApply(region, target, where, factor) {
		return false
	}

	screen.finishEdit()

	return true
}

// SwapArea exchanges the positions of two areas.
func SwapArea(a, b *area.Area) bool {
	rd := rasm.RendererOf(a)
	screen := editableScreen(a, rd)

	if screen == nil || editableScreen(b, rd) != screen || a == b {
		return false
	}

	screen.swapAreas(a, b)
	screen.changed()

	return true
}

// CloseArea lets a neighbor take the area's place and returns false if none exists.
func CloseArea(region *area.Area) bool {
	rd := rasm.RendererOf(region)
	screen := editableScreen(region, rd)

	if screen == nil || !screen.closeArea(region, nil) {
		return false
	}

	screen.finishEdit()

	return true
}

// CreateArea makes an area showing editor: the first area on an empty screen, else a split of the last one.
func CreateArea(s *Screen, editor string, axis int, factor float32) *area.Area {
	if s == nil {
		return nil
	}

	if s.ChildCount() == 0 {
		a := newArea(editor)
		s.Add(a)

		return a
	}

	a := SplitArea(s.area(s.ChildCount()-1), axis, factor)
	if a != nil {
		a.SetEditor(editor)
	}

	return a
}

// AreaFull is "", "maximized" or "focus".
func AreaFull(a *area.Area) string {
	if a != nil {
		switch a.FullMode() {
		case ScreenMaximized:
			return "maximized"
		case ScreenFull:
			return "focus"
		}
	}

	return ""
}

// Areas returns the areas in screen order.
func Areas(s *Screen) []*area.Area {
	if s == nil {
		return nil
	}

	var areas []*area.Area

	for _, child := range s.ChildBases() {
		a := rasm.As[*area.Area](child)

		areas = append(areas, a)
	}

	return areas
}

// AreaByEditor is the first area showing editor, or nil.
func AreaByEditor(s *Screen, editor string) *area.Area {
	if s == nil {
		return nil
	}

	for _, child := range s.ChildBases() {
		a := rasm.As[*area.Area](child)
		if a.Editor() == editor {
			return a
		}
	}

	return nil
}

// AreasByEditor is every area showing editor.
func AreasByEditor(s *Screen, editor string) []*area.Area {
	if s == nil {
		return nil
	}

	var out []*area.Area

	for _, child := range s.ChildBases() {
		a := rasm.As[*area.Area](child)
		if a.Editor() == editor {
			out = append(out, a)
		}
	}

	return out
}

// MaximizeArea enters Ctrl+Space maximized mode.
func MaximizeArea(a *area.Area) {
	if a != nil {
		a.SetFullMode(ScreenMaximized)
	}
}

// FocusArea enters Ctrl+Alt+Space focus mode.
func FocusArea(a *area.Area) {
	if a != nil {
		a.SetFullMode(ScreenFull)
	}
}

// RestoreArea leaves maximized/focus mode.
func RestoreArea(a *area.Area) {
	if a != nil {
		a.SetFullMode(ScreenNormal)
	}
}

func eventArea(w rasm.Widget, index int) *area.Area {
	if screen := rasm.As[*Screen](w); screen != nil {
		return rasm.As[*area.Area](screen.Child(index))
	}

	return rasm.As[*area.Area](w)
}

func borderPadding(rd *rasm.Renderer) float32 {
	return area.BorderWidth*rd.Scale() + 3*rd.Scale()
}

func edgeAlignTolerance(rd *rasm.Renderer) float32 {
	return 7 * rd.Scale()
}

// Init binds the screen at its final address.
func (screen *Screen) Init() {
	if screen.Widget() != nil {
		return
	}

	rasm.InitBase(screen, screen.Component())

	screen.dragTip = rasm.Init(&column.Column{})

	for range 2 {
		label := &text.Text{}
		screen.dragTip.Add(label)
		label.Meta.SetDecorative()
	}

	screen.addAreas(screen.Axis, screen.Factor, screen.Areas)

	screen.Areas = nil
	if screen.Saved != "" {
		screen.SetLayout(screen.Saved)
	}

	rasm.On(screen, rasm.Handlers{
		Area: func(source rasm.Widget, index, kind int) {
			region := eventArea(source, index)
			if kind == AreaWindow && screen.OnWindow != nil {
				screen.OnWindow(region)
			}

			if screen.OnArea != nil {
				screen.OnArea(region, index, kind)
			}
		},
		Change: func(rasm.Widget) {
			if screen.OnChange != nil {
				screen.OnChange(screen.SaveLayout())
			}
		},
	})
}

// Destroy releases the screen’s vertices and edges.
func (screen *Screen) Destroy() {
	screen.dragTip.Free()
	screen.freeGeometry()

	screen.tiles = nil
}

// Layout returns the pixel size of a 30 by 20 UI unit screen.
func (screen *Screen) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	return 30 * rd.LayoutUnit(), 20 * rd.LayoutUnit()
}

// Placed fits the area layout to the current window rectangle.
func (screen *Screen) Placed(rd *rasm.Renderer) {
	rasm.Layout(screen.dragTip, rd, rasm.Tight(float32(screen.Box().W), float32(screen.Box().H))).
		At(rd, float32(screen.Box().X), float32(screen.Box().Y))

	if screen.ChildCount() == 0 || screen.Box().W < 2 || screen.Box().H < 2 {
		return
	}

	rect := screen.windowRect()
	screen.ensureVerts(rd)
	screen.scaleVertices(&rect)

	for _, region := range screen.areas {
		if !region.Visible() {
			rasm.Layout(region, rd, rasm.Tight(0, 0)).At(rd, screen.Box().LayoutRect.Xmin, screen.Box().LayoutRect.Ymin)

			continue
		}

		screen.setAreaRect(region, &rect)

		space := rasm.NodeRect(screen)
		r := area.ToWindow(space, &region.Bounds)

		if r == space {
			layout := screen.Box().LayoutRect
			rasm.Layout(region, rd, rasm.Tight(layout.W(), layout.H())).At(rd, layout.Xmin, layout.Ymin)
		} else {
			rasm.Layout(region, rd, rasm.Tight(float32(r.Dx()), float32(r.Dy()))).
				At(rd, float32(r.Min.X), float32(r.Min.Y))
		}
	}

	if screen.Transparent() {
		// The host lays the region contents out: tell it when something moved.
		sig := uint64(1469598103934665603)

		for _, a := range screen.ChildBases() {
			rects := 1 + a.ChildCount()
			for k := range rects {
				c := a
				if k > 0 {
					c = a.ChildBase(k - 1)
				}

				for _, v := range [4]int{c.Box().X, c.Box().Y, c.Box().W, c.Box().H} {
					sig = (sig ^ uint64(int64(v)&0xffffffff)) * 1099511628211
				}
			}
		}

		if sig != screen.geomSig {
			screen.geomSig = sig
			rasm.Emit(screen, rasm.EvConfigure, nil, float64(screen.Box().W), float64(screen.Box().H))
		}
	}
}

// DrawTree draws visible areas, borders and active operation previews.
func (screen *Screen) DrawTree(rd *rasm.Renderer) {
	if !screen.Visible() {
		return
	}

	r := rasm.Pixels(rd.Bounds.X-3, rd.Bounds.Y-3, rd.Bounds.W+6, rd.Bounds.H+6)
	if !rd.ClipVisible(r) {
		return
	}

	for _, k := range screen.areas {
		rasm.DrawTree(k, rd)
	}

	rd.ClipPush(rd.Bounds.X, rd.Bounds.Y, rd.Bounds.W, rd.Bounds.H)
	screen.drawEdges(rd)

	if screen.op == opMove || screen.Anim > 0 {
		// Fade in and out quadratically.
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
func (screen *Screen) Hit(x, y int) *rasm.Base {
	sx, sy := area.FromWindow(rasm.NodeRect(screen), x, y)
	for _, region := range screen.areas {
		if !region.Visible() {
			continue
		}

		if az := region.ActionZoneAt(sx, sy); az != nil {
			// Favor action zones over the edge zone.
			if az.Type == area.ZoneCorner {
				return &screen.Base
			}

			return &region.Base
		}
	}

	if screen.state == ScreenNormal {
		rect := screen.windowRect()
		if screen.activeEdge(&rect, sx, sy, int(borderPadding(rasm.RendererOf(screen)))) != nil {
			return &screen.Base
		}
	}

	for i := screen.ChildCount() - 1; i >= 0; i-- {
		v := screen.ChildBase(i)
		if v.Parent() != &screen.Base {
			continue
		}

		if f := rasm.Hit(v, x, y); f != nil {
			return f
		}
	}

	return nil
}

// PointerMove updates the highlighted area under the pointer.
func (screen *Screen) PointerMove(e *input.Event) int {
	// the area under the pointer gets the brighter outline
	x, y := area.FromWindow(rasm.NodeRect(screen), e.X, e.Y)
	region := screen.areaAt(x, y)

	if region != screen.active {
		screen.active = region
		screen.Invalidate()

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
func (screen *Screen) Accept(child *rasm.Base) bool {
	// only areas; past the first, only those the screen placed
	region := rasm.As[*area.Area](child)
	if region == nil {
		return false
	}

	return screen.ChildCount() == 0 || screen.tiles[region] != nil
}

// Detach closes a host-removed area before unlinking its geometry.
func (screen *Screen) Detach(child *rasm.Base) {
	region := rasm.As[*area.Area](child)
	if region == nil {
		return
	}

	if screen.tiles[region] == nil || screen.tiles[region].closing {
		return // the screen is closing it, or never placed it
	}

	nested := screen.closing() // from a close handler: that close cleans up

	screen.tiles[region].closing = true

	screen.restoreAreas()

	if screen.ChildCount() == 1 {
		screen.freeGeometry() // the last one: the screen starts over
	} else if screen.closeArea(region, nil) && !nested {
		screen.removeUnusedEdges()
		screen.removeUnusedVertices()
	}

	screen.tiles[region].closing = false // closed: its unlink comes next
}

// Detached clears placement and reports host removals after unlinking.
func (screen *Screen) Detached(child *rasm.Base) {
	region := rasm.As[*area.Area](child)
	if region == nil {
		return
	}

	byHost := screen.tiles[region] != nil && !screen.tiles[region].closing

	delete(screen.tiles, region)
	region.ApplyMode(0)

	if byHost && !screen.closing() {
		screen.changed()
	}
}

// SetTransparent lets the host draw the screen contents.
func (screen *Screen) SetTransparent(on bool) {
	screen.Stale()

	screen.HostContent = on
	screen.Invalidate()
}

// Transparent reports whether the host draws the screen contents.
func (screen *Screen) Transparent() bool {
	return screen.HostContent
}

// SetResizeOnly restricts screen editing to dragging edges.
func (screen *Screen) SetResizeOnly(on bool) {
	screen.Stale()

	screen.EdgesOnly = on
	screen.changed()
}

// ResizeOnly reports whether only edge drags are enabled.
func (screen *Screen) ResizeOnly() bool {
	return screen.EdgesOnly
}

// SetLayout restores a serialized layout and reports whether it parsed.
func (screen *Screen) SetLayout(layout string) bool {
	if screen == nil {
		return false
	}

	screen.Stale()

	return screen.restoreLayout(layout)
}

// SaveLayout serializes the current arrangement of areas and regions.
func (screen *Screen) SaveLayout() string {
	if screen == nil {
		return ""
	}

	screen.ensureVerts(rasm.RendererOf(screen))

	return screen.serializeLayout()
}

// Metadata identifies an interactive screen with a 0.1-second animation.
func (*Screen) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "screen", Flags: rasm.ClsInteractive, AnimTime: 100 * time.Millisecond}
}

// ToggleArea changes the screen mode and notifies the host.
func (screen *Screen) ToggleArea(index, state int) {
	region := rasm.As[*area.Area](screen.Child(index))
	if region == nil || state < ScreenNormal || state > ScreenFull {
		return
	}

	screen.stateApply(region, state)
	screen.changed()
}

// Press starts a corner gesture or edge drag at the pointer.
func (screen *Screen) Press(e *input.Event) int {
	x, y := eventSpace(rasm.NodeRect(screen), e)

	screen.op = opNone

	if !screen.EdgesOnly && screen.state == ScreenNormal {
		for _, region := range screen.areas {
			az := region.ActionZoneAt(x, y)
			if az != nil && az.Type == area.ZoneCorner {
				screen.jd = screenJoinData{}
				screen.jd.sa1 = region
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

	if screen.areaMoveInit(x, y, e.Shift(), e.Ctrl()) {
		return 1
	}

	return 0
}

// Drag updates the active screen gesture and its preview.
func (screen *Screen) Drag(e *input.Event) int {
	x, y := eventSpace(rasm.NodeRect(screen), e)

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

// Release completes the active screen gesture.
func (screen *Screen) Release(e *input.Event) int {
	x, y := eventSpace(rasm.NodeRect(screen), e)
	op := screen.op

	screen.op = opNone
	switch op {
	case opMove:
		screen.op = opMove
		screen.areaMoveExit(true)
	case opJoin:
		if !e.Dragged {
			if screen.jd.sa1.HeaderCorner(x, y) {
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

// Cancel ends the gesture and restores a dragged edge to its starting position.
func (screen *Screen) Cancel() {
	if screen.op == opMove {
		// Restore the exact starting position.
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
			return input.CursorEW
		}

		return input.CursorNS
	case opJoin:
		return screen.areaJoinCursor()
	case opSwap:
		if screen.jd.sa2 != nil {
			return input.CursorMove
		}

		return input.CursorNotAllowed
	case opWindow:
		return input.CursorCrosshair
	}

	x, y := area.FromWindow(rasm.NodeRect(screen), wxp, wyp)
	for _, region := range screen.areas {
		if az := region.ActionZoneAt(x, y); az != nil && az.Type == area.ZoneCorner {
			return input.CursorCrosshair
		}
	}

	if actedge := screen.edgeAt(x, y); actedge != nil {
		if screenGeomEdgeIsHorizontal(actedge) {
			return input.CursorNS
		}

		return input.CursorEW
	}

	return input.CursorDefault
}

// ContextItems returns the menu for the edge under the pointer.
func (screen *Screen) ContextItems() []rasm.MenuItem {
	ctx := screen.Ctx()
	if ctx == nil || screen.EdgesOnly || screen.state != ScreenNormal {
		return nil
	}

	x, y := area.FromWindow(rasm.NodeRect(screen), ctx.PointerX, ctx.PointerY)
	edge, sa1, sa2 := screen.areasAtEdge(x, y)

	if edge == nil {
		return nil
	}

	screen.menuX = x
	screen.menuY = y
	screen.menuSA1 = sa1
	screen.menuSA2 = sa2

	var items []rasm.MenuItem

	items = append(items, menuItem("Vertical Split", icons.SplitVertical(),
		func() { screen.menuSplit(AxisV) }))
	items = append(items, menuItem("Horizontal Split", icons.SplitHorizontal(),
		func() { screen.menuSplit(AxisH) }))

	if sa1 != nil && sa2 != nil {
		items = append(items, rasm.MenuItem{Text: "-"})
		// Join needs two very similar areas.
		dir := screen.orientationTo(sa1, sa2)
		if dir != dirNone {
			first, second := "Join Right", "Join Left"
			icon1, icon2 := icons.AreaJoin(), icons.AreaJoinLeft()

			if dir == dirN || dir == dirS {
				first, second = "Join Up", "Join Down"
				icon1, icon2 = icons.AreaJoinUp(), icons.AreaJoinDown()
			}

			items = append(items,
				menuItem(first, icon1, func() {
					screen.menuJoinInto(screen.menuSA2, screen.menuSA1)
				}),
				menuItem(second, icon2, func() {
					screen.menuJoinInto(screen.menuSA1, screen.menuSA2)
				}))
			items = append(items, rasm.MenuItem{Text: "-"})
		}

		// Swap just needs two areas.
		items = append(items, menuItem("Swap Areas", icons.AreaSwap(),
			func() {
				screen.swapAreas(screen.menuSA1, screen.menuSA2)
				screen.changed()
			}))
	}

	if screen.edgeCanExtend(rasm.RendererOf(screen), edge) {
		items = append(items, rasm.MenuItem{Text: "-"})
		items = append(items, menuItem("Merge Edge", icons.Icon{}, screen.menuMergeEdge))
	}

	return items
}

// AreaMenu supplies the common actions at the end of each area menu.
func (screen *Screen) AreaMenu(index int, items []rasm.MenuItem, touch bool) []rasm.MenuItem {
	region := rasm.As[*area.Area](screen.Child(index))

	if region == nil || screen.EdgesOnly {
		return items
	}

	if touch {
		items = append(items,
			menuItem("Horizontal Split", icons.SplitHorizontal(),
				func() { screen.menuAreaSplit(region, AxisH) }),
			menuItem("Vertical Split", icons.SplitVertical(),
				func() { screen.menuAreaSplit(region, AxisV) }),
			rasm.MenuItem{Text: "-"})
	}

	if region.FullMode() == 0 {
		label := "Move/Split Area"
		if touch {
			label = "Move/Join/Dock Area"
		}

		items = append(items, menuItem(label, icons.AreaDock(), func() { screen.menuAreaJoin(region) }))
		items = append(items, rasm.MenuItem{Text: "-"})
	}

	label := "Maximize Area"
	if region.FullMode() != 0 {
		label = "Restore Areas"
	}

	items = append(items, menuItem(label, icons.Icon{}, func() { screen.menuAreaMaximize(region) }))
	if region.FullMode() == 0 {
		items = append(items, menuItem("Focus Mode", icons.Icon{}, func() { screen.menuAreaFocus(region) }))
	}

	items = append(items, menuItem("Duplicate Area into New Window", icons.Icon{}, func() {
		screen.areaWindowRequest(region)
	}))
	if screen.canClose(region) && region.FullMode() == 0 {
		items = append(items, rasm.MenuItem{Text: "-"})
		items = append(items, menuItem("Close Area", icons.X(), func() {
			if screen.closeArea(region, nil) {
				screen.removeUnusedEdges()
				screen.removeUnusedVertices()
				screen.changed()
			}
		}))
	}

	return items
}

// firstArea gives the first area the whole screen.
func (screen *Screen) firstArea(rect *image.Rectangle) {
	sv1 := screen.addVertex(rect.Min.X, rect.Min.Y)
	sv2 := screen.addVertex(rect.Min.X, rect.Max.Y-1)
	sv3 := screen.addVertex(rect.Max.X-1, rect.Max.Y-1)
	sv4 := screen.addVertex(rect.Max.X-1, rect.Min.Y)

	screen.addEdge(sv1, sv2)
	screen.addEdge(sv2, sv3)
	screen.addEdge(sv3, sv4)
	screen.addEdge(sv4, sv1)
	screen.attachArea(screen.area(0), sv1, sv2, sv3, sv4)
}

func (screen *Screen) ensureVerts(rd *rasm.Renderer) {
	if len(screen.verts) != 0 || screen.ChildCount() == 0 {
		return
	}

	// Before the first layout the screen has no size yet: its natural one.
	w, h := screen.Box().W, screen.Box().H
	if w < 2 || h < 2 {
		nw, nh := rasm.Layout(screen, rd, rasm.Loose(0)).Preferred()

		w, h = scalar.IRound(nw), scalar.IRound(nh)
	}

	rect := image.Rectangle{Max: image.Pt(w, h)}
	screen.firstArea(&rect)
}

// closing reports whether an area's close handler is running.
func (screen *Screen) closing() bool {
	for _, region := range screen.areas {
		if t := screen.tiles[region]; t != nil && t.closing {
			return true
		}
	}

	return false
}

func editableScreen(region *area.Area, rd *rasm.Renderer) *Screen {
	screen := areaScreen(region)
	if screen == nil {
		return nil
	}

	screen.ensureVerts(rd) // operations before the first layout

	if screen.tiles[region] != nil && !screen.tiles[region].closing {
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

func (screen *Screen) area(i int) *area.Area {
	return rasm.As[*area.Area](screen.Child(i))
}

func (screen *Screen) areas(yield func(int, *area.Area) bool) {
	for i, child := range screen.ChildBases() {
		if !yield(i, rasm.As[*area.Area](child)) {
			return
		}
	}
}

func newArea(editor string) *area.Area {
	return rasm.Init(&area.Area{EditorName: editor})
}

// addAreas installs templates in visual order, splitting each successive area.
func (screen *Screen) addAreas(axis int, factor float32, areas []*area.Area) {
	if axis != AxisH {
		axis = AxisV
	}

	if factor <= 0 || factor >= 1 {
		factor = 0.5
	}

	// rasm factors run from the left, and from the bottom for AxisH
	splitFactor := factor
	if axis == AxisH {
		splitFactor = 1 - factor
	}

	newIsFirst := splitFactor <= 0.5
	if axis == AxisH {
		newIsFirst = splitFactor > 0.5
	}

	var current *area.Area

	for _, tpl := range areas {
		if tpl == nil {
			continue
		}

		if current == nil {
			screen.Add(tpl)

			current = tpl

			continue
		}

		next := SplitArea(current, axis, splitFactor)
		if next == nil {
			break
		}

		if newIsFirst {
			// Move the current area before installing the next template.
			moveArea(current, next)
			moveArea(tpl, current)
		} else {
			moveArea(tpl, next)

			current = next
		}
	}
}

// moveArea hands a template's editor and children to an area node.
func moveArea(tpl, dst *area.Area) {
	if tpl == nil || dst == nil || tpl == dst {
		return
	}

	dst.SetEditor(tpl.Editor())

	dst.SetVisible(tpl.Visible())
	dst.SetEnabled(!tpl.Disabled)
	dst.SetEvents(tpl.EventsEnabled())
	dst.SetViewEvents(tpl.ViewEventsEnabled())

	dst.Retained, tpl.Retained = tpl.Retained, false
	dst.MoveHandlers(tpl)

	tpl.MoveChildrenTo(dst)
}

// -- primitives in screen space ----------------------------------------

func rctfPad(r *rasm.Rect, x, y float32) {
	r.Xmin -= x

	r.Xmax += x

	r.Ymin -= y

	r.Ymax += y
}

func wx(space image.Rectangle, x float32) float32 {
	return float32(space.Min.X) + x
}

func wy(space image.Rectangle, y float32) float32 {
	return float32(space.Max.Y) - y
}

// roundbox accepts nil for either the fill or the outline.

func screenFill(rd *rasm.Renderer, space image.Rectangle, xmin, xmax, ymin, ymax float32, c [4]float32) {
	if xmax > xmin && ymax > ymin {
		rd.FillF(wx(space, xmin), wy(space, ymax), xmax-xmin, ymax-ymin, c)
	}
}

func cornerOffsets(rad float32) [4][2]float32 {
	vec := [4][2]float32{{0.195, 0.02}, {0.55, 0.169}, {0.831, 0.45}, {0.98, 0.805}}
	for a := range 4 {
		vec[a][0] *= rad
		vec[a][1] *= rad
	}

	return vec
}

// roundedCorners fills the space outside the rounded corners.
func roundedCorners(rd *rasm.Renderer, space image.Rectangle, rect *rasm.Rect, ink [4]float32, corners int) {
	rad := area.EditorRadius(rd)
	vec := cornerOffsets(rad)

	var pts [7][2]float32

	pt := func(i int, x, y float32) {
		pts[i][0] = wx(space, x)
		pts[i][1] = wy(space, y)
	}
	poly := func() {
		rd.R.Polygon(append([][2]float32(nil), pts[:]...), ink)
	}

	if corners&rasm.CnrTL != 0 {
		pt(0, rect.Xmin-1, rect.Ymax)
		pt(1, rect.Xmin, rect.Ymax-rad)

		for a := range 4 {
			pt(2+a, rect.Xmin+vec[a][1], rect.Ymax-rad+vec[a][0])
		}

		pt(6, rect.Xmin+rad, rect.Ymax)
		poly()
	}

	if corners&rasm.CnrTR != 0 {
		pt(0, rect.Xmax+1, rect.Ymax)
		pt(1, rect.Xmax-rad, rect.Ymax)

		for a := range 4 {
			pt(2+a, rect.Xmax-rad+vec[a][0], rect.Ymax-vec[a][1])
		}

		pt(6, rect.Xmax, rect.Ymax-rad)
		poly()
	}

	if corners&rasm.CnrBR != 0 {
		pt(0, rect.Xmax+1, rect.Ymin)
		pt(1, rect.Xmax, rect.Ymin+rad)

		for a := range 4 {
			pt(2+a, rect.Xmax-vec[a][1], rect.Ymin+rad-vec[a][0])
		}

		pt(6, rect.Xmax-rad, rect.Ymin)
		poly()
	}

	if corners&rasm.CnrBL != 0 {
		pt(0, rect.Xmin-1, rect.Ymin)
		pt(1, rect.Xmin+rad, rect.Ymin)

		for a := range 4 {
			pt(2+a, rect.Xmin+rad-vec[a][0], rect.Ymin+vec[a][1])
		}

		pt(6, rect.Xmin, rect.Ymin+rad)
		poly()
	}
}

func themeColor(c color.NRGBA, alphaFac float32) [4]float32 {
	out := colors.RGBA(c)

	out[3] *= alphaFac

	return out
}

func (screen *Screen) drawEdges(rd *rasm.Renderer) {
	space := rd.Bounds.Pixels()

	if screen.state != ScreenNormal || screen.ChildCount() < 2 {
		return // no edges on a screen with only one editor
	}

	border := colors.RGBA(rd.Theme.EditorBorder)
	outline1 := colors.RGBA(rd.Theme.EditorOutline)
	outline2 := colors.RGBA(rd.Theme.EditorOutlineActive)
	edgeThickness := float32(area.BorderWidth) * rd.Scale()

	// Fill the border between the area and its bounds expanded by the edge thickness.
	for _, region := range screen.areas {
		in := area.FloatRect(&region.Bounds)
		out := in
		rctfPad(&out, edgeThickness, edgeThickness)
		screenFill(rd, space, out.Xmin, out.Xmax, in.Ymax, out.Ymax, border)
		screenFill(rd, space, out.Xmin, out.Xmax, out.Ymin, in.Ymin, border)
		screenFill(rd, space, out.Xmin, in.Xmin, in.Ymin, in.Ymax, border)
		screenFill(rd, space, in.Xmax, out.Xmax, in.Ymin, in.Ymax, border)
		roundedCorners(rd, space, &in, border, rasm.CnrAll)
	}

	// Outset by 1/2 pixel, regardless of UI scale or pixel size.
	for _, region := range screen.areas {
		bounds := area.FloatRect(&region.Bounds)
		rctfPad(&bounds, 0.5, 0.5)

		line := outline1
		if region == screen.active {
			line = outline2
		}

		area.RoundBox(rd, space, &bounds, nil, &line, rd.Px(), area.EditorRadius(rd), rasm.CnrAll)
	}
}

func (screen *Screen) drawMoveHighlight(rd *rasm.Renderer, dirAxis int, animFactor float32) {
	rect := rasm.Rect{Xmin: 32767, Xmax: -32768, Ymin: 32767, Ymax: -32768}
	found := false

	for _, edge := range screen.edges {
		if edge.v1.editflag && edge.v2.editflag {
			found = true

			if dirAxis == AxisH {
				rect.Xmin = min(rect.Xmin, min(float32(edge.v1.x), float32(edge.v2.x)))
				rect.Xmax = max(rect.Xmax, max(float32(edge.v1.x), float32(edge.v2.x)))
				rect.Ymin = float32(edge.v1.y)
				rect.Ymax = rect.Ymin
			} else {
				rect.Ymin = min(rect.Ymin, min(float32(edge.v1.y), float32(edge.v2.y)))
				rect.Ymax = max(rect.Ymax, max(float32(edge.v1.y), float32(edge.v2.y)))
				rect.Xmin = float32(edge.v1.x)
				rect.Xmax = rect.Xmin
			}
		}
	}

	if !found {
		return
	}

	offset := float32(area.BorderWidth) * rd.Scale()
	width := min(2*offset, 5*rd.Scale())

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
	area.RoundBox(rd, rd.Bounds.Pixels(), &rect, &inner, &outline, width-rd.Px(), 2.5*rd.Scale(), rasm.CnrAll)
}

// -- split, join and dock previews -------------------------------------

func (screen *Screen) drawAreaDragTip(rd *rasm.Renderer, x, y int, hint string, source *area.Area) {
	areaName := source.Editor()
	margin := 4 * rd.Scale()
	lineGap := 5 * rd.Scale()
	lheight := rd.LineHeight()
	width := margin + max(text.PlainWidth(rd, hint), text.PlainWidth(rd, areaName)) + margin
	height := margin + lheight + lineGap + lheight + margin
	// Position of this hint relative to the mouse position (window pixels, y down).
	left := min(x+rd.Offset().X+int(5*rd.Scale()), rd.Bounds.X+rd.Bounds.W-int(width))
	top := max(y+rd.Offset().Y+int(7*rd.Scale()), rd.Bounds.Y)
	back := rasm.Pixels(left, top, int(width), int(height))
	tooltip.DrawBackground(rd, back)

	line1 := rasm.Pixels(left+int(margin), top+int(margin), int(width-2*margin), int(lheight))
	line2 := rasm.Pixels(left+int(margin), top+int(margin+lheight+lineGap), int(width-2*margin), int(lheight))

	for i, r := range [...]image.Rectangle{line1, line2} {
		caption := rasm.As[*text.Text](screen.dragTip.Child(i))
		caption.Paint(rd, r, [...]string{hint, areaName}[i], rd.Theme.Tooltip.Text, rasm.AlignLeft, 0)
	}
}

func screenDrawAreaClosed(rd *rasm.Renderer, space image.Rectangle, xmin, xmax, ymin, ymax float32) {
	// Darken the area.
	rect := rasm.Rect{Xmin: xmin, Xmax: xmax, Ymin: ymin, Ymax: ymax}
	darken := [4]float32{0, 0, 0, 0.7}
	area.RoundBox(rd, space, &rect, &darken, nil, rd.Px(), area.EditorRadius(rd), rasm.CnrAll)
}

func (screen *Screen) drawJoinHighlight(rd *rasm.Renderer, sa1, sa2 *area.Area, dir int) {
	space := rd.Bounds.Pixels()
	r1 := area.FloatRect(&sa1.Bounds)

	if dir == dirNone || sa2 == nil {
		// Darken source if docking.
		screenDrawAreaClosed(rd, space, r1.Xmin, r1.Xmax, r1.Ymin, r1.Ymax)

		return
	}

	r2 := area.FloatRect(&sa2.Bounds)
	animFactor := float32(1)
	// Rect of the combined areas.
	vertical := dirIsVertical(dir)

	var combined rasm.Rect

	if vertical {
		combined.Xmin = max(r1.Xmin, r2.Xmin)
		combined.Xmax = min(r1.Xmax, r2.Xmax)
		combined.Ymin = min(r1.Ymin, r2.Ymin)
		combined.Ymax = max(r1.Ymax, r2.Ymax)
	} else {
		combined.Xmin = min(r1.Xmin, r2.Xmin)
		combined.Xmax = max(r1.Xmax, r2.Xmax)
		combined.Ymin = max(r1.Ymin, r2.Ymin)
		combined.Ymax = min(r1.Ymax, r2.Ymax)
	}

	offset1, offset2 := screen.offsetsTo(sa1, sa2, dir)
	if offset1 < 0 || offset2 > 0 {
		// Show partial areas that will be closed.
		rs := [2]*rasm.Rect{&r1, &r2}
		for i := range 2 {
			r := rs[i]
			screen.drawJoinTrim(rd, r, &combined, vertical)
		}
	}

	// Outline the combined area.
	outline := [4]float32{1, 1, 1, 0.4 * animFactor}
	inner := [4]float32{1, 1, 1, 0.10 * animFactor}
	area.RoundBox(rd, space, &combined, &inner, &outline, rd.Px(), area.EditorRadius(rd), rasm.CnrAll)
	screen.drawAreaDragTip(rd, screen.jd.currentX, screen.jd.currentY, "Join Areas", sa1)
}

func (screen *Screen) drawDockPreview(rd *rasm.Renderer, source, target *area.Area,
	dockTarget int,
	factor float32,
) {
	space := rd.Bounds.Pixels()

	if dockTarget == dockNone {
		return
	}

	animFactor := float32(1)
	outline := [4]float32{1, 1, 1, 0.4 * animFactor}
	inner := [4]float32{1, 1, 1, 0.1 * animFactor}
	border := themeColor(rd.Theme.EditorBorder, animFactor)
	halfLineWidth := float32(area.BorderWidth) * rd.Scale()

	dest, split, corners := dockPreviewRect(rd, target, dockTarget, factor, halfLineWidth)
	roundedCorners(rd, space, &dest, border, corners)
	area.RoundBox(rd, space, &dest, &inner, nil, rd.Px(), area.EditorRadius(rd), rasm.CnrAll)
	area.RoundBox(rd, space, &dest, nil, &outline, rd.Px(), area.EditorRadius(rd), rasm.CnrAll)

	if dockTarget != DockCenter {
		// Darken the split position itself.
		if dockTarget == DockRight || dockTarget == DockLeft {
			dest.Xmin = split - halfLineWidth
			dest.Xmax = split + halfLineWidth
		} else {
			dest.Ymin = split - halfLineWidth
			dest.Ymax = split + halfLineWidth
		}

		screenFill(rd, space, dest.Xmin, dest.Xmax, dest.Ymin, dest.Ymax, border)
	}

	hint := "Move area here"
	if dockTarget == DockCenter {
		hint = "Replace this area"
	}

	screen.drawAreaDragTip(rd, screen.jd.currentX, screen.jd.currentY, hint, source)
}

func dockPreviewRect(
	rd *rasm.Renderer, target *area.Area, dockTarget int, factor, halfLineWidth float32,
) (rasm.Rect, float32, int) {
	dest := area.FloatRect(&target.Bounds)
	split := float32(0)
	corners := 0

	switch dockTarget {
	case DockRight:
		split = min(dest.Xmin+float32((target.Bounds.Dx()+1))*(1-factor),
			dest.Xmax-area.MinWidth*rd.Scale())
		dest.Xmin = split + halfLineWidth
		corners = rasm.CnrTL | rasm.CnrBL
	case DockLeft:
		split = max(dest.Xmax-float32((target.Bounds.Dx()+1))*(1-factor),
			dest.Xmin+area.MinWidth*rd.Scale())
		dest.Xmax = split - halfLineWidth
		corners = rasm.CnrTR | rasm.CnrBR
	case DockTop:
		split = min(dest.Ymin+float32((target.Bounds.Dy()+1))*(1-factor),
			dest.Ymax-area.HeaderHeight*rd.Scale())
		dest.Ymin = split + halfLineWidth
		corners = rasm.CnrBR | rasm.CnrBL
	case DockBottom:
		split = max(dest.Ymax-float32((target.Bounds.Dy()+1))*(1-factor),
			dest.Ymin+area.HeaderHeight*rd.Scale())
		dest.Ymax = split - halfLineWidth
		corners = rasm.CnrTR | rasm.CnrTL
	}

	return dest, split, corners
}

func (screen *Screen) drawSplitPreview(rd *rasm.Renderer, region *area.Area, dirAxis int, factor float32) {
	space := rd.Bounds.Pixels()
	outline := [4]float32{1, 1, 1, 0.4}
	inner := [4]float32{1, 1, 1, 0.10}
	border := colors.RGBA(rd.Theme.EditorBorder)
	rect := area.FloatRect(&region.Bounds)

	if factor < 0.0001 || factor > 0.9999 {
		area.RoundBox(rd, space, &rect, &inner, &outline, rd.Px(), area.EditorRadius(rd), rasm.CnrAll)

		return
	}

	whole := rect
	x := (1-factor)*rect.Xmin + factor*rect.Xmax
	y := (1-factor)*rect.Ymin + factor*rect.Ymax

	x = scalar.Clamp(x, rect.Xmin, rect.Xmax)
	y = scalar.Clamp(y, rect.Ymin, rect.Ymax)

	halfLineWidth := float32(area.BorderWidth) * rd.Scale()

	// Outlined rectangle to left/below the split position.
	if dirAxis == AxisV {
		rect.Xmax = x - halfLineWidth
		roundedCorners(rd, space, &rect, border, rasm.CnrBR|rasm.CnrTR)
	} else {
		rect.Ymax = y - halfLineWidth
		roundedCorners(rd, space, &rect, border, rasm.CnrTR|rasm.CnrTL)
	}

	area.RoundBox(rd, space, &rect, &inner, &outline, rd.Px(), area.EditorRadius(rd), rasm.CnrAll)

	// Outlined rectangle to right/above the split position.
	rect = whole
	if dirAxis == AxisH {
		rect.Ymin = y + halfLineWidth
		roundedCorners(rd, space, &rect, border, rasm.CnrBR|rasm.CnrBL)
	} else {
		rect.Xmin = x + halfLineWidth
		roundedCorners(rd, space, &rect, border, rasm.CnrBL|rasm.CnrTL)
	}

	area.RoundBox(rd, space, &rect, &inner, &outline, rd.Px(), area.EditorRadius(rd), rasm.CnrAll)

	// Darken the split position itself.
	rect = whole
	if dirAxis == AxisH {
		rect.Ymin = y - halfLineWidth
		rect.Ymax = y + halfLineWidth
	} else {
		rect.Xmin = x - halfLineWidth
		rect.Xmax = x + halfLineWidth
	}

	screenFill(rd, space, rect.Xmin, rect.Xmax, rect.Ymin, rect.Ymax, border)
}

// -- action zones and region backgrounds -------------------------------

// drawAzoneArrow draws the arrow on a hidden region's tab.

func (screen *Screen) drawJoinTrim(rd *rasm.Renderer, r, combined *rasm.Rect, vertical bool) {
	space := rd.Bounds.Pixels()

	if vertical {
		if r.Xmin < combined.Xmin {
			screenDrawAreaClosed(rd, space, r.Xmin, combined.Xmin, r.Ymin, r.Ymax)
		}

		if r.Xmax > combined.Xmax {
			screenDrawAreaClosed(rd, space, combined.Xmax, r.Xmax, r.Ymin, r.Ymax)
		}

		return
	}

	if r.Ymin < combined.Ymin {
		screenDrawAreaClosed(rd, space, r.Xmin, r.Xmax, r.Ymin, combined.Ymin)
	}

	if r.Ymax > combined.Ymax {
		screenDrawAreaClosed(rd, space, r.Xmin, r.Xmax, combined.Ymax, r.Ymax)
	}
}

func (screen *Screen) windowRect() image.Rectangle {
	w, h := screen.Box().W, screen.Box().H
	if w < 2 || h < 2 { // not laid out yet: the size the vertices were made at
		w, h = 0, 0
		for _, v := range screen.verts {
			w = max(w, v.x+1)
			h = max(h, v.y+1)
		}
	}

	return image.Rectangle{Max: image.Pt(w, h)}
}

// changed lays out the screen, notifies the host of new areas and then sends the change event.
func (screen *Screen) changed() {
	screen.Relayout()
	screen.Invalidate()

	// Consume each notice before dispatch and rescan afterward because handlers can edit the screen.
	for i := 0; i < screen.ChildCount(); i++ {
		region := screen.area(i)
		if t := screen.tiles[region]; t != nil && t.newPending {
			t.newPending = false

			rasm.Emit(screen, rasm.EvArea, nil, float64(i), AreaNew)

			i = -1
		}
	}

	rasm.Emit(screen, rasm.EvChange, nil, 0, 0)
}

func (screen *Screen) areaIndex(region *area.Area) int {
	for i, c := range screen.areas {
		if c == region {
			return i
		}
	}

	return -1
}

func (screen *Screen) attachArea(region *area.Area, v1, v2, v3, v4 *scrVert) {
	screen.nextArea++
	if screen.tiles == nil {
		screen.tiles = make(map[*area.Area]*tile)
	}

	screen.tiles[region] = &tile{id: screen.nextArea, areaGeometry: areaGeometry{v1, v2, v3, v4}}

	if region.Parent() != &screen.Base {
		screen.Add(region)
	}
}

// addArea creates an area with the same editor for the host to populate.
func (screen *Screen) addArea(src *area.Area, v1, v2, v3, v4 *scrVert) *area.Area {
	newa := newArea(src.Editor())
	screen.attachArea(newa, v1, v2, v3, v4)

	return newa
}

// freeArea releases an area after it leaves the screen.
func (screen *Screen) freeArea(region *area.Area) {
	if screen.active == region {
		screen.active = nil
	}

	if screen.jd.sa1 == region {
		screen.jd.sa1 = nil
	}

	if screen.jd.sa2 == region {
		screen.jd.sa2 = nil
	}

	t := screen.tiles[region]
	if t == nil || t.closing {
		return // the host is removing it, or a close handler is closing it already
	}

	index := screen.areaIndex(region)
	retained := region.Retained
	// the close handler may drop the host's last hold
	attached := region.Parent() == &screen.Base

	t.closing = true

	if index >= 0 && !t.newPending { // the host never heard of one made now
		rasm.Emit(region, rasm.EvArea, nil, float64(index), AreaClosed)
	}

	t.newPending = false

	if attached && region.Parent() == &screen.Base {
		screen.Remove(region)
	}

	t.closing = false

	if attached && !retained {
		region.Free() // made here (a split): nobody else holds it
	}
}

func (screen *Screen) splitArea(region *area.Area, dirAxis int, fac float32) *area.Area {
	t := screen.tiles[region]
	if t == nil {
		return nil
	}

	windowRect := screen.windowRect()

	split := screen.splitPoint(&t.areaGeometry, &windowRect, dirAxis, fac)
	if split == 0 {
		return nil
	}

	var newa *area.Area

	if dirAxis == AxisH {
		newa = screen.splitHorizontal(region, split, fac)
	} else {
		sv1 := screen.addVertex(split, t.v1.y)
		sv2 := screen.addVertex(split, t.v2.y)
		screen.addEdge(t.v1, sv1)
		screen.addEdge(sv1, t.v4)
		screen.addEdge(t.v2, sv2)
		screen.addEdge(sv2, t.v3)
		screen.addEdge(sv1, sv2)

		if fac > 0.5 {
			// new areas: right
			newa = screen.addArea(region, sv1, sv2, t.v3, t.v4)
			// area left
			t.v3 = sv2
			t.v4 = sv1
		} else {
			// new areas: left
			newa = screen.addArea(region, t.v1, t.v2, sv2, sv1)
			// area right
			t.v1 = sv1
			t.v2 = sv2
		}
	}

	screen.removeDuplicateEdges()
	screen.removeUnusedEdges()

	screen.tiles[newa].newPending = true // the host hears of it once the edit is done

	return newa
}

// orientationTo reports where b lies relative to a.
func (screen *Screen) orientationTo(saA, saB *area.Area) int {
	if saA == nil || saB == nil || saA == saB {
		return dirNone
	}

	return screen.tiles[saA].orientation(&screen.tiles[saB].areaGeometry, rasm.RendererOf(saA))
}

func (g *areaGeometry) orientation(saB *areaGeometry, rd *rasm.Renderer) int {
	leftA, rightA := g.v1.x, g.v3.x
	topA, bottomA := g.v3.y, g.v1.y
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

func areaJointolenceX(rd *rasm.Renderer) float32 {
	return area.MinWidth * rd.Scale()
}

func areaJointolenceY(rd *rasm.Renderer) float32 {
	return area.HeaderHeight * rd.Scale()
}

func dirIsVertical(dir int) bool {
	return dir == dirN || dir == dirS
}

func dirIsHorizontal(dir int) bool {
	return dir == dirW || dir == dirE
}

func (screen *Screen) offsetsTo(saA, saB *area.Area, dir int) (offset1, offset2 int) {
	if saA == nil || saB == nil {
		return math.MaxInt32, math.MaxInt32
	}

	return screen.tiles[saA].offsets(&screen.tiles[saB].areaGeometry, dir)
}

func (g *areaGeometry) offsets(saB *areaGeometry, dir int) (offset1, offset2 int) {
	switch dir {
	case dirW: // The second area lies to the left.
		offset1 = saB.v3.y - g.v2.y
		offset2 = saB.v4.y - g.v1.y
	case dirN: // The second area lies above.
		offset1 = g.v2.x - saB.v1.x
		offset2 = g.v3.x - saB.v4.x
	case dirE: // The second area lies to the right.
		offset1 = saB.v2.y - g.v3.y
		offset2 = saB.v1.y - g.v4.y
	case dirS: // The second area lies below.
		offset1 = g.v1.x - saB.v2.x
		offset2 = g.v4.x - saB.v3.x
	default:
		offset1, offset2 = math.MaxInt32, math.MaxInt32
	}

	return offset1, offset2
}

// vertsAlign moves vertices sharing one coordinate to another.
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

func (screen *Screen) areasCanAlign(sa1, sa2 *area.Area, dir int) bool {
	return screen.areasCanAlignGeom(&screen.tiles[sa1].areaGeometry, &screen.tiles[sa2].areaGeometry, sa1, sa2, dir)
}

// areasCanAlignGeom compares the proposed geometry with the unaffected neighbors.
func (screen *Screen) areasCanAlignGeom(sa1, sa2 *areaGeometry, skip1, skip2 *area.Area, dir int) bool {
	if dir == dirNone {
		return false
	}

	offset1, offset2 := sa1.offsets(sa2, dir)
	tolerance := int(areaJointolenceX(rasm.RendererOf(screen)))

	if dirIsHorizontal(dir) {
		tolerance = int(areaJointolenceY(rasm.RendererOf(screen)))
	}

	if scalar.AbsInt(offset1) >= tolerance || scalar.AbsInt(offset2) >= tolerance {
		return false // misalignment is too great
	}

	// Areas that are smaller than minimum sizes, sharing an edge to be moved.
	vertical := dirIsVertical(dir)
	lo, hi := min(sa1.v1.y, sa2.v1.y), max(sa1.v3.y, sa2.v3.y)

	if vertical {
		lo, hi = min(sa1.v1.x, sa2.v1.x), max(sa1.v3.x, sa2.v3.x)
	}

	for _, region := range screen.areas {
		t := screen.tiles[region]

		if region == skip1 || region == skip2 {
			continue
		}

		a1, a3 := t.v1.y, t.v3.y
		if vertical {
			a1, a3 = t.v1.x, t.v3.x
		}

		if a3-a1 < tolerance && (a1 == lo || a3 == hi) {
			return false // a narrow area interferes
		}
	}

	return true
}

// areasAlign adjusts screen edges so two areas can join.
func (screen *Screen) areasAlign(sa1, sa2 *area.Area, dir int) bool {
	if !screen.areasCanAlign(sa1, sa2, dir) {
		return false
	}

	first, second := screen.tiles[sa1], screen.tiles[sa2]
	if dirIsHorizontal(dir) {
		// horizontal join, use average for new top and bottom.
		top := (first.v2.y + second.v2.y) / 2
		bottom := (first.v4.y + second.v4.y) / 2
		screen.vertsAlign(false, first.v2.y, top)
		screen.vertsAlign(false, first.v4.y, bottom)
		screen.vertsAlign(false, second.v2.y, top)
		screen.vertsAlign(false, second.v4.y, bottom)
	} else {
		// Vertical join, use averages for new left and right.
		left := (first.v1.x + second.v1.x) / 2
		right := (first.v3.x + second.v3.x) / 2
		screen.vertsAlign(true, first.v1.x, left)
		screen.vertsAlign(true, first.v3.x, right)
		screen.vertsAlign(true, second.v1.x, left)
		screen.vertsAlign(true, second.v3.x, right)
	}

	return true
}

// areaJoinAligned merges two areas whose edges already align.
func (screen *Screen) areaJoinAligned(sa1, sa2 *area.Area) bool {
	dir := screen.orientationTo(sa1, sa2)
	if !screen.areasAlign(sa1, sa2, dir) {
		return false
	}

	first, second := screen.tiles[sa1], screen.tiles[sa2]

	switch dir {
	case dirW: // sa1 to right of sa2 = West.
		first.v1 = second.v1
		first.v2 = second.v2
		screen.addEdge(first.v2, first.v3)
		screen.addEdge(first.v1, first.v4)

	case dirN: // sa1 to bottom of sa2 = North.
		first.v2 = second.v2
		first.v3 = second.v3
		screen.addEdge(first.v1, first.v2)
		screen.addEdge(first.v3, first.v4)

	case dirE: // sa1 to left of sa2 = East.
		first.v3 = second.v3
		first.v4 = second.v4
		screen.addEdge(first.v2, first.v3)
		screen.addEdge(first.v1, first.v4)

	case dirS: // sa1 on top of sa2 = South.
		first.v1 = second.v1
		first.v4 = second.v4
		screen.addEdge(first.v1, first.v2)
		screen.addEdge(first.v3, first.v4)
	}

	screen.freeArea(sa2)

	return true
}

// trimArea returns the left or top slice, or the right or bottom slice when reversed.
func (screen *Screen) trimArea(region **area.Area, size int, dir int, reverse bool) *area.Area {
	vertical := dirIsVertical(dir)
	tolerance := areaJointolenceX(rasm.RendererOf(screen))

	if !vertical {
		tolerance = areaJointolenceY(rasm.RendererOf(screen))
	}

	if float32(scalar.AbsInt(size)) < tolerance {
		return nil
	}

	a := *region
	span := screen.tiles[a].v3.y - screen.tiles[a].v1.y

	if vertical {
		span = screen.tiles[a].v3.x - screen.tiles[a].v1.x
	}

	fac := float32(scalar.AbsInt(size)) / float32(span)
	if reverse == vertical {
		fac = 1 - fac
	}

	axis := AxisH
	if vertical {
		axis = AxisV
	}

	newsa := screen.splitArea(*region, axis, fac)
	if newsa == nil {
		return nil // too narrow to slice: nothing to swap
	}

	// The split returns the smaller area, so the halves may need swapping.
	if ((fac > 0.5) == vertical) != reverse {
		*region, newsa = newsa, *region
	}

	return newsa
}

// trimmedCopy previews a trim without modifying shared vertices.
func (screen *Screen) trimmedCopy(a *areaGeometry, size, dir int, reverse bool) *areaGeometry {
	v := [4]scrVert{*a.v1, *a.v2, *a.v3, *a.v4}
	c := areaGeometry{&v[0], &v[1], &v[2], &v[3]}
	vertical := dirIsVertical(dir)
	tolerance := areaJointolenceX(rasm.RendererOf(screen))

	if !vertical {
		tolerance = areaJointolenceY(rasm.RendererOf(screen))
	}

	if float32(scalar.AbsInt(size)) < tolerance {
		return &c
	}

	span := a.v3.y - a.v1.y
	if vertical {
		span = a.v3.x - a.v1.x
	}

	fac := float32(scalar.AbsInt(size)) / float32(span)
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
func (screen *Screen) areaJoinCanAlign(sa1, sa2 *area.Area, dir, offset1, offset2 int) bool {
	g1, g2 := &screen.tiles[sa1].areaGeometry, &screen.tiles[sa2].areaGeometry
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

	return screen.areasCanAlignGeom(g1, g2, sa1, sa2, g1.orientation(g2, rasm.RendererOf(sa1)))
}

// joinAreasEx preserves large enough remainders and avoids splitting if the trimmed areas cannot align.
func (screen *Screen) joinAreasEx(sa1, sa2 *area.Area, closeAllRemainders bool) bool {
	dir := screen.orientationTo(sa1, sa2)
	if dir == dirNone {
		return false
	}

	offset1, offset2 := screen.offsetsTo(sa1, sa2, dir)
	if !screen.areaJoinCanAlign(sa1, sa2, dir, offset1, offset2) {
		return false
	}

	// Split Left/Top into a new area if overhanging.
	var side1, side2 *area.Area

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

func (screen *Screen) joinAreas(sa1, sa2 *area.Area) bool {
	return screen.joinAreasEx(sa1, sa2, false)
}

func (screen *Screen) closeArea(region *area.Area, notArea *area.Area) bool {
	if region == nil {
		return false
	}

	var sa2 *area.Area

	bestAlignment := float32(0)

	for _, neighbor := range screen.areas {
		if neighbor == region || neighbor == notArea || screen.tiles[neighbor].closing {
			continue
		}

		dir := screen.orientationTo(region, neighbor)
		if dir != dirNone {
			vertical := dirIsVertical(dir)
			areaLength := screen.tiles[region].v3.y - screen.tiles[region].v1.y
			arLength := screen.tiles[neighbor].v3.y - screen.tiles[neighbor].v1.y

			if vertical {
				areaLength = screen.tiles[region].v3.x - screen.tiles[region].v1.x
				arLength = screen.tiles[neighbor].v3.x - screen.tiles[neighbor].v1.x
			}

			alignment := float32(min(areaLength, arLength)) / float32(max(areaLength, arLength))
			if alignment > bestAlignment {
				bestAlignment = alignment
				sa2 = neighbor
			}
		}
	}

	// Join from neighbor into this area to close it.
	return sa2 != nil && screen.joinAreasEx(sa2, region, true)
}

// swapAreas exchanges the positions of the two areas.
func (screen *Screen) swapAreas(a, b *area.Area) {
	first, second := screen.tiles[a], screen.tiles[b]

	first.areaGeometry, second.areaGeometry = second.areaGeometry, first.areaGeometry
	a.Bounds, b.Bounds = b.Bounds, a.Bounds

	screen.Relayout()
}

func (screen *Screen) areaDockingApply(sa1, sa2 *area.Area, dockTarget int, factor float32) bool {
	offset1, offset2 := screen.offsetsTo(sa1, sa2,
		screen.orientationTo(sa1, sa2))
	// Check before making changes.
	alignedNeighbors := offset1 == 0 && offset2 == 0
	sameArea := sa1 == sa2

	if dockTarget != DockCenter {
		dir, fac, farSide := dockSplit(dockTarget, factor)

		newa := screen.splitArea(sa2, dir, fac)
		if newa == nil {
			return false
		}

		// Select the docked half: the split returns right or top above 0.5 and left or bottom otherwise.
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

// stateApply applies maximized or focused mode.
func (screen *Screen) stateApply(region *area.Area, state int) {
	if region.FullMode() != 0 {
		region.ApplyMode(0)

		screen.state = ScreenNormal
	} else {
		screen.setAreaFullState(region, state)
	}

	for _, n := range screen.areas {
		shown := screen.state == ScreenNormal || n.FullMode() != 0
		n.SetLayoutVisible(shown)
	}
}

func (screen *Screen) splitHorizontal(region *area.Area, split int, fac float32) *area.Area {
	t := screen.tiles[region]

	var newa *area.Area

	sv1 := screen.addVertex(t.v1.x, split)
	sv2 := screen.addVertex(t.v4.x, split)

	screen.addEdge(t.v1, sv1)
	screen.addEdge(sv1, t.v2)
	screen.addEdge(t.v3, sv2)
	screen.addEdge(sv2, t.v4)
	screen.addEdge(sv1, sv2)

	if fac > 0.5 {
		// new areas: top
		newa = screen.addArea(region, sv1, t.v2, t.v3, sv2)
		// area below
		t.v2 = sv1
		t.v3 = sv2
	} else {
		// new areas: bottom
		newa = screen.addArea(region, t.v1, sv1, sv2, t.v4)
		// area above
		t.v1 = sv1
		t.v4 = sv2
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

func (screen *Screen) restoreAreas() {
	for _, other := range screen.areas {
		if other.FullMode() != 0 {
			screen.stateApply(other, other.FullMode())

			return
		}
	}
}

func (screen *Screen) setAreaFullState(region *area.Area, state int) {
	screen.restoreAreas()
	region.ApplyMode(state)

	screen.state = state
}

func (g *areaGeometry) geometryHeight() int {
	return g.v2.y - g.v1.y + 1
}

func (g *areaGeometry) geometryWidth() int {
	return g.v4.x - g.v1.x + 1
}

func (screen *Screen) addVertex(x, y int) *scrVert {
	screen.nextVertex++

	sv := &scrVert{id: screen.nextVertex, x: x, y: y}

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

func (screen *Screen) activeEdge(bounds *image.Rectangle, mx, my, safety int) *scrEdge {
	if safety < 2 {
		safety = 2
	}

	for _, se := range screen.edges {
		if screenGeomEdgeIsHorizontal(se) {
			if edgeHit(se.v1.y, bounds.Min.Y, bounds.Max.Y, se.v1.x, se.v2.x, my, mx, safety) {
				return se
			}
		} else if edgeHit(se.v1.x, bounds.Min.X, bounds.Max.X, se.v1.y, se.v2.y, mx, my, safety) {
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
func (screen *Screen) verticesScalePass(screenRect *image.Rectangle) bool {
	screenSizeX := screenRect.Dx()
	screenSizeY := screenRect.Dy()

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
		sv.x = screenRect.Min.X + scalar.IRound((float32(sv.x)-lo[0])*facx)
		sv.x = scalar.Clamp(sv.x, screenRect.Min.X, screenRect.Max.X-1)
		sv.y = screenRect.Min.Y + scalar.IRound((float32(sv.y)-lo[1])*facy)
		sv.y = scalar.Clamp(sv.y, screenRect.Min.Y, screenRect.Max.Y-1)
	}

	return screen.enforceAreaHeights(screenRect)
}

func (screen *Screen) enforceAreaHeights(screenRect *image.Rectangle) bool {
	needsAnotherPass := false

	borderWidth := int(math.Ceil(float64(area.BorderWidth * rasm.RendererOf(screen).Scale())))
	for _, region := range screen.areas {
		t := screen.tiles[region]

		amin := area.HeaderSize(
			rasm.RendererOf(screen),
		) + borderWidth + borderWidth - int(
			rasm.RendererOf(screen).Px(),
		)
		if t.v3.y >= screenRect.Max.Y-1 {
			amin = area.HeaderSize(rasm.RendererOf(screen)) + borderWidth
		} else if t.v4.y <= screenRect.Min.Y+1 {
			amin = area.HeaderSize(rasm.RendererOf(screen)) + borderWidth + 1
		}

		if t.geometryHeight() >= amin {
			continue
		}

		se := screen.findEdge(t.v4, t.v1)
		if se == nil || t.v1 == t.v2 {
			continue
		}

		yval := t.v2.y - amin

		screen.selectConnectedEdge(se)

		for _, sv := range screen.verts {
			if sv != t.v2 && sv != t.v3 && sv.flag {
				sv.y = yval
				needsAnotherPass = true
			}
		}
	}

	return needsAnotherPass
}

func (screen *Screen) scaleVertices(screenRect *image.Rectangle) {
	maxPassesLeft := 10

	for {
		needsAnotherPass := screen.verticesScalePass(screenRect)
		maxPassesLeft--

		if !needsAnotherPass || maxPassesLeft <= 0 {
			break
		}
	}
}

func (screen *Screen) splitPoint(region *areaGeometry, windowRect *image.Rectangle, dirAxis int, fac float32) int {
	curAreaWidth := region.geometryWidth()
	curAreaHeight := region.geometryHeight()
	minWidth := int(area.MinWidth * rasm.RendererOf(screen).Scale())
	areaMinYs := area.HeaderSize(rasm.RendererOf(screen))

	if dirAxis == AxisV {
		if curAreaWidth <= 2*minWidth {
			return 0
		}
	} else if curAreaHeight <= 2*areaMinYs {
		return 0
	}

	fac = scalar.Clamp(fac, 0, 1)

	if dirAxis == AxisH {
		y := region.v1.y + scalar.IRound(fac*float32(curAreaHeight))
		areaMin := areaMinYs

		if region.v1.y > windowRect.Min.Y {
			areaMin += int(rasm.RendererOf(screen).Px())
		}

		if region.v2.y < windowRect.Max.Y-1 {
			areaMin += int(rasm.RendererOf(screen).Px())
		}

		return clampSplitPoint(y, region.v1.y, region.v2.y, areaMin)
	}

	x := region.v1.x + scalar.IRound(fac*float32(curAreaWidth))
	areaMin := minWidth

	if region.v1.x > windowRect.Min.X {
		areaMin += int(rasm.RendererOf(screen).Px())
	}

	if region.v4.x < windowRect.Max.X-1 {
		areaMin += int(rasm.RendererOf(screen).Px())
	}

	return clampSplitPoint(x, region.v1.x, region.v4.x, areaMin)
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
					(float32(scalar.AbsInt(v.y-se.v1.y)) < edgeAlignTolerance(rd) || float32(scalar.AbsInt(v.y-se.v2.y)) < edgeAlignTolerance(rd))
			} else {
				aligned = v.y == se.v1.y &&
					(float32(scalar.AbsInt(v.x-se.v1.x)) < edgeAlignTolerance(rd) || float32(scalar.AbsInt(v.x-se.v2.x)) < edgeAlignTolerance(rd))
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
		if (dirAxis == AxisH && float32(scalar.AbsInt(v.y-edge.v1.y)) < edgeAlignTolerance(rd)) ||
			(dirAxis == AxisV && float32(scalar.AbsInt(v.x-edge.v1.x)) < edgeAlignTolerance(rd)) {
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

	for _, region := range screen.areas {
		t := screen.tiles[region]

		vs := [4]**scrVert{
			&t.v1,
			&t.v2,
			&t.v3,
			&t.v4,
		}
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
		if dirAxis == AxisV && float32(scalar.AbsInt(v.x-edge.v2.x)) < edgeAlignTolerance(rd) {
			v.x = edge.v2.x
		} else if dirAxis == AxisH && float32(scalar.AbsInt(v.y-edge.v2.y)) < edgeAlignTolerance(rd) {
			v.y = edge.v2.y
		}
	}

	for _, v := range screen.verts {
		if v.flag && v.newv == nil {
			for _, v1 := range screen.verts {
				if v1.id <= v.id {
					continue
				}

				if v1.newv == nil && float32(scalar.AbsInt(v1.x-v.x)) < edgeAlignTolerance(rd) &&
					float32(scalar.AbsInt(v1.y-v.y)) < edgeAlignTolerance(rd) {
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
	for _, region := range screen.areas {
		t := screen.tiles[region]

		if t.closing {
			continue
		}

		loop := [5]*scrVert{
			t.v1,
			t.v2,
			t.v3,
			t.v4,
			t.v1,
		}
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
func (screen *Screen) areaAt(x, y int) *area.Area {
	for _, region := range screen.areas {
		t := screen.tiles[region]
		if t == nil || !region.Visible() {
			continue
		}

		if x >= t.v1.x && x <= t.v4.x && y >= t.v1.y && y <= t.v2.y {
			return region
		}
	}

	return nil
}

func edgeHit(pos, low, high, a, b, across, along, safety int) bool {
	if pos <= low || pos >= high-1 {
		return false
	}

	return scalar.AbsInt(across-pos) <= safety && along >= min(a, b) && along <= max(a, b)
}

func (screen *Screen) setAreaRect(region *area.Area, windowRect *image.Rectangle) {
	t := screen.tiles[region]
	// Padding around each area, except at window edges.
	px := int(max(float32(area.BorderWidth)*rasm.RendererOf(region).Scale(), rasm.RendererOf(region).Scale()))
	// Padding at window edges. Cannot be less than border width.
	pxEdge := int(min(rasm.RendererOf(region).Scale()*2, float32(area.BorderWidth)*rasm.RendererOf(region).Scale()))

	region.Bounds.Min.X = t.v1.x
	region.Bounds.Max.X = t.v4.x
	region.Bounds.Min.Y = t.v1.y
	region.Bounds.Max.Y = t.v2.y

	if screen.state != ScreenFull && screen.ChildCount() > 1 && screen.state == ScreenNormal {
		padAreaRect(region, windowRect, px, pxEdge)
	} else if region.FullMode() != 0 { // the temporary screen of one area
		region.Bounds = image.Rectangle{Min: windowRect.Min, Max: image.Pt(windowRect.Max.X-1, windowRect.Max.Y-1)}
	}
}

func padAreaRect(region *area.Area, windowRect *image.Rectangle, px, pxEdge int) {
	if region.Bounds.Min.X > windowRect.Min.X {
		region.Bounds.Min.X += px
	} else {
		region.Bounds.Min.X += pxEdge
	}

	if region.Bounds.Max.X < windowRect.Max.X-1 {
		region.Bounds.Max.X -= px
	} else {
		region.Bounds.Max.X -= pxEdge
	}

	if region.Bounds.Min.Y > windowRect.Min.Y {
		region.Bounds.Min.Y += px
	} else {
		region.Bounds.Min.Y += pxEdge
	}

	if region.Bounds.Max.Y < windowRect.Max.Y-1 {
		region.Bounds.Max.Y -= px
	} else {
		region.Bounds.Max.Y -= pxEdge
	}
}

func areaScreen(a *area.Area) *Screen {
	if a == nil {
		return nil
	}

	return rasm.As[*Screen](a.ParentWidget())
}

func eventSpace(space image.Rectangle, e *input.Event) (x, y int) {
	return area.FromWindow(space, e.X, e.Y)
}

func (screen *Screen) bounds() image.Rectangle {
	return screen.windowRect()
}

func (screen *Screen) edgeAt(x, y int) *scrEdge {
	rect := screen.bounds()

	return screen.activeEdge(&rect,
		x,
		y,
		int(borderPadding(rasm.RendererOf(screen))),
	)
}

// areasAtEdge finds the areas on both sides of the edge under the pointer.
func (screen *Screen) areasAtEdge(x, y int) (actedge *scrEdge, sa1, sa2 *area.Area) {
	rect := screen.bounds()

	actedge = screen.activeEdge(&rect, x, y, 2)

	if actedge == nil {
		return nil, nil, nil
	}

	borderWidth := int(4 * rasm.RendererOf(screen).Scale())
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
	screen.Relayout()
	screen.Invalidate()
}

func (screen *Screen) areaMoveLimits(dirAxis int) (bigger, smaller int) {
	// Keep every affected area above its minimum size.
	bigger, smaller = 100000, 100000

	for _, region := range screen.areas {
		t := screen.tiles[region]

		if dirAxis == AxisH {
			y1 := (region.Bounds.Dy() + 1) - area.HeaderSize(rasm.RendererOf(screen))
			// if top or down edge selected, test height
			if t.v1.editflag && t.v4.editflag {
				bigger = min(bigger, y1)
			} else if t.v2.editflag && t.v3.editflag {
				smaller = min(smaller, y1)
			}

			continue
		}

		x1 := (region.Bounds.Dx() + 1) - int(area.MinWidth*rasm.RendererOf(screen).Scale()) - 1
		// if left or right edge selected, test width
		if t.v1.editflag && t.v2.editflag {
			bigger = min(bigger, x1)
		} else if t.v3.editflag && t.v4.editflag {
			smaller = min(smaller, x1)
		}
	}

	return bigger, smaller
}

func (screen *Screen) areaMoveSelect(actedge *scrEdge, extend bool) {
	rd := rasm.RendererOf(screen)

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
		ctx.AnimBegin(screen)
	}

	return true
}

// Changing edge extension restarts the move.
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
			mCursorFinal -= mCursor % area.GridSize

			mCursorFinal = scalar.Clamp(mCursorFinal, origval-smaller, origval+bigger)
		}

		// Slight snap to vertical minimum and maximum.
		snapThreshold := int(float32(area.HeaderSize(rasm.RendererOf(screen))) * 0.6)

		snaps := [2]int{mMin, origval + bigger}
		for i := range 2 {
			if scalar.AbsInt(mCursorFinal-snaps[i]) < snapThreshold {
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

		snapped, snapDistBest := screen.snapFractions(axis, mCursor, mMin, mSpan)

		return screen.snapAdjacent(axis, mCursor, mMin, mSpan, snapped, snapDistBest)
	}

	return mCursorFinal
}

// areaMoveApply moves the selected screen edge.
func (screen *Screen) areaMoveApply(delta int) {
	if screen.md.snapType != snapBiggerSmallerOnly {
		delta = scalar.Clamp(delta, -screen.md.smaller, screen.md.bigger)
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

func (screen *Screen) areaMoveDrag(e *input.Event, x, y int) {
	// Shift toggles extending to every aligned edge, Ctrl snapping.
	if e.Shift() != screen.md.extending && screen.md.canExtend {
		screen.areaMoveReinit(e.Shift(), screen.md.x, screen.md.y)
	}

	if screen.md.snapType != snapBiggerSmallerOnly {
		if e.Ctrl() {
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
		ctx.AnimBegin(screen)
	}

	screen.removeDuplicateEdges()

	if changed {
		screen.changed()
	}

	screen.redraw()
}

// -- corner gestures: split, join, dock, swap, new window --------------

func areaDockingSnap(pos float32, e *input.Event) float32 {
	alt, ctrl := e.Alt(), e.Ctrl()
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
	scale := rasm.RendererOf(sa2).Scale()

	switch jd.dir {
	case dirN, dirS:
		if ex < sa1.Bounds.Min.X || ex > sa1.Bounds.Max.X {
			return false
		}

		y := ey - sa2.Bounds.Min.Y
		if jd.dir == dirS {
			y = (sa2.Bounds.Dy() + 1) - y
		}

		joinY := int(min(float32((sa2.Bounds.Dy()+1))*0.25, 5*area.HeaderHeight*scale))

		return (sa2.Bounds.Dy()+1) < minY || y < joinY
	case dirW, dirE:
		if ey < sa1.Bounds.Min.Y || ey > sa1.Bounds.Max.Y {
			return false
		}

		x := ex - sa2.Bounds.Min.X
		if jd.dir == dirW {
			x = (sa2.Bounds.Dx() + 1) - x
		}

		joinX := int(min(float32((sa2.Bounds.Dx()+1))*0.25, 5*area.MinWidth*scale))

		return (sa2.Bounds.Dx()+1) < minX || x < joinX
	}

	return false
}

func (screen *Screen) areaDockingTarget(e *input.Event, ex, ey int) int {
	if screen.jd.sa2 == nil || screen.jd.sa1 == screen.jd.sa2 {
		return dockNone
	}

	sa2 := screen.jd.sa2
	scale := rasm.RendererOf(sa2).Scale()
	minX := int(2 * area.MinWidth * scale)
	minY := int(2 * area.HeaderHeight * scale)

	if areaCanJoinAt(&screen.jd, ex, ey, minX, minY) {
		return dockNone
	}

	screen.jd.dir = dirNone
	screen.jd.factor = 0.5

	x := ex - sa2.Bounds.Min.X
	y := ey - sa2.Bounds.Min.Y
	facX := float32(x) / float32((sa2.Bounds.Dx() + 1))
	facY := float32(y) / float32((sa2.Bounds.Dy() + 1))
	minFacX := 1.5 * area.MinWidth * scale / float32((sa2.Bounds.Dx() + 1))
	minFacY := 1.5 * area.HeaderHeight * scale / float32((sa2.Bounds.Dy() + 1))

	// if the area is narrow then there are only two docking targets.
	if float32((sa2.Bounds.Dx() + 1)) < float32(minX*3) {
		return screen.dockAlongAxis(e, y, (sa2.Bounds.Dy() + 1), facY, minFacY, DockBottom, DockTop)
	}

	if float32((sa2.Bounds.Dy() + 1)) < float32(minY*3) {
		return screen.dockAlongAxis(e, x, (sa2.Bounds.Dx() + 1), facX, minFacX, DockLeft, DockRight)
	}

	// Are we in the center? But not in the same area!
	if facX > 0.4 && facX < 0.6 && facY > 0.4 && facY < 0.6 {
		return DockCenter
	}

	// Area is large enough for four docking targets.
	areaRatio := float32((sa2.Bounds.Dx() + 1)) / float32((sa2.Bounds.Dy() + 1))
	// Split the area diagonally from top-right to bottom-left.
	upperLeft := float32(x)/float32(y+1) < areaRatio
	// Split the area diagonally from top-left to bottom-right.
	lowerLeft := float32(x)/float32((sa2.Bounds.Dy()+1)-y+1) < areaRatio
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

		if d := scalar.AbsInt(coord - pos); d < dist {
			loc, dist = coord, d
		}
	}

	nearFac := float32(loc-origin) / float32(span)
	fracFac := float32(math.Round(float64(fac)*12)) / 12

	if scalar.FAbs(nearFac-fac) < scalar.FAbs(fracFac-fac) {
		return nearFac
	}

	return fracFac
}

func (screen *Screen) areaSplitFactor(e *input.Event, ex, ey int) float32 {
	sa1 := screen.jd.sa1
	vertical := screen.jd.splitDir == AxisV
	pos, origin, span := ey, sa1.Bounds.Min.Y, (sa1.Bounds.Dy()+1)+1

	if vertical {
		pos, origin, span = ex, sa1.Bounds.Min.X, (sa1.Bounds.Dx()+1)+1
	}

	fac := float32(pos-origin) / float32(span)
	switch {
	case e.Ctrl():
		fac = screen.areaSplitSnap(vertical, pos, origin, span, fac)
	case fac >= 0.48 && fac < 0.5:
		fac = 0.499999
	case fac >= 0.5 && fac < 0.52:
		fac = 0.500001
	}

	// Don't allow a new area to be created that is very small.
	minSize := 2 * float32(area.HeaderSize(rasm.RendererOf(screen)))
	minFac := minSize / float32(span)

	if minFac < 0.5 {
		return scalar.Clamp(fac, minFac, 1-minFac)
	}

	return 0.5
}

func (screen *Screen) areaJoinUpdateData(e *input.Event) {
	x, y := eventSpace(rasm.NodeRect(screen), e)

	screen.jd.currentX = e.X
	screen.jd.currentY = e.Y

	rect := screen.bounds()

	screen.jd.outside = x < rect.Min.X || x > rect.Max.X || y < rect.Min.Y || y > rect.Max.Y

	var region *area.Area

	if !screen.jd.outside {
		region = screen.areaAt(x, y)
	}

	screen.jd.dir = dirNone
	screen.jd.dockTarget = dockNone

	if screen.jd.sa1 == region {
		dragThreshold := int(20 * rasm.RendererOf(screen).Scale())

		screen.jd.sa2 = region

		if scalar.AbsInt(screen.jd.startX-x) <= dragThreshold && scalar.AbsInt(screen.jd.startY-y) <= dragThreshold {
			// We haven't moved enough to start a split.
			screen.jd.splitFac = 0

			return
		}

		if scalar.AbsInt(x-screen.jd.startX) > scalar.AbsInt(y-screen.jd.startY) {
			screen.jd.splitDir = AxisV
		} else {
			screen.jd.splitDir = AxisH
		}

		screen.jd.splitFac = screen.areaSplitFactor(e, x, y)

		return
	}

	screen.jd.sa2 = region
	screen.jd.dir = screen.orientationTo(screen.jd.sa1, region)
	screen.jd.dockTarget = screen.areaDockingTarget(e, x, y)
}

func (screen *Screen) areaJoinCursor() int {
	if screen.jd.sa2 == nil && screen.jd.dockTarget == dockNone {
		if screen.jd.outside {
			return input.CursorCrosshair
		}

		return input.CursorNotAllowed
	}

	if screen.jd.sa1 != nil && screen.jd.sa1 == screen.jd.sa2 {
		if screen.jd.splitFac >= 0.0001 {
			if screen.jd.splitDir == AxisV {
				return input.CursorEW
			}

			return input.CursorNS
		}

		return input.CursorCrosshair
	}

	if screen.jd.dir != dirNone {
		if dirIsVertical(screen.jd.dir) {
			return input.CursorNS
		}

		return input.CursorEW
	}

	if screen.jd.dockTarget != dockNone {
		return input.CursorMove
	}

	return input.CursorCrosshair
}

func (screen *Screen) areaWindowRequest(region *area.Area) {
	for i, c := range screen.areas {
		if c == region {
			rasm.Emit(region, rasm.EvArea, nil, float64(i), AreaWindow)

			return
		}
	}
}

// areaJoinApply completes the join on left-button release.
func (screen *Screen) areaJoinApply(x, y int) {
	sa1, sa2 := screen.jd.sa1, screen.jd.sa2
	switch {
	case screen.jd.outside:
		// Break out into a new window: the host opens it.
		source := screen.tiles[sa1]
		screen.areaWindowRequest(sa1)

		if source == nil || screen.tiles[sa1] != source {
			return
		}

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

func cornerModifier(e *input.Event) int {
	// Shift-drag duplicates the area in a new window; Ctrl-drag swaps areas.
	if e.Shift() {
		return 1
	}

	if e.Ctrl() {
		return 2
	}

	return 0
}

// PointerMove updates the split or join preview under the pointer.
func (screen modalHost) PointerMove(e *input.Event) int {
	x, y := eventSpace(rasm.NodeRect(screen), e)

	switch screen.op {
	case opSplit:
		// The split line follows the pointer.
		region := screen.areaAt(x, y)

		screen.jd.sa1 = region
		screen.jd.sa2 = region

		if region != nil {
			screen.jd.splitFac = screen.areaSplitFactor(e, x, y)
		}
	case opJoin:
		screen.areaJoinUpdateData(e)
	}

	screen.redraw()

	return 1
}

// Press applies the pending operation and ends modal input.
func (screen modalHost) Press(e *input.Event) int {
	x, y := eventSpace(rasm.NodeRect(screen), e)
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
func (screen modalHost) Destroy() {
	if screen.Screen != nil {
		screen.op = opNone
		screen.redraw()
	}
}

func (screen *Screen) modalBegin(op int) {
	ctx := screen.Ctx()
	if ctx == nil {
		return
	}

	tool := rasm.Init(&screenmodal.ScreenModal{Host: modalHost{screen}})

	screen.op = op

	ctx.BeginModal(tool)
}

// -- context menus -----------------------------------------------------

func (screen *Screen) menuSplit(dir int) {
	screen.jd = screenJoinData{}
	screen.jd.splitDir = dir
	screen.jd.dockTarget = dockNone
	screen.modalBegin(opSplit)
}

func (screen *Screen) menuJoinInto(keep, gone *area.Area) {
	if screen.joinAreas(keep, gone) {
		screen.removeDuplicateEdges()
		screen.removeUnusedEdges()
		screen.removeUnusedVertices()
		screen.changed()
	}
}

func (screen *Screen) menuAreaSplit(region *area.Area, dir int) {
	if screen != nil && screen.splitArea(region, dir, 0.49999) != nil {
		screen.changed()
	}
}

func (screen *Screen) menuAreaMaximize(region *area.Area) {
	screen.ToggleArea(screen.areaIndex(region), ScreenMaximized)
}

func (screen *Screen) menuAreaFocus(region *area.Area) {
	screen.ToggleArea(screen.areaIndex(region), ScreenFull)
}

func (screen *Screen) canClose(region *area.Area) bool {
	for _, other := range screen.areas {
		if screen.orientationTo(other, region) != dirNone {
			return true
		}
	}

	return false
}

func menuItem(label string, icon icons.Icon, fn func()) rasm.MenuItem {
	return rasm.MenuItem{Text: label, Icon: icon, Checked: -1, Enabled: 1, Fn: func(any) { fn() }}
}

func (screen *Screen) areaTouchMenu(region *area.Area, wx, wy int) {
	items := screen.AreaMenu(screen.areaIndex(region), nil, true)
	ctx := screen.Ctx()

	if ctx == nil || len(items) == 0 {
		return
	}

	request := menu.Request{
		N: &region.Base, Kind: rasm.EvContextClick, Mods: input.FromTouch, X: wx, Y: wy,
		Title: "Area Options", Items: items,
	}
	if !ctx.Deliver(region, request) {
		popup := menu.Menu{Items: menu.FromSpec(items), Title: request.Title}
		popup.OpenAt(ctx, region, wx, wy)
	}
}

func (screen *Screen) snapFractions(axis, mCursor, mMin, mSpan int) (position, distance int) {
	mCursorFinal := -1
	snapDistBest := math.MaxInt32
	rect := screen.bounds()
	screenSize := rect.Dy()
	screenMin := rect.Min.Y

	if axis == 0 {
		screenSize = rect.Dx()
		screenMin = rect.Min.X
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

		snapDistTest := scalar.AbsInt(mCursor - mCursorTest)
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

			snapDistTest := scalar.AbsInt(mCursor - loc2)
			if snapDistBest >= snapDistTest {
				snapDistBest = snapDistTest
				mCursorFinal = loc2
			}
		}
	}

	return mCursorFinal
}

func (screen *Screen) dockAlongAxis(e *input.Event, pos, size int, fac, minimum float32, near, far int) int {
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

func (screen *Screen) menuMergeEdge() {
	if e := screen.edgeAt(screen.menuX, screen.menuY); e != nil {
		screen.mergeAlignedEdge(e)
		screen.removeDuplicateEdges()
		screen.changed()
	}
}

func (screen *Screen) menuAreaJoin(region *area.Area) {
	// For a menu-initiated join, the source area follows the pointer.
	rect := region.Bounds

	screen.jd = screenJoinData{
		sa1:        region,
		sa2:        region,
		startX:     rect.Min.X,
		startY:     rect.Max.Y,
		dockTarget: dockNone,
	}
	screen.modalBegin(opJoin)
}

// -- writing -----------------------------------------------------------

func (screen *Screen) serializeLayout() string {
	var b strings.Builder

	fmt.Fprintf(&b, "{\"rasm_screen\": 1, \"size\": [%d, %d], \"verts\": [",
		screen.Box().W, screen.Box().H)

	for i, v := range screen.verts {
		if i != 0 {
			b.WriteString(", ")
		}

		fmt.Fprintf(&b, "[%d, %d]", v.x, v.y)
	}

	b.WriteString("], \"areas\": [")

	for areaIdx, region := range screen.areas {
		t := screen.tiles[region]

		if areaIdx != 0 {
			b.WriteString(", ")
		}

		vs := [4]*scrVert{t.v1, t.v2, t.v3, t.v4}

		var idx [4]int

		for k, v := range vs {
			idx[k] = slices.Index(screen.verts, v)
		}

		fmt.Fprintf(&b, "{\"v\": [%d, %d, ", idx[0], idx[1])
		fmt.Fprintf(&b, "%d, %d], ", idx[2], idx[3])
		fmt.Fprintf(&b, "\"id\": %d, \"editor\": ", t.id)
		writeJSONString(&b, region.Editor())
		fmt.Fprintf(&b, ", \"full\": %d, \"regions\": [", region.FullMode())

		nth := 0
		for rec := range region.SavedRegions {
			regionWrite(&b, nth, &rec)

			nth++
		}

		b.WriteString("]}")
	}

	b.WriteString("]}")

	return b.String()
}

// -- reading -----------------------------------------------------------

func jsonInt(v *orderedjson.Value, fallback int) int {
	if v == nil || v.Kind != orderedjson.Number {
		return fallback
	}

	if v.Num < math.MinInt32 || v.Num > math.MaxInt32 || math.Trunc(v.Num) != v.Num {
		return fallback
	}

	return int(v.Num)
}

// jsonFlag accepts numeric flags and JSON booleans.
func jsonFlag(v *orderedjson.Value, fallback int) int {
	if v != nil && v.Kind == orderedjson.Bool {
		if v.B {
			return 1
		}

		return 0
	}

	return jsonInt(v, fallback)
}

// jsonCoordOK is a vertex coordinate: a whole number a scrVert holds.
func jsonCoordOK(v *orderedjson.Value) bool {
	return v != nil && v.Kind == orderedjson.Number && v.Num >= math.MinInt16 && v.Num <= math.MaxInt16 &&
		v.Num == math.Floor(v.Num)
}

func jsonArray(v *orderedjson.Value) []orderedjson.Value {
	if v == nil || v.Kind != orderedjson.Array {
		return nil
	}

	return v.Arr
}

func parseLayout(data string) (*savedLayout, bool) {
	root, err := orderedjson.Parse([]byte(data))
	if err != nil || jsonInt(root.Get("rasm_screen"), 0) != 1 {
		return nil, false
	}

	verts, areas := jsonArray(root.Get("verts")), jsonArray(root.Get("areas"))
	if len(verts) < 4 || len(areas) == 0 {
		return nil, false
	}

	layout := &savedLayout{vertices: make([]image.Point, len(verts)), areas: make([]savedArea, len(areas))}
	for i := range verts {
		v := jsonArray(&verts[i])
		if len(v) != 2 || !jsonCoordOK(&v[0]) || !jsonCoordOK(&v[1]) {
			return nil, false
		}

		layout.vertices[i] = image.Pt(int(v[0].Num), int(v[1].Num))
	}

	for i := range areas {
		if !layout.areas[i].decode(&areas[i], layout.vertices) {
			return nil, false
		}
	}

	if layout.overlaps() {
		return nil, false
	}

	return layout, true
}

func (layout *savedLayout) overlaps() bool {
	rects := make([]image.Rectangle, len(layout.areas))
	for i, a := range layout.areas {
		rects[i] = image.Rectangle{Min: layout.vertices[a.vertices[0]], Max: layout.vertices[a.vertices[2]]}
	}

	slices.SortFunc(rects, func(a, b image.Rectangle) int { return a.Min.X - b.Min.X })

	// With a shared left edge, only adjacent Y intervals need checking.
	if len(rects) > 1 && rects[0].Min.X == rects[len(rects)-1].Min.X {
		slices.SortFunc(rects, func(a, b image.Rectangle) int { return a.Min.Y - b.Min.Y })

		for i, r := range rects[1:] {
			if r.Min.Y < rects[i].Max.Y {
				return true
			}
		}

		return false
	}

	for i, r := range rects {
		for _, other := range rects[i+1:] {
			if other.Min.X >= r.Max.X {
				break
			}

			if r.Overlaps(other) {
				return true
			}
		}
	}

	return false
}

func (a *savedArea) decode(value *orderedjson.Value, vertices []image.Point) bool {
	indices := jsonArray(value.Get("v"))
	if len(indices) != 4 {
		return false
	}

	var corners [4]image.Point

	for k := range indices {
		index := jsonInt(&indices[k], -1)
		if index < 0 || index >= len(vertices) {
			return false
		}

		a.vertices[k] = index
		corners[k] = vertices[index]
	}

	lo, hi := corners[0], corners[2]
	if lo.X >= hi.X || lo.Y >= hi.Y || corners[1] != image.Pt(lo.X, hi.Y) || corners[3] != image.Pt(hi.X, lo.Y) {
		return false
	}

	if editor := value.Get("editor"); editor != nil && editor.Kind == orderedjson.String {
		a.editor = &editor.Str
	}

	a.full = jsonInt(value.Get("full"), 0)
	for _, r := range jsonArray(value.Get("regions")) {
		typ := r.Get("region")
		if typ == nil || typ.Kind != orderedjson.String {
			continue
		}

		rec := savedRegion{name: typ.Str, size: jsonInt(r.Get("size"), 0), hidden: jsonFlag(r.Get("hidden"), 0)}
		if side := r.Get("side"); side != nil && side.Kind == orderedjson.String {
			rec.side = side.Str
		}

		a.regions = append(a.regions, rec)
	}

	return true
}

// restoreLayout validates the entire saved geometry before changing live children.
func (screen *Screen) restoreLayout(data string) bool {
	layout, ok := parseLayout(data)
	if !ok {
		return false
	}

	nareas := len(layout.areas)

	screen.restoreAreas()

	// Areas: children in order take the saved ones; the rest are made or closed.
	for screen.ChildCount() > nareas {
		count := screen.ChildCount()
		screen.freeArea(screen.area(count - 1))

		if screen.ChildCount() >= count {
			return false
		}
	}

	screen.freeGeometry()

	vs := make([]*scrVert, len(layout.vertices))
	for i, v := range layout.vertices {
		vs[i] = screen.addVertex(v.X, v.Y)
	}

	for i := range layout.areas {
		screen.restoreLayoutArea(&layout.areas[i], vs, i)
	}

	screen.removeDuplicateEdges()

	screen.state = ScreenNormal

	for i := 0; i < nareas && i < screen.ChildCount(); i++ {
		full := layout.areas[i].full
		if full == ScreenMaximized || full == ScreenFull {
			screen.stateApply(screen.area(i), full)

			break
		}
	}

	// the saved size scales to the current one at the next layout
	screen.changed()

	return true
}

func (screen *Screen) restoreLayoutArea(a *savedArea, vs []*scrVert, i int) {
	var region *area.Area

	made := false

	if i < screen.ChildCount() {
		region = screen.area(i)
	} else {
		region = newArea("")
		made = true
	}

	if a.editor != nil {
		region.SetEditor(*a.editor)
	}

	var c [4]*scrVert

	for k := range 4 {
		c[k] = vs[a.vertices[k]]
	}

	region.ApplyMode(0)
	region.ClearPendingRegions() // an older layout's records no longer apply
	screen.attachArea(region, c[0], c[1], c[2], c[3])

	loop := [5]*scrVert{c[0], c[1], c[2], c[3], c[0]}
	for k := range 4 {
		screen.addEdge(loop[k], loop[k+1])
	}

	if made {
		screen.tiles[region].newPending = true // the host fills it, told once the layout is done
	}

	for _, r := range a.regions {
		region.RestoreRegion(r.name, r.side, r.size, r.hidden)
	}
}

// regionWrite saves one region, omitting the side to retain its own alignment.
func regionWrite(b *strings.Builder, nth int, rec *area.RegionRecord) {
	if nth != 0 {
		b.WriteString(", {\"region\": ")
	} else {
		b.WriteString("{\"region\": ")
	}

	writeJSONString(b, rec.Name())

	if rec.Side != "" {
		b.WriteString(", \"side\": ")
		writeJSONString(b, rec.Side)
	}

	fmt.Fprintf(b, ", \"size\": %d, \"hidden\": %d}", rec.Size, rec.Hidden)
}

func writeJSONString(b *strings.Builder, s string) {
	quoted, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}

	b.Write(quoted)
}
