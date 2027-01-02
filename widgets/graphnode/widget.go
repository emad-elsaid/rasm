// SPDX-License-Identifier: GPL-3.0-or-later

// Package graphnode provides a graph node with sockets and an optional widget body.
package graphnode

import (
	"fmt"
	"image/color"
	"slices"
	"strconv"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// GraphNode holds sockets, a widget body and geometry in graph coordinates.
type GraphNode struct {
	rasm.Base
	rasm.ChangeHook

	Inputs, Outputs    []Socket
	Location           [2]float64
	InitialWidth       float64
	Kind               string
	Content            rasm.Widget
	OnChange           func(*GraphNode, string, any)
	Label, SocketLabel text.Text
	BackgroundColor    color.NRGBA // Init uses Kind for a zero header fill.
	Collapsed          bool

	Items    []string
	State    State
	controls rasm.ChildList
}

// State tracks a graph node's geometry and interactions.
type State struct {
	Inputs, Outputs  []*Port
	X, Y, Width      float32 // graph units, y down
	DragX0, DragY0   float32
	BodyHeight       float32
	RowHeight        float32
	TitleHeight      float32
	Active, Selected bool
}

type view interface {
	rasm.Widget
	Pan() (float64, float64)
	Zoom() float64
}

// Sock is one parsed socket from a node's items.
type Sock struct {
	Input bool
	Name  string
	Type  string
	Value string
	Item  int // index in items
}

// Port connects a visual socket to a typed source or receiver.
type Port struct {
	value   any
	accepts func(any) bool
	receive func(*Port)
	source  *Port
	targets []*Port
	sending bool
	pending bool
}

// Socket is one node input or output: a name and a type; only inputs use Value (a field on an unlinked socket).
type Socket struct {
	port  *Port
	Name  string
	Type  string // float, int, bool, vector, color, ...; empty uses the fallback color
	Value *float64
}

// NodeValue is a changed socket.
type NodeValue struct {
	Index int
	Value any
}

// Graph node change events.
const (
	NodeEventMove     = 1
	NodeEventSelect   = 2
	NodeEventValue    = 3
	NodeEventCollapse = 4
	NodeEventLinks    = 10
	NodeEventDelete   = 11
	NodeEventOrder    = 12
)

// Init binds the graphnode at its final address.
func (n *GraphNode) Init() {
	if n.Widget() != nil {
		return
	}

	rasm.InitBase(n, &n.controls)
	n.Label.Meta.SetDecorative()
	n.SocketLabel.Meta.SetDecorative()

	if n.BackgroundColor == (color.NRGBA{}) {
		n.BackgroundColor = nodeClassColor(n.Kind)
	}

	n.SetPos(n.Location[0], n.Location[1])

	if n.InitialWidth > 0 {
		n.SetWidth(n.InitialWidth)
	} else {
		n.State.Width = 140
	}

	n.State.RowHeight = 28

	n.Items = graphNodeItems(n)
	n.State.Inputs = Ports(n.Inputs)
	n.State.Outputs = Ports(n.Outputs)
	n.Inputs, n.Outputs = nil, nil

	if n.Content != nil {
		n.Add(n.Content)

		n.Content = nil
	}

	rasm.On(n, rasm.Handlers{ChangeArgs: func(_ rasm.Widget, a, b float64) {
		cb := n.OnChange
		if cb == nil {
			return
		}

		switch int(a) {
		case NodeEventMove:
			x, y := n.Pos()
			cb(n, "location", [2]float64{x, y})
		case NodeEventSelect:
			cb(n, "select", b != 0)
		case NodeEventValue:
			i := int(b)
			cb(n, "value", NodeValue{Index: i, Value: InputValue(n, i)})
		case NodeEventCollapse:
			cb(n, "collapsed", b != 0)
		}
	}})
}

// Destroy clears the node’s graph-specific state.
func (n *GraphNode) Destroy() {
	n.State = State{}
}

// Layout reports zero size because the editor draws nodes in graph coordinates.
func (n *GraphNode) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	return 0, 0
}

