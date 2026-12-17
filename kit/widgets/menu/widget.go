// SPDX-License-Identifier: GPL-3.0-or-later

// Package menu provides searchable popup menus and shared menu entries.
package menu

import (
	"strings"

	"github.com/emad-elsaid/bui-go/core"
	"github.com/emad-elsaid/bui-go/kit"
)

func menuSpecIsSep(s *kit.MenuItem) bool {
	return s.Text == "" || s.Text == "-"
}

// Menu presents searchable rows with optional nested submenus.
type Menu struct {
	kit.Base
	kit.HoverIndex

	place    kit.PopupPlacement
	all      []kit.MenuItem
	filtered []kit.MenuItem // search results (owned)
	title    string
	current  string
	query    string
	fromRow  int // the parent menu's row that opened this submenu
}

// New copies the menu items and retains their references.
func New(items []kit.MenuItem, opt Opt) *Menu {
	w := &Menu{}
	kit.InitBase(w, &w.HoverIndex)
	w.all = kit.MenuSpecCopy(items)
	w.title, w.current, w.fromRow = opt.Title, opt.Current, -1
	w.place.Reset()
	w.Hot = -1
	if opt.Current != "" {
		for i := range items {
			if !menuSpecIsSep(&items[i]) && items[i].Text == opt.Current {
				w.Hot = i
			}
		}
	}

	return w
}

// WidgetInfo marks the menu as an interactive popup.
func (*Menu) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "menu", A11yRole: kit.RoleMenu, Flags: kit.ClsInteractive | kit.ClsPopup}
}

// Placement returns the mutable popup anchor settings.
func (m *Menu) Placement() *kit.PopupPlacement {
	return &m.place
}

func menuItems(n *Menu) []kit.MenuItem {
	if n.query != "" {
		return n.filtered
	}

	return n.all
}

func menuPad(n *Menu) int {
	return kit.IRound(0.2 * float32(kit.RendererOf(n).Unit()))
} // UI_MENU_PADDING

func menuRowH(n *Menu) int {
	return kit.RendererOf(n).Unit()
}

func menuSepH(n *Menu) int {
	return kit.IRound(0.5 * float32(kit.RendererOf(n).Unit()))
}

func menuTitleH(n *Menu) int {
	if n.title != "" || n.query != "" {
		return kit.RendererOf(n).Unit()
	}

	return 0
}

func menuRowGeom(n *Menu, row int) (y, h int) {
	items := menuItems(n)

	y = menuPad(n) + menuTitleH(n)
	for i := range items {
		h = menuRowH(n)
		if menuSpecIsSep(&items[i]) {
			h = menuSepH(n)
		}
		if i == row {
			return n.Y + y, h
		}
		y += h
	}

	return n.Y + y, 0
}

func menuRowAt(n *Menu, y int) int {
	items := menuItems(n)
	for i := range items {
		ry, rh := menuRowGeom(n, i)
		if y >= ry && y < ry+rh {
			if !menuSpecIsSep(&items[i]) && items[i].Enabled != 0 {
				return i
			}

			return -1
		}
	}

	return -1
}

func menuHasIcons(items []kit.MenuItem) bool {
	for i := range items {
		if !menuSpecIsSep(&items[i]) && (items[i].Icon != 0 || items[i].Checked >= 0) {
			return true
		}
	}

	return false
}

