// SPDX-License-Identifier: GPL-3.0-or-later

// Package menu provides searchable popup menus and shared menu entries.
package menu

import (
	"bytes"
	"cmp"
	"errors"
	"io"
	"os"
	"slices"
	"sort"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/core"
	"github.com/emad-elsaid/rasm/icons"
)

func menuSpecIsSep(s *rasm.MenuItem) bool {
	return s.Text == "" || s.Text == "-"
}

// Menu presents searchable rows with optional nested submenus.
type Menu struct {
	rasm.Base
	rasm.HoverIndex

	place    rasm.PopupPlacement
	all      []rasm.MenuItem
	filtered []rasm.MenuItem // search results (owned)
	title    string
	current  string
	query    string
	history  *RecentSearches
	palette  bool
	fromRow  int // the parent menu's row that opened this submenu
	offsets  []int
	scroll   int
	wheelRem float32
}

// New copies the menu items and retains their references.
func New(items []rasm.MenuItem, opt Opt) *Menu {
	w := &Menu{history: opt.History}
	if w.history == nil {
		w.history = &RecentSearches{}
	}

	rasm.InitBase(w, &w.HoverIndex)

	w.all = rasm.MenuSpecCopy(items)
	w.title, w.current, w.fromRow = opt.Title, opt.Current, -1
	w.place.Reset()

	w.place.FitWindow = true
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
func (*Menu) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "menu", A11yRole: rasm.RoleMenu, Flags: rasm.ClsInteractive | rasm.ClsPopup}
}

// Placement returns the mutable popup anchor settings.
func (m *Menu) Placement() *rasm.PopupPlacement {
	return &m.place
}

func menuItems(n *Menu) []rasm.MenuItem {
	if n.query != "" {
		return n.filtered
	}

	return n.all
}

func menuPad(n *Menu) int {
	return rasm.IRound(0.2 * float32(rasm.RendererOf(n).Unit()))
}

func menuRowH(n *Menu) int {
	return rasm.RendererOf(n).Unit()
}

func menuSepH(n *Menu) int {
	return rasm.IRound(0.5 * float32(rasm.RendererOf(n).Unit()))
}

func menuTitleH(n *Menu) int {
	if n.title != "" || n.query != "" {
		return rasm.RendererOf(n).Unit()
	}

	return 0
}

func menuHasIcons(items []rasm.MenuItem) bool {
	for i := range items {
		if !menuSpecIsSep(&items[i]) && (!items[i].Icon.IsZero() || items[i].Checked >= 0) {
			return true
		}
	}

	return false
}

// Measure sizes the popup for its header and visible rows.
func (n *Menu) Measure(rd *rasm.Renderer) (int, int) {
	items := menuItems(n)
	uu := float32(rasm.RendererOf(n).Unit())
	textW, scW := float32(0), float32(0)
	sub := false
	h := 0

	for i := range items {
		if menuSpecIsSep(&items[i]) {
			h += menuSepH(n)

			continue
		}

		h += rasm.RendererOf(n).Unit()

		textW = max(textW, menuPathWidth(rd, items[i].Text))

		if items[i].Shortcut != "" {
			scW = max(scW, rd.TextWidth(items[i].Shortcut, false))
		}

		sub = sub || len(items[i].Sub) > 0
	}

	w := textW + 2*float32(rasm.RendererOf(n).Pad())
	if menuHasIcons(items) {
		w += float32(rasm.RendererOf(n).IconSize()) + 0.3*uu
	}

	if scW > 0 {
		w += scW + 1.5*uu
	}

	if sub {
		w += uu
	}

	if n.title != "" {
		w = max(w, rd.TextWidth(n.title, false)+2*float32(rasm.RendererOf(n).Pad()))
	}

	w = max(w, 9*uu)

	if len(items) == 0 && n.query != "" {
		h = rasm.RendererOf(n).Unit() // "No results found"
	}

	width := int(w) + 2*menuPad(n)
	if n.palette {
		width = 24 * rd.Unit()
		h = min(h, 12*rd.Unit())
	}

	return width, max(h, rasm.RendererOf(n).Unit()) + menuTitleH(n) + 2*menuPad(n)
}

