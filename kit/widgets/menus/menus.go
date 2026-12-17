// Menus: dropdown, context, menu bar, submenus, type-to-search, pie
// menus, the popover panel, and popup placement. Faithful port of
// upstream kit/intern/kit_menus.c. The browser (<select>) look is
// deferred with the rest of the HTML controls.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package menus

import (
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/emad-elsaid/bui-go/kit"

	"github.com/emad-elsaid/bui-go/core"
)

// -- menu specs -------------------------------------------------------

func menuSpecIsSep(s *kit.MenuItem) bool {
	return s.Text == "" || s.Text == "-"
}

func openChoiceMenu(ctx *kit.Context, owner *kit.Node, items []kit.MenuItem, title, current string, x, y int) {
	if ctx.ContextMenuOpener != nil {
		ctx.ContextMenuOpener(ctx, owner, items, title, current, x, y)

		return
	}

	OpenMenu(ctx, owner, items, title, current, x, y)
}

// -- menu data --------------------------------------------------------

// MenuData is MenuData: the copies, the search results and the glyphs.
type MenuData struct {
	place    kit.PopupPlacement
	all      []kit.MenuItem
	filtered []kit.MenuItem // search results (owned)
	title    string
	current  string
	query    string
	fromRow  int // the parent menu's row that opened this submenu
}

func menuDataOf(n *kit.Node) *MenuData {
	if n == nil {
		return nil
	}
	m, _ := n.Widget.(*Menu)
	if m == nil {
		return nil
	}

	return &m.data
}

func menuItems(n *kit.Node) []kit.MenuItem {
	m := menuDataOf(n)
	if m == nil {
		return nil
	}
	if m.query != "" {
		return m.filtered
	}

	return m.all
}

func menuPad(n *kit.Node) int {
	return kit.IRound(0.2 * float32(kit.RendererOf(n).Unit()))
} // UI_MENU_PADDING

func menuRowH(n *kit.Node) int {
	return kit.RendererOf(n).Unit()
}

func menuSepH(n *kit.Node) int {
	return kit.IRound(0.5 * float32(kit.RendererOf(n).Unit()))
}

func menuTitleH(n *kit.Node) int {
	m := menuDataOf(n)
	if m != nil && (m.title != "" || m.query != "") {
		return kit.RendererOf(n).Unit()
	}

	return 0
}

