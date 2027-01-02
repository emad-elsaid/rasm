// SPDX-License-Identifier: GPL-3.0-or-later

// Package menu provides searchable popup menus and shared menu entries.
package menu

import (
	"bytes"
	"cmp"
	"errors"
	"image"
	"image/color"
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

// Menu presents searchable rows with optional nested submenus.
type Menu struct {
	rasm.Base

	caption text.Text
	Hot     int

	place    rasm.PopupPlacement
	Items    []Item
	filtered []Item // fresh backing array for each result set
	index    []searchItem
	sources  []*Item
	Title    string
	Current  string
	query    string
	History  *RecentSearches
	OnPick   func(text string) // Handles leaves without OnClick, Ref or Data.
	palette  bool
	choices  bool
	fromRow  int // the parent menu's row that opened this submenu
	fromText string
	unit     float32
	rowH     float32
	offsets  []int
	scroll   int
	wheelRem float32
}

type menuLeaf struct {
	source   *Item
	path     string
	disabled bool
}

type rowProvider interface {
	rasm.Widget
	RowCount() int
	RowRect(index int) image.Rectangle
	RowText(index int) string
}

// Request carries explicit menu items for a widget-initiated context click.
type Request struct {
	rasm.PointerEvent

	Title string
	Items []rasm.MenuItem
}

// Choice holds the shared selection state of dropdowns and segmented selectors.
type Choice struct {
	rasm.Binding
	rasm.ChangeHook

	Initial       string
	OnChange      func(string)
	Label         string
	IconOnly      bool
	Items         []string // Read-only while mounted; replace choices with SetItems.
	ItemIcons     []icons.Icon
	Value, Defval float64
	NoUndo        bool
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

// rasm.MenuItem has no description slot, so keep it with the row through filtering and submenu copies.
type describedItem struct {
	description string
	data        any
}

// RecentSearches ranks choices across menus that share it. Its zero value is ready to use.
type RecentSearches struct {
	mu               sync.Mutex
	times            map[string]int
	clock            int
	disabled         bool
	clearedSinceLoad bool
}

type searchItem struct {
	leaf         menuLeaf
	words        []string
	leafStart    int
	leafLen      int
	recent       int
	isDeprecated bool
}

// initialsMatch is the result of matching a query against word initials.
type initialsMatch struct {
	matchedWordIndices []int
}

const pathSeparator = " ▸ "

const pathArrowSize = 4.8

const maxRecentBytes = 1 << 20

const menuArrowSep = "▸"

const unusedWord = -1

// DrawBackground paints a menu-style popup with a short inset and fade.
func DrawBackground(rd *rasm.Renderer, popup rasm.Widget, r image.Rectangle) {
	f := entrance(rd, popup, rd.Theme.Motion.Color)
	inset := min(r.Dy()/4, scalar.IRound((1-f)*rd.Scale()*3))

	r.Min.Y += inset

	r.Max.Y -= inset
	drawSurface(rd, r, f)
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

// OwnsPopup reports whether the node is the parent of an open popup.
func OwnsPopup(n *rasm.Base) bool {
	return ownedPopup(n) >= 0
}

// CloneItems copies menu rows, nested submenus and checkbox values.
func CloneItems(items []Item) []Item {
	out := slices.Clone(items)
	for i := range out {
		if out[i].Text == "" {
			out[i].Text = "-"
		}

		out[i].Sub = CloneItems(out[i].Sub)
		if checked := out[i].Checked; checked != nil {
			out[i].Checked = new(*checked)
		}
	}

	return out
}

// FromSpec converts kernel context actions to menu rows.
func FromSpec(items []rasm.MenuItem) []Item {
	if len(items) == 0 {
		return nil
	}

	out := make([]Item, len(items))
	for i := range items {
		it := &items[i]
		data, description := ItemPayload(*it)
		row := Item{
			Text: it.Text, Icon: it.Icon, Shortcut: it.Shortcut, Description: description,
			Disabled: it.Enabled == 0, Ref: it.Ref, Data: data, Sub: FromSpec(it.Sub),
		}

		if it.Checked >= 0 {
			row.Checked = new(it.Checked != 0)
		}

		if fn := it.Fn; fn != nil {
			row.OnClick = func() { fn(data) }
		}

		out[i] = row
	}

	return out
}

// Separator is a separator entry.
func Separator() Item {
	return Item{Text: "-"}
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

	var commands []Item

	menuFilterWalk(items, "", false, func(it *Item, prefix string, disabled bool) {
		leaf := menuLeaf{it, prefix + it.Text, disabled}

		commands = append(commands, leaf.item())
	})

	m := rasm.Init(&Menu{Items: commands, Title: "Type a command…", History: history})

	m.palette = true
	m.place.CaptureKeys = true
	m.place.AtX = max(0, scalar.IRound(float32(ctx.WinW)/2-12*rasm.CtxRenderer(ctx).LayoutUnit()))
	m.place.AtY = ctx.WinH / 8
	ctx.Popups.Open(m, nil, nil)
	menuStep(m, 1)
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

	drawChevron(rd, *rect, w.Text)

	rect.Max.X = max(rect.Min.X, rect.Max.X-rd.Unit())
}

// ValueContextItems builds the context menu for a value widget.
func ValueContextItems(widget rasm.Widget) []rasm.MenuItem {
	n := rasm.BaseOf(widget)
	control := n.Widget()

	var items []rasm.MenuItem

	if _, ok := control.(rasm.TextProvider); ok {
		items = append(items, rasm.MenuItem{
			Text: "Copy Value", Icon: icons.Copydown(), Shortcut: "Ctrl C", Checked: -1, Enabled: 1,
			Fn: func(any) { rasm.CopyValue(n) },
		})
	}

	if _, ok := control.(rasm.TextParser); ok {
		items = append(items, rasm.MenuItem{
			Text: "Paste Value", Icon: icons.Pastedown(), Shortcut: "Ctrl V", Checked: -1, Enabled: 1,
			Fn: func(any) { rasm.PasteValue(n) },
		})
	}

	if _, ok := control.(rasm.Resetter); ok {
		if len(items) != 0 {
			items = append(items, rasm.MenuItem{Text: "-"})
		}

		items = append(items, rasm.MenuItem{
			Text: "Reset to Default Value", Icon: icons.LoopBack(), Shortcut: "Backspace",
			Checked: -1, Enabled: 1, Fn: func(any) { rasm.ResetValue(n) },
		})
	}

	return items
}

func menuSpecIsSep(s *Item) bool {
	return s.Text == "" || s.Text == "-"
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
	n.caption.Meta.SetDecorative()

	n.Items = CloneItems(n.Items)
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

// Metadata marks the menu as an interactive popup.
func (*Menu) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "menu", A11yRole: a11y.RoleMenu, Flags: rasm.FlagInteractive}
}

// Placement returns the mutable popup anchor settings.
func (n *Menu) Placement() *rasm.PopupPlacement {
	return &n.place
}

func menuItems(n *Menu) []Item {
	if n.query != "" {
		return n.filtered
	}

	return n.Items
}

func menuPad(n *Menu) int {
	return scalar.IRound(0.2 * n.unit)
}

func menuHasIcons(items []Item) bool {
	for i := range items {
		if !menuSpecIsSep(&items[i]) && (!items[i].Icon.IsZero() || items[i].Checked != nil) {
			return true
		}
	}

	return false
}

// Layout sizes the popup for its header and visible rows.
func (n *Menu) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	items := menuItems(n)
	uu := rd.LayoutUnit()
	textW, scW := float32(0), float32(0)
	sub := false

	var rows, separators float32

	for i := range items {
		if menuSpecIsSep(&items[i]) {
			separators++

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
		w += float32(rd.IconSize()) + 0.3*uu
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
	}

	height = rows*rd.RowHeight() + separators*0.5*uu
	if n.palette {
		height = min(height, 12*rd.RowHeight())
	}

	return w, max(height, rd.RowHeight()) + n.titleHeight(rd.RowHeight()) + 0.4*uu
}

// Placed updates scrolling and reveals the highlighted item.
func (n *Menu) Placed(rd *rasm.Renderer) {
	n.unit = rd.LayoutUnit()
	n.rowH = rd.RowHeight()
	n.offsets = n.offsets[:0]
	n.scroll = min(n.scroll, n.scrollLimit())
	n.reveal(n.Hot)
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

	sub := rasm.Init(&Menu{History: n.History})

	sub.Items = items[row].Sub
	n.reveal(row)

	ry, _ := menuRowGeom(n, row)

	sub.place.SideX = n.X + n.W
	sub.place.SideY = ry - menuPad(n)
	sub.place.SideXL = n.X
	sub.fromRow, sub.fromText = row, items[row].Text
	ctx.Popups.Open(sub, n, n)
}

func menuRoot(n *Menu) (*Menu, bool) {
	valid := true

	for {
		parent := rasm.As[*Menu](n.ParentWidget())
		if parent == nil {
			return n, valid
		}

		if n.fromRow < 0 || n.fromRow >= len(parent.Items) || len(n.Items) == 0 {
			valid = false
		} else {
			it := &parent.Items[n.fromRow]
			if it.Disabled || it.Text != n.fromText || len(it.Sub) != len(n.Items) || &it.Sub[0] != &n.Items[0] {
				valid = false
			}
		}

		n = parent
	}
}

func menuReachable(items []Item, target *Item, path string) bool {
	for i := range items {
		it := &items[i]
		if it.Disabled || menuSpecIsSep(it) {
			continue
		}

		if it == target {
			return it.Text == path
		}

		if len(it.Sub) == 0 || !strings.HasPrefix(path, it.Text) {
			continue
		}

		rest, ok := strings.CutPrefix(path[len(it.Text):], pathSeparator)
		if ok && menuReachable(it.Sub, target, rest) {
			return true
		}
	}

	return false
}

func menuPick(n *Menu, row int) {
	ctx := n.Ctx()
	items := menuItems(n)

	if ctx == nil || row < 0 || row >= len(items) {
		return
	}

	root, valid := menuRoot(n)
	if !valid {
		return
	}

	source := &items[row]

	if n.query != "" {
		source = n.sources[row]
		if len(source.Sub) > 0 || !menuReachable(root.Items, source, items[row].Text) {
			return
		}
	}

	if source.Disabled || menuSpecIsSep(source) {
		return
	}

	if len(source.Sub) > 0 {
		menuOpenSub(n, row)

		return
	}

	item := *source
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
	case item.OnClick != nil:
		item.OnClick()
	case item.Ref != nil:
		ctx.Emit(owner, rasm.EvCall, item.Ref, 0, 0)
	case item.Data == nil && root.OnPick != nil:
		root.OnPick(item.Text)
	case owner != nil:
		if picker, ok := owner.Widget().(interface{ PopupPick(value any) }); ok {
			picker.PopupPick(item.Data)
		}
	}
}

func (leaf menuLeaf) item() Item {
	it := *leaf.source

	it.Text, it.Disabled, it.Sub = leaf.path, leaf.disabled, nil

	return it
}

func menuFilterWalk(items []Item, prefix string, parentDisabled bool, visit func(*Item, string, bool)) {
	for i := range items {
		it := &items[i]
		if menuSpecIsSep(it) {
			continue
		}

		disabled := parentDisabled || it.Disabled

		if len(it.Sub) > 0 {
			menuFilterWalk(it.Sub, prefix+it.Text+pathSeparator, disabled, visit)

			continue
		}

		visit(it, prefix, disabled)
	}
}

func menuFilter(n *Menu) {
	n.offsets = n.offsets[:0]
	n.scroll, n.wheelRem = 0, 0

	n.filtered = nil
	n.sources = nil

	if n.query != "" {
		n.index = menuIndex(n.Items, n.index)
		n.filtered, n.sources = n.search()
	} else {
		for i := range n.index {
			n.index[i].leaf.source = nil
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

		if !menuSpecIsSep(&items[i]) && !items[i].Disabled {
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
	root, _ := menuRoot(n)

	return menuSearchKey(root, e)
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

func menuPathWidth(rd *rasm.Renderer, s string) float32 {
	var width float32

	for {
		part, rest, more := strings.Cut(s, pathSeparator)
		w := text.PlainWidth(rd, part)

		if !more {
			return width + w
		}

		width += w + 2*text.PlainWidth(rd, " ") + pathArrowSize*rd.Scale()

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
func menuTextPath(rd *rasm.Renderer, caption *text.Text, r image.Rectangle, s string, c color.NRGBA) {
	s = menuFitPath(rd, s, r.Dx())
	for r.Dx() > 0 {
		part, rest, more := strings.Cut(s, pathSeparator)
		caption.Paint(rd, r, part, c, rasm.AlignLeft, 0)

		if !more {
			return
		}

		w := text.PlainWidth(rd, part)
		gap := text.PlainWidth(rd, " ")
		tri := pathArrowSize * rd.Scale()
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
		ic := mi.Text

		ic.A = 180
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
		nr := rasm.Pixels(n.X+p, n.Y+p+th, n.W-2*p, scalar.IRound(rd.RowHeight()))
		tc := mi.Text

		tc.A = 128
		n.caption.Paint(rd, nr, "No results found", tc, rasm.AlignLeft, rd.Pad())
	}

	menuDrawRows(rd, n, items, n.Current)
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
	colors.ScaleAlpha(.75+.25*f, &style.Inner)
	rd.ShadowRect(r, rd.WidgetRadius(&style))
	rd.Box(r, rasm.CnrAll, &style)
}

func menuDrawRows(rd *rasm.Renderer, n *Menu, items []Item, current string) {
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
		if it.Disabled {
			st = rasm.STDisabled
		}

		if (i == n.Hot || i == openChild) && !it.Disabled {
			st |= rasm.STHover
		}

		if current != "" && it.Text == current {
			st |= rasm.STActiveDefault // the current enum value
		}

		w := itemColors(mi, st)
		if st&(rasm.STHover|rasm.STActiveDefault) == 0 {
			w.Inner.A, w.Outline.A = 0, 0
		}

		w = rd.ItemState(i, w, st)

		if w.Inner.A != 0 || w.Outline.A != 0 {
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
	it *Item,
	ink color.NRGBA,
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

		colors.ScaleAlpha(0.75, &sc)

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

		colors.ScaleAlpha(0.8, &ac)
		rd.Icon(icons.RightArrow(), float32(row.Max.X)-0.5*uu,
			float32(ry)+float32(rh)*0.5, &ac, 1, 0.6*uu)
	}
}

func menuDrawIcon(rd *rasm.Renderer, it *Item, cx, cy float32) {
	if it.Checked != nil {
		menuCheckIcon(rd, cx, cy, *it.Checked)
	} else if !it.Icon.IsZero() {
		alpha := float32(1)
		if it.Disabled {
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

	if it.Checked != nil {
		r.Role = a11y.RoleMenuItemCheckbox
	}

	r.Name = it.Text
	r.Description = cmp.Or(it.Description, it.Shortcut)
	r.Flags = a11y.Clickable | a11y.Focusable

	if it.Disabled {
		r.Flags |= a11y.Disabled
	}

	if it.Checked != nil {
		r.Flags |= a11y.Checkable
		if *it.Checked {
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

// Open anchors the popup below its owner.
func (n *Menu) Open(ctx *rasm.Context, owner rasm.Widget) {
	n.OpenAt(ctx, owner, rasm.PlaceNone, rasm.PlaceNone)
}

// OpenAt places the popup at window coordinates, including the origin.
func (n *Menu) OpenAt(ctx *rasm.Context, owner rasm.Widget, x, y int) {
	if ctx == nil || n.Ctx() != nil {
		return
	}

	n.Init()
	n.place.Reset()

	n.place.AtX, n.place.AtY = x, y
	ctx.Popups.Open(n, owner, nil)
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

func openContextMenu(event rasm.Event, history *RecentSearches) {
	if r, ok := event.(Request); ok {
		if ctx := r.N.Ctx(); ctx != nil {
			popup := Menu{Items: FromSpec(r.Items), Title: r.Title, History: history}
			popup.OpenAt(ctx, r.N, r.X, r.Y)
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

		popup := Menu{Items: FromSpec(items), Title: title, History: history}
		popup.OpenAt(ctx, n, e.X, e.Y)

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

	return ValueContextItems(n)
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

	items := make([]Item, len(n.Items))
	for i, label := range n.Items {
		items[i] = Item{Text: label, Icon: n.ItemIcon(i), Data: i}
	}

	popup.Items = items
	popup.choices = true
	popup.Open(ctx, owner)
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

// FromText prefers an exact label before trimming surrounding whitespace.
func (n *Choice) FromText(s string) bool {
	i := slices.Index(n.Items, s)
	if i < 0 {
		i = slices.Index(n.Items, strings.TrimSpace(s))
	}

	if i < 0 {
		return false
	}

	n.SetValue(float64(i))

	return true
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

// Enable turns recent search tracking on or off.
func (h *RecentSearches) Enable(enabled bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.disabled = !enabled
}

// Clear clears the shared cache in place.
func (h *RecentSearches) Clear() {
	h.mu.Lock()
	defer h.mu.Unlock()

	clear(h.times)

	h.clock = 0
	h.clearedSinceLoad = true
}

// Add favors the chosen path among top-scoring matches for one-byte queries.
func (h *RecentSearches) Add(chosen string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.disabled {
		return
	}

	h.record(chosen)
}

// Save writes oldest first and removes the file only after an explicit clear.
func (h *RecentSearches) Save(path string) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.disabled || path == "" {
		return nil
	}

	if len(h.times) == 0 {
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

	values := make([]entry, 0, len(h.times))
	for str, t := range h.times {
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

	h.mu.Lock()
	defer h.mu.Unlock()

	if h.disabled || path == "" {
		return nil
	}

	clear(h.times)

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

func (h *RecentSearches) rank(indices []int, index []searchItem) {
	h.mu.Lock()

	if h.disabled || len(h.times) == 0 {
		h.mu.Unlock()

		return
	}

	for _, i := range indices {
		t, ok := h.times[index[i].leaf.path]
		if !ok {
			t = -1
		}

		index[i].recent = t
	}

	h.mu.Unlock()

	slices.SortStableFunc(indices, func(a, b int) int {
		return cmp.Compare(index[b].recent, index[a].recent)
	})
}

func (h *RecentSearches) record(chosen string) {
	if h.times == nil {
		h.times = make(map[string]int)
	}

	h.times[chosen] = h.clock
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

func (n *Menu) titleHeight(row float32) float32 {
	if n.Title != "" || n.query != "" {
		return row
	}

	return 0
}

func (n *Menu) rowOffsets() []int {
	if len(n.offsets) != 0 {
		return n.offsets
	}

	top := n.rowBounds().Ymin

	var height float32

	items := menuItems(n)

	if cap(n.offsets) < len(items)+1 || len(items)+1 < cap(n.offsets)/4 {
		n.offsets = make([]int, len(items)+1)
	} else {
		n.offsets = n.offsets[:len(items)+1]
	}

	for i := range items {
		if menuSpecIsSep(&items[i]) {
			height += 0.5 * n.unit
		} else {
			height += n.rowH
		}

		n.offsets[i+1] = scalar.IRound(top+height) - scalar.IRound(top)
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
	row := n.rowH
	title := n.titleHeight(row)

	if r.H()-2*p < title+row {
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

	if i >= len(items) || menuSpecIsSep(&items[i]) || items[i].Disabled {
		return -1
	}

	return i
}

func indexLeaf(leaf menuLeaf) searchItem {
	words, start := extractNormalizedWords(leaf.path)
	length := 0

	for _, word := range words[start:] {
		length += len(word)
	}

	return searchItem{
		leaf:         leaf,
		words:        words,
		leafStart:    start,
		leafLen:      length,
		isDeprecated: strings.Contains(leaf.path, "eprecated"),
	}
}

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

// extractNormalizedWords returns lowercase words and the start of the last nonempty path group.
func extractNormalizedWords(str string) (words []string, leafStart int) {
	isSeparator := func(u rune) bool { return u == ' ' || u == '-' || u == '_' || u == '/' }

	for group := range strings.SplitSeq(strings.ToLower(str), menuArrowSep) {
		start := len(words)
		for word := range strings.FieldsFuncSeq(group, isSeparator) {
			words = append(words, word)
		}

		if len(words) > start {
			leafStart = start
		}
	}

	return words, leafStart
}

func (m *initialsMatch) countMainGroupMatches(item *searchItem) int {
	count := 0

	for _, i := range m.matchedWordIndices {
		if i >= item.leafStart {
			count++
		}
	}

	return count
}

// matchWordInitials tries to match a query with the first characters of
// words: "msfv" matches "Mark Sharp from Vertices", "seboulo" matches
// "select boundary loop". Word order matters, words can be skipped.
func matchWordInitials(query string, item *searchItem, wordMatchMap []int, start int) *initialsMatch {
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
func getBestWordIndexThatStartsWith(
	query string,
	item *searchItem,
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

		if i >= item.leafStart {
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

// scoreQueryAgainstWords checks how well the query words match an item;
// ok is false when it does not match, otherwise the higher the better.
func scoreQueryAgainstWords(queryWords []string, item *searchItem) (score float32, ok bool) {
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
			if wordIndex >= item.leafStart {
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

// Reuse normalized paths while refreshing mutable Items and their inherited state.
func menuIndex(items []Item, index []searchItem) []searchItem {
	i := 0

	menuFilterWalk(items, "", false, func(it *Item, prefix string, disabled bool) {
		if i == len(index) {
			index = append(index, searchItem{})
		}

		leaf := &index[i].leaf
		if label, ok := strings.CutPrefix(leaf.path, prefix); ok && label == it.Text {
			leaf.source, leaf.disabled = it, disabled
		} else {
			index[i] = indexLeaf(menuLeaf{it, prefix + it.Text, disabled})
		}

		i++
	})

	return slices.Delete(index, i, len(index))
}

func (n *Menu) search() ([]Item, []*Item) {
	queryWords, _ := extractNormalizedWords(n.query)
	resultIndicesByScore := make(map[float32][]int)
	matches := 0

	for i := range n.index {
		if score, ok := scoreQueryAgainstWords(queryWords, &n.index[i]); ok {
			resultIndicesByScore[score] = append(resultIndicesByScore[score], i)
			matches++
		}
	}

	foundScores := slices.SortedFunc(maps.Keys(resultIndicesByScore), func(a, b float32) int {
		return cmp.Compare(b, a)
	})

	results := make([]Item, 0, matches)
	sources := make([]*Item, 0, matches)

	for rank, score := range foundScores {
		indices := resultIndicesByScore[score]
		if rank == 0 && len(indices) > 1 {
			slices.SortFunc(indices, func(a, b int) int {
				ia, ib := &n.index[a], &n.index[b]

				return cmp.Or(cmp.Compare(ia.leafLen, ib.leafLen),
					cmp.Compare(len(ia.leaf.path), len(ib.leaf.path)), cmp.Compare(a, b))
			})

			if len(n.query) == 1 {
				n.History.rank(indices, n.index)
			}
		}

		for _, i := range indices {
			leaf := n.index[i].leaf

			results = append(results, leaf.item())
			sources = append(sources, leaf.source)
		}
	}

	return results, sources
}

func drawChevron(rd *rasm.Renderer, rect image.Rectangle, ink color.NRGBA) {
	size := min(rect.Dx(), rect.Dy(), rd.Unit())
	if size <= 0 {
		return
	}

	space := min(rect.Dx(), rd.Unit())
	centx := float32(rect.Max.X) - float32(space)*0.5
	centy := float32(rect.Min.Y) + float32(rect.Dy())*0.5
	rd.Chevron(centx, centy, 0.32*float32(size), true, ink)
}

// itemColors returns menu row colors adjusted for hover, selection and disabled state.
func itemColors(palette *theme.WCol, state int) theme.WCol {
	w := *palette

	switch {
	case state&rasm.STDisabled != 0:
		w.Text.A = 128
		if state&rasm.STHover != 0 {
			colors.BlendRGB(&w.Inner, &w.Text, 0.5)

			w.Inner.A = 64
		}
	case state&(rasm.STActiveDefault|rasm.STSelect) != 0:
		w.Inner = w.InnerSel
		w.Outline = w.OutlineSel
		w.Text = w.TextSel
	case state&rasm.STHover != 0:
		colors.BlendRGB(&w.Inner, &w.Text, 0.2)
		colors.BlendRGB(&w.Outline, &w.OutlineSel, 0.5)

		colors.CopyRGB(&w.Text, w.TextSel)

		w.Inner.A = 255
		w.Text.A = 255
	}

	return w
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