// Measure sizes the popup for its header and visible rows.
func (n *Menu) Measure(rd *kit.Renderer) (int, int) {
	items := menuItems(n)
	uu := float32(kit.RendererOf(n).Unit())
	textW, scW := float32(0), float32(0)
	sub := false
	h := 0

	for i := range items {
		if menuSpecIsSep(&items[i]) {
			h += menuSepH(n)
			continue
		}
		h += kit.RendererOf(n).Unit()
		textW = max(textW, rd.TextWidth(items[i].Text, false))
		if items[i].Shortcut != "" {
			scW = max(scW, rd.TextWidth(items[i].Shortcut, false))
		}
		sub = sub || len(items[i].Sub) > 0
	}
	w := textW + 2*float32(kit.RendererOf(n).Pad())
	if menuHasIcons(items) {
		w += float32(kit.RendererOf(n).IconSize()) + 0.3*uu
	}
	if scW > 0 {
		w += scW + 1.5*uu
	}
	if sub {
		w += uu
	}
	if n.title != "" {
		w = max(w, rd.TextWidth(n.title, false)+2*float32(kit.RendererOf(n).Pad()))
	}
	w = max(w, 9*uu) // UI_MENU_WIDTH_MIN
	if len(items) == 0 && n.query != "" {
		h = kit.RendererOf(n).Unit() // "No results found"
	}

	return int(w) + 2*menuPad(n), max(h, kit.RendererOf(n).Unit()) + menuTitleH(n) + 2*menuPad(n)
}

func menuChildRow(n *Menu) int {
	ctx := n.Ctx()
	if ctx == nil {
		return -1
	}
	k := ctx.PopupIndex(n)
	if k >= 0 && k+1 < len(ctx.Popups) && ctx.Popups[k+1].Parent == &n.Base {
		if m := kit.As[*Menu](ctx.Popups[k+1]); m != nil {
			return m.fromRow
		}
	}

	return -1
}

func menuOpenSub(n *Menu, row int) {
	ctx := n.Ctx()
	items := menuItems(n)
	if ctx == nil || row < 0 || row >= len(items) {
		return
	}
	if len(items[row].Sub) == 0 || menuChildRow(n) == row {
		return
	}
	sub := New(items[row].Sub, Opt{})
	ry, _ := menuRowGeom(n, row)
	sub.place.SideX = n.X + n.W
	sub.place.SideY = ry - menuPad(n)
	sub.place.SideXL = n.X
	sub.fromRow = row
	ctx.OpenPopup(sub, n, n)
}

func menuRoot(n *Menu) *Menu {
	for {
		parent := kit.As[*Menu](n.Parent)
		if parent == nil {
			return n
		}
		n = parent
	}
}

func menuPick(n *Menu, row int) {
	items := menuItems(n)
	if row < 0 || row >= len(items) || menuSpecIsSep(&items[row]) || items[row].Enabled == 0 {
		return
	}
	if len(items[row].Sub) > 0 {
		menuOpenSub(n, row)

		return
	}
	ctx := n.Ctx()
	if ctx == nil {
		return
	}
	// take what we need before the menus (and their copies) are freed
	fn := items[row].Fn
	data, _ := ItemPayload(items[row])
	ref := items[row].Ref
	root := menuRoot(n)
	owner := root.Parent
	if root.query != "" {
		// a menu-search result: remembered as a recent search
		AddRecentSearch(items[row].Text)
	}
	ctx.ClosePopups()

	switch {
	case fn != nil:
		fn(data)
	case ref != nil:
		ctx.Emit(owner, kit.EvCall, ref, 0, 0)
	case owner != nil:
		if picker, ok := owner.Widget.(kit.PopupPicker); ok {
			picker.PopupPick(data)
		}
	}
}

// snprintf(full, 512, ...) clips to 511 bytes even across a UTF-8 sequence.
func clipMenuPath(s string) string {
	if len(s) > 511 {
		return s[:511]
	}

	return s
}

// menuFilterWalk appends leaves with their full path and inherited enabled state.
func menuFilterWalk(dst, items []kit.MenuItem, path string, parentEnabled bool) []kit.MenuItem {
	for _, it := range items {
		if menuSpecIsSep(&it) {
			continue
		}
		if path != "" {
			it.Text = path + " \u25b8 " + it.Text
		}
		it.Text = clipMenuPath(it.Text) // snprintf full[512]
		if !parentEnabled {
			it.Enabled = 0
		}
		if len(it.Sub) > 0 {
			dst = menuFilterWalk(dst, it.Sub, it.Text, it.Enabled != 0)
			continue
		}
		it.Sub = nil
		dst = append(dst, it)
	}

	return dst
}

