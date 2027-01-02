// SPDX-License-Identifier: GPL-3.0-or-later

// Package pie provides radial popup menus.
package pie

import (
	"image"
	"math"
	"slices"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	picture "github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// Pie arranges up to eight actions around a central dead zone.
type Pie struct {
	rasm.AnimationProgress
	rasm.Base

	Context *rasm.Context
	At      *[2]int
	caption text.Text
	Hot     int

	place      rasm.PopupPlacement
	Items      []rasm.MenuItem
	Title      string
	cx, cy     float32
	radius     float32
	rowHeight  float32
	compact    bool
	atX, atY   int
	initX      int // pointer position at open
	initY      int
	dir        [2]float32        // normalized pointer direction, y-up
	dirValid   bool              // pointer indicates a valid direction
	clickStyle bool              // pick on click, not on the key release
	dragStyle  bool              // moved, so a quick release still picks
	key        string            // the key that opened the pie
	accel      [pieMaxItems]rune // shortcut letter or zero
	opened     time.Time
}

const (
	pieTapTimeout       = 200 * time.Millisecond
	pieMaxItems         = 8
	pieAnimationTime    = 60 * time.Millisecond
	pieClickThresholdSq = 50.0
)

// OpenPie opens a pie at the given coordinates or at the pointer for rasm.PlaceNone.
func OpenPie(ctx *rasm.Context, items []rasm.MenuItem, title string, atX, atY int) {
	w := &Pie{Context: ctx, Items: items, Title: title}
	if atX > rasm.PlaceNone && atY > rasm.PlaceNone {
		w.At = &[2]int{atX, atY}
	}

	w.Init()
	ctx.Popups.Open(w, ctx.Root(), nil)
	ctx.AnimBegin(w)
}

// Show opens a radial menu at (atX, atY) or at the pointer for rasm.PlaceNone.
func Show(ctx *rasm.Context, items []menu.Item, title string, atX, atY int) {
	if ctx == nil {
		return
	}

	OpenPie(ctx, menu.Spec(items), title, atX, atY)
}

// W, E, S, N, NW, NE, SW, SE in clockwise steps from north.
func pieDirection(i int) int {
	return [...]int{6, 2, 4, 0, 7, 1, 5, 3}[i]
}

// Init binds the pie at its final address.
func (n *Pie) Init() {
	if n.Widget() != nil {
		return
	}

	ctx := n.Context
	if ctx == nil {
		panic("pie: missing Context")
	}

	n.Hot = -1
	rasm.InitBase(n)

	n.caption.Meta.SetDecorative()
	n.place.Reset()

	n.Items = rasm.MenuSpecCopy(n.Items)
	n.InvalidateContent()

	if n.At != nil {
		n.atX, n.atY = n.At[0], n.At[1]
	} else {
		n.atX, n.atY = ctx.PointerX, ctx.PointerY
	}

	n.initX, n.initY = ctx.PointerX, ctx.PointerY
	// If a key opened the menu, releasing it picks the item.
	n.key = ctx.HeldKey()
	n.clickStyle = n.key == ""
	n.opened = ctx.Now()
	n.Anim = 0 // items grow out of the center (none with reduced motion)
}

// InvalidateContent groups overflow items and refreshes keyboard shortcuts.
func (n *Pie) InvalidateContent() {
	type overflow struct{}

	if len(n.Items) > pieMaxItems {
		level := slices.Clone(n.Items[:pieMaxItems])
		more := &level[pieMaxItems-1]

		if _, grouped := more.Data.(overflow); grouped {
			more.Sub = append(more.Sub, n.Items[pieMaxItems:]...)
		} else {
			*more = rasm.MenuItem{
				Text: "More", Icon: icons.Plus(), Checked: -1, Enabled: 1, Data: overflow{},
				Sub: slices.Clip(n.Items[pieMaxItems-1:]),
			}
		}

		n.Items = level
	}

	clear(n.accel[:])
	pieSetKeyaccels(n)
}

// ChildCount reports the number of inline controls.
func (*Pie) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (n *Pie) Child(i int) rasm.Widget {
	if i == 0 {
		return &n.caption
	}

	return nil
}

// HoveredIndex returns the highlighted wedge or -1 when none is highlighted.
func (n *Pie) HoveredIndex() int {
	return n.Hot
}

// RowCount returns the number of visible wedges, including More.
func (n *Pie) RowCount() int {
	return len(n.Items)
}

// RowRect returns the screen bounds of a pie item.
func (n *Pie) RowRect(i int) image.Rectangle {
	return pieItemRect(rasm.CtxRenderer(n.Ctx()), n, i)
}

// RowText returns the wedge label or an empty string for an invalid index.
func (n *Pie) RowText(i int) string {
	if i < 0 || i >= len(n.Items) {
		return ""
	}

	return n.Items[i].Text
}

// Metadata marks the radial menu as an animated interactive popup.
func (*Pie) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name:     "pie",
		A11yRole: a11y.RoleMenu,
		Flags:    rasm.FlagInteractive,
		AnimTime: pieAnimationTime,
	}
}

