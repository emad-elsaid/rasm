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

// rampSorted is ramp_sorted: an insertion sort of the stop indices by
// position.
func rampSorted(d *rampData) [rampMax]int {
	var order [rampMax]int
	for i := range d.n {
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

	return order
}

func rampEval(d *rampData, t float32) [4]float32 {
	if d.n == 0 {
		return [4]float32{0, 0, 0, 1}
	}
	order := rampSorted(d)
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
			for k := range 4 {
				out[k] = d.col[a][k] + (d.col[b][k]-d.col[a][k])*f
			}

			return out
		}
	}

	return d.col[order[d.n-1]]
}

// RampEvaluate is BK_ramp_evaluate.
func RampEvaluate(n *Ramp, t float32) [4]float32 {
	return rampEval(&n.data, t)
}

// Destroy clears the stops and selection state.
func (n *Ramp) Destroy() {
	n.data = rampData{}
}

func rampChanged(n *Ramp) {
	n.Invalidate()
	kit.Emit(n, kit.EvChange, nil, float64(n.data.active), 0)
}

// rampAdd adds a stop at pos, interpolating its color; drag makes it
// the one the pointer drags. Nothing reads the ramp after the change
// event: its handler may free it.
func rampAdd(n *Ramp, pos float32, drag bool) {
	d := &n.data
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

func rampRemove(n *Ramp) {
	d := &n.data
	if d.n <= 1 {
		return
	}
	a := d.active
	copy(d.pos[a:], d.pos[a+1:d.n])
	copy(d.col[a:], d.col[a+1:d.n])
	d.n--
	order := rampSorted(d)
	d.active = order[0]
	rampChanged(n)
}

func bandH(rd *kit.Renderer) int {
	return kit.IRound(1.1 * float32(rd.Unit()))
}

func rampPosAt(n *Ramp, x int) float32 {
	return kit.ClampF(float32(x-n.X)/float32(max(1, n.W)), 0, 1)
}

// Press selects the nearest stop or inserts one on Ctrl-click.
func (n *Ramp) Press(e *kit.InputEvent) int {
	d := &n.data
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

// Drag moves the active stop, snapping to tenths with Ctrl.
func (n *Ramp) Drag(e *kit.InputEvent) int {
	d := &n.data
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

// Release ends stop dragging without changing the selection.
func (n *Ramp) Release(e *kit.InputEvent) int {
	n.data.drag = -1

	return 1
}

// Key removes the active stop on Delete or X unless Ctrl is held.
func (n *Ramp) Key(e *kit.InputEvent) int {
	if (kit.KeysymIs(e.Keysym, "Delete") || kit.KeysymIs(e.Keysym, "x")) && !kit.EvCtrl(e) {
		rampRemove(n)

		return 1
	}

	return 0
}

// Measure returns a six-unit width and rounded 1.6-unit height.
func (n *Ramp) Measure(rd *kit.Renderer) (int, int) {
	return 6 * rd.Unit(), kit.IRound(1.6 * float32(rd.Unit()))
}

// Draw paints the interpolated color band and stop handles.
func (n *Ramp) Draw(rd *kit.Renderer) {
	d := &n.data
	bh := bandH(rd)
	rd.Checker(float32(n.X), float32(n.Y), float32(n.W), float32(bh))
	// draw the band in thin vertical slices: exact for every interpolation
	const slice = 2
	for x := 0; x < n.W; x += slice {
		c0 := rampEval(d, (float32(x)+0.5)/float32(n.W))
		c1 := rampEval(d, min(float32(n.W), float32(x)+slice+0.5)/float32(n.W))
		if d.interp == interpConstant {
			c1 = c0
		}
		rd.R.Gradient(float32(n.X+x), float32(n.Y), float32(min(slice, n.W-x)),
			float32(bh), c0, c1, c1, c0)
	}
	outlineRectTheme(rd, kit.R(n.X, n.Y, n.W, bh), rd.Theme.Regular.Outline)
	uu := float32(rd.Unit())
	order := rampSorted(d)

	for k := range d.n {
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
		ts := 0.28 * uu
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

// SetInterpolation clamps the interpolation mode to the supported range.
func (n *Ramp) SetInterpolation(mode int) {
	n.Stale()
	n.data.interp = max(interpLinear, min(mode, interpConstant))
	n.Invalidate()
}

// Interpolation returns the current interpolation mode.
func (n *Ramp) Interpolation() int {
	return n.data.interp
}

// SetActive selects a stop by storage index, clamping to the available stops.
func (n *Ramp) SetActive(i int) {
	n.Stale()
	n.data.active = max(0, min(i, n.data.n-1))
	n.Invalidate()
}

// Active returns the active stop index, or zero for an empty ramp.
func (n *Ramp) Active() int {
	return n.data.active
}

// Count returns the number of stops.
func (n *Ramp) Count() int {
	return n.data.n
}

// SetActivePos moves the active stop within [0, 1] if the ramp has stops.
func (n *Ramp) SetActivePos(pos float64) {
	n.Stale()
	d := &n.data
	if d.n == 0 {
		return
	}
	d.pos[d.active] = kit.ClampF(float32(pos), 0, 1)
	n.Invalidate()
}

// AddStopAt inserts and selects a stop with the interpolated color unless full.
func (n *Ramp) AddStopAt(pos float64) {
	n.Stale()
	rampAdd(n, float32(pos), false)
}

// RemoveActive deletes the active stop unless it is the last one.
func (n *Ramp) RemoveActive() {
	n.Stale()
	rampRemove(n)
}

func rampColorSet(n *Ramp, c [4]float32) bool {
	d := &n.data
	if d.n == 0 {
		return false
	}
	d.col[d.active] = c
	n.Invalidate()

	return true
}

// RampCount is BK_ramp_count.
func RampCount(n *Ramp) int {
	return n.Count()
}

// RampGet is BK_ramp_get.
func RampGet(n *Ramp, i int) (float32, [4]float32, bool) {
	d := &n.data
	if i < 0 || i >= d.n {
		return 0, [4]float32{}, false
	}

	return d.pos[i], d.col[i], true
}

// RampSet is BK_ramp_set.
func RampSet(n *Ramp, pos []float32, rgba [][4]float32, count int) {
	d := &n.data
	count = min(count, len(pos))
	count = min(count, len(rgba))

	d.n = max(0, min(count, rampMax))
	for i := range d.n {
		d.pos[i] = kit.ClampF(pos[i], 0, 1)
		d.col[i] = rgba[i]
	}
	d.active = 0
	n.Invalidate()
}

// RampActive is BK_ramp_active.
func RampActive(n *Ramp) int {
	return n.Active()
}

// RampSetActiveColor is BK_ramp_set_active_color.
func RampSetActiveColor(n *Ramp, rgba [4]float32) {
	rampColorSet(n, rgba)
}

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

var channelColors = [4][4]float32{
	{0.9, 0.9, 0.9, 1}, {0.95, 0.35, 0.35, 1}, {0.4, 0.85, 0.4, 1}, {0.45, 0.55, 1, 1},
}

// curveSort is curve_sorted: sort the scratch points by x.
func curveSort(out [][2]float32) {
	for i := 1; i < len(out); i++ {
		p := out[i]

		j := i - 1
		for j >= 0 && out[j][0] > p[0] {
			out[j+1] = out[j]
			j--
		}
		out[j+1] = p
	}
}

// curveEval is curve_eval: Fritsch-Carlson monotone tangents, like
// Blender's auto-clamped handles.
func curveEval(d *curveData, ch int, x float32) float32 {
	var p [curveMaxPts][2]float32
	n := copy(p[:], d.pts[ch][:d.npts[ch]])
	curveSort(p[:n])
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

// Destroy clears all channels and control points.
func (n *Curve) Destroy() {
	n.data = curveData{}
}

func curveToPx(n *Curve, x, y float32) (sx, sy float32) {
	return float32(n.X) + x*float32(n.W), float32(n.Y) + (1-y)*float32(n.H)
}

func curveChanged(n *Curve) {
	n.Invalidate()
	kit.Emit(n, kit.EvChange, nil, float64(n.data.channel), 0)
}

// Press selects a nearby point or adds one on the curve or with Ctrl.
func (n *Curve) Press(e *kit.InputEvent) int {
	d := &n.data
	ch := d.channel
	near := -1

	best := 0.45 * float32(kit.RendererOf(n).Unit())
	for i := range d.npts[ch] {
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
		onCurve := kit.FAbs(cy-float32(e.Y)) < 0.5*float32(kit.RendererOf(n).Unit())
		if (onCurve || kit.EvCtrl(e)) && d.npts[ch] < curveMaxPts {
			// click the curve (or kit.Ctrl+click anywhere) adds a point
			y := fy
			if onCurve {
				y = curveEval(d, ch, fx) // before the new point joins the curve
			}
			near = d.npts[ch]
			d.npts[ch]++
			d.pts[ch][near] = [2]float32{fx, y}
			curveChanged(n)
		}
	}
	d.selected = near
	d.drag = near
	n.Invalidate()

	return 1
}

// Drag moves a point within the unit square, snapping to eighths with Ctrl.
func (n *Curve) Drag(e *kit.InputEvent) int {
	d := &n.data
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

// Release ends point dragging without clearing the selection.
func (n *Curve) Release(e *kit.InputEvent) int {
	n.data.drag = -1

	return 1
}

func removeCurvePoint(n *Curve) {
	d := &n.data
	ch, s := d.channel, d.selected
	if s >= 0 && d.npts[ch] > 2 {
		copy(d.pts[ch][s:], d.pts[ch][s+1:d.npts[ch]])
		d.npts[ch]--
		d.selected = -1
		curveChanged(n)
	}
}

// Key removes the selected point on Delete or X while retaining at least two points.
func (n *Curve) Key(e *kit.InputEvent) int {
	if (kit.KeysymIs(e.Keysym, "Delete") || kit.KeysymIs(e.Keysym, "x")) && !kit.EvCtrl(e) {
		removeCurvePoint(n)

		return 1
	}

	return 0
}

// Measure returns a six-unit width and the configured height in pixels.
func (n *Curve) Measure(rd *kit.Renderer) (int, int) {
	return 6 * rd.Unit(), int(n.HeightUnits * float32(rd.Unit()))
}

// Draw plots dimmed channels behind the active curve and its handles.
func (n *Curve) Draw(rd *kit.Renderer) {
	// draw_but_CURVE: backdrop in inner, grid every 0.25 in
	// outline_sel, the curve filled in item and stroked in inner_sel.
	d := &n.data
	wc := &rd.Theme.Curve
	back := kit.RGBA(wc.Inner)
	rd.FillF(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), back)
	rd.ClipPush(n.X, n.Y, n.W, n.H)

	for k := range 5 {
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

	drawCurveChannels(rd, n)
	ch := d.channel
	// point_size = max(2 * pixelsize, min(6 * UI_SCALE_FAC, 20))
	pointSize := max(2*rd.Px(), min(6*rd.Scale(), 20))
	pt := kit.RGBA(wc.Text)
	ptSel := kit.RGBA(wc.TextSel)
	pt[3] = 1
	ptSel[3] = 1

	for i := range d.npts[ch] {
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
	outlineRectTheme(rd, kit.NodeRect(n), wc.Outline)
}

func drawCurveChannels(rd *kit.Renderer, n *Curve) {
	d := &n.data
	wc := &rd.Theme.Curve

	for pass := range 2 {
		for ch := range d.nchannels {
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
}

// SetChannelCount limits the number of channels to one through four.
func (n *Curve) SetChannelCount(count int) {
	n.Stale()
	n.data.nchannels = max(1, min(count, len(n.data.pts)))
	n.Invalidate()
}

// SetChannel selects an available channel and clears the point selection.
func (n *Curve) SetChannel(channel int) {
	n.Stale()
	n.data.channel = max(0, min(channel, n.data.nchannels-1))
	n.data.selected = -1
	n.Invalidate()
}

// Channel returns the active channel index.
func (n *Curve) Channel() int {
	return n.data.channel
}

// Selected returns the selected point index, or -1 if none is selected.
func (n *Curve) Selected() int {
	return n.data.selected
}

// RemoveSelected deletes the selected point while retaining at least two points.
func (n *Curve) RemoveSelected() {
	n.Stale()
	removeCurvePoint(n)
}

// CurveCount is BK_curve_count.
func CurveCount(n *Curve, ch int) int {
	return n.data.npts[max(0, min(ch, 3))]
}

// CurveGet is BK_curve_get.
func CurveGet(n *Curve, ch, i int) ([2]float32, bool) {
	d := &n.data
	ch = max(0, min(ch, 3))
	if i < 0 || i >= d.npts[ch] {
		return [2]float32{}, false
	}

	return d.pts[ch][i], true
}

// CurveSet is BK_curve_set.
func CurveSet(n *Curve, ch int, xy [][2]float32, count int) {
	d := &n.data
	ch = max(0, min(ch, 3))
	d.npts[ch] = max(0, min(count, curveMaxPts, len(xy)))
	copy(d.pts[ch][:d.npts[ch]], xy)
	d.selected = -1
	n.Invalidate()
}

// CurveEvaluate is BK_curve_evaluate.
func CurveEvaluate(n *Curve, ch int, x float32) float32 {
	return curveEval(&n.data, max(0, min(ch, 3)), x)
}

// -- normal ball --------------------------------------------------------

// Measure requests a square with sides of HeightUnits renderer units.
func (n *Normal) Measure(rd *kit.Renderer) (int, int) {
	s := int(n.HeightUnits * float32(rd.Unit()))

	return s, s
}

func normalGeom(n *Normal) (cx, cy, r float32) {
	r = float32(min(n.W, n.H))*0.5 - 2
	cx = float32(n.X) + float32(n.W)*0.5
	cy = float32(n.Y) + float32(n.H)*0.5

	return cx, cy, r
}

func normalAim(n *Normal, e *kit.InputEvent) int {
	cx, cy, r := normalGeom(n)
	nx := (float32(e.X) - cx) / r
	ny := -(float32(e.Y) - cy) / r
	d := float32(math.Hypot(float64(nx), float64(ny)))
	if d > 1 {
		nx /= d
		ny /= d
	}
	n.Color = [4]float32{nx, ny, float32(math.Sqrt(float64(max(0, 1-nx*nx-ny*ny)))), 1}
	n.Invalidate()
	kit.Emit(n, kit.EvChange, nil, 0, 0)

	return 1
}

// Draw shades a sphere using the current normal.
func (n *Normal) Draw(rd *kit.Renderer) {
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

// Destroy releases the bin data and clears the channel count.
func (n *Histogram) Destroy() {
	n.data = histData{}
}

// HistogramSet is BK_histogram_set.
func HistogramSet(n *Histogram, bins []float32, count, channels int) {
	h := &n.data
	channels = max(1, min(channels, 3))
	size := max(1, count*channels)
	h.bins = make([]float32, size)
	copy(h.bins, bins)
	h.n = count
	h.channels = channels
	n.Invalidate()
}

// Measure returns a six-unit width and the configured height in pixels.
func (n *Histogram) Measure(rd *kit.Renderer) (int, int) {
	return 6 * rd.Unit(), int(n.HeightUnits * float32(rd.Unit()))
}

// Draw plots the channel bins over a quarter-interval grid.
func (n *Histogram) Draw(rd *kit.Renderer) {
	h := &n.data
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
		for ch := range h.channels {
			var col [4]float32
			if h.channels == 3 {
				col = channelColors[ch+1]
			} else {
				col = channelColors[0]
			}

			pts[0] = [2]float32{float32(n.X), float32(n.Y + n.H)}
			for i := range h.n {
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
	rd.OutlineRect(&n.Base)
}

// outlineRectTheme is outline_rect with an explicit outline color.
func outlineRectTheme(rd *kit.Renderer, r kit.Rect, c [4]uint8) {
	wb := gpu.WidgetBase{
		Rect:      [4]float32{float32(r.Xmin), float32(r.Ymin), float32(r.W()), float32(r.H())},
		Corners:   kit.CnrAll,
		Outline:   kit.RGBA(c),
		Pixelsize: 1,
	}
	rd.R.WidgetBase(&wb)
}

// -- widget types -------------------------------------------------------

// Ramp edits an interpolated gradient with draggable color stops.
type Ramp struct {
	kit.Base

	data rampData
}

// Curve edits control points in up to four normalized channels.
type Curve struct {
	kit.Base

	data curveData
}

// Normal maps a point on a disk to a unit vector with nonnegative Z.
type Normal struct {
	kit.Base
	kit.LabelText
	kit.ColorField
}

// Press sets the vector from the pointer, clamping to the rim.
func (w *Normal) Press(e *kit.InputEvent) int {
	return normalAim(w, e)
}

// Drag updates the vector and emits a change at each position.
func (w *Normal) Drag(e *kit.InputEvent) int {
	return normalAim(w, e)
}

// Histogram displays one to three channels of sampled bins.
type Histogram struct {
	kit.Base

	data histData
}

// WidgetInfo reserves overhang for the draggable stop handles.
func (*Ramp) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "ramp", A11yRole: kit.RoleGroup, Flags: kit.ClsInteractive | kit.ClsDrags, Overhang: 0.28}
}

// WidgetInfo marks the curve as an interactive group with drag support.
func (*Curve) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "curve", A11yRole: kit.RoleGroup, Flags: kit.ClsInteractive | kit.ClsDrags}
}

// WidgetInfo requests a crosshair and unclamped dragging for the normal disk.
func (*Normal) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:     "normal",
		A11yRole: kit.RoleGroup,
		Flags:    kit.ClsInteractive | kit.ClsDrags | kit.ClsUnclamped,
		Cursor:   kit.CursorCrosshair,
	}
}

// WidgetInfo exposes the plot as a noninteractive image.
func (*Histogram) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "histogram", A11yRole: kit.RoleImage}
}
