// Choice widgets: dropdown, expanded enum and color swatch; popover,
// menu button and menu bar. Faithful port of kit_widgets.c's Choices
// and Popover/MenuButton/MenuBar sections. The popover panel they open
// (kit_menus.c) is an internal kernel popup class.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package picker

import (
	"fmt"

	"github.com/emad-elsaid/bui-go/kit"
)

// -- shared choice helpers ---------------------------------------------

func pickerChoiceToText(n *kit.Node) (string, bool) {
	return n.ItemText(int(n.Value)), true
}

func pickerChoiceFromText(n *kit.Node, s string) bool {
	for i := 0; i < len(n.Items.V); i++ {
		if n.Items.V[i] == s {
			n.SetValue(float64(i))
			return true
		}
	}
	return false
}

func pickerChoiceStep(n *kit.Node, dir int) {
	if len(n.Items.V) > 0 {
		n.SetValue(float64(kit.ClampI(int(n.Value)-dir, 0, len(n.Items.V)-1))) // wheel up = previous
	}
}

func pickerChoiceReset(n *kit.Node) { n.SetValue(n.Defval) }

func pickerChoiceInit(n *kit.Node) {
	n.Flags |= kit.NFHasMin | kit.NFInteger
	n.Vmin = 0
}

// pickerChoiceBehaviour is the choice hooks shared by dropdown and enum.
type pickerChoiceBehaviour struct{}

func (pickerChoiceBehaviour) Init(n *kit.Node)                    { pickerChoiceInit(n) }
func (pickerChoiceBehaviour) ToText(n *kit.Node) (string, bool)   { return pickerChoiceToText(n) }
func (pickerChoiceBehaviour) FromText(n *kit.Node, s string) bool { return pickerChoiceFromText(n, s) }
func (pickerChoiceBehaviour) Step(n *kit.Node, dir int)           { pickerChoiceStep(n, dir) }
func (pickerChoiceBehaviour) Reset(n *kit.Node)                   { pickerChoiceReset(n) }

// pickerOwnsPopup is picker_owns_popup.
func pickerOwnsPopup(n *kit.Node) bool {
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

func pickerDropdownActivate(n *kit.Node) {
	ctx := n.Ctx()
	if ctx == nil || len(n.Items.V) == 0 {
		return
	}
	items := make([]kit.MenuItem, len(n.Items.V))
	for i := range items {
		items[i].Text = n.Items.V[i]
		items[i].Icon = n.ItemIcon(i)
		items[i].Checked = -1
		items[i].Enabled = 1
		items[i].Data = i // picked index, the menu's fallback sets it
	}
	// NF_HTML <optgroup> labels deferred with the HTML look.
	title := n.Label
	if n.Flags&kit.NFHTML != 0 {
		title = "" // the browser select has no menu title
	}
	// the C menu copies the items and marks the current one; OpenMenu owns its slice
	current := n.ItemText(int(n.Value))
	if n.Flags&kit.NFHTML != 0 {
		current = ""
	}
	if kit.ContextMenuOpener != nil {
		kit.ContextMenuOpener(ctx, n, items, title, current, 0, 0) // no at position: placement is the menu's
	}
}

func pickerDropdownPress(n *kit.Node, e *kit.InputEvent) int {
	ctx := n.Ctx()
	if pickerOwnsPopup(n) {
		ctx.ClosePopups()
	} else {
		pickerDropdownActivate(n)
	}
	return 1
}

func pickerDropdownMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	if n.Flags&kit.NFIconOnly != 0 {
		return int(1.6 * float32(kit.Unit())), kit.Unit()
	}
	widest := float32(0)
	for i := range n.Items.V {
		widest = max(widest, rd.ContentWidth(n.Items.V[i], n.ItemIcon(i), false))
	}
	lw := float32(0)
	if n.Label != "" {
		lw = rd.TextWidth(n.Label, false) + rd.TextWidth(": ", false)
	}
	return int(widest + lw + 2.5*float32(kit.Unit())), kit.Unit()
}

