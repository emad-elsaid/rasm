// SPDX-License-Identifier: GPL-3.0-or-later

// Package nodeeditor edits linked graph nodes on a pannable, zoomable canvas.
package nodeeditor

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/graphnode"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// NodeEditor edits linked graph nodes in a pannable, zoomable view.
type NodeEditor struct {
	rasm.Base
	rasm.Container

	Nodes    []*graphnode.GraphNode
	Links    []NodeLink
	OnLinks  func([]NodeLink)
	OnDelete func([]*graphnode.GraphNode)
	Items    []string
	data     nodeEdit
}

type editMode int

// nodeEdit stores the editor's view and drag state.
type nodeEdit struct {
	inputs           []*graphnode.Port
	dropped          bool
	pendingLinks     []indexedLink
	zoom, panx, pany float32 // screen coordinate = origin + pan + graph coordinate × scale × zoom
	mode             editMode
	// drag scratch
	startPanx, startPany, startZoom float32
	pressX, pressY                  int
	hit                             *graphnode.GraphNode // node pressed
	linkNode, linkSock              int                  // the fixed end of a dragged link
	linkFromOutput                  bool
	// modeLink: the link the drag took off an input, put back by a cancel
	pickedFrom, pickedOut, pickedTo, pickedIn int
	valueSock                                 int
	valueStart                                float64
	shift                                     bool
	cut                                       [][2]float32
	curX, curY                                int
}

// indexedLink is one graph link: from node index and output to node and input.
type indexedLink struct {
	From, Out, To, In int
}

type linkedInputs map[[2]int]bool

// Outlet publishes values of T to every connected input on the UI thread.
type Outlet[T any] struct {
	graphnode.Socket

	Set func(T)
}

// NodeLink connects output Out to input In, using indices when From or To is nil.
type NodeLink struct {
	From, To           *graphnode.GraphNode
	FromIndex, ToIndex int
	Out, In            int
}

// Graph metrics use 20 pixels per widget unit at scale 1.
const (
	nodeDY        = 20.0
	nodeSockSize  = 5.0
	basisRad      = 4.0
	nodeLinkResol = 12
	noodleCurving = 4.0
)

const gestureMagnify = 1

const (
	modeNone editMode = iota
	modePan
	modeZoom
	modeMove
	modeBox
	modeLink
	modeValue
	modeCut
)

// Graph node change events.
const (
	NodeEventMove     = graphnode.NodeEventMove
	NodeEventSelect   = graphnode.NodeEventSelect
	NodeEventValue    = graphnode.NodeEventValue
	NodeEventCollapse = graphnode.NodeEventCollapse
	NodeEventLinks    = graphnode.NodeEventLinks
	NodeEventDelete   = graphnode.NodeEventDelete
	NodeEventOrder    = graphnode.NodeEventOrder
)

// Init binds the nodeeditor at its final address.
func (editor *NodeEditor) Init() {
	if editor.Widget() != nil {
		return
	}

	editor.data = nodeEdit{zoom: 1, panx: -1e30, pany: -1e30}
	rasm.InitBase(editor, editor.Component())

	for _, node := range editor.Nodes {
		if node != nil {
			editor.Add(node)
		}
	}

	editor.Nodes = nil
	SetNodeEditorLinks(editor, editor.Links)

	editor.Links = nil
	rasm.On(editor, rasm.Handlers{
		ChangeArgs: func(_ rasm.Widget, a, b float64) {
			switch int(a) {
			case NodeEventLinks:
				if editor.OnLinks != nil {
					editor.OnLinks(NodeLinks(editor))
				}
			case NodeEventDelete:
				sel := Selected(editor)
				if editor.OnDelete != nil {
					editor.OnDelete(sel)

					return
				}

				for _, node := range sel {
					RemoveNode(editor, node)
				}
			}
		},
	})
}

// Draw renders the graph clipped to the editor viewport.
func (editor *NodeEditor) Draw(r *rasm.Renderer) {
	editorDraw(r, editor)
}

// DrawTree draws the graph including its child nodes in a single editor pass.
func (editor *NodeEditor) DrawTree(r *rasm.Renderer) {
	editorDraw(r, editor)
}

// Gesture zooms around the gesture position by a factor of 1+a on magnification.
func (editor *NodeEditor) Gesture(e *input.Event, k int, a float32) int {
	return editorGesture(editor, e, k, a)
}

// Metadata identifies an interactive group handling buttons and drags.
func (*NodeEditor) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name:     "nodeeditor",
		A11yRole: a11y.RoleGroup,
		Flags:    rasm.FlagInteractive | rasm.FlagExtraButtons | rasm.FlagTouchPress,
	}
}

// SetItems validates encoded links and synchronizes ports without emitting a change event.
func (editor *NodeEditor) SetItems(values []string) {
	editor.Stale()

	editor.Items = values
	linksSetEx(editor, linksGet(editor), false)
}

// Press starts a view or graph interaction at the pointer.
func (editor *NodeEditor) Press(e *input.Event) int {
	d := &editor.data

	d.pressX, d.curX = e.X, e.X
	d.pressY, d.curY = e.Y, e.Y
	d.startPanx, d.startPany, d.startZoom = d.panx, d.pany, d.zoom
	d.shift = e.Shift()
	d.hit = nil

	if e.Mods&input.Button2 != 0 { // Pan, or zoom with Ctrl.
		if e.Ctrl() {
			d.mode = modeZoom
		} else {
			d.mode = modePan
		}

		return 1
	}

	if e.Mods&input.Button3 != 0 { // Ctrl+right drag cuts links.
		if e.Ctrl() {
			d.mode = modeCut
		} else {
			d.mode = modeNone
		}

		d.cut = d.cut[:0]

		return 1
	}

	i := nodeAt(editor, e.X, e.Y)
	if i >= 0 && pressChevron(editor, editor.node(i), e) {
		return 1
	}

	ni, in, k, ok := socketAt(editor, e.X, e.Y)
	if ok {
		d.mode = modeLink

		grabSocket(editor, ni, k, in)
		editor.Invalidate()

		return 1
	}

	if ni, k, ok := fieldAt(editor, e.X, e.Y); ok { // a node's number field
		d.hit = editor.node(ni)

		so, _ := d.hit.Socket(true, k)

		d.mode = modeValue
		d.valueSock = k
		d.valueStart = cAtof(so.Value)

		return 1
	}

	if i >= 0 { // Select before translating.
		return pressNode(editor, i, e)
	}

	d.mode = modeBox // tweak on empty space: box select; a click deselects

	return 1
}

