// Color ramp band, curve mapping, normal ball and histogram: the rest
// of kit_color.c after the picker (color.go).
// Faithful port of the "Color ramp band (ui_draw_but_COLORBAND)",
// "Curve mapping (ui_draw_but_CURVE)" and "Normal ball (UNITVEC) and
// histogram" sections.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package coloreditors

import (
	"math"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

// -- color ramp ---------------------------------------------------------

const rampMax = 32 // RAMP_MAX

const (
	interpLinear   = iota // INTERP_LINEAR
	interpEase            // INTERP_EASE
	interpBSpline         // INTERP_BSPLINE
	interpConstant        // INTERP_CONSTANT
)

type rampData struct {
	pos    [rampMax]float32
	col    [rampMax][4]float32
	n      int
	active int
	interp int
	drag   int
}

func rampOf(n *kit.Node) *rampData {
	d, _ := n.Ext.(*rampData)
	return d
}

// rampSorted is ramp_sorted: an insertion sort of the stop indices by
// position.
func rampSorted(d *rampData, order *[rampMax]int) {
	for i := 0; i < d.n; i++ {
		order[i] = i
	}
	for i := 1; i < d.n; i++ {
		k := order[i]
		j := i - 1
		for j >= 0 && d.pos[order[j]] > d.pos[k] {
			order[j+1] = order[j]
			j--
		}
		order[j+1] = k
	}
}

func rampEval(d *rampData, t float32) [4]float32 {
	if d.n == 0 {
		return [4]float32{0, 0, 0, 1}
	}
	var order [rampMax]int
	rampSorted(d, &order)
	if t <= d.pos[order[0]] {
		return d.col[order[0]]
	}
	for i := 0; i+1 < d.n; i++ {
		a, b := order[i], order[i+1]
		if t <= d.pos[b] {
			if d.interp == interpConstant {
				return d.col[a]
			}
			f := (t - d.pos[a]) / max(1e-9, d.pos[b]-d.pos[a])
			if d.interp != interpLinear {
				f = f * f * (3 - 2*f)
			}
			var out [4]float32
			for k := 0; k < 4; k++ {
				out[k] = d.col[a][k] + (d.col[b][k]-d.col[a][k])*f
			}
			return out
		}
	}
	return d.col[order[d.n-1]]
}

// RampEvaluate is BK_ramp_evaluate.
func RampEvaluate(n *kit.Node, t float32, out *[4]float32) {
	c := rampEval(rampOf(n), t)
	if out != nil {
		*out = c
	}
}

func rampInit(n *kit.Node) {
	d := &rampData{n: 2, drag: -1}
	d.pos[1] = 1
	d.col[0][3] = 1
	d.col[1] = [4]float32{1, 1, 1, 1}
	n.Ext = d
}

func rampChanged(n *kit.Node) {
	kit.Invalidate(n)
	kit.Emit(n, kit.EvChange, nil, float64(rampOf(n).active), 0)
}

// rampAdd adds a stop at pos, interpolating its color; drag makes it
// the one the pointer drags. Nothing reads the ramp after the change
// event: its handler may free it.
func rampAdd(n *kit.Node, pos float32, drag bool) {
	d := rampOf(n)
	full := d.n == rampMax
	if !full {
		c := rampEval(d, pos)
		d.active = d.n
		d.n++
		d.pos[d.active] = pos
		d.col[d.active] = c
	}
	if drag {
		d.drag = d.active
	}
	if !full {
		rampChanged(n)
	}
}

func rampRemove(n *kit.Node) {
	d := rampOf(n)
	if d.n <= 1 {
		return
	}
	a := d.active
	copy(d.pos[a:], d.pos[a+1:d.n])
	copy(d.col[a:], d.col[a+1:d.n])
	d.n--
	var order [rampMax]int
	rampSorted(d, &order)
	d.active = order[0]
	rampChanged(n)
}

func bandH() int { return kit.IRound(1.1 * float32(kit.Unit())) }

func rampPosAt(n *kit.Node, x int) float32 {
	return kit.ClampF(float32(x-n.X)/float32(max(1, n.W)), 0, 1)
}

func rampPress(n *kit.Node, e *kit.InputEvent) int {
	d := rampOf(n)
	pos := rampPosAt(n, e.X)
	if kit.EvCtrl(e) || d.n == 0 { // kit.Ctrl+click: add a stop
		rampAdd(n, pos, true)
		return 1
	}
	best := 0
	for i := 1; i < d.n; i++ {
		if kit.FAbs(d.pos[i]-pos) < kit.FAbs(d.pos[best]-pos) {
			best = i
		}
	}
	d.active = best
	d.drag = best
	rampChanged(n)
	return 1
}

func rampDrag(n *kit.Node, e *kit.InputEvent) int {
	d := rampOf(n)
	if d.drag < 0 {
		return 0
	}
	pos := rampPosAt(n, e.X)
	if kit.EvCtrl(e) {
		pos = kit.FloorF(pos*10+0.5) / 10
	}
	d.pos[d.drag] = pos
	rampChanged(n)
	return 1
}

func rampRelease(n *kit.Node, e *kit.InputEvent) int {
	rampOf(n).drag = -1
	return 1
}

func rampKey(n *kit.Node, e *kit.InputEvent) int {
	if (kit.KeysymIs(e.Keysym, "Delete") || kit.KeysymIs(e.Keysym, "x")) && !kit.EvCtrl(e) {
		rampRemove(n)
		return 1
	}
	return 0
}

func rampMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return 6 * kit.Unit(), kit.IRound(1.6 * float32(kit.Unit()))
}