func pickerDropdownDraw(rd *kit.Renderer, n *kit.Node) {
	r := kit.R(n.X, n.Y, n.W, n.H)
	st := kit.StateOf(n)
	if pickerOwnsPopup(n) {
		st |= kit.STSelect
	}
	var w kit.WCol
	kit.WidgetState(&w, &rd.Theme.Menu, st)
	rd.WidgetMenubut(&w, &r, st, n.Corners)
	i := int(n.Value)
	if n.Flags&kit.NFIconOnly != 0 {
		rd.Icon(n.ItemIcon(i), float32(n.X)+0.6*float32(kit.Unit()), float32(n.Y)+float32(n.H)*0.5,
			nil, kit.AlphaOr(n, 1, 0.5), 0)
		return
	}
	s := n.ItemText(i)
	if n.Label != "" {
		s = n.Label + ": " + s
	}
	rd.TextIcon(r, s, n.ItemIcon(i), w.Text, kit.AlignLeft, n.Enabled())
}

func pickerDropdownKey(n *kit.Node, e *kit.InputEvent) int {
	// NF_HTML: the browser select's arrow/Home/End keys deferred.
	if kit.ValueKey(n, e) {
		return 1
	}
	return 0
}

// pickerDropdownBehaviour is the dropdown class.
type pickerDropdownBehaviour struct{ pickerChoiceBehaviour }

func (pickerDropdownBehaviour) ClassName() string { return "dropdown" }
func (pickerDropdownBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return pickerDropdownMeasure(rd, n)
}
func (pickerDropdownBehaviour) Draw(rd *kit.Renderer, n *kit.Node) { pickerDropdownDraw(rd, n) }
func (pickerDropdownBehaviour) Press(n *kit.Node, e *kit.InputEvent) int {
	return pickerDropdownPress(n, e)
}
func (pickerDropdownBehaviour) Key(n *kit.Node, e *kit.InputEvent) int {
	return pickerDropdownKey(n, e)
}
func (pickerDropdownBehaviour) Activate(n *kit.Node) { pickerDropdownActivate(n) }

// -- enum --------------------------------------------------------------

func pickerEnumLabelW(rd *kit.Renderer, n *kit.Node) int {
	if n.Label != "" && n.Flags&kit.NFVertical == 0 {
		return int(rd.TextWidth(n.Label, false)) + 2*kit.Pad()
	}
	return 0
}

func pickerEnumLabelH(n *kit.Node) int {
	if n.Label != "" && n.Flags&kit.NFVertical != 0 {
		return kit.Unit()
	}
	return 0
}

func pickerEnumSegW(rd *kit.Renderer, n *kit.Node, i int) int {
	if n.Flags&kit.NFIconOnly != 0 {
		return kit.Unit()
	}
	return int(rd.ContentWidth(n.Items.V[i], n.ItemIcon(i), false)) + 2*kit.Pad()
}

func pickerEnumMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	if n.Flags&kit.NFVertical != 0 {
		widest := 0
		if n.Label != "" {
			widest = int(rd.TextWidth(n.Label, false))
		}
		for i := range n.Items.V {
			widest = max(widest, pickerEnumSegW(rd, n, i))
		}
		return widest, pickerEnumLabelH(n) + len(n.Items.V)*kit.Unit()
	}
	w := pickerEnumLabelW(rd, n)
	for i := range n.Items.V {
		w += pickerEnumSegW(rd, n, i)
	}
	return w, kit.Unit()
}

