// Top tabs and the properties editor's side tabs: page selection,
// hover, Ctrl+wheel cycling and their drawing. Faithful port of
// kit_widgets.c's tabs/sidetabs.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package panel

import "github.com/emad-elsaid/bui-go/kit"

func currentPage(n *kit.Node) *kit.Node {
	if n.Current >= 0 && n.Current < len(n.Kids) {
		return n.Kids[n.Current]
	}
	return nil
}

func tabsSelect(n *kit.Node, i int) {
	if i >= 0 && i < len(n.Kids) && i != n.Current {
		n.Current = i
		kit.Relayout(n)
		kit.Emit(n, kit.EvChange, nil, float64(i), 0)
	}
}

func tabH() int { return kit.IRound(1.25 * float32(kit.Unit())) }

func tabGeom(rd *kit.Renderer, n *kit.Node, i int) (x, w int) {
	xx := n.X
	for k := 0; k < len(n.Items.V); k++ {
		tw := int(rd.TextWidth(n.Items.V[k], false)) + 2*kit.Unit()
		if k == i {
			return xx, tw
		}
		xx += tw + 2
	}
	return xx, 0
}

func tabsMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	pw, ph, tabsW := 0, 0, 0
	for _, c := range n.Kids { // the largest page: switching keeps the size
		w, h := kit.Natural(c, rd)
		pw = max(pw, w)
		ph = max(ph, h)
	}
	for _, s := range n.Items.V {
		tabsW += int(rd.TextWidth(s, false)) + 2*kit.Unit() + 2
	}
	return max(tabsW, pw), tabH() + ph
}

func tabsArrange(rd *kit.Renderer, n *kit.Node) {
	th := tabH()
	for i, c := range n.Kids {
		if i == n.Current {
			c.Flags |= kit.NFVisible
			kit.Arrange(c, n.X, n.Y+th, n.W, max(0, n.H-th), rd)
		} else {
			c.Flags &^= kit.NFVisible
		}
	}
}

func tabsTabAt(rd *kit.Renderer, n *kit.Node, x, y int) int {
	if y >= n.Y+tabH() {
		return -1
	}
	for i := 0; i < len(n.Items.V); i++ {
		tx, tw := tabGeom(rd, n, i)
		if x >= tx && x < tx+tw {
			return i
		}
	}
	return -1
}

func tabsHit(n *kit.Node, x, y int) *kit.Node {
	if y < n.Y+tabH() {
		return n
	}
	if page := currentPage(n); page != nil {
		return kit.Hit(page, x, y)
	}
	return nil
}

func tabsPress(n *kit.Node, e *kit.InputEvent) int {
	tabsSelect(n, tabsTabAt(kit.RendererOf(n), n, e.X, e.Y))
	return 1
}

func tabsMove(n *kit.Node, e *kit.InputEvent) int {
	hot := tabsTabAt(kit.RendererOf(n), n, e.X, e.Y)
	if hot != n.Hot {
		n.Hot = hot
		kit.Invalidate(n)
		return 1
	}
	return 0
}

func tabsLeave(n *kit.Node) int {
	n.Hot = -1
	return 1
}

func tabsWheel(n *kit.Node, e *kit.InputEvent) int {
	if e.Mods&kit.Ctrl != 0 {
		d := -1
		if e.Delta > 0 {
			d = 1
		}
		tabsSelect(n, n.Current-d)
		return 1
	}
	return 0
}

func tabsDraw(rd *kit.Renderer, n *kit.Node) {
	th := tabH()
	rad := kit.WidgetRadius(&rd.Theme.Tab)
	for i, s := range n.Items.V {
		tx, tw := tabGeom(rd, n, i)
		active := i == n.Current
		var c [4]float32
		if active {
			c = kit.RGBA(rd.Theme.PanelBack)
		} else {
			w := rd.Theme.Tab
			if i == n.Hot {
				kit.WidgetActiveColor(&w)
			}
			c = kit.RGBA(w.Inner)
		}
		h := th - 2
		if active {
			h += 2
		}
		rd.RoundBox(float32(tx), float32(n.Y+2), float32(tw), float32(h), rad, kit.CnrTL|kit.CnrTR, c)
		tr := kit.R(tx, n.Y+2, tw, th-2)
		col := rd.Theme.Tab.Text
		if active {
			col = rd.Theme.Tab.TextSel
		}
		rd.TextIn(tr, s, col, kit.AlignCenter, false)
	}
	c := kit.RGBA(rd.Theme.PanelBack)
	rd.RoundBox(float32(n.X), float32(n.Y+th), float32(n.W), float32(n.H-th), rad, kit.CnrAll&^kit.CnrTL, c)
}