func rampDraw(rd *kit.Renderer, n *kit.Node) {
	d := rampOf(n)
	bh := bandH()
	rd.Checker(float32(n.X), float32(n.Y), float32(n.W), float32(bh))
	// draw the band in thin vertical slices: exact for every interpolation
	const slice = 2
	for x := 0; x < n.W; x += slice {
		var c0, c1 [4]float32
		RampEvaluate(n, (float32(x)+0.5)/float32(n.W), &c0)
		RampEvaluate(n, min(float32(n.W), float32(x)+slice+0.5)/float32(n.W), &c1)
		if d.interp == interpConstant {
			c1 = c0
		}
		rd.R.Gradient(float32(n.X+x), float32(n.Y), float32(min(slice, n.W-x)),
			float32(bh), c0, c1, c1, c0)
	}
	band := &kit.Node{X: n.X, Y: n.Y, W: n.W, H: bh}
	rd.OutlineRect(band)
	uu := float32(kit.Unit())
	var order [rampMax]int
	rampSorted(d, &order)
	for k := 0; k < d.n; k++ {
		i := order[k]
		sx := kit.FloorF(float32(n.X) + d.pos[i]*float32(n.W) + 0.5)
		active := i == d.active
		dark := [4]float32{0, 0, 0, 0.6}
		white := [4]float32{1, 1, 1, 1}
		black := [4]float32{0, 0, 0, 0.8}
		rd.FillF(sx-1, float32(n.Y), 3, float32(bh), dark)
		if active {
			rd.FillF(sx, float32(n.Y), 1, float32(bh), white)
		} else {
			rd.FillF(sx, float32(n.Y), 1, float32(bh), black)
		}
		ty := float32(n.Y+bh) + 1
		ts := n.Class.Overhang * uu
		frame := [4]float32{0.1, 0.1, 0.1, 1}
		if active {
			frame = [4]float32{1, 1, 1, 1}
		}
		rd.R.Polygon([][2]float32{
			{sx - ts, ty + ts*1.6}, {sx + ts, ty + ts*1.6}, {sx, ty},
		}, frame)
		innerCol := [4]float32{d.col[i][0], d.col[i][1], d.col[i][2], 1}
		rd.R.Polygon([][2]float32{
			{sx - ts*0.55, ty + ts*1.35}, {sx + ts*0.55, ty + ts*1.35}, {sx, ty + ts*0.5},
		}, innerCol)
	}
}