func menuRowGeom(n *kit.Node, row int) (y, h int) {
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

func menuRowAt(n *kit.Node, y int) int {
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

// -- menu class -------------------------------------------------------

func menuMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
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
	m := menuDataOf(n)
	if m != nil && m.title != "" {
		w = max(w, rd.TextWidth(m.title, false)+2*float32(kit.RendererOf(n).Pad()))
	}
	w = max(w, 9*uu) // UI_MENU_WIDTH_MIN
	if len(items) == 0 && m != nil && m.query != "" {
		h = kit.RendererOf(n).Unit() // "No results found"
	}

	return int(w) + 2*menuPad(n), max(h, kit.RendererOf(n).Unit()) + menuTitleH(n) + 2*menuPad(n)
}

func menuChildRow(n *kit.Node) int {
	ctx := n.Ctx()
	if ctx == nil {
		return -1
	}
	k := ctx.PopupIndex(n)
	if k >= 0 && k+1 < len(ctx.Popups) && ctx.Popups[k+1].Parent == n {
		if m := menuDataOf(ctx.Popups[k+1]); m != nil {
			return m.fromRow
		}
	}

	return -1
}

func menuOpenSub(n *kit.Node, row int) {
	ctx := n.Ctx()
	items := menuItems(n)
	if ctx == nil || row < 0 || row >= len(items) {
		return
	}
	if len(items[row].Sub) == 0 || menuChildRow(n) == row {
		return
	}
	sub := NewMenu(items[row].Sub, "", "").BaseWidget()
	ry, _ := menuRowGeom(n, row)
	m := menuDataOf(sub)
	m.place.SideX = n.X + n.W
	m.place.SideY = ry - menuPad(n)
	m.place.SideXL = n.X
	m.fromRow = row
	ctx.OpenPopup(sub, n, n)
}

func menuRoot(n *kit.Node) *kit.Node {
	for n.Parent != nil && kit.Is[*Menu](n.Parent) {
		n = n.Parent
	}

	return n
}

func menuPick(n *kit.Node, row int) {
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
	data := items[row].Data
	ref := items[row].Ref
	owner := menuRoot(n).Parent
	if m := menuDataOf(menuRoot(n)); m != nil && m.query != "" {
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

// clipMenuPath is snprintf(full, 512, ...): the path buffer's 511 bytes,
// a byte cut that may split a UTF-8 sequence exactly as C does.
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

func menuFilter(n *kit.Node) {
	m := menuDataOf(n)
	if m == nil {
		return
	}
	kit.MenuSpecFree(m.filtered)
	m.filtered = nil
	if m.query != "" {
		// Blender's menu search: every leaf as "Menu > Sub > Item".
		all := menuFilterWalk(nil, m.all, "", true)

		search := core.NewStringSearch[int](RecentSearchesCache(), core.HeuristicLastGroup)
		for i := range all {
			search.Add(all[i].Text, i+1, 0)
		}
		found := search.Query(m.query)
		used := make([]bool, len(all))

		m.filtered = make([]kit.MenuItem, 0, len(found))
		for _, id := range found[:min(len(found), len(all))] {
			i := id - 1
			m.filtered = append(m.filtered, all[i])
			used[i] = true
		}

		for i := range all {
			if !used[i] {
				kit.MenuSpecFreeItem(&all[i])
			}
		}
	}
	n.Hot = -1
	if m.query != "" && len(m.filtered) > 0 {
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

func menuPointerMove(n *kit.Node, e *kit.InputEvent) int {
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

func menuPress(n *kit.Node, e *kit.InputEvent) int {
	return 1
}

func menuRelease(n *kit.Node, e *kit.InputEvent) int {
	row := menuRowAt(n, e.Y)
	if n.Contains(e.X, e.Y) && row >= 0 {
		menuPick(n, row)
	}

	return 1
}

func menuStep(n *kit.Node, d int) {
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

func menuSearchKey(n *kit.Node, e *kit.InputEvent) int {
	m := menuDataOf(n)
	if m == nil {
		return 0
	}
	if kit.KeysymIs(e.Keysym, "Escape") && m.query != "" {
		m.query = ""
		menuFilter(n)

		return 1
	}
	if kit.KeysymIs(e.Keysym, "BackSpace") && m.query != "" {
		l := len(m.query)
		for {
			l--
			if l <= 0 || m.query[l]&0xC0 != 0x80 {
				break
			}
		}
		m.query = m.query[:l]
		menuFilter(n)

		return 1
	}
	if e.Text != "" && e.Text[0] >= 0x20 && !kit.EvCtrl(e) && len(m.query)+len(e.Text) < 127 {
		m.query += e.Text
		menuFilter(n)

		return 1
	}

	return 0
}

func menuKey(n *kit.Node, e *kit.InputEvent) int {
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

// menuTextPath is menu_text_path: search results read "Menu > Item" and
// the separators are drawn as small triangles (the UI font has no U+25B8).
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

func menuDraw(rd *kit.Renderer, n *kit.Node) {
	m := menuDataOf(n)
	if m == nil {
		return
	}
	r := kit.NodeRect(n)
	rd.WidgetMenuBack(r, kit.CnrAll)
	p := menuPad(n)
	th := menuTitleH(n)
	uu := float32(kit.RendererOf(n).Unit())
	mi := &rd.Theme.MenuItem
	if m.query != "" {
		var ic [4]uint8
		copy(ic[:], mi.Text[:])
		ic[3] = 180
		rd.Icon(kit.IconsLookup("SEARCH"), float32(n.X+p)+0.2*uu+float32(kit.RendererOf(n).IconSize())*0.5,
			float32(n.Y+p)+float32(th)*0.5, &ic, 1, 0)
		qr := kit.R(n.X+p+kit.RendererOf(n).IconSize()+int(0.3*uu)-kit.RendererOf(n).Pad(), n.Y+p, n.W-2*p, th)
		rd.TextIn(qr, m.query, mi.Text, kit.AlignLeft, false)
	} else if m.title != "" {
		tr := kit.R(n.X+p, n.Y+p, n.W-2*p, th)
		rd.TextIn(tr, m.title, rd.Theme.MenuBack.Text, kit.AlignLeft, false)
	}
	items := menuItems(n)
	if len(items) == 0 && m.query != "" {
		nr := kit.R(n.X+p, n.Y+p+th, n.W-2*p, kit.RendererOf(n).Unit())
		tc := mi.Text
		tc[3] = 128
		rd.TextIn(nr, "No results found", tc, kit.AlignLeft, false)
	}
	menuDrawRows(rd, n, items, m.current)
}

func menuDrawRows(rd *kit.Renderer, n *kit.Node, items []kit.MenuItem, current string) {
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

func menuDrawContent(rd *kit.Renderer, n *kit.Node, row kit.Rect, it *kit.MenuItem, text [4]uint8, icons bool) {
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

func menuDestroy(n *kit.Node) {
	m := menuDataOf(n)
	if m == nil {
		return
	}
	kit.MenuSpecFree(m.all)
	kit.MenuSpecFree(m.filtered)
}

// Menu presents searchable rows with optional nested submenus.
type Menu struct {
	kit.Base
	data MenuData
}

// NewMenu is bk_menu_new: the items are copied (refs retained).
func NewMenu(items []kit.MenuItem, title, current string) *Menu {
	w := &Menu{}
	n := kit.InitBase(w)
	m := &w.data
	m.all = kit.MenuSpecCopy(items)
	m.title, m.current, m.fromRow = title, current, -1
	m.place.Reset()
	n.Hot = -1
	if current != "" {
		for i := range items {
			if !menuSpecIsSep(&items[i]) && items[i].Text == current {
				n.Hot = i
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
	return &m.data.place
}

// Measure sizes the popup for its header and visible rows.
func (m *Menu) Measure(rd *kit.Renderer) (int, int) {
	return menuMeasure(rd, m.BaseWidget())
}

// PointerMove tracks the hovered row and updates submenus.
func (m *Menu) PointerMove(e *kit.InputEvent) int {
	return menuPointerMove(m.BaseWidget(), e)
}

// Press consumes the press so selection can wait for release.
func (m *Menu) Press(e *kit.InputEvent) int {
	return menuPress(m.BaseWidget(), e)
}

// Release picks the row under the pointer inside the menu.
func (m *Menu) Release(e *kit.InputEvent) int {
	return menuRelease(m.BaseWidget(), e)
}

// Key handles row navigation, selection and search.
func (m *Menu) Key(e *kit.InputEvent) int {
	return menuKey(m.BaseWidget(), e)
}

// Draw paints the title or query, item rows and submenu indicators.
func (m *Menu) Draw(rd *kit.Renderer) {
	menuDraw(rd, m.BaseWidget())
}

// Destroy releases both the source items and filtered results.
func (m *Menu) Destroy() {
	menuDestroy(m.BaseWidget())
}

// A11yItem reports a visible menu row to accessibility clients.
func (m *Menu) A11yItem(i int, r *kit.A11yNode) bool {
	return menuA11yItem(m.BaseWidget(), i, r)
}

// A11yDo handles accessibility actions on a menu row.
func (m *Menu) A11yDo(item, action int) int {
	return menuA11yDo(m.BaseWidget(), item, action)
}

// OpenMenu is BK_open_menu: open a menu for `owner`, with the current
// item highlighted. A non-zero point places it there (context menus).
func OpenMenu(ctx *kit.Context, owner *kit.Node, items []kit.MenuItem, title, current string, atX, atY int) *kit.Node {
	menu := NewMenu(items, title, current).BaseWidget()
	if atX > kit.PlaceNone && atY > kit.PlaceNone && (atX != 0 || atY != 0) {
		pl := kit.PopupPlaceOf(menu)
		pl.AtX, pl.AtY = atX, atY
	}
	ctx.OpenPopup(menu, owner, nil)

	return menu
}

// MenuRowCount is BK_menu_row_count.
func MenuRowCount(menu *kit.Node) int {
	if menu == nil {
		return 0
	}
	if kit.Is[*Pie](menu) {
		if p := PieDataOf(menu); p != nil {
			return len(p.menu.all)
		}

		return 0
	}
	if kit.Is[*Menu](menu) {
		return len(menuItems(menu))
	}

	return 0
}

// MenuRowRect is BK_menu_row_rect.
func MenuRowRect(menu *kit.Node, i int) kit.Rect {
	if menu == nil {
		return kit.Rect{}
	}
	rd := kit.CtxRenderer(menu.Ctx())
	if kit.Is[*Pie](menu) {
		return pieItemRect(rd, menu, i)
	}
	ry, rh := menuRowGeom(menu, i)
	p := menuPad(menu)

	return kit.R(menu.X+p, ry, menu.W-2*p, rh)
}

// MenuRowText is BK_menu_row_text.
func MenuRowText(menu *kit.Node, i int) string {
	var items []kit.MenuItem
	if menu != nil && kit.Is[*Pie](menu) {
		if p := PieDataOf(menu); p != nil {
			items = p.menu.all
		}
	} else if menu != nil && kit.Is[*Menu](menu) {
		items = menuItems(menu)
	}
	if i >= 0 && i < len(items) {
		return items[i].Text
	}

	return ""
}

// -- pie menu ---------------------------------------------------------
// Blender order: W, E, S, N, NW, NE, SW, SE.

// RadialDirection (N=0, NE, E, SE, S, SW, W, NW, clockwise) of the i-th
// item (radial_dir_order); angles in degrees, y-up.
var (
	gPieRdir  = [8]int{6, 2, 4, 0, 7, 1, 5, 3}
	gPieAngle = [8]float32{90, 45, 0, 315, 270, 225, 180, 135}
)

const (
	pieTapTimeoutS      = 0.2  // U.pie_tap_timeout (20 cs)
	pieMaxItems         = 8    // PIE_MAX_ITEMS
	pieAnimationTimeS   = 0.06 // U.pie_animation_timeout (6 cs)
	pieClickThresholdSq = 50.0
)

// PieData is PieData: the items plus the pointer direction and style.
type PieData struct {
	menu       MenuData // items in menu.all
	cx, cy     float32
	atX, atY   int
	initX      int // pie_center_init: the pointer at open
	initY      int
	dir        [2]float32        // normalized pointer direction, y-up
	dirValid   bool              // !(flags & PIE_INVALID_DIR)
	clickStyle bool              // pick on click, not on the key release
	dragStyle  bool              // moved, so a quick release still picks
	key        string            // the key that opened the pie
	accel      [pieMaxItems]rune // Button.menu_key: a letter, or 0
	opened     float64           // seconds at open
}

// PieDataOf returns the radial menu state or nil for a non-pie node.
func PieDataOf(n *kit.Node) *PieData {
	if n == nil {
		return nil
	}
	p, _ := n.Widget.(*Pie)
	if p == nil {
		return nil
	}

	return &p.data
}

// pieRdirVec is button_pie_dir: the unit vector of a RadialDirection.
func pieRdirVec(rdir int) [2]float32 {
	a := float64(gPieAngle[rdir]) * math.Pi / 180

	return [2]float32{float32(math.Cos(a)), float32(math.Sin(a))}
}

func pieRadius(n *kit.Node) float32 {
	return 100 * kit.RendererOf(n).Scale()
} // U.pie_menu_radius * UI_SCALE_FAC

func pieThreshold(n *kit.Node) float32 {
	return 12 * kit.RendererOf(n).Scale()
} // U.pie_menu_threshold * UI_SCALE_FAC

// pieItemRect is LayoutRadial::resolve_impl: buttons 1.5 units tall and
// 1.5 units wider, on the pie radius; edges align to the circle.
func pieItemRect(rd *kit.Renderer, n *kit.Node, i int) kit.Rect {
	pd := PieDataOf(n)
	if pd == nil || i < 0 || i >= len(pd.menu.all) {
		return kit.Rect{}
	}
	it := &pd.menu.all[i]
	uu := float32(kit.RendererOf(n).Unit())
	w := rd.TextWidth(it.Text, false) + 2*float32(kit.RendererOf(n).Pad())
	if it.Icon != 0 {
		w += float32(kit.RendererOf(n).IconSize()) + 0.3*uu
	}
	w = max(w, 3*uu) + 1.5*uu
	h := 1.5 * uu

	vec := pieRdirVec(gPieRdir[i])
	fx := float32(-0.5)
	if vec[0] > 0.01 {
		fx = 0
	} else if vec[0] < -0.01 {
		fx = -1
	}
	fy := float32(-0.5)
	if vec[1] > 0.99 {
		fy = 0
	} else if vec[1] < -0.99 {
		fy = -1
	}

	// the item's center moves out from the pie center by n.anim
	fac := n.Anim
	x := pd.cx + (vec[0]*pieRadius(n)+(fx+0.5)*w)*fac - 0.5*w
	yUp := (vec[1]*pieRadius(n)+(fy+0.5)*h)*fac - 0.5*h

	return kit.R(int(x), int(pd.cy-yUp-h), int(w), int(h))
}

// pieIsectSeg is but_isect_pie_seg: an item owns the pointer direction
// within 45 degrees when closer than the adjacent direction.
func pieIsectSeg(pd *PieData, i, mask int) bool {
	if !pd.dirValid {
		return false
	}
	const angle4thCos = float32(0.70710678) // M_SQRT1_2
	const angle8thCos = float32(0.9238795)
	const eps = float32(1e-4)
	rd := gPieRdir[i]
	bd := pieRdirVec(rd)
	c := bd[0]*pd.dir[0] + bd[1]*pd.dir[1]
	if c < angle4thCos-eps {
		return false
	}
	if c > angle8thCos+eps {
		return true
	}
	// angle_signed_v2v2(but_dir, pie_dir) < 0 -> counter-clockwise neighbours
	perp := bd[1]*pd.dir[0] - bd[0]*pd.dir[1]
	prev := float32(math.Atan2(float64(perp), float64(c))) < 0
	adj8 := (rd + 1) % 8
	if prev {
		adj8 = (rd + 7) % 8
	}
	adj4 := (adj8 + 1) % 8
	if prev {
		adj4 = (adj8 + 7) % 8
	}
	adj := adj4
	if mask&(1<<uint(adj8)) != 0 {
		adj = adj8
	}
	ad := pieRdirVec(adj)
	ca := ad[0]*pd.dir[0] + ad[1]*pd.dir[1]
	if c == ca {
		return rd > adj
	}

	return c > ca
}

// pieDirHot is ui_block_calc_pie_segment + ui_but_find_mouse_over:
// outside the threshold dead zone, the item owning the pointer direction.
func pieDirHot(n *kit.Node, x, y int) int {
	pd := PieDataOf(n)
	count := len(pd.menu.all)
	dx := float32(x) - pd.cx
	dy := pd.cy - float32(y) // y-up
	length := float32(math.Hypot(float64(dx), float64(dy)))
	pd.dirValid = length >= pieThreshold(n)
	if length > 0 {
		pd.dir[0] = dx / length
		pd.dir[1] = dy / length
	}

	mask := 0
	for i := range count {
		mask |= 1 << uint(gPieRdir[i])
	}

	for i := range count {
		if pieIsectSeg(pd, i, mask) {
			return i
		}
	}

	return -1
}

func pieArrange(n *kit.Node) {
	pd := PieDataOf(n)
	if pd == nil {
		return
	}
	r := pieRadius(n)
	uu := float32(kit.RendererOf(n).Unit())
	mx, my := r+6*uu, r+2.5*uu
	ax := float32(n.W) * 0.5
	if pd.atX > kit.PlaceNone {
		ax = float32(pd.atX)
	}
	ay := float32(n.H) * 0.5
	if pd.atY > kit.PlaceNone {
		ay = float32(pd.atY)
	}
	pd.cx = max(mx, min(float32(n.W)-mx, ax))
	pd.cy = max(my, min(float32(n.H)-my, ay))
}

func pieHit(n *kit.Node, x, y int) *kit.Node {
	return n
}

func piePick(n *kit.Node, i int) {
	pd := PieDataOf(n)
	ctx := n.Ctx()
	if ctx == nil {
		return
	}
	if i < 0 || i >= len(pd.menu.all) || pd.menu.all[i].Enabled == 0 {
		ctx.ClosePopups()

		return
	}
	if len(pd.menu.all[i].Sub) > 0 {
		// the sub-pie opens at the pointer, titled by its item
		sub := kit.MenuSpecCopy(pd.menu.all[i].Sub)
		title := pd.menu.all[i].Text
		ctx.ClosePopups()
		OpenPie(ctx, sub, title, kit.PlaceNone, kit.PlaceNone)
		kit.MenuSpecFree(sub)

		return
	}
	fn := pd.menu.all[i].Fn
	data := pd.menu.all[i].Data
	ref := pd.menu.all[i].Ref
	ctx.ClosePopups()

	switch {
	case fn != nil:
		fn(data)
	case ref != nil:
		ctx.Emit(nil, kit.EvCall, ref, 0, 0)
	}
}

func piePointerMove(n *kit.Node, e *kit.InputEvent) int {
	pd := PieDataOf(n)
	ix := float32(e.X - pd.initX)
	iy := float32(e.Y - pd.initY)
	if !pd.clickStyle && ix*ix+iy*iy > pieClickThresholdSq {
		pd.dragStyle = true
	}
	wasValid := pd.dirValid
	hot := pieDirHot(n, e.X, e.Y)
	// the center sector tracks the pointer direction
	if hot != n.Hot || pd.dirValid || wasValid {
		n.Hot = hot
		kit.Invalidate(n)

		return 1
	}

	return 0
}

// pieDrawDisk is draw_disk_shaded (unshaded): an annulus sector as one
// even-odd polygon (y-up, like BL).
func pieDrawDisk(rd *kit.Renderer, cx, cy, start, angle, rIn, rOut float32, c [4]float32) {
	const subd = 40

	pts := make([][2]float32, 2*(subd+1))
	for i := 0; i <= subd; i++ {
		a := float64(start + angle*float32(i)/subd)
		ca, sa := float32(math.Cos(a)), float32(math.Sin(a))
		pts[i] = [2]float32{cx + rOut*ca, cy - rOut*sa}
		pts[2*subd+1-i] = [2]float32{cx + rIn*ca, cy - rIn*sa}
	}
	rd.R.Polygon(pts, c)
}

func piePress(n *kit.Node, e *kit.InputEvent) int {
	piePick(n, pieDirHot(n, e.X, e.Y))

	return 1
}

func pieKey(n *kit.Node, e *kit.InputEvent) int {
	pd := PieDataOf(n)
	if !pd.clickStyle && kit.KeysymIs(e.Keysym, pd.key) {
		return 1 // auto-repeat of the held pie key
	}
	// CASE_NUM_TO_DIR: the number keys are the numpad's directions
	numRdir := [10]int{-1, 5, 4, 3, 6, -1, 2, 7, 0, 1}
	if len(e.Text) == 1 && e.Text[0] >= '1' && e.Text[0] <= '9' {
		rdir := numRdir[e.Text[0]-'0']
		for i := range pd.menu.all {
			if rdir >= 0 && gPieRdir[i] == rdir {
				piePick(n, i) // block_pie_dir_activate

				return 1
			}
		}

		return 1
	}
	// EVT_AKEY..ZKEY with no modifier but Alt: the item with that menu key
	if e.Mods&(kit.Shift|kit.Ctrl) == 0 {
		ch, size := utf8.DecodeRuneInString(e.Text)
		if size > 0 && size == len(e.Text) && unicode.IsLetter(ch) {
			ch = unicode.ToLower(ch)
			for i := range pd.menu.all {
				if pd.accel[i] == ch {
					piePick(n, i)

					return 1
				}
			}

			return 1
		}
	}
	if kit.KeysymIs(e.Keysym, "Return") || kit.KeysymIs(e.Keysym, "KP_Enter") {
		piePick(n, n.Hot)

		return 1
	}

	return 0
}

// KeyUp is pie_handler's release: a quick tap without a drag keeps
// the pie open as a click pie; a later release picks.
func pieKeyUp(n *kit.Node, e *kit.InputEvent) int {
	pd := PieDataOf(n)
	if pd.clickStyle || !kit.KeysymIs(e.Keysym, pd.key) {
		return 0
	}
	if kit.NowSeconds()-pd.opened < pieTapTimeoutS && !pd.dragStyle {
		pd.clickStyle = true

		return 1
	}
	piePick(n, pieDirHot(n, e.X, e.Y))

	return 1
}

// pieSetKeyaccels is menu_block_set_keyaccels: the first free first
// letter of a word, then in a second pass any free letter.
func pieSetKeyaccels(pd *PieData) {
	used := make(map[rune]struct{}, pieMaxItems)

	for pass := range 2 {
		for i := range pd.menu.all {
			s := pd.menu.all[i].Text
			if pd.accel[i] != 0 || s == "" || s == "-" {
				continue
			}

			if c := pieUnusedLetter(s, used, pass == 0); c != 0 {
				used[c] = struct{}{}
				pd.accel[i] = c
			}
		}
	}
}

func pieUnusedLetter(text string, used map[rune]struct{}, initialsOnly bool) rune {
	inWord := false
	for _, c := range text {
		initial := !inWord
		inWord = unicode.IsLetter(c)
		if !inWord || (initialsOnly && !initial) {
			continue
		}
		c = unicode.ToLower(c)
		if _, exists := used[c]; !exists {
			return c
		}
	}

	return 0
}

// pieAccelRange returns the byte range of the accelerator rune.
func pieAccelRange(text string, accel rune) (int, int) {
	if accel == 0 {
		return -1, -1
	}

	accel = unicode.ToLower(accel)
	for i, r := range text {
		if unicode.ToLower(r) == accel {
			return i, i + utf8.RuneLen(r)
		}
	}

	return -1, -1
}

func pieDraw(rd *kit.Renderer, n *kit.Node) {
	pd := PieDataOf(n)
	if pd == nil {
		return
	}
	uu := float32(kit.RendererOf(n).Unit())
	pieDrawCenter(rd, n, pd, uu)
	pieDrawItems(rd, n, pd, uu)
}

func pieDrawCenter(rd *kit.Renderer, n *kit.Node, pd *PieData, uu float32) {
	var c [4]float32
	// draw_pie_center: ring between the threshold and threshold + 7,
	// the pointer direction's sector in inner_sel, outline circles.
	rIn, rOut := pieThreshold(n), (12+7)*kit.RendererOf(n).Scale()
	c = kit.RGBA(rd.Theme.PieMenu.Inner)
	pieDrawDisk(rd, pd.cx, pd.cy, 0, 2*float32(math.Pi), rIn, rOut, c)
	if pd.dirValid {
		mask := 0
		for i := range pd.menu.all {
			mask |= 1 << uint(gPieRdir[i])
		}
		hasAligned := mask&0x55 != 0
		hasDiagonal := mask&0xAA != 0
		rng := float32(math.Pi) / 2
		if hasAligned && hasDiagonal {
			rng = float32(math.Pi) / 4
		}
		angle := float32(math.Atan2(float64(pd.dir[1]), float64(pd.dir[0])))
		c = kit.RGBA(rd.Theme.PieMenu.InnerSel)
		pieDrawDisk(rd, pd.cx, pd.cy, angle-rng/2, rng, rIn, rOut, c)
	}
	c = kit.RGBA(rd.Theme.PieMenu.Outline)
	rd.R.Ellipse(pd.cx, pd.cy, rIn, rIn, 1, c)
	rd.R.Ellipse(pd.cx, pd.cy, rOut, rOut, 1, c)
	if pd.menu.title != "" {
		// LayoutRootPieMenu: the title bottom at threshold + 9 above the center
		tw := rd.TextWidth(pd.menu.title, false) + 2*float32(kit.RendererOf(n).Pad())
		tr := kit.R(int(pd.cx-tw*0.5), int(pd.cy-(12+9)*kit.RendererOf(n).Scale()-uu), int(tw), int(uu))
		rd.WidgetMenuBack(tr, kit.CnrAll)
		rd.TextIn(tr, pd.menu.title, rd.Theme.MenuBack.Text, kit.AlignCenter, false)
	}
}

func pieDrawItems(rd *kit.Renderer, n *kit.Node, pd *PieData, uu float32) {
	for i := range pd.menu.all {
		r := pieItemRect(rd, n, i)
		it := &pd.menu.all[i]
		st := 0
		if i == n.Hot {
			st |= kit.STHover
		}
		if it.Enabled == 0 {
			st |= kit.STDisabled
		}
		w := rd.Theme.PieMenu
		// widget_state_pie_menu_item
		if st&kit.STHover != 0 {
			copy(w.Text[:3], w.TextSel[:3])
			copy(w.Inner[:], w.Item[:])
		}
		if n.Anim < 1 { // widget_menu_pie_itembut: alphafac while animating
			w.Inner[3] = uint8(float32(w.Inner[3]) * n.Anim)
			w.InnerSel[3] = uint8(float32(w.InnerSel[3]) * n.Anim)
			w.Item[3] = uint8(float32(w.Item[3]) * n.Anim)
			w.Text[3] = uint8(float32(w.Text[3]) * n.Anim)
			w.TextSel[3] = uint8(float32(w.TextSel[3]) * n.Anim)
			w.Outline[3] = uint8(float32(w.Outline[3]) * n.Anim)
		} else {
			rd.ShadowRect(r, kit.WidgetRadius(&w))
		}
		wr := r
		rd.WidgetBut(&w, wr, 0, kit.CnrAll)
		start, end := pieAccelRange(it.Text, pd.accel[i])
		rd.TextUnderlineRange(start, end)
		if it.Icon != 0 && it.Text != "" {
			// BUT_ICON_LEFT pie item (widget_draw_text_icon)
			is := float32(kit.RendererOf(n).IconSize())
			x0 := float32(r.Xmin) + 0.3*uu
			alpha := float32(1)
			if it.Enabled == 0 {
				alpha = 0.5
			}
			rd.Icon(it.Icon, x0+4*kit.RendererOf(n).Scale()+is*0.5, float32(r.Ymin)+float32(r.H())*0.5, nil, alpha, 0)
			tr := r
			tr.Xmin = int(x0 + is + 2*kit.RendererOf(n).Scale())
			rd.TextIn(tr, it.Text, w.Text, kit.AlignCenter, false)
		} else {
			rd.TextIcon(r, it.Text, it.Icon, w.Text, kit.AlignCenter, it.Enabled != 0)
		}
		rd.TextUnderline(-1)
	}
}

func pieDestroy(n *kit.Node) {
	pd := PieDataOf(n)
	if pd == nil {
		return
	}
	kit.MenuSpecFree(pd.menu.all)
}

// Pie arranges up to eight actions around a central dead zone.
type Pie struct {
	kit.Base
	data PieData
}

// WidgetInfo marks the radial menu as an animated interactive popup.
func (*Pie) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:     "pie",
		A11yRole: kit.RoleMenu,
		Flags:    kit.ClsInteractive | kit.ClsPopup,
		AnimTime: pieAnimationTimeS,
	}
}

// Placement returns the mutable anchor settings for the radial menu.
func (p *Pie) Placement() *kit.PopupPlacement {
	return &p.data.menu.place
}

// FullWindow requests a popup covering the entire window.
func (*Pie) FullWindow() {}

// Arrange clamps the menu center to leave room for radial items.
func (p *Pie) Arrange(rd *kit.Renderer) {
	pieArrange(p.BaseWidget())
}

// Hit routes the entire popup area to the pie menu.
func (p *Pie) Hit(x, y int) *kit.Node {
	return pieHit(p.BaseWidget(), x, y)
}

// PointerMove tracks the pointer direction and highlights its sector.
func (p *Pie) PointerMove(e *kit.InputEvent) int {
	return piePointerMove(p.BaseWidget(), e)
}

// Press picks the sector in the pointer direction.
func (p *Pie) Press(e *kit.InputEvent) int {
	return piePress(p.BaseWidget(), e)
}

// Key handles directional number keys and letter accelerators.
func (p *Pie) Key(e *kit.InputEvent) int {
	return pieKey(p.BaseWidget(), e)
}

// KeyUp switches a quick tap to click mode or confirms the held selection.
func (p *Pie) KeyUp(e *kit.InputEvent) int {
	return pieKeyUp(p.BaseWidget(), e)
}

// Draw paints the direction ring, title and animated radial buttons.
func (p *Pie) Draw(rd *kit.Renderer) {
	pieDraw(rd, p.BaseWidget())
}

// Destroy releases the radial menu items.
func (p *Pie) Destroy() {
	pieDestroy(p.BaseWidget())
}

// OpenPie is BK_open_pie: past pieMaxItems the last slot is "More" with
// the rest. atX/atY PlaceNone puts the pie at the pointer.
func OpenPie(ctx *kit.Context, items []kit.MenuItem, title string, atX, atY int) *kit.Node {
	at := atX > kit.PlaceNone && atY > kit.PlaceNone
	if len(items) > pieMaxItems {
		// pie_menu_level_create: the last slot is "More" with the rest
		level := make([]kit.MenuItem, pieMaxItems)
		copy(level, items[:pieMaxItems-1])
		level[pieMaxItems-1] = kit.MenuItem{
			Text: "More", Icon: kit.IconsLookup("PLUS"), Checked: -1, Enabled: 1,
			Sub: items[pieMaxItems-1:],
		}
		items = level
	}
	w := &Pie{}
	pie := kit.InitBase(w)
	pd := &w.data
	pd.menu.place.Reset()
	pd.menu.all = kit.MenuSpecCopy(items)
	pd.menu.title = title
	pieSetKeyaccels(pd)
	if at {
		pd.atX, pd.atY = atX, atY
	} else {
		pd.atX, pd.atY = ctx.PointerX, ctx.PointerY
	}
	pd.initX, pd.initY = ctx.PointerX, ctx.PointerY
	// pie_menu_begin: opened while a key is down, its release picks
	pd.key = ctx.KeyHeld
	pd.clickStyle = pd.key == ""
	pd.opened = kit.NowSeconds()
	pie.Hot = -1
	pie.Anim = 0 // items grow out of the center (none with reduced motion)
	ctx.OpenPopup(pie, ctx.Root, nil)
	ctx.AnimBegin(pie)

	return pie
}

// Menu: the rows as menu items, and a reader picking or focusing one.
func menuA11yItem(n *kit.Node, i int, r *kit.A11yNode) bool {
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
	r.Description = it.Shortcut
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

func menuA11yDo(n *kit.Node, item, action int) int {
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