// Placement returns the mutable anchor settings for the radial menu.
func (n *Pie) Placement() *rasm.PopupPlacement {
	return &n.place
}

// FullWindow requests a popup covering the entire window.
func (*Pie) FullWindow() {}

// pieRdirVec returns the unit vector for a radial direction.
func pieRdirVec(rdir int) [2]float32 {
	angle := [...]int{90, 45, 0, 315, 270, 225, 180, 135}[rdir]
	a := float64(angle) * math.Pi / 180

	return [2]float32{float32(math.Cos(a)), float32(math.Sin(a))}
}

func pieRadius(rd *rasm.Renderer) float32 {
	return 100 * rd.Scale()
}

func pieThreshold(n *Pie) float32 {
	return 12 * rasm.RendererOf(n).Scale()
}

func pieGridPitch(n *Pie, rd *rasm.Renderer) (x, y float32) {
	gap := 2 * rd.Scale()
	px := max(0, (n.LayoutRect.W()-2*gap)/3)
	py := max(0, min((n.LayoutRect.H()-2*gap)/3, 2*px))

	return min(px, 2*py), py
}

func pieGridRect(n *Pie, rd *rasm.Renderer, vec [2]float32, w, h float32) image.Rectangle {
	gap := 2 * rd.Scale()
	px, py := pieGridPitch(n, rd)

	w = max(0, min(w, px-gap))
	h = max(0, min(h, py-gap))

	x := n.cx + float32(math.Round(float64(vec[0])))*px*n.Anim
	y := n.cy - float32(math.Round(float64(vec[1])))*py*n.Anim

	return rasm.R(x-w/2, y-h/2, w, h).Snap()
}

func pieTitleRect(n *Pie, rd *rasm.Renderer) image.Rectangle {
	tw := text.PlainWidth(rd, n.Title) + 2*float32(rd.Pad())

	if n.compact {
		return pieGridRect(n, rd, [2]float32{}, tw, rd.RowHeight())
	}

	return rasm.Pixels(int(n.cx-tw*0.5), int(n.cy-pieTitleOffset(rd)), int(tw), int(rd.RowHeight()+0.5))
}

// Align button edges to the pie radius.
func pieItemRect(rd *rasm.Renderer, n *Pie, i int) image.Rectangle {
	if i < 0 || i >= len(n.Items) {
		return image.Rectangle{}
	}

	it := &n.Items[i]
	metrics := rasm.RendererOf(n)
	uu := metrics.LayoutUnit()
	w := text.PlainWidth(rd, it.Text) + 2*metrics.LayoutPad()

	if !it.Icon.IsZero() {
		w += 16*metrics.Scale() + 0.3*uu
	}

	w = max(w, 3*uu) + 1.5*uu

	h := n.rowHeight

	if n.compact {
		return pieGridRect(n, rd, pieRdirVec(pieDirection(i)), w, h)
	}

	vec := pieRdirVec(pieDirection(i))
	left := n.cx - n.LayoutRect.Xmin - 2*metrics.Scale()
	right := n.LayoutRect.Xmax - n.cx - 2*metrics.Scale()
	fx := float32(-0.5)

	switch {
	case vec[0] > 0.01:
		fx = 0
		w = min(w, right-vec[0]*n.radius, 2*left)
	case vec[0] < -0.01:
		fx = -1
		w = min(w, left+vec[0]*n.radius, 2*right)
	default:
		w = min(w, 2*left, 2*right)
		if len(n.Items) > 4 && h/2 > n.radius*(1-1/math.Sqrt2) {
			w = min(w, 2*n.radius/math.Sqrt2)
		}
	}

	w = max(0, w)

	fy := float32(-0.5)
	if vec[1] > 0.99 {
		fy = 0
	} else if vec[1] < -0.99 {
		fy = -1
	}

	// the item's center moves out from the pie center by n.anim
	fac := n.Anim
	radius := n.radius
	x := n.cx + (vec[0]*radius+(fx+0.5)*w)*fac - 0.5*w
	yUp := (vec[1]*radius+(fy+0.5)*h)*fac - 0.5*h

	return rasm.R(x, n.cy-yUp-h, w, h).Snap()
}