func rampSetNum(n *kit.Node, key string, v float64) bool {
	d := rampOf(n)
	switch key {
	case "interpolation":
		d.interp = max(0, min(int(v), 3))
		kit.Invalidate(n)
		return true
	case "active":
		d.active = max(0, min(int(v), max(0, d.n-1)))
		kit.Invalidate(n)
		return true
	case "active_pos":
		if d.n != 0 {
			d.pos[d.active] = kit.ClampF(float32(v), 0, 1)
			kit.Invalidate(n)
			return true
		}
	case "add":
		rampAdd(n, float32(v), false)
		return true
	case "remove":
		rampRemove(n)
		return true
	}
	return false
}

func rampGetNum(n *kit.Node, key string) (float64, bool) {
	d := rampOf(n)
	switch key {
	case "interpolation":
		return float64(d.interp), true
	case "active":
		return float64(d.active), true
	case "count":
		return float64(d.n), true
	}
	return 0, false
}

func rampColorSet(n *kit.Node, c [4]float32) bool {
	d := rampOf(n)
	if d.n == 0 {
		return false
	}
	d.col[d.active] = c
	kit.Invalidate(n)
	return true
}

// RampCount is BK_ramp_count.
func RampCount(n *kit.Node) int { return rampOf(n).n }

// RampGet is BK_ramp_get.
func RampGet(n *kit.Node, i int, pos *float32, rgba *[4]float32) {
	d := rampOf(n)
	if i >= 0 && i < d.n {
		if pos != nil {
			*pos = d.pos[i]
		}
		if rgba != nil {
			*rgba = d.col[i]
		}
	}
}

// RampSet is BK_ramp_set.
func RampSet(n *kit.Node, pos []float32, rgba [][4]float32, count int) {
	d := rampOf(n)
	count = min(count, len(pos))
	count = min(count, len(rgba))
	d.n = max(0, min(count, rampMax))
	for i := 0; i < d.n; i++ {
		d.pos[i] = kit.ClampF(pos[i], 0, 1)
		d.col[i] = rgba[i]
	}
	d.active = 0
	kit.Invalidate(n)
}

// RampActive is BK_ramp_active.
func RampActive(n *kit.Node) int { return rampOf(n).active }

// RampSetActiveColor is BK_ramp_set_active_color.
func RampSetActiveColor(n *kit.Node, rgba [4]float32) { rampColorSet(n, rgba) }

// -- curve mapping ------------------------------------------------------

const curveMaxPts = 64

type curveData struct {
	pts       [4][curveMaxPts][2]float32
	npts      [4]int
	nchannels int
	channel   int
	selected  int
	drag      int
}

func curveOf(n *kit.Node) *curveData {
	d, _ := n.Ext.(*curveData)
	return d
}

var channelColors = [4][4]float32{
	{0.9, 0.9, 0.9, 1}, {0.95, 0.35, 0.35, 1}, {0.4, 0.85, 0.4, 1}, {0.45, 0.55, 1, 1},
}

// curveSorted is curve_sorted: points sorted by x into out.
func curveSorted(d *curveData, ch int, out [][2]float32) int {
	n := d.npts[ch]
	copy(out, d.pts[ch][:n])
	for i := 1; i < n; i++ {
		p := out[i]
		j := i - 1
		for j >= 0 && out[j][0] > p[0] {
			out[j+1] = out[j]
			j--
		}
		out[j+1] = p
	}
	return n
}

