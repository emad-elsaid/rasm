// Choice widgets: dropdown, expanded enum and color swatch; popover,
// menu button and menu bar. Faithful port of kit_widgets.c's Choices
// and Popover/MenuButton/MenuBar sections, plus the popover panel they
// open (kit_menus.c).
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"fmt"
	"strconv"
	"strings"
)

// -- shared choice helpers ---------------------------------------------

func pickerChoiceToText(n *Node) (string, bool) {
	return n.ItemText(int(n.Value)), true
}

func pickerChoiceFromText(n *Node, s string) bool {
	for i := 0; i < len(n.Items.V); i++ {
		if n.Items.V[i] == s {
			n.SetValue(float64(i))
			return true
		}
	}
	return false
}

func pickerChoiceStep(n *Node, dir int) {
	if len(n.Items.V) > 0 {
		n.SetValue(float64(ClampI(int(n.Value)-dir, 0, len(n.Items.V)-1))) // wheel up = previous
	}
}

func pickerChoiceReset(n *Node) { n.SetValue(n.Defval) }

func pickerChoiceInit(n *Node) {
	n.Flags |= NFHasMin | NFInteger
	n.Vmin = 0
}

// pickerChoiceBehaviour is the choice hooks shared by dropdown and enum.
type pickerChoiceBehaviour struct{}

func (pickerChoiceBehaviour) Init(n *Node)                    { pickerChoiceInit(n) }
func (pickerChoiceBehaviour) ToText(n *Node) (string, bool)   { return pickerChoiceToText(n) }
func (pickerChoiceBehaviour) FromText(n *Node, s string) bool { return pickerChoiceFromText(n, s) }
func (pickerChoiceBehaviour) Step(n *Node, dir int)           { pickerChoiceStep(n, dir) }
func (pickerChoiceBehaviour) Reset(n *Node)                   { pickerChoiceReset(n) }

// pickerOwnsPopup is picker_owns_popup.
func pickerOwnsPopup(n *Node) bool {
	ctx := n.Ctx()
	if ctx == nil {
		return false
	}
	for _, p := range ctx.Popups {
		if p.Parent == n {
			return true
		}
	}
	return false
}

// -- dropdown ----------------------------------------------------------

func pickerDropdownActivate(n *Node) {
	ctx := n.Ctx()
	if ctx == nil || len(n.Items.V) == 0 {
		return
	}
	items := make([]MenuItem, len(n.Items.V))
	for i := range items {
		items[i].Text = n.Items.V[i]
		items[i].Icon = n.ItemIcon(i)
		items[i].Checked = -1
		items[i].Enabled = 1
		items[i].Data = i // picked index, the menu's fallback sets it
	}
	// NF_HTML <optgroup> labels deferred with the HTML look.
	title := n.Label
	if n.Flags&NFHTML != 0 {
		title = "" // the browser select has no menu title
	}
	// the C menu copies the items and marks the current one; openMenu owns its slice
	current := n.ItemText(int(n.Value))
	if n.Flags&NFHTML != 0 {
		current = ""
	}
	openMenu(ctx, n, items, title, current, 0, 0) // no at position: placement is the menu's
}

func pickerDropdownPress(n *Node, e *InputEvent) int {
	ctx := n.Ctx()
	if pickerOwnsPopup(n) {
		ctx.ClosePopups()
	} else {
		pickerDropdownActivate(n)
	}
	return 1
}

func (rd *Renderer) pickerDropdownMeasure(n *Node) (int, int) {
	if n.Flags&NFIconOnly != 0 {
		return int(1.6 * float32(Unit())), Unit()
	}
	widest := float32(0)
	for i := range n.Items.V {
		widest = max(widest, rd.ContentWidth(n.Items.V[i], n.ItemIcon(i), false))
	}
	lw := float32(0)
	if n.Label != "" {
		lw = rd.TextWidth(n.Label, false) + rd.TextWidth(": ", false)
	}
	return int(widest + lw + 2.5*float32(Unit())), Unit()
}

