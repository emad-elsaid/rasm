// The internal popover panel: the popup a popover opens, carrying its body.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package picker

import "github.com/emad-elsaid/bui-go/kit"

type pickerPopoverPanelData struct {
	owner, body *kit.Node
	place       kit.PopupPlacement
}

func (d *pickerPopoverPanelData) Placement() *kit.PopupPlacement { return &d.place }

func pickerPopoverPad() int { return 2 * kit.IRound(0.2*float32(kit.Unit())) }

func pickerPopoverPanelMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	bw, bh := 0, 0
	if len(n.Kids) > 0 {
		bw, bh = kit.Natural(n.Kids[0], rd)
	}
	p := pickerPopoverPad()
	return max(bw, 10*kit.Unit()) + 2*p, bh + 2*p
}

func pickerPopoverPanelArrange(rd *kit.Renderer, n *kit.Node) {
	p := pickerPopoverPad()
	if len(n.Kids) > 0 {
		kit.Arrange(n.Kids[0], n.X+p, n.Y+p, n.W-2*p, n.H-2*p, rd)
	}
}

func pickerPopoverPanelHit(n *kit.Node, x, y int) *kit.Node {
	if len(n.Kids) > 0 {
		if f := kit.Hit(n.Kids[0], x, y); f != nil {
			return f
		}
	}
	return n
}

func pickerPopoverPanelDraw(rd *kit.Renderer, n *kit.Node) {
	r := kit.R(n.X, n.Y, n.W, n.H)
	rd.WidgetMenuBack(r, kit.CnrAll)
}

func pickerPopoverPanelFree(n *kit.Node) {
	d, _ := n.Ext.(*pickerPopoverPanelData)
	if d != nil && d.body != nil {
		d.body.Parent = d.owner // the body belongs to its owner (already detached)
	}
	n.Ext = nil
}

var pickerPopoverPanelClass *kit.Class

func pickerPopoverPanelNew(owner, body *kit.Node) *kit.Node {
	p := kit.NewNodeOfClass(pickerPopoverPanelClass)
	d := &pickerPopoverPanelData{owner: owner, body: body}
	d.place.Reset()
	p.Ext = d
	p.Kids = []*kit.Node{body}
	body.Parent = p
	return p
}

// pickerPopoverPanelBehaviour is the popover panel class.
type pickerPopoverPanelBehaviour struct{}

func (pickerPopoverPanelBehaviour) ClassName() string { return "popover_panel" }
func (pickerPopoverPanelBehaviour) Free(n *kit.Node)  { pickerPopoverPanelFree(n) }
func (pickerPopoverPanelBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return pickerPopoverPanelMeasure(rd, n)
}
func (pickerPopoverPanelBehaviour) Arrange(rd *kit.Renderer, n *kit.Node) {
	pickerPopoverPanelArrange(rd, n)
}
func (pickerPopoverPanelBehaviour) Draw(rd *kit.Renderer, n *kit.Node) { pickerPopoverPanelDraw(rd, n) }
func (pickerPopoverPanelBehaviour) Hit(n *kit.Node, x, y int) *kit.Node {
	return pickerPopoverPanelHit(n, x, y)
}

func init() {
	pickerPopoverPanelClass = kit.NewClass(pickerPopoverPanelBehaviour{}, kit.ClassMeta{
		Name: "popover_panel", A11yRole: kit.RoleDialog, Flags: kit.ClsInteractive | kit.ClsPopup,
		Caps: kit.CapBorrowedBody,
	})
	kit.RegisterClass(pickerPopoverPanelClass)
}