func pickerEnumSegment(rd *kit.Renderer, n *kit.Node, i int) kit.Rect {
	if n.Flags&kit.NFVertical != 0 {
		return kit.R(n.X, n.Y+pickerEnumLabelH(n)+i*kit.Unit(), n.W, kit.Unit())
	}
	x0 := n.X + pickerEnumLabelW(rd, n)
	sw := float32(n.X+n.W-x0) / float32(max(1, len(n.Items.V)))
	a := kit.IRound(float32(x0) + float32(i)*sw)
	b := kit.IRound(float32(x0) + float32(i+1)*sw)
	return kit.R(a, n.Y, b-a, n.H)
}

func pickerEnumSegAt(rd *kit.Renderer, n *kit.Node, x, y int) int {
	for i := range n.Items.V {
		if pickerEnumSegment(rd, n, i).Inside(x, y) {
			return i
		}
	}
	return -1
}

func pickerEnumMove(n *kit.Node, e *kit.InputEvent) int {
	hot := pickerEnumSegAt(kit.RendererOf(n), n, e.X, e.Y)
	if hot != n.Hot {
		n.Hot = hot
		kit.Invalidate(n)
		return 1
	}
	return 0
}

func pickerEnumPress(n *kit.Node, e *kit.InputEvent) int {
	if i := pickerEnumSegAt(kit.RendererOf(n), n, e.X, e.Y); i >= 0 {
		n.SetValue(float64(i))
	}
	return 1
}

func pickerEnumActivate(n *kit.Node) { pickerChoiceStep(n, -1) }

func pickerEnumLeave(n *kit.Node) int {
	n.Hot = -1
	return 1
}

func pickerEnumDraw(rd *kit.Renderer, n *kit.Node) {
	if n.Label != "" {
		lr := kit.R(n.X, n.Y, n.W, n.H)
		if n.Flags&kit.NFVertical != 0 {
			lr = kit.R(n.X, n.Y, n.W, kit.Unit())
		} else {
			lr = kit.R(n.X, n.Y, pickerEnumLabelW(rd, n), n.H)
		}
		c := rd.Theme.Text
		if !n.Enabled() {
			c[3] /= 2
		}
		rd.TextIn(lr, n.Label, c, kit.AlignLeft, false)
	}
	vertical := n.Flags&kit.NFVertical != 0
	firstC := n.Corners & (kit.CnrTL | kit.CnrBL)
	lastC := n.Corners & (kit.CnrTR | kit.CnrBR)
	if vertical {
		firstC = kit.CnrTL | kit.CnrTR
		lastC = kit.CnrBL | kit.CnrBR
	}
	last := len(n.Items.V) - 1
	for i := range n.Items.V {
		s := pickerEnumSegment(rd, n, i)
		corners := 0
		if i == 0 {
			corners |= firstC
		}
		if i == last {
			corners |= lastC
		}
		st := 0
		if !n.Enabled() {
			st |= kit.STDisabled
		}
		if int(n.Value) == i {
			st |= kit.STSelect
		} else if n.Hovered() && i == n.Hot {
			st |= kit.STHover
		}
		if vertical && i != last {
			st |= kit.STAlignDown
		}
		var w kit.WCol
		kit.WidgetState(&w, &rd.Theme.Radio, st)
		rd.WidgetBut(&w, s, st, corners) // widget_radiobut
		label := n.Items.V[i]
		if n.Flags&kit.NFIconOnly != 0 {
			label = ""
		}
		align := kit.AlignCenter
		if vertical {
			align = kit.AlignLeft
		}
		rd.TextIcon(s, label, n.ItemIcon(i), w.Text, align, n.Enabled())
	}
}

// pickerEnumBehaviour is the enum class.
type pickerEnumBehaviour struct{ pickerChoiceBehaviour }