func (rd *Renderer) pickerDropdownDraw(n *Node) {
	r := R(n.X, n.Y, n.W, n.H)
	st := StateOf(n)
	if pickerOwnsPopup(n) {
		st |= STSelect
	}
	var w WCol
	WidgetState(&w, &rd.Theme.Menu, st)
	rd.WidgetMenubut(&w, &r, st, n.Corners)
	i := int(n.Value)
	if n.Flags&NFIconOnly != 0 {
		rd.Icon(n.ItemIcon(i), float32(n.X)+0.6*float32(Unit()), float32(n.Y)+float32(n.H)*0.5,
			nil, AlphaOr(n, 1, 0.5), 0)
		return
	}
	s := n.ItemText(i)
	if n.Label != "" {
		s = n.Label + ": " + s
	}
	rd.TextIcon(r, s, n.ItemIcon(i), w.Text, AlignLeft, n.Enabled())
}

func pickerDropdownKey(n *Node, e *InputEvent) int {
	// NF_HTML: the browser select's arrow/Home/End keys deferred.
	if ValueKey(n, e) {
		return 1
	}
	return 0
}

// pickerDropdownBehaviour is the dropdown class.
type pickerDropdownBehaviour struct{ pickerChoiceBehaviour }

func (pickerDropdownBehaviour) ClassName() string { return "dropdown" }
func (pickerDropdownBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.pickerDropdownMeasure(n)
}
func (pickerDropdownBehaviour) Draw(rd *Renderer, n *Node)       { rd.pickerDropdownDraw(n) }
func (pickerDropdownBehaviour) Press(n *Node, e *InputEvent) int { return pickerDropdownPress(n, e) }
func (pickerDropdownBehaviour) Key(n *Node, e *InputEvent) int   { return pickerDropdownKey(n, e) }
func (pickerDropdownBehaviour) Activate(n *Node)                 { pickerDropdownActivate(n) }

// -- enum --------------------------------------------------------------

func (rd *Renderer) pickerEnumLabelW(n *Node) int {
	if n.Label != "" && n.Flags&NFVertical == 0 {
		return int(rd.TextWidth(n.Label, false)) + 2*Pad()
	}
	return 0
}

func pickerEnumLabelH(n *Node) int {
	if n.Label != "" && n.Flags&NFVertical != 0 {
		return Unit()
	}
	return 0
}

func (rd *Renderer) pickerEnumSegW(n *Node, i int) int {
	if n.Flags&NFIconOnly != 0 {
		return Unit()
	}
	return int(rd.ContentWidth(n.Items.V[i], n.ItemIcon(i), false)) + 2*Pad()
}

func (rd *Renderer) pickerEnumMeasure(n *Node) (int, int) {
	if n.Flags&NFVertical != 0 {
		widest := 0
		if n.Label != "" {
			widest = int(rd.TextWidth(n.Label, false))
		}
		for i := range n.Items.V {
			widest = max(widest, rd.pickerEnumSegW(n, i))
		}
		return widest, pickerEnumLabelH(n) + len(n.Items.V)*Unit()
	}
	w := rd.pickerEnumLabelW(n)
	for i := range n.Items.V {
		w += rd.pickerEnumSegW(n, i)
	}
	return w, Unit()
}

func (rd *Renderer) pickerEnumSegment(n *Node, i int) Rect {
	if n.Flags&NFVertical != 0 {
		return R(n.X, n.Y+pickerEnumLabelH(n)+i*Unit(), n.W, Unit())
	}
	x0 := n.X + rd.pickerEnumLabelW(n)
	sw := float32(n.X+n.W-x0) / float32(max(1, len(n.Items.V)))
	a := IRound(float32(x0) + float32(i)*sw)
	b := IRound(float32(x0) + float32(i+1)*sw)
	return R(a, n.Y, b-a, n.H)
}

func (rd *Renderer) pickerEnumSegAt(n *Node, x, y int) int {
	for i := range n.Items.V {
		if rd.pickerEnumSegment(n, i).Inside(x, y) {
			return i
		}
	}
	return -1
}

func pickerEnumMove(n *Node, e *InputEvent) int {
	hot := RendererOf(n).pickerEnumSegAt(n, e.X, e.Y)
	if hot != n.Hot {
		n.Hot = hot
		invalidate(n)
		return 1
	}
	return 0
}

func pickerEnumPress(n *Node, e *InputEvent) int {
	if i := RendererOf(n).pickerEnumSegAt(n, e.X, e.Y); i >= 0 {
		n.SetValue(float64(i))
	}
	return 1
}