func menuFilter(n *Menu) {
	kit.MenuSpecFree(n.filtered)
	n.filtered = nil
	if n.query != "" {
		// Blender's menu search: every leaf as "Menu > Sub > Item".
		all := menuFilterWalk(nil, n.all, "", true)

		search := core.NewStringSearch[int](RecentSearchesCache(), core.HeuristicLastGroup)
		for i := range all {
			search.Add(all[i].Text, i+1, 0)
		}
		found := search.Query(n.query)
		used := make([]bool, len(all))

		n.filtered = make([]kit.MenuItem, 0, len(found))
		for _, id := range found[:min(len(found), len(all))] {
			i := id - 1
			n.filtered = append(n.filtered, all[i])
			used[i] = true
		}

		for i := range all {
			if !used[i] {
				kit.MenuSpecFreeItem(&all[i])
			}
		}
	}
	n.Hot = -1
	if n.query != "" && len(n.filtered) > 0 {
		n.Hot = 0
	}
	kit.Relayout(n)
	if ctx := n.Ctx(); ctx != nil {
		ctx.ClosePopupsAfter(n)
		kit.Invalidate(n) // old size
		kit.PopupPlace(n, ctx.WinW, ctx.WinH)
	}
	kit.Invalidate(n)
}

// PointerMove tracks the hovered row and updates submenus.
func (n *Menu) PointerMove(e *kit.InputEvent) int {
	hot := menuRowAt(n, e.Y)
	if hot == n.Hot {
		return 0
	}
	n.Hot = hot
	kit.Invalidate(n)
	items := menuItems(n)
	if hot >= 0 && len(items[hot].Sub) > 0 {
		menuOpenSub(n, hot)
	} else if hot >= 0 && menuChildRow(n) >= 0 {
		n.Ctx().ClosePopupsAfter(n)
	}

	return 1
}

// Press consumes the press so selection can wait for release.
func (n *Menu) Press(e *kit.InputEvent) int {
	return 1
}

// Release picks the row under the pointer inside the menu.
func (n *Menu) Release(e *kit.InputEvent) int {
	row := menuRowAt(n, e.Y)
	if n.Contains(e.X, e.Y) && row >= 0 {
		menuPick(n, row)
	}

	return 1
}

func menuStep(n *Menu, d int) {
	items := menuItems(n)
	count := len(items)

	i := n.Hot

	for range count {
		switch {
		case i >= 0:
			i = (i + d + count) % count
		case d > 0:
			i = 0
		default:
			i = count - 1
		}
		if !menuSpecIsSep(&items[i]) && items[i].Enabled != 0 {
			n.Hot = i
			kit.Invalidate(n)

			return
		}
	}
}

func menuSearchKey(n *Menu, e *kit.InputEvent) int {
	if kit.KeysymIs(e.Keysym, "Escape") && n.query != "" {
		n.query = ""
		menuFilter(n)

		return 1
	}
	if kit.KeysymIs(e.Keysym, "BackSpace") && n.query != "" {
		l := len(n.query)
		for {
			l--
			if l <= 0 || n.query[l]&0xC0 != 0x80 {
				break
			}
		}
		n.query = n.query[:l]
		menuFilter(n)

		return 1
	}
	if e.Text != "" && e.Text[0] >= 0x20 && !kit.EvCtrl(e) && len(n.query)+len(e.Text) < 127 {
		n.query += e.Text
		menuFilter(n)

		return 1
	}

	return 0
}