// Placed positions the body after the output sockets and before the inputs.
func (n *GraphNode) Placed(rd *rasm.Renderer) {
	editor := rasm.As[view](n.ParentWidget())
	body := n.Body()

	if body == nil || !body.Visible() || n.Collapsed || editor == nil {
		return
	}

	s := scaleOf(editor)
	margin := n.ContentInset() * s
	top, _, _ := nodeRows(n)

	r := n.LayoutRect
	h := n.State.BodyHeight * s
	prev := rd.ViewScale

	rd.ViewScale = s
	rasm.Arrange(body, r.Xmin+margin, r.Ymin+top*s, max(0, r.W()-2*margin), h, rd)

	rd.ViewScale = prev
}

// Metadata exposes the node as an accessibility group.
func (*GraphNode) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "graphnode", A11yRole: a11y.RoleGroup}
}

// Add installs a control tree when the body is empty.
func (n *GraphNode) Add(body rasm.Widget) bool {
	return n.controls.ChildCount() == 0 && n.controls.Add(body)
}

// ChildCount includes the title, recycled socket label and optional controls.
func (n *GraphNode) ChildCount() int {
	return n.controls.ChildCount() + 2
}

// Child returns the optional body followed by the captions.
func (n *GraphNode) Child(i int) rasm.Widget {
	switch i - n.controls.ChildCount() {
	case 0:
		return &n.Label
	case 1:
		return &n.SocketLabel
	}

	return n.controls.Child(i)
}

// Body returns the optional controls between the sockets.
func (n *GraphNode) Body() *rasm.Base {
	if body := n.controls.ChildBase(0); body != nil && body.Parent() == &n.Base {
		return body
	}

	return nil
}

// SocketPos is the screen position of a node's k-th socket.
func SocketPos(editor view, node *GraphNode, input bool, k int) (x, y float32, ok bool) {
	if node == nil || node.Parent() == nil || node.Parent() != rasm.BaseOf(editor) {
		return 0, 0, false
	}

	if _, ok := node.Socket(input, k); !ok {
		return 0, 0, false
	}

	x, y = screenPoint(editor, node.SocketX(input), node.SocketY(input, k), scaleOf(editor))

	return x, y, true
}

// ScreenRect is where the editor draws a node's body, in screen pixels.
func ScreenRect(editor view, node *GraphNode) (x, y, w, h float32) {
	if node == nil || node.Parent() == nil || node.Parent() != rasm.BaseOf(editor) {
		return 0, 0, 0, 0
	}

	g := &node.State
	s := scaleOf(editor)

	x, y = screenPoint(editor, g.X, g.Y, s)

	return x, y, g.Width * s, node.GraphHeight() * s
}

// OutputPort stores the latest value and returns its synchronous publisher.
func OutputPort[T any]() (*Port, func(T)) {
	var value T

	p := &Port{value: &value}

	return p, func(v T) {
		if p.sending {
			return
		}

		value = v
		p.sending = true

		defer func() { p.sending = false }()

		for _, target := range p.targets {
			if target.source == p {
				target.pending = false
				target.receive(p)
			}
		}
	}
}

// InputPort receives the linked output's value, or fallback on disconnection.
func InputPort[T any](receive func(T), fallback T) *Port {
	p := &Port{accepts: func(value any) bool {
		_, ok := value.(*T)

		return ok
	}}

	p.receive = func(source *Port) {
		if receive == nil {
			return
		}

		if source == nil {
			receive(fallback)

			return
		}

		value, ok := source.value.(*T)
		if !ok {
			panic("graphnode: incompatible port types")
		}

		receive(*value)
	}

	return p
}

// Compatible checks direction and value types for a link.
func Compatible(out, in *Port) bool {
	if out == nil || in == nil {
		return out == in
	}

	return out.receive == nil && in.accepts != nil && in.accepts(out.value)
}

// SyncPorts rewires the graph before delivering pending changes.
func SyncPorts(prev []*Port, next map[*Port]*Port, inputs []*Port) {
	// Finish rewiring before callbacks can publish or change the graph again.
	for _, in := range prev {
		if next[in] == nil {
			in.connect(nil)
		}
	}

	for _, in := range inputs {
		in.connect(next[in])
	}

	for _, in := range slices.Concat(prev, inputs) {
		if in.pending {
			in.pending = false
			in.receive(in.source)
		}
	}
}

// Disconnect removes the input without notifying its receiver.
func Disconnect(in *Port) {
	in.connect(nil)

	in.pending = false
}

// BindSocket associates a visual socket with a data endpoint.
func BindSocket(name, typ string, port *Port) Socket {
	return Socket{Name: name, Type: typ, port: port}
}