// curveEval is curve_eval: Fritsch-Carlson monotone tangents, like
// Blender's auto-clamped handles.
func curveEval(d *curveData, ch int, x float32) float32 {
	var p [curveMaxPts][2]float32
	n := curveSorted(d, ch, p[:])
	if n == 0 {
		return x
	}
	if x <= p[0][0] {
		return p[0][1]
	}
	if x >= p[n-1][0] || n < 2 {
		return p[n-1][1]
	}
	var dd, m [curveMaxPts]float32
	for i := 0; i+1 < n; i++ {
		dd[i] = (p[i+1][1] - p[i][1]) / max(1e-9, p[i+1][0]-p[i][0])
	}
	m[0] = dd[0]
	m[n-1] = dd[n-2]
	for i := 1; i+1 < n; i++ {
		m[i] = (dd[i-1] + dd[i]) * 0.5
	}
	for i := 0; i+1 < n; i++ {
		if dd[i] == 0 {
			m[i] = 0
			m[i+1] = 0
		} else {
			a := m[i] / dd[i]
			b := m[i+1] / dd[i]
			s := a*a + b*b
			if s > 9 {
				t := 3 / float32(math.Sqrt(float64(s)))
				m[i] = t * a * dd[i]
				m[i+1] = t * b * dd[i]
			}
		}
	}
	for i := 0; i+1 < n; i++ {
		if x <= p[i+1][0] {
			h := max(1e-9, p[i+1][0]-p[i][0])
			t := (x - p[i][0]) / h
			t2 := t * t
			t3 := t2 * t
			return (2*t3-3*t2+1)*p[i][1] + (t3-2*t2+t)*h*m[i] +
				(-2*t3+3*t2)*p[i+1][1] + (t3-t2)*h*m[i+1]
		}
	}
	return p[n-1][1]
}

func curveInit(n *kit.Node) {
	d := &curveData{nchannels: 1, selected: -1, drag: -1}
	for c := 0; c < 4; c++ {
		d.npts[c] = 2
		d.pts[c][1] = [2]float32{1, 1}
	}
	n.Ext = d
	n.HeightUnits = 8
}

func curveToPx(n *kit.Node, x, y float32) (sx, sy float32) {
	return float32(n.X) + x*float32(n.W), float32(n.Y) + (1-y)*float32(n.H)
}

func curveChanged(n *kit.Node) {
	kit.Invalidate(n)
	kit.Emit(n, kit.EvChange, nil, float64(curveOf(n).channel), 0)
}

func curvePress(n *kit.Node, e *kit.InputEvent) int {
	d := curveOf(n)
	ch := d.channel
	near := -1
	best := 0.45 * float32(kit.Unit())
	for i := 0; i < d.npts[ch]; i++ {
		sx, sy := curveToPx(n, d.pts[ch][i][0], d.pts[ch][i][1])
		dist := float32(math.Hypot(float64(sx-float32(e.X)), float64(sy-float32(e.Y))))
		if dist < best {
			near = i
			best = dist
		}
	}
	if near < 0 {
		fx := kit.ClampF(float32(e.X-n.X)/float32(max(1, n.W)), 0, 1)
		fy := kit.ClampF(1-float32(e.Y-n.Y)/float32(max(1, n.H)), 0, 1)
		_, cy := curveToPx(n, fx, curveEval(d, ch, fx))
		onCurve := kit.FAbs(cy-float32(e.Y)) < 0.5*float32(kit.Unit())
		if (onCurve || kit.EvCtrl(e)) && d.npts[ch] < curveMaxPts {
			// click the curve (or kit.Ctrl+click anywhere) adds a point
			near = d.npts[ch]
			d.npts[ch]++
			d.pts[ch][near][0] = fx
			if onCurve {
				d.pts[ch][near][1] = curveEval(d, ch, fx)
			} else {
				d.pts[ch][near][1] = fy
			}
			curveChanged(n)
		}
	}
	d.selected = near
	d.drag = near
	kit.Invalidate(n)
	return 1
}

func curveDrag(n *kit.Node, e *kit.InputEvent) int {
	d := curveOf(n)
	if d.drag < 0 {
		return 0
	}
	fx := kit.ClampF(float32(e.X-n.X)/float32(max(1, n.W)), 0, 1)
	fy := kit.ClampF(1-float32(e.Y-n.Y)/float32(max(1, n.H)), 0, 1)
	if kit.EvCtrl(e) { // snap to the grid
		fx = kit.FloorF(fx*8+0.5) / 8
		fy = kit.FloorF(fy*8+0.5) / 8
	}
	d.pts[d.channel][d.drag][0] = fx
	d.pts[d.channel][d.drag][1] = fy
	curveChanged(n)
	return 1
}