// Pick the nearest direction within 45 degrees.
func pieIsectSeg(pd *Pie, i, mask int) bool {
	if !pd.dirValid {
		return false
	}

	const (
		angle4thCos = float32(0.70710678)
		angle8thCos = float32(0.9238795)
		eps         = float32(1e-4)
	)

	rd := pieDirection(i)
	bd := pieRdirVec(rd)
	c := bd[0]*pd.dir[0] + bd[1]*pd.dir[1]

	if c < angle4thCos-eps {
		return false
	}

	if c > angle8thCos+eps {
		return true
	}

	// A negative signed angle selects counterclockwise neighbors.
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

// pieDirHot finds the sector under the pointer outside the dead zone.
func pieDirHot(n *Pie, x, y int) int {
	if n.compact && n.Title != "" && image.Pt(x, y).In(pieTitleRect(n, rasm.CtxRenderer(n.Ctx()))) {
		n.dirValid = false

		return -1
	}

	count := len(n.Items)
	dx := float32(x) - n.cx
	dy := n.cy - float32(y) // y-up
	length := float32(math.Hypot(float64(dx), float64(dy)))

	n.dirValid = length >= pieThreshold(n)

	if length > 0 {
		n.dir[0] = dx / length
		n.dir[1] = dy / length
	}

	if n.compact && n.Anim > 0 {
		for i := range count {
			if image.Pt(x, y).In(n.RowRect(i)) {
				n.dirValid = true

				return i
			}
		}
	}

	mask := 0
	for i := range count {
		mask |= 1 << uint(pieDirection(i))
	}

	for i := range count {
		if pieIsectSeg(n, i, mask) {
			return i
		}
	}

	return -1
}

// Layout clamps the menu center to leave room for radial items.
func (n *Pie) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	return 4 * rd.LayoutUnit(), rd.RowHeight()
}

// Placed clamps the menu center to leave room for radial items.
func (n *Pie) Placed(rd *rasm.Renderer) {
	b := n.LayoutRect
	uu := rd.LayoutUnit()
	margin := 2 * rd.Scale()
	gap := 2 * rd.Scale()

	n.rowHeight = max(1.5*uu, rd.RowHeight())
	if len(n.Items) > 4 {
		n.rowHeight = min(
			n.rowHeight,
			max(rd.RowHeight(), (b.H()*0.5-margin-float32(math.Sqrt2)*gap)/(1+float32(math.Sqrt2))),
		)
	}

	maxRadius := max(0, min(b.W()*0.5-margin, b.H()*0.5-n.rowHeight-margin))

	n.radius = max(0, min(pieRadius(rd), b.W()*0.5-3*uu-margin, maxRadius))

	minRadius := 20 * rd.Scale()

	if len(n.Items) > 4 {
		minRadius = max(minRadius, float32(math.Sqrt2)*(n.rowHeight+gap))
	}

	if n.Title != "" {
		minRadius = max(minRadius, pieTitleOffset(rd))
	}

	n.compact = minRadius > maxRadius
	if n.compact {
		n.cx, n.cy = b.Xmin+b.W()/2, b.Ymin+b.H()/2

		return
	}

	n.radius = max(n.radius, minRadius)

	mx := min(b.W()*0.5, n.radius+6*uu)
	my := min(b.H()*0.5, n.radius+2.5*uu)

	ax := b.Xmin + b.W()*0.5

	if n.atX > rasm.PlaceNone {
		ax = float32(n.atX)
	}

	ay := b.Ymin + b.H()*0.5

	if n.atY > rasm.PlaceNone {
		ay = float32(n.atY)
	}

	n.cx = max(b.Xmin+mx, min(b.Xmax-mx, ax))
	n.cy = max(b.Ymin+my, min(b.Ymax-my, ay))
}

// Hit routes the entire popup area to the pie menu.
func (n *Pie) Hit(x, y int) *rasm.Base {
	return &n.Base
}