func pickerEnumActivate(n *Node) { pickerChoiceStep(n, -1) }

func pickerEnumLeave(n *Node) int {
	n.Hot = -1
	return 1
}

func (rd *Renderer) pickerEnumDraw(n *Node) {
	if n.Label != "" {
		lr := R(n.X, n.Y, n.W, n.H)
		if n.Flags&NFVertical != 0 {
			lr = R(n.X, n.Y, n.W, Unit())
		} else {
			lr = R(n.X, n.Y, rd.pickerEnumLabelW(n), n.H)
		}
		c := rd.Theme.Text
		if !n.Enabled() {
			c[3] /= 2
		}
		rd.TextIn(lr, n.Label, c, AlignLeft, false)
	}
	vertical := n.Flags&NFVertical != 0
	firstC := n.Corners & (CnrTL | CnrBL)
	lastC := n.Corners & (CnrTR | CnrBR)
	if vertical {
		firstC = CnrTL | CnrTR
		lastC = CnrBL | CnrBR
	}
	last := len(n.Items.V) - 1
	for i := range n.Items.V {
		s := rd.pickerEnumSegment(n, i)
		corners := 0
		if i == 0 {
			corners |= firstC
		}
		if i == last {
			corners |= lastC
		}
		st := 0
		if !n.Enabled() {
			st |= STDisabled
		}
		if int(n.Value) == i {
			st |= STSelect
		} else if n.Hovered() && i == n.Hot {
			st |= STHover
		}
		if vertical && i != last {
			st |= STAlignDown
		}
		var w WCol
		WidgetState(&w, &rd.Theme.Radio, st)
		rd.WidgetBut(&w, s, st, corners) // widget_radiobut
		label := n.Items.V[i]
		if n.Flags&NFIconOnly != 0 {
			label = ""
		}
		align := AlignCenter
		if vertical {
			align = AlignLeft
		}
		rd.TextIcon(s, label, n.ItemIcon(i), w.Text, align, n.Enabled())
	}
}

// pickerEnumBehaviour is the enum class.
type pickerEnumBehaviour struct{ pickerChoiceBehaviour }

func (pickerEnumBehaviour) ClassName() string                         { return "enum" }
func (pickerEnumBehaviour) A11yItem(n *Node, i int, r *A11yNode) bool { return a11yEnumItem(n, i, r) }
func (pickerEnumBehaviour) A11yDo(n *Node, item, action int) int      { return a11yEnumDo(n, item, action) }
func (pickerEnumBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.pickerEnumMeasure(n)
}
func (pickerEnumBehaviour) Draw(rd *Renderer, n *Node)       { rd.pickerEnumDraw(n) }
func (pickerEnumBehaviour) Press(n *Node, e *InputEvent) int { return pickerEnumPress(n, e) }
func (pickerEnumBehaviour) Move(n *Node, e *InputEvent) int  { return pickerEnumMove(n, e) }
func (pickerEnumBehaviour) Leave(n *Node) int                { return pickerEnumLeave(n) }
func (pickerEnumBehaviour) Activate(n *Node)                 { pickerEnumActivate(n) }

// -- swatch ------------------------------------------------------------

func pickerSwatchToText(n *Node) (string, bool) {
	return fmt.Sprintf("#%02x%02x%02x%02x", IRound(n.Color[0]*255), IRound(n.Color[1]*255),
		IRound(n.Color[2]*255), IRound(n.Color[3]*255)), true
}

// ParseHex is bk_parse_hex: "#rrggbb" or "#rrggbbaa" over an alpha.
func ParseHex(s string, alpha float32) ([4]float32, bool) {
	s = strings.TrimLeft(s, " #")
	if len(s) != 6 && len(s) != 8 {
		return [4]float32{}, false
	}
	var v [4]uint32
	v[3] = uint32(IRound(alpha * 255))
	for i := 0; i < len(s)/2; i++ {
		u, err := strconv.ParseUint(s[2*i:2*i+2], 16, 8)
		if err != nil {
			return [4]float32{}, false
		}
		v[i] = uint32(u)
	}
	var out [4]float32
	for k := 0; k < 4; k++ {
		out[k] = float32(v[k]) / 255
	}
	return out, true
}

func pickerSwatchFromText(n *Node, s string) bool {
	c, ok := ParseHex(s, n.Color[3])
	if !ok {
		return false
	}
	n.SetValueColor(c)
	return true
}

