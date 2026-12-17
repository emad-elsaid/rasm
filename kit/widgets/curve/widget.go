// SPDX-License-Identifier: GPL-3.0-or-later

// Package curve edits normalized curves in up to four channels.
package curve

import (
	"math"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/colorplot"
)

// Curve edits control points in up to four normalized channels.
type Curve struct {
	kit.Base

	data curveData
}

// New creates an identity mapping with one visible channel.
func New() *Curve {
	w := &Curve{data: curveData{nchannels: 1, selected: -1, drag: -1}}
	kit.InitBase(w)

	for c := range 4 {
		w.data.npts[c] = 2
		w.data.pts[c][1] = [2]float32{1, 1}
	}
	w.HeightUnits = 8

	return w
}

// WidgetInfo marks the curve as an interactive group with drag support.
func (*Curve) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "curve", A11yRole: kit.RoleGroup, Flags: kit.ClsInteractive | kit.ClsDrags}
}

const curveMaxPts = 64

type curveData struct {
	pts       [4][curveMaxPts][2]float32
	npts      [4]int
	nchannels int
	channel   int
	selected  int
	drag      int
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

// curveEval uses Fritsch-Carlson monotone tangents like Blender's auto-clamped handles.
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
	// draw_but_CURVE uses outline_sel for the grid and inner_sel for the curve.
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
	colorplot.Outline(rd, kit.NodeRect(n), wc.Outline)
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
			col := colorplot.Channels[idx]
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

// CurveSetChannel selects the active channel.
func CurveSetChannel(curve *Curve, channel int) {
	if curve != nil {
		curve.SetChannel(channel)
	}
}

// CurveSetChannelCount sets how many channels there are.
func CurveSetChannelCount(curve *Curve, count int) {
	if curve != nil {
		curve.SetChannelCount(count)
	}
}

// CurveRemoveSelected deletes the selected point.
func CurveRemoveSelected(curve *Curve) {
	if curve != nil {
		curve.RemoveSelected()
	}
}

// CurveChannel is the curve editor's active channel.
func CurveChannel(curve *Curve) int {
	if curve != nil {
		return curve.Channel()
	}

	return 0
}