func (pickerEnumBehaviour) ClassName() string { return "enum" }
func (pickerEnumBehaviour) A11yItem(n *kit.Node, i int, r *kit.A11yNode) bool {
	return a11yEnumItem(n, i, r)
}
func (pickerEnumBehaviour) A11yDo(n *kit.Node, item, action int) int {
	return a11yEnumDo(n, item, action)
}
func (pickerEnumBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return pickerEnumMeasure(rd, n)
}
func (pickerEnumBehaviour) Draw(rd *kit.Renderer, n *kit.Node)       { pickerEnumDraw(rd, n) }
func (pickerEnumBehaviour) Press(n *kit.Node, e *kit.InputEvent) int { return pickerEnumPress(n, e) }
func (pickerEnumBehaviour) Move(n *kit.Node, e *kit.InputEvent) int  { return pickerEnumMove(n, e) }
func (pickerEnumBehaviour) Leave(n *kit.Node) int                    { return pickerEnumLeave(n) }
func (pickerEnumBehaviour) Activate(n *kit.Node)                     { pickerEnumActivate(n) }

// -- swatch ------------------------------------------------------------

func pickerSwatchToText(n *kit.Node) (string, bool) {
	return fmt.Sprintf("#%02x%02x%02x%02x", kit.IRound(n.Color[0]*255), kit.IRound(n.Color[1]*255),
		kit.IRound(n.Color[2]*255), kit.IRound(n.Color[3]*255)), true
}

func pickerSwatchFromText(n *kit.Node, s string) bool {
	c, ok := kit.ParseHex(s, n.Color[3])
	if !ok {
		return false
	}
	n.SetValueColor(c)
	return true
}

func pickerSwatchReset(n *kit.Node) {
	n.SetValueColor([4]float32{0, 0, 0, 1})
}

func pickerSwatchActivate(n *kit.Node) {
	if ctx := n.Ctx(); ctx != nil && kit.ColorPickerOpener != nil {
		ctx.OpenPopup(kit.ColorPickerOpener(n), n, nil)
	}
}

func pickerSwatchPress(n *kit.Node, e *kit.InputEvent) int {
	if pickerOwnsPopup(n) {
		n.Ctx().ClosePopups()
	} else {
		pickerSwatchActivate(n)
	}
	return 1
}

func pickerSwatchInit(n *kit.Node) {
	n.Color = [4]float32{1, 1, 1, 1}
	n.Flags |= kit.NFAlpha
}

func pickerSwatchMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	lw := 0
	if n.Label != "" {
		lw = int(rd.TextWidth(n.Label, false)) + 2*kit.Pad()
	}
	return lw + 3*kit.Unit(), kit.Unit()
}

func pickerSwatchDraw(rd *kit.Renderer, n *kit.Node) {
	lw := 0
	if n.Label != "" {
		lw = int(rd.TextWidth(n.Label, false)) + 2*kit.Pad()
		rd.TextIn(kit.R(n.X, n.Y, lw, n.H), n.Label, rd.Theme.Text, kit.AlignLeft, false)
	}
	r := kit.R(n.X+lw, n.Y, n.W-lw, n.H)
	st := kit.StateOf(n)
	var w kit.WCol
	kit.WidgetState(&w, &rd.Theme.Regular, st)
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
func (pickerSwatchBehaviour) Init(n *kit.Node)  { pickerSwatchInit(n) }
func (pickerSwatchBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return pickerSwatchMeasure(rd, n)
}
func (pickerSwatchBehaviour) Draw(rd *kit.Renderer, n *kit.Node) { pickerSwatchDraw(rd, n) }
func (pickerSwatchBehaviour) Press(n *kit.Node, e *kit.InputEvent) int {
	return pickerSwatchPress(n, e)
}
func (pickerSwatchBehaviour) ToText(n *kit.Node) (string, bool)   { return pickerSwatchToText(n) }
func (pickerSwatchBehaviour) FromText(n *kit.Node, s string) bool { return pickerSwatchFromText(n, s) }
func (pickerSwatchBehaviour) Reset(n *kit.Node)                   { pickerSwatchReset(n) }
func (pickerSwatchBehaviour) Activate(n *kit.Node)                { pickerSwatchActivate(n) }

// -- popover -----------------------------------------------------------

func pickerPopoverMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return max(int(rd.ContentWidth(n.Text, n.Icon, false))+2*kit.Unit(), 2*kit.Unit()), kit.Unit()
}