// Key handles row navigation, selection and search.
func (n *Menu) Key(e *kit.InputEvent) int {
	items := menuItems(n)
	if kit.KeysymIs(e.Keysym, "Down") || kit.KeysymIs(e.Keysym, "Up") {
		if kit.KeysymIs(e.Keysym, "Down") {
			menuStep(n, 1)
		} else {
			menuStep(n, -1)
		}

		return 1
	}
	if kit.KeysymIs(e.Keysym, "Return") || kit.KeysymIs(e.Keysym, "KP_Enter") {
		menuPick(n, n.Hot)

		return 1
	}
	if kit.KeysymIs(e.Keysym, "Right") && n.Hot >= 0 && n.Hot < len(items) &&
		len(items[n.Hot].Sub) > 0 {
		menuOpenSub(n, n.Hot)

		return 1
	}
	if kit.KeysymIs(e.Keysym, "Left") && n.Parent != nil && kit.Is[*Menu](n.Parent) {
		n.Ctx().ClosePopupsAfter(n.Parent)

		return 1
	}
	// Home/End also navigate the Blender menu (upstream has them for the browser look only).
	if kit.KeysymIs(e.Keysym, "Home") || kit.KeysymIs(e.Keysym, "End") {
		n.Hot = -1
		if kit.KeysymIs(e.Keysym, "Home") {
			menuStep(n, 1)
		} else {
			menuStep(n, -1)
		}

		return 1
	}
	// typing always searches from the top menu (Blender menu search)
	return menuSearchKey(menuRoot(n), e)
}

func menuCheckIcon(rd *kit.Renderer, cx, cy float32, on bool) {
	s := kit.IRound(0.6 * float32(rd.Unit()))
	r := kit.R(int(cx-float32(s)*0.5), int(cy-float32(s)*0.5), s, s)
	state := 0
	if on {
		state = kit.STSelect
	}
	w := kit.WidgetState(&rd.Theme.Option, state)
	rd.WidgetOptionbut(&w, &r, state)
}

// Draw path separators as triangles because the UI font lacks U+25B8.
func menuTextPath(rd *kit.Renderer, x, baseline, cy float32, s string, c [4]uint8) {
	const sep = " \u25b8 "
	fc := kit.RGBA(c)

	for {
		hit := strings.Index(s, sep)
		n := len(s)
		if hit >= 0 {
			n = hit
		}
		rd.TextOut(x, baseline, s[:n], c, false)
		if hit < 0 {
			return
		}
		x += rd.TextWidthN(s, n)
		gap := rd.TextWidth(" ", false)
		tri := 0.3 * rd.FontSize()
		rd.Tria(x+gap+tri*0.4, cy, 'h', fc, tri*0.5)
		x += 2*gap + tri
		s = s[hit+len(sep):]
	}
}

// Draw paints the title or query, item rows and submenu indicators.
func (n *Menu) Draw(rd *kit.Renderer) {
	r := kit.NodeRect(n)
	rd.WidgetMenuBack(r, kit.CnrAll)
	p := menuPad(n)
	th := menuTitleH(n)
	uu := float32(kit.RendererOf(n).Unit())
	mi := &rd.Theme.MenuItem
	if n.query != "" {
		var ic [4]uint8
		copy(ic[:], mi.Text[:])
		ic[3] = 180
		rd.Icon(kit.IconsLookup("SEARCH"), float32(n.X+p)+0.2*uu+float32(kit.RendererOf(n).IconSize())*0.5,
			float32(n.Y+p)+float32(th)*0.5, &ic, 1, 0)
		qr := kit.R(n.X+p+kit.RendererOf(n).IconSize()+int(0.3*uu)-kit.RendererOf(n).Pad(), n.Y+p, n.W-2*p, th)
		rd.TextIn(qr, n.query, mi.Text, kit.AlignLeft, false)
	} else if n.title != "" {
		tr := kit.R(n.X+p, n.Y+p, n.W-2*p, th)
		rd.TextIn(tr, n.title, rd.Theme.MenuBack.Text, kit.AlignLeft, false)
	}
	items := menuItems(n)
	if len(items) == 0 && n.query != "" {
		nr := kit.R(n.X+p, n.Y+p+th, n.W-2*p, kit.RendererOf(n).Unit())
		tc := mi.Text
		tc[3] = 128
		rd.TextIn(nr, "No results found", tc, kit.AlignLeft, false)
	}
	menuDrawRows(rd, n, items, n.current)
}