// Ports returns the endpoints in socket order.
func Ports(sockets []Socket) []*Port {
	var ports []*Port

	for i, socket := range sockets {
		if socket.port != nil {
			if ports == nil {
				ports = make([]*Port, len(sockets))
			}

			ports[i] = socket.port
		}
	}

	return ports
}

// Inputs counts the input sockets encoded in the node items.
func Inputs(n *GraphNode) int {
	return encodedSocketCount(n, true)
}

// Outputs counts the output sockets encoded in the node items.
func Outputs(n *GraphNode) int {
	return encodedSocketCount(n, false)
}

// InputValue returns an int, a float or nil if the input has no field.
func InputValue(n *GraphNode, index int) any {
	if n == nil {
		return nil
	}

	k := 0

	for _, s := range n.Items {
		p := strings.Split(s, "|")
		if len(p) == 0 || p[0] != "i" {
			continue
		}

		if k == index {
			if len(p) < 4 || p[3] == "" {
				return nil
			}

			if p[2] == "int" {
				v, _ := strconv.Atoi(p[3])

				return v
			}

			v, _ := strconv.ParseFloat(p[3], 64)

			return v
		}

		k++
	}

	return nil
}

func scaleOf(editor view) float32 {
	return rasm.RendererOf(editor).Scale() * float32(editor.Zoom())
}

func screenPoint(editor view, x, y, scale float32) (screenX, screenY float32) {
	panX, panY := editor.Pan()
	r := editor.BaseWidget().LayoutRect

	return r.Xmin + float32(panX) + x*scale, r.Ymin + float32(panY) + y*scale
}

// sockParse parses "i|Name|type|value" or "o|Name|type".
func sockParse(s string) (Sock, bool) {
	var r Sock

	if len(s) < 2 || (s[0] != 'i' && s[0] != 'o') || s[1] != '|' {
		return r, false
	}

	r.Input = s[0] == 'i'

	var rest string

	r.Name, rest, _ = strings.Cut(s[2:], "|")
	r.Type, rest, _ = strings.Cut(rest, "|")
	r.Value, _, _ = strings.Cut(rest, "|")

	return r, true
}

// Socket is the k-th output/input of a node.
func (n *GraphNode) Socket(input bool, k int) (Sock, bool) {
	count := 0

	for i, s := range n.Items {
		so, ok := sockParse(s)
		if ok && so.Input == input {
			if count == k {
				so.Item = i

				return so, true
			}

			count++
		}
	}

	return Sock{}, false
}

// SocketCount counts encoded sockets in one direction.
func (n *GraphNode) SocketCount(input bool) int {
	count := 0

	for _, s := range n.Items {
		if so, ok := sockParse(s); ok && so.Input == input {
			count++
		}
	}

	return count
}

// An unnamed sole output shares the first body row.
func inlineOutput(node *GraphNode, outputs int) bool {
	if node.State.BodyHeight == 0 || outputs != 1 {
		return false
	}

	out, _ := node.Socket(false, 0)

	return out.Name == ""
}

// HeaderHeight returns the title height in graph units.
func (n *GraphNode) HeaderHeight() float32 {
	return max(32, n.State.TitleHeight)
}

// ContentInset returns the horizontal content inset in graph units.
func (n *GraphNode) ContentInset() float32 {
	return 12
}

// MeasureCaptions updates graph-unit caption heights and automatic width.
func (n *GraphNode) MeasureCaptions(rd *rasm.Renderer) {
	view := rd.ViewScale

	rd.ViewScale = 1

	titleWidth, titleHeight := n.Label.CaptionSize(rd)

	n.State.TitleHeight = titleHeight

	restore := n.SocketLabel.UseScale(rd)
	rowHeight := float32(28)

	if n.SocketLabel.Visible() {
		rowHeight = max(rowHeight, rd.LineHeight())
	}

	width := titleWidth + 32 + n.ContentInset()
	pad := float32(rd.Pad())

	items := n.Items
	if n.InitialWidth > 0 || !n.SocketLabel.Visible() {
		items = nil
	}

	for _, item := range items {
		socket, ok := sockParse(item)
		if !ok {
			continue
		}

		w := n.SocketLabel.Width(rd, socket.Name)
		if socket.Input && socket.Value != "" {
			w += n.SocketLabel.Width(rd, socket.Value) + 2*pad
			if socket.Name != "" {
				w += pad
			}
		}

		width = max(width, w+2*n.ContentInset())
	}

	restore()

	n.State.RowHeight = rowHeight
	if n.InitialWidth <= 0 {
		n.State.Width = max(140, scalar.Ceil(width))
	}

	rd.ViewScale = view
}

