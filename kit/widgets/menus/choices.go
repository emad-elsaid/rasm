// Choice widgets: dropdown and expanded enum; popover, menu button and
// menu bar. Faithful port of kit_widgets.c's Choices
// and Popover/MenuButton/MenuBar sections. The popover panel they open
// (kit_menus.c) is an internal kernel popup class.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package menus

import (
	"slices"

	"github.com/emad-elsaid/bui-go/kit"
)

type choice struct {
	kit.Base
	kit.LabelText
	IconOnly bool
	kit.ChoiceItems
	kit.ItemIndex
	kit.IconItems
}

// ToText returns the current item label.
func (n *choice) ToText() (string, bool) {
	return n.ItemText(int(n.Value)), true
}

// FromText selects the first exact label match.
func (n *choice) FromText(s string) bool {
	for i, label := range n.Items {
		if label == s {
			n.SetValue(float64(i))

			return true
		}
	}

	return false
}

// StepBy moves toward earlier choices for positive steps and clamps at either end.
func (n *choice) StepBy(dir int) {
	labels := n.Items
	if len(labels) > 0 {
		n.SetValue(float64(kit.ClampI(int(n.Value)-dir, 0, len(labels)-1)))
	}
}

// Reset restores the default choice index.
func (n *choice) Reset() {
	n.SetValue(n.Defval)
}

// PopupPick accepts an integer item index from the menu.
func (n *choice) PopupPick(data any) {
	if idx, ok := data.(int); ok {
		n.SetValue(float64(idx)) // enum menu: the item index
	}
}

func (n *choice) SetIconOnly(on bool) {
	n.Stale()
	if n.IconOnly == on {
		return
	}
	n.IconOnly = on
	n.Relayout()
	n.Invalidate()
}

// pickerOwnsPopup is picker_owns_popup.
func pickerOwnsPopup(n *kit.Base) bool {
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

// Dropdown shows the current choice and opens a menu of alternatives.
type Dropdown struct {
	choice
	HTML bool
}

// WidgetInfo identifies an interactive combo box that owns a popup.
func (*Dropdown) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:     "dropdown",
		A11yRole: kit.RoleComboBox,
		Flags:    kit.ClsInteractive | kit.ClsValue,
		Caps:     kit.CapPopupOwner,
	}
}

// Activate opens the menu if the dropdown has choices and a context.
func (n *Dropdown) Activate() {
	labels := n.Items
	ctx := n.Ctx()
	if ctx == nil || len(labels) == 0 {
		return
	}

	items := make([]kit.MenuItem, len(labels))
	for i := range items {
		items[i].Text = labels[i]
		items[i].Icon = n.ItemIcon(i)
		items[i].Checked = -1
		items[i].Enabled = 1
		items[i].Data = i // picked index, the menu's fallback sets it
	}
	title := n.Label
	current := n.ItemText(int(n.Value))
	if n.HTML {
		title, current = "", ""
	}
	openChoiceMenu(ctx, &n.Base, items, title, current, 0, 0)
}

// Press toggles the choice menu.
func (n *Dropdown) Press(e *kit.InputEvent) int {
	ctx := n.Ctx()
	if pickerOwnsPopup(&n.Base) {
		ctx.ClosePopups()
	} else {
		n.Activate()
	}

	return 1
}

// Measure reserves space for the widest choice unless only icons are shown.
func (n *Dropdown) Measure(rd *kit.Renderer) (int, int) {
	if n.IconOnly {
		return int(1.6 * float32(kit.RendererOf(n).Unit())), kit.RendererOf(n).Unit()
	}

	widest := float32(0)
	for i, label := range n.Items {
		widest = max(widest, rd.ContentWidth(label, n.ItemIcon(i), false))
	}
	lw := float32(0)
	if n.Label != "" {
		lw = rd.TextWidth(n.Label, false) + rd.TextWidth(": ", false)
	}

	return int(widest + lw + 2.5*float32(kit.RendererOf(n).Unit())), kit.RendererOf(n).Unit()
}

