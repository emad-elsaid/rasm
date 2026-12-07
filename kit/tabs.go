// Top tabs and the properties editor's side tabs: page selection,
// hover, Ctrl+wheel cycling and their drawing. Faithful port of
// kit_widgets.c's tabs/sidetabs.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

func currentPage(n *Node) *Node {
	if n.Current >= 0 && n.Current < len(n.Kids) {
		return n.Kids[n.Current]
	}
	return nil
}

func tabsSelect(n *Node, i int) {
	if i >= 0 && i < len(n.Kids) && i != n.Current {
		n.Current = i
		relayout(n)
		emit(n, EvChange, nil, float64(i), 0)
	}
}

func tabH() int { return iround(1.25 * float32(Unit())) }

func tabGeom(n *Node, i int) (x, w int) {
	xx := n.X
	for k := 0; k < len(n.Items.V); k++ {
		tw := int(TextWidth(n.Items.V[k], false)) + 2*Unit()
		if k == i {
			return xx, tw
		}
		xx += tw + 2
	}
	return xx, 0
}

func tabsMeasure(n *Node) (int, int) {
	pw, ph, tabsW := 0, 0, 0
	for _, c := range n.Kids { // the largest page: switching keeps the size
		w, h := Natural(c)
		pw = maxi(pw, w)
		ph = maxi(ph, h)
	}
	for _, s := range n.Items.V {
		tabsW += int(TextWidth(s, false)) + 2*Unit() + 2
	}
	return maxi(tabsW, pw), tabH() + ph
}

func tabsArrange(n *Node) {
	th := tabH()
	for i, c := range n.Kids {
		if i == n.Current {
			c.Flags |= NFVisible
			Arrange(c, n.X, n.Y+th, n.W, maxi(0, n.H-th))
		} else {
			c.Flags &^= NFVisible
		}
	}
}

func tabsTabAt(n *Node, x, y int) int {
	if y >= n.Y+tabH() {
		return -1
	}
	for i := 0; i < len(n.Items.V); i++ {
		tx, tw := tabGeom(n, i)
		if x >= tx && x < tx+tw {
			return i
		}
	}
	return -1
}

func tabsHit(n *Node, x, y int) *Node {
	if y < n.Y+tabH() {
		return n
	}
	if page := currentPage(n); page != nil {
		return Hit(page, x, y)
	}
	return nil
}

func tabsPress(n *Node, e *Event) int {
	tabsSelect(n, tabsTabAt(n, e.X, e.Y))
	return 1
}

func tabsMove(n *Node, e *Event) int {
	hot := tabsTabAt(n, e.X, e.Y)
	if hot != n.Hot {
		n.Hot = hot
		invalidate(n)
		return 1
	}
	return 0
}

func tabsLeave(n *Node) int {
	n.Hot = -1
	return 1
}

func tabsWheel(n *Node, e *Event) int {
	if e.Mods&Ctrl != 0 {
		d := -1
		if e.Delta > 0 {
			d = 1
		}
		tabsSelect(n, n.Current-d)
		return 1
	}
	return 0
}

func tabsDraw(n *Node) {
	th := tabH()
	rad := WidgetRadius(&activeTheme.Tab)
	for i, s := range n.Items.V {
		tx, tw := tabGeom(n, i)
		active := i == n.Current
		var c [4]float32
		if active {
			c = RGBA(activeTheme.PanelBack)
		} else {
			w := activeTheme.Tab
			if i == n.Hot {
				WidgetActiveColor(&w)
			}
			c = RGBA(w.Inner)
		}
		h := th - 2
		if active {
			h += 2
		}
		RoundBox(float32(tx), float32(n.Y+2), float32(tw), float32(h), rad, CnrTL|CnrTR, c)
		tr := R(tx, n.Y+2, tw, th-2)
		col := activeTheme.Tab.Text
		if active {
			col = activeTheme.Tab.TextSel
		}
		TextIn(tr, s, col, AlignCenter, false)
	}
	c := RGBA(activeTheme.PanelBack)
	RoundBox(float32(n.X), float32(n.Y+th), float32(n.W), float32(n.H-th), rad, CnrAll&^CnrTL, c)
}

func tabsDrawTree(n *Node) {
	if !n.Visible() {
		return
	}
	r := R(n.X-3, n.Y-3, n.W+6, n.H+6)
	if !ClipVisible(r) {
		return
	}
	tabsDraw(n)
	th := tabH()
	ClipPush(n.X, n.Y+th, n.W, maxi(0, n.H-th))
	for _, c := range n.Kids {
		DrawTree(c)
	}
	ClipPop()
}