func nodeRows(n *GraphNode) (bodyTop, inputTop, bottom float32) {
	const gap, padding = 6, 10

	y := n.HeaderHeight() + padding
	body := n.State.BodyHeight

	var outputHeight, inputHeight float32

	var outputs, inputs int

	unnamedOutput := false

	for _, item := range n.Items {
		socket, ok := sockParse(item)
		if !ok {
			continue
		}

		if socket.Input {
			inputs++

			inputHeight += socket.RowHeight(n.State.RowHeight)
		} else {
			outputs++

			outputHeight += socket.RowHeight(n.State.RowHeight)

			unnamedOutput = socket.Name == ""
		}
	}

	inline := body > 0 && outputs == 1 && unnamedOutput

	if inline {
		bodyTop = y + (max(28, body)-body)/2

		y += max(28, body)
	} else {
		y += outputHeight + float32(max(0, outputs-1))*gap
	}

	if body > 0 && !inline {
		if outputs > 0 {
			y += gap
		}

		bodyTop = y

		y += body
	}

	if inputs > 0 && (outputs > 0 || body > 0) {
		y += gap
	}

	inputTop = y

	y += inputHeight + float32(max(0, inputs-1))*gap

	return bodyTop, inputTop, y + padding
}

// RowHeight returns the socket row height in graph units.
func (s Sock) RowHeight(textHeight float32) float32 {
	if s.Name == "" && s.Value == "" {
		return 28
	}

	return max(28, textHeight)
}

// GraphHeight returns the node height in graph units.
func (n *GraphNode) GraphHeight() float32 {
	if n.Collapsed {
		return n.HeaderHeight()
	}

	_, _, bottom := nodeRows(n)

	return bottom
}

// SocketY is the row center of a socket (outputs first, then inputs).
func (n *GraphNode) SocketY(input bool, k int) float32 {
	g := &n.State
	if n.Collapsed {
		return g.Y + n.HeaderHeight()*0.5
	}

	top := n.HeaderHeight() + 10
	if input {
		_, top, _ = nodeRows(n)
	} else if inlineOutput(n, n.SocketCount(false)) {
		return g.Y + top + max(28, g.BodyHeight)/2
	}

	for _, item := range n.Items {
		socket, ok := sockParse(item)
		if !ok || socket.Input != input {
			continue
		}

		row := socket.RowHeight(g.RowHeight)

		if k == 0 {
			return g.Y + top + row/2
		}

		top += row + 6
		k--
	}

	return g.Y + top
}

// SocketX returns the socket column in graph units.
func (n *GraphNode) SocketX(input bool) float32 {
	if input {
		return n.State.X
	}

	return n.State.X + n.State.Width
}

func (p *Port) connect(source *Port) {
	if p.source == source {
		return
	}

	if old := p.source; old != nil {
		old.targets = slices.DeleteFunc(slices.Clone(old.targets), func(t *Port) bool { return t == p })
	}

	p.source = source
	if source != nil {
		source.targets = append(source.targets, p)
	}

	p.pending = true
}

// SetItems replaces the encoded sockets in display order.
func (n *GraphNode) SetItems(items []string) {
	n.Stale()

	n.Items = append([]string(nil), items...)
	n.Relayout()
	n.Invalidate()
}

// Pos returns the node's graph coordinates.
func (n *GraphNode) Pos() (x, y float64) {
	if n == nil {
		return 0, 0
	}

	return float64(n.State.X), float64(n.State.Y)
}

// SetPos moves the node in graph space.
func (n *GraphNode) SetPos(x, y float64) {
	if n == nil {
		return
	}

	n.State.X, n.State.Y = float32(x), float32(y)
	n.geometryChanged()
}

// Width returns the node's width in graph units.
func (n *GraphNode) Width() float64 {
	return float64(n.State.Width)
}