func pickerSwatchReset(n *Node) {
	n.SetValueColor([4]float32{0, 0, 0, 1})
}

func pickerSwatchActivate(n *Node) {
	if ctx := n.Ctx(); ctx != nil {
		ctx.OpenPopup(newColorPicker(n), n, nil)
	}
}

func pickerSwatchPress(n *Node, e *InputEvent) int {
	if pickerOwnsPopup(n) {
		n.Ctx().ClosePopups()
	} else {
		pickerSwatchActivate(n)
	}
	return 1
}

func pickerSwatchInit(n *Node) {
	n.Color = [4]float32{1, 1, 1, 1}
	n.Flags |= NFAlpha
}

func (rd *Renderer) pickerSwatchMeasure(n *Node) (int, int) {
	lw := 0
	if n.Label != "" {
		lw = int(rd.TextWidth(n.Label, false)) + 2*Pad()
	}
	return lw + 3*Unit(), Unit()
}

func (rd *Renderer) pickerSwatchDraw(n *Node) {
	lw := 0
	if n.Label != "" {
		lw = int(rd.TextWidth(n.Label, false)) + 2*Pad()
		rd.TextIn(R(n.X, n.Y, lw, n.H), n.Label, rd.Theme.Text, AlignLeft, false)
	}
	r := R(n.X+lw, n.Y, n.W-lw, n.H)
	st := StateOf(n)
	var w WCol
	WidgetState(&w, &rd.Theme.Regular, st)
	// Blender: opaque color on the left half, color with alpha on the right
	opaque := [4]float32{n.Color[0], n.Color[1], n.Color[2], 1}
	rd.WidgetSwatch(&w, r, st, n.Corners, opaque)
	if n.Color[3] < 1 {
		rd.ClipPush(r.Xmin+r.W()/2, r.Ymin-2, r.W(), r.H()+4)
		rd.WidgetSwatch(&w, r, st, n.Corners, n.Color)
		rd.ClipPop()
	}
}

// pickerSwatchBehaviour is the swatch class.
type pickerSwatchBehaviour struct{}

func (pickerSwatchBehaviour) ClassName() string { return "swatch" }
func (pickerSwatchBehaviour) Init(n *Node)      { pickerSwatchInit(n) }
func (pickerSwatchBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.pickerSwatchMeasure(n)
}
func (pickerSwatchBehaviour) Draw(rd *Renderer, n *Node)       { rd.pickerSwatchDraw(n) }
func (pickerSwatchBehaviour) Press(n *Node, e *InputEvent) int { return pickerSwatchPress(n, e) }
func (pickerSwatchBehaviour) ToText(n *Node) (string, bool)    { return pickerSwatchToText(n) }
func (pickerSwatchBehaviour) FromText(n *Node, s string) bool  { return pickerSwatchFromText(n, s) }
func (pickerSwatchBehaviour) Reset(n *Node)                    { pickerSwatchReset(n) }
func (pickerSwatchBehaviour) Activate(n *Node)                 { pickerSwatchActivate(n) }

// -- popover panel -----------------------------------------------------

type pickerPopoverPanelData struct {
	owner, body *Node
	place       PopupPlacement
}

func (d *pickerPopoverPanelData) popupPlace() *PopupPlacement { return &d.place }

func pickerPopoverPad() int { return 2 * IRound(0.2*float32(Unit())) }

func (rd *Renderer) pickerPopoverPanelMeasure(n *Node) (int, int) {
	bw, bh := 0, 0
	if len(n.Kids) > 0 {
		bw, bh = Natural(n.Kids[0], rd)
	}
	p := pickerPopoverPad()
	return max(bw, 10*Unit()) + 2*p, bh + 2*p
}

func (rd *Renderer) pickerPopoverPanelArrange(n *Node) {
	p := pickerPopoverPad()
	if len(n.Kids) > 0 {
		Arrange(n.Kids[0], n.X+p, n.Y+p, n.W-2*p, n.H-2*p, rd)
	}
}

func pickerPopoverPanelHit(n *Node, x, y int) *Node {
	if len(n.Kids) > 0 {
		if f := Hit(n.Kids[0], x, y); f != nil {
			return f
		}
	}
	return n
}

