// Panels: a header with collapse icon, title, widgets and drag grip,
// a collapsible body with sub-panels, drag-collapse and reorder.
// Faithful port of kit_widgets.c's panel section.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import "github.com/emad-elsaid/bui-go/gpu"

func panelIsSub(n *Node) bool {
	p := n.Parent
	return p != nil && p.Parent != nil && p.Parent.Class == panelClass &&
		p.Parent.Ext == p
}

func panelHeaderH(n *Node) int {
	return IRound(1.25 * float32(Unit())) // PNL_HEADER = UI_UNIT_Y * 1.25
}

func panelGripW(n *Node) int {
	if panelIsSub(n) {
		return 0
	}
	return IRound(1.15 * float32(Unit())) // from xmax - 1.15 units
}

var panelBodyClass *Class

func (rd *Renderer) panelBodyLayout(n *Node, place bool) (int, int) {
	p, gap := n.Padding, stackGap(n, false)
	y, w := 0, 0
	inContent := false
	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}
		cw, ch := Natural(c, rd)
		if panelIsPanel(c) {
			if inContent {
				y += p // the content's bottom margin
				inContent = false
			}
			if place {
				Arrange(c, n.X, n.Y+y, n.W, ch, rd)
			}
			w = max(w, cw)
			y += ch
		} else {
			if inContent {
				y += gap // the gap between rows
			} else {
				y += p // the top margin
			}
			inContent = true
			if place {
				Arrange(c, n.X+p, n.Y+y, n.W-2*p, ch, rd)
			}
			w = max(w, cw+2*p)
			y += ch
		}
	}
	if inContent {
		y += p
	}
	return w, y
}

func (rd *Renderer) panelBodyMeasure(n *Node) (int, int) { return rd.panelBodyLayout(n, false) }
func (rd *Renderer) panelBodyArrange(n *Node)            { rd.panelBodyLayout(n, true) }

func panelInit(n *Node) {
	body := NewNodeOfClass(panelBodyClass)
	body.Padding = IRound(0.4 * float32(Unit())) // style->panelspace: 8 px
	n.Ext = body
	n.Add(body)
	n.Value = 1 // open
}

func (rd *Renderer) panelMeasure(n *Node) (int, int) {
	body := PanelBody(n)
	bw, bh := Natural(body, rd)
	hw := int(rd.TextWidth(n.Text, false)) + 3*Unit()
	for _, c := range n.Kids {
		if c != body {
			w, _ := Natural(c, rd)
			hw += w
		}
	}
	open := float32(0)
	if n.Flags&NFCollapsed == 0 {
		open = 1
	}
	if ctx := n.Ctx(); ctx != nil && ctx.AnimRunning(n) {
		t := n.Anim // smoothstep, like Blender's panel animation
		open = t * t * (3 - 2*t)
	}
	return max(bw, hw), panelHeaderH(n) + int(float32(bh)*open+0.5)
}

func PanelBody(n *Node) *Node {
	if b, ok := n.Ext.(*Node); ok {
		return b
	}
	return nil
}

// panelHeaderWidgetsW is draw_header's width (Blender's labelofs).
func (rd *Renderer) panelHeaderWidgetsW(n *Node) float32 {
	w := float32(0)
	count := 0
	for _, c := range n.Kids {
		if c != PanelBody(n) {
			cw, _ := Natural(c, rd)
			w += float32(cw)
			if count > 0 {
				w += 0.4 * float32(Unit()) // buttonspacex between items
			}
			count++
		}
	}
	return w
}

func (rd *Renderer) panelTitleX(n *Node) float32 {
	// xmin (+0.7 units for sub-panels) + labelofs + 1.1 units
	sub := float32(0)
	if panelIsSub(n) {
		sub = 0.7
	}
	return float32(n.X) + sub*float32(Unit()) + 1.1*float32(Unit()) + rd.panelHeaderWidgetsW(n)
}