func piePick(n *Pie, i int) {
	ctx := n.Ctx()
	if ctx == nil {
		return
	}

	if i < 0 || i >= len(n.Items) || n.Items[i].Enabled == 0 {
		ctx.Popups.CloseAll()

		return
	}

	if len(n.Items[i].Sub) > 0 {
		// the sub-pie opens at the pointer, titled by its item
		sub := rasm.MenuSpecCopy(n.Items[i].Sub)
		title := n.Items[i].Text

		ctx.Popups.CloseAll()
		OpenPie(ctx, sub, title, rasm.PlaceNone, rasm.PlaceNone)

		return
	}

	fn := n.Items[i].Fn
	data, _ := menu.ItemPayload(n.Items[i])
	ref := n.Items[i].Ref

	ctx.Popups.CloseAll()

	switch {
	case fn != nil:
		fn(data)
	case ref != nil:
		ctx.Emit(nil, rasm.EvCall, ref, 0, 0)
	}
}

// PointerMove tracks the pointer direction and highlights its sector.
func (n *Pie) PointerMove(e *input.Event) int {
	ix := float32(e.X - n.initX)
	iy := float32(e.Y - n.initY)

	if !n.clickStyle && ix*ix+iy*iy > pieClickThresholdSq {
		n.dragStyle = true
	}

	wasValid := n.dirValid
	hot := pieDirHot(n, e.X, e.Y)
	// the center sector tracks the pointer direction
	if hot != n.Hot || n.dirValid || wasValid {
		n.Hot = hot
		n.Invalidate()

		return 1
	}

	return 0
}

