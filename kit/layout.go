// The layout passes: natural size, arrangement, and the moved-rect
// damage walk. Faithful port of bk_natural, bk_arrange and
// damage_moved from upstream kit/intern/kit_core.c, plus the
// container classes from kit_widgets.c (column, row, split, grid).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"strconv"
	"strings"
)

// NaturalW is the width of Natural.
func NaturalW(n *Node, rd *Renderer) int {
	w, _ := Natural(n, rd)
	return w
}

// Natural is bk_natural: the node's measured size, cached on the epoch.
func Natural(n *Node, rd *Renderer) (w, h int) {
	if n.NatGen != int(gEpoch.Load()) {
		w, h = 4*Unit(), Unit()
		if n.Class.CanMeasure() {
			ts := rd.TextScale
			rd.TextScale = 1
			if n.FontScale > 0 {
				rd.TextScale = n.FontScale
			}
			w, h = n.Class.Measure(rd, n)
			rd.TextScale = ts
			if n.FontScale > 1 { // taller text needs a taller widget
				h = max(h, int(float32(h)*n.FontScale+0.5))
			}
		}
		if n.Geom != nil { // Tk width=/height=, Qt fixed size
			if n.Geom.Reqw > 0 {
				w = n.Geom.Reqw
			}
			if n.Geom.Reqh > 0 {
				h = n.Geom.Reqh
			}
		}
		n.NatW, n.NatH = w, h
		n.NatGen = int(gEpoch.Load())
	}
	return n.NatW, n.NatH
}

// Arrange is bk_arrange: place the node; its class places its children.
func Arrange(n *Node, x, y, w, h int, rd *Renderer) {
	ctx := n.Ctx()
	all := ctx != nil && ctx.arrangeAll
	if !all && n.Flags&NFArrange == 0 && n.X == x && n.Y == y && n.W == w && n.H == h {
		return // nothing it places from changed
	}
	n.Flags &^= NFArrange
	if n.Flags&NFEvents != 0 && (n.X != x || n.Y != y || n.W != w || n.H != h) {
		n.Flags |= NFConfigured // reported after layout (Tk's <Configure>)
		if ctx != nil {
			ctx.configurePending = true
		}
	}
	n.X, n.Y, n.W, n.H = x, y, w, h
	if n.Class.CanArrange() {
		n.Class.Arrange(rd, n)
	}
}

// ConfigurePending reports whether any context has geometry to report.
func ConfigurePending() bool {
	for _, c := range snapshotContexts() {
		if c.configurePending {
			return true
		}
	}
	return false
}

// damageMoved is damage_moved: the layout tags each node whose place
// on screen changed — its old and new places are damaged, nothing else
// is. The same walk sets each node's reach: how far past its rect it
// and its kids draw.
func (ctx *Context) damageMoved(n *Node, shown bool, inPopup bool) int {
	shown = shown && n.Visible()
	if ctx.DragLift == n && !shown {
		ctx.damageLift()   // a hidden float still covers where it drew
		ctx.DragLift = nil // and its drag is over: no float comes back
	}
	popup := n.Class.Flags&(ClsPopup) != 0
	inPopup = inPopup || popup
	now := Rect{}
	if shown {
		now = NodeRect(n)
	}
	if now != n.Shown {
		m := damageMargin(n, inPopup)
		ctx.damageGrown(n.Shown, m)
		ctx.damageGrown(now, m)
		n.Shown = now
	}
	reach := damageMargin(n, popup)
	for _, k := range n.Kids {
		r := ctx.damageMoved(k, shown, inPopup)
		if shown && k.Visible() && !n.Class.CanDrawTree() {
			reach = max(reach, max(max(n.X-(k.X-r), (k.X+k.W+r)-(n.X+n.W)),
				max(n.Y-(k.Y-r), (k.Y+k.H+r)-(n.Y+n.H))))
		}
	}
	n.Reach = reach
	return reach
}

// Layout is the frame's layout pass: arrange the root (and header),
// then damage every moved rect. The C does this in bk_window_* frame
// loops; here it is one call a host makes after a relayout request.
// adoptTheme takes a process-wide theme change on this context's own
// goroutine; the setter only publishes an immutable snapshot.
func (ctx *Context) adoptTheme() {
	if gen := ThemeGen(); !ctx.ThemePinned && ctx.themeSeen != int32(gen) {
		ctx.Theme = ActiveTheme()
		ctx.themeSeen = int32(gen)
		ctx.LayoutDirty = true
		ctx.FullDirty = true
	}
}

