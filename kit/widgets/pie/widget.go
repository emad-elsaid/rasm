// SPDX-License-Identifier: GPL-3.0-or-later

// Package pie provides radial popup menus.
package pie

import (
	"math"
	"unicode"
	"unicode/utf8"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
)

// Blender order: W, E, S, N, NW, NE, SW, SE; angles in degrees, y-up.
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

// Pie arranges up to eight actions around a central dead zone.
type Pie struct {
	kit.AnimationProgress
	kit.Base
	kit.HoverIndex

	place      kit.PopupPlacement
	items      []kit.MenuItem
	title      string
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

// New prepares a radial menu using the current pointer and held key.
func New(ctx *kit.Context, items []kit.MenuItem, opt Opt) *Pie {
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
	kit.InitBase(w, &w.HoverIndex)
	w.place.Reset()
	w.items = kit.MenuSpecCopy(items)
	w.title = opt.Title
	pieSetKeyaccels(w)
	if opt.At != nil {
		w.atX, w.atY = opt.At[0], opt.At[1]
	} else {
		w.atX, w.atY = ctx.PointerX, ctx.PointerY
	}
	w.initX, w.initY = ctx.PointerX, ctx.PointerY
	// pie_menu_begin: opened while a key is down, its release picks
	w.key = ctx.KeyHeld
	w.clickStyle = w.key == ""
	w.opened = kit.NowSeconds()
	w.Hot = -1
	w.Anim = 0 // items grow out of the center (none with reduced motion)

	return w
}

// OpenPie opens a pie at the given coordinates or at the pointer for kit.PlaceNone.
func OpenPie(ctx *kit.Context, items []kit.MenuItem, title string, atX, atY int) *Pie {
	opt := Opt{Title: title}
	if atX > kit.PlaceNone && atY > kit.PlaceNone {
		opt.At = &[2]int{atX, atY}
	}
	w := New(ctx, items, opt)
	ctx.OpenPopup(w, ctx.Root, nil)
	ctx.AnimBegin(w)

	return w
}

// PieMenuShow opens a radial menu around the pointer or at (atX, atY), upstream's PieMenu.show; kit.PlaceNone puts it at the pointer.
func PieMenuShow(ctx *kit.Context, items []menu.MenuItem, title string, atX, atY int) *Pie {
	if ctx == nil {
		return nil
	}

	return OpenPie(ctx, menu.Spec(items), title, atX, atY)
}

// RowCount returns the number of visible wedges, including More.
func (p *Pie) RowCount() int {
	return len(p.items)
}

// RowRect returns the screen bounds of a pie item.
func (p *Pie) RowRect(i int) kit.Rect {
	return pieItemRect(kit.CtxRenderer(p.Ctx()), p, i)
}

// RowText returns the wedge label or an empty string for an invalid index.
func (p *Pie) RowText(i int) string {
	if i < 0 || i >= len(p.items) {
		return ""
	}

	return p.items[i].Text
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
	return &p.place
}

// FullWindow requests a popup covering the entire window.
func (*Pie) FullWindow() {}

// pieRdirVec is button_pie_dir: the unit vector of a RadialDirection.
func pieRdirVec(rdir int) [2]float32 {
	a := float64(gPieAngle[rdir]) * math.Pi / 180

	return [2]float32{float32(math.Cos(a)), float32(math.Sin(a))}
}

func pieRadius(n *Pie) float32 {
	return 100 * kit.RendererOf(n).Scale()
} // U.pie_menu_radius * UI_SCALE_FAC

func pieThreshold(n *Pie) float32 {
	return 12 * kit.RendererOf(n).Scale()
} // U.pie_menu_threshold * UI_SCALE_FAC

// LayoutRadial::resolve_impl aligns button edges to the pie radius.
func pieItemRect(rd *kit.Renderer, n *Pie, i int) kit.Rect {
	if i < 0 || i >= len(n.items) {
		return kit.Rect{}
	}
	it := &n.items[i]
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
	x := n.cx + (vec[0]*pieRadius(n)+(fx+0.5)*w)*fac - 0.5*w
	yUp := (vec[1]*pieRadius(n)+(fy+0.5)*h)*fac - 0.5*h

	return kit.R(int(x), int(n.cy-yUp-h), int(w), int(h))
}

// but_isect_pie_seg picks the closer direction within 45 degrees.
func pieIsectSeg(pd *Pie, i, mask int) bool {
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

// pieDirHot finds the sector under the pointer outside the dead zone.
func pieDirHot(n *Pie, x, y int) int {
	count := len(n.items)
	dx := float32(x) - n.cx
	dy := n.cy - float32(y) // y-up
	length := float32(math.Hypot(float64(dx), float64(dy)))
	n.dirValid = length >= pieThreshold(n)
	if length > 0 {
		n.dir[0] = dx / length
		n.dir[1] = dy / length
	}

	mask := 0
	for i := range count {
		mask |= 1 << uint(gPieRdir[i])
	}

	for i := range count {
		if pieIsectSeg(n, i, mask) {
			return i
		}
	}

	return -1
}

// Arrange clamps the menu center to leave room for radial items.
func (n *Pie) Arrange(rd *kit.Renderer) {
	r := pieRadius(n)
	uu := float32(kit.RendererOf(n).Unit())
	mx, my := r+6*uu, r+2.5*uu
	ax := float32(n.W) * 0.5
	if n.atX > kit.PlaceNone {
		ax = float32(n.atX)
	}
	ay := float32(n.H) * 0.5
	if n.atY > kit.PlaceNone {
		ay = float32(n.atY)
	}
	n.cx = max(mx, min(float32(n.W)-mx, ax))
	n.cy = max(my, min(float32(n.H)-my, ay))
}

// Hit routes the entire popup area to the pie menu.
func (n *Pie) Hit(x, y int) *kit.Base {
	return &n.Base
}

func piePick(n *Pie, i int) {
	ctx := n.Ctx()
	if ctx == nil {
		return
	}
	if i < 0 || i >= len(n.items) || n.items[i].Enabled == 0 {
		ctx.ClosePopups()

		return
	}
	if len(n.items[i].Sub) > 0 {
		// the sub-pie opens at the pointer, titled by its item
		sub := kit.MenuSpecCopy(n.items[i].Sub)
		title := n.items[i].Text
		ctx.ClosePopups()
		OpenPie(ctx, sub, title, kit.PlaceNone, kit.PlaceNone)
		kit.MenuSpecFree(sub)

		return
	}
	fn := n.items[i].Fn
	data, _ := menu.ItemPayload(n.items[i])
	ref := n.items[i].Ref
	ctx.ClosePopups()

	switch {
	case fn != nil:
		fn(data)
	case ref != nil:
		ctx.Emit(nil, kit.EvCall, ref, 0, 0)
	}
}

// PointerMove tracks the pointer direction and highlights its sector.
func (n *Pie) PointerMove(e *kit.InputEvent) int {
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
		kit.Invalidate(n)

		return 1
	}

	return 0
}

// Draw the annular sector as one even-odd polygon, y-up like draw_disk_shaded.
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

// Press picks the sector in the pointer direction.
func (n *Pie) Press(e *kit.InputEvent) int {
	piePick(n, pieDirHot(n, e.X, e.Y))

	return 1
}

// Key handles directional number keys and letter accelerators.
func (n *Pie) Key(e *kit.InputEvent) int {
	if !n.clickStyle && kit.KeysymIs(e.Keysym, n.key) {
		return 1 // auto-repeat of the held pie key
	}
	// CASE_NUM_TO_DIR: the number keys are the numpad's directions
	numRdir := [10]int{-1, 5, 4, 3, 6, -1, 2, 7, 0, 1}
	if len(e.Text) == 1 && e.Text[0] >= '1' && e.Text[0] <= '9' {
		rdir := numRdir[e.Text[0]-'0']
		for i := range n.items {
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
			for i := range n.items {
				if n.accel[i] == ch {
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

// KeyUp keeps the pie open on a quick tap without dragging and picks on a later release.
// KeyUp switches a quick tap to click mode or confirms the held selection.
func (n *Pie) KeyUp(e *kit.InputEvent) int {
	if n.clickStyle || !kit.KeysymIs(e.Keysym, n.key) {
		return 0
	}
	if kit.NowSeconds()-n.opened < pieTapTimeoutS && !n.dragStyle {
		n.clickStyle = true

		return 1
	}
	piePick(n, pieDirHot(n, e.X, e.Y))

	return 1
}

// menu_block_set_keyaccels tries word initials before any free letter.
func pieSetKeyaccels(pd *Pie) {
	used := make(map[rune]struct{}, pieMaxItems)

	for pass := range 2 {
		for i := range pd.items {
			s := pd.items[i].Text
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

// Draw paints the direction ring, title and animated radial buttons.
func (n *Pie) Draw(rd *kit.Renderer) {
	uu := float32(kit.RendererOf(n).Unit())
	pieDrawCenter(rd, n, uu)
	pieDrawItems(rd, n, uu)
}

func pieDrawCenter(rd *kit.Renderer, n *Pie, uu float32) {
	var c [4]float32
	// draw_pie_center highlights the pointer's sector inside the ring.
	rIn, rOut := pieThreshold(n), (12+7)*kit.RendererOf(n).Scale()
	c = kit.RGBA(rd.Theme.PieMenu.Inner)
	pieDrawDisk(rd, n.cx, n.cy, 0, 2*float32(math.Pi), rIn, rOut, c)
	if n.dirValid {
		mask := 0
		for i := range n.items {
			mask |= 1 << uint(gPieRdir[i])
		}
		hasAligned := mask&0x55 != 0
		hasDiagonal := mask&0xAA != 0
		rng := float32(math.Pi) / 2
		if hasAligned && hasDiagonal {
			rng = float32(math.Pi) / 4
		}
		angle := float32(math.Atan2(float64(n.dir[1]), float64(n.dir[0])))
		c = kit.RGBA(rd.Theme.PieMenu.InnerSel)
		pieDrawDisk(rd, n.cx, n.cy, angle-rng/2, rng, rIn, rOut, c)
	}
	c = kit.RGBA(rd.Theme.PieMenu.Outline)
	rd.R.Ellipse(n.cx, n.cy, rIn, rIn, 1, c)
	rd.R.Ellipse(n.cx, n.cy, rOut, rOut, 1, c)
	if n.title != "" {
		// LayoutRootPieMenu: the title bottom at threshold + 9 above the center
		tw := rd.TextWidth(n.title, false) + 2*float32(kit.RendererOf(n).Pad())
		tr := kit.R(int(n.cx-tw*0.5), int(n.cy-(12+9)*kit.RendererOf(n).Scale()-uu), int(tw), int(uu))
		rd.WidgetMenuBack(tr, kit.CnrAll)
		rd.TextIn(tr, n.title, rd.Theme.MenuBack.Text, kit.AlignCenter, false)
	}
}

func pieDrawItems(rd *kit.Renderer, n *Pie, uu float32) {
	for i := range n.items {
		r := pieItemRect(rd, n, i)
		it := &n.items[i]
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
		start, end := pieAccelRange(it.Text, n.accel[i])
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

// Destroy releases the radial menu items.
func (n *Pie) Destroy() {
	kit.MenuSpecFree(n.items)
}