// Draw shows the current choice and highlights an open dropdown.
func (n *Dropdown) Draw(rd *kit.Renderer) {
	r := kit.R(n.X, n.Y, n.W, n.H)
	st := kit.StateOf(n)
	if pickerOwnsPopup(&n.Base) {
		st |= kit.STSelect
	}
	w := kit.WidgetState(&rd.Theme.Menu, st)
	rd.WidgetMenubut(&w, &r, st, n.Corners)
	i := int(n.Value)
	if n.IconOnly {
		rd.Icon(
			n.ItemIcon(i),
			float32(n.X)+0.6*float32(kit.RendererOf(n).Unit()),
			float32(n.Y)+float32(n.H)*0.5,
			nil,
			kit.AlphaOr(n, 1, 0.5),
			0,
		)

		return
	}
	s := n.ItemText(i)
	if n.Label != "" {
		s = n.Label + ": " + s
	}
	rd.TextIcon(r, s, n.ItemIcon(i), w.Text, kit.AlignLeft, n.Enabled())
}

// Key handles the shared value shortcuts.
func (n *Dropdown) Key(e *kit.InputEvent) int {
	// NF_HTML: the browser select's arrow/Home/End keys deferred.
	if kit.ValueKey(n, e) {
		return 1
	}

	return 0
}

// HTMLMode reports whether this dropdown uses browser selection behavior.
func (n *Dropdown) HTMLMode() bool {
	return n.HTML
}

// Enum lays out mutually exclusive choices as adjoining segments.
type Enum struct {
	choice
	kit.HoverIndex
	Vertical bool
}

// WidgetInfo exposes the choices as a radio group.
func (*Enum) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:     "enum",
		A11yRole: kit.RoleRadioGroup,
		Flags:    kit.ClsInteractive | kit.ClsValue,
		Caps:     kit.CapPopupOwner,
	}
}

// Measure sums horizontal segment widths or stacks unit-height rows.
func (n *Enum) Measure(rd *kit.Renderer) (int, int) {
	labels := n.Items
	if n.Vertical {
		widest := 0
		if n.Label != "" {
			widest = int(rd.TextWidth(n.Label, false))
		}

		for i := range labels {
			widest = max(widest, pickerEnumSegW(rd, n, i))
		}

		return widest, pickerEnumLabelH(n) + len(labels)*kit.RendererOf(n).Unit()
	}

	w := pickerEnumLabelW(rd, n)
	for i := range labels {
		w += pickerEnumSegW(rd, n, i)
	}

	return w, kit.RendererOf(n).Unit()
}

// PointerMove updates the hovered segment and invalidates on change.
func (n *Enum) PointerMove(e *kit.InputEvent) int {
	hot := pickerEnumSegAt(kit.RendererOf(n), n, e.X, e.Y)
	if hot != n.Hot {
		n.Hot = hot
		kit.Invalidate(n)

		return 1
	}

	return 0
}

// Press selects the segment under the pointer.
func (n *Enum) Press(e *kit.InputEvent) int {
	if i := pickerEnumSegAt(kit.RendererOf(n), n, e.X, e.Y); i >= 0 {
		n.SetValue(float64(i))
	}

	return 1
}

// Activate advances one choice without wrapping.
func (n *Enum) Activate() {
	n.StepBy(-1)
}

// Leave clears the segment highlight.
func (n *Enum) Leave() int {
	n.Hot = -1

	return 1
}

