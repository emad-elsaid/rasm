// Screen and Area: Blender's area layout over kit's screen subsystem
// (kit/screen.go, kit/area.go): splits, joins, docks, regions.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package screen

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"
	core "github.com/emad-elsaid/bui-go/ui/core"
)

// Screen axes and dock targets, as kit's BK_AXIS_* / BK_DOCK_*.
const (
	AxisH = screen.AxisH
	AxisV = screen.AxisV

	DockLeft   = screen.DockLeft
	DockRight  = screen.DockRight
	DockTop    = screen.DockTop
	DockBottom = screen.DockBottom
	DockCenter = screen.DockCenter
)

// Region names as upstream sets them.
const (
	RegionHeader  = "header"
	RegionToolbar = "toolbar"
	RegionSidebar = "sidebar"
	RegionFooter  = "footer"
	RegionWindow  = "window"
)

// ScreenOpts is Screen.
type ScreenOpts struct {
	core.Opts
	Axis        int     // screen.AxisV (left/right) or screen.AxisH (top/bottom)
	Factor      float32 // 0.5 when zero
	Saved       string  // a ScreenLayout arrangement; the host refills editors
	ResizeOnly  bool    // only the edges drag (upstream ops="resize")
	Transparent bool    // the host draws the regions' contents
	OnArea      func(area *kit.Node, index, kind int)
	OnWindow    func(area *kit.Node) // upstream's on_window: dragged out of the window
	OnChange    func(layout string)
}

// Screen builds a screen from area templates in visual order (left/right
// for AxisV, top/bottom for AxisH); Factor is the first area's share.
func Screen(o ScreenOpts, areas ...*kit.Node) *kit.Node {
	s := screen.NewScreen().BaseWidget()
	o.Apply(s)
	if !o.Fixed { // upstream defaults fill to true
		s.SetFill(true)
	}
	if o.ResizeOnly {
		screen.ScreenSetOps(s, "resize")
	}
	if o.Transparent {
		screen.ScreenSetTransparent(s, true)
	}
	addScreenAreas(s, o, areas)
	if o.Saved != "" {
		screen.ScreenSetLayout(s, o.Saved)
	}
	if o.OnArea != nil || o.OnChange != nil || o.OnWindow != nil {
		cb, ch, win := o.OnArea, o.OnChange, o.OnWindow
		core.On(s, core.Handlers{
			Area: func(n *kit.Node, index, kind int) {
				area := eventArea(n, index)
				if kind == screen.AreaWindow && win != nil {
					win(area)
				}
				if cb != nil {
					cb(area, index, kind)
				}
			},
			Change: func(n *kit.Node) {
				if ch != nil {
					ch(ScreenLayout(n))
				}
			},
		})
	}

	return s
}

func eventArea(n *kit.Node, index int) *kit.Node {
	if n == nil || !kit.Is[*screen.Screen](n) {
		return n
	}
	if index < 0 || index >= len(n.Kids) {
		return nil
	}

	return n.Kids[index]
}

func addScreenAreas(s *kit.Node, o ScreenOpts, areas []*kit.Node) {
	axis, factor := o.Axis, o.Factor
	if axis != screen.AxisH {
		axis = screen.AxisV
	}
	if factor <= 0 || factor >= 1 {
		factor = 0.5
	}
	// kit factors run from the left, and from the bottom for AxisH
	kitFactor := factor
	if axis == screen.AxisH {
		kitFactor = 1 - factor
	}
	newIsFirst := kitFactor <= 0.5
	if axis == screen.AxisH {
		newIsFirst = kitFactor > 0.5
	}
	var current *kit.Node

	for _, tpl := range areas {
		if tpl == nil {
			continue
		}
		if current == nil {
			s.Add(tpl)
			current = tpl
			continue
		}
		next := screen.AreaSplit(current, axis, kitFactor)
		if next == nil {
			break
		}
		if newIsFirst {
			// the new area is before current: it takes current's place, and
			// current (the last area) takes this template
			moveArea(current, next)
			moveArea(tpl, current)
		} else {
			moveArea(tpl, next)
			current = next
		}
	}
}

// TwoAreaScreen is the default two-area screen: first and second side by
// side (AxisV) or stacked (AxisH), first taking Factor.
func TwoAreaScreen(o ScreenOpts, first, second *kit.Node) *kit.Node {
	return Screen(o, first, second)
}

// ScreenAreas is upstream's Screen.areas.
func ScreenAreas(s *kit.Node) []*kit.Node {
	if s == nil {
		return nil
	}

	return append([]*kit.Node(nil), s.Kids...)
}