// Drag updates the active interaction from pointer motion.
func (editor *NodeEditor) Drag(e *input.Event) int {
	d := &editor.data

	d.curX, d.curY = e.X, e.Y
	switch d.mode {
	case modeNone, modeBox, modeLink:
	case modePan:
		editor.Relayout()

		d.panx = d.startPanx + float32(e.Dx)
		d.pany = d.startPany + float32(e.Dy)
	case modeZoom:
		f := float32(math.Pow(1.005, float64(e.Dx-e.Dy)))

		d.zoom, d.panx, d.pany = d.startZoom, d.startPanx, d.startPany
		zoomAt(editor, f, d.pressX, d.pressY)
	case modeMove:
		dragNodes(editor, e)
	case modeValue:
		node := d.hit
		so, _ := node.Socket(true, d.valueSock)
		isInt := so.Type == "int"
		fac := number.ScrubStep(isInt, 1, 0.01, e.Mods)
		v := d.valueStart + float64(e.Dx)*fac

		if e.Ctrl() {
			if isInt {
				v = 10.0 * math.Trunc(v/10.0)
			} else {
				v = number.SnapFloat(v, 1, false)
			}
		}

		setInputValue(node, d.valueSock, v)
	case modeCut:
		d.cut = append(d.cut, [2]float32{float32(e.X), float32(e.Y)})
	}

	editor.Invalidate()

	return 1
}

// Release completes the current link, selection, move or cut action.
func (editor *NodeEditor) Release(e *input.Event) int {
	d := &editor.data
	mode := d.mode

	d.mode = modeNone
	switch mode {
	case modeNone, modePan, modeZoom, modeValue:
	case modeLink:
		ni, in, k, ok := socketAt(editor, e.X, e.Y)
		if ok && in == d.linkFromOutput {
			if d.linkFromOutput {
				addLink(editor, d.linkNode, d.linkSock, ni, k)
			} else {
				addLink(editor, ni, k, d.linkNode, d.linkSock)
			}
		}
	case modeMove:
		if e.Dragged {
			for _, kid := range editor.nodes {
				if kid.IsSelected() {
					rasm.Emit(kid, rasm.EvChange, nil, NodeEventMove, 0)
				}
			}
		} else if d.hit != nil && !d.shift { // a click selects only that node
			for _, kid := range editor.nodes {
				selectNode(kid, kid == d.hit)
			}
		}
	case modeBox:
		releaseBox(editor, e)
	case modeCut:
		cutLinks(editor)
	}

	editor.Invalidate()

	return 1
}

// Cancel restores dragged positions, view, input value or a picked-up link.
func (editor *NodeEditor) Cancel() {
	d := &editor.data
	switch d.mode {
	case modeNone, modeBox, modeCut:
	case modeMove:
		for _, kid := range editor.nodes {
			kid.State.X = kid.State.DragX0
			kid.State.Y = kid.State.DragY0
		}
	case modePan, modeZoom:
		d.panx, d.pany, d.zoom = d.startPanx, d.startPany, d.startZoom
	case modeValue:
		setInputValue(d.hit, d.valueSock, d.valueStart)
	case modeLink:
		if d.pickedFrom >= 0 { // Restore the graph before the drag.
			addLink(editor, d.pickedFrom, d.pickedOut, d.pickedTo, d.pickedIn)
		}
	}

	d.mode = modeNone

	editor.Relayout()
	editor.Invalidate()
}

// Wheel zooms about the pointer or pans for smooth or modified scrolling.
func (editor *NodeEditor) Wheel(e *input.Event) int {
	d := &editor.data
	step := 2 * float32(rasm.RendererOf(editor).Unit()) // view2d scroll step

	switch {
	case e.WheelY != 0:
		if e.Shift() {
			d.panx += e.WheelY
		} else {
			d.pany += e.WheelY
		}
	case e.Ctrl():
		d.panx += float32(e.Delta) * step
	case e.Shift():
		d.pany += float32(e.Delta) * step
	default: // Zoom about the cursor.
		f := float32(0.8)
		if e.Delta > 0 {
			f = 1.25
		}

		zoomAt(editor, f, e.X, e.Y)
	}

	editor.Relayout()
	editor.Invalidate()

	return 1
}

// Key handles selection, framing, collapse and delete requests.
func (editor *NodeEditor) Key(e *input.Event) int {
	k := e.Keysym
	mode := editor.data.mode

	if input.KeysymIs(k, "x") || input.KeysymIs(k, "Delete") {
		if mode == modeLink || mode == modeValue {
			return 1 // the drag holds node indices a delete would shift
		}

		rasm.Emit(editor, rasm.EvChange, nil, NodeEventDelete, 0)

		return 1
	}

	if input.KeysymIs(k, "a") { // Select all, or deselect with Alt.
		for _, kid := range editor.nodes {
			selectNode(kid, !e.Alt())
		}

		editor.Invalidate()

		return 1
	}

	if input.KeysymIs(k, "Home") {
		editor.ViewAll()

		return 1
	}

	if input.KeysymIs(k, "h") && !e.Ctrl() {
		for _, kid := range editor.nodes {
			if kid.IsSelected() {
				toggleCollapse(kid)
			}
		}

		editor.Invalidate()

		return 1
	}

	return 0
}

// Destroy clears the editor’s view and interaction state.
func (editor *NodeEditor) Destroy() {
	for _, in := range editor.data.inputs {
		graphnode.Disconnect(in)
	}

	editor.data = nodeEdit{}
}

// Accept limits the canvas to graph nodes with sockets and graph coordinates.
func (*NodeEditor) Accept(child *rasm.Base) bool {
	return rasm.Is[*graphnode.GraphNode](child)
}

// Detach drops links to the departing node and shifts later child indices down.
func (editor *NodeEditor) Detach(child *rasm.Base) {
	editor.ForgetTween(child.Widget())

	d := &editor.data
	if d.mode == modeLink || (d.mode == modeValue && d.hit == child.Widget()) {
		d.mode = modeNone
	}

	if d.hit == child.Widget() {
		d.hit = nil
	}

	idx := editor.ChildIndex(child)
	links := linksGet(editor)

	if idx < 0 || len(links) == 0 {
		return
	}

	keep := links[:0]
	for _, l := range links {
		if l.From == idx || l.To == idx {
			continue
		}

		if l.From > idx {
			l.From--
		}

		if l.To > idx {
			l.To--
		}

		keep = append(keep, l)
	}

	editor.data.dropped = len(links) != len(keep)
	editor.data.pendingLinks = keep
}

// Detached resolves remapped socket indices against the updated child list.
func (editor *NodeEditor) Detached(*rasm.Base) {
	d := &editor.data
	if d.pendingLinks == nil {
		return
	}

	links, notify := d.pendingLinks, d.dropped

	d.pendingLinks = nil

	linksSetEx(editor, links, notify)
}

