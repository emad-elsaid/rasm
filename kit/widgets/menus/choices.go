// Choice widgets: dropdown and expanded enum; popover, menu button and
// menu bar. Faithful port of kit_widgets.c's Choices
// and Popover/MenuButton/MenuBar sections. The popover panel they open
// (kit_menus.c) is an internal kernel popup class.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package menus

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// -- shared choice helpers ---------------------------------------------

func choiceToText(n *kit.Node) (string, bool) {
	return n.ItemText(int(n.Value)), true
}

func choiceFromText(n *kit.Node, s string) bool {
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

func choiceReset(n *kit.Node) { n.SetValue(n.Defval) }

func choiceInit(n *kit.Node) {
	n.Flags |= kit.NFHasMin | kit.NFInteger
	n.Vmin = 0
}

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
	openMenu(ctx, n, items, title, current, 0, 0)
}

func dropdownPress(n *kit.Node, e *kit.InputEvent) int {
	ctx := n.Ctx()
	if pickerOwnsPopup(n) {
		ctx.ClosePopups()
	} else {
		pickerDropdownActivate(n)
	}
	return 1
}

func dropdownMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	if n.Flags&kit.NFIconOnly != 0 {
		return int(1.6 * float32(kit.RendererOf(n).Unit())), kit.RendererOf(n).Unit()
	}
	widest := float32(0)
	for i := range n.Items.V {
		widest = max(widest, rd.ContentWidth(n.Items.V[i], n.ItemIcon(i), false))
	}
	lw := float32(0)
	if n.Label != "" {
		lw = rd.TextWidth(n.Label, false) + rd.TextWidth(": ", false)
	}
	return int(widest + lw + 2.5*float32(kit.RendererOf(n).Unit())), kit.RendererOf(n).Unit()
}

func dropdownDraw(rd *kit.Renderer, n *kit.Node) {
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
		rd.Icon(n.ItemIcon(i), float32(n.X)+0.6*float32(kit.RendererOf(n).Unit()), float32(n.Y)+float32(n.H)*0.5,
			nil, kit.AlphaOr(n, 1, 0.5), 0)
		return
	}
	s := n.ItemText(i)
	if n.Label != "" {
		s = n.Label + ": " + s
	}
	rd.TextIcon(r, s, n.ItemIcon(i), w.Text, kit.AlignLeft, n.Enabled())
}

func dropdownKey(n *kit.Node, e *kit.InputEvent) int {
	// NF_HTML: the browser select's arrow/Home/End keys deferred.
	if kit.ValueKey(n, e) {
		return 1
	}
	return 0
}

// -- enum --------------------------------------------------------------

func pickerEnumLabelW(rd *kit.Renderer, n *kit.Node) int {
	if n.Label != "" && n.Flags&kit.NFVertical == 0 {
		return int(rd.TextWidth(n.Label, false)) + 2*kit.RendererOf(n).Pad()
	}
	return 0
}

func pickerEnumLabelH(n *kit.Node) int {
	if n.Label != "" && n.Flags&kit.NFVertical != 0 {
		return kit.RendererOf(n).Unit()
	}
	return 0
}

func pickerEnumSegW(rd *kit.Renderer, n *kit.Node, i int) int {
	if n.Flags&kit.NFIconOnly != 0 {
		return kit.RendererOf(n).Unit()
	}
	return int(rd.ContentWidth(n.Items.V[i], n.ItemIcon(i), false)) + 2*kit.RendererOf(n).Pad()
}

func enumMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	if n.Flags&kit.NFVertical != 0 {
		widest := 0
		if n.Label != "" {
			widest = int(rd.TextWidth(n.Label, false))
		}
		for i := range n.Items.V {
			widest = max(widest, pickerEnumSegW(rd, n, i))
		}
		return widest, pickerEnumLabelH(n) + len(n.Items.V)*kit.RendererOf(n).Unit()
	}
	w := pickerEnumLabelW(rd, n)
	for i := range n.Items.V {
		w += pickerEnumSegW(rd, n, i)
	}
	return w, kit.RendererOf(n).Unit()
}