func (ctx *Context) Layout() {
	ctx.adoptTheme()
	if !ctx.LayoutDirty {
		return
	}
	track := ctx.regionTrack()
	oldContent, oldScroll, oldHeader := ctx.ContentH, ctx.ScrollY, ctx.HeaderH
	w, h := ctx.WinW, ctx.WinH
	hh := 0
	if ctx.Header != nil {
		_, hh = Natural(ctx.Header, ctx.RD)
	}
	ctx.HeaderH = hh
	ch := 0
	if ctx.Root != nil {
		_, ch = Natural(ctx.Root, ctx.RD)
	}
	ctx.ContentH = ch
	viewH := h - hh
	ctx.ScrollY = ClampI(ctx.ScrollY, 0, max(0, ch-viewH))
	// a measure epoch change arranges everything, rect or no
	ctx.arrangeAll = ctx.ArrangeEpoch != int(gEpoch.Load())
	ctx.ArrangeEpoch = int(gEpoch.Load())
	if ctx.Root != nil {
		Arrange(ctx.Root, 0, hh-ctx.ScrollY, w, max(ch, viewH), ctx.RD)
	}
	if ctx.Header != nil {
		Arrange(ctx.Header, 0, 0, w, hh, ctx.RD)
	}
	for _, p := range ctx.Popups {
		PopupPlace(p, w, h)
	}
	ctx.arrangeAll = false
	ctx.LayoutDirty = false
	if oldContent != ch || oldScroll != ctx.ScrollY || oldHeader != hh {
		ctx.damageGrown(track, 0) // the thumb moved
		ctx.damageGrown(ctx.regionTrack(), 0)
	}
	for _, r := range []*Node{ctx.Root, ctx.Header} {
		if r != nil {
			ctx.damageMoved(r, true, false)
		}
	}
	for _, p := range ctx.Popups {
		ctx.damageMoved(p, true, false)
	}
}

// -- the container classes (kit_widgets.c) ----------------------------

// StackGap is stack_gap.
func StackGap(n *Node, row bool) int {
	if n.Flags&NFAlign != 0 {
		return 0
	}
	if n.Spacing >= 0 {
		return n.Spacing
	}
	if n.Class.Has(CapSplit) {
		return IRound(0.4 * float32(Unit())) // Layout::split: columnspace
	}
	if row {
		return spaceX()
	}
	return spaceY()
}

// IsHorizontalStack reports whether n lays its children left to right: a
// row, or a split (which arranges like a row).
func IsHorizontalStack(n *Node) bool {
	return n != nil && (n.Type() == "row" || n.Has(CapSplit))
}

// joinCorners is join_corners: aligned stacks round only their ends.
func joinCorners(n *Node, i, count, first, last int) int {
	if n.Flags&NFAlign == 0 || count == 1 {
		return n.Corners
	}
	c := 0
	if i == 0 {
		c |= first
	}
	if i == count-1 {
		c |= last
	}
	return c & n.Corners
}

func (rd *Renderer) columnMeasure(n *Node) (int, int) {
	gap, p := StackGap(n, false), n.Padding
	w, h, count := 0, 0, 0
	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}
		cw, ch := Natural(c, rd)
		w = max(w, cw)
		h += ch
		if count > 0 {
			h += gap
		}
		count++
	}
	return w + 2*p, h + 2*p
}

func (rd *Renderer) columnArrange(n *Node) {
	gap, p := StackGap(n, false), n.Padding
	// spare height goes to the children marked `fill`
	count, used, fills := 0, 0, 0
	for _, c := range n.Kids {
		if c.Visible() {
			_, ch := Natural(c, rd)
			count++
			used += ch
			if c.Fill != 0 {
				fills++
			}
		}
	}
	spare := 0
	if fills > 0 {
		spare = max(0, n.H-2*p-used-gap*max(0, count-1))
	}
	y := n.Y + p
	k := 0
	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}
		c.Corners = joinCorners(n, k, count, CnrTL|CnrTR, CnrBL|CnrBR)
		_, ch := Natural(c, rd)
		if c.Fill != 0 && fills > 0 {
			extra := spare / fills
			ch += extra
			spare -= extra
			fills--
		}
		Arrange(c, n.X+p, y, n.W-2*p, ch, rd)
		y += ch + gap
		k++
	}
}