// Layout defaults to 20 by 14 UI units, fills a root viewport, and caps custom height at 1000 units.
func (editor *NodeEditor) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	u := rd.LayoutUnit()
	h := editor.HeightUnits

	if h > 0 {
		if h > 1000 {
			h = 1000
		}

		return 20 * u, h * u
	}

	if rd.Ctx != nil && rd.Ctx.Root() == &editor.Base && c.MinWidth == c.MaxWidth {
		return 20 * u, c.MinHeight
	}

	return 20 * u, 14 * u
}

// Placed frames the initial view and places widget bodies in window coordinates.
func (editor *NodeEditor) Placed(rd *rasm.Renderer) {
	d := &editor.data
	measureBodies(editor, rd)

	if d.panx < -1e29 && editor.LayoutRect.W() > 0 && editor.LayoutRect.H() > 0 {
		zoom := d.zoom

		viewAll(editor)

		if d.zoom != zoom {
			measureBodies(editor, rd)
		}
	}

	for _, kid := range editor.nodes {
		if kid.Parent() != &editor.Base {
			continue
		}

		x, y, w, h := graphnode.ScreenRect(editor, kid)
		oldH := kid.LayoutRect.H()
		rasm.Arrange(kid, x, y, w, h, rd)

		if kid.LayoutRect.H() != oldH {
			editor.Invalidate()
		}
	}
}

// Hit gives the topmost node's interactive descendants priority over the canvas.
func (editor *NodeEditor) Hit(x, y int) *rasm.Base {
	if i := nodeAt(editor, x, y); i >= 0 {
		kid := editor.node(i)
		if body := kid.Body(); body != nil && !kid.Collapsed {
			if target := rasm.Hit(body, x, y); target != nil {
				return target
			}
		}
	}

	return &editor.Base
}

// CursorAt requests the move cursor only while panning.
func (editor *NodeEditor) CursorAt(x, y int) int {
	if editor.data.mode == modePan {
		return input.CursorMove
	}

	return input.CursorDefault
}

// ReplaceLinks replaces the graph links and emits a links change event.
func (editor *NodeEditor) ReplaceLinks(links []NodeLink) {
	editor.applyLinks(links, true)
}

// Zoom returns the editor's zoom factor.
func (editor *NodeEditor) Zoom() float64 {
	if editor == nil {
		return 0
	}

	return float64(editor.data.zoom)
}

// SetZoom clamps the zoom factor to [0.09, 2.31].
func (editor *NodeEditor) SetZoom(z float64) {
	if editor == nil {
		return
	}

	editor.data.zoom = scalar.Clamp(float32(z), 0.09, 2.31)
	editor.Relayout()
	editor.Invalidate()
}

// Pan returns the editor's pan offsets in pixels.
func (editor *NodeEditor) Pan() (x, y float64) {
	if editor == nil {
		return 0, 0
	}

	return float64(editor.data.panx), float64(editor.data.pany)
}

// SetPan sets the editor's pan offsets in pixels.
func (editor *NodeEditor) SetPan(x, y float64) {
	if editor == nil {
		return
	}

	editor.data.panx, editor.data.pany = float32(x), float32(y)
	editor.Relayout()
	editor.Invalidate()
}

// ViewAll frames every node in the viewport.
func (editor *NodeEditor) ViewAll() {
	if editor == nil {
		return
	}

	viewAll(editor)
	editor.Relayout()
	editor.Invalidate()
}

func (editor *NodeEditor) node(i int) *graphnode.GraphNode {
	return rasm.As[*graphnode.GraphNode](editor.Child(i))
}

func (editor *NodeEditor) nodes(yield func(int, *graphnode.GraphNode) bool) {
	for i := range editor.ChildCount() {
		if !yield(i, editor.node(i)) {
			return
		}
	}
}

// NodeLinks returns the links between nodes in the editor.
func NodeLinks(n *NodeEditor) []NodeLink {
	if n == nil {
		return nil
	}

	ks := linksGet(n)

	out := make([]NodeLink, 0, len(ks))
	for _, k := range ks {
		out = append(out, NodeLink{
			From: n.node(k.From), To: n.node(k.To),
			FromIndex: k.From, ToIndex: k.To, Out: k.Out, In: k.In,
		})
	}

	return out
}

// SetNodeEditorLinks replaces the links without notifying listeners.
func SetNodeEditorLinks(n *NodeEditor, links []NodeLink) {
	n.applyLinks(links, false)
}

// Nodes returns a copy of the editor's node list.
func Nodes(n *NodeEditor) []*graphnode.GraphNode {
	if n == nil || n.ChildCount() == 0 {
		return nil
	}

	nodes := make([]*graphnode.GraphNode, n.ChildCount())
	for i, node := range n.nodes {
		nodes[i] = node
	}

	return nodes
}

// AddNode appends a node and preserves existing links.
func AddNode(n *NodeEditor, node *graphnode.GraphNode) *graphnode.GraphNode {
	return Insert(n, -1, node)
}

// Insert inserts a node at index and preserves existing links.
func Insert(n *NodeEditor, index int, node *graphnode.GraphNode) *graphnode.GraphNode {
	if n == nil || node == nil {
		return nil
	}

	links := NodeLinks(n)
	if !n.AddAt(node, index) {
		return nil
	}

	SetNodeEditorLinks(n, links)

	return node
}

// Replace substitutes a node while keeping the editor links.
func Replace(n *NodeEditor, old, replacement *graphnode.GraphNode) bool {
	if n == nil || old == nil || old == replacement || old.Parent() != &n.Base {
		return false
	}

	// Reindex links before Detach resolves the departing node's sockets.
	index := n.ChildIndex(&old.Base)
	if index < 0 || Insert(n, index, replacement) == nil {
		return false
	}

	links := NodeLinks(n)
	n.Remove(old)

	for i := range links {
		if links[i].From == old {
			links[i].From = replacement
		}

		if links[i].To == old {
			links[i].To = replacement
		}
	}

	SetNodeEditorLinks(n, links)

	return true
}

// Clear removes every node and link.
func Clear(n *NodeEditor) {
	if n == nil {
		return
	}

	for _, k := range Nodes(n) {
		n.Remove(k)
	}

	SetNodeEditorLinks(n, nil)
}

// RemoveNode removes a node, its links with it.
func RemoveNode(n *NodeEditor, node *graphnode.GraphNode) {
	if n == nil || node == nil || node.Parent() != &n.Base {
		return
	}

	n.Remove(node)
}

// Selected returns the currently selected nodes.
func Selected(n *NodeEditor) []*graphnode.GraphNode {
	if n == nil {
		return nil
	}

	out := make([]*graphnode.GraphNode, 0, n.ChildCount())
	for _, k := range n.nodes {
		if k.IsSelected() {
			out = append(out, k)
		}
	}

	return out
}

// Output creates a socket whose initial value is the zero value of T.
func Output[T any](name string) *Outlet[T] {
	port, set := graphnode.OutputPort[T]()

	return &Outlet[T]{Socket: graphnode.BindSocket(name, socketType[T](), port), Set: set}
}