func tabsDrawTree(rd *kit.Renderer, n *kit.Node) {
	if !n.Visible() {
		return
	}
	r := kit.R(n.X-3, n.Y-3, n.W+6, n.H+6)
	if !rd.ClipVisible(r) {
		return
	}
	tabsDraw(rd, n)
	th := tabH()
	rd.ClipPush(n.X, n.Y+th, n.W, max(0, n.H-th))
	for _, c := range n.Kids {
		kit.DrawTree(c, rd)
	}
	rd.ClipPop()
}

// -- side tabs ---------------------------------------------------------

func sideBarW() int { return kit.IRound(1.4 * float32(kit.Unit())) }
func sideTabH() int { return kit.IRound(1.4 * float32(kit.Unit())) }
func sideGap() int  { return kit.IRound(0.5 * float32(kit.Unit())) }

func sideGroupStart(n *kit.Node, i int) bool {
	return i > 0 && i < len(n.Shortcuts.V) && len(n.Shortcuts.V[i]) > 0 && n.Shortcuts.V[i][0] == '1'
}

func sideTabY(n *kit.Node, i int) int {
	y := n.Y + sideGap()
	for k := 1; k <= i; k++ {
		y += sideTabH()
		if sideGroupStart(n, k) {
			y += sideGap()
		}
	}
	return y
}

func sidetabsMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	pw, ph := 0, 0
	if page := currentPage(n); page != nil {
		pw, ph = kit.Natural(page, rd)
	}
	rh := ph
	if len(n.Kids) > 0 {
		rh = max(ph, sideTabY(n, len(n.Kids)-1)-n.Y+sideTabH()+sideGap())
	}
	return sideBarW() + pw, rh
}

func sidetabsArrange(rd *kit.Renderer, n *kit.Node) {
	bw := sideBarW()
	for i, c := range n.Kids {
		if i == n.Current {
			c.Flags |= kit.NFVisible
			kit.Arrange(c, n.X+bw, n.Y, n.W-bw, n.H, rd)
		} else {
			c.Flags &^= kit.NFVisible
		}
	}
}

func sidetabsTabAt(n *kit.Node, x, y int) int {
	if x >= n.X+sideBarW() {
		return -1
	}
	for i := range n.Kids {
		ty := sideTabY(n, i)
		if y >= ty && y < ty+sideTabH() {
			return i
		}
	}
	return -1
}

func sidetabsHit(n *kit.Node, x, y int) *kit.Node {
	if x < n.X+sideBarW() {
		return n
	}
	if page := currentPage(n); page != nil {
		return kit.Hit(page, x, y)
	}
	return nil
}

func sidetabsPress(n *kit.Node, e *kit.InputEvent) int {
	tabsSelect(n, sidetabsTabAt(n, e.X, e.Y))
	return 1
}

func sidetabsMove(n *kit.Node, e *kit.InputEvent) int {
	hot := sidetabsTabAt(n, e.X, e.Y)
	if hot != n.Hot {
		n.Hot = hot
		// the tooltip shows the hovered tab's name
		if hot >= 0 {
			n.Desc = n.ItemText(hot)
		} else {
			n.Desc = ""
		}
		kit.Invalidate(n)
		return 1
	}
	return 0
}

func sidetabsWheel(n *kit.Node, e *kit.InputEvent) int {
	if e.Mods&kit.Ctrl != 0 || e.X < n.X+sideBarW() {
		d := -1
		if e.Delta > 0 {
			d = 1
		}
		tabsSelect(n, n.Current-d)
		return 1
	}
	return 0
}

func sidetabsDraw(rd *kit.Renderer, n *kit.Node) {
	bw, th := sideBarW(), sideTabH()
	rad := kit.WidgetRadius(&rd.Theme.Tab)
	rd.Fill(float32(n.X), float32(n.Y), float32(bw), float32(n.H), rd.Theme.TabsBg)
	tx, tw := n.X+1, bw-1
	for i := range n.Kids {
		ty := sideTabY(n, i)
		first := i == 0 || sideGroupStart(n, i)
		last := i == len(n.Kids)-1 || sideGroupStart(n, i+1)
		corners := 0
		if first {
			corners |= kit.CnrTL | kit.CnrTR
		}
		if last {
			corners |= kit.CnrBL | kit.CnrBR
		}
		c := kit.RGBA(rd.Theme.Tab.Inner)
		rd.RoundBox(float32(tx), float32(ty), float32(tw), float32(th-1), rad, corners, c)
		if last { // the widget emboss under the group
			rd.RoundBox(float32(tx), float32(ty+th-1), float32(tw), 1, 0, 0, kit.RGBA(rd.Theme.Emboss))
		}
		active, hot := i == n.Current, i == n.Hot
		if active || hot {
			c = kit.RGBA(rd.Theme.Tab.Inner)
			if active {
				c = kit.RGBA(rd.Theme.Tab.InnerSel)
			} else {
				for k := 0; k < 3; k++ {
					c[k] = min(1, c[k]+15.0/255.0) // widget_active_color: inner + 15
				}
			}
			rd.RoundBox(float32(tx), float32(ty), float32(tw), float32(th-1), rad, kit.CnrAll, c)
		}
		rd.Icon(n.ItemIcon(i), float32(tx)+float32(tw)*0.5, float32(ty)+float32(th-1)*0.5, nil, 1, 0)
	}
}

