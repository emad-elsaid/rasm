// The meter: a progress bar with HTML's low/high/optimum gauge
// (the Blender look; the HTML look waits for its style).
// Faithful port of kit_widgets.c's meter class.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package meter

import "github.com/emad-elsaid/bui-go/kit"

type meterData struct {
	low, high, optimum float64
	has                uint // 1 low, 2 high, 4 optimum
}

func meterOf(n *kit.Node) *meterData {
	if m, ok := n.Ext.(*meterData); ok {
		return m
	}
	m := &meterData{}
	n.Ext = m
	return m
}

func meterInit(n *kit.Node) {
	n.Vmin, n.Vmax = 0, 1
	n.Flags |= kit.NFHasMin | kit.NFHasMax
	n.Ext = &meterData{}
}

// MeterSetNum is meter_set_num.
func MeterSetNum(n *kit.Node, key string, v float64) bool {
	m := meterOf(n)
	switch key {
	case "low":
		m.low, m.has = v, m.has|1
	case "high":
		m.high, m.has = v, m.has|2
	case "optimum":
		m.optimum, m.has = v, m.has|4
	default:
		return false
	}
	kit.Invalidate(n)
	return true
}

// MeterGetNum is meter_get_num: the clamped low/high/optimum.
func MeterGetNum(n *kit.Node, key string) (float64, bool) {
	m := meterOf(n)
	lo := n.Vmin
	hi := fmaxFloat(n.Vmin, n.Vmax)
	low := lo
	if m.has&1 != 0 {
		low = kit.ClampD(m.low, lo, hi)
	}
	high := hi
	if m.has&2 != 0 {
		high = kit.ClampD(m.high, low, hi)
	}
	switch key {
	case "low":
		return low, true
	case "high":
		return high, true
	case "optimum":
		if m.has&4 != 0 {
			return kit.ClampD(m.optimum, lo, hi), true
		}
		return (lo + hi) * 0.5, true
	}
	return 0, false
}

// meterRegion is meter_region: 0 optimum, 1 suboptimum, 2 less good.
func meterRegion(n *kit.Node) int {
	low, _ := MeterGetNum(n, "low")
	high, _ := MeterGetNum(n, "high")
	opt, _ := MeterGetNum(n, "optimum")
	v := kit.ClampD(n.Value, n.Vmin, fmaxFloat(n.Vmin, n.Vmax))
	if opt < low { // the low region is optimal
		if v <= low {
			return 0
		}
		if v <= high {
			return 1
		}
		return 2
	}
	if opt > high { // the high region is optimal
		if v >= high {
			return 0
		}
		if v >= low {
			return 1
		}
		return 2
	}
	if v >= low && v <= high { // the middle is optimal
		return 0
	}
	return 1
}

func meterDraw(rd *kit.Renderer, n *kit.Node) {
	// Blender look: a progress bar of the value
	r := kit.R(n.X, n.Y, n.W, n.H)
	st := 0
	if !n.Enabled() {
		st = kit.STDisabled
	}
	var w kit.WCol
	kit.WidgetState(&w, &rd.Theme.Progress, st)
	span := n.Vmax - n.Vmin
	f := float32(0)
	if span > 0 {
		f = float32(kit.ClampD((n.Value-n.Vmin)/span, 0, 1))
	}
	rd.WidgetProgress(&w, r, n.Corners, f)
}

func fmaxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// meterBehaviour is the meter class.
type meterBehaviour struct{}

func (meterBehaviour) ClassName() string { return "meter" }
func (meterBehaviour) Init(n *kit.Node)  { meterInit(n) }
func (meterBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return 6 * kit.Unit(), kit.Unit() // the progress bar's natural size
}
func (meterBehaviour) Draw(rd *kit.Renderer, n *kit.Node) { meterDraw(rd, n) }
func (meterBehaviour) SetNum(n *kit.Node, key string, v float64) bool {
	return MeterSetNum(n, key, v)
}
func (meterBehaviour) GetNum(n *kit.Node, key string) (float64, bool) {
	return MeterGetNum(n, key)
}

func init() {
	kit.RegisterClass(kit.NewClass(meterBehaviour{}, kit.ClassMeta{Name: "meter", A11yRole: kit.RoleMeter}))
}