// Input receives the current value on connection and the optional default on disconnection.
func Input[T any](name string, receive func(T), fallback ...T) graphnode.Socket {
	var v T

	if len(fallback) > 1 {
		panic("rasm: at most one socket fallback")
	}

	if len(fallback) == 1 {
		v = fallback[0]
	}

	return graphnode.BindSocket(name, socketType[T](), graphnode.InputPort(receive, v))
}

// scaleOf returns screen pixels per graph unit.
func scaleOf(editor *NodeEditor) float32 {
	return rasm.RendererOf(editor).Scale() * editor.data.zoom
}

// sx is a graph x to screen x.
func sx(editor *NodeEditor, gx float32) float32 {
	return editor.LayoutRect.Xmin + editor.data.panx + gx*scaleOf(editor)
}

// sy is a graph y to screen y.
func sy(editor *NodeEditor, gy float32) float32 {
	return editor.LayoutRect.Ymin + editor.data.pany + gy*scaleOf(editor)
}

func gxOf(editor *NodeEditor, x float32) float32 {
	return (x - editor.LayoutRect.Xmin - editor.data.panx) / scaleOf(editor)
}

func gyOf(editor *NodeEditor, y float32) float32 {
	return (y - editor.LayoutRect.Ymin - editor.data.pany) / scaleOf(editor)
}

func socketColor(typ string) [4]float32 {
	palette := []struct {
		name string
		rgb  uint32
	}{
		{"float", 0xa1a1a1},
		{"value", 0xa1a1a1},
		{"int", 0x598c5c},
		{"bool", 0xcca6d6},
		{"boolean", 0xcca6d6},
		{"vector", 0x6363c7},
		{"color", 0xc7c729},
		{"rgba", 0xc7c729},
		{"shader", 0x63c763},
		{"geometry", 0x00d6a3},
		{"string", 0x70b2ff},
		{"object", 0xed9e5c},
		{"image", 0x633863},
		{"collection", 0xf5f5f5},
		{"texture", 0x9e4fa3},
		{"material", 0xeb7582},
		{"rotation", 0xa663c7},
		{"menu", 0x666666},
		{"matrix", 0xb83385},
		{"bundle", 0x4d8080},
		{"closure", 0x7d7d3a},
		{"int_vector", 0x5c789c},
		{"font", 0x635742},
		{"sound", 0x635742},
	}
	rgb := uint32(0xa1a1a1)

	for _, c := range palette {
		if c.name == typ {
			rgb = c.rgb
		}
	}

	return colors.RGBA(colors.ARGB(rgb | 0xff000000))
}

func linksGet(editor *NodeEditor) []indexedLink {
	if editor == nil {
		return nil
	}

	labels := editor.Items

	out := make([]indexedLink, 0, len(labels))
	for _, s := range labels {
		var l indexedLink

		if n, _ := fmt.Sscanf(s, "%d %d %d %d", &l.From, &l.Out, &l.To, &l.In); n != 4 {
			continue
		}

		if min(l.From, l.To) < 0 || max(l.From, l.To) >= editor.ChildCount() {
			continue
		}

		out = append(out, l)
	}

	return out
}

func linksSetEx(editor *NodeEditor, links []indexedLink, notify bool) {
	if editor == nil {
		return
	}

	links, sources, inputs := validLinks(editor, links)

	out := make([]string, len(links))
	for i, l := range links {
		out[i] = fmt.Sprintf("%d %d %d %d", l.From, l.Out, l.To, l.In)
	}

	editor.Items = out
	editor.Invalidate()
	syncPorts(editor, sources, inputs)

	if notify {
		rasm.Emit(editor, rasm.EvChange, nil, NodeEventLinks, float64(len(links)))
	}
}

func linksSet(editor *NodeEditor, links []indexedLink) {
	linksSetEx(editor, links, true)
}

func inputLinked(editor *NodeEditor, node, in int) (indexedLink, bool) {
	for _, l := range linksGet(editor) {
		if l.To == node && l.In == in {
			return l, true
		}
	}

	return indexedLink{}, false
}

func drawGrid(rd *rasm.Renderer, editor *NodeEditor) {
	const gridSubdivisions = 3

	c := colors.RGBA(rd.Theme.NodeGrid)
	d := &editor.data
	zoom := max(1e-4, d.zoom)
	px := rd.Px()
	minPointSize := 2 * px
	maxPointSize := 1.5 * minPointSize
	viewLevel := float32(math.Log(float64(nodeDY*rd.Scale()/zoom))) / float32(math.Log(5))

	largest := int(viewLevel)
	for levelOffset := 0; levelOffset <= gridSubdivisions; levelOffset++ {
		level := largest - levelOffset
		if level < 0 {
			break
		}

		levelScale := float32(math.Pow(5, float64(level)))
		precise := minPointSize * levelScale * zoom
		drawn := scalar.Ceil(scalar.Clamp(precise, minPointSize, maxPointSize))
		offset := (drawn/2 - px) * zoom
		alpha := (precise / drawn) * (precise / drawn)

		const alphaCutoff = 0.01

		if alpha < alphaCutoff {
			break
		}

		alphaClamped := scalar.Clamp((1+alphaCutoff)*alpha-alphaCutoff, 0, 1)
		fade := float32(1)

		if levelOffset == gridSubdivisions {
			fade = 1 - (viewLevel - scalar.FloorF(viewLevel))
		}

		dc := [4]float32{c[0], c[1], c[2], alphaClamped * fade}
		step := nodeDY * levelScale * scaleOf(editor)

		if step < 1 {
			continue
		}

		ox := float32(math.Mod(float64(d.panx), float64(step)))

		oy := float32(math.Mod(float64(d.pany), float64(step)))
		bounds := editor.LayoutRect

		for y := bounds.Ymin + oy - step; y < bounds.Ymax+step; y += step {
			for x := bounds.Xmin + ox - step; x < bounds.Xmax+step; x += step {
				if x >= bounds.Xmin && y >= bounds.Ymin {
					rd.R.Circle(x+offset, y-offset, drawn*0.5, 0, dc)
				}
			}
		}
	}
}

func bezierPoints(x0, y0, x3, y3 float32) [][2]float32 {
	const n = nodeLinkResol * 2

	distX := scalar.FAbs(x0 - x3)
	distY := scalar.FAbs(y0 - y3)
	slope := float32(0)

	if distX != 0 {
		slope = distY / distX
	}

	clampFactor := min(1, slope*(4.5-0.25*noodleCurving))
	dist := noodleCurving * 0.10 * distX * clampFactor
	x1, x2 := x0+dist, x3-dist

	pts := make([][2]float32, n+1)
	for i := 0; i <= n; i++ {
		t := float32(i) / n
		it := 1 - t
		a := it * it * it
		b := 3 * it * it * t
		cc := 3 * it * t * t
		dd := t * t * t

		pts[i][0] = a*x0 + b*x1 + cc*x2 + dd*x3
		pts[i][1] = a*y0 + b*y0 + cc*y3 + dd*y3
	}

	return pts
}