// tabLeaveBehaviour is the leave hook shared by tabs and sidetabs.
type tabLeaveBehaviour struct{}

func (tabLeaveBehaviour) Leave(n *kit.Node) int { return tabsLeave(n) }

// tabsBehaviour is the horizontal tab strip.
type tabsBehaviour struct{ tabLeaveBehaviour }

func (tabsBehaviour) ClassName() string { return "tabs" }
func (tabsBehaviour) A11yItem(n *kit.Node, i int, r *kit.A11yNode) bool {
	return a11yTabsItem(n, i, r)
}
func (tabsBehaviour) A11yDo(n *kit.Node, item, action int) int {
	return a11yTabsDo(n, item, action)
}
func (tabsBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return tabsMeasure(rd, n)
}
func (tabsBehaviour) Arrange(rd *kit.Renderer, n *kit.Node) { tabsArrange(rd, n) }
func (tabsBehaviour) Draw(rd *kit.Renderer, n *kit.Node)    { tabsDraw(rd, n) }
func (tabsBehaviour) DrawTree(rd *kit.Renderer, n *kit.Node) {
	tabsDrawTree(rd, n)
}
func (tabsBehaviour) Hit(n *kit.Node, x, y int) *kit.Node      { return tabsHit(n, x, y) }
func (tabsBehaviour) Press(n *kit.Node, e *kit.InputEvent) int { return tabsPress(n, e) }
func (tabsBehaviour) Move(n *kit.Node, e *kit.InputEvent) int  { return tabsMove(n, e) }
func (tabsBehaviour) Wheel(n *kit.Node, e *kit.InputEvent) int { return tabsWheel(n, e) }

// sidetabsBehaviour is the vertical tab strip.
type sidetabsBehaviour struct{ tabLeaveBehaviour }

func (sidetabsBehaviour) ClassName() string { return "sidetabs" }
func (sidetabsBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return sidetabsMeasure(rd, n)
}
func (sidetabsBehaviour) Arrange(rd *kit.Renderer, n *kit.Node) { sidetabsArrange(rd, n) }
func (sidetabsBehaviour) Draw(rd *kit.Renderer, n *kit.Node)    { sidetabsDraw(rd, n) }
func (sidetabsBehaviour) Hit(n *kit.Node, x, y int) *kit.Node   { return sidetabsHit(n, x, y) }
func (sidetabsBehaviour) Press(n *kit.Node, e *kit.InputEvent) int {
	return sidetabsPress(n, e)
}
func (sidetabsBehaviour) Move(n *kit.Node, e *kit.InputEvent) int {
	return sidetabsMove(n, e)
}
func (sidetabsBehaviour) Wheel(n *kit.Node, e *kit.InputEvent) int {
	return sidetabsWheel(n, e)
}

// Tabs: the tabs as items, and a reader picking one.
func a11yTabsItem(n *kit.Node, i int, r *kit.A11yNode) bool {
	if i >= len(n.Items.V) {
		return false
	}
	tx, tw := tabGeom(kit.RendererOf(n), n, i)
	r.Role = kit.RoleTab
	r.Name = n.Items.V[i]
	r.Flags = kit.A11ySelectable | kit.A11yClickable
	if i == n.Current {
		r.Flags |= kit.A11ySelected
	}
	r.X, r.Y, r.W, r.H = float32(tx), float32(n.Y), float32(tw), float32(tabH())
	return true
}

func a11yTabsDo(n *kit.Node, item, action int) int {
	if item < 0 || action != kit.A11yClick {
		return 0
	}
	tabsSelect(n, item)
	return 1
}

func init() {
	kit.RegisterClass(kit.NewClass(tabsBehaviour{}, kit.ClassMeta{
		Name: "tabs", A11yRole: kit.RoleTabList, Flags: kit.ClsInteractive,
	}))
	kit.RegisterClass(kit.NewClass(sidetabsBehaviour{}, kit.ClassMeta{
		Name: "sidetabs", A11yRole: kit.RoleTabList, Flags: kit.ClsInteractive,
	}))
}