func pickerEnumSegment(rd *kit.Renderer, n *kit.Node, i int) kit.Rect {
	if n.Flags&kit.NFVertical != 0 {
		return kit.R(n.X, n.Y+pickerEnumLabelH(n)+i*kit.RendererOf(n).Unit(), n.W, kit.RendererOf(n).Unit())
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

func pickerEnumPointerMove(n *kit.Node, e *kit.InputEvent) int {
	hot := pickerEnumSegAt(kit.RendererOf(n), n, e.X, e.Y)
	if hot != n.Hot {
		n.Hot = hot
		kit.Invalidate(n)
		return 1
	}
	return 0
}

func enumPress(n *kit.Node, e *kit.InputEvent) int {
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

func enumDraw(rd *kit.Renderer, n *kit.Node) {
	if n.Label != "" {
		var lr kit.Rect
		if n.Flags&kit.NFVertical != 0 {
			lr = kit.R(n.X, n.Y, n.W, kit.RendererOf(n).Unit())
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

// -- popover -----------------------------------------------------------

func popoverMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return max(int(rd.ContentWidth(n.Text, n.Icon, false))+2*kit.RendererOf(n).Unit(), 2*kit.RendererOf(n).Unit()), kit.RendererOf(n).Unit()
}

func popoverPress(n *kit.Node, e *kit.InputEvent) int {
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

func popoverHit(n *kit.Node, x, y int) *kit.Node { return n } // the body lives in the popup

func popoverDrawTree(rd *kit.Renderer, n *kit.Node) {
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

func popoverInit(n *kit.Node) {
	body := kit.NewColumn().BaseWidget()
	body.Spacing = kit.IRound(0.2 * float32(kit.RendererOf(n).Unit()))
	n.Add(body)
}

// -- menu button -------------------------------------------------------

type pickerMenuButtonData struct {
	items []kit.MenuItem
}

func pickerMenubuttonOf(n *kit.Node) *pickerMenuButtonData {
	b, _ := n.Widget.(*Menubutton)
	return &b.data
}

// SetMenubuttonItems is BK_menubutton_set_items: a copy for the button.
func SetMenubuttonItems(n *kit.Node, items []kit.MenuItem) {
	kit.SetMenuItems(n, items)
}

func pickerMenubuttonOpen(n *kit.Node) {
	if ctx := n.Ctx(); ctx != nil {
		openMenu(ctx, n, pickerMenubuttonOf(n).items, "", "", 0, 0)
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

func pickerMenubuttonPointerMove(n *kit.Node, e *kit.InputEvent) int {
	ctx := n.Ctx()
	if ctx == nil || len(ctx.Popups) == 0 || pickerOwnsPopup(n) {
		return 0
	}
	owner := ctx.Popups[0].Parent
	if owner != nil && kit.Is[*Menubutton](owner) && owner.Parent == n.Parent {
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
	return int(rd.ContentWidth(n.Text, n.Icon, false) + 2*float32(kit.RendererOf(n).Pad()) + 0.4*float32(kit.RendererOf(n).Unit())), kit.RendererOf(n).Unit()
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

// -- menu bar ----------------------------------------------------------

func menubarMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	p := kit.IRound(0.2 * float32(kit.RendererOf(n).Unit()))
	w := 0
	for _, c := range n.Kids {
		cw, _ := kit.Natural(c, rd)
		w += cw
	}
	return w + 2*p, kit.RendererOf(n).Unit() + 2*p
}

func menubarArrange(rd *kit.Renderer, n *kit.Node) {
	// menu buttons on the left, other components (weight 0) on the right
	p := kit.IRound(0.2 * float32(kit.RendererOf(n).Unit()))
	xl, xr := n.X+p, n.X+n.W-p
	for _, c := range n.Kids {
		if !kit.Is[*Menubutton](c) {
			continue
		}
		cw, _ := kit.Natural(c, rd)
		kit.Arrange(c, xl, n.Y+p, cw, kit.RendererOf(n).Unit(), rd)
		xl += cw
	}
	for i := len(n.Kids) - 1; i >= 0; i-- {
		c := n.Kids[i]
		if kit.Is[*Menubutton](c) {
			continue
		}
		cw, _ := kit.Natural(c, rd)
		xr -= cw
		kit.Arrange(c, xr, n.Y+p, cw, kit.RendererOf(n).Unit(), rd)
		xr -= kit.IRound(0.2 * float32(kit.RendererOf(n).Unit()))
	}
}

func menubarDraw(rd *kit.Renderer, n *kit.Node) {
	rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rd.Theme.HeaderBg)
}

// -- registration ------------------------------------------------------

type Dropdown struct {
	kit.Base
	kit.IconItems
}
type Enum struct {
	kit.Base
	kit.IconItems
}
type Popover struct{ kit.Base }
type Menubar struct{ kit.Base }
type Menubutton struct {
	kit.Base
	data pickerMenuButtonData
}

func (*Dropdown) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "dropdown", A11yRole: kit.RoleComboBox, Flags: kit.ClsInteractive | kit.ClsValue, Caps: kit.CapPopupOwner}
}
func (*Enum) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "enum", A11yRole: kit.RoleRadioGroup, Flags: kit.ClsInteractive | kit.ClsValue, Caps: kit.CapPopupOwner}
}
func (*Popover) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "popover", A11yRole: kit.RoleButton, Flags: kit.ClsInteractive, Caps: kit.CapPopupOwner}
}
func (*Menubar) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "menubar", A11yRole: kit.RoleMenuBar}
}
func (*Menubutton) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "menubutton", A11yRole: kit.RoleButton, Flags: kit.ClsInteractive, Caps: kit.CapPopupOwner}
}