func (rd *Renderer) rowMeasure(n *Node) (int, int) {
	gap, p := StackGap(n, true), n.Padding
	w, h, count := 0, 0, 0
	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}
		cw, ch := Natural(c, rd)
		w += cw
		if count > 0 {
			w += gap
		}
		h = max(h, ch)
		count++
	}
	return w + 2*p, h + 2*p
}

func (rd *Renderer) rowArrange(n *Node) {
	gap, p := StackGap(n, true), n.Padding
	count, fixed := 0, 0
	total := float32(0)
	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}
		count++
		if c.Weight <= 0 { // weight 0: natural width (icon buttons)
			cw, _ := Natural(c, rd)
			fixed += cw
		} else {
			total += c.Weight
		}
	}
	if count == 0 {
		return
	}
	avail := float32(max(0, n.W-2*p-gap*(count-1)-fixed))
	if total <= 0 {
		total = 1
	}
	x := float32(n.X + p)
	k := 0
	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}
		c.Corners = joinCorners(n, k, count, CnrTL|CnrBL, CnrTR|CnrBR)
		var cw float32
		if c.Weight <= 0 {
			nw, _ := Natural(c, rd)
			cw = float32(nw)
		} else {
			cw = avail * c.Weight / total
		}
		x0, x1 := IRound(x), IRound(x+cw)
		Arrange(c, x0, n.Y+p, x1-x0, n.H-2*p, rd)
		x += cw + float32(gap)
		k++
	}
}

func (rd *Renderer) gridMeasure(n *Node) (int, int) {
	cols := max(1, n.Columns)
	gap := spaceX()
	if n.Flags&NFAlign != 0 {
		gap = 0
	}
	cw, h, rowh, k, rows := 0, 0, 0, 0, 0
	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}
		w, hh := Natural(c, rd)
		cw = max(cw, w)
		rowh = max(rowh, hh)
		k++
		if k%cols == 0 {
			h += rowh
			rowh = 0
			rows++
		}
	}
	if k%cols != 0 {
		h += rowh
		rows++
	}
	return cw*cols + gap*(cols-1), h + spaceY()*max(0, rows-1)
}

func (rd *Renderer) gridArrange(n *Node) {
	cols := max(1, n.Columns)
	gap := spaceX()
	if n.Flags&NFAlign != 0 {
		gap = 0
	}
	cw := float32(n.W-gap*(cols-1)) / float32(cols)
	y := n.Y
	k, rowh := 0, 0
	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}
		_, h := Natural(c, rd)
		col := k % cols
		x0 := IRound(float32(n.X) + float32(col)*(cw+float32(gap)))
		x1 := IRound(float32(n.X) + float32(col)*(cw+float32(gap)) + cw)
		Arrange(c, x0, y, x1-x0, h, rd)
		rowh = max(rowh, h)
		if col == cols-1 {
			y += rowh + spaceY()
			rowh = 0
		}
		k++
	}
}

func gridInit(n *Node) { n.Columns = 2 }

// columnBehaviour is the column class.
type columnBehaviour struct{}

func (columnBehaviour) ClassName() string { return "column" }
func (columnBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.columnMeasure(n)
}
func (columnBehaviour) Arrange(rd *Renderer, n *Node)  { rd.columnArrange(n) }
func (columnBehaviour) Key(n *Node, e *InputEvent) int { return vectorKey(n, e) }

// rowBehaviour is the row class.
type rowBehaviour struct{}

func (rowBehaviour) ClassName() string { return "row" }
func (rowBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.rowMeasure(n)
}
func (rowBehaviour) Arrange(rd *Renderer, n *Node) { rd.rowArrange(n) }

// splitBehaviour is the split class.
type splitBehaviour struct{}

func (splitBehaviour) ClassName() string { return "split" }
func (splitBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.rowMeasure(n)
}
func (splitBehaviour) Arrange(rd *Renderer, n *Node) { rd.rowArrange(n) }

// gridBehaviour is the grid class.
type gridBehaviour struct{}

func (gridBehaviour) ClassName() string { return "grid" }
func (gridBehaviour) Init(n *Node)      { gridInit(n) }
func (gridBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.gridMeasure(n)
}
func (gridBehaviour) Arrange(rd *Renderer, n *Node) { rd.gridArrange(n) }