// Draw highlights the selected segment and any other hovered segment.
func (n *Enum) Draw(rd *kit.Renderer) {
	labels := n.Items
	if n.Label != "" {
		var lr kit.Rect
		if n.Vertical {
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
	vertical := n.Vertical
	firstC := n.Corners & (kit.CnrTL | kit.CnrBL)
	lastC := n.Corners & (kit.CnrTR | kit.CnrBR)
	if vertical {
		firstC = kit.CnrTL | kit.CnrTR
		lastC = kit.CnrBL | kit.CnrBR
	}

	last := len(labels) - 1
	for i := range labels {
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
		w := kit.WidgetState(&rd.Theme.Radio, st)
		rd.WidgetBut(&w, s, st, corners) // widget_radiobut
		label := labels[i]
		if n.IconOnly {
			label = ""
		}
		align := kit.AlignCenter
		if vertical {
			align = kit.AlignLeft
		}
		rd.ChoiceTextIcon(s, label, n.ItemIcon(i), w.Text, align, st)
	}
}

// A11yItem exposes a segment as a radio button with its screen bounds.
func (n *Enum) A11yItem(i int, r *kit.A11yNode) bool {
	labels := n.Items
	if i >= len(labels) {
		return false
	}
	s := pickerEnumSegment(kit.RendererOf(n), n, i)
	r.Role = kit.RoleRadio
	r.Name = labels[i]
	r.Flags = kit.A11yCheckable | kit.A11yClickable
	if int(n.Value) == i {
		r.Flags |= kit.A11yChecked
	}
	r.X, r.Y, r.W, r.H = float32(s.Xmin), float32(s.Ymin), float32(s.W()), float32(s.H())

	return true
}

// A11yDo selects the segment on an accessibility click.
func (n *Enum) A11yDo(item, action int) int {
	if item < 0 || action != kit.A11yClick {
		return 0
	}
	n.SetValue(float64(item))

	return 1
}

func pickerEnumLabelW(rd *kit.Renderer, n *Enum) int {
	if n.Label != "" && !n.Vertical {
		return int(rd.TextWidth(n.Label, false)) + 2*kit.RendererOf(n).Pad()
	}

	return 0
}

func pickerEnumLabelH(n *Enum) int {
	if n.Label != "" && n.Vertical {
		return kit.RendererOf(n).Unit()
	}

	return 0
}

func pickerEnumSegW(rd *kit.Renderer, n *Enum, i int) int {
	if n.IconOnly {
		return kit.RendererOf(n).Unit()
	}

	return int(rd.ContentWidth(n.Items[i], n.ItemIcon(i), false)) + 2*kit.RendererOf(n).Pad()
}

func pickerEnumSegment(rd *kit.Renderer, n *Enum, i int) kit.Rect {
	if n.Vertical {
		return kit.R(n.X, n.Y+pickerEnumLabelH(n)+i*kit.RendererOf(n).Unit(), n.W, kit.RendererOf(n).Unit())
	}
	x0 := n.X + pickerEnumLabelW(rd, n)
	sw := float32(n.X+n.W-x0) / float32(max(1, len(n.Items)))
	a := kit.IRound(float32(x0) + float32(i)*sw)
	b := kit.IRound(float32(x0) + float32(i+1)*sw)

	return kit.R(a, n.Y, b-a, n.H)
}

func pickerEnumSegAt(rd *kit.Renderer, n *Enum, x, y int) int {
	for i := range n.Items {
		if pickerEnumSegment(rd, n, i).Inside(x, y) {
			return i
		}
	}

	return -1
}

// Popover opens its first child in a floating panel.
type Popover struct {
	kit.Base
	kit.Caption
	kit.LeadingIcon
}

// WidgetInfo marks the button as a popup owner.
func (*Popover) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "popover", A11yRole: kit.RoleButton, Flags: kit.ClsInteractive, Caps: kit.CapPopupOwner}
}

// Measure reserves at least two units of width for the button.
func (n *Popover) Measure(rd *kit.Renderer) (int, int) {
	unit := kit.RendererOf(n).Unit()

	return max(int(rd.ContentWidth(n.Text, n.Icon, false))+2*unit, 2*unit), unit
}

// Press toggles the popup containing the first child.
func (n *Popover) Press(e *kit.InputEvent) int {
	ctx := n.Ctx()
	if ctx == nil {
		return 0
	}
	if pickerOwnsPopup(&n.Base) {
		ctx.ClosePopups()
	} else if len(n.Kids) > 0 {
		ctx.OpenPopup(pickerPopoverPanelNew(n, n.Kids[0]), n, nil)
	}

	return 1
}

// Hit targets the button because its body lives in a separate popup.
func (n *Popover) Hit(x, y int) *kit.Base {
	return &n.Base
}

// DrawTree paints only the button, highlighting it while the popup is open.
func (n *Popover) DrawTree(rd *kit.Renderer) {
	r := kit.R(n.X, n.Y, n.W, n.H)
	if !n.Visible() || !rd.ClipVisible(r) {
		return
	}
	st := kit.StateOf(n)
	if pickerOwnsPopup(&n.Base) {
		st |= kit.STSelect
	}
	w := kit.WidgetState(&rd.Theme.Menu, st)
	rd.WidgetMenubut(&w, &r, st, n.Corners)
	rd.TextIcon(r, n.Text, n.Icon, w.Text, kit.AlignLeft, n.Enabled())
}