func pickerPopoverPress(n *kit.Node, e *kit.InputEvent) int {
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

func pickerPopoverHit(n *kit.Node, x, y int) *kit.Node { return n } // the body lives in the popup

func pickerPopoverDrawTree(rd *kit.Renderer, n *kit.Node) {
	r := kit.R(n.X, n.Y, n.W, n.H)
	if !n.Visible() || !rd.ClipVisible(r) {
		return
	}
	st := kit.StateOf(n)
	if pickerOwnsPopup(n) {
		st |= kit.STSelect
	}
	var w kit.WCol
	kit.WidgetState(&w, &rd.Theme.Menu, st)
	rd.WidgetMenubut(&w, &r, st, n.Corners)
	rd.TextIcon(r, n.Text, n.Icon, w.Text, kit.AlignLeft, n.Enabled())
}

func pickerPopoverInit(n *kit.Node) {
	body := kit.NewNodeOfClass(kit.ColumnClass())
	body.Spacing = kit.IRound(0.2 * float32(kit.Unit()))
	n.Add(body)
}

// pickerPopoverBehaviour is the popover class.
type pickerPopoverBehaviour struct{}

func (pickerPopoverBehaviour) ClassName() string { return "popover" }
func (pickerPopoverBehaviour) Init(n *kit.Node)  { pickerPopoverInit(n) }
func (pickerPopoverBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return pickerPopoverMeasure(rd, n)
}
func (pickerPopoverBehaviour) DrawTree(rd *kit.Renderer, n *kit.Node) { pickerPopoverDrawTree(rd, n) }
func (pickerPopoverBehaviour) Hit(n *kit.Node, x, y int) *kit.Node    { return pickerPopoverHit(n, x, y) }
func (pickerPopoverBehaviour) Press(n *kit.Node, e *kit.InputEvent) int {
	return pickerPopoverPress(n, e)
}

// -- menu button -------------------------------------------------------

type pickerMenuButtonData struct {
	items []kit.MenuItem
}

func pickerMenubuttonOf(n *kit.Node) *pickerMenuButtonData {
	if d, ok := n.Ext.(*pickerMenuButtonData); ok {
		return d
	}
	d := &pickerMenuButtonData{}
	n.Ext = d
	return d
}

// SetMenubuttonItems is BK_menubutton_set_items: a copy for the button.
func SetMenubuttonItems(n *kit.Node, items []kit.MenuItem) {
	kit.SetMenuItems(n, items)
}

func pickerMenubuttonSetItems(n *kit.Node, items []kit.MenuItem) {
	d := pickerMenubuttonOf(n)
	kit.MenuSpecFree(d.items)
	d.items = kit.MenuSpecCopy(items)
}

func pickerMenubuttonFree(n *kit.Node) {
	if d, ok := n.Ext.(*pickerMenuButtonData); ok {
		kit.MenuSpecFree(d.items)
	}
	n.Ext = nil
}

func pickerMenubuttonOpen(n *kit.Node) {
	if ctx := n.Ctx(); ctx != nil {
		if d, ok := n.Ext.(*pickerMenuButtonData); ok {
			if kit.ContextMenuOpener != nil {
				kit.ContextMenuOpener(ctx, n, d.items, "", "", 0, 0) // no at position: placement is the menu's
			}
		}
	}
}

func pickerMenubuttonPress(n *kit.Node, e *kit.InputEvent) int {
	ctx := n.Ctx()
	if pickerOwnsPopup(n) {
		ctx.ClosePopups()
	} else {
		pickerMenubuttonOpen(n)
	}
	return 1
}

func pickerMenubuttonMove(n *kit.Node, e *kit.InputEvent) int {
	ctx := n.Ctx()
	if ctx == nil || len(ctx.Popups) == 0 || pickerOwnsPopup(n) {
		return 0
	}
	owner := ctx.Popups[0].Parent
	if owner != nil && kit.SameClass(owner, pickerMenubuttonClass) && owner.Parent == n.Parent {
		pickerMenubuttonOpen(n)
		return 1
	}
	return 0
}

func pickerMenubuttonKey(n *kit.Node, e *kit.InputEvent) int {
	if kit.KeysymIs(e.Keysym, "Return") || kit.KeysymIs(e.Keysym, "space") {
		pickerMenubuttonOpen(n)
		return 1
	}
	return 0
}

func pickerMenubuttonMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return int(rd.ContentWidth(n.Text, n.Icon, false) + 2*float32(kit.Pad()) + 0.4*float32(kit.Unit())), kit.Unit()
}