func (rd *Renderer) panelArrange(n *Node) {
	hh := panelHeaderH(n)
	hx := float32(n.X) + 1.0*float32(Unit())
	if panelIsSub(n) {
		hx += 0.7 * float32(Unit())
	}
	for _, c := range n.Kids {
		if c == PanelBody(n) {
			continue
		}
		w, _ := Natural(c, rd)
		Arrange(c, int(hx), n.Y+(hh-Unit())/2, w, Unit(), rd)
		hx += float32(w) + 0.4*float32(Unit())
	}
	body := PanelBody(n)
	animating := false
	if ctx := n.Ctx(); ctx != nil {
		animating = ctx.AnimRunning(n)
	}
	if n.Flags&NFCollapsed != 0 && !animating {
		body.Flags &^= NFVisible
	} else {
		body.Flags |= NFVisible
	}
	_, bh := Natural(body, rd)
	Arrange(body, n.X, n.Y+hh, n.W, bh, rd) // clipped while animating
	n.Value = Btof(n.Flags&NFCollapsed == 0)
}

func panelHit(n *Node, x, y int) *Node {
	if y < n.Y+panelHeaderH(n) {
		for i := len(n.Kids) - 1; i >= 0; i-- {
			if n.Kids[i] == PanelBody(n) {
				continue
			}
			if f := Hit(n.Kids[i], x, y); f != nil {
				return f
			}
		}
		return n
	}
	return Hit(PanelBody(n), x, y)
}

func panelYInHeader(n *Node, y int) bool { return y < n.Y+panelHeaderH(n) }

func panelOnGrip(n *Node, x, y int) bool {
	gw := panelGripW(n)
	return gw != 0 && x >= n.X+n.W-gw && y < n.Y+panelHeaderH(n)
}

// panelIconY is the header icon center: y + hh/2.
func panelIconY(n *Node) float32 {
	return float32(n.Y) + float32(panelHeaderH(n))*0.5
}

func panelCursorAt(n *Node, x, y int) int {
	if panelOnGrip(n, x, y) {
		return CursorMove
	}
	return CursorDefault
}

func panelSetOpen(n *Node, open bool) {
	if open == (n.Flags&NFCollapsed == 0) {
		return
	}
	ctx := n.Ctx()
	if ctx != nil && !ctx.AnimRunning(n) {
		if open {
			n.Anim = 0 // animate from the current state
		} else {
			n.Anim = 1
		}
	}
	if open {
		n.Flags &^= NFCollapsed
	} else {
		n.Flags |= NFCollapsed
	}
	n.Value = Btof(open)
	if ctx != nil {
		ctx.AnimBegin(n)
	}
	Relayout(n)
	Emit(n, EvChange, nil, Btof(open), 0)
}

func panelIndex(n *Node) int {
	if n.Parent == nil {
		return -1
	}
	for i, c := range n.Parent.Kids {
		if c == n {
			return i
		}
	}
	return -1
}

func panelUsePin(n *Node) bool {
	return !panelIsSub(n) && SidebarTabsVisible != nil && SidebarTabsVisible(n.Parent)
}

func panelOnPin(n *Node, x, y int) bool {
	uu := float32(Unit())
	return panelUsePin(n) && n.Flags&NFPinned != 0 && y < n.Y+panelHeaderH(n) &&
		x >= n.X+n.W-int(2.2*uu) && x < n.X+n.W-int(1.2*uu)
}

func panelTogglePin(n *Node) {
	n.Flags ^= NFPinned
	Relayout(n.Parent)
	Invalidate(n.Parent)
	Emit(n, EvToggle, nil, -1, Btof(n.Flags&NFPinned != 0))
}

func panelPress(n *Node, e *InputEvent) int {
	ctx := n.Ctx()
	if panelUsePin(n) && panelYInHeader(n, e.Y) && (e.Mods&Shift != 0 || panelOnPin(n, e.X, e.Y)) {
		n.DragMode = 0 // first: the toggle's handler may free the panel
		panelTogglePin(n)
		return 1
	}
	n.DragMode = 0
	if panelOnGrip(n, e.X, e.Y) {
		n.DragMode = 1
	}
	if n.DragMode != 0 {
		n.DragOrig = float64(panelIndex(n)) // where it was, for EvMove
		return 1
	}
	if e.Mods&Ctrl != 0 && n.Parent != nil { // Ctrl+click: collapse all others
		for _, s := range n.Parent.Kids {
			if panelIsPanel(s) {
				panelSetOpen(s, s == n)
			}
		}
		return 1
	}
	panelSetOpen(n, n.Flags&NFCollapsed != 0)
	if ctx != nil {
		ctx.StartDragToggle(DragGroupPanel, int(n.Value))
	}
	return 1
}