func curveRelease(n *kit.Node, e *kit.InputEvent) int {
	curveOf(n).drag = -1
	return 1
}

func curveRemoveSelected(n *kit.Node) {
	d := curveOf(n)
	ch, s := d.channel, d.selected
	if s >= 0 && d.npts[ch] > 2 {
		copy(d.pts[ch][s:], d.pts[ch][s+1:d.npts[ch]])
		d.npts[ch]--
		d.selected = -1
		curveChanged(n)
	}
}

func curveKey(n *kit.Node, e *kit.InputEvent) int {
	if (kit.KeysymIs(e.Keysym, "Delete") || kit.KeysymIs(e.Keysym, "x")) && !kit.EvCtrl(e) {
		curveRemoveSelected(n)
		return 1
	}
	return 0
}

func curveMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return 6 * kit.Unit(), int(n.HeightUnits * float32(kit.Unit()))
}

func curveDraw(rd *kit.Renderer, n *kit.Node) {
	// draw_but_CURVE: backdrop in inner, grid every 0.25 in
	// outline_sel, the curve filled in item and stroked in inner_sel.
	d := curveOf(n)
	wc := &rd.Theme.Curve
	back := kit.RGBA(wc.Inner)
	rd.FillF(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), back)
	rd.ClipPush(n.X, n.Y, n.W, n.H)
	for k := 0; k <= 4; k++ {
		g := kit.RGBA(wc.OutlineSel)
		if k%4 == 0 {
			g[3] = 92.0 / 255
		} else {
			g[3] = 64.0 / 255
		}
		rd.FillF(kit.FloorF(float32(n.X)+float32(n.W-1)*float32(k)/4+0.5),
			float32(n.Y), 1, float32(n.H), g)
		rd.FillF(float32(n.X),
			kit.FloorF(float32(n.Y)+float32(n.H-1)*float32(k)/4+0.5),
			float32(n.W), 1, g)
	}
	const steps = 96
	var poly [steps + 3][2]float32
	for i := 0; i <= steps; i++ {
		x := float32(i) / steps
		poly[i][0], poly[i][1] = curveToPx(n, x, curveEval(d, d.channel, x))
	}
	poly[steps+1] = [2]float32{float32(n.X + n.W), float32(n.Y + n.H)}
	poly[steps+2] = [2]float32{float32(n.X), float32(n.Y + n.H)}
	rd.R.Polygon(poly[:], kit.RGBA(wc.Item))
	for pass := 0; pass < 2; pass++ {
		for ch := 0; ch < d.nchannels; ch++ {
			current := ch == d.channel
			if (pass == 0) == current {
				continue // other channels first, dimmed
			}
			idx := 0
			if d.nchannels > 1 {
				idx = ch
			}
			col := channelColors[idx]
			if !current {
				col[3] = 0.25
			} else {
				col = kit.RGBA(wc.InnerSel)
			}
			px, py := curveToPx(n, 0, curveEval(d, ch, 0))
			const lineSteps = 96
			for i := 1; i <= lineSteps; i++ {
				x := float32(i) / lineSteps
				sx, sy := curveToPx(n, x, curveEval(d, ch, x))
				rd.R.Line(px, py, sx, sy, 1, col)
				px, py = sx, sy
			}
		}
	}
	ch := d.channel
	// point_size = max(2 * pixelsize, min(6 * UI_SCALE_FAC, 20))
	pointSize := max(2*kit.Px(), min(6*kit.Scale(), 20))
	pt := kit.RGBA(wc.Text)
	ptSel := kit.RGBA(wc.TextSel)
	pt[3] = 1
	ptSel[3] = 1
	for i := 0; i < d.npts[ch]; i++ {
		sx, sy := curveToPx(n, d.pts[ch][i][0], d.pts[ch][i][1])
		col := pt
		size := pointSize
		if i == d.selected {
			col = ptSel
			size *= 1.4
		}
		rd.R.Circle(sx, sy, size*0.5, 0, col)
	}
	rd.ClipPop()
	outlineRectTheme(rd, n, wc.Outline)
}