// drawNoodle draws a single link.
func drawNoodle(rd *rasm.Renderer, x0, y0, x3, y3 float32, ink [4]float32, hi bool, zoom float32) {
	const n = nodeLinkResol * 2

	pts := bezierPoints(x0, y0, x3, y3)
	linkW := 2.5 * max(rd.Scale()*zoom, 1)
	th := 2 * linkW * 0.65
	outlineW := 2 * linkW
	wire := colors.RGBA(rd.Theme.NodeWire)
	inner := ink

	if hi { // Links of selected nodes brighten.
		for k := range 3 {
			inner[k] += (1 - inner[k]) * 0.5
		}
	}

	for i := range n {
		rd.R.Line(pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], outlineW, wire)
	}

	for i := range n {
		rd.R.Line(pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], th, inner)
	}
}

// drawSocket draws one socket.
func drawSocket(rd *rasm.Renderer, x, y float32, typ string, s float32) {
	o := colors.RGBA(rd.Theme.NodeWire)

	o[3] = 1

	c := socketColor(typ)
	r := float32(nodeSockSize) * s
	rd.R.Circle(x, y, r+max(1, rd.Scale()), 0, o)
	rd.R.Circle(x, y, r, 0, c)
}

// drawInputField is a node's number field: a number button with the name left.
func drawInputField(rd *rasm.Renderer, caption *text.Text, r image.Rectangle, name, value string) {
	w := rasm.WidgetState(&rd.Theme.Num, 0)
	rd.Box(r, rasm.CnrAll, &w)

	lr, vr := r, r
	vw := caption.Width(rd, value)

	lr.Max.X = int(float32(r.Max.X) - vw - float32(rd.Pad()))
	caption.Paint(rd, lr, name, w.Text, rasm.AlignLeft, rd.Pad())
	caption.Paint(rd, vr, value, w.Text, rasm.AlignRight, rd.Pad())
}

func nodeChevron(node *graphnode.GraphNode, x, y, scale float32) (cx, cy, size float32) {
	size = min(node.HeaderHeight(), node.State.Width) * scale / 2
	cx = x + size
	cy = y + node.HeaderHeight()*scale/2

	return cx, cy, size
}

func pressChevron(editor *NodeEditor, node *graphnode.GraphNode, e *input.Event) bool {
	g := &node.State
	cx, cy, size := nodeChevron(node, sx(editor, g.X), sy(editor, g.Y), scaleOf(editor))

	if scalar.FAbs(float32(e.X)-cx) >= size/2 || scalar.FAbs(float32(e.Y)-cy) >= size/2 {
		return false
	}

	toggleCollapse(node)

	editor.data.mode = modeNone

	editor.Invalidate()

	return true
}

// drawNode draws one graph node.
func drawNode(rd *rasm.Renderer, editor *NodeEditor, node *graphnode.GraphNode, index int, linked linkedInputs) {
	g := &node.State
	s := scaleOf(editor)
	x, y := sx(editor, g.X), sy(editor, g.Y)
	w, h := g.Width*s, node.GraphHeight()*s
	hh := node.HeaderHeight() * s

	if x > float32(editor.X+editor.W) || y > float32(editor.Y+editor.H) ||
		x+w < float32(editor.X) || y+h < float32(editor.Y) {
		return
	}

	drawNodeFrame(rd, node, x, y, w, h, hh, s)

	prev := rd.TextScale
	view := rd.ViewScale

	rd.ViewScale = s
	if node.FontScale > 0 {
		rd.TextScale = node.FontScale
	}

	// Draw the collapse arrow before the title.
	tc := color.NRGBA{230, 230, 230, 255}
	arrowX, arrowY, size := nodeChevron(node, x, y, s)
	rd.DisclosureArrow(node, !node.Collapsed, arrowX, arrowY, tc, 1, size)

	if s > 0.3 {
		tr := rasm.Pixels(scalar.IRound(x+hh), int(y), int(w-hh-node.ContentInset()*s), int(hh))
		restore := node.Label.UseScale(rd)
		node.Label.Paint(rd, tr, node.Label.String, tc, rasm.AlignLeft, 0)
		restore()
	}

	drawNodeSockets(rd, editor, node, index, linked, x, w, s)

	rd.TextScale = prev
	if body := node.Body(); body != nil && body.Visible() {
		rd.ClipPush(body.X, body.Y, body.W, body.H)
		rasm.DrawTree(body, rd)
		rd.ClipPop()
	}

	rd.ViewScale = view
}

// linkEnds returns the screen positions of both sockets.
func linkEnds(editor *NodeEditor, l *indexedLink) (x0, y0, x1, y1 float32) {
	a, b := editor.node(l.From), editor.node(l.To)

	x0 = sx(editor, a.SocketX(false))
	y0 = sy(editor, a.SocketY(false, l.Out))
	x1 = sx(editor, b.SocketX(true))
	y1 = sy(editor, b.SocketY(true, l.In))

	return x0, y0, x1, y1
}

func editorDraw(rd *rasm.Renderer, editor *NodeEditor) {
	back := colors.RGBA(rd.Theme.NodeBack)
	rd.FillF(float32(editor.X), float32(editor.Y), float32(editor.W), float32(editor.H), back)
	rd.ClipPush(editor.X, editor.Y, editor.W, editor.H)
	drawGrid(rd, editor)

	d := &editor.data
	links := linksGet(editor)
	linked := make(linkedInputs, len(links))

	for _, l := range links {
		linked[[2]int{l.To, l.In}] = true

		so, ok := editor.node(l.From).Socket(false, l.Out)

		if !ok {
			continue
		}

		x0, y0, x1, y1 := linkEnds(editor, &l)
		hi := editor.node(l.From).IsSelected() || editor.node(l.To).IsSelected()
		drawNoodle(rd, x0, y0, x1, y1, socketColor(so.Type), hi, d.zoom)
	}

	for i, kid := range editor.nodes {
		if kid.Parent() == &editor.Base && kid.Visible() {
			drawNode(rd, editor, kid, i, linked)
		}
	}

	drawDragOverlay(rd, editor)
	rd.ClipPop()
}

