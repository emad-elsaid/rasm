// SPDX-License-Identifier: GPL-3.0-or-later

// Package menu provides searchable popup menus and shared menu entries.
package menu

import (
	"bytes"
	"cmp"
	"errors"
	"image"
	"io"
	"maps"
	"math"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/selectionmenu"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func menuSpecIsSep(s *rasm.MenuItem) bool {
	return s.Text == "" || s.Text == "-"
}

// Menu presents searchable rows with optional nested submenus.
type Menu struct {
	caption text.Text
	rasm.Base
	Hot int

	place    rasm.PopupPlacement
	Items    []rasm.MenuItem
	filtered []rasm.MenuItem // search results (owned)
	sources  []*rasm.MenuItem
	Title    string
	Current  string
	query    string
	History  *RecentSearches
	palette  bool
	choices  bool
	fromRow  int // the parent menu's row that opened this submenu
	unit     float32
	offsets  []int
	scroll   int
	wheelRem float32
}

// Init binds the menu at its final address.
func (n *Menu) Init() {
	if n.Widget() != nil {
		return
	}

	if n.History == nil {
		n.History = &RecentSearches{}
	}

	rasm.InitBase(n)
	n.caption.Decorate()

	n.Items = rasm.MenuSpecCopy(n.Items)
	n.fromRow = -1
	n.place.Reset()

	n.place.FitWindow = true
	n.Hot = -1

	if n.Current != "" {
		for i := range n.Items {
			if !menuSpecIsSep(&n.Items[i]) && n.Items[i].Text == n.Current {
				n.Hot = i
			}
		}
	}
}

// ChildCount reports the number of inline controls.
func (*Menu) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (n *Menu) Child(i int) rasm.Widget {
	if i == 0 {
		return &n.caption
	}

	return nil
}

// HoveredIndex returns the highlighted row or -1.
func (n *Menu) HoveredIndex() int {
	return n.Hot
}

// WidgetInfo marks the menu as an interactive popup.
func (*Menu) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "menu", A11yRole: a11y.RoleMenu, Flags: rasm.ClsInteractive | rasm.ClsPopup}
}

// Placement returns the mutable popup anchor settings.
func (n *Menu) Placement() *rasm.PopupPlacement {
	return &n.place
}

func menuItems(n *Menu) []rasm.MenuItem {
	if n.query != "" {
		return n.filtered
	}

	return n.Items
}