func menuChildRow(n *Menu) int {
	ctx := n.Ctx()
	if ctx == nil {
		return -1
	}

	k := ctx.PopupIndex(n)
	if k >= 0 && k+1 < len(ctx.Popups) && ctx.Popups[k+1].Parent == &n.Base {
		if m := rasm.As[*Menu](ctx.Popups[k+1]); m != nil {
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

	sub := New(items[row].Sub, Opt{History: n.history})
	n.reveal(row)

	ry, _ := menuRowGeom(n, row)

	sub.place.SideX = n.X + n.W
	sub.place.SideY = ry - menuPad(n)
	sub.place.SideXL = n.X
	sub.fromRow = row
	ctx.OpenPopup(sub, n, n)
}

func menuRoot(n *Menu) *Menu {
	for {
		parent := rasm.As[*Menu](n.Parent)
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
		root.history.Add(items[row].Text)
	}

	if i := ctx.PopupIndex(root); i > 0 && owner == ctx.Focus {
		ctx.ClosePopupsAfter(ctx.Popup(i - 1))
	} else {
		ctx.ClosePopups()
	}

	switch {
	case fn != nil:
		fn(data)
	case ref != nil:
		ctx.Emit(owner, rasm.EvCall, ref, 0, 0)
	case owner != nil:
		if picker, ok := owner.Widget.(rasm.PopupPicker); ok {
			picker.PopupPick(data)
		}
	}
}

// menuFilterWalk appends leaves with their full path and inherited enabled state.
func menuFilterWalk(dst, items []rasm.MenuItem, path string, parentEnabled bool) []rasm.MenuItem {
	for _, it := range items {
		if menuSpecIsSep(&it) {
			continue
		}

		if path != "" {
			it.Text = path + pathSeparator + it.Text
		}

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
	n.offsets = n.offsets[:0]
	n.scroll, n.wheelRem = 0, 0
	rasm.MenuSpecFree(n.filtered)

	n.filtered = nil
	if n.query != "" {
		// Index every leaf by its full path, such as "Menu > Sub > Item".
		all := menuFilterWalk(nil, n.all, "", true)

		search := core.NewStringSearch[int](n.history.Cache(), core.HeuristicLastGroup)
		for i := range all {
			search.Add(all[i].Text, i+1, 0)
		}

		found := search.Query(n.query)
		used := make([]bool, len(all))

		n.filtered = make([]rasm.MenuItem, 0, len(found))
		for _, id := range found[:min(len(found), len(all))] {
			i := id - 1

			n.filtered = append(n.filtered, all[i])
			used[i] = true
		}

		for i := range all {
			if !used[i] {
				rasm.MenuSpecFreeItem(&all[i])
			}
		}
	}

	n.Hot = -1
	if n.palette {
		menuStep(n, 1)
	} else if n.query != "" && len(n.filtered) > 0 {
		n.Hot = 0
	}

	rasm.Relayout(n)

	if ctx := n.Ctx(); ctx != nil {
		ctx.ClosePopupsAfter(n)
		rasm.Invalidate(n) // old size
		rasm.PopupPlace(n, ctx.WinW, ctx.WinH)
	}

	rasm.Invalidate(n)
}

// PointerMove tracks the hovered row and updates submenus.
func (n *Menu) PointerMove(e *rasm.InputEvent) int {
	hot := menuRowAt(n, e.Y)
	if hot == n.Hot {
		return 0
	}

	n.Hot = hot
	rasm.Invalidate(n)

	items := menuItems(n)
	if hot >= 0 && len(items[hot].Sub) > 0 {
		menuOpenSub(n, hot)
	} else if hot >= 0 && menuChildRow(n) >= 0 {
		n.Ctx().ClosePopupsAfter(n)
	}

	return 1
}

// Press consumes the press so selection can wait for release.
func (n *Menu) Press(e *rasm.InputEvent) int {
	return 1
}

// Release picks the row under the pointer inside the menu.
func (n *Menu) Release(e *rasm.InputEvent) int {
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
			n.reveal(i)
			rasm.Invalidate(n)

			return
		}
	}
}

func menuSearchKey(n *Menu, e *rasm.InputEvent) int {
	if rasm.KeysymIs(e.Keysym, "Escape") && n.query != "" {
		n.query = ""
		menuFilter(n)

		return 1
	}

	if rasm.KeysymIs(e.Keysym, "BackSpace") && n.query != "" {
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

	if e.Text != "" && e.Text[0] >= 0x20 && !rasm.EvCtrl(e) {
		n.query += e.Text
		menuFilter(n)

		return 1
	}

	return 0
}

// Key handles row navigation, selection and search.
func (n *Menu) Key(e *rasm.InputEvent) int {
	items := menuItems(n)

	if rasm.KeysymIs(e.Keysym, "Down") || rasm.KeysymIs(e.Keysym, "Up") {
		if rasm.KeysymIs(e.Keysym, "Down") {
			menuStep(n, 1)
		} else {
			menuStep(n, -1)
		}

		return 1
	}

	if rasm.KeysymIs(e.Keysym, "Return") || rasm.KeysymIs(e.Keysym, "KP_Enter") {
		menuPick(n, n.Hot)

		return 1
	}

	if rasm.KeysymIs(e.Keysym, "Right") && n.Hot >= 0 && n.Hot < len(items) &&
		len(items[n.Hot].Sub) > 0 {
		menuOpenSub(n, n.Hot)

		return 1
	}

	if rasm.KeysymIs(e.Keysym, "Left") && n.Parent != nil && rasm.Is[*Menu](n.Parent) {
		n.Ctx().ClosePopupsAfter(n.Parent)

		return 1
	}

	// Home and End also navigate the menu.
	if rasm.KeysymIs(e.Keysym, "Home") || rasm.KeysymIs(e.Keysym, "End") {
		n.Hot = -1
		if rasm.KeysymIs(e.Keysym, "Home") {
			menuStep(n, 1)
		} else {
			menuStep(n, -1)
		}

		return 1
	}

	// Typing always searches from the top menu.
	return menuSearchKey(menuRoot(n), e)
}

func menuCheckIcon(rd *rasm.Renderer, cx, cy float32, on bool) {
	s := rasm.IRound(0.6 * float32(rd.Unit()))
	r := rasm.R(int(cx-float32(s)*0.5), int(cy-float32(s)*0.5), s, s)
	state := 0

	if on {
		state = rasm.STSelect
	}

	w := rasm.WidgetState(&rd.Theme.Option, state)
	rd.WidgetOptionbut(&w, &r, state)
}

const pathSeparator = " ▸ "

func menuPathWidth(rd *rasm.Renderer, s string) float32 {
	var width float32

	for {
		part, rest, more := strings.Cut(s, pathSeparator)
		w := rd.TextWidth(part, false)

		if !more {
			return width + w
		}

		width += float32(rasm.IRound(w + 2*rd.TextWidth(" ", false) + 0.3*rd.FontSize()))

		s = rest
	}
}

func menuFitPath(rd *rasm.Renderer, s string, width int) string {
	_, leaf, found := strings.CutLast(s, pathSeparator)
	if !found || menuPathWidth(rd, s) <= float32(width) {
		return s
	}

	short := "…" + pathSeparator + leaf
	if menuPathWidth(rd, short) <= float32(width) {
		return short
	}

	return leaf
}

// Draw path separators as triangles because the UI font lacks U+25B8.
func menuTextPath(rd *rasm.Renderer, r rasm.Rect, s string, c [4]uint8) {
	s = menuFitPath(rd, s, r.W())
	for r.W() > 0 {
		part, rest, more := strings.Cut(s, pathSeparator)
		w := rd.TextInPad(r, part, c, rasm.AlignLeft, false, 0)

		if !more {
			return
		}

		gap := rd.TextWidth(" ", false)
		tri := 0.3 * rd.FontSize()
		x := float32(r.Xmin) + w
		rd.Tria(x+gap+tri*0.4, float32(r.Ymin)+float32(r.H())*0.5, 'h', rasm.RGBA(c), tri*0.5)

		r.Xmin += rasm.IRound(w + 2*gap + tri)

		s = rest
	}
}

// Draw paints the title or query, item rows and submenu indicators.
func (n *Menu) Draw(rd *rasm.Renderer) {
	r := rd.RevealMenu(rasm.NodeRect(n), &n.place)
	v := n.viewport()
	p := v.Xmin - n.X
	th := v.Ymin - n.Y - p
	rd.ClipPush(r.Xmin, r.Ymin, r.W(), r.H())

	defer rd.ClipPop()

	uu := float32(rasm.RendererOf(n).Unit())
	mi := &rd.Theme.MenuItem

	if th > 0 && n.query != "" {
		var ic [4]uint8

		copy(ic[:], mi.Text[:])

		ic[3] = 180
		rd.Icon(icons.Search(), float32(n.X+p)+0.2*uu+float32(rasm.RendererOf(n).IconSize())*0.5,
			float32(n.Y+p)+float32(th)*0.5, &ic, 1, 0)

		qr := rasm.R(n.X+p, n.Y+p, v.W(), th)

		qr.Xmin += rd.IconSize() + int(0.3*uu) - rd.Pad()
		rd.TextIn(qr, n.query, mi.Text, rasm.AlignLeft, false)
	} else if th > 0 && n.title != "" {
		tr := rasm.R(n.X+p, n.Y+p, n.W-2*p, th)
		rd.TextIn(tr, n.title, rd.Theme.MenuBack.Text, rasm.AlignLeft, false)
	}

	items := menuItems(n)

	rd.ClipPush(v.Xmin, v.Ymin, v.W(), v.H())

	defer rd.ClipPop()

	if len(items) == 0 && n.query != "" {
		nr := rasm.R(n.X+p, n.Y+p+th, n.W-2*p, rasm.RendererOf(n).Unit())
		tc := mi.Text

		tc[3] = 128
		rd.TextIn(nr, "No results found", tc, rasm.AlignLeft, false)
	}

	menuDrawRows(rd, n, items, n.current)
}

func menuDrawRows(rd *rasm.Renderer, n *Menu, items []rasm.MenuItem, current string) {
	v := n.viewport()
	mi := &rd.Theme.MenuItem
	icons := menuHasIcons(items)

	openChild := menuChildRow(n)
	for i := n.rowIndex(v.Ymin); i < len(items); i++ {
		row := n.RowRect(i)
		if row.Ymin >= v.Ymax {
			break
		}

		it := &items[i]
		if menuSpecIsSep(it) {
			rd.FillF(
				float32(row.Xmin+rasm.RendererOf(n).Pad()),
				float32(row.Ymin+row.H()/2),
				float32(row.W()-2*rasm.RendererOf(n).Pad()),
				1,
				rasm.RGBAAlpha(mi.Text, 0.15),
			)

			continue
		}

		st := 0
		if it.Enabled == 0 {
			st = rasm.STDisabled
		}

		if (i == n.Hot || i == openChild) && it.Enabled != 0 {
			st |= rasm.STHover
		}

		if current != "" && it.Text == current {
			st |= rasm.STActiveDefault // the current enum value
		}

		w := rasm.WidgetStateMenuItem(mi, st)
		if st&(rasm.STHover|rasm.STActiveDefault) == 0 {
			w.Inner[3], w.Outline[3] = 0, 0
		}

		w = rd.ItemState(i, w, st)

		wr := row

		if w.Inner[3] != 0 || w.Outline[3] != 0 {
			rd.WidgetMenuItemBut(&w, &wr)
		}

		menuDrawContent(rd, n, row, it, w.Text, icons)
	}

	if limit := n.scrollLimit(); limit > 0 {
		h := max(2, int(float64(v.H())*float64(v.H())/float64(limit+v.H())))
		y := v.Ymin + int(float64(n.scroll)*float64(v.H()-h)/float64(limit))
		rd.FillF(float32(v.Xmax-2), float32(y), 2, float32(h), rasm.RGBAAlpha(mi.Text, 0.45))
	}
}

func menuDrawContent(rd *rasm.Renderer, n *Menu, row rasm.Rect, it *rasm.MenuItem, text [4]uint8, showIcons bool) {
	uu := float32(rasm.RendererOf(n).Unit())
	ry, rh := row.Ymin, row.H()
	tx := float32(row.Xmin + rasm.RendererOf(n).Pad())

	if showIcons {
		cx := tx + float32(rasm.RendererOf(n).IconSize())*0.5 - 0.1*uu
		menuDrawIcon(rd, it, cx, float32(ry)+float32(rh)*0.5)

		tx += float32(rasm.RendererOf(n).IconSize()) + 0.2*uu
	}

	rd.ClipPush(row.Xmin, row.Ymin, row.W(), rh)

	lr := row

	lr.Xmin = rasm.IRound(tx)

	lr.Xmax -= rd.Pad()

	if len(it.Sub) > 0 {
		lr.Xmax -= rd.Unit()
	}

	if it.Shortcut != "" {
		sc := text

		sc[3] = uint8(float32(sc[3]) * 0.75)

		sw := min(rasm.IRound(rd.TextWidth(it.Shortcut, false)), lr.W()/2)

		if sw > 0 {
			sr := rasm.R(lr.Xmax-sw, ry, sw, rh)
			rd.TextInPad(sr, it.Shortcut, sc, rasm.AlignRight, false, 0)

			lr.Xmax = sr.Xmin - rd.Pad()
		}
	}

	menuTextPath(rd, lr, it.Text, text)
	rd.ClipPop()

	if len(it.Sub) > 0 {
		ac := text

		ac[3] = uint8(float32(ac[3]) * 0.8)
		rd.Icon(icons.RightArrow(), float32(row.Xmax)-0.5*uu,
			float32(ry)+float32(rh)*0.5, &ac, 1, 0.6*uu)
	}
}

func menuDrawIcon(rd *rasm.Renderer, it *rasm.MenuItem, cx, cy float32) {
	if it.Checked >= 0 {
		menuCheckIcon(rd, cx, cy, it.Checked > 0)
	} else if !it.Icon.IsZero() {
		alpha := float32(1)
		if it.Enabled == 0 {
			alpha = 0.5
		}

		rd.Icon(it.Icon, cx, cy, nil, alpha, 0)
	}
}

// Destroy releases both the source items and filtered results.
func (n *Menu) Destroy() {
	rasm.MenuSpecFree(n.all)
	rasm.MenuSpecFree(n.filtered)
}

// A11yItem reports a visible menu row to accessibility clients.
func (n *Menu) A11yItem(i int, r *rasm.A11yNode) bool {
	items := menuItems(n)
	if i >= len(items) {
		return false
	}

	it := &items[i]
	if menuSpecIsSep(it) {
		return true // generic: not shown
	}

	r.Role = rasm.RoleMenuItem
	if it.Checked >= 0 {
		r.Role = rasm.RoleMenuItemCheckbox
	}

	r.Name = it.Text
	_, r.Description = ItemPayload(*it)
	r.Flags = rasm.A11yClickable | rasm.A11yFocusable

	if it.Enabled == 0 {
		r.Flags |= rasm.A11yDisabled
	}

	if it.Checked >= 0 {
		r.Flags |= rasm.A11yCheckable
		if it.Checked != 0 {
			r.Flags |= rasm.A11yChecked
		}
	}

	if len(it.Sub) > 0 {
		r.Flags |= rasm.A11yPopup | rasm.A11yExpandable
		if menuChildRow(n) == i {
			r.Flags |= rasm.A11yExpanded
		}
	}

	rr := RowRect(n, i)

	r.X, r.Y, r.W, r.H = float32(rr.Xmin), float32(rr.Ymin), float32(rr.W()), float32(rr.H())

	return true
}

// A11yDo handles accessibility actions on a menu row.
func (n *Menu) A11yDo(item, action int) int {
	if item < 0 || item >= n.RowCount() {
		return 0
	}

	if action == rasm.A11yClick || action == rasm.A11yExpand {
		menuPick(n, item)

		return 1
	}

	if action == rasm.A11yFocus {
		n.Hot = item
		n.reveal(item)
		rasm.Invalidate(n)

		return 1
	}

	return 0
}

// OpenMenu highlights the current item and places the menu at a supplied nonzero point.
func OpenMenu(ctx *rasm.Context, owner rasm.Widget, items []rasm.MenuItem, opt Opt, atX, atY int) {
	menu := New(items, opt)
	if atX > rasm.PlaceNone && atY > rasm.PlaceNone && (atX != 0 || atY != 0) {
		pl := menu.Placement()

		pl.AtX, pl.AtY = atX, atY
	}

	ctx.OpenPopup(menu, owner, nil)
}

type rowProvider interface {
	rasm.Widget
	RowCount() int
	RowRect(int) rasm.Rect
	RowText(int) string
}

// RowCount returns the number of visible actions and separators.
func (n *Menu) RowCount() int {
	return len(menuItems(n))
}

// RowRect returns the screen bounds of a visible row.
func (n *Menu) RowRect(i int) rasm.Rect {
	ry, rh := menuRowGeom(n, i)
	v := n.viewport()

	return rasm.R(v.Xmin, ry, v.W(), rh)
}

// RowText returns a visible label or an empty string for an invalid index.
func (n *Menu) RowText(i int) string {
	items := menuItems(n)
	if i >= 0 && i < len(items) {
		return items[i].Text
	}

	return ""
}

// RowCount returns the number of visible menu or pie rows.
func RowCount(w rasm.Widget) int {
	if p := rasm.As[rowProvider](w); p != nil {
		return p.RowCount()
	}

	return 0
}

// RowRect returns the screen bounds of a menu or pie item.
func RowRect(w rasm.Widget, i int) rasm.Rect {
	if p := rasm.As[rowProvider](w); p != nil {
		return p.RowRect(i)
	}

	return rasm.Rect{}
}

// RowText returns a menu or pie label or an empty string for an invalid index.
func RowText(w rasm.Widget, i int) string {
	if p := rasm.As[rowProvider](w); p != nil {
		return p.RowText(i)
	}

	return ""
}

// Bind enables context events and opens menus for context clicks.
func Bind(ctx *rasm.Context) {
	var history RecentSearches

	rasm.BindEvent(ctx, rasm.BuiltinKind(rasm.EvContextClick), func(event rasm.Event) {
		openContextMenu(event, &history)
	})
}

// Request carries explicit menu items for a widget-initiated context click.
type Request struct {
	rasm.PointerEvent
	Title string
	Items []rasm.MenuItem
}

func openContextMenu(event rasm.Event, history *RecentSearches) {
	if r, ok := event.(Request); ok {
		if ctx := r.N.Ctx(); ctx != nil {
			OpenMenu(ctx, r.N, r.Items, Opt{Title: r.Title, History: history}, r.X, r.Y)
		}

		return
	}

	e, ok := event.(rasm.PointerEvent)
	if !ok || e.N == nil {
		return
	}

	ctx := e.N.Ctx()
	if ctx == nil {
		return
	}

	inPopup := ctx.PopupCount() != 0

	for n := range e.N.Lineage() {
		if !n.Enabled() || ctx.PopupIndex(n) >= 0 {
			continue
		}

		items := contextItems(n, e.X, e.Y)
		if len(items) == 0 {
			continue
		}

		if inPopup && ctx.Focus != n {
			ctx.ClosePopups()
		}

		var title string

		if c, ok := n.Widget.(interface{ LabelValue() string }); ok {
			title = c.LabelValue()
		}

		OpenMenu(ctx, n, items, Opt{Title: title, History: history}, e.X, e.Y)

		return
	}
}

func contextItems(n *rasm.Base, x, y int) []rasm.MenuItem {
	if provider, ok := n.Widget.(rasm.ContextMenuProvider); ok {
		return provider.ContextItems()
	}

	if items := n.Ctx().TextContextItems(n, x, y); len(items) > 0 {
		return items
	}

	if n.Meta.Flags&rasm.ClsValue != 0 {
		return rasm.ValueContextItems(n)
	}

	return nil
}

// Choice holds the shared selection state of dropdowns and segmented selectors.
type Choice struct {
	rasm.LabelText
	IconOnly bool
	rasm.ChoiceItems
	rasm.ItemIndex
	rasm.IconItems
}

// ToText returns the current item label.
func (n *Choice) ToText() (string, bool) {
	return n.ItemText(int(n.Value)), true
}

// FromText selects the first exact label match.
func (n *Choice) FromText(s string) bool {
	for i, label := range n.Items {
		if label == s {
			n.SetValue(float64(i))

			return true
		}
	}

	return false
}

// StepBy moves toward earlier choices for positive steps and clamps at either end.
func (n *Choice) StepBy(dir int) {
	labels := n.Items
	if len(labels) > 0 {
		n.SetValue(float64(rasm.ClampI(int(n.Value)-dir, 0, len(labels)-1)))
	}
}

// Reset restores the default choice index.
func (n *Choice) Reset() {
	n.SetValue(n.Defval)
}

// PopupPick accepts an integer item index from the menu.
func (n *Choice) PopupPick(data any) {
	if idx, ok := data.(int); ok {
		n.SetValue(float64(idx)) // enum menu: the item index
	}
}

// SetIconOnly hides choice labels when enabled.
func (n *Choice) SetIconOnly(on bool) {
	owner := n.ChoiceItems.OwnerBase()
	owner.Stale()

	if n.IconOnly == on {
		return
	}

	n.IconOnly = on

	owner.Relayout()
	owner.Invalidate()
}

// OwnsPopup reports whether the node is the parent of an open popup.
func OwnsPopup(n *rasm.Base) bool {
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

// Configure initializes the labels, selection and change callback.
func (n *Choice) Configure(label string, items []string, value string, o ChoiceOpts) {
	owner := n.ChoiceItems.OwnerBase()
	o.Apply(owner.Widget)

	if label != "" {
		n.SetLabel(label)
	}

	n.SetItems(items)

	if len(o.Icons) > 0 {
		n.SetIcons(o.Icons)
	}

	if value == "" {
		n.SetValueInitial(-1)
	} else {
		for i, it := range items {
			if it == value {
				n.SetValueInitial(float64(i))

				break
			}
		}
	}

	n.SetDefault(n.Value)

	if o.OnChange != nil {
		cb := o.OnChange

		rasm.On(owner.Widget, rasm.Handlers{Change: func(rasm.Widget) { cb(n.ItemText(int(n.Value))) }})
	}
}

// Item describes a menu entry or a separator when Text is "-".
type Item struct {
	Text        string
	Icon        icons.Icon
	Shortcut    string
	Description string
	Checked     *bool // nil: no checkbox; false/true: a checkbox
	Disabled    bool
	OnClick     func()
	Sub         []Item
	Data        any // PopupPick payload
	Ref         any // call event payload when OnClick is nil
}

// Separator is a separator entry.
func Separator() Item {
	return Item{Text: "-"}
}

// rasm.MenuItem has no description slot, so keep it with the row through filtering and submenu copies.
type describedItem struct {
	description string
	data        any
}

// ItemPayload returns the original pick data and accessible description.
func ItemPayload(item rasm.MenuItem) (any, string) {
	if d, ok := item.Data.(describedItem); ok {
		return d.data, d.description
	}

	return item.Data, item.Shortcut
}

// Spec converts menu entries to a kernel menu specification.
func Spec(items []Item) []rasm.MenuItem {
	if len(items) == 0 {
		return nil
	}

	out := make([]rasm.MenuItem, len(items))
	for i, it := range items {
		out[i] = rasm.MenuItem{
			Text:     it.Text,
			Icon:     it.Icon,
			Shortcut: it.Shortcut,
			Checked:  -1,
			Enabled:  1,
			Sub:      Spec(it.Sub),
			Data:     it.Data,
			Ref:      it.Ref,
		}
		if it.Text == "" {
			out[i].Text = "-"
		}

		if it.Description != "" {
			out[i].Data = describedItem{it.Description, it.Data}
		}

		if it.Checked != nil {
			if *it.Checked {
				out[i].Checked = 1
			} else {
				out[i].Checked = 0
			}
		}

		if it.Disabled {
			out[i].Enabled = 0
		}

		if it.OnClick != nil {
			cb := it.OnClick

			out[i].Fn = func(any) { cb() }
		}
	}

	return out
}

// OpenPalette opens a searchable list of leaf commands near the top of the window.
func OpenPalette(ctx *rasm.Context, items []Item, history *RecentSearches) {
	if ctx == nil {
		return
	}

	commands := menuFilterWalk(nil, Spec(items), "", true)
	m := New(commands, Opt{Title: "Type a command…", History: history})

	m.palette = true
	m.place.CaptureKeys = true
	m.place.AtX = max(0, (ctx.WinW-24*rasm.CtxRenderer(ctx).Unit())/2)
	m.place.AtY = ctx.WinH / 8
	ctx.OpenPopup(m, nil, nil)
	menuStep(m, 1)
}

// Show opens a popup menu when the context is non-nil.
func Show(ctx *rasm.Context, w rasm.Widget, items []Item, o Opts) {
	if ctx == nil {
		return
	}

	spec := menuSpecPick(items, o.OnPick)
	x, y := rasm.PlaceNone, rasm.PlaceNone

	if o.At != nil {
		x, y = o.At[0], o.At[1]
	}

	OpenMenu(ctx, w, spec, Opt{Title: o.Title, History: o.History}, x, y)
}

// menuSpecPick calls onPick with the text only for items without a callback, reference or popup payload.
func menuSpecPick(items []Item, onPick func(text string)) []rasm.MenuItem {
	spec := Spec(items)
	if onPick == nil {
		return spec
	}

	var walk func(us []Item, ks []rasm.MenuItem)

	walk = func(us []Item, ks []rasm.MenuItem) {
		for i := range us {
			text := us[i].Text
			unbound := ks[i].Fn == nil && ks[i].Ref == nil && us[i].Data == nil

			if unbound && text != "-" && text != "" {
				ks[i].Fn = func(any) { onPick(text) }
			}

			if len(us[i].Sub) > 0 && i < len(ks) {
				walk(us[i].Sub, ks[i].Sub)
			}
		}
	}
	walk(items, spec)

	return spec
}

// RecentSearches ranks choices across menus that share it. Its zero value is ready to use.
type RecentSearches struct {
	cache            core.RecentCache
	clock            int
	disabled         bool
	clearedSinceLoad bool
}

// Enable turns recent search tracking on or off.
func (h *RecentSearches) Enable(enabled bool) {
	h.cache.Mu.Lock()
	defer h.cache.Mu.Unlock()

	h.disabled = !enabled
}

// Clear clears the shared cache in place.
func (h *RecentSearches) Clear() {
	h.cache.Mu.Lock()
	defer h.cache.Mu.Unlock()

	clear(h.cache.LogicalTimeByStr)

	h.clock = 0
	h.clearedSinceLoad = true
}

// Add ranks the chosen item first for subsequent short queries.
func (h *RecentSearches) Add(chosen string) {
	h.cache.Mu.Lock()
	defer h.cache.Mu.Unlock()

	if h.disabled {
		return
	}

	h.record(chosen)
}

// Cache returns the shared cache or nil when tracking is disabled.
func (h *RecentSearches) Cache() *core.RecentCache {
	h.cache.Mu.Lock()
	defer h.cache.Mu.Unlock()

	if h.disabled {
		return nil
	}

	return &h.cache
}

// Save writes oldest first and removes the file only after an explicit clear.
func (h *RecentSearches) Save(path string) error {
	h.cache.Mu.Lock()
	defer h.cache.Mu.Unlock()

	if h.disabled || path == "" {
		return nil
	}

	if len(h.cache.LogicalTimeByStr) == 0 {
		if !h.clearedSinceLoad {
			return nil
		}

		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}

		h.clearedSinceLoad = false

		return nil
	}

	type entry struct {
		time int
		str  string
	}

	values := make([]entry, 0, len(h.cache.LogicalTimeByStr))
	for str, t := range h.cache.LogicalTimeByStr {
		values = append(values, entry{t, str})
	}

	slices.SortFunc(values, func(a, b entry) int {
		return cmp.Or(cmp.Compare(a.time, b.time), strings.Compare(a.str, b.str))
	})

	var b strings.Builder

	for _, e := range values {
		b.WriteString(e.str)
		b.WriteByte('\n')
	}

	if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
		return err
	}

	h.clearedSinceLoad = false

	return nil
}

// Load reads complete choices from the last MiB of the history file.
func (h *RecentSearches) Load(path string) error {
	return h.LoadLimit(path, maxRecentBytes)
}

// LoadLimit reads the newest complete lines within a byte budget; nonpositive uses 1 MiB.
func (h *RecentSearches) LoadLimit(path string, budget int) error {
	if budget <= 0 {
		budget = maxRecentBytes
	}

	h.cache.Mu.Lock()
	defer h.cache.Mu.Unlock()

	if h.disabled || path == "" {
		return nil
	}

	clear(h.cache.LogicalTimeByStr)

	h.clock = 0
	h.clearedSinceLoad = false

	data, err := readRecentTail(path, budget)

	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	for raw := range strings.Lines(string(data)) {
		h.record(strings.TrimSuffix(raw, "\n"))
	}

	return nil
}

func (h *RecentSearches) record(chosen string) {
	if h.cache.LogicalTimeByStr == nil {
		h.cache.LogicalTimeByStr = make(map[string]int)
	}

	h.cache.LogicalTimeByStr[chosen] = h.clock
	h.clock++
}

func readRecentTail(path string, budget int) ([]byte, error) {
	fp, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	defer func() { _ = fp.Close() }()

	st, err := fp.Stat()
	if err != nil {
		return nil, err
	}

	cut := st.Size() > int64(budget)
	if cut { // one extra byte tells whether the tail starts on a line boundary
		if _, err := fp.Seek(st.Size()-int64(budget)-1, io.SeekStart); err != nil {
			return nil, err
		}
	}

	size := int64(budget)
	if cut {
		size++
	}

	data, err := io.ReadAll(io.LimitReader(fp, size))
	if err != nil {
		return nil, err
	}

	if !cut {
		return data, nil
	}

	if len(data) > budget {
		if data[0] == '\n' {
			return data[1:], nil
		}

		data = data[1:]
	}

	if i := bytes.IndexByte(data, '\n'); i >= 0 {
		return data[i+1:], nil
	}

	return nil, nil
}

const maxRecentBytes = 1 << 20

// Arrange keeps the highlighted row in view when the window or menu changes size.
func (n *Menu) Arrange(_ *rasm.Renderer) {
	n.offsets = n.offsets[:0]
	n.scroll = min(n.scroll, n.scrollLimit())
	n.reveal(n.Hot)
}

// Wheel scrolls the rows beneath a fixed header and closes displaced submenus.
func (n *Menu) Wheel(e *rasm.InputEvent) int {
	limit := n.scrollLimit()
	step := e.Delta * menuRowH(n) * 2

	if e.WheelY != 0 {
		step = rasm.ScrollTake(&n.wheelRem, e.WheelY)
	}

	next := rasm.ClampI(n.scroll-step, 0, limit)
	if rasm.ScrollAtEnd(next, limit, e.WheelY) {
		n.wheelRem = 0
	}

	if next != n.scroll {
		n.scroll = next
		n.Hot = menuRowAt(n, e.Y)

		if menuChildRow(n) >= 0 {
			n.Ctx().ClosePopupsAfter(n)
		}

		rasm.Invalidate(n)
	}

	return 1
}

func (n *Menu) rowOffsets() []int {
	if len(n.offsets) == 0 {
		row, sep := menuRowH(n), menuSepH(n)
		items := menuItems(n)

		if cap(n.offsets) < len(items)+1 || len(items)+1 < cap(n.offsets)/4 {
			n.offsets = make([]int, len(items)+1)
		} else {
			n.offsets = n.offsets[:len(items)+1]
		}

		for i := range items {
			h := row
			if menuSpecIsSep(&items[i]) {
				h = sep
			}

			n.offsets[i+1] = n.offsets[i] + h
		}
	}

	return n.offsets
}

func (n *Menu) viewport() rasm.Rect {
	p := min(menuPad(n), n.H/4, n.W/4)
	title := menuTitleH(n)

	if n.H-2*p < title+menuRowH(n) {
		title = 0
	}

	return rasm.R(n.X+p, n.Y+p+title, n.W-2*p, n.H-2*p-title)
}

func (n *Menu) scrollLimit() int {
	offsets := n.rowOffsets()

	return max(0, offsets[len(offsets)-1]-n.viewport().H())
}

func (n *Menu) reveal(row int) {
	if row < 0 || row >= n.RowCount() {
		return
	}

	offsets := n.rowOffsets()

	n.scroll = min(offsets[row], max(n.scroll, offsets[row+1]-n.viewport().H()))
}

func (n *Menu) rowIndex(y int) int {
	offsets := n.rowOffsets()
	pos := y - n.viewport().Ymin + n.scroll

	return sort.Search(len(offsets)-1, func(i int) bool { return offsets[i+1] > pos })
}

func menuRowGeom(n *Menu, row int) (y, h int) {
	offsets := n.rowOffsets()
	if row < 0 || row >= len(offsets)-1 {
		return n.viewport().Ymin + offsets[len(offsets)-1] - n.scroll, 0
	}

	return n.viewport().Ymin + offsets[row] - n.scroll, offsets[row+1] - offsets[row]
}

func menuRowAt(n *Menu, y int) int {
	v := n.viewport()
	if y < v.Ymin || y >= v.Ymax {
		return -1
	}

	items := menuItems(n)
	i := n.rowIndex(y)

	if i >= len(items) || menuSpecIsSep(&items[i]) || items[i].Enabled == 0 {
		return -1
	}

	return i
}