// Draw the annular sector as one even-odd polygon with y increasing upward.
func pieDrawDisk(rd *rasm.Renderer, cx, cy, start, angle, rIn, rOut float32, c [4]float32) {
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

// Press picks the sector in the pointer direction.
func (n *Pie) Press(e *input.Event) int {
	piePick(n, pieDirHot(n, e.X, e.Y))

	return 1
}

// Key handles directional number keys and letter accelerators.
func (n *Pie) Key(e *input.Event) int {
	if !n.clickStyle && input.KeysymIs(e.Keysym, n.key) {
		return 1 // auto-repeat of the held pie key
	}

	// Number keys follow the numeric keypad's directions.
	numRdir := [10]int{-1, 5, 4, 3, 6, -1, 2, 7, 0, 1}
	if len(e.Text) == 1 && e.Text[0] >= '1' && e.Text[0] <= '9' {
		rdir := numRdir[e.Text[0]-'0']
		for i := range n.Items {
			if rdir >= 0 && pieDirection(i) == rdir {
				piePick(n, i)

				return 1
			}
		}

		return 1
	}

	// Letters activate matching items with no modifier other than optional Alt.
	if e.Mods&(input.Shift|input.Ctrl) == 0 {
		ch, size := utf8.DecodeRuneInString(e.Text)
		if size > 0 && size == len(e.Text) && unicode.IsLetter(ch) {
			ch = unicode.ToLower(ch)
			for i := range n.Items {
				if n.accel[i] == ch {
					piePick(n, i)

					return 1
				}
			}

			return 1
		}
	}

	if input.KeysymIs(e.Keysym, "Return") || input.KeysymIs(e.Keysym, "KP_Enter") {
		piePick(n, n.Hot)

		return 1
	}

	return 0
}

// KeyUp switches a quick tap without dragging to click mode or confirms the held selection.
func (n *Pie) KeyUp(e *input.Event) int {
	if n.clickStyle || !input.KeysymIs(e.Keysym, n.key) {
		return 0
	}

	if n.Ctx().Now().Sub(n.opened) < pieTapTimeout && !n.dragStyle {
		n.clickStyle = true

		return 1
	}

	piePick(n, pieDirHot(n, e.X, e.Y))

	return 1
}

// Try word initials before other available letters.
func pieSetKeyaccels(pd *Pie) {
	used := make(map[rune]struct{}, pieMaxItems)

	for pass := range 2 {
		for i := range pd.Items {
			s := pd.Items[i].Text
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

func pieUnusedLetter(label string, used map[rune]struct{}, initialsOnly bool) rune {
	inWord := false
	for _, c := range label {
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
func pieAccelRange(label string, accel rune) (start, end int) {
	if accel == 0 {
		return -1, -1
	}

	accel = unicode.ToLower(accel)
	for i, r := range label {
		if unicode.ToLower(r) == accel {
			return i, i + utf8.RuneLen(r)
		}
	}

	return -1, -1
}

// DrawTree paints the direction ring, title and animated radial buttons.
func (n *Pie) DrawTree(rd *rasm.Renderer) {
	uu := float32(rasm.RendererOf(n).Unit())
	pad := rd.Pad()

	if n.compact {
		pad = int(rd.Px())
	}

	pieDrawCenter(rd, n, pad)
	pieDrawItems(rd, n, uu, pad)
}

func pieDrawCenter(rd *rasm.Renderer, n *Pie, pad int) {
	var c [4]float32

	// Highlight the pointer's sector inside the ring.
	rIn, rOut := pieThreshold(n), (12+7)*rasm.RendererOf(n).Scale()

	c = colors.RGBA(rd.Theme.PieMenu.Inner)
	pieDrawDisk(rd, n.cx, n.cy, 0, 2*float32(math.Pi), rIn, rOut, c)

	if n.dirValid {
		mask := 0
		for i := range n.Items {
			mask |= 1 << uint(pieDirection(i))
		}

		hasAligned := mask&0x55 != 0
		hasDiagonal := mask&0xAA != 0
		rng := float32(math.Pi) / 2

		if hasAligned && hasDiagonal {
			rng = float32(math.Pi) / 4
		}

		angle := float32(math.Atan2(float64(n.dir[1]), float64(n.dir[0])))

		c = colors.RGBA(rd.Theme.PieMenu.InnerSel)
		pieDrawDisk(rd, n.cx, n.cy, angle-rng/2, rng, rIn, rOut, c)
	}

	c = colors.RGBA(rd.Theme.PieMenu.Outline)
	rd.R.Ellipse(n.cx, n.cy, rIn, rIn, 1, c)
	rd.R.Ellipse(n.cx, n.cy, rOut, rOut, 1, c)

	if n.Title != "" && (!n.compact || !n.dirValid) {
		tr := pieTitleRect(n, rd)

		menu.DrawBackground(rd, n, tr)
		n.caption.Paint(rd, tr, n.Title, rd.Theme.MenuBack.Text, rasm.AlignCenter, pad)
	}
}

func pieTitleOffset(rd *rasm.Renderer) float32 {
	return 21*rd.Scale() + rd.RowHeight()
}

func pieDrawMixedItem(
	rd *rasm.Renderer, n *Pie, it *rasm.MenuItem, r image.Rectangle, uu float32, pad int,
) image.Rectangle {
	is := float32(rasm.RendererOf(n).IconSize())
	x0 := float32(r.Min.X) + 0.3*uu
	textStart := int(x0 + is + 2*rd.Scale())

	if n.compact {
		width := text.PlainWidth(rd, it.Text) + 2*float32(pad)

		if width <= float32(r.Dx()) && width > float32(r.Max.X-textStart) {
			return r
		}
	}

	alpha := float32(1)
	if it.Enabled == 0 {
		alpha = 0.5
	}

	rd.Icon(it.Icon, x0+4*rasm.RendererOf(n).Scale()+is*0.5,
		float32(r.Min.Y)+float32(r.Dy())*0.5, nil, alpha, 0)

	r.Min.X = textStart

	return r
}

func pieDrawItems(rd *rasm.Renderer, n *Pie, uu float32, pad int) {
	for i := range n.Items {
		r := pieItemRect(rd, n, i)
		it := &n.Items[i]
		w := rd.Theme.PieMenu

		if i == n.Hot {
			colors.CopyRGB(&w.Text, w.TextSel)

			w.Inner = w.Item
		}

		if n.Anim < 1 { // Fade items during animation.
			colors.ScaleAlpha(n.Anim, &w.Inner, &w.InnerSel, &w.Item, &w.Text, &w.TextSel, &w.Outline)
		} else {
			rd.ShadowRect(r, rasm.WidgetRadius(&w))
		}

		button.DrawBackground(rd, &w, r, 0, rasm.CnrAll)

		n.caption.Underline, n.caption.UnderlineEnd = pieAccelRange(it.Text, n.accel[i])

		if !it.Icon.IsZero() && it.Text != "" {
			r = pieDrawMixedItem(rd, n, it, r, uu, pad)
		} else {
			alpha := rasm.AlphaOr(n, 1, 0.5)
			if it.Enabled == 0 {
				alpha = 0.5
			}

			r = picture.DrawIcon(rd, r, it.Icon, it.Text, w.Text, alpha)
		}

		n.caption.Paint(rd, r, it.Text, w.Text, rasm.AlignCenter, pad)

		n.caption.Underline, n.caption.UnderlineEnd = 0, 0
	}
}