func (w *Dropdown) Measure(rd *kit.Renderer) (int, int) {
	return dropdownMeasure(rd, w.BaseWidget())
}
func (w *Dropdown) Draw(rd *kit.Renderer) { dropdownDraw(rd, w.BaseWidget()) }
func (w *Dropdown) Press(e *kit.InputEvent) int {
	return dropdownPress(w.BaseWidget(), e)
}
func (w *Dropdown) Key(e *kit.InputEvent) int {
	return dropdownKey(w.BaseWidget(), e)
}
func (w *Dropdown) Activate()              { pickerDropdownActivate(w.BaseWidget()) }
func (w *Dropdown) StepBy(dir int)         { pickerChoiceStep(w.BaseWidget(), dir) }
func (w *Dropdown) Reset()                 { choiceReset(w.BaseWidget()) }
func (w *Dropdown) ToText() (string, bool) { return choiceToText(w.BaseWidget()) }
func (w *Dropdown) FromText(s string) bool { return choiceFromText(w.BaseWidget(), s) }
func (w *Dropdown) PopupPick(data any)     { choicePopupPick(w.BaseWidget(), data) }

func (w *Enum) Measure(rd *kit.Renderer) (int, int) {
	return enumMeasure(rd, w.BaseWidget())
}
func (w *Enum) Draw(rd *kit.Renderer)       { enumDraw(rd, w.BaseWidget()) }
func (w *Enum) Press(e *kit.InputEvent) int { return enumPress(w.BaseWidget(), e) }
func (w *Enum) PointerMove(e *kit.InputEvent) int {
	return pickerEnumPointerMove(w.BaseWidget(), e)
}
func (w *Enum) Leave() int                           { return pickerEnumLeave(w.BaseWidget()) }
func (w *Enum) Activate()                            { pickerEnumActivate(w.BaseWidget()) }
func (w *Enum) StepBy(dir int)                       { pickerChoiceStep(w.BaseWidget(), dir) }
func (w *Enum) Reset()                               { choiceReset(w.BaseWidget()) }
func (w *Enum) ToText() (string, bool)               { return choiceToText(w.BaseWidget()) }
func (w *Enum) FromText(s string) bool               { return choiceFromText(w.BaseWidget(), s) }
func (w *Enum) A11yItem(i int, r *kit.A11yNode) bool { return pickerEnumA11yItem(w.BaseWidget(), i, r) }
func (w *Enum) A11yDo(item, action int) int          { return pickerEnumA11yDo(w.BaseWidget(), item, action) }
func (w *Enum) PopupPick(data any)                   { choicePopupPick(w.BaseWidget(), data) }

func (w *Popover) Measure(rd *kit.Renderer) (int, int) {
	return popoverMeasure(rd, w.BaseWidget())
}
func (w *Popover) Press(e *kit.InputEvent) int {
	return popoverPress(w.BaseWidget(), e)
}
func (w *Popover) Hit(x, y int) *kit.Node { return popoverHit(w.BaseWidget(), x, y) }
func (w *Popover) DrawTree(rd *kit.Renderer) {
	popoverDrawTree(rd, w.BaseWidget())
}

func (w *Menubutton) SetMenuItems(items []kit.MenuItem) {
	kit.MenuSpecFree(w.data.items)
	w.data.items = kit.MenuSpecCopy(items)
}
func (w *Menubutton) Destroy() {
	kit.MenuSpecFree(w.data.items)
	w.data.items = nil
}
func (w *Menubutton) Press(e *kit.InputEvent) int {
	return pickerMenubuttonPress(w.BaseWidget(), e)
}
func (w *Menubutton) PointerMove(e *kit.InputEvent) int {
	return pickerMenubuttonPointerMove(w.BaseWidget(), e)
}
func (w *Menubutton) Key(e *kit.InputEvent) int {
	return pickerMenubuttonKey(w.BaseWidget(), e)
}
func (w *Menubutton) Measure(rd *kit.Renderer) (int, int) {
	return pickerMenubuttonMeasure(rd, w.BaseWidget())
}
func (w *Menubutton) Draw(rd *kit.Renderer) { pickerMenubuttonDraw(rd, w.BaseWidget()) }

func (w *Menubar) Measure(rd *kit.Renderer) (int, int) {
	return menubarMeasure(rd, w.BaseWidget())
}
func (w *Menubar) Arrange(rd *kit.Renderer) { menubarArrange(rd, w.BaseWidget()) }
func (w *Menubar) Draw(rd *kit.Renderer)    { menubarDraw(rd, w.BaseWidget()) }

// Enum: the segments as radio buttons, and a reader picking one.
func pickerEnumA11yItem(n *kit.Node, i int, r *kit.A11yNode) bool {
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

func pickerEnumA11yDo(n *kit.Node, item, action int) int {
	if item < 0 || action != kit.A11yClick {
		return 0
	}
	n.SetValue(float64(item))
	return 1
}

func choicePopupPick(n *kit.Node, data any) {
	if idx, ok := data.(int); ok {
		n.SetValue(float64(idx)) // enum menu: the item index
	}
}