func curveSetNum(n *kit.Node, key string, v float64) bool {
	d := curveOf(n)
	switch key {
	case "channels":
		d.nchannels = max(1, min(int(v), 4))
		kit.Invalidate(n)
		return true
	case "channel":
		d.channel = max(0, min(int(v), d.nchannels-1))
		d.selected = -1
		kit.Invalidate(n)
		return true
	case "remove_selected":
		curveRemoveSelected(n)
		return true
	}
	return false
}

func curveGetNum(n *kit.Node, key string) (float64, bool) {
	d := curveOf(n)
	switch key {
	case "channel":
		return float64(d.channel), true
	case "selected":
		return float64(d.selected), true
	}
	return 0, false
}

// CurveCount is BK_curve_count.
func CurveCount(n *kit.Node, ch int) int {
	return curveOf(n).npts[max(0, min(ch, 3))]
}

// CurveGet is BK_curve_get.
func CurveGet(n *kit.Node, ch, i int, xy *[2]float32) {
	d := curveOf(n)
	ch = max(0, min(ch, 3))
	if i >= 0 && i < d.npts[ch] && xy != nil {
		*xy = d.pts[ch][i]
	}
}

// CurveSet is BK_curve_set.
func CurveSet(n *kit.Node, ch int, xy [][2]float32, count int) {
	d := curveOf(n)
	ch = max(0, min(ch, 3))
	d.npts[ch] = max(0, min(count, curveMaxPts))
	copy(d.pts[ch][:d.npts[ch]], xy)
	d.selected = -1
	kit.Invalidate(n)
}

// CurveEvaluate is BK_curve_evaluate.
func CurveEvaluate(n *kit.Node, ch int, x float32) float32 {
	return curveEval(curveOf(n), max(0, min(ch, 3)), x)
}

// -- normal ball --------------------------------------------------------

func normalInit(n *kit.Node) {
	n.Color[0] = 0
	n.Color[1] = 0
	n.Color[2] = 1
	n.HeightUnits = 4
}

func normalMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	s := int(n.HeightUnits * float32(kit.Unit()))
	return s, s
}

func normalGeom(n *kit.Node) (cx, cy, r float32) {
	r = float32(min(n.W, n.H))*0.5 - 2
	cx = float32(n.X) + float32(n.W)*0.5
	cy = float32(n.Y) + float32(n.H)*0.5
	return
}

func normalAim(n *kit.Node, e *kit.InputEvent) int {
	cx, cy, r := normalGeom(n)
	nx := (float32(e.X) - cx) / r
	ny := -(float32(e.Y) - cy) / r
	d := float32(math.Hypot(float64(nx), float64(ny)))
	if d > 1 {
		nx /= d
		ny /= d
	}
	n.Color = [4]float32{nx, ny, float32(math.Sqrt(float64(max(0, 1-nx*nx-ny*ny)))), 1}
	kit.Invalidate(n)
	kit.Emit(n, kit.EvChange, nil, 0, 0)
	return 1
}

func normalDraw(rd *kit.Renderer, n *kit.Node) {
	cx, cy, r := normalGeom(n)
	rim := [4]float32{0.1, 0.1, 0.1, 1}
	rd.R.Circle(cx, cy, r+1.5, 0, rim)
	base := [4]float32{0.75, 0.75, 0.75, 1}
	dis := [4]float32{0.4, 0.4, 0.4, 1}
	light := [3]float32{n.Color[0], n.Color[1], n.Color[2]}
	shade := base
	if !n.Enabled() {
		shade = dis
	}
	rd.R.Sphere(cx, cy, r, light, shade)
	if n.Hovered() {
		c := kit.RGBAAlpha(rd.Theme.Text, 0.4)
		rd.R.Ellipse(cx, cy, r+1.5, r+1.5, 1, c)
	}
}

// -- histogram ----------------------------------------------------------

type histData struct {
	bins     []float32
	n        int
	channels int
}

func histOf(n *kit.Node) *histData {
	if h, ok := n.Ext.(*histData); ok {
		return h
	}
	h := &histData{}
	n.Ext = h
	return h
}