// -- side tabs ---------------------------------------------------------

func sideBarW() int { return iround(1.4 * float32(Unit())) }
func sideTabH() int { return iround(1.4 * float32(Unit())) }
func sideGap() int  { return iround(0.5 * float32(Unit())) }

func sideGroupStart(n *Node, i int) bool {
	return i > 0 && i < len(n.Shortcuts.V) && len(n.Shortcuts.V[i]) > 0 && n.Shortcuts.V[i][0] == '1'
}

func sideTabY(n *Node, i int) int {
	y := n.Y + sideGap()
	for k := 1; k <= i; k++ {
		y += sideTabH()
		if sideGroupStart(n, k) {
			y += sideGap()
		}
	}
	return y
}

func sidetabsMeasure(n *Node) (int, int) {
	pw, ph := 0, 0
	if page := currentPage(n); page != nil {
		pw, ph = Natural(page)
	}
	rh := ph
	if len(n.Kids) > 0 {
		rh = maxi(ph, sideTabY(n, len(n.Kids)-1)-n.Y+sideTabH()+sideGap())
	}
	return sideBarW() + pw, rh
}

func sidetabsArrange(n *Node) {
	bw := sideBarW()
	for i, c := range n.Kids {
		if i == n.Current {
			c.Flags |= NFVisible
			Arrange(c, n.X+bw, n.Y, n.W-bw, n.H)
		} else {
			c.Flags &^= NFVisible
		}
	}
}

func sidetabsTabAt(n *Node, x, y int) int {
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

func sidetabsHit(n *Node, x, y int) *Node {
	if x < n.X+sideBarW() {
		return n
	}
	if page := currentPage(n); page != nil {
		return Hit(page, x, y)
	}
	return nil
}

func sidetabsPress(n *Node, e *Event) int {
	tabsSelect(n, sidetabsTabAt(n, e.X, e.Y))
	return 1
}

func sidetabsMove(n *Node, e *Event) int {
	hot := sidetabsTabAt(n, e.X, e.Y)
	if hot != n.Hot {
		n.Hot = hot
		// the tooltip shows the hovered tab's name
		if hot >= 0 {
			n.Desc = itemText(n, hot)
		} else {
			n.Desc = ""
		}
		invalidate(n)
		return 1
	}
	return 0
}

func sidetabsWheel(n *Node, e *Event) int {
	if e.Mods&Ctrl != 0 || e.X < n.X+sideBarW() {
		d := -1
		if e.Delta > 0 {
			d = 1
		}
		tabsSelect(n, n.Current-d)
		return 1
	}
	return 0
}

func sidetabsDraw(n *Node) {
	bw, th := sideBarW(), sideTabH()
	rad := WidgetRadius(&activeTheme.Tab)
	Fill(float32(n.X), float32(n.Y), float32(bw), float32(n.H), activeTheme.TabsBg)
	tx, tw := n.X+1, bw-1
	for i := range n.Kids {
		ty := sideTabY(n, i)
		first := i == 0 || sideGroupStart(n, i)
		last := i == len(n.Kids)-1 || sideGroupStart(n, i+1)
		corners := 0
		if first {
			corners |= CnrTL | CnrTR
		}
		if last {
			corners |= CnrBL | CnrBR
		}
		c := RGBA(activeTheme.Tab.Inner)
		RoundBox(float32(tx), float32(ty), float32(tw), float32(th-1), rad, corners, c)
		if last { // the widget emboss under the group
			RoundBox(float32(tx), float32(ty+th-1), float32(tw), 1, 0, 0, RGBA(activeTheme.Emboss))
		}
		active, hot := i == n.Current, i == n.Hot
		if active || hot {
			c = RGBA(activeTheme.Tab.Inner)
			if active {
				c = RGBA(activeTheme.Tab.InnerSel)
			} else {
				for k := 0; k < 3; k++ {
					c[k] = fminf(1, c[k]+15.0/255.0) // widget_active_color: inner + 15
				}
			}
			RoundBox(float32(tx), float32(ty), float32(tw), float32(th-1), rad, CnrAll, c)
		}
		Icon(itemIcon(n, i), float32(tx)+float32(tw)*0.5, float32(ty)+float32(th-1)*0.5, nil, 1, 0)
	}
}