func (rd *Renderer) pickerPopoverPanelDraw(n *Node) {
	r := R(n.X, n.Y, n.W, n.H)
	rd.WidgetMenuBack(r, CnrAll)
}

func pickerPopoverPanelFree(n *Node) {
	d, _ := n.Ext.(*pickerPopoverPanelData)
	if d != nil && d.body != nil {
		d.body.Parent = d.owner // the body belongs to its owner (already detached)
	}
	n.Ext = nil
}

var pickerPopoverPanelClass *Class

func pickerPopoverPanelNew(owner, body *Node) *Node {
	p := NewNodeOfClass(pickerPopoverPanelClass)
	d := &pickerPopoverPanelData{owner: owner, body: body}
	d.place.init()
	p.Ext = d
	p.Kids = []*Node{body}
	body.Parent = p
	return p
}

// pickerPopoverPanelBehaviour is the popover panel class.
type pickerPopoverPanelBehaviour struct{}

func (pickerPopoverPanelBehaviour) ClassName() string { return "popover_panel" }
func (pickerPopoverPanelBehaviour) Free(n *Node)      { pickerPopoverPanelFree(n) }
func (pickerPopoverPanelBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.pickerPopoverPanelMeasure(n)
}
func (pickerPopoverPanelBehaviour) Arrange(rd *Renderer, n *Node) { rd.pickerPopoverPanelArrange(n) }
func (pickerPopoverPanelBehaviour) Draw(rd *Renderer, n *Node)    { rd.pickerPopoverPanelDraw(n) }
func (pickerPopoverPanelBehaviour) Hit(n *Node, x, y int) *Node {
	return pickerPopoverPanelHit(n, x, y)
}

// -- popover -----------------------------------------------------------

func (rd *Renderer) pickerPopoverMeasure(n *Node) (int, int) {
	return max(int(rd.ContentWidth(n.Text, n.Icon, false))+2*Unit(), 2*Unit()), Unit()
}

func pickerPopoverPress(n *Node, e *InputEvent) int {
	ctx := n.Ctx()
	if ctx == nil {
		return 0
	}
	if pickerOwnsPopup(n) {
		ctx.ClosePopups()
	} else if len(n.Kids) > 0 {
		ctx.OpenPopup(pickerPopoverPanelNew(n, n.Kids[0]), n, nil)
	}
	return 1
}

func pickerPopoverHit(n *Node, x, y int) *Node { return n } // the body lives in the popup

func (rd *Renderer) pickerPopoverDrawTree(n *Node) {
	r := R(n.X, n.Y, n.W, n.H)
	if !n.Visible() || !rd.ClipVisible(r) {
		return
	}
	st := StateOf(n)
	if pickerOwnsPopup(n) {
		st |= STSelect
	}
	var w WCol
	WidgetState(&w, &rd.Theme.Menu, st)
	rd.WidgetMenubut(&w, &r, st, n.Corners)
	rd.TextIcon(r, n.Text, n.Icon, w.Text, AlignLeft, n.Enabled())
}

func pickerPopoverInit(n *Node) {
	body := NewNodeOfClass(ColumnClass())
	body.Spacing = IRound(0.2 * float32(Unit()))
	n.Add(body)
}

// pickerPopoverBehaviour is the popover class.
type pickerPopoverBehaviour struct{}

func (pickerPopoverBehaviour) ClassName() string { return "popover" }
func (pickerPopoverBehaviour) Init(n *Node)      { pickerPopoverInit(n) }
func (pickerPopoverBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.pickerPopoverMeasure(n)
}
func (pickerPopoverBehaviour) DrawTree(rd *Renderer, n *Node)   { rd.pickerPopoverDrawTree(n) }
func (pickerPopoverBehaviour) Hit(n *Node, x, y int) *Node      { return pickerPopoverHit(n, x, y) }
func (pickerPopoverBehaviour) Press(n *Node, e *InputEvent) int { return pickerPopoverPress(n, e) }

// -- menu button -------------------------------------------------------

type pickerMenuButtonData struct {
	items []MenuItem
}

func pickerMenubuttonOf(n *Node) *pickerMenuButtonData {
	if d, ok := n.Ext.(*pickerMenuButtonData); ok {
		return d
	}
	d := &pickerMenuButtonData{}
	n.Ext = d
	return d
}