func drawDragOverlay(rd *rasm.Renderer, editor *NodeEditor) {
	d := &editor.data
	if d.mode == modeLink {
		fixed := editor.node(d.linkNode)
		so, _ := fixed.Socket(!d.linkFromOutput, d.linkSock)
		c := socketColor(so.Type)
		fx := sx(editor, fixed.SocketX(!d.linkFromOutput))
		fy := sy(editor, fixed.SocketY(!d.linkFromOutput, d.linkSock))

		if d.linkFromOutput {
			drawNoodle(rd, fx, fy, float32(d.curX), float32(d.curY), c, true, d.zoom)
		} else {
			drawNoodle(rd, float32(d.curX), float32(d.curY), fx, fy, c, true, d.zoom)
		}
	}

	if d.mode == modeBox {
		x0 := float32(min(d.pressX, d.curX))
		y0 := float32(min(d.pressY, d.curY))
		bw := float32(scalar.AbsInt(d.curX - d.pressX))
		bh := float32(scalar.AbsInt(d.curY - d.pressY))
		fill := [4]float32{1, 1, 1, 0.05}
		edge := [4]float32{1, 1, 1, 0.6}

		rd.FillF(x0, y0, bw, bh, fill)
		rd.R.FrameRect(x0, y0, bw, bh, 1, edge)
	}

	if d.mode == modeCut {
		c := [4]float32{1, 1, 1, 0.7}
		for i := 0; i+1 < len(d.cut); i++ {
			rd.R.Line(d.cut[i][0], d.cut[i][1], d.cut[i+1][0], d.cut[i+1][1], 1, c)
		}
	}
}

// -- picking ----------------------------------------------------------

// nodeAt is the topmost node under a point (the last drawn wins).
func nodeAt(editor *NodeEditor, x, y int) int {
	gx := gxOf(editor, float32(x))

	gy := gyOf(editor, float32(y))
	for i := editor.ChildCount() - 1; i >= 0; i-- {
		v := editor.node(i)
		if v.Parent() != &editor.Base || !v.Visible() {
			continue
		}

		g := &v.State
		if gx >= g.X && gx <= g.X+g.Width && gy >= g.Y && gy <= g.Y+v.GraphHeight() {
			return i
		}
	}

	return -1
}

func socketAt(editor *NodeEditor, x, y int) (node int, isInput bool, k int, ok bool) {
	s := scaleOf(editor)
	reach := max(6, (nodeSockSize+4)*s)
	best := reach * reach

	for i := editor.ChildCount() - 1; i >= 0; i-- {
		nd := editor.node(i)
		if nd.Parent() != &editor.Base {
			continue
		}

		for pass := range 2 {
			in := pass == 1

			count := nd.SocketCount(in)
			for kk := range count {
				dx := sx(editor, nd.SocketX(in)) - float32(x)
				dy := sy(editor, nd.SocketY(in, kk)) - float32(y)
				d2 := dx*dx + dy*dy

				if d2 < best {
					best = d2
					node, isInput, k, ok = i, in, kk, true
				}
			}
		}
	}

	return node, isInput, k, ok
}

// fieldAt is an unlinked input's field under a point.
func fieldAt(editor *NodeEditor, x, y int) (node, k int, ok bool) {
	i := nodeAt(editor, x, y)
	if i < 0 || editor.node(i).Collapsed {
		return 0, 0, false
	}

	nd := editor.node(i)
	s := scaleOf(editor)
	left := sx(editor, nd.State.X)

	count := nd.SocketCount(true)
	for kk := range count {
		so, _ := nd.Socket(true, kk)
		cy := sy(editor, nd.SocketY(true, kk))

		if so.Value == "" || !image.Pt(x, y).In(socketRow(nd, left, cy, s)) {
			continue
		}

		if _, linked := inputLinked(editor, i, kk); !linked {
			return i, kk, true
		}
	}

	return 0, 0, false
}

func socketRow(node *graphnode.GraphNode, x, cy, scale float32) image.Rectangle {
	inset := node.ContentInset() * scale
	height := node.State.RowHeight * scale

	return rasm.R(x+inset, cy-height/2, max(0, node.State.Width*scale-2*inset), height).Snap()
}

// -- operators --------------------------------------------------------

func selectNode(node *graphnode.GraphNode, on bool) {
	if node.State.Selected == on {
		return
	}

	node.State.Selected = on
	rasm.Emit(node, rasm.EvChange, nil, NodeEventSelect, scalar.Btof(on))
}

func setActive(editor *NodeEditor, node *graphnode.GraphNode) {
	for _, kid := range editor.nodes {
		kid.State.Active = kid == node
	}
}

// raiseNode puts the active node on top and moves it last.
func raiseNode(editor *NodeEditor, index int) {
	if index < 0 || index == editor.ChildCount()-1 {
		return
	}

	editor.Move(editor.Child(index), -1)

	// remap links: index -> last, the ones after it shift down
	links := linksGet(editor)
	last := editor.ChildCount() - 1

	for i := range links {
		for _, end := range []*int{&links[i].From, &links[i].To} {
			if *end == index {
				*end = last
			} else if *end > index {
				*end--
			}
		}
	}

	if len(links) > 0 {
		linksSetEx(editor, links, false) // the same links, renumbered
	}

	rasm.Emit(editor, rasm.EvChange, nil, NodeEventOrder, float64(index))
}

func viewAll(editor *NodeEditor) {
	d := &editor.data
	if editor.ChildCount() == 0 {
		d.zoom = 1
		d.panx = editor.LayoutRect.W() * 0.5
		d.pany = editor.LayoutRect.H() * 0.5

		return
	}

	x0, y0 := float32(1e30), float32(1e30)
	x1, y1 := float32(-1e30), float32(-1e30)

	for _, kid := range editor.nodes {
		g := &kid.State

		x0 = min(x0, g.X)
		y0 = min(y0, g.Y)
		x1 = max(x1, g.X+g.Width)
		y1 = max(y1, g.Y+kid.GraphHeight())
	}

	rd := rasm.RendererOf(editor)
	margin := min(rd.LayoutUnit(), min(editor.LayoutRect.W(), editor.LayoutRect.H())*0.1)
	bw := (x1 - x0) * rd.Scale()
	bh := (y1 - y0) * rd.Scale()
	z := min((editor.LayoutRect.W()-2*margin)/max(1, bw),
		(editor.LayoutRect.H()-2*margin)/max(1, bh))

	d.zoom = scalar.Clamp(z, 0.09, 1) // Limit the fitted zoom to 1.
	d.panx = editor.LayoutRect.W()*0.5 - (x0+x1)*0.5*scaleOf(editor)
	d.pany = editor.LayoutRect.H()*0.5 - (y0+y1)*0.5*scaleOf(editor)
}

func zoomAt(editor *NodeEditor, factor float32, x, y int) {
	d := &editor.data
	gx := gxOf(editor, float32(x))
	gy := gyOf(editor, float32(y))

	d.zoom = scalar.Clamp(d.zoom*factor, 0.09, 2.31)
	d.panx = float32(x) - editor.LayoutRect.Xmin - gx*scaleOf(editor)
	d.pany = float32(y) - editor.LayoutRect.Ymin - gy*scaleOf(editor)
	editor.Relayout()
	editor.Invalidate()
}