// AreaByEditor is the first area showing editor, or nil.
func AreaByEditor(s *kit.Node, editor string) *kit.Node {
	for _, a := range ScreenAreas(s) {
		if a.Text == editor {
			return a
		}
	}

	return nil
}

// AreasByEditor is every area showing editor.
func AreasByEditor(s *kit.Node, editor string) []*kit.Node {
	var out []*kit.Node

	for _, a := range ScreenAreas(s) {
		if a.Text == editor {
			out = append(out, a)
		}
	}

	return out
}

// SplitArea splits an area at factor and returns the new area.
func SplitArea(area *kit.Node, axis int, factor float32) *kit.Node {
	if area == nil {
		return nil
	}

	return screen.AreaSplit(area, axis, factor)
}

// CreateArea makes an area showing editor: the first area on an empty
// screen, else a split of the last one.
func CreateArea(s *kit.Node, editor string, axis int, factor float32) *kit.Node {
	if s == nil {
		return nil
	}
	if len(s.Kids) == 0 {
		a := screen.NewArea(editor).BaseWidget()
		a.SetFill(true) // areas this helper makes fill, as upstream does
		s.Add(a)

		return a
	}
	a := SplitArea(s.Kids[len(s.Kids)-1], axis, factor)
	if a != nil {
		a.Text = editor
	}

	return a
}

// JoinArea makes gone join into keep along their shared edge.
func JoinArea(keep, gone *kit.Node) bool {
	return screen.AreaJoin(keep, gone)
}

// DockArea moves area beside target (or into it with DockCenter).
func DockArea(area, target *kit.Node, where int, factor float32) bool {
	return screen.AreaDock(area, target, where, factor)
}

// SwapArea trades the two areas' places.
func SwapArea(a, b *kit.Node) bool {
	return screen.AreaSwap(a, b)
}

// CloseArea lets a neighbor take the area's place.
func CloseArea(area *kit.Node) bool {
	return screen.AreaClose(area)
}

// ScreenLayout is the arrangement as JSON text; store it to restore.
func ScreenLayout(s *kit.Node) string {
	if s == nil {
		return ""
	}
	v := screen.ScreenLayout(s)

	return v
}

// SetScreenLayout restores a saved arrangement.
func SetScreenLayout(s *kit.Node, layout string) bool {
	if s == nil {
		return false
	}

	return screen.ScreenSetLayout(s, layout)
}

// RegionOpts is Region and Area region specs.
type RegionOpts struct {
	Region    string // header, toolbar, sidebar, footer, window, ...
	Side      string // top, bottom, left, right, float
	Size      *int
	Hidden    bool
	Overlap   *bool
	Hotkey    string
	Resizable *bool
	MaxSize   *int
	OnResize  func(size int, hidden bool)
}

// Region applies o to node and returns it. One region of each type per
// area; "window" is the area's main region.
func Region(node *kit.Node, o RegionOpts) *kit.Node {
	if node == nil {
		return nil
	}
	if o.Region != "" {
		screen.RegionSetName(node, o.Region)
	}
	if o.Side != "" {
		screen.RegionSetSide(node, o.Side)
	}
	if o.Size != nil {
		screen.RegionSetSize(node, *o.Size)
	}
	if o.Hidden {
		screen.RegionSetHidden(node, true)
	}
	if o.Overlap != nil {
		screen.RegionSetOverlap(node, *o.Overlap)
	}
	if o.Hotkey != "" {
		screen.RegionSetHotkey(node, o.Hotkey)
	}
	if o.Resizable != nil {
		screen.RegionSetResizable(node, *o.Resizable)
	}
	if o.MaxSize != nil {
		screen.RegionSetMaxSize(node, *o.MaxSize)
	}
	setResize(node, o.OnResize)

	return node
}

// RegionSpec is one named region of an Area.
type RegionSpec struct {
	Node *kit.Node
	RegionOpts
}

// AreaOpts is Area.
type AreaOpts struct {
	core.Opts
	Header []*kit.Node // nil: no header region
}

// Area builds an area showing editor: an optional header, the main
// window body, then the named regions.
func Area(editor string, body *kit.Node, o AreaOpts, regions ...RegionSpec) *kit.Node {
	n := screen.NewArea(editor).BaseWidget()
	n.Text = editor
	o.Apply(n)
	if !o.Fixed { // upstream defaults fill to true
		n.SetFill(true)
	}
	if o.Header != nil {
		n.Add(AreaHeader(core.StackOpts{Opts: core.Opts{}}, o.Header...))
	}
	if body != nil {
		n.Add(body)
	}

	for _, r := range regions {
		if r.Node != nil {
			Region(r.Node, r.RegionOpts)
			n.Add(r.Node)
		}
	}

	return n
}

