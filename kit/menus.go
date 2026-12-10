// Menus: dropdown, context, menu bar, submenus, type-to-search, pie
// menus, the popover panel, and popup placement. Faithful port of
// upstream kit/intern/kit_menus.c. The browser (<select>) look is
// deferred with the rest of the HTML controls.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"math"
	"strings"

	"github.com/emad-elsaid/bui-go/core"
)

// placeNone is PLACE_NONE: the placement fields' "unset" sentinel.
const placeNone = -100000

// PlaceNone is the public spelling of PLACE_NONE: pass it to OpenPie to
// open at the pointer.
const PlaceNone = placeNone

// PopupPlacement is BKPopupPlace: where a popup goes. At is a point
// (context menus), Side is beside a parent menu's row; neither means
// below the owner.
type PopupPlacement struct {
	AtX, AtY     int
	SideX, SideY int
	SideXL       int
}

func (pl *PopupPlacement) init() {
	pl.AtX, pl.AtY = placeNone, placeNone
	pl.SideX, pl.SideY, pl.SideXL = placeNone, placeNone, placeNone
}

// placeable is a popup class's ext data carrying its placement.
type placeable interface{ popupPlace() *PopupPlacement }

func popupPlaceOf(n *Node) *PopupPlacement {
	if p, ok := n.Ext.(placeable); ok {
		return p.popupPlace()
	}
	return nil
}

// PopupPlace is bk_popup_place: measure the popup and put it on screen.
func PopupPlace(p *Node, winW, winH int) {
	rd := CtxRenderer(p.Ctx())
	if SameClass(p, pieClass) {
		Arrange(p, 0, 0, winW, winH, rd)
		return
	}
	pl := popupPlaceOf(p)
	if pl == nil {
		return
	}
	w, h := Natural(p, rd)
	var x, y int
	o := p.Parent
	switch {
	case pl.SideX != placeNone: // submenu beside its row
		if pl.SideX+w <= winW {
			x = pl.SideX
		} else {
			x = max(0, pl.SideXL-w)
		}
		y = max(0, min(pl.SideY, winH-h))
	case pl.AtX != placeNone: // at a point (context menus)
		x = max(0, min(pl.AtX, winW-w))
		y = pl.AtY
		if y+h > winH {
			y = max(0, y-h)
		}
	default: // below the owner; flipped above when there is no room
		if o != nil {
			w = max(w, o.W)
		}
		var ox, oy, oh int
		if o != nil {
			ox, oy, oh = o.X, o.Y, o.H
		}
		y = oy + oh
		if y+h > winH && oy-h >= 0 {
			y = oy - h
		}
		x = max(0, min(ox, winW-w))
	}
	Arrange(p, x, y, w, h, rd)
}

// -- menu specs -------------------------------------------------------

func menuSpecIsSep(s *MenuItem) bool { return s.Text == "" || s.Text == "-" }

func MenuSpecCopy(items []MenuItem) []MenuItem {
	if len(items) == 0 {
		return nil
	}
	out := make([]MenuItem, len(items))
	for i := range items {
		out[i] = items[i]
		if out[i].Text == "" {
			out[i].Text = "-"
		}
		if len(items[i].Sub) > 0 {
			out[i].Sub = MenuSpecCopy(items[i].Sub)
		}
	}
	return out
}

// SetMenuItems stores a menu button's items through the class's MenuItemOwner hook.
func SetMenuItems(n *Node, items []MenuItem) {
	if n == nil {
		return
	}
	n.Class.SetMenuItems(n, items)
}

func MenuSpecFreeItem(it *MenuItem) {
	MenuSpecFree(it.Sub)
}

func MenuSpecFree(items []MenuItem) {
	for i := range items {
		MenuSpecFreeItem(&items[i])
	}
}

// -- menu data --------------------------------------------------------

// MenuData is MenuData: the copies, the search results and the glyphs.
type MenuData struct {
	place    PopupPlacement
	all      []MenuItem
	filtered []MenuItem // search results (owned)
	title    string
	current  string
	query    string
	fromRow  int // the parent menu's row that opened this submenu
}

func (d *MenuData) popupPlace() *PopupPlacement { return &d.place }

func menuDataOf(n *Node) *MenuData {
	d, _ := n.Ext.(*MenuData)
	return d
}

func menuItems(n *Node) []MenuItem {
	m := menuDataOf(n)
	if m == nil {
		return nil
	}
	if m.query != "" {
		return m.filtered
	}
	return m.all
}