func segmentsCross(a, b, c, d [2]float32) bool {
	d1 := (b[0]-a[0])*(c[1]-a[1]) - (b[1]-a[1])*(c[0]-a[0])
	d2 := (b[0]-a[0])*(d[1]-a[1]) - (b[1]-a[1])*(d[0]-a[0])
	d3 := (d[0]-c[0])*(a[1]-c[1]) - (d[1]-c[1])*(a[0]-c[0])
	d4 := (d[0]-c[0])*(b[1]-c[1]) - (d[1]-c[1])*(b[0]-c[0])

	return (d1 > 0) != (d2 > 0) && (d3 > 0) != (d4 > 0)
}

// cutLinks removes links crossed by the stroke.
func cutLinks(editor *NodeEditor) {
	d := &editor.data
	links := linksGet(editor)

	keep := make([]indexedLink, 0, len(links))
	for _, l := range links {
		x0, y0, x1, y1 := linkEnds(editor, &l)
		pts := bezierPoints(x0, y0, x1, y1)

		cut := false
		for a := 0; a < nodeLinkResol*2 && !cut; a++ {
			for b := 0; b+1 < len(d.cut) && !cut; b++ {
				cut = segmentsCross(pts[a], pts[a+1], d.cut[b], d.cut[b+1])
			}
		}

		if !cut {
			keep = append(keep, l)
		}
	}

	if len(keep) != len(links) {
		linksSet(editor, keep)
	}
}

// addLink replaces any existing link to the input.
func addLink(editor *NodeEditor, from, out, to, in int) {
	if from == to || !graphnode.Compatible(linkPorts(editor, indexedLink{from, out, to, in})) {
		return
	}

	links := linksGet(editor)
	w := 0

	for _, l := range links {
		if l.To != to || l.In != in {
			links[w] = l
			w++
		}
	}

	linksSet(editor, append(links[:w], indexedLink{from, out, to, in}))
}

func removeInputLink(editor *NodeEditor, to, in int) {
	links := linksGet(editor)
	w := 0

	for _, l := range links {
		if l.To != to || l.In != in {
			links[w] = l
			w++
		}
	}

	linksSet(editor, links[:w])
}

// setInputValue writes an input's value item.
func setInputValue(node *graphnode.GraphNode, k int, v float64) {
	so, ok := node.Socket(true, k)
	if !ok {
		return
	}

	var buf string

	if so.Type == "int" {
		buf = fmt.Sprintf("i|%s|%s|%d", so.Name, so.Type, int(v))
	} else {
		buf = fmt.Sprintf("i|%s|%s|%.3f", so.Name, so.Type, v)
	}

	node.Items[so.Item] = buf
	node.Parent().Invalidate()
	rasm.Emit(node, rasm.EvChange, nil, NodeEventValue, float64(k))
}

// editorLinkGrab records the fixed end of a dragged link.
func editorLinkGrab(editor *NodeEditor, node, k int, isInput bool) {
	d := &editor.data

	d.pickedFrom = -1
	d.linkNode, d.linkSock = node, k
	d.linkFromOutput = !isInput
}

func dragNodes(editor *NodeEditor, e *input.Event) {
	editor.Relayout()

	s := scaleOf(editor)
	for _, node := range editor.nodes {
		if node.IsSelected() {
			nx := node.State.DragX0 + float32(e.Dx)/s
			ny := node.State.DragY0 + float32(e.Dy)/s

			if e.Ctrl() { // snapping to the grid
				nx = float32(math.Round(float64(nx/nodeDY))) * nodeDY
				ny = float32(math.Round(float64(ny/nodeDY))) * nodeDY
			}

			node.State.X, node.State.Y = nx, ny
		}
	}
}

// editorGesture zooms around the fingers or the pointer.
func editorGesture(editor *NodeEditor, e *input.Event, kind int, amount float32) int {
	if kind != gestureMagnify {
		return 0
	}

	zoomAt(editor, 1+amount, e.X, e.Y)

	return 1
}

func measureBodies(editor *NodeEditor, rd *rasm.Renderer) {
	prev := rd.ViewScale
	s := scaleOf(editor)

	rd.ViewScale = s

	for _, kid := range editor.nodes {
		if kid.Parent() != &editor.Base {
			continue
		}

		g := &kid.State

		font := rd.TextScale
		if kid.FontScale > 0 {
			font = kid.FontScale
		}

		font = max(font, kid.Label.FontScale, kid.SocketLabel.FontScale)
		g.RowHeight = 1.75 * rd.Ctx.FontSizePoints() * font

		if kid.InitialWidth <= 0 {
			g.Width = max(40, 5*g.RowHeight)
		}

		g.BodyHeight = 0

		body := kid.Body()

		if body == nil {
			continue
		}

		body.SetLayoutHidden(kid.Collapsed || s <= .3)

		if body.Visible() && !kid.Collapsed {
			width := max(0, g.Width-2*kid.ContentInset()) * s
			_, h := rasm.NaturalAtWidth(body, rd, width)

			g.BodyHeight = h / s
		}
	}

	rd.ViewScale = prev
}

// cAtof parses a numeric prefix and ignores trailing text.
func cAtof(s string) float64 {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r' ||
		s[i] == '\v' || s[i] == '\f') {
		i++
	}

	start := i
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}

	digits := false

	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++

		digits = true
	}

	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++

			digits = true
		}
	}

	if !digits {
		return 0
	}

	i = exponentEnd(s, i)

	v, err := strconv.ParseFloat(s[start:i], 64)
	if err != nil {
		return 0
	}

	return v
}

func toggleCollapse(n *graphnode.GraphNode) {
	collapsed := !n.Collapsed
	n.SetCollapsed(collapsed)
	rasm.Emit(n, rasm.EvChange, nil, NodeEventCollapse, scalar.Btof(collapsed))
}

func drawNodeFrame(rd *rasm.Renderer, node *graphnode.GraphNode, x, y, w, h, hh, s float32) {
	g := &node.State
	rad := float32(basisRad) * s
	selected := node.IsSelected()
	shadow := [4]float32{0, 0, 0, 0.25}
	rd.RoundBox(x-1*s, y+1*s, w+2*s, h+2*s, rad+s, rasm.CnrAll, shadow)

	// The header uses the node class color.
	body := colors.RGBA(rd.Theme.NodeBody)
	head := colors.RGBA(node.BackgroundColor)

	head[3] = 1

	rd.RoundBox(x, y, w, h, rad, rasm.CnrAll, body)

	corners := rasm.CnrTL | rasm.CnrTR
	if node.Collapsed {
		corners = rasm.CnrAll
	}

	rd.RoundBox(x, y, w, hh, rad, corners, head)

	// The outline reflects selection and active state.
	var line [4]float32

	switch {
	case g.Active && selected:
		line = colors.RGBA(rd.Theme.NodeActive)
	case selected:
		line = colors.RGBA(rd.Theme.NodeSelected)
	default:
		line = colors.RGBA(rd.Theme.NodeOutline)
	}

	wb := gpu.WidgetBase{
		Rect:    [4]float32{x, y, w, h},
		Rad:     rad,
		Radi:    rad - 1,
		Corners: rasm.CnrAll,
		Outline: line,
	}
	if selected {
		wb.Pixelsize = 1.5 * rd.Scale()
	} else {
		wb.Pixelsize = 1
	}

	rd.R.WidgetBase(&wb)
}

