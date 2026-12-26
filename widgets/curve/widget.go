// SPDX-License-Identifier: GPL-3.0-or-later

// Package curve edits normalized curves in up to four channels.
package curve

import (
	"cmp"
	"image"
	"math"
	"slices"
	"sort"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/histogram"
)

// Curve edits control points in up to four normalized channels.
type Curve struct {
	rasm.Base

	data curveData
}

// New creates an identity mapping with one visible channel.
func New() *Curve {
	w := &Curve{data: curveData{nchannels: 1, selected: -1, drag: -1}}
	rasm.InitBase(w)

	for c := range 4 {
		w.data.pts[c] = [][2]float32{{0, 0}, {1, 1}}
	}

	w.HeightUnits = 8

	return w
}

// WidgetInfo marks the curve as an interactive group with drag support.
func (*Curve) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "curve", A11yRole: a11y.RoleGroup, Flags: rasm.ClsInteractive | rasm.ClsDrags}
}

type curveData struct {
	pts       [4][][2]float32
	nchannels int
	channel   int
	selected  int
	drag      int
}

type spline struct {
	points   [][2]float32
	tangents []float32
}

// newSpline uses Fritsch-Carlson tangents to preserve monotonicity.
func newSpline(points [][2]float32) spline {
	n := len(points)
	if n < 2 {
		return spline{points: points}
	}

	p := slices.Clone(points)
	slices.SortStableFunc(p, func(a, b [2]float32) int {
		return cmp.Compare(a[0], b[0])
	})

	dd, m := make([]float32, n-1), make([]float32, n)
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

	return spline{points: p, tangents: m}
}

func (s spline) eval(x float32) float32 {
	p, m := s.points, s.tangents
	n := len(p)

	if n == 0 {
		return x
	}

	if x <= p[0][0] {
		return p[0][1]
	}

	if x >= p[n-1][0] || n < 2 {
		return p[n-1][1]
	}

	j := sort.Search(n, func(i int) bool {
		return x <= p[i][0]
	})
	if j == n {
		return p[n-1][1]
	}

	i := j - 1
	h := max(1e-9, p[j][0]-p[i][0])
	t := (x - p[i][0]) / h
	t2 := t * t
	t3 := t2 * t

	return (2*t3-3*t2+1)*p[i][1] + (t3-2*t2+t)*h*m[i] +
		(-2*t3+3*t2)*p[j][1] + (t3-t2)*h*m[j]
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
	rasm.Emit(n, rasm.EvChange, nil, float64(n.data.channel), 0)
}

// Press selects a nearby point or adds one on the curve or with Ctrl.
func (n *Curve) Press(e *input.Event) int {
	d := &n.data
	ch := d.channel
	near := -1

	best := 0.45 * float32(rasm.RendererOf(n).Unit())
	for i := range d.pts[ch] {
		sx, sy := curveToPx(n, d.pts[ch][i][0], d.pts[ch][i][1])
		dist := float32(math.Hypot(float64(sx-float32(e.X)), float64(sy-float32(e.Y))))

		if dist < best {
			near = i
			best = dist
		}
	}

	if near < 0 {
		fx := scalar.Clamp(float32(e.X-n.X)/float32(max(1, n.W)), 0, 1)
		fy := scalar.Clamp(1-float32(e.Y-n.Y)/float32(max(1, n.H)), 0, 1)
		value := Evaluate(n, ch, fx)
		_, cy := curveToPx(n, fx, value)
		onCurve := scalar.FAbs(cy-float32(e.Y)) < 0.5*float32(rasm.RendererOf(n).Unit())

		if onCurve || e.Ctrl() {
			if onCurve {
				fy = value
			}

			near = len(d.pts[ch])
			d.pts[ch] = append(d.pts[ch], [2]float32{fx, fy})
			d.selected = near
			d.drag = near

			curveChanged(n)

			return 1
		}
	}

	d.selected = near
	d.drag = near

	n.Invalidate()

	return 1
}

// Drag moves a point within the unit square, snapping to eighths with Ctrl.
func (n *Curve) Drag(e *input.Event) int {
	d := &n.data
	if d.drag < 0 || d.drag >= len(d.pts[d.channel]) {
		return 0
	}

	fx := scalar.Clamp(float32(e.X-n.X)/float32(max(1, n.W)), 0, 1)
	fy := scalar.Clamp(1-float32(e.Y-n.Y)/float32(max(1, n.H)), 0, 1)

	if e.Ctrl() { // snap to the grid
		fx = scalar.FloorF(fx*8+0.5) / 8
		fy = scalar.FloorF(fy*8+0.5) / 8
	}

	d.pts[d.channel][d.drag][0] = fx
	d.pts[d.channel][d.drag][1] = fy

	curveChanged(n)

	return 1
}

// Release ends point dragging without clearing the selection.
func (n *Curve) Release(e *input.Event) int {
	n.data.drag = -1

	return 1
}

func removeCurvePoint(n *Curve) {
	d := &n.data
	ch, s := d.channel, d.selected

	if s >= 0 && len(d.pts[ch]) > 2 {
		d.pts[ch] = slices.Delete(d.pts[ch], s, s+1)
		d.selected = -1
		d.drag = -1

		curveChanged(n)
	}
}