func pickerMenubuttonDraw(rd *kit.Renderer, n *kit.Node) {
	r := kit.R(n.X, n.Y, n.W, n.H)
	open := pickerOwnsPopup(n)
	st := 0
	if open || n.Hovered() {
		st = kit.STHover
	}
	w := rd.Theme.Pulldown
	rd.WidgetPulldownbut(&w, r, st, kit.CnrAll)
	color := w.Text
	if open || st&kit.STHover != 0 {
		color = w.TextSel
	}
	rd.TextIcon(r, n.Text, n.Icon, color, kit.AlignCenter, n.Enabled())
}

// pickerMenubuttonBehaviour is the menu button class.
type pickerMenubuttonBehaviour struct{}

func (pickerMenubuttonBehaviour) ClassName() string { return "menubutton" }
func (pickerMenubuttonBehaviour) Free(n *kit.Node)  { pickerMenubuttonFree(n) }
func (pickerMenubuttonBehaviour) SetMenuItems(n *kit.Node, items []kit.MenuItem) {
	pickerMenubuttonSetItems(n, items)
}
func (pickerMenubuttonBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return pickerMenubuttonMeasure(rd, n)
}
func (pickerMenubuttonBehaviour) Draw(rd *kit.Renderer, n *kit.Node) { pickerMenubuttonDraw(rd, n) }
func (pickerMenubuttonBehaviour) Press(n *kit.Node, e *kit.InputEvent) int {
	return pickerMenubuttonPress(n, e)
}
func (pickerMenubuttonBehaviour) Move(n *kit.Node, e *kit.InputEvent) int {
	return pickerMenubuttonMove(n, e)
}
func (pickerMenubuttonBehaviour) Key(n *kit.Node, e *kit.InputEvent) int {
	return pickerMenubuttonKey(n, e)
}

// -- menu bar ----------------------------------------------------------

func pickerMenubarMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	p := kit.IRound(0.2 * float32(kit.Unit()))
	w := 0
	for _, c := range n.Kids {
		cw, _ := kit.Natural(c, rd)
		w += cw
	}
	return w + 2*p, kit.Unit() + 2*p
}

func pickerMenubarArrange(rd *kit.Renderer, n *kit.Node) {
	// menu buttons on the left, other components (weight 0) on the right
	p := kit.IRound(0.2 * float32(kit.Unit()))
	xl, xr := n.X+p, n.X+n.W-p
	for _, c := range n.Kids {
		if !kit.SameClass(c, pickerMenubuttonClass) {
			continue
		}
		cw, _ := kit.Natural(c, rd)
		kit.Arrange(c, xl, n.Y+p, cw, kit.Unit(), rd)
		xl += cw
	}
	for i := len(n.Kids) - 1; i >= 0; i-- {
		c := n.Kids[i]
		if kit.SameClass(c, pickerMenubuttonClass) {
			continue
		}
		cw, _ := kit.Natural(c, rd)
		xr -= cw
		kit.Arrange(c, xr, n.Y+p, cw, kit.Unit(), rd)
		xr -= kit.IRound(0.2 * float32(kit.Unit()))
	}
}