func drawNodeSockets(
	rd *rasm.Renderer,
	editor *NodeEditor,
	node *graphnode.GraphNode,
	index int,
	linked linkedInputs,
	x, w, s float32,
) {
	// sockets and their rows
	for pass := range 2 {
		isInput := pass == 1

		count := node.SocketCount(isInput)
		for k := range count {
			so, _ := node.Socket(isInput, k)
			cy := editor.LayoutRect.Ymin + editor.data.pany + node.SocketY(isInput, k)*s

			if !node.Collapsed && s > 0.3 {
				row := socketRow(node, x, cy, s)
				field := isInput && so.Value != "" && !linked[[2]int{index, k}]

				restore := node.SocketLabel.UseScale(rd)
				drawSocketLabel(rd, &node.SocketLabel, isInput, field, so, row)
				restore()
			}

			sx0 := x + w
			if isInput {
				sx0 = x
			}

			drawSocket(rd, sx0, cy, so.Type, s)
		}
	}
}

func drawSocketLabel(
	rd *rasm.Renderer,
	caption *text.Text,
	isInput, field bool,
	so graphnode.Sock,
	row image.Rectangle,
) {
	if field {
		drawInputField(rd, caption, row, so.Name, so.Value)
	} else {
		lc := rd.Theme.Text
		align := rasm.AlignRight

		if isInput {
			align = rasm.AlignLeft
		}

		caption.Paint(rd, row, so.Name, lc, align, 0)
	}
}

func grabSocket(editor *NodeEditor, ni, k int, isInput bool) {
	d := &editor.data
	if isInput {
		if old, linked := inputLinked(editor, ni, k); linked {
			// pick up the link from the input: drag it from its output
			d.linkNode, d.linkSock = old.From, old.Out
			d.linkFromOutput = true
			d.pickedFrom, d.pickedOut = old.From, old.Out
			d.pickedTo, d.pickedIn = old.To, old.In

			removeInputLink(editor, ni, k)
		} else {
			editorLinkGrab(editor, ni, k, isInput)
		}
	} else {
		editorLinkGrab(editor, ni, k, isInput)
	}
}

func pressNode(editor *NodeEditor, i int, e *input.Event) int {
	d := &editor.data
	node := editor.node(i)
	g := &node.State

	if e.Shift() {
		selectNode(node, !node.IsSelected() || !g.Active)
	} else if !node.IsSelected() {
		for _, kid := range editor.nodes {
			selectNode(kid, kid == node)
		}
	}

	if node.IsSelected() {
		setActive(editor, node)
	}

	raiseNode(editor, i)

	d.hit = node
	d.mode = modeMove

	for _, kid := range editor.nodes { // remember where they began
		kid.State.DragX0 = kid.State.X
		kid.State.DragY0 = kid.State.Y
	}

	editor.Invalidate()

	return 1
}

func releaseBox(editor *NodeEditor, e *input.Event) {
	d := &editor.data
	if !e.Dragged {
		for _, kid := range editor.nodes {
			selectNode(kid, false)
		}

		return
	}

	x0 := gxOf(editor, float32(min(d.pressX, e.X)))
	x1 := gxOf(editor, float32(max(d.pressX, e.X)))
	y0 := gyOf(editor, float32(min(d.pressY, e.Y)))

	y1 := gyOf(editor, float32(max(d.pressY, e.Y)))
	for _, kid := range editor.nodes {
		g := &kid.State
		in := g.X < x1 && g.X+g.Width > x0 && g.Y < y1 && g.Y+kid.GraphHeight() > y0

		if in {
			selectNode(kid, true)
		} else if !d.shift {
			selectNode(kid, false)
		}
	}
}

func exponentEnd(s string, i int) int {
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}

		exp := false

		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++

			exp = true
		}

		if exp {
			i = j
		}
	}

	return i
}

func (editor *NodeEditor) applyLinks(links []NodeLink, notify bool) {
	if editor == nil {
		return
	}

	indexed := make([]indexedLink, 0, len(links))
	for _, l := range links {
		f, t := l.FromIndex, l.ToIndex
		if l.From != nil {
			f = editor.ChildIndex(&l.From.Base)
		}

		if l.To != nil {
			t = editor.ChildIndex(&l.To.Base)
		}

		indexed = append(indexed, indexedLink{f, l.Out, t, l.In})
	}

	editor.Stale()
	linksSetEx(editor, indexed, notify)
}

func portAt(ports []*graphnode.Port, i int) *graphnode.Port {
	if i < 0 || i >= len(ports) {
		return nil
	}

	return ports[i]
}

func linkPorts(editor *NodeEditor, l indexedLink) (out, in *graphnode.Port) {
	return portAt(editor.node(l.From).State.Outputs, l.Out), portAt(editor.node(l.To).State.Inputs, l.In)
}

func validLinks(
	editor *NodeEditor,
	links []indexedLink,
) ([]indexedLink, map[*graphnode.Port]*graphnode.Port, []*graphnode.Port) {
	valid := make([]indexedLink, 0, len(links))
	sources := make(map[*graphnode.Port]*graphnode.Port)

	var inputs []*graphnode.Port

	for _, l := range links {
		if min(l.From, l.To) < 0 || max(l.From, l.To) >= editor.ChildCount() {
			continue
		}

		out, in := linkPorts(editor, l)
		if !graphnode.Compatible(out, in) || sources[in] != nil {
			continue
		}

		if in != nil {
			sources[in] = out
			inputs = append(inputs, in)
		}

		valid = append(valid, l)
	}

	return valid, sources, inputs
}

func syncPorts(editor *NodeEditor, next map[*graphnode.Port]*graphnode.Port, inputs []*graphnode.Port) {
	prev := editor.data.inputs

	editor.data.inputs = inputs
	graphnode.SyncPorts(prev, next, inputs)
}

func socketType[T any]() string {
	var zero T

	switch any(zero).(type) {
	case float32, float64:
		return "float"
	case int, int8, int16, int32, int64:
		return "int"
	case bool:
		return "bool"
	}

	return ""
}
