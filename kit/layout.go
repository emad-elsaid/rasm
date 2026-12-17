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

type (
	// Column stacks visible children vertically.
	Column struct {
		Vector bool
		Base
		StackLayout
	}
	// Row arranges visible children horizontally by width and weight.
	Row struct {
		Base
		StackLayout
	}
	// Split is a row with the split layout capability.
	Split struct {
		Row
		Split float32
	}
	// Grid lays out children in equal-width columns.
	Grid struct {
		Base
		StackLayout
		Columns int
	}
)

// WidgetInfo returns the column widget's class metadata.
func (*Column) WidgetInfo() Metadata {
	return Metadata{Name: "column", Caps: CapColumn}
}

// WidgetInfo returns the row widget's class metadata.
func (*Row) WidgetInfo() Metadata {
	return Metadata{Name: "row", Caps: CapRow}
}

// WidgetInfo returns the split widget's class metadata.
func (*Split) WidgetInfo() Metadata {
	return Metadata{Name: "split", Caps: CapSplit}
}

// SetSplit sets the fraction allocated to the first child.
func (w *Split) SetSplit(f float32) {
	w.setWeights(f, BaseOf(w.Child(0)), BaseOf(w.Child(1)))
}

func (w *Split) setWeights(f float32, left, right *Base) {
	Stale(w)
	w.Split = f
	if left != nil {
		left.SetWeight(f)
	}
	if right != nil {
		right.SetWeight(1 - f)
	}
	Relayout(w)
}

// WidgetInfo returns the grid widget's class metadata.
func (*Grid) WidgetInfo() Metadata {
	return Metadata{Name: "grid"}
}

// NaturalW is the width of Natural.
func NaturalW(widget Widget, rd *Renderer) int {
	n := BaseOf(widget)
	w, _ := Natural(n, rd)

	return w
}