// SetMenubuttonItems is BK_menubutton_set_items: a copy for the button.
func SetMenubuttonItems(n *Node, items []MenuItem) {
	if n == nil || !SameClass(n, pickerMenubuttonClass) {
		return
	}
	d := pickerMenubuttonOf(n)
	MenuSpecFree(d.items)
	d.items = MenuSpecCopy(items)
}

func pickerMenubuttonFree(n *Node) {
	if d, ok := n.Ext.(*pickerMenuButtonData); ok {
		MenuSpecFree(d.items)
	}
	n.Ext = nil
}

func pickerMenubuttonOpen(n *Node) {
	if ctx := n.Ctx(); ctx != nil {
		if d, ok := n.Ext.(*pickerMenuButtonData); ok {
			openMenu(ctx, n, d.items, "", "", 0, 0) // no at position: placement is the menu's
		}
	}
}

func pickerMenubuttonPress(n *Node, e *InputEvent) int {
	ctx := n.Ctx()
	if pickerOwnsPopup(n) {
		ctx.ClosePopups()
	} else {
		pickerMenubuttonOpen(n)
	}
	return 1
}

func pickerMenubuttonMove(n *Node, e *InputEvent) int {
	ctx := n.Ctx()
	if ctx == nil || len(ctx.Popups) == 0 || pickerOwnsPopup(n) {
		return 0
	}
	owner := ctx.Popups[0].Parent
	if owner != nil && SameClass(owner, pickerMenubuttonClass) && owner.Parent == n.Parent {
		pickerMenubuttonOpen(n)
		return 1
	}
	return 0
}

func pickerMenubuttonKey(n *Node, e *InputEvent) int {
	if KeysymIs(e.Keysym, "Return") || KeysymIs(e.Keysym, "space") {
		pickerMenubuttonOpen(n)
		return 1
	}
	return 0
}

func (rd *Renderer) pickerMenubuttonMeasure(n *Node) (int, int) {
	return int(rd.ContentWidth(n.Text, n.Icon, false) + 2*float32(Pad()) + 0.4*float32(Unit())), Unit()
}

func (rd *Renderer) pickerMenubuttonDraw(n *Node) {
	r := R(n.X, n.Y, n.W, n.H)
	open := pickerOwnsPopup(n)
	st := 0
	if open || n.Hovered() {
		st = STHover
	}
	w := rd.Theme.Pulldown
	rd.WidgetPulldownbut(&w, r, st, CnrAll)
	color := w.Text
	if open || st&STHover != 0 {
		color = w.TextSel
	}
	rd.TextIcon(r, n.Text, n.Icon, color, AlignCenter, n.Enabled())
}

// pickerMenubuttonBehaviour is the menu button class.
type pickerMenubuttonBehaviour struct{}

func (pickerMenubuttonBehaviour) ClassName() string { return "menubutton" }
func (pickerMenubuttonBehaviour) Free(n *Node)      { pickerMenubuttonFree(n) }
func (pickerMenubuttonBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.pickerMenubuttonMeasure(n)
}
func (pickerMenubuttonBehaviour) Draw(rd *Renderer, n *Node) { rd.pickerMenubuttonDraw(n) }
func (pickerMenubuttonBehaviour) Press(n *Node, e *InputEvent) int {
	return pickerMenubuttonPress(n, e)
}
func (pickerMenubuttonBehaviour) Move(n *Node, e *InputEvent) int { return pickerMenubuttonMove(n, e) }
func (pickerMenubuttonBehaviour) Key(n *Node, e *InputEvent) int  { return pickerMenubuttonKey(n, e) }

// -- menu bar ----------------------------------------------------------

func (rd *Renderer) pickerMenubarMeasure(n *Node) (int, int) {
	p := IRound(0.2 * float32(Unit()))
	w := 0
	for _, c := range n.Kids {
		cw, _ := Natural(c, rd)
		w += cw
	}
	return w + 2*p, Unit() + 2*p
}