func panelDrag(n *Node, e *InputEvent) int {
	p := n.Parent
	if n.DragMode != 1 || p == nil {
		return 0
	}
	// reorder among sibling panels by pointer position
	self, lastPanel, before := -1, -1, -1
	for i, s := range p.Kids {
		if s == n {
			self = i
			continue
		}
		if !panelIsPanel(s) || !s.Visible() {
			continue // only the panels shown take part
		}
		lastPanel = i
		if before < 0 && e.Y < s.Y+s.H/2 {
			before = i
		}
	}
	if self < 0 || lastPanel < 0 {
		return 0
	}
	target := lastPanel + 1
	if before >= 0 {
		target = before
	}
	if target > self {
		target--
	}
	if target == self {
		return 0
	}
	n2 := p.Kids[self]
	copy(p.Kids[self:], p.Kids[self+1:])
	copy(p.Kids[target+1:], p.Kids[target:])
	p.Kids[target] = n2
	Relayout(n)
	return 1
}

func panelRelease(n *Node, e *InputEvent) int {
	moved := n.DragMode == 1
	n.DragMode = 0 // first: the move's handler may free the panel
	if moved {
		from, to := int(n.DragOrig), panelIndex(n)
		if from >= 0 && to >= 0 && from != to {
			Emit(n, EvMove, nil, float64(from), float64(to)) // instanced panels reorder their data
		}
	}
	return 1
}

func panelKey(n *Node, e *InputEvent) int {
	if KeysymIs(e.Keysym, "Return") || KeysymIs(e.Keysym, "KP_Enter") ||
		KeysymIs(e.Keysym, "space") || (KeysymIs(e.Keysym, "a") && e.Mods&Ctrl == 0) {
		panelSetOpen(n, n.Flags&NFCollapsed != 0) // Blender: A over a header toggles it
		return 1
	}
	return 0
}

func (rd *Renderer) panelDraw(n *Node) {
	hh := panelHeaderH(n)
	uu := float32(Unit())
	sub := panelIsSub(n)
	open := n.Flags&NFCollapsed == 0
	rad := rd.Theme.PanelRoundness * 0.5 * uu

	// backdrop: the body (open), then the header for top-level panels
	if open {
		pad := float32(0)
		if sub {
			pad = 0.1 * uu // sub-panels: inset by 0.1 units
		}
		col := rd.Theme.PanelBack
		if sub {
			col = rd.Theme.PanelSubBack
		}
		rd.RoundBox(float32(n.X)+pad, float32(n.Y+hh), float32(n.W)-2*pad, float32(n.H-hh)-pad, rad,
			CnrBL|CnrBR, RGBA(col))
	}
	if !sub {
		corners := CnrAll
		if open {
			corners = CnrTL | CnrTR
		}
		rd.RoundBox(float32(n.X), float32(n.Y), float32(n.W), float32(hh), rad, corners,
			RGBA(rd.Theme.PanelHeader))
	}

	// header widgets: collapse icon, title, drag grip
	wx := float32(n.X)
	if sub {
		wx += 0.7 * uu
	}
	alpha := float32(0.8)
	if float32(n.W) < 4*uu { // dim as its space shrinks to nothing
		alpha *= max((float32(n.W)-uu)/(3*uu), 0)
	}
	isz := float32(IconSize())
	icy := float32(n.Y+hh) - float32(hh)*0.17 - isz*0.5
	if open {
		icy = float32(n.Y+hh) - float32(hh)*0.14 - isz*0.5
	}
	arrow := "RIGHTARROW"
	if open {
		arrow = "DOWNARROW_HLT"
	}
	rd.Icon(IconsLookup(arrow), wx+float32(hh)*0.2+isz*0.5, icy, &rd.Theme.Text, alpha, 0)
	tx := rd.panelTitleX(n)
	if n.Icon != 0 {
		rd.Icon(n.Icon, tx+isz*0.5, panelIconY(n), nil, 1, 0)
		tx += isz + 0.25*uu
	}
	// title: panel-title shadow for panels, widget style for sub-panels;
	// its rect reaches 2 px below the header
	end := float32(n.X + n.W)
	if !sub {
		end -= uu
	}
	tr := R(int(tx)-Pad(), n.Y, int(end)-int(tx)+Pad(), hh+2)
	old := rd.Shadow
	if sub {
		rd.Shadow = 1
	} else {
		rd.Shadow = 3
	}
	rd.TextIn(tr, n.Text, rd.Theme.Text, AlignLeft, false)
	rd.Shadow = old
	if n.Flags&NFPinned != 0 && panelUsePin(n) {
		// the pin icon: xmax - 2.2 units
		rd.Icon(IconsLookup("PINNED"), float32(n.X+n.W)-2.2*uu+isz*0.5,
			panelIconY(n), &rd.Theme.Text, 1, 0)
	}
	if !sub {
		// the grip: x = xmax - 1.15 units, alpha 0.5, the title color
		ga := float32(0.5)
		if float32(n.W) < 5*uu {
			ga *= max((float32(n.W)-uu)/(4*uu), 0)
		}
		rd.Icon(IconsLookup("GRIP"), float32(n.X+n.W)-1.15*uu+isz*0.5,
			panelIconY(n), &rd.Theme.Text, ga, 0)
		// panel_draw_border: the outline around the panel
		c := RGBA(rd.Theme.PanelOutline)
		if c[3] > 0 {
			bh := float32(n.H)
			if !open {
				bh = float32(hh)
			}
			rd.R.WidgetBase(&gpu.WidgetBase{
				Rect: [4]float32{float32(n.X), float32(n.Y), float32(n.W), bh},
				Rad:  rad, Radi: rad - 1, Corners: CnrAll,
				Outline: c, Pixelsize: 1,
			})
		}
	}
}