func histInit(n *kit.Node) {
	n.Ext = &histData{}
	n.HeightUnits = 5
}

func histFree(n *kit.Node) {
	n.Ext = nil
}

// HistogramSet is BK_histogram_set.
func HistogramSet(n *kit.Node, bins []float32, count, channels int) {
	h := histOf(n)
	channels = max(1, min(channels, 3))
	size := max(1, count*channels)
	h.bins = make([]float32, size)
	copy(h.bins, bins)
	h.n = count
	h.channels = channels
	kit.Invalidate(n)
}

func histMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return 6 * kit.Unit(), int(n.HeightUnits * float32(kit.Unit()))
}

func histDraw(rd *kit.Renderer, n *kit.Node) {
	h := histOf(n)
	back := [4]float32{0.12, 0.12, 0.12, 1}
	rd.RoundBox(float32(n.X), float32(n.Y), float32(n.W), float32(n.H),
		kit.WidgetRadius(&rd.Theme.Regular), kit.CnrAll, back)
	rd.ClipPush(n.X, n.Y, n.W, n.H)
	for k := 1; k < 4; k++ {
		g := [4]float32{1, 1, 1, 0.06}
		rd.FillF(kit.FloorF(float32(n.X)+float32(n.W)*float32(k)/4+0.5),
			float32(n.Y), 1, float32(n.H), g)
		rd.FillF(float32(n.X),
			kit.FloorF(float32(n.Y)+float32(n.H)*float32(k)/4+0.5),
			float32(n.W), 1, g)
	}
	if h.n >= 2 {
		pts := make([][2]float32, h.n+2)
		for ch := 0; ch < h.channels; ch++ {
			var col [4]float32
			if h.channels == 3 {
				col = channelColors[ch+1]
			} else {
				col = channelColors[0]
			}
			pts[0] = [2]float32{float32(n.X), float32(n.Y + n.H)}
			for i := 0; i < h.n; i++ {
				v := kit.ClampF(h.bins[i*h.channels+ch], 0, 1)
				pts[i+1][0] = float32(n.X) + float32(n.W)*float32(i)/float32(h.n-1)
				pts[i+1][1] = float32(n.Y) + float32(n.H)*(1-v)
			}
			pts[h.n+1] = [2]float32{float32(n.X + n.W), float32(n.Y + n.H)}
			fill := [4]float32{col[0], col[1], col[2], 0.35}
			line := [4]float32{col[0], col[1], col[2], 0.9}
			rd.R.Polygon(pts, fill)
			for i := 1; i < h.n; i++ {
				rd.R.Line(pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], 1, line)
			}
		}
	}
	rd.ClipPop()
	rd.OutlineRect(n)
}

// outlineRectTheme is outline_rect with an explicit outline color.
func outlineRectTheme(rd *kit.Renderer, n *kit.Node, c [4]uint8) {
	wb := gpu.WidgetBase{
		Rect:      [4]float32{float32(n.X), float32(n.Y), float32(n.W), float32(n.H)},
		Corners:   kit.CnrAll,
		Outline:   kit.RGBA(c),
		Pixelsize: 1,
	}
	rd.R.WidgetBase(&wb)
}

// -- classes ------------------------------------------------------------

var (
	rampClass      *kit.Class
	curveClass     *kit.Class
	normalClass    *kit.Class
	histogramClass *kit.Class
)

// rampBehaviour is the color ramp band class.
type rampBehaviour struct{}