func menuPad(n *Menu) int {
	return scalar.IRound(0.2 * n.unit)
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
func (n *Menu) Measure(rd *rasm.Renderer) (width, height float32) {
	items := menuItems(n)
	uu := rd.LayoutUnit()
	textW, scW := float32(0), float32(0)
	sub := false

	var rows float32

	for i := range items {
		if menuSpecIsSep(&items[i]) {
			rows += 0.5

			continue
		}

		rows++

		textW = max(textW, menuPathWidth(rd, items[i].Text))

		if items[i].Shortcut != "" {
			scW = max(scW, text.PlainWidth(rd, items[i].Shortcut))
		}

		sub = sub || len(items[i].Sub) > 0
	}

	w := textW + 2*rd.LayoutPad()
	if menuHasIcons(items) {
		w += 16*rd.Scale() + 0.3*uu
	}

	if scW > 0 {
		w += scW + 1.5*uu
	}

	if sub {
		w += uu
	}

	if n.Title != "" {
		w = max(w, text.PlainWidth(rd, n.Title)+2*rd.LayoutPad())
	}

	w = max(w, 9*uu) + 0.4*uu
	if n.palette {
		w = 24 * uu
		rows = min(rows, 12)
	}

	return w, max(rows, 1)*uu + n.titleHeight(uu) + 0.4*uu
}

func menuChildRow(n *Menu) int {
	ctx := n.Ctx()
	if ctx == nil {
		return -1
	}

	k := ctx.Popups.Index(n)
	if k >= 0 && k+1 < ctx.Popups.Len() && ctx.Popups.Owner(k+1) == &n.Base {
		if m := rasm.As[*Menu](ctx.Popups.At(k + 1)); m != nil {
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

	sub := rasm.Init(&Menu{Items: items[row].Sub, History: n.History})
	n.reveal(row)

	ry, _ := menuRowGeom(n, row)

	sub.place.SideX = n.X + n.W
	sub.place.SideY = ry - menuPad(n)
	sub.place.SideXL = n.X
	sub.fromRow = row
	ctx.Popups.Open(sub, n, n)
}

func menuRoot(n *Menu) *Menu {
	for {
		parent := rasm.As[*Menu](n.ParentWidget())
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
	owner := root.Parent()

	if root.query != "" {
		root.History.Add(items[row].Text)
	}

	if i := ctx.Popups.Index(root); i > 0 && owner == ctx.Focus {
		ctx.Popups.CloseAfter(ctx.Popups.At(i - 1))
	} else {
		ctx.Popups.CloseAll()
	}

	switch {
	case fn != nil:
		fn(data)
	case ref != nil:
		ctx.Emit(owner, rasm.EvCall, ref, 0, 0)
	case owner != nil:
		if picker, ok := owner.Widget().(interface{ PopupPick(value any) }); ok {
			picker.PopupPick(data)
		}
	}
}

type menuLeaf struct {
	rasm.MenuItem
	source *rasm.MenuItem
}

// menuFilterWalk appends leaves with their full path and inherited enabled state.
func menuFilterWalk(dst []menuLeaf, items []rasm.MenuItem, path string, parentEnabled bool) []menuLeaf {
	for i, it := range items {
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
		dst = append(dst, menuLeaf{it, &items[i]})
	}

	return dst
}

func menuFilter(n *Menu) {
	n.offsets = n.offsets[:0]
	n.scroll, n.wheelRem = 0, 0

	n.filtered = nil
	n.sources = nil

	if n.query != "" {
		// Index every leaf by its full path, such as "Menu > Sub > Item".
		all := menuFilterWalk(nil, n.Items, "", true)

		search := newStringSearch[*menuLeaf](n.History.recent(), heuristicLastGroup)
		for i := range all {
			search.Add(all[i].Text, &all[i], 0)
		}

		found := search.Query(n.query)

		n.filtered = make([]rasm.MenuItem, 0, len(found))
		n.sources = make([]*rasm.MenuItem, 0, len(found))

		for _, leaf := range found {
			n.filtered = append(n.filtered, leaf.MenuItem)
			n.sources = append(n.sources, leaf.source)
		}
	}

	n.Hot = -1
	if n.palette {
		menuStep(n, 1)
	} else if n.query != "" && len(n.filtered) > 0 {
		n.Hot = 0
	}

	n.Relayout()

	if ctx := n.Ctx(); ctx != nil {
		ctx.Popups.CloseAfter(n)
		n.Invalidate() // old size
		rasm.PopupPlace(n, ctx.WinW, ctx.WinH)
	}

	n.Invalidate()
}

// PointerMove tracks the hovered row and updates submenus.
func (n *Menu) PointerMove(e *input.Event) int {
	hot := menuRowAt(n, e.Y)
	if hot == n.Hot {
		return 0
	}

	n.Hot = hot
	n.Invalidate()

	items := menuItems(n)
	if hot >= 0 && len(items[hot].Sub) > 0 {
		menuOpenSub(n, hot)
	} else if hot >= 0 && menuChildRow(n) >= 0 {
		n.Ctx().Popups.CloseAfter(n)
	}

	return 1
}

// Press consumes the press so selection can wait for release.
func (n *Menu) Press(e *input.Event) int {
	return 1
}

// Release picks the row under the pointer inside the menu.
func (n *Menu) Release(e *input.Event) int {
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
			n.Invalidate()

			return
		}
	}
}

func menuSearchKey(n *Menu, e *input.Event) int {
	if input.KeysymIs(e.Keysym, "Escape") && n.query != "" {
		n.query = ""
		menuFilter(n)

		return 1
	}

	if input.KeysymIs(e.Keysym, "BackSpace") && n.query != "" {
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

	if e.Text != "" && e.Text[0] >= 0x20 && !e.Ctrl() {
		n.query += e.Text
		menuFilter(n)

		return 1
	}

	return 0
}

// Key handles row navigation, selection and search.
func (n *Menu) Key(e *input.Event) int {
	items := menuItems(n)

	if input.KeysymIs(e.Keysym, "Down") || input.KeysymIs(e.Keysym, "Up") {
		if input.KeysymIs(e.Keysym, "Down") {
			menuStep(n, 1)
		} else {
			menuStep(n, -1)
		}

		return 1
	}

	if input.KeysymIs(e.Keysym, "Return") || input.KeysymIs(e.Keysym, "KP_Enter") {
		menuPick(n, n.Hot)

		return 1
	}

	if input.KeysymIs(e.Keysym, "Right") && n.Hot >= 0 && n.Hot < len(items) &&
		len(items[n.Hot].Sub) > 0 {
		menuOpenSub(n, n.Hot)

		return 1
	}

	if input.KeysymIs(e.Keysym, "Left") && n.Parent() != nil && rasm.Is[*Menu](n.ParentWidget()) {
		n.Ctx().Popups.CloseAfter(n.Parent())

		return 1
	}

	// Home and End also navigate the menu.
	if input.KeysymIs(e.Keysym, "Home") || input.KeysymIs(e.Keysym, "End") {
		n.Hot = -1
		if input.KeysymIs(e.Keysym, "Home") {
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
	s := scalar.IRound(0.6 * float32(rd.Unit()))
	r := rasm.Pixels(int(cx-float32(s)*0.5), int(cy-float32(s)*0.5), s, s)
	state := 0

	if on {
		state = rasm.STSelect
	}

	w := rasm.WidgetState(&rd.Theme.Option, state)
	checkbox.DrawOption(rd, &w, &r, state, float32(scalar.Btoi(on)))
}

const pathSeparator = " ▸ "

func menuPathWidth(rd *rasm.Renderer, s string) float32 {
	var width float32

	for {
		part, rest, more := strings.Cut(s, pathSeparator)
		w := text.PlainWidth(rd, part)

		if !more {
			return width + w
		}

		width += w + 2*text.PlainWidth(rd, " ") + 0.3*rd.FontSize()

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
func menuTextPath(rd *rasm.Renderer, caption *text.Text, r image.Rectangle, s string, c [4]uint8) {
	s = menuFitPath(rd, s, r.Dx())
	for r.Dx() > 0 {
		part, rest, more := strings.Cut(s, pathSeparator)
		caption.Paint(rd, r, part, c, rasm.AlignLeft, 0)

		if !more {
			return
		}

		w := text.PlainWidth(rd, part)
		gap := text.PlainWidth(rd, " ")
		tri := 0.3 * rd.FontSize()
		x := float32(r.Min.X) + w
		rd.Tria(x+gap+tri*0.4, float32(r.Min.Y)+float32(r.Dy())*0.5, 'h', colors.RGBA(c), tri*0.5)

		r.Min.X += scalar.IRound(w + 2*gap + tri)

		s = rest
	}
}

// DrawTree paints the title or query, item rows and submenu indicators.
func (n *Menu) DrawTree(rd *rasm.Renderer) {
	r := n.revealBackground(rd)
	v := n.viewport()
	p := v.Min.X - n.X
	th := v.Min.Y - n.Y - p
	rd.ClipPush(r.Min.X, r.Min.Y, r.Dx(), r.Dy())

	defer rd.ClipPop()

	uu := float32(rasm.RendererOf(n).Unit())
	mi := &rd.Theme.MenuItem

	if th > 0 && n.query != "" {
		var ic [4]uint8

		copy(ic[:], mi.Text[:])

		ic[3] = 180
		rd.Icon(icons.Search(), float32(n.X+p)+0.2*uu+float32(rasm.RendererOf(n).IconSize())*0.5,
			float32(n.Y+p)+float32(th)*0.5, &ic, 1, 0)

		qr := rasm.Pixels(n.X+p, n.Y+p, v.Dx(), th)

		qr.Min.X += rd.IconSize() + int(0.3*uu) - rd.Pad()
		n.caption.Paint(rd, qr, n.query, mi.Text, rasm.AlignLeft, rd.Pad())
	} else if th > 0 && n.Title != "" {
		tr := rasm.Pixels(n.X+p, n.Y+p, n.W-2*p, th)
		n.caption.Paint(rd, tr, n.Title, rd.Theme.MenuBack.Text, rasm.AlignLeft, rd.Pad())
	}

	items := menuItems(n)

	rd.ClipPush(v.Min.X, v.Min.Y, v.Dx(), v.Dy())

	defer rd.ClipPop()

	if len(items) == 0 && n.query != "" {
		nr := rasm.Pixels(n.X+p, n.Y+p+th, n.W-2*p, rasm.RendererOf(n).Unit())
		tc := mi.Text

		tc[3] = 128
		n.caption.Paint(rd, nr, "No results found", tc, rasm.AlignLeft, rd.Pad())
	}

	menuDrawRows(rd, n, items, n.Current)
}

// DrawBackground paints a menu-style popup with a short inset and fade.
func DrawBackground(rd *rasm.Renderer, popup rasm.Widget, r image.Rectangle) {
	f := entrance(rd, popup, rd.Theme.Motion.Color)
	inset := min(r.Dy()/4, scalar.IRound((1-f)*rd.Scale()*3))

	r.Min.Y += inset

	r.Max.Y -= inset
	drawSurface(rd, r, f)
}

func entrance(rd *rasm.Renderer, popup rasm.Widget, timing theme.Transition) float32 {
	if rd.Ctx == nil || rd.Ctx.Popups.Index(popup) < 0 {
		return 1
	}

	type popupEntrance struct{}

	return rd.TweenFrom(popupEntrance{}, 0, 1, timing)
}

func drawSurface(rd *rasm.Renderer, r image.Rectangle, f float32) {
	style := rd.Theme.MenuBack

	style.NoEmboss = 1
	style.Inner[3] = uint8(float32(style.Inner[3]) * (.75 + .25*f))
	rd.ShadowRect(r, rd.WidgetRadius(&style))
	rd.Box(r, rasm.CnrAll, &style)
}

func menuDrawRows(rd *rasm.Renderer, n *Menu, items []rasm.MenuItem, current string) {
	v := n.viewport()
	mi := &rd.Theme.MenuItem
	hasIcons := menuHasIcons(items)

	openChild := menuChildRow(n)
	for i := n.rowIndex(v.Min.Y); i < len(items); i++ {
		row := n.RowRect(i)
		if row.Min.Y >= v.Max.Y {
			break
		}

		it := &items[i]
		if menuSpecIsSep(it) {
			rd.FillF(
				float32(row.Min.X+rasm.RendererOf(n).Pad()),
				float32(row.Min.Y+row.Dy()/2),
				float32(row.Dx()-2*rasm.RendererOf(n).Pad()),
				1,
				colors.RGBAAlpha(mi.Text, 0.15),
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

		w := itemColors(mi, st)
		if st&(rasm.STHover|rasm.STActiveDefault) == 0 {
			w.Inner[3], w.Outline[3] = 0, 0
		}

		w = rd.ItemState(i, w, st)

		if w.Inner[3] != 0 || w.Outline[3] != 0 {
			pad := rd.Unit() / 8
			wr := row

			wr.Min.X, wr.Max.X = row.Min.X+pad, row.Max.X-pad
			rd.Box(wr, rasm.CnrAll, &w)
		}

		menuDrawContent(rd, n, row, it, w.Text, hasIcons)
	}

	if limit := n.scrollLimit(); limit > 0 {
		h := max(2, int(float64(v.Dy())*float64(v.Dy())/float64(limit+v.Dy())))
		y := v.Min.Y + int(float64(n.scroll)*float64(v.Dy()-h)/float64(limit))
		rd.FillF(float32(v.Max.X-2), float32(y), 2, float32(h), colors.RGBAAlpha(mi.Text, 0.45))
	}
}

func menuDrawContent(
	rd *rasm.Renderer,
	n *Menu,
	row image.Rectangle,
	it *rasm.MenuItem,
	ink [4]uint8,
	showIcons bool,
) {
	uu := float32(rasm.RendererOf(n).Unit())
	ry, rh := row.Min.Y, row.Dy()
	tx := float32(row.Min.X + rasm.RendererOf(n).Pad())

	if showIcons {
		cx := tx + float32(rasm.RendererOf(n).IconSize())*0.5 - 0.1*uu
		menuDrawIcon(rd, it, cx, float32(ry)+float32(rh)*0.5)

		tx += float32(rasm.RendererOf(n).IconSize()) + 0.2*uu
	}

	rd.ClipPush(row.Min.X, row.Min.Y, row.Dx(), rh)

	lr := row

	lr.Min.X = scalar.IRound(tx)

	lr.Max.X -= rd.Pad()

	if len(it.Sub) > 0 {
		lr.Max.X -= rd.Unit()
	}

	if it.Shortcut != "" {
		sc := ink

		sc[3] = uint8(float32(sc[3]) * 0.75)

		sw := min(scalar.IRound(text.PlainWidth(rd, it.Shortcut)), lr.Dx()/2)

		if sw > 0 {
			sr := rasm.Pixels(lr.Max.X-sw, ry, sw, rh)
			n.caption.Paint(rd, sr, it.Shortcut, sc, rasm.AlignRight, 0)

			lr.Max.X = sr.Min.X - rd.Pad()
		}
	}

	menuTextPath(rd, &n.caption, lr, it.Text, ink)
	rd.ClipPop()

	if len(it.Sub) > 0 {
		ac := ink

		ac[3] = uint8(float32(ac[3]) * 0.8)
		rd.Icon(icons.RightArrow(), float32(row.Max.X)-0.5*uu,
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

// A11yItem reports a visible menu row to accessibility clients.
func (n *Menu) A11yItem(i int, r *a11y.Node) bool {
	items := menuItems(n)
	if i >= len(items) {
		return false
	}

	it := &items[i]
	if menuSpecIsSep(it) {
		return true // generic: not shown
	}

	source := it
	if n.query != "" {
		source = n.sources[i]
	}

	r.ID = a11y.ItemID(source, 0)
	r.Role = a11y.RoleMenuItem

	if it.Checked >= 0 {
		r.Role = a11y.RoleMenuItemCheckbox
	}

	r.Name = it.Text
	_, r.Description = ItemPayload(*it)
	r.Flags = a11y.Clickable | a11y.Focusable

	if it.Enabled == 0 {
		r.Flags |= a11y.Disabled
	}

	if it.Checked >= 0 {
		r.Flags |= a11y.Checkable
		if it.Checked != 0 {
			r.Flags |= a11y.Checked
		}
	}

	if len(it.Sub) > 0 {
		r.Flags |= a11y.Popup | a11y.Expandable
		if menuChildRow(n) == i {
			r.Flags |= a11y.Expanded
		}
	}

	rr := RowRect(n, i)

	r.X, r.Y, r.W, r.H = float32(rr.Min.X), float32(rr.Min.Y), float32(rr.Dx()), float32(rr.Dy())

	return true
}

// A11yDo handles accessibility actions on a menu row.
func (n *Menu) A11yDo(item, action int) int {
	if item < 0 || item >= n.RowCount() {
		return 0
	}

	if action == a11y.Click || action == a11y.Expand {
		menuPick(n, item)

		return 1
	}

	if action == a11y.Focus {
		n.Hot = item
		n.reveal(item)
		n.Invalidate()

		return 1
	}

	return 0
}

// OpenMenu places the menu at a supplied nonzero point.
func OpenMenu(ctx *rasm.Context, owner rasm.Widget, popup *Menu, atX, atY int) {
	popup.Init()

	if atX > rasm.PlaceNone && atY > rasm.PlaceNone && (atX != 0 || atY != 0) {
		popup.place.AtX, popup.place.AtY = atX, atY
	}

	ctx.Popups.Open(popup, owner, nil)
}

type rowProvider interface {
	rasm.Widget
	RowCount() int
	RowRect(index int) image.Rectangle
	RowText(index int) string
}

// RowCount returns the number of visible actions and separators.
func (n *Menu) RowCount() int {
	return len(menuItems(n))
}

// RowRect returns the screen bounds of a visible row.
func (n *Menu) RowRect(i int) image.Rectangle {
	ry, rh := menuRowGeom(n, i)
	v := n.viewport()

	return rasm.Pixels(v.Min.X, ry, v.Dx(), rh)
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
func RowRect(w rasm.Widget, i int) image.Rectangle {
	if p := rasm.As[rowProvider](w); p != nil {
		return p.RowRect(i)
	}

	return image.Rectangle{}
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
			OpenMenu(ctx, r.N, &Menu{Items: r.Items, Title: r.Title, History: history}, r.X, r.Y)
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

	inPopup := ctx.Popups.Len() != 0

	for n := range e.N.Lineage() {
		if !n.Enabled() || ctx.Popups.Index(n) >= 0 {
			continue
		}

		items := contextItems(n, e.X, e.Y)
		if items == nil {
			continue
		}

		if len(items) == 0 {
			return
		}

		if inPopup && ctx.Focus != n {
			ctx.Popups.CloseAll()
		}

		var title string

		if c, ok := n.Widget().(interface{ LabelValue() string }); ok {
			title = c.LabelValue()
		}

		OpenMenu(ctx, n, &Menu{Items: items, Title: title, History: history}, e.X, e.Y)

		return
	}
}

func contextItems(n *rasm.Base, x, y int) []rasm.MenuItem {
	if provider, ok := n.Widget().(interface{ ContextItems() []rasm.MenuItem }); ok {
		if items := provider.ContextItems(); len(items) != 0 {
			return items
		}

		return nil
	}

	if items := selectionmenu.Items(n, x, y); items != nil {
		return items
	}

	if n.Meta.Flags&rasm.ClsValue != 0 {
		return ValueContextItems(n)
	}

	return nil
}

// Choice holds the shared selection state of dropdowns and segmented selectors.
type Choice struct {
	Initial  string
	OnChange func(string)
	rasm.Binding
	rasm.ChangeHook
	Label         string
	IconOnly      bool
	Items         []string // Read-only while mounted; replace choices with SetItems.
	ItemIcons     []icons.Icon
	Value, Defval float64
	NoUndo        bool
}

// SetItems replaces the choices, silently clamps the selected index and dismisses the old choice menu.
func (n *Choice) SetItems(items []string) {
	owner := n.OwnerBase()

	n.Items = slices.Clone(items)
	n.Value = min(n.Value, float64(max(0, len(items)-1)))

	owner.Relayout()
	owner.Invalidate()

	if i := ownedPopup(owner); i >= 0 {
		stack := &owner.Ctx().Popups
		if m := rasm.As[*Menu](stack.At(i)); m != nil && m.choices {
			stack.CloseAfter(stack.At(i - 1))
		}
	}
}

// OpenChoices opens a menu whose indices refer to the current choices until SetItems replaces them.
func (n *Choice) OpenChoices(popup *Menu) {
	owner := n.OwnerBase()
	ctx := owner.Ctx()

	if ctx == nil || len(n.Items) == 0 {
		return
	}

	items := make([]rasm.MenuItem, len(n.Items))
	for i, label := range n.Items {
		items[i] = rasm.MenuItem{Text: label, Icon: n.ItemIcon(i), Checked: -1, Enabled: 1, Data: i}
	}

	popup.Items = items
	popup.Init()

	popup.choices = true
	ctx.Popups.Open(popup, owner, nil)
}

// ItemText returns the label or an empty string outside the choice list.
func (n *Choice) ItemText(i int) string {
	if i < 0 || i >= len(n.Items) {
		return ""
	}

	return n.Items[i]
}

// SetIcons copies icons in choice order.
func (n *Choice) SetIcons(items []icons.Icon) {
	owner := n.OwnerBase()

	n.ItemIcons = slices.Clone(items)

	owner.Relayout()
	owner.Invalidate()
}

// ItemIcon returns the choice icon or the zero icon when none is set.
func (n *Choice) ItemIcon(i int) icons.Icon {
	if i < 0 || i >= len(n.ItemIcons) {
		return icons.Icon{}
	}

	return n.ItemIcons[i]
}

// ScalarValue returns the selected index.
func (n *Choice) ScalarValue() float64 {
	return n.Value
}

// Bounds reports the zero lower bound and unit step of a selection.
func (*Choice) Bounds() (lo, hi, step float64, hasMin, hasMax bool) {
	return 0, 0, 1, true, false
}

// SetDefault sets the reset target.
func (n *Choice) SetDefault(value float64) {
	n.OwnerBase().Stale()

	n.Defval = value
}

// SetValueInitial synchronizes the choice with its model without changing the reset target.
func (n *Choice) SetValueInitial(value float64) {
	n.OwnerBase().Stale()
	n.SetValueSilent(value)
}

// SetValueSilent changes the selected index without notifying listeners.
func (n *Choice) SetValueSilent(value float64) {
	rasm.StoreScalar(n.OwnerBase(), &n.Value, math.Round(max(0, value)), false, n.NoUndo)
}

// SetValue notifies listeners when the selected index changes.
func (n *Choice) SetValue(value float64) {
	rasm.StoreScalar(n.OwnerBase(), &n.Value, math.Round(max(0, value)), true, n.NoUndo)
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
		n.SetValue(float64(scalar.Clamp(int(n.Value)-dir, 0, len(labels)-1)))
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
	owner := n.OwnerBase()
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
	return ownedPopup(n) >= 0
}

func ownedPopup(n *rasm.Base) int {
	ctx := n.Ctx()
	if ctx == nil {
		return -1
	}

	for index := range ctx.Popups.Len() {
		if ctx.Popups.Owner(index) == n {
			return index
		}
	}

	return -1
}

// Configure resolves the initial choice once and keeps future changes live.
func (n *Choice) Configure() {
	n.SetItems(n.Items)
	n.SetIcons(n.ItemIcons)

	if n.Initial != "" {
		if i := slices.Index(n.Items, n.Initial); i >= 0 {
			n.Value = float64(i)
		}

		n.Initial = ""
	}

	n.SetDefault(n.Value)
	rasm.On(n.OwnerBase(), rasm.Handlers{Change: func(rasm.Widget) {
		if n.OnChange != nil {
			n.OnChange(n.ItemText(int(n.Value)))
		}
	}})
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

	leaves := menuFilterWalk(nil, Spec(items), "", true)
	commands := make([]rasm.MenuItem, len(leaves))

	for i := range leaves {
		commands[i] = leaves[i].MenuItem
	}

	m := rasm.Init(&Menu{Items: commands, Title: "Type a command…", History: history})

	m.palette = true
	m.place.CaptureKeys = true
	m.place.AtX = max(0, scalar.IRound(float32(ctx.WinW)/2-12*rasm.CtxRenderer(ctx).LayoutUnit()))
	m.place.AtY = ctx.WinH / 8
	ctx.Popups.Open(m, nil, nil)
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

	OpenMenu(ctx, w, &Menu{Items: spec, Title: o.Title, History: o.History}, x, y)
}

// menuSpecPick calls onPick with the text only for items without a callback, reference or popup payload.
func menuSpecPick(items []Item, onPick func(label string)) []rasm.MenuItem {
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
	cache            recentCache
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

// recent returns the shared cache or nil when tracking is disabled.
func (h *RecentSearches) recent() *recentCache {
	h.cache.Mu.Lock()
	defer h.cache.Mu.Unlock()

	if h.disabled {
		return nil
	}

	return &h.cache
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
		if _, seekErr := fp.Seek(st.Size()-int64(budget)-1, io.SeekStart); seekErr != nil {
			return nil, seekErr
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
func (n *Menu) Arrange(rd *rasm.Renderer) {
	n.caption.Fit(rd)

	n.unit = rd.LayoutUnit()
	n.offsets = n.offsets[:0]
	n.scroll = min(n.scroll, n.scrollLimit())
	n.reveal(n.Hot)
}

// Wheel scrolls the rows beneath a fixed header and closes displaced submenus.
func (n *Menu) Wheel(e *input.Event) int {
	limit := n.scrollLimit()
	step := scalar.IRound(float32(e.Delta) * n.unit * 2)

	if e.WheelY != 0 {
		step = rasm.ScrollTake(&n.wheelRem, e.WheelY)
	}

	next := scalar.Clamp(n.scroll-step, 0, limit)
	if rasm.ScrollAtEnd(next, limit, e.WheelY) {
		n.wheelRem = 0
	}

	if next != n.scroll {
		n.scroll = next
		n.Hot = menuRowAt(n, e.Y)

		if menuChildRow(n) >= 0 {
			n.Ctx().Popups.CloseAfter(n)
		}

		n.Invalidate()
	}

	return 1
}

func (n *Menu) titleHeight(unit float32) float32 {
	if n.Title != "" || n.query != "" {
		return unit
	}

	return 0
}

func (n *Menu) rowOffsets() []int {
	if len(n.offsets) != 0 {
		return n.offsets
	}

	top := n.rowBounds().Ymin

	var units float32

	items := menuItems(n)

	if cap(n.offsets) < len(items)+1 || len(items)+1 < cap(n.offsets)/4 {
		n.offsets = make([]int, len(items)+1)
	} else {
		n.offsets = n.offsets[:len(items)+1]
	}

	for i := range items {
		if menuSpecIsSep(&items[i]) {
			units += 0.5
		} else {
			units++
		}

		n.offsets[i+1] = scalar.IRound(top+units*n.unit) - scalar.IRound(top)
	}

	return n.offsets
}

func (n *Menu) revealBackground(rd *rasm.Renderer) image.Rectangle {
	r := rasm.NodeRect(n)
	f := entrance(rd, n, rd.Theme.Motion.Expansion)

	if f < 1 {
		dx := scalar.IRound(float32(r.Dx()) * .85 * (1 - f))
		dy := scalar.IRound(float32(r.Dy()) * .85 * (1 - f))

		switch {
		case n.place.SideX != rasm.PlaceNone:
			if r.Min.X < n.place.SideX {
				r.Min.X += dx
			} else {
				r.Max.X -= dx
			}
		case n.place.AtY != rasm.PlaceNone && r.Min.Y < n.place.AtY:
			r.Min.Y += dy
		case n.place.AtY == rasm.PlaceNone && n.Parent() != nil && r.Max.Y <= n.Parent().Y:
			r.Min.Y += dy
		default:
			r.Max.Y -= dy
		}
	}

	drawSurface(rd, r, f)

	return r
}

func (n *Menu) rowBounds() rasm.Rect {
	r := n.LayoutRect
	p := min(0.2*n.unit, r.H()/4, r.W()/4)
	title := n.titleHeight(n.unit)

	if r.H()-2*p < title+n.unit {
		title = 0
	}

	return rasm.Rect{Xmin: r.Xmin + p, Ymin: r.Ymin + p + title, Xmax: r.Xmax - p, Ymax: r.Ymax - p}
}

func (n *Menu) viewport() image.Rectangle {
	return n.rowBounds().Snap()
}

func (n *Menu) scrollLimit() int {
	offsets := n.rowOffsets()

	return max(0, offsets[len(offsets)-1]-n.viewport().Dy())
}

func (n *Menu) reveal(row int) {
	if row < 0 || row >= n.RowCount() {
		return
	}

	offsets := n.rowOffsets()

	n.scroll = min(offsets[row], max(n.scroll, offsets[row+1]-n.viewport().Dy()))
}

func (n *Menu) rowIndex(y int) int {
	offsets := n.rowOffsets()
	pos := y - n.viewport().Min.Y + n.scroll

	return sort.Search(len(offsets)-1, func(i int) bool { return offsets[i+1] > pos })
}

func menuRowGeom(n *Menu, row int) (y, h int) {
	offsets := n.rowOffsets()
	if row < 0 || row >= len(offsets)-1 {
		return n.viewport().Min.Y + offsets[len(offsets)-1] - n.scroll, 0
	}

	return n.viewport().Min.Y + offsets[row] - n.scroll, offsets[row+1] - offsets[row]
}

func menuRowAt(n *Menu, y int) int {
	v := n.viewport()
	if y < v.Min.Y || y >= v.Max.Y {
		return -1
	}

	items := menuItems(n)
	i := n.rowIndex(y)

	if i >= len(items) || menuSpecIsSep(&items[i]) || items[i].Enabled == 0 {
		return -1
	}

	return i
}

const menuArrowSep = "▸"

// SearchItem represents a registered search candidate.
type searchItem[T any] struct {
	userData     T
	words        []string
	wordGroupIDs []int
	mainGroupID  int
	mainGroupLen int
	totalLen     int
	weight       float32
	recentTime   int
	isDeprecated bool
}

// mainWordsHeuristic selects which menu path groups receive search priority.
type mainWordsHeuristic int

// Search can prioritize the first, last or all menu path groups.
const (
	heuristicFirstGroup mainWordsHeuristic = iota
	heuristicLastGroup
	heuristicAll
)

func countCodePoints(str string) int {
	// Stop at NUL and ignore a truncated final sequence.
	n := 0

	for i := 0; i < len(str); {
		c := str[i]
		if c == 0 {
			break
		}

		step := 1

		switch {
		case c&0xE0 == 0xC0:
			step = 2
		case c&0xF0 == 0xE0:
			step = 3
		case c&0xF8 == 0xF0:
			step = 4
		case c&0xFC == 0xF8:
			step = 5
		case c&0xFE == 0xFC:
			step = 6
		}

		if i+step > len(str) {
			break
		}

		n++

		i += step
	}

	return n
}

// Above limit a lower bound suffices to advance the fuzzy search window.
func runeDistance(source, target []rune, limit int) int {
	for len(source) > 0 && len(target) > 0 && source[0] == target[0] {
		source, target = source[1:], target[1:]
	}

	for len(source) > 0 && len(target) > 0 && source[len(source)-1] == target[len(target)-1] {
		source, target = source[:len(source)-1], target[:len(target)-1]
	}

	if len(source) == 0 || len(target) == 0 {
		return len(source) + len(target)
	}

	if len(target) > len(source) {
		source, target = target, source
	}

	if limit < len(source) {
		if bound := unmatchedRunes(source, target); bound > limit {
			return bound
		}
	}

	return bandDistance(source, target, min(limit, len(source)))
}

// Each edit can remove at most one excess rune, including adjacent swaps.
func unmatchedRunes(source, target []rune) int {
	counts := make(map[rune]int)
	for _, r := range target {
		counts[r]++
	}

	unmatched := 0

	for _, r := range source {
		if counts[r] == 0 {
			unmatched++

			continue
		}

		counts[r]--
	}

	return unmatched
}

func bandDistance(source, target []rune, limit int) int {
	rowLen := len(target) + 1
	rows := make([]int, rowLen*3)
	twoRowsBack := rows[:rowLen]
	previous := rows[rowLen : rowLen*2]
	current := rows[rowLen*2:]

	for col := range previous {
		previous[col] = col
	}

	for row, srcRune := range source {
		start := max(0, row-limit)
		end := min(len(target), row+limit+1)

		current[start] = min(row+1, limit+1)

		if end < len(target) {
			current[end+1] = limit + 1
		}

		lowest := current[start]
		for col := start; col < end; col++ {
			dstRune := target[col]
			substitute := previous[col]

			if srcRune != dstRune {
				substitute++
			}

			remove := previous[col+1] + 1
			insert := current[col] + 1
			cost := min(remove, insert, substitute)

			if row > 0 && col > 0 && srcRune == target[col-1] && source[row-1] == dstRune {
				cost = min(cost, twoRowsBack[col-1]+1)
			}

			current[col+1] = cost
			lowest = min(lowest, cost)
		}

		if lowest > limit {
			return limit + 1
		}

		twoRowsBack, previous, current = previous, current, twoRowsBack
	}

	return min(previous[len(target)], limit+1)
}

// getFuzzyMatchErrors returns the match error count or -1 if no match is close enough.
func getFuzzyMatchErrors(query, full string) int {
	// a perfect partial match returns immediately
	if strings.Contains(full, query) {
		return 0
	}

	querySize := countCodePoints(query)
	fullSize := countCodePoints(full)

	// an empty query (or string) and a single absent character do not match
	if querySize == 0 || fullSize == 0 || querySize == 1 {
		return -1
	}

	maxErrors := querySize/8 + 1

	// a query much longer than the target cannot match
	if querySize-fullSize > maxErrors {
		return -1
	}

	queryRunes := []rune(query)
	fullRunes := []rune(full)
	queryFirst := queryRunes[0]
	querySecond := rune(0)

	if len(queryRunes) > 1 {
		querySecond = queryRunes[1]
	}

	windowSize := min(querySize+maxErrors, fullSize)
	extraChars := max(windowSize-querySize, 0)
	maxAcceptable := maxErrors + extraChars

	windowBegin, windowEnd := 0, windowSize

	for {
		distance := 0
		// expect the first or second query character to be correct;
		// this avoids the expensive distance computation most times
		if c := fullRunes[windowBegin]; c == queryFirst || c == querySecond {
			distance = runeDistance(queryRunes, fullRunes[windowBegin:windowEnd], maxAcceptable)
			if distance <= maxAcceptable {
				return distance
			}
		}

		if windowEnd == fullSize {
			return -1
		}

		// Moving one rune can close at most two edits of the gap to acceptance.
		windowOffset := scalar.Clamp((distance-maxAcceptable+1)/2, 1, fullSize-windowEnd)

		windowBegin += windowOffset
		windowEnd += windowOffset
	}
}

// extractNormalizedWords lowercases words split on spaces, dashes, underscores, slashes and menu arrows, starting a group at each arrow.
func extractNormalizedWords(str string) (words []string, wordGroupIDs []int) {
	isSeparator := func(u rune) bool {
		return u == ' ' || u == '-' || u == '_' || u == '/'
	}

	groupID := 0

	for group := range strings.SplitSeq(strings.ToLower(str), menuArrowSep) {
		for word := range strings.FieldsFuncSeq(group, isSeparator) {
			words = append(words, word)
			wordGroupIDs = append(wordGroupIDs, groupID)
		}

		groupID++
	}

	return words, wordGroupIDs
}

// initialsMatch is the result of matching a query against word initials.
type initialsMatch struct {
	matchedWordIndices []int
}

func (m *initialsMatch) countMainGroupMatches[T any](item *searchItem[T]) int {
	count := 0

	for _, i := range m.matchedWordIndices {
		if item.wordGroupIDs[i] == item.mainGroupID {
			count++
		}
	}

	return count
}

// matchWordInitials tries to match a query with the first characters of
// words: "msfv" matches "Mark Sharp from Vertices", "seboulo" matches
// "select boundary loop". Word order matters, words can be skipped.
func matchWordInitials[T any](query string, item *searchItem[T], wordMatchMap []int, start int) *initialsMatch {
	var best, candidate initialsMatch

	bestScore := -1

	for start < len(item.words) {
		candidate.matchedWordIndices = candidate.matchedWordIndices[:0]

		ok := candidate.match(query, item.words, wordMatchMap, start)

		if len(candidate.matchedWordIndices) == 0 {
			break
		}

		start = candidate.matchedWordIndices[0] + 1

		if !ok {
			continue
		}

		score := candidate.countMainGroupMatches(item)
		if score == len(candidate.matchedWordIndices) {
			return &candidate
		}

		if score > bestScore {
			bestScore = score
			best, candidate = candidate, best
		}
	}

	if bestScore < 0 {
		return nil
	}

	return &best
}

func (m *initialsMatch) match(query string, words []string, wordMatchMap []int, wordIndex int) bool {
	byteOffset := 0

	for _, queryUnicode := range query {
		for {
			if wordIndex >= len(words) {
				return false
			}

			// skip words the caller does not want us to use
			if wordMatchMap[wordIndex] != unusedWord {
				wordIndex++

				continue
			}

			charUnicode, size := utf8.DecodeRuneInString(words[wordIndex][byteOffset:])
			if size != 0 && queryUnicode == charUnicode {
				byteOffset += size

				m.matchedWordIndices = append(m.matchedWordIndices, wordIndex)

				break
			}

			// no match in this word: go to the beginning of the next
			wordIndex++

			byteOffset = 0
		}
	}

	return true
}

// getBestWordIndexThatStartsWith picks the word starting with the
// query, shortest first when another remaining query word contains it,
// otherwise the first in the main group.
func getBestWordIndexThatStartsWith[T any](
	query string,
	item *searchItem[T],
	wordMatchMap []int,
	remainingQueryWords []string,
) int {
	// picking a longer word can starve a remaining query word that
	// contains this one, so the shortest match wins then
	useShortestMatch := slices.ContainsFunc(remainingQueryWords, func(other string) bool {
		return strings.HasPrefix(other, query)
	})

	bestWordIndex := -1

	for i, word := range item.words {
		if wordMatchMap[i] != unusedWord || !strings.HasPrefix(word, query) {
			continue
		}

		if useShortestMatch {
			if bestWordIndex < 0 || len(word) < len(item.words[bestWordIndex]) {
				bestWordIndex = i
			}

			continue
		}

		if item.wordGroupIDs[i] == item.mainGroupID {
			return i
		}

		bestWordIndex = i
	}

	return bestWordIndex
}

func getWordIndexThatFuzzyMatches(query string, words []string, wordMatchMap []int) (wordIndex, errorCount int) {
	for i, word := range words {
		if wordMatchMap[i] != unusedWord {
			continue
		}

		if distance := getFuzzyMatchErrors(query, word); distance >= 0 {
			return i, distance
		}
	}

	return -1, 0
}

const unusedWord = -1

// scoreQueryAgainstWords checks how well the query words match an item;
// ok is false when it does not match, otherwise the higher the better.
func scoreQueryAgainstWords[T any](queryWords []string, item *searchItem[T]) (score float32, ok bool) {
	// word match map: which query word, if any, each item word matched
	wordMatchMap := make([]int, len(item.words))
	for i := range wordMatchMap {
		wordMatchMap[i] = unusedWord
	}

	// start high, so the final score cannot become negative
	total := float32(1000)
	if item.isDeprecated {
		total = 500
	}

	for queryWordIndex, queryWord := range queryWords {
		// any result word that begins with the query word
		wordIndex := getBestWordIndexThatStartsWith(queryWord, item, wordMatchMap, queryWords[queryWordIndex+1:])
		if wordIndex >= 0 {
			// a match in the main group gets higher priority
			if item.wordGroupIDs[wordIndex] == item.mainGroupID {
				total += 10
			} else {
				total += 9
			}

			wordMatchMap[wordIndex] = queryWordIndex

			continue
		}

		// word initials
		if match := matchWordInitials(queryWord, item, wordMatchMap, 0); match != nil {
			allMainGroup := match.countMainGroupMatches(item) == len(match.matchedWordIndices)
			if allMainGroup {
				total += 4
			} else {
				total += 3
			}

			for _, i := range match.matchedWordIndices {
				wordMatchMap[i] = queryWordIndex
			}

			continue
		}

		// fuzzy match against words
		if wordIndex, distance := getWordIndexThatFuzzyMatches(queryWord, item.words, wordMatchMap); wordIndex >= 0 {
			total += float32(3 - distance)

			wordMatchMap[wordIndex] = queryWordIndex

			continue
		}

		// the query word matched nothing
		return 0, false
	}

	return total - wordOrderPenalty(wordMatchMap), true
}

func wordOrderPenalty(wordMatchMap []int) float32 {
	var penalty float32

	prev := unusedWord
	for _, index := range wordMatchMap {
		if index == unusedWord {
			continue
		}

		if prev > index {
			penalty++
		}

		prev = index
	}

	return penalty
}

// newStringSearch takes the optional recent cache and the group
// heuristic for menu paths.
func newStringSearch[T any](recentCache *recentCache, heuristic mainWordsHeuristic) *stringSearch[T] {
	return &stringSearch[T]{recentCache: recentCache, mainWordsHeuristic: heuristic}
}

// recentCache tracks when each item was last selected.
type recentCache struct {
	Mu               sync.Mutex
	LogicalTimeByStr map[string]int
}

// stringSearch filters and sorts search items by a query string; each
// item carries user data of type T (stringSearch<T>).
type stringSearch[T any] struct {
	items              []*searchItem[T]
	recentCache        *recentCache
	mainWordsHeuristic mainWordsHeuristic
}

// Add registers a candidate; weight orders items with equal match score.
func (s *stringSearch[T]) Add(str string, userData T, weight float32) {
	words, wordGroupIDs := extractNormalizedWords(str)
	recentTime := -1

	if s.recentCache != nil {
		s.recentCache.Mu.Lock()

		if t, ok := s.recentCache.LogicalTimeByStr[str]; ok {
			recentTime = t
		}

		s.recentCache.Mu.Unlock()
	}

	mainGroupID := 0

	if len(wordGroupIDs) > 0 {
		switch s.mainWordsHeuristic {
		case heuristicFirstGroup:
		case heuristicLastGroup:
			mainGroupID = wordGroupIDs[len(wordGroupIDs)-1]
		case heuristicAll:
			clear(wordGroupIDs)
		}
	}

	mainGroupLength := 0

	for i := range words {
		if wordGroupIDs[i] == mainGroupID {
			mainGroupLength += len(words[i])
		}
	}

	// not checking for the "D" to avoid case problems
	isDeprecated := strings.Contains(str, "eprecated")

	s.items = append(s.items, &searchItem[T]{
		userData:     userData,
		words:        words,
		wordGroupIDs: wordGroupIDs,
		mainGroupID:  mainGroupID,
		mainGroupLen: mainGroupLength,
		totalLen:     len(str),
		weight:       weight,
		recentTime:   recentTime,
		isDeprecated: isDeprecated,
	})
}

// Query filters and sorts all added items; the best matches come
// first, ties keep insertion order unless refined by length, weight
// and recent-ness.
func (s *stringSearch[T]) Query(query string) []T {
	queryWords, _ := extractNormalizedWords(query)

	resultIndicesByScore := make(map[float32][]int)
	matches := 0

	for i, item := range s.items {
		if score, ok := scoreQueryAgainstWords(queryWords, item); ok {
			resultIndicesByScore[score] = append(resultIndicesByScore[score], i)
			matches++
		}
	}

	foundScores := slices.SortedFunc(maps.Keys(resultIndicesByScore), func(a, b float32) int {
		return cmp.Compare(b, a)
	})

	results := make([]T, 0, matches)

	for scoreIndex, score := range foundScores {
		indices := resultIndicesByScore[score]

		if scoreIndex == 0 {
			if len(queryWords) > 0 || len(query) > 0 {
				// shorter items are more likely the ones looked for;
				// exact matches outrank their superstrings
				slices.SortFunc(indices, func(a, b int) int {
					ia, ib := s.items[a], s.items[b]

					return cmp.Or(cmp.Compare(ia.mainGroupLen, ib.mainGroupLen),
						cmp.Compare(ia.totalLen, ib.totalLen))
				})
				// then prefer larger weights, keeping equal-weight order
				slices.SortStableFunc(indices, func(a, b int) int {
					return cmp.Compare(s.items[b].weight, s.items[a].weight)
				})
			}

			// a longer query means recents are less likely wanted
			if len(query) <= 1 {
				slices.SortStableFunc(indices, func(a, b int) int {
					return cmp.Compare(s.items[b].recentTime, s.items[a].recentTime)
				})
			}
		}

		for _, index := range indices {
			results = append(results, s.items[index].userData)
		}
	}

	return results
}

// DrawButton paints a dropdown button and reserves space for the arrow.
func DrawButton(rd *rasm.Renderer, w *theme.WCol, rect *image.Rectangle, state, corners int) {
	if state&rasm.STNoEmboss == 0 {
		p := rd.Shape(*rect, corners, rd.WidgetRadius(w), w)
		if state&rasm.STAlignDown != 0 {
			p.Emboss = [4]float32{}
		}

		rd.R.WidgetBase(&p)
	}

	drawChevron(rd, *rect, w.Item)

	rect.Max.X -= (6 * rect.Dy()) / 10
}

func drawChevron(rd *rasm.Renderer, rect image.Rectangle, ink [4]uint8) {
	width, height := float32(rect.Dx()), float32(rect.Dy())
	if width/height < 0.5 {
		return
	}

	centx := float32(rect.Min.X) + 0.52*height
	centy := float32(rect.Max.Y) - 0.52*height

	if width > height*1.1 {
		centx = float32(rect.Max.X) - 0.32*height // wider buttons: align tighter right
	}

	rd.Chevron(centx, centy, 0.4*height*0.8, true, ink)
}

// itemColors returns menu row colors adjusted for hover, selection and disabled state.
func itemColors(palette *theme.WCol, state int) theme.WCol {
	w := *palette

	switch {
	case state&rasm.STDisabled != 0:
		w.Text[3] = 128
		if state&rasm.STHover != 0 {
			colors.BlendRGB((*[3]uint8)(w.Inner[:3]), (*[3]uint8)(w.Text[:3]), 0.5)

			w.Inner[3] = 64
		}
	case state&(rasm.STActiveDefault|rasm.STSelect) != 0:
		w.Inner = w.InnerSel
		w.Outline = w.OutlineSel
		w.Text = w.TextSel
	case state&rasm.STHover != 0:
		colors.BlendRGB((*[3]uint8)(w.Inner[:3]), (*[3]uint8)(w.Text[:3]), 0.2)
		colors.BlendRGB((*[3]uint8)(w.Outline[:3]), (*[3]uint8)(w.OutlineSel[:3]), 0.5)

		w.Text[0], w.Text[1], w.Text[2] = w.TextSel[0], w.TextSel[1], w.TextSel[2]
		w.Inner[3] = 255
		w.Text[3] = 255
	}

	return w
}

// ValueContextItems builds the context menu for a value widget.
func ValueContextItems(widget rasm.Widget) []rasm.MenuItem {
	n := rasm.BaseOf(widget)

	return []rasm.MenuItem{
		{
			Text: "Copy Value", Icon: icons.Copydown(), Shortcut: "Ctrl C", Checked: -1, Enabled: 1,
			Fn: func(any) { rasm.CopyValue(n) },
		},
		{
			Text: "Paste Value", Icon: icons.Pastedown(), Shortcut: "Ctrl V", Checked: -1, Enabled: 1,
			Fn: func(any) { rasm.PasteValue(n) },
		},
		{Text: "-"},
		{
			Text: "Reset to Default Value", Icon: icons.LoopBack(), Shortcut: "Backspace",
			Checked: -1, Enabled: 1, Fn: func(any) { rasm.ResetValue(n) },
		},
	}
}

// LabelValue returns the control's label.
func (n *Choice) LabelValue() string {
	return n.Label
}

// SetLabel sets the control's label.
func (n *Choice) SetLabel(s string) {
	n.Label = s

	n.OwnerBase().Relayout()
	n.OwnerBase().Invalidate()
}

// Opts configures Show.
type Opts struct {
	History *RecentSearches // reuse across calls to rank recent choices first
	Title   string
	At      *[2]int           // nil: below the owner
	OnPick  func(text string) // items without OnClick, Ref or Data
}