func (rd *Renderer) panelDrawTree(n *Node) {
	if !n.Visible() {
		return
	}
	r := R(n.X-3, n.Y-3, n.W+6, n.H+6)
	if !rd.ClipVisible(r) {
		return
	}
	rd.panelDraw(n)
	rd.ClipPush(n.X, n.Y, n.W, n.H) // the body slides under the panel edge
	for _, c := range n.Kids {
		DrawTree(c, rd)
	}
	rd.ClipPop()
}

// panelBodyBehaviour is the panel body: a column with the panel spacing.
type panelBodyBehaviour struct{}

func (panelBodyBehaviour) ClassName() string { return "column" }
func (panelBodyBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.panelBodyMeasure(n)
}
func (panelBodyBehaviour) Arrange(rd *Renderer, n *Node) { rd.panelBodyArrange(n) }

// panelBehaviour is the panel class.
type panelBehaviour struct{}

func (panelBehaviour) ClassName() string { return "panel" }
func (panelBehaviour) A11yDo(n *Node, item, action int) int {
	return a11yPanelDo(n, item, action)
}
func (panelBehaviour) Init(n *Node) { panelInit(n) }
func (panelBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.panelMeasure(n)
}
func (panelBehaviour) Arrange(rd *Renderer, n *Node) { rd.panelArrange(n) }
func (panelBehaviour) Draw(rd *Renderer, n *Node)    { rd.panelDraw(n) }
func (panelBehaviour) DrawTree(rd *Renderer, n *Node) {
	rd.panelDrawTree(n)
}
func (panelBehaviour) Hit(n *Node, x, y int) *Node { return panelHit(n, x, y) }
func (panelBehaviour) Press(n *Node, e *InputEvent) int {
	return panelPress(n, e)
}
func (panelBehaviour) Drag(n *Node, e *InputEvent) int {
	return panelDrag(n, e)
}
func (panelBehaviour) Release(n *Node, e *InputEvent) int {
	return panelRelease(n, e)
}
func (panelBehaviour) Key(n *Node, e *InputEvent) int { return panelKey(n, e) }
func (panelBehaviour) CursorAt(n *Node, x, y int) int {
	return panelCursorAt(n, x, y)
}

func init() {
	// the panel body is built by pointer only; C keeps it out of g_classes
	panelBodyClass = NewClass(panelBodyBehaviour{}, ClassMeta{Name: "column"}) // a column by design
	panelClass = NewClass(panelBehaviour{}, ClassMeta{
		Name: "panel", A11yRole: RoleGroup, Flags: ClsInteractive | ClsDrags | ClsCollapsible,
		DragGroup: DragGroupPanel,
	})
	RegisterClass(panelClass)
}

var panelClass *Class

func panelIsPanel(n *Node) bool { return n != nil && n.Class == panelClass }