// Natural caches the measured size for the current layout epoch and view scale.
func Natural(widget Widget, rd *Renderer) (w, h int) {
	n := BaseOf(widget)
	scale := rd.ViewScale
	if n.NatGen == int(gEpoch.Load()) && n.natScale == scale {
		return n.NatW, n.NatH
	}
	w, h = 4*rd.Unit(), rd.Unit()
	if c, ok := n.Widget.(Measurer); ok {
		ts := rd.TextScale
		rd.TextScale = 1
		if n.FontScale > 0 {
			rd.TextScale = n.FontScale
		}
		w, h = c.Measure(rd)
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
	n.natScale = scale
	n.NatGen = int(gEpoch.Load())

	return n.NatW, n.NatH
}

// Arrange is bk_arrange: place the node; its class places its children.
func Arrange(widget Widget, x, y, w, h int, rd *Renderer) {
	n := BaseOf(widget)
	ctx := n.Ctx()
	all := ctx != nil && ctx.arrangeAll
	changed := n.X != x || n.Y != y || n.W != w || n.H != h
	if !all && !n.arrange && !changed && n.layoutScale == rd.ViewScale {
		return // nothing it places from changed
	}
	n.arrange = false
	n.layoutScale = rd.ViewScale

	if n.EventsEnabled() && changed {
		n.configured = true // reported after layout (Tk's <Configure>)
		if ctx != nil {
			ctx.configurePending = true
		}
	}

	n.X, n.Y, n.W, n.H = x, y, w, h
	if c, ok := n.Widget.(Arranger); ok {
		c.Arrange(rd)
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
func (ctx *Context) damageMoved(n *Base, shown bool, inPopup bool) int {
	shown = shown && n.Visible()
	if ctx.DragLift == n && !shown {
		ctx.damageLift()   // a hidden float still covers where it drew
		ctx.DragLift = nil // and its drag is over: no float comes back
	}
	popup := n.Meta.Flags&ClsPopup != 0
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

	_, drawsTree := n.Widget.(TreeDrawer)
	for _, k := range n.Kids {
		r := ctx.damageMoved(k, shown, inPopup)
		if shown && k.Visible() && !drawsTree {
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

// Layout updates dirty geometry and tracks damage from moved nodes.
func (ctx *Context) Layout() {
	ctx.adoptTheme()
	rd := ctx.RD
	if rd != nil {
		if frame := rd.currentFrame(); frame != nil {
			rd = frame
		}
		rd.Ctx = ctx
		rd.Theme = ctx.ThemeSnapshot()
	}
	if !ctx.LayoutDirty {
		return
	}
	track := ctx.regionTrack()
	oldContent, oldScroll, oldHeader := ctx.ContentH, ctx.ScrollY, ctx.HeaderH
	w, h := ctx.WinW, ctx.WinH
	hh := 0
	if ctx.Header != nil {
		_, hh = Natural(ctx.Header, rd)
	}
	ctx.HeaderH = hh
	ch := 0
	if ctx.Root != nil {
		_, ch = Natural(ctx.Root, rd)
	}
	ctx.ContentH = ch
	viewH := h - hh
	ctx.ScrollY = ClampI(ctx.ScrollY, 0, max(0, ch-viewH))
	// a measure epoch change arranges everything, rect or no
	ctx.arrangeAll = ctx.ArrangeEpoch != int(gEpoch.Load())
	ctx.ArrangeEpoch = int(gEpoch.Load())
	if ctx.Root != nil {
		Arrange(ctx.Root, 0, hh-ctx.ScrollY, w, max(ch, viewH), rd)
	}
	if ctx.Header != nil {
		Arrange(ctx.Header, 0, 0, w, hh, rd)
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

	for _, r := range []*Base{ctx.Root, ctx.Header} {
		if r != nil {
			ctx.damageMoved(r, true, false)
		}
	}

	for _, p := range ctx.Popups {
		ctx.damageMoved(p, true, false)
	}
}

// -- the container classes (kit_widgets.c) ----------------------------

type stackWidget interface {
	Widget
	StackState() *StackLayout
}

// Gap returns the gap in pixels, using theme spacing unless overridden.
func (s *StackLayout) Gap(row bool) int {
	if s.Align {
		return 0
	}
	if s.Spacing >= 0 {
		return s.Spacing
	}
	rd := RendererOf(s.owner)
	if row || s.owner.Has(CapSplit) {
		return rd.SpaceX()
	}

	return rd.SpaceY()
}

// IsHorizontalStack reports whether n lays its children left to right: a
// row, or a split (which arranges like a row).
func IsHorizontalStack(widget Widget) bool {
	n := BaseOf(widget)

	return n != nil && (n.Has(CapRow) || n.Has(CapSplit))
}

// joinCorners is join_corners: aligned stacks round only their ends.
func (s *StackLayout) joinCorners(i, count, first, last int) int {
	if !s.Align || count == 1 {
		return s.owner.Corners
	}
	c := 0
	if i == 0 {
		c |= first
	}
	if i == count-1 {
		c |= last
	}

	return c & s.owner.Corners
}

func (rd *Renderer) columnMeasure(stack stackWidget) (int, int) {
	n, layout := stack.BaseWidget(), stack.StackState()
	gap, p := layout.Gap(false), layout.Padding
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

func (rd *Renderer) columnArrange(stack stackWidget) {
	n, layout := stack.BaseWidget(), stack.StackState()
	gap, p := layout.Gap(false), layout.Padding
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
		c.Corners = layout.joinCorners(k, count, CnrTL|CnrTR, CnrBL|CnrBR)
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

// Measure computes the natural size of the horizontal stack.
func (n *Row) Measure(rd *Renderer) (int, int) {
	gap, p := n.Gap(true), n.Padding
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

// Arrange shares space by weight after reserving fixed widths.
func (n *Row) Arrange(rd *Renderer) {
	gap, p := n.Gap(true), n.Padding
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
		c.Corners = n.joinCorners(k, count, CnrTL|CnrBL, CnrTR|CnrBR)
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

func (rd *Renderer) gridGaps(s *Grid) (int, int) {
	if s.Spacing >= 0 {
		return s.Spacing, s.Spacing
	}

	return rd.SpaceX(), rd.SpaceY()
}

// Measure uses the widest child for each column and the tallest in each row.
func (n *Grid) Measure(rd *Renderer) (int, int) {
	cols := max(1, n.Columns)
	gap, rowGap := rd.gridGaps(n)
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

	return cw*cols + gap*(cols-1), h + rowGap*max(0, rows-1)
}

// Arrange fills equal-width columns in row-major order.
func (n *Grid) Arrange(rd *Renderer) {
	cols := max(1, n.Columns)
	gap, rowGap := rd.gridGaps(n)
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
			y += rowh + rowGap
			rowh = 0
		}
		k++
	}
}

// Measure computes the natural size of the vertical stack.
func (w *Column) Measure(rd *Renderer) (int, int) {
	return rd.columnMeasure(w)
}

// Arrange stacks children within the column padding.
func (w *Column) Arrange(rd *Renderer) {
	rd.columnArrange(w)
}

type vectorComponent interface {
	Widget
	FormatNumber(float64) string
	ScalarValue() float64
	SetValue(float64)
}

// Key handles copy and paste for linked vector components.
func (n *Column) Key(e *InputEvent) int {
	if !n.Vector || e.Mods&(Ctrl|Alt) != (Ctrl|Alt) {
		return 0
	}

	components := make([]vectorComponent, len(n.Kids))
	for i, k := range n.Kids {
		component, ok := k.Widget.(vectorComponent)
		if !ok {
			return 0
		}
		components[i] = component
	}
	ctx := n.Ctx()
	if KeysymIs(e.Keysym, "c") {
		var b strings.Builder
		b.WriteByte('[')

		for i, k := range components {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(k.FormatNumber(k.ScalarValue()))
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
		if len(vals) == len(components) {
			for i, k := range components {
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
	hex := strings.HasPrefix(rest, "0x")
	markers := "eE"
	if hex {
		i += 2
		markers = "pP"
	}
	end, ok := scanMantissa(s, i, hex)
	if !ok {
		return 0, 0, false
	}
	i = scanExponent(s, end, markers)
	number := s[:i]
	if hex && i == end {
		number += "p0" // Go needs an exponent; strtod does not
	}
	v, err := strconv.ParseFloat(number, 64)
	if err != nil {
		return 0, 0, false
	}

	return v, i, true
}

func scanMantissa(s string, i int, hex bool) (int, bool) {
	dot, digit := false, false

	for ; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '.' && !dot:
			dot = true
		case c >= '0' && c <= '9', hex && isHexDigit(c):
			digit = true
		default:
			return i, digit
		}
	}

	return i, digit
}

func scanExponent(s string, i int, markers string) int {
	if i == len(s) || strings.IndexByte(markers, s[i]) < 0 {
		return i
	}
	j := i + 1
	if j < len(s) && (s[j] == '+' || s[j] == '-') {
		j++
	}

	start := j
	for j < len(s) && s[j] >= '0' && s[j] <= '9' {
		j++
	}
	if j == start {
		return i
	}

	return j
}

func isHexDigit(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}