// SetWidth clamps the width to at least 40 graph units.
func (n *GraphNode) SetWidth(width float64) {
	if n == nil {
		return
	}

	n.State.Width = max(40, float32(width))
	n.InitialWidth = float64(n.State.Width)
	n.geometryChanged()
}

// ColorValue returns the header background for undo.
func (n *GraphNode) ColorValue() colors.Color {
	return colors.RGBA(n.BackgroundColor)
}

// SetBackgroundColor updates the header fill without notifying listeners.
func (n *GraphNode) SetBackgroundColor(c color.NRGBA) {
	n.BackgroundColor = c
	n.Invalidate()
}

// SetValueColor sets the header fill and notifies listeners on change.
func (n *GraphNode) SetValueColor(value colors.Color) {
	c := value.NRGBA()
	if n.BackgroundColor == c {
		return
	}

	rasm.RecordUndo(n, rasm.UndoColor)

	n.BackgroundColor = c
	rasm.Changed(n)
}

// IsCollapsed reports whether the node is folded.
func (n *GraphNode) IsCollapsed() bool {
	return n.Collapsed
}

// SetCollapsed folds or opens the node, ignoring a nil receiver.
func (n *GraphNode) SetCollapsed(on bool) {
	if n != nil {
		n.UpdateStyle(&n.Collapsed, on, true)
	}
}

// IsSelected reports graph selection to the widget renderer.
func (n *GraphNode) IsSelected() bool {
	return n != nil && n.State.Selected
}

// SetSelected changes selection without changing the active node.
func (n *GraphNode) SetSelected(on bool) {
	if n == nil {
		return
	}

	n.Stale()

	n.State.Selected = on
	n.Parent().Invalidate()
}

// Active reports whether the node is active.
func (n *GraphNode) Active() bool {
	return n != nil && n.State.Active
}

// SetActive changes the active highlight independently of selection.
func (n *GraphNode) SetActive(on bool) {
	if n == nil {
		return
	}

	n.Stale()

	n.State.Active = on
	n.Parent().Invalidate()
}

// LabelValue returns the control's label.
func (n *GraphNode) LabelValue() string {
	return n.Label.String
}

func (n *GraphNode) geometryChanged() {
	n.Stale()

	if n.Parent() != nil {
		n.Parent().Invalidate()
		n.Parent().Relayout()
	}
}

func nodeClassColor(kind string) color.NRGBA {
	switch kind {
	case "input":
		return colors.ARGB(0xff83314a)
	case "output":
		return colors.ARGB(0xff3e232a)
	case "shader":
		return colors.ARGB(0xff2b652b)
	case "texture":
		return colors.ARGB(0xff79461d)
	case "color":
		return colors.ARGB(0xff6e6e23)
	case "vector":
		return colors.ARGB(0xff3c3c83)
	case "converter":
		return colors.ARGB(0xff246283)
	case "geometry":
		return colors.ARGB(0xff1d725e)
	case "attribute":
		return colors.ARGB(0xff1d2546)
	case "group":
		return colors.ARGB(0xff3b5959)
	case "filter":
		return colors.ARGB(0xff412b51)
	case "script":
		return colors.ARGB(0xff203c3c)
	case "matte":
		return colors.ARGB(0xff5a3838)
	case "distort":
		return colors.ARGB(0xff3e5a5b)
	case "layout":
		return colors.ARGB(0xff6c696f)
	}

	return colors.ARGB(0xff4f4f4f)
}

// graphNodeItems builds the socket list: outputs then inputs.
func graphNodeItems(o *GraphNode) []string {
	items := make([]string, 0, len(o.Outputs)+len(o.Inputs))
	for _, s := range o.Outputs {
		items = append(items, "o|"+s.Name+"|"+s.Type)
	}

	for _, s := range o.Inputs {
		value := ""

		if s.Value != nil {
			if s.Type == "int" {
				value = strconv.Itoa(int(*s.Value))
			} else {
				value = fmt.Sprintf("%.3f", *s.Value)
			}
		}

		items = append(items, "i|"+s.Name+"|"+s.Type+"|"+value)
	}

	return items
}

func encodedSocketCount(n *GraphNode, input bool) int {
	if n == nil {
		return 0
	}

	prefix := "o|"
	if input {
		prefix = "i|"
	}

	count := 0

	for _, s := range n.Items {
		if strings.HasPrefix(s, prefix) {
			count++
		}
	}

	return count
}