func (rd *Renderer) pickerMenubarArrange(n *Node) {
	// menu buttons on the left, other components (weight 0) on the right
	p := IRound(0.2 * float32(Unit()))
	xl, xr := n.X+p, n.X+n.W-p
	for _, c := range n.Kids {
		if !SameClass(c, pickerMenubuttonClass) {
			continue
		}
		cw, _ := Natural(c, rd)
		Arrange(c, xl, n.Y+p, cw, Unit(), rd)
		xl += cw
	}
	for i := len(n.Kids) - 1; i >= 0; i-- {
		c := n.Kids[i]
		if SameClass(c, pickerMenubuttonClass) {
			continue
		}
		cw, _ := Natural(c, rd)
		xr -= cw
		Arrange(c, xr, n.Y+p, cw, Unit(), rd)
		xr -= IRound(0.2 * float32(Unit()))
	}
}

func (rd *Renderer) pickerMenubarDraw(n *Node) {
	rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rd.Theme.HeaderBg)
}

// pickerMenubarBehaviour is the menu bar class.
type pickerMenubarBehaviour struct{}

func (pickerMenubarBehaviour) ClassName() string { return "menubar" }
func (pickerMenubarBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.pickerMenubarMeasure(n)
}
func (pickerMenubarBehaviour) Arrange(rd *Renderer, n *Node) { rd.pickerMenubarArrange(n) }
func (pickerMenubarBehaviour) Draw(rd *Renderer, n *Node)    { rd.pickerMenubarDraw(n) }

// -- registration ------------------------------------------------------

var (
	pickerDropdownClass   *Class
	pickerEnumClass       *Class
	pickerSwatchClass     *Class
	pickerPopoverClass    *Class
	pickerMenubuttonClass *Class
	pickerMenubarClass    *Class
)

func init() {
	pickerDropdownClass = NewClass(pickerDropdownBehaviour{}, ClassMeta{
		Name: "dropdown", A11yRole: RoleComboBox, Flags: ClsInteractive | ClsValue,
		Caps: CapPopupOwner | CapPopupIndex,
	})
	RegisterClass(pickerDropdownClass)

	pickerEnumClass = NewClass(pickerEnumBehaviour{}, ClassMeta{
		Name: "enum", A11yRole: RoleRadioGroup, Flags: ClsInteractive | ClsValue,
		Caps: CapPopupOwner | CapPopupIndex,
	})
	RegisterClass(pickerEnumClass)

	pickerSwatchClass = NewClass(pickerSwatchBehaviour{}, ClassMeta{
		Name: "swatch", A11yRole: RoleColorWell, Flags: ClsInteractive | ClsValue | ClsDrags,
	})
	RegisterClass(pickerSwatchClass)

	pickerPopoverPanelClass = NewClass(pickerPopoverPanelBehaviour{}, ClassMeta{
		Name: "popover_panel", A11yRole: RoleDialog, Flags: ClsInteractive | ClsPopup,
		Caps: CapBorrowedBody,
	})
	RegisterClass(pickerPopoverPanelClass)

	pickerPopoverClass = NewClass(pickerPopoverBehaviour{}, ClassMeta{
		Name: "popover", A11yRole: RoleButton, Flags: ClsInteractive,
		Caps: CapPopupOwner,
	})
	RegisterClass(pickerPopoverClass)

	pickerMenubuttonClass = NewClass(pickerMenubuttonBehaviour{}, ClassMeta{
		Name: "menubutton", A11yRole: RoleButton, Flags: ClsInteractive,
		Caps: CapPopupOwner,
	})
	RegisterClass(pickerMenubuttonClass)

	pickerMenubarClass = NewClass(pickerMenubarBehaviour{}, ClassMeta{
		Name: "menubar", A11yRole: RoleMenuBar,
	})
	RegisterClass(pickerMenubarClass)
}

// Enum: the segments as radio buttons, and a reader picking one.
func a11yEnumItem(n *Node, i int, r *A11yNode) bool {
	if i >= len(n.Items.V) {
		return false
	}
	s := RendererOf(n).pickerEnumSegment(n, i)
	r.Role = RoleRadio
	r.Name = n.Items.V[i]
	r.Flags = A11yCheckable | A11yClickable
	if int(n.Value) == i {
		r.Flags |= A11yChecked
	}
	r.X, r.Y, r.W, r.H = float32(s.Xmin), float32(s.Ymin), float32(s.W()), float32(s.H())
	return true
}

func a11yEnumDo(n *Node, item, action int) int {
	if item < 0 || action != A11yClick {
		return 0
	}
	n.SetValue(float64(item))
	return 1
}
