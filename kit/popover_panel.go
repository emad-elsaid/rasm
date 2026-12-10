// The internal popover panel: the popup a popover opens, carrying the
// owner's body. Kept pointer-only in the kernel (kit_menus.c) because it
// implements the unexported popup placement hook; plugins construct it
// through NewPopoverPanel.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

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

// NewPopoverPanel is the plugin seam for the internal popover panel: a
// popup holding body, placed below owner.
func NewPopoverPanel(owner, body *Node) *Node { return pickerPopoverPanelNew(owner, body) }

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

func init() {
	pickerPopoverPanelClass = NewClass(pickerPopoverPanelBehaviour{}, ClassMeta{
		Name: "popover_panel", A11yRole: RoleDialog, Flags: ClsInteractive | ClsPopup,
		Caps: CapBorrowedBody,
	})
	RegisterClass(pickerPopoverPanelClass)
}