func pickerMenubarDraw(rd *kit.Renderer, n *kit.Node) {
	rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rd.Theme.HeaderBg)
}

// pickerMenubarBehaviour is the menu bar class.
type pickerMenubarBehaviour struct{}

func (pickerMenubarBehaviour) ClassName() string { return "menubar" }
func (pickerMenubarBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return pickerMenubarMeasure(rd, n)
}
func (pickerMenubarBehaviour) Arrange(rd *kit.Renderer, n *kit.Node) { pickerMenubarArrange(rd, n) }
func (pickerMenubarBehaviour) Draw(rd *kit.Renderer, n *kit.Node)    { pickerMenubarDraw(rd, n) }

// -- registration ------------------------------------------------------

var (
	pickerDropdownClass   *kit.Class
	pickerEnumClass       *kit.Class
	pickerSwatchClass     *kit.Class
	pickerPopoverClass    *kit.Class
	pickerMenubuttonClass *kit.Class
	pickerMenubarClass    *kit.Class
)

func newPickerClasses() {
	pickerDropdownClass = kit.NewClass(pickerDropdownBehaviour{}, kit.ClassMeta{
		Name: "dropdown", A11yRole: kit.RoleComboBox, Flags: kit.ClsInteractive | kit.ClsValue,
		Caps: kit.CapPopupOwner,
	})

	pickerEnumClass = kit.NewClass(pickerEnumBehaviour{}, kit.ClassMeta{
		Name: "enum", A11yRole: kit.RoleRadioGroup, Flags: kit.ClsInteractive | kit.ClsValue,
		Caps: kit.CapPopupOwner,
	})

	pickerSwatchClass = kit.NewClass(pickerSwatchBehaviour{}, kit.ClassMeta{
		Name: "swatch", A11yRole: kit.RoleColorWell, Flags: kit.ClsInteractive | kit.ClsValue | kit.ClsDrags,
	})

	pickerPopoverClass = kit.NewClass(pickerPopoverBehaviour{}, kit.ClassMeta{
		Name: "popover", A11yRole: kit.RoleButton, Flags: kit.ClsInteractive,
		Caps: kit.CapPopupOwner,
	})

	pickerMenubuttonClass = kit.NewClass(pickerMenubuttonBehaviour{}, kit.ClassMeta{
		Name: "menubutton", A11yRole: kit.RoleButton, Flags: kit.ClsInteractive,
		Caps: kit.CapPopupOwner,
	})

	pickerMenubarClass = kit.NewClass(pickerMenubarBehaviour{}, kit.ClassMeta{
		Name: "menubar", A11yRole: kit.RoleMenuBar,
	})
}

// Enum: the segments as radio buttons, and a reader picking one.
func a11yEnumItem(n *kit.Node, i int, r *kit.A11yNode) bool {
	if i >= len(n.Items.V) {
		return false
	}
	s := pickerEnumSegment(kit.RendererOf(n), n, i)
	r.Role = kit.RoleRadio
	r.Name = n.Items.V[i]
	r.Flags = kit.A11yCheckable | kit.A11yClickable
	if int(n.Value) == i {
		r.Flags |= kit.A11yChecked
	}
	r.X, r.Y, r.W, r.H = float32(s.Xmin), float32(s.Ymin), float32(s.W()), float32(s.H())
	return true
}

func a11yEnumDo(n *kit.Node, item, action int) int {
	if item < 0 || action != kit.A11yClick {
		return 0
	}
	n.SetValue(float64(item))
	return 1
}

func popupPickIndex(n *kit.Node, data any) {
	if idx, ok := data.(int); ok {
		n.SetValue(float64(idx)) // enum menu: the item index
	}
}

func (pickerDropdownBehaviour) PopupPick(n *kit.Node, data any) { popupPickIndex(n, data) }
func (pickerEnumBehaviour) PopupPick(n *kit.Node, data any)     { popupPickIndex(n, data) }