func (rampBehaviour) ClassName() string                                { return "ramp" }
func (rampBehaviour) Init(n *kit.Node)                                 { rampInit(n) }
func (rampBehaviour) Free(n *kit.Node)                                 { n.Ext = nil }
func (rampBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) { return rampMeasure(rd, n) }
func (rampBehaviour) Draw(rd *kit.Renderer, n *kit.Node)               { rampDraw(rd, n) }
func (rampBehaviour) Press(n *kit.Node, e *kit.InputEvent) int         { return rampPress(n, e) }
func (rampBehaviour) Drag(n *kit.Node, e *kit.InputEvent) int          { return rampDrag(n, e) }
func (rampBehaviour) Release(n *kit.Node, e *kit.InputEvent) int       { return rampRelease(n, e) }
func (rampBehaviour) Key(n *kit.Node, e *kit.InputEvent) int           { return rampKey(n, e) }
func (rampBehaviour) SetNum(n *kit.Node, key string, v float64) bool   { return rampSetNum(n, key, v) }
func (rampBehaviour) GetNum(n *kit.Node, key string) (float64, bool)   { return rampGetNum(n, key) }

// curveBehaviour is the curve mapping class.
type curveBehaviour struct{}

func (curveBehaviour) ClassName() string                                { return "curve" }
func (curveBehaviour) Init(n *kit.Node)                                 { curveInit(n) }
func (curveBehaviour) Free(n *kit.Node)                                 { n.Ext = nil }
func (curveBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) { return curveMeasure(rd, n) }
func (curveBehaviour) Draw(rd *kit.Renderer, n *kit.Node)               { curveDraw(rd, n) }
func (curveBehaviour) Press(n *kit.Node, e *kit.InputEvent) int         { return curvePress(n, e) }
func (curveBehaviour) Drag(n *kit.Node, e *kit.InputEvent) int          { return curveDrag(n, e) }
func (curveBehaviour) Release(n *kit.Node, e *kit.InputEvent) int       { return curveRelease(n, e) }
func (curveBehaviour) Key(n *kit.Node, e *kit.InputEvent) int           { return curveKey(n, e) }
func (curveBehaviour) SetNum(n *kit.Node, key string, v float64) bool   { return curveSetNum(n, key, v) }
func (curveBehaviour) GetNum(n *kit.Node, key string) (float64, bool)   { return curveGetNum(n, key) }

// normalBehaviour is the normal ball class.
type normalBehaviour struct{}

func (normalBehaviour) ClassName() string                                { return "normal" }
func (normalBehaviour) Init(n *kit.Node)                                 { normalInit(n) }
func (normalBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) { return normalMeasure(rd, n) }
func (normalBehaviour) Draw(rd *kit.Renderer, n *kit.Node)               { normalDraw(rd, n) }
func (normalBehaviour) Press(n *kit.Node, e *kit.InputEvent) int         { return normalAim(n, e) }
func (normalBehaviour) Drag(n *kit.Node, e *kit.InputEvent) int          { return normalAim(n, e) }

// histogramBehaviour is the histogram class.
type histogramBehaviour struct{}

func (histogramBehaviour) ClassName() string { return "histogram" }
func (histogramBehaviour) Init(n *kit.Node)  { histInit(n) }
func (histogramBehaviour) Free(n *kit.Node)  { histFree(n) }
func (histogramBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return histMeasure(rd, n)
}
func (histogramBehaviour) Draw(rd *kit.Renderer, n *kit.Node) { histDraw(rd, n) }

func init() {
	rampClass = kit.NewClass(rampBehaviour{}, kit.ClassMeta{
		A11yRole: kit.RoleGroup, Flags: kit.ClsInteractive | kit.ClsDrags,
		// half a stop marker: it overhangs the band at both ends
		Overhang: 0.28,
	})
	kit.RegisterClass(rampClass)
	curveClass = kit.NewClass(curveBehaviour{}, kit.ClassMeta{
		A11yRole: kit.RoleGroup, Flags: kit.ClsInteractive | kit.ClsDrags,
	})
	kit.RegisterClass(curveClass)
	normalClass = kit.NewClass(normalBehaviour{}, kit.ClassMeta{
		A11yRole: kit.RoleGroup, Flags: kit.ClsInteractive | kit.ClsDrags, Cursor: kit.CursorCrosshair,
		Caps: kit.CapSignedColor,
	})
	kit.RegisterClass(normalClass)
	histogramClass = kit.NewClass(histogramBehaviour{}, kit.ClassMeta{A11yRole: kit.RoleImage})
	kit.RegisterClass(histogramClass)
}