var (
	columnClass = NewClass(columnBehaviour{}, ClassMeta{Name: "column", Caps: CapColumn})
	rowClass    = NewClass(rowBehaviour{}, ClassMeta{Name: "row"})
	splitClass  = NewClass(splitBehaviour{}, ClassMeta{Name: "split", Caps: CapSplit})
	gridClass   = NewClass(gridBehaviour{}, ClassMeta{Name: "grid"})
)

func init() {
	RegisterClass(columnClass)
	RegisterClass(rowClass)
	RegisterClass(splitClass)
	RegisterClass(gridClass)
}

// vectorKey is vector_key: Ctrl+Alt+C/V over a linked vector copies and
// pastes all components as "[a, b, c]".
func vectorKey(n *Node, e *InputEvent) int {
	if n.Flags&NFVector == 0 || e.Mods&(Ctrl|Alt) != (Ctrl|Alt) {
		return 0
	}
	ctx := n.Ctx()
	if KeysymIs(e.Keysym, "c") {
		var b strings.Builder
		b.WriteByte('[')
		for i, k := range n.Kids {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(FormatNumber(k, k.Value))
		}
		b.WriteByte(']')
		if ctx != nil {
			ctx.ClipboardSet(b.String())
		}
		return 1
	}
	if KeysymIs(e.Keysym, "v") {
		if ctx == nil {
			return 1
		}
		s := ctx.ClipboardGet()
		vals := parseVector(s)
		if len(vals) == len(n.Kids) {
			for i, k := range n.Kids {
				k.SetValue(vals[i])
			}
		}
		return 1
	}
	return 0
}

// parseVector is vector_key's paste reader: skip [ ( space , and stop at
// ] ), strtod each number, at most 16.
func parseVector(s string) []float64 {
	out := make([]float64, 0, 16)
	for i := 0; i < len(s) && len(out) < 16; {
		for i < len(s) && (s[i] == '[' || s[i] == '(' || s[i] == ' ' || s[i] == ',') {
			i++
		}
		if i >= len(s) || s[i] == ']' || s[i] == ')' {
			break
		}
		v, n, ok := floatPrefix(s[i:])
		if !ok {
			return nil
		}
		out = append(out, v)
		i += n
	}
	return out
}

// floatPrefix is strtod at the start of s: decimal, hex, inf or nan.
func floatPrefix(s string) (float64, int, bool) {
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	rest := strings.ToLower(s[i:])
	switch {
	case strings.HasPrefix(rest, "infinity"):
		v, _ := strconv.ParseFloat(s[:i]+"inf", 64)
		return v, i + len("infinity"), true
	case strings.HasPrefix(rest, "inf"):
		v, _ := strconv.ParseFloat(s[:i]+"inf", 64)
		return v, i + len("inf"), true
	case strings.HasPrefix(rest, "nan"):
		v, _ := strconv.ParseFloat(s[:i]+"nan", 64)
		return v, i + len("nan"), true
	}
	start := i
	digits := 0
	if i+1 < len(s) && s[i] == '0' && (s[i+1] == 'x' || s[i+1] == 'X') {
		i += 2
		hexDigits := 0
		for i < len(s) && isHexDigit(s[i]) {
			i++
			hexDigits++
		}
		if i < len(s) && s[i] == '.' {
			i++
			for i < len(s) && isHexDigit(s[i]) {
				i++
				hexDigits++
			}
		}
		if hexDigits == 0 {
			return 0, 0, false
		}
		end := i
		if i < len(s) && (s[i] == 'p' || s[i] == 'P') {
			i++
			if i < len(s) && (s[i] == '+' || s[i] == '-') {
				i++
			}
			for i < len(s) && s[i] >= '0' && s[i] <= '9' {
				i++
			}
		} else {
			i = end // no exponent: Go needs one
			v, err := strconv.ParseUint(s[start+2:end], 16, 64)
			if err != nil {
				return 0, 0, false
			}
			return float64(v), end, true
		}
		v, err := strconv.ParseFloat(s[start:i], 64)
		if err != nil {
			return 0, 0, false
		}
		return v, i, true
	}
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
		digits++
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			digits++
		}
	}
	if digits == 0 {
		return 0, 0, false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		exp := j
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j > exp {
			i = j
		}
	}
	v, err := strconv.ParseFloat(s[:i], 64)
	if err != nil {
		return 0, 0, false
	}
	return v, i, true
}

func isHexDigit(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}