// Key removes the selected point on Delete or X while retaining at least two points.
func (n *Curve) Key(e *input.Event) int {
	if (input.KeysymIs(e.Keysym, "Delete") || input.KeysymIs(e.Keysym, "x")) && !e.Ctrl() {
		removeCurvePoint(n)

		return 1
	}

	return 0
}

// Measure returns a six-unit width and the configured height in pixels.
func (n *Curve) Measure(rd *rasm.Renderer) (float32, float32) {
	return 6 * rd.LayoutUnit(), n.HeightUnits * rd.LayoutUnit()
}

// Draw plots dimmed channels behind the active curve and its handles.
func (n *Curve) Draw(rd *rasm.Renderer) {
	d := &n.data
	wc := &rd.Theme.Curve
	back := colors.RGBA(wc.Inner)
	rd.FillF(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), back)
	rd.ClipPush(n.X, n.Y, n.W, n.H)

	drawCurveGrid(rd, n)

	const steps = 96

	active := newSpline(d.pts[d.channel])

	var poly [steps + 3][2]float32

	for i := 0; i <= steps; i++ {
		x := float32(i) / steps

		poly[i][0], poly[i][1] = curveToPx(n, x, active.eval(x))
	}

	poly[steps+1] = [2]float32{float32(n.X + n.W), float32(n.Y + n.H)}
	poly[steps+2] = [2]float32{float32(n.X), float32(n.Y + n.H)}
	rd.R.Polygon(poly[:], colors.RGBA(wc.Item))

	drawCurveChannels(rd, n, active)

	ch := d.channel
	pointSize := max(2*rd.Px(), min(6*rd.Scale(), 20))
	pt := colors.RGBA(wc.Text)
	ptSel := colors.RGBA(wc.TextSel)

	pt[3] = 1
	ptSel[3] = 1

	for i := range d.pts[ch] {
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
	Outline(rd, rasm.NodeRect(n), wc.Outline)
}

func drawCurveGrid(rd *rasm.Renderer, n *Curve) {
	for k := range 5 {
		g := colors.RGBA(rd.Theme.Curve.OutlineSel)
		if k%4 == 0 {
			g[3] = 92.0 / 255
		} else {
			g[3] = 64.0 / 255
		}

		rd.FillF(scalar.FloorF(float32(n.X)+float32(n.W-1)*float32(k)/4+0.5),
			float32(n.Y), 1, float32(n.H), g)
		rd.FillF(float32(n.X),
			scalar.FloorF(float32(n.Y)+float32(n.H-1)*float32(k)/4+0.5),
			float32(n.W), 1, g)
	}
}

func drawCurveChannels(rd *rasm.Renderer, n *Curve, active spline) {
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

			col := histogram.Channel(idx)
			line := active

			if !current {
				col[3] = 0.25
				line = newSpline(d.pts[ch])
			} else {
				col = colors.RGBA(wc.InnerSel)
			}

			px, py := curveToPx(n, 0, line.eval(0))

			const lineSteps = 96

			for i := 1; i <= lineSteps; i++ {
				x := float32(i) / lineSteps
				sx, sy := curveToPx(n, x, line.eval(x))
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
	n.data.drag = -1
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

// Count returns the number of control points in channel ch.
func Count(n *Curve, ch int) int {
	return len(n.data.pts[max(0, min(ch, 3))])
}

// Get returns a control point and reports whether it exists.
func Get(n *Curve, ch, i int) ([2]float32, bool) {
	d := &n.data

	ch = max(0, min(ch, 3))

	if i < 0 || i >= len(d.pts[ch]) {
		return [2]float32{}, false
	}

	return d.pts[ch][i], true
}

// Set replaces the control points in channel ch.
func Set(n *Curve, ch int, xy [][2]float32, count int) {
	d := &n.data

	ch = max(0, min(ch, 3))
	count = max(0, min(count, len(xy)))
	d.pts[ch] = slices.Clone(xy[:count])
	d.selected = -1

	if ch == d.channel {
		d.drag = -1
	}

	n.Invalidate()
}

// Evaluate samples channel ch at x.
func Evaluate(n *Curve, ch int, x float32) float32 {
	return newSpline(n.data.pts[max(0, min(ch, 3))]).eval(x)
}

// SetChannel selects the active channel.
func SetChannel(curve *Curve, channel int) {
	if curve != nil {
		curve.SetChannel(channel)
	}
}

// SetChannelCount sets how many channels there are.
func SetChannelCount(curve *Curve, count int) {
	if curve != nil {
		curve.SetChannelCount(count)
	}
}

// RemoveSelected deletes the selected point.
func RemoveSelected(curve *Curve) {
	if curve != nil {
		curve.RemoveSelected()
	}
}

// Channel is the curve editor's active channel.
func Channel(curve *Curve) int {
	if curve != nil {
		return curve.Channel()
	}

	return 0
}

// Outline draws a rectangle border in the supplied color.
func Outline(rd *rasm.Renderer, r image.Rectangle, c [4]uint8) {
	wb := gpu.WidgetBase{
		Rect:      [4]float32{float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy())},
		Corners:   rasm.CnrAll,
		Outline:   colors.RGBA(c),
		Pixelsize: 1,
	}
	rd.R.WidgetBase(&wb)
}