func menuDrawRows(rd *kit.Renderer, n *Menu, items []kit.MenuItem, current string) {
	p := menuPad(n)
	mi := &rd.Theme.MenuItem
	icons := menuHasIcons(items)

	openChild := menuChildRow(n)
	for i := range items {
		ry, rh := menuRowGeom(n, i)
		it := &items[i]
		row := kit.R(n.X+p, ry, n.W-2*p, rh)
		if menuSpecIsSep(it) {
			rd.FillF(
				float32(row.Xmin+kit.RendererOf(n).Pad()),
				float32(ry+rh/2),
				float32(row.W()-2*kit.RendererOf(n).Pad()),
				1,
				kit.RGBAAlpha(mi.Text, 0.15),
			)
			continue
		}
		st := 0
		if it.Enabled == 0 {
			st = kit.STDisabled
		}
		if (i == n.Hot || i == openChild) && it.Enabled != 0 {
			st |= kit.STHover
		}
		if current != "" && it.Text == current {
			st |= kit.STActiveDefault // the current enum value
		}

		w := kit.WidgetStateMenuItem(mi, st)
		wr := row
		if st&(kit.STHover|kit.STActiveDefault) != 0 {
			rd.WidgetMenuItemBut(&w, &wr)
		}

		menuDrawContent(rd, n, row, it, w.Text, icons)
	}
}

func menuDrawContent(rd *kit.Renderer, n *Menu, row kit.Rect, it *kit.MenuItem, text [4]uint8, icons bool) {
	uu := float32(kit.RendererOf(n).Unit())
	ry, rh := row.Ymin, row.H()
	tx := float32(row.Xmin + kit.RendererOf(n).Pad())
	if icons {
		cx := tx + float32(kit.RendererOf(n).IconSize())*0.5 - 0.1*uu
		menuDrawIcon(rd, it, cx, float32(ry)+float32(rh)*0.5)
		tx += float32(kit.RendererOf(n).IconSize()) + 0.2*uu
	}

	rd.ClipPush(row.Xmin, row.Ymin, row.W(), rh)
	lr := kit.R(row.Xmin, ry, row.W(), rh)
	menuTextPath(rd, tx, rd.TextBaseline(lr), float32(ry)+float32(rh)*0.5, it.Text, text)
	if it.Shortcut != "" {
		sc := text
		sc[3] = uint8(float32(sc[3]) * 0.55)
		sw := rd.TextWidth(it.Shortcut, false)
		off := 0
		if len(it.Sub) > 0 {
			off = int(uu)
		}
		rd.TextOut(
			float32(row.Xmax-kit.RendererOf(n).Pad())-sw-float32(off),
			rd.TextBaseline(lr),
			it.Shortcut,
			sc,
			false,
		)
	}
	rd.ClipPop()
	if len(it.Sub) > 0 {
		ac := text
		ac[3] = uint8(float32(ac[3]) * 0.8)
		rd.Icon(kit.IconsLookup("RIGHTARROW"), float32(row.Xmax)-0.5*uu,
			float32(ry)+float32(rh)*0.5, &ac, 1, 0.6*uu)
	}
}

func menuDrawIcon(rd *kit.Renderer, it *kit.MenuItem, cx, cy float32) {
	if it.Checked >= 0 {
		menuCheckIcon(rd, cx, cy, it.Checked > 0)
	} else if it.Icon != 0 {
		alpha := float32(1)
		if it.Enabled == 0 {
			alpha = 0.5
		}
		rd.Icon(it.Icon, cx, cy, nil, alpha, 0)
	}
}