func menuPad(n *Node) int { return IRound(0.2 * float32(Unit())) } // UI_MENU_PADDING

func menuRowH(n *Node) int { return Unit() }

func menuSepH(n *Node) int { return IRound(0.5 * float32(Unit())) }

func menuTitleH(n *Node) int {
	m := menuDataOf(n)
	if m != nil && (m.title != "" || m.query != "") {
		return Unit()
	}
	return 0
}

func menuRowGeom(n *Node, row int) (y, h int) {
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

func menuRowAt(n *Node, y int) int {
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

func menuHasIcons(items []MenuItem) bool {
	for i := range items {
		if !menuSpecIsSep(&items[i]) && (items[i].Icon != 0 || items[i].Checked >= 0) {
			return true
		}
	}
	return false
}

// -- menu class -------------------------------------------------------

func (rd *Renderer) menuMeasure(n *Node) (int, int) {
	items := menuItems(n)
	uu := float32(Unit())
	textW, scW := float32(0), float32(0)
	sub := false
	h := 0
	for i := range items {
		if menuSpecIsSep(&items[i]) {
			h += menuSepH(n)
			continue
		}
		h += Unit()
		textW = max(textW, rd.TextWidth(items[i].Text, false))
		if items[i].Shortcut != "" {
			scW = max(scW, rd.TextWidth(items[i].Shortcut, false))
		}
		sub = sub || len(items[i].Sub) > 0
	}
	w := textW + 2*float32(Pad())
	if menuHasIcons(items) {
		w += float32(IconSize()) + 0.3*uu
	}
	if scW > 0 {
		w += scW + 1.5*uu
	}
	if sub {
		w += uu
	}
	m := menuDataOf(n)
	if m != nil && m.title != "" {
		w = max(w, rd.TextWidth(m.title, false)+2*float32(Pad()))
	}
	w = max(w, 9*uu) // UI_MENU_WIDTH_MIN
	if len(items) == 0 && m != nil && m.query != "" {
		h = Unit() // "No results found"
	}
	return int(w) + 2*menuPad(n), max(h, Unit()) + menuTitleH(n) + 2*menuPad(n)
}

func menuChildRow(n *Node) int {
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

func menuOpenSub(n *Node, row int) {
	ctx := n.Ctx()
	items := menuItems(n)
	if ctx == nil || row < 0 || row >= len(items) || len(items[row].Sub) == 0 ||
		menuChildRow(n) == row {
		return
	}
	sub := NewMenu(items[row].Sub, "", "")
	ry, _ := menuRowGeom(n, row)
	m := menuDataOf(sub)
	m.place.SideX = n.X + n.W
	m.place.SideY = ry - menuPad(n)
	m.place.SideXL = n.X
	m.fromRow = row
	ctx.OpenPopup(sub, n, n)
}

func menuRoot(n *Node) *Node {
	for n.Parent != nil && SameClass(n.Parent, menuClass) {
		n = n.Parent
	}
	return n
}

func menuPick(n *Node, row int) {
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
		core.AddRecentSearch(items[row].Text)
	}
	ctx.ClosePopups()
	switch {
	case fn != nil:
		fn(data)
	case ref != nil:
		ctx.Emit(owner, EvCall, ref, 0, 0)
	case owner != nil && owner.Class.CanPopupPick():
		owner.Class.PopupPick(owner, data)
	case owner != nil && owner.Class.Has(CapPopupIndex):
		if idx, ok := data.(int); ok {
			owner.SetValue(float64(idx)) // enum menu: the item index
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

func menuFilterWalk(items []MenuItem, path string, out *[]MenuItem) {
	for i := range items {
		it := &items[i]
		if menuSpecIsSep(it) {
			continue
		}
		full := clipMenuPath(it.Text) // snprintf full[512]
		if path != "" {
			full = clipMenuPath(path + " \u25b8 " + it.Text)
		}
		if len(it.Sub) > 0 {
			menuFilterWalk(it.Sub, full, out)
			continue
		}
		// every leaf is a candidate; the string search filters and ranks them
		s := *it
		s.Text = full
		s.Sub = nil
		*out = append(*out, s)
	}
}

func menuFilter(n *Node) {
	m := menuDataOf(n)
	if m == nil {
		return
	}
	MenuSpecFree(m.filtered)
	m.filtered = nil
	if m.query != "" {
		// Blender's menu search: every leaf as "Menu > Sub > Item".
		var all []MenuItem
		menuFilterWalk(m.all, "", &all)
		search := core.NewStringSearch[int](core.RecentSearchesCache(), core.HeuristicLastGroup)
		for i := range all {
			search.Add(all[i].Text, i+1, 0)
		}
		found := search.Query(m.query)
		used := make([]bool, len(all))
		m.filtered = make([]MenuItem, 0, len(found))
		for k := 0; k < len(found) && k < len(all); k++ {
			i := found[k] - 1
			m.filtered = append(m.filtered, all[i])
			used[i] = true
		}
		for i := range all {
			if !used[i] {
				MenuSpecFreeItem(&all[i])
			}
		}
	}
	n.Hot = -1
	if m.query != "" && len(m.filtered) > 0 {
		n.Hot = 0
	}
	relayout(n)
	if ctx := n.Ctx(); ctx != nil {
		ctx.ClosePopupsAfter(n)
		invalidate(n) // old size
		PopupPlace(n, ctx.WinW, ctx.WinH)
	}
	invalidate(n)
}

func menuMove(n *Node, e *InputEvent) int {
	hot := menuRowAt(n, e.Y)
	if hot == n.Hot {
		return 0
	}
	n.Hot = hot
	invalidate(n)
	items := menuItems(n)
	if hot >= 0 && len(items[hot].Sub) > 0 {
		menuOpenSub(n, hot)
	} else if hot >= 0 && menuChildRow(n) >= 0 {
		n.Ctx().ClosePopupsAfter(n)
	}
	return 1
}

func menuPress(n *Node, e *InputEvent) int { return 1 }

func menuRelease(n *Node, e *InputEvent) int {
	row := menuRowAt(n, e.Y)
	if n.Contains(e.X, e.Y) && row >= 0 {
		menuPick(n, row)
	}
	return 1
}

func menuStep(n *Node, d int) {
	items := menuItems(n)
	count := len(items)
	i := n.Hot
	for k := 0; k < count; k++ {
		if i >= 0 {
			i = (i + d + count) % count
		} else if d > 0 {
			i = 0
		} else {
			i = count - 1
		}
		if !menuSpecIsSep(&items[i]) && items[i].Enabled != 0 {
			n.Hot = i
			invalidate(n)
			return
		}
	}
}

func menuSearchKey(n *Node, e *InputEvent) int {
	m := menuDataOf(n)
	if m == nil {
		return 0
	}
	if KeysymIs(e.Keysym, "Escape") && m.query != "" {
		m.query = ""
		menuFilter(n)
		return 1
	}
	if KeysymIs(e.Keysym, "BackSpace") && m.query != "" {
		l := len(m.query)
		for {
			l--
			if !(l > 0 && m.query[l]&0xC0 == 0x80) {
				break
			}
		}
		m.query = m.query[:l]
		menuFilter(n)
		return 1
	}
	if e.Text != "" && e.Text[0] >= 0x20 && !EvCtrl(e) && len(m.query)+len(e.Text) < 127 {
		m.query += e.Text
		menuFilter(n)
		return 1
	}
	return 0
}

func menuKey(n *Node, e *InputEvent) int {
	items := menuItems(n)
	if KeysymIs(e.Keysym, "Down") || KeysymIs(e.Keysym, "Up") {
		if KeysymIs(e.Keysym, "Down") {
			menuStep(n, 1)
		} else {
			menuStep(n, -1)
		}
		return 1
	}
	if KeysymIs(e.Keysym, "Return") || KeysymIs(e.Keysym, "KP_Enter") {
		menuPick(n, n.Hot)
		return 1
	}
	if KeysymIs(e.Keysym, "Right") && n.Hot >= 0 && n.Hot < len(items) &&
		len(items[n.Hot].Sub) > 0 {
		menuOpenSub(n, n.Hot)
		return 1
	}
	if KeysymIs(e.Keysym, "Left") && n.Parent != nil && SameClass(n.Parent, menuClass) {
		n.Ctx().ClosePopupsAfter(n.Parent)
		return 1
	}
	// Home/End also navigate the Blender menu (upstream has them for the browser look only).
	if KeysymIs(e.Keysym, "Home") || KeysymIs(e.Keysym, "End") {
		n.Hot = -1
		if KeysymIs(e.Keysym, "Home") {
			menuStep(n, 1)
		} else {
			menuStep(n, -1)
		}
		return 1
	}
	// typing always searches from the top menu (Blender menu search)
	return menuSearchKey(menuRoot(n), e)
}

func (rd *Renderer) menuCheckIcon(cx, cy float32, on bool) {
	s := IRound(0.6 * float32(Unit()))
	r := R(int(cx-float32(s)*0.5), int(cy-float32(s)*0.5), s, s)
	state := 0
	if on {
		state = STSelect
	}
	var w WCol
	WidgetState(&w, &rd.Theme.Option, state)
	rd.WidgetOptionbut(&w, &r, state)
}

// menuTextPath is menu_text_path: search results read "Menu > Item" and
// the separators are drawn as small triangles (the UI font has no U+25B8).
func (rd *Renderer) menuTextPath(x, baseline, cy float32, s string, c [4]uint8) {
	const sep = " \u25b8 "
	fc := RGBA(c)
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

func (rd *Renderer) menuDraw(n *Node) {
	m := menuDataOf(n)
	if m == nil {
		return
	}
	r := NodeRect(n)
	rd.WidgetMenuBack(r, CnrAll)
	p := menuPad(n)
	th := menuTitleH(n)
	uu := float32(Unit())
	mi := &rd.Theme.MenuItem
	if m.query != "" {
		var ic [4]uint8
		copy(ic[:], mi.Text[:])
		ic[3] = 180
		rd.Icon(IconsLookup("SEARCH"), float32(n.X+p)+0.2*uu+float32(IconSize())*0.5,
			float32(n.Y+p)+float32(th)*0.5, &ic, 1, 0)
		qr := R(n.X+p+IconSize()+int(0.3*uu)-Pad(), n.Y+p, n.W-2*p, th)
		rd.TextIn(qr, m.query, mi.Text, AlignLeft, false)
	} else if m.title != "" {
		tr := R(n.X+p, n.Y+p, n.W-2*p, th)
		rd.TextIn(tr, m.title, rd.Theme.MenuBack.Text, AlignLeft, false)
	}
	items := menuItems(n)
	if len(items) == 0 && m.query != "" {
		nr := R(n.X+p, n.Y+p+th, n.W-2*p, Unit())
		tc := mi.Text
		tc[3] = 128
		rd.TextIn(nr, "No results found", tc, AlignLeft, false)
	}
	icons := menuHasIcons(items)
	openChild := menuChildRow(n)
	for i := range items {
		ry, rh := menuRowGeom(n, i)
		it := &items[i]
		row := R(n.X+p, ry, n.W-2*p, rh)
		if menuSpecIsSep(it) {
			rd.FillF(float32(row.Xmin+Pad()), float32(ry+rh/2), float32(row.W()-2*Pad()), 1,
				RGBAAlpha(mi.Text, 0.15))
			continue
		}
		st := 0
		if it.Enabled == 0 {
			st = STDisabled
		}
		if (i == n.Hot || i == openChild) && it.Enabled != 0 {
			st |= STHover
		}
		if m.current != "" && it.Text == m.current {
			st |= STActiveDefault // the current enum value
		}
		var w WCol
		WidgetStateMenuItem(&w, mi, st)
		wr := row
		if st&(STHover|STActiveDefault) != 0 {
			rd.WidgetMenuItemBut(&w, &wr)
		}
		tx := float32(row.Xmin + Pad())
		if icons {
			cx := tx + float32(IconSize())*0.5 - 0.1*uu
			if it.Checked >= 0 {
				rd.menuCheckIcon(cx, float32(ry)+float32(rh)*0.5, it.Checked > 0)
			} else if it.Icon != 0 {
				alpha := float32(1)
				if it.Enabled == 0 {
					alpha = 0.5
				}
				rd.Icon(it.Icon, cx, float32(ry)+float32(rh)*0.5, nil, alpha, 0)
			}
			tx += float32(IconSize()) + 0.2*uu
		}
		rd.ClipPush(row.Xmin, row.Ymin, row.W(), rh)
		lr := R(row.Xmin, ry, row.W(), rh)
		rd.menuTextPath(tx, rd.TextBaseline(lr), float32(ry)+float32(rh)*0.5, it.Text, w.Text)
		if it.Shortcut != "" {
			sc := w.Text
			sc[3] = uint8(float32(sc[3]) * 0.55)
			sw := rd.TextWidth(it.Shortcut, false)
			off := 0
			if len(it.Sub) > 0 {
				off = int(uu)
			}
			rd.TextOut(float32(row.Xmax-Pad())-sw-float32(off), rd.TextBaseline(lr), it.Shortcut, sc, false)
		}
		rd.ClipPop()
		if len(it.Sub) > 0 {
			ac := w.Text
			ac[3] = uint8(float32(ac[3]) * 0.8)
			rd.Icon(IconsLookup("RIGHTARROW"), float32(row.Xmax)-0.5*uu,
				float32(ry)+float32(rh)*0.5, &ac, 1, 0.6*uu)
		}
	}
}

func menuFree(n *Node) {
	m := menuDataOf(n)
	if m == nil {
		return
	}
	MenuSpecFree(m.all)
	MenuSpecFree(m.filtered)
	n.Ext = nil
}

var menuClass *Class

// NewMenu is bk_menu_new: the items are copied (refs retained).
func NewMenu(items []MenuItem, title, current string) *Node {
	n := NewNodeOfClass(menuClass)
	m := &MenuData{all: MenuSpecCopy(items), title: title, current: current, fromRow: -1}
	m.place.init()
	n.Ext = m
	n.Hot = -1
	if current != "" {
		for i := range items {
			if !menuSpecIsSep(&items[i]) && items[i].Text == current {
				n.Hot = i
			}
		}
	}
	return n
}

// OpenMenu is BK_open_menu: open a menu for `owner`, with the current
// item highlighted. A non-zero point places it there (context menus).
func OpenMenu(ctx *Context, owner *Node, items []MenuItem, title, current string, atX, atY int) *Node {
	menu := NewMenu(items, title, current)
	if atX > placeNone && atY > placeNone && (atX != 0 || atY != 0) {
		pl := popupPlaceOf(menu)
		pl.AtX, pl.AtY = atX, atY
	}
	ctx.OpenPopup(menu, owner, nil)
	return menu
}

// MenuRowCount is BK_menu_row_count.
func MenuRowCount(menu *Node) int {
	if menu == nil {
		return 0
	}
	if SameClass(menu, pieClass) {
		if p := PieDataOf(menu); p != nil {
			return len(p.menu.all)
		}
		return 0
	}
	if SameClass(menu, menuClass) {
		return len(menuItems(menu))
	}
	return 0
}

// MenuRowRect is BK_menu_row_rect.
func MenuRowRect(menu *Node, i int) Rect {
	if menu == nil {
		return Rect{}
	}
	rd := CtxRenderer(menu.Ctx())
	if SameClass(menu, pieClass) {
		return rd.pieItemRect(menu, i)
	}
	ry, rh := menuRowGeom(menu, i)
	p := menuPad(menu)
	return R(menu.X+p, ry, menu.W-2*p, rh)
}

// MenuRowText is BK_menu_row_text.
func MenuRowText(menu *Node, i int) string {
	var items []MenuItem
	if menu != nil && SameClass(menu, pieClass) {
		if p := PieDataOf(menu); p != nil {
			items = p.menu.all
		}
	} else if menu != nil && SameClass(menu, menuClass) {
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
	accel      [pieMaxItems]byte // Button.menu_key: 'a'..'z', or 0
	opened     float64           // seconds at open
}

func (d *PieData) popupPlace() *PopupPlacement { return &d.menu.place }

func PieDataOf(n *Node) *PieData {
	d, _ := n.Ext.(*PieData)
	return d
}

// pieRdirVec is button_pie_dir: the unit vector of a RadialDirection.
func pieRdirVec(rdir int) [2]float32 {
	a := float64(gPieAngle[rdir]) * math.Pi / 180
	return [2]float32{float32(math.Cos(a)), float32(math.Sin(a))}
}

func pieRadius() float32    { return 100 * settingsNow().scale } // U.pie_menu_radius * UI_SCALE_FAC
func pieThreshold() float32 { return 12 * settingsNow().scale }  // U.pie_menu_threshold * UI_SCALE_FAC

// pieItemRect is LayoutRadial::resolve_impl: buttons 1.5 units tall and
// 1.5 units wider, on the pie radius; edges align to the circle.
func (rd *Renderer) pieItemRect(n *Node, i int) Rect {
	pd := PieDataOf(n)
	if pd == nil || i < 0 || i >= len(pd.menu.all) {
		return Rect{}
	}
	it := &pd.menu.all[i]
	uu := float32(Unit())
	w := rd.TextWidth(it.Text, false) + 2*float32(Pad())
	if it.Icon != 0 {
		w += float32(IconSize()) + 0.3*uu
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
	x := pd.cx + (vec[0]*pieRadius()+(fx+0.5)*w)*fac - 0.5*w
	yUp := (vec[1]*pieRadius()+(fy+0.5)*h)*fac - 0.5*h
	return R(int(x), int(pd.cy-yUp-h), int(w), int(h))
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
func pieDirHot(n *Node, x, y int) int {
	pd := PieDataOf(n)
	count := len(pd.menu.all)
	dx := float32(x) - pd.cx
	dy := pd.cy - float32(y) // y-up
	length := float32(math.Hypot(float64(dx), float64(dy)))
	pd.dirValid = length >= pieThreshold()
	if length > 0 {
		pd.dir[0] = dx / length
		pd.dir[1] = dy / length
	}
	mask := 0
	for i := 0; i < count; i++ {
		mask |= 1 << uint(gPieRdir[i])
	}
	for i := 0; i < count; i++ {
		if pieIsectSeg(pd, i, mask) {
			return i
		}
	}
	return -1
}

func (rd *Renderer) pieArrange(n *Node) {
	pd := PieDataOf(n)
	if pd == nil {
		return
	}
	r := pieRadius()
	uu := float32(Unit())
	mx, my := r+6*uu, r+2.5*uu
	ax := float32(n.W) * 0.5
	if pd.atX > placeNone {
		ax = float32(pd.atX)
	}
	ay := float32(n.H) * 0.5
	if pd.atY > placeNone {
		ay = float32(pd.atY)
	}
	pd.cx = max(mx, min(float32(n.W)-mx, ax))
	pd.cy = max(my, min(float32(n.H)-my, ay))
}

func pieHit(n *Node, x, y int) *Node { return n } // modal: owns the whole window

func piePick(n *Node, i int) {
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
		sub := MenuSpecCopy(pd.menu.all[i].Sub)
		title := pd.menu.all[i].Text
		ctx.ClosePopups()
		OpenPie(ctx, sub, title, placeNone, placeNone)
		MenuSpecFree(sub)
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
		ctx.Emit(nil, EvCall, ref, 0, 0)
	}
}

func pieMove(n *Node, e *InputEvent) int {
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
		invalidate(n)
		return 1
	}
	return 0
}

// pieDrawDisk is draw_disk_shaded (unshaded): an annulus sector as one
// even-odd polygon (y-up, like BL).
func (rd *Renderer) pieDrawDisk(cx, cy, start, angle, rIn, rOut float32, c [4]float32) {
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

func piePress(n *Node, e *InputEvent) int {
	piePick(n, pieDirHot(n, e.X, e.Y))
	return 1
}

func pieKey(n *Node, e *InputEvent) int {
	pd := PieDataOf(n)
	if !pd.clickStyle && KeysymIs(e.Keysym, pd.key) {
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
	if len(e.Text) == 1 && isAlphaByte(e.Text[0]) && e.Mods&(Shift|Ctrl) == 0 {
		ch := e.Text[0]
		if ch >= 'A' && ch <= 'Z' {
			ch += 'a' - 'A'
		}
		for i := range pd.menu.all {
			if pd.accel[i] == ch {
				piePick(n, i)
				return 1
			}
		}
		return 1
	}
	if KeysymIs(e.Keysym, "Return") || KeysymIs(e.Keysym, "KP_Enter") {
		piePick(n, n.Hot)
		return 1
	}
	return 0
}

// pieKeyUp is pie_handler's release: a quick tap without a drag keeps
// the pie open as a click pie; a later release picks.
func pieKeyUp(n *Node, e *InputEvent) int {
	pd := PieDataOf(n)
	if pd.clickStyle || !KeysymIs(e.Keysym, pd.key) {
		return 0
	}
	if NowSeconds()-pd.opened < pieTapTimeoutS && !pd.dragStyle {
		pd.clickStyle = true
		return 1
	}
	piePick(n, pieDirHot(n, e.X, e.Y))
	return 1
}

// pieSetKeyaccels is menu_block_set_keyaccels: the first free first
// letter of a word, then in a second pass any free letter.
func pieSetKeyaccels(pd *PieData) {
	var mask uint32
	for pass := 0; pass < 2; pass++ {
		for i := range pd.menu.all {
			s := pd.menu.all[i].Text
			if pd.accel[i] != 0 || s == "" || s == "-" {
				continue
			}
			for k := 0; k < len(s); {
				c := lowerByte(s[k])
				if c >= 'a' && c <= 'z' && mask&(1<<uint(c-'a')) == 0 {
					mask |= 1 << uint(c-'a')
					pd.accel[i] = c
					break
				}
				if pass == 0 { // skip to the next word
					for k < len(s) && isAlphaByte(s[k]) {
						k++
					}
					if k < len(s) {
						k++
					}
				} else {
					k++
				}
			}
		}
	}
}

func isAlphaByte(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

func lowerByte(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + 'a' - 'A'
	}
	return c
}

// pieAccelIndex is widget_draw_text's accelerator position, upper case first.
func pieAccelIndex(text string, accel byte) int {
	if accel == 0 {
		return -1
	}
	if i := strings.IndexByte(text, accel-32); i >= 0 {
		return i
	}
	return strings.IndexByte(text, accel)
}

func (rd *Renderer) pieDraw(n *Node) {
	pd := PieDataOf(n)
	if pd == nil {
		return
	}
	uu := float32(Unit())
	var c [4]float32
	// draw_pie_center: ring between the threshold and threshold + 7,
	// the pointer direction's sector in inner_sel, outline circles.
	rIn, rOut := pieThreshold(), (12+7)*settingsNow().scale
	c = RGBA(rd.Theme.PieMenu.Inner)
	rd.pieDrawDisk(pd.cx, pd.cy, 0, 2*float32(math.Pi), rIn, rOut, c)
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
		c = RGBA(rd.Theme.PieMenu.InnerSel)
		rd.pieDrawDisk(pd.cx, pd.cy, angle-rng/2, rng, rIn, rOut, c)
	}
	c = RGBA(rd.Theme.PieMenu.Outline)
	rd.R.Ellipse(pd.cx, pd.cy, rIn, rIn, 1, c)
	rd.R.Ellipse(pd.cx, pd.cy, rOut, rOut, 1, c)
	if pd.menu.title != "" {
		// LayoutRootPieMenu: the title bottom at threshold + 9 above the center
		tw := rd.TextWidth(pd.menu.title, false) + 2*float32(Pad())
		tr := R(int(pd.cx-tw*0.5), int(pd.cy-(12+9)*settingsNow().scale-uu), int(tw), int(uu))
		rd.WidgetMenuBack(tr, CnrAll)
		rd.TextIn(tr, pd.menu.title, rd.Theme.MenuBack.Text, AlignCenter, false)
	}
	for i := range pd.menu.all {
		r := rd.pieItemRect(n, i)
		it := &pd.menu.all[i]
		st := 0
		if i == n.Hot {
			st |= STHover
		}
		if it.Enabled == 0 {
			st |= STDisabled
		}
		w := rd.Theme.PieMenu
		// widget_state_pie_menu_item
		if st&STHover != 0 {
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
			rd.ShadowRect(r, WidgetRadius(&w))
		}
		wr := r
		rd.WidgetBut(&w, wr, 0, CnrAll)
		rd.TextUnderline(pieAccelIndex(it.Text, pd.accel[i]))
		if it.Icon != 0 && it.Text != "" {
			// BUT_ICON_LEFT pie item (widget_draw_text_icon)
			is := float32(IconSize())
			x0 := float32(r.Xmin) + 0.3*uu
			alpha := float32(1)
			if it.Enabled == 0 {
				alpha = 0.5
			}
			rd.Icon(it.Icon, x0+4*settingsNow().scale+is*0.5, float32(r.Ymin)+float32(r.H())*0.5, nil, alpha, 0)
			tr := r
			tr.Xmin = int(x0 + is + 2*settingsNow().scale)
			rd.TextIn(tr, it.Text, w.Text, AlignCenter, false)
		} else {
			rd.TextIcon(r, it.Text, it.Icon, w.Text, AlignCenter, it.Enabled != 0)
		}
		rd.TextUnderline(-1)
	}
}

func pieFree(n *Node) {
	pd := PieDataOf(n)
	if pd == nil {
		return
	}
	MenuSpecFree(pd.menu.all)
	n.Ext = nil
}

var pieClass *Class

// OpenPie is BK_open_pie: past pieMaxItems the last slot is "More" with
// the rest. atX/atY placeNone puts the pie at the pointer.
func OpenPie(ctx *Context, items []MenuItem, title string, atX, atY int) *Node {
	at := atX > placeNone && atY > placeNone
	if len(items) > pieMaxItems {
		// pie_menu_level_create: the last slot is "More" with the rest
		level := make([]MenuItem, pieMaxItems)
		copy(level, items[:pieMaxItems-1])
		level[pieMaxItems-1] = MenuItem{
			Text: "More", Icon: IconsLookup("PLUS"), Checked: -1, Enabled: 1,
			Sub: items[pieMaxItems-1:],
		}
		items = level
	}
	pie := NewNodeOfClass(pieClass)
	pd := &PieData{}
	pd.menu.place.init()
	pd.menu.all = MenuSpecCopy(items)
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
	pd.opened = NowSeconds()
	pie.Ext = pd
	pie.Hot = -1
	pie.Anim = 0 // items grow out of the center (none with reduced motion)
	ctx.OpenPopup(pie, ctx.Root, nil)
	ctx.animStart(pie)
	return pie
}

// menuBehaviour is the menu class.
type menuBehaviour struct{}

func (menuBehaviour) ClassName() string                        { return "menu" }
func (menuBehaviour) Free(n *Node)                             { menuFree(n) }
func (menuBehaviour) Measure(rd *Renderer, n *Node) (int, int) { return rd.menuMeasure(n) }
func (menuBehaviour) Draw(rd *Renderer, n *Node)               { rd.menuDraw(n) }
func (menuBehaviour) Press(n *Node, e *InputEvent) int         { return menuPress(n, e) }
func (menuBehaviour) Release(n *Node, e *InputEvent) int       { return menuRelease(n, e) }
func (menuBehaviour) Move(n *Node, e *InputEvent) int          { return menuMove(n, e) }
func (menuBehaviour) Key(n *Node, e *InputEvent) int           { return menuKey(n, e) }
func (menuBehaviour) A11yItem(n *Node, i int, r *A11yNode) bool {
	return a11yMenuItem(n, i, r)
}
func (menuBehaviour) A11yDo(n *Node, item, action int) int {
	return a11yMenuDo(n, item, action)
}

// pieBehaviour is the pie menu class.
type pieBehaviour struct{}

func (pieBehaviour) ClassName() string                { return "pie" }
func (pieBehaviour) Free(n *Node)                     { pieFree(n) }
func (pieBehaviour) Arrange(rd *Renderer, n *Node)    { rd.pieArrange(n) }
func (pieBehaviour) Draw(rd *Renderer, n *Node)       { rd.pieDraw(n) }
func (pieBehaviour) Hit(n *Node, x, y int) *Node      { return pieHit(n, x, y) }
func (pieBehaviour) Press(n *Node, e *InputEvent) int { return piePress(n, e) }
func (pieBehaviour) Move(n *Node, e *InputEvent) int  { return pieMove(n, e) }
func (pieBehaviour) Key(n *Node, e *InputEvent) int   { return pieKey(n, e) }
func (pieBehaviour) KeyUp(n *Node, e *InputEvent) int { return pieKeyUp(n, e) }

func init() {
	menuClass = NewClass(menuBehaviour{}, ClassMeta{
		A11yRole: RoleMenu,
		Flags:    ClsInteractive | ClsPopup,
	})
	RegisterClass(menuClass)

	pieClass = NewClass(pieBehaviour{}, ClassMeta{
		A11yRole: RoleMenu,
		Flags:    ClsInteractive | ClsPopup,
		AnimTime: pieAnimationTimeS,
	})
	RegisterClass(pieClass)
}

// Menu: the rows as menu items, and a reader picking or focusing one.
func a11yMenuItem(n *Node, i int, r *A11yNode) bool {
	items := menuItems(n)
	if i >= len(items) {
		return false
	}
	it := &items[i]
	if menuSpecIsSep(it) {
		return true // generic: not shown
	}
	r.Role = RoleMenuItem
	if it.Checked >= 0 {
		r.Role = RoleMenuItemCheckbox
	}
	r.Name = it.Text
	r.Description = it.Shortcut
	r.Flags = A11yClickable | A11yFocusable
	if it.Enabled == 0 {
		r.Flags |= A11yDisabled
	}
	if it.Checked >= 0 {
		r.Flags |= A11yCheckable
		if it.Checked != 0 {
			r.Flags |= A11yChecked
		}
	}
	if len(it.Sub) > 0 {
		r.Flags |= A11yPopup | A11yExpandable
		if menuChildRow(n) == i {
			r.Flags |= A11yExpanded
		}
	}
	rr := MenuRowRect(n, i)
	r.X, r.Y, r.W, r.H = float32(rr.Xmin), float32(rr.Ymin), float32(rr.W()), float32(rr.H())
	return true
}

func a11yMenuDo(n *Node, item, action int) int {
	if item < 0 {
		return 0
	}
	if action == A11yClick || action == A11yExpand {
		menuPick(n, item)
		return 1
	}
	if action == A11yFocus {
		n.Hot = item
		invalidate(n)
		return 1
	}
	return 0
}