// moveArea hands a template's editor and children to an area node.
func moveArea(tpl, dst *kit.Node) {
	if tpl == nil || dst == nil || tpl == dst {
		return
	}
	dst.Text = tpl.Text
	dst.Desc = tpl.Desc
	dst.Weight = tpl.Weight
	dst.Fill = tpl.Fill
	const keep = kit.NFVisible | kit.NFEnabled | kit.NFEvents | kit.NFViewEvents

	dst.Flags = dst.Flags&^keep | tpl.Flags&keep
	switch {
	case tpl.Ref != nil || tpl.User != nil: // template data follows the node
		dst.SetRef(tpl.Ref)
		dst.User = tpl.User
		dst.On = tpl.On
		tpl.SetRef(nil)
		tpl.User = nil
		tpl.On = nil
	case tpl.On != nil: // a handler set directly, without a Ref
		dst.User = nil
		dst.On = tpl.On
		tpl.On = nil
	default:
		dst.User = nil // no stale facade data from an earlier template
	}

	for _, c := range append([]*kit.Node(nil), tpl.Kids...) {
		dst.Add(c)
	}
}

// AreaHeader is an editor header region; non-spacer children keep their
// natural width, as upstream's AreaHeader does.
func AreaHeader(o core.StackOpts, children ...*kit.Node) *kit.Node {
	n := core.NewStack(func() *kit.Node { return screen.NewAreaheader().BaseWidget() }, o, children)
	for _, c := range children {
		if c != nil && !isHeaderSpacer(c) {
			c.SetWeight(float32(0))
		}
	}

	return n
}

func isHeaderSpacer(c *kit.Node) bool {
	return kit.Is[*kit.Separator](c) && c.Factor == 1
}

// AreaEditor is the name the area shows.
func AreaEditor(a *kit.Node) string {
	if a == nil {
		return ""
	}
	v := screen.AreaEditorName(a)

	return v
}

// SetAreaEditor changes the editor name.
func SetAreaEditor(a *kit.Node, editor string) {
	if a != nil {
		screen.AreaSetEditor(a, editor)
	}
}

// AreaScreen is the screen the area is on, or nil.
func AreaScreen(a *kit.Node) *kit.Node {
	return screen.ScreenOf(a)
}

// AreaRegionOf is the area's child of a region type ("window" for main).
func AreaRegionOf(a *kit.Node, region string) *kit.Node {
	if a == nil {
		return nil
	}

	return screen.AreaRegion(a, region)
}

// AreaFull is "", "maximized" or "focus".
func AreaFull(a *kit.Node) string {
	if a == nil {
		return ""
	}
	v := screen.AreaFullMode(a)

	return v
}

// MaximizeArea enters Ctrl+Space maximized mode.
func MaximizeArea(a *kit.Node) {
	if a != nil {
		screen.AreaSetFull(a, "maximized")
	}
}

// FocusArea enters Ctrl+Alt+Space focus mode.
func FocusArea(a *kit.Node) {
	if a != nil {
		screen.AreaSetFull(a, "focus")
	}
}

// RestoreArea leaves maximized/focus mode.
func RestoreArea(a *kit.Node) {
	if a != nil {
		screen.AreaSetFull(a, "")
	}
}

// RegionName is the node's region type, "" when it is not a region.
func RegionName(n *kit.Node) string {
	return screen.RegionGetName(n)
}

// RegionSide is the region's side name.
func RegionSide(n *kit.Node) string {
	return screen.RegionGetSide(n)
}

// RegionHotkey is the region's toggle key.
func RegionHotkey(n *kit.Node) string {
	return screen.RegionGetHotkey(n)
}

// RegionSize is the region's size across its area.
func RegionSize(n *kit.Node) int {
	return screen.RegionSize(n)
}

// RegionHidden reports whether the user hid the region.
func RegionHidden(n *kit.Node) bool {
	return screen.RegionHidden(n)
}

// RegionOverlap reports whether the region floats over the main view.
func RegionOverlap(n *kit.Node) bool {
	return screen.RegionOverlap(n)
}

// RegionResizable reports whether the user may drag the region.
func RegionResizable(n *kit.Node) bool {
	return screen.RegionResizable(n)
}

// RegionMaxSize is the region's user-resize limit, 0 for none.
func RegionMaxSize(n *kit.Node) int {
	return screen.RegionMaxSize(n)
}

func setResize(n *kit.Node, cb func(size int, hidden bool)) {
	if n == nil || cb == nil {
		return
	}
	fn := func(_ *kit.Node, size int, hidden bool) { cb(size, hidden) }
	core.On(n, core.Handlers{Resize: fn})
}