// Destroy releases both the source items and filtered results.
func (n *Menu) Destroy() {
	kit.MenuSpecFree(n.all)
	kit.MenuSpecFree(n.filtered)
}

// A11yItem reports a visible menu row to accessibility clients.
func (n *Menu) A11yItem(i int, r *kit.A11yNode) bool {
	items := menuItems(n)
	if i >= len(items) {
		return false
	}
	it := &items[i]
	if menuSpecIsSep(it) {
		return true // generic: not shown
	}
	r.Role = kit.RoleMenuItem
	if it.Checked >= 0 {
		r.Role = kit.RoleMenuItemCheckbox
	}
	r.Name = it.Text
	_, r.Description = ItemPayload(*it)
	r.Flags = kit.A11yClickable | kit.A11yFocusable
	if it.Enabled == 0 {
		r.Flags |= kit.A11yDisabled
	}
	if it.Checked >= 0 {
		r.Flags |= kit.A11yCheckable
		if it.Checked != 0 {
			r.Flags |= kit.A11yChecked
		}
	}
	if len(it.Sub) > 0 {
		r.Flags |= kit.A11yPopup | kit.A11yExpandable
		if menuChildRow(n) == i {
			r.Flags |= kit.A11yExpanded
		}
	}
	rr := MenuRowRect(n, i)
	r.X, r.Y, r.W, r.H = float32(rr.Xmin), float32(rr.Ymin), float32(rr.W()), float32(rr.H())

	return true
}

// A11yDo handles accessibility actions on a menu row.
func (n *Menu) A11yDo(item, action int) int {
	if item < 0 {
		return 0
	}
	if action == kit.A11yClick || action == kit.A11yExpand {
		menuPick(n, item)

		return 1
	}
	if action == kit.A11yFocus {
		n.Hot = item
		kit.Invalidate(n)

		return 1
	}

	return 0
}

// OpenMenu highlights the current item and places the menu at a supplied nonzero point.
func OpenMenu(ctx *kit.Context, owner kit.Widget, items []kit.MenuItem, title, current string, atX, atY int) *Menu {
	menu := New(items, Opt{Title: title, Current: current})
	if atX > kit.PlaceNone && atY > kit.PlaceNone && (atX != 0 || atY != 0) {
		pl := menu.Placement()
		pl.AtX, pl.AtY = atX, atY
	}
	ctx.OpenPopup(menu, owner, nil)

	return menu
}

type rowProvider interface {
	kit.Widget
	RowCount() int
	RowRect(int) kit.Rect
	RowText(int) string
}

// RowCount returns the number of visible actions and separators.
func (n *Menu) RowCount() int {
	return len(menuItems(n))
}

// RowRect returns the screen bounds of a visible row.
func (n *Menu) RowRect(i int) kit.Rect {
	ry, rh := menuRowGeom(n, i)
	p := menuPad(n)

	return kit.R(n.X+p, ry, n.W-2*p, rh)
}

// RowText returns a visible label or an empty string for an invalid index.
func (n *Menu) RowText(i int) string {
	items := menuItems(n)
	if i >= 0 && i < len(items) {
		return items[i].Text
	}

	return ""
}

// MenuRowCount returns the number of visible menu or pie rows.
func MenuRowCount(w kit.Widget) int {
	if p := kit.As[rowProvider](w); p != nil {
		return p.RowCount()
	}

	return 0
}

// MenuRowRect returns the screen bounds of a menu or pie item.
func MenuRowRect(w kit.Widget, i int) kit.Rect {
	if p := kit.As[rowProvider](w); p != nil {
		return p.RowRect(i)
	}

	return kit.Rect{}
}

// MenuRowText returns a menu or pie label or an empty string for an invalid index.
func MenuRowText(w kit.Widget, i int) string {
	if p := kit.As[rowProvider](w); p != nil {
		return p.RowText(i)
	}

	return ""
}