// Menubutton owns a copy of the items for a pulldown menu.
type Menubutton struct {
	kit.Base
	kit.Caption
	kit.LeadingIcon

	items []kit.MenuItem
}

// WidgetInfo identifies a pulldown button that owns a popup.
func (*Menubutton) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:     "menubutton",
		A11yRole: kit.RoleButton,
		Flags:    kit.ClsInteractive,
		Caps:     kit.CapPopupOwner,
	}
}

// Press toggles the pulldown menu.
func (n *Menubutton) Press(e *kit.InputEvent) int {
	ctx := n.Ctx()
	if pickerOwnsPopup(&n.Base) {
		ctx.ClosePopups()
	} else {
		n.open()
	}

	return 1
}

// PointerMove switches from an open sibling menu on hover.
func (n *Menubutton) PointerMove(e *kit.InputEvent) int {
	ctx := n.Ctx()
	if ctx == nil || len(ctx.Popups) == 0 || pickerOwnsPopup(&n.Base) {
		return 0
	}
	owner := ctx.Popups[0].Parent
	if owner != nil && kit.Is[*Menubutton](owner) && owner.Parent == n.Parent {
		n.open()

		return 1
	}

	return 0
}

// Key opens the menu on Return or Space.
func (n *Menubutton) Key(e *kit.InputEvent) int {
	if kit.KeysymIs(e.Keysym, "Return") || kit.KeysymIs(e.Keysym, "space") {
		n.open()

		return 1
	}

	return 0
}

// Measure adds horizontal padding to the icon and text width.
func (n *Menubutton) Measure(rd *kit.Renderer) (int, int) {
	r := kit.RendererOf(n)
	width := rd.ContentWidth(n.Text, n.Icon, false) + 2*float32(r.Pad()) + 0.4*float32(r.Unit())

	return int(width), r.Unit()
}

// Draw highlights the label while hovered or open.
func (n *Menubutton) Draw(rd *kit.Renderer) {
	r := kit.R(n.X, n.Y, n.W, n.H)
	open := pickerOwnsPopup(&n.Base)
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

// SetMenuItems replaces the owned menu specification with a copy.
func (w *Menubutton) SetMenuItems(items []MenuItem) {
	kit.MenuSpecFree(w.items)
	w.items = menuSpec(items)
}

// Destroy releases the copied menu items.
func (w *Menubutton) Destroy() {
	kit.MenuSpecFree(w.items)
	w.items = nil
}

func (n *Menubutton) open() {
	if ctx := n.Ctx(); ctx != nil {
		openChoiceMenu(ctx, &n.Base, n.items, "", "", 0, 0)
	}
}

// Menubar groups pulldowns on the left and other controls on the right.
type Menubar struct {
	kit.Base
}

// WidgetInfo exposes the container as a menu bar.
func (*Menubar) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "menubar", A11yRole: kit.RoleMenuBar}
}

// Measure sums natural child widths and adds edge padding.
func (n *Menubar) Measure(rd *kit.Renderer) (int, int) {
	p := kit.IRound(0.2 * float32(kit.RendererOf(n).Unit()))
	w := 0

	for _, c := range n.Kids {
		cw, _ := kit.Natural(c, rd)
		w += cw
	}

	return w + 2*p, kit.RendererOf(n).Unit() + 2*p
}

// Arrange places menu buttons at the left and other children at the right.
func (n *Menubar) Arrange(rd *kit.Renderer) {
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

	for _, c := range slices.Backward(n.Kids) {
		if kit.Is[*Menubutton](c) {
			continue
		}
		cw, _ := kit.Natural(c, rd)
		xr -= cw
		kit.Arrange(c, xr, n.Y+p, cw, kit.RendererOf(n).Unit(), rd)
		xr -= kit.IRound(0.2 * float32(kit.RendererOf(n).Unit()))
	}
}

// Draw fills the bar with the header background.
func (n *Menubar) Draw(rd *kit.Renderer) {
	rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rd.Theme.HeaderBg)
}
