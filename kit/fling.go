// Touch scrolling physics: Android's VelocityTracker (least squares
// quadratic over the last 100 ms) and OverScroller's spline fling.
// Faithful port of upstream kit/intern/kit_fling.c.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"math"
	"sync"
)

const (
	vtHorizonMS                   = 100.0 // VelocityTracker.HORIZON
	vtAssumePointerStopMS         = 40.0  // ASSUME_POINTER_STOPPED_TIME
	minimumFlingDP        float32 = 50.0  // ViewConfiguration MINIMUM_FLING_VELOCITY
	maximumFlingDP        float32 = 8000.0
	scrollFriction        float32 = 0.015
	flingInflexion        float32 = 0.35
	flingStartTension             = 0.5
	flingEndTension               = 1.0
	flingP1                       = flingStartTension * flingInflexion
	flingP2                       = 1.0 - flingEndTension*(1.0-flingInflexion)
	flingSamples                  = 100
)

// maxVTHistory is BK_VT_HISTORY.
const maxVTHistory = 20

// velocityTracker is BKVelocityTracker.
type velocityTracker struct {
	T     [maxVTHistory]float64
	X, Y  [maxVTHistory]float32
	Count int
}

func vtClear(vt *velocityTracker) { vt.Count = 0 }

// vtAdd is bk_vt_add: a touch at (x, y) px at tMS, oldest dropped.
func vtAdd(vt *velocityTracker, tMS float64, x, y float32) {
	if vt.Count == maxVTHistory {
		copy(vt.T[:], vt.T[1:])
		copy(vt.X[:], vt.X[1:])
		copy(vt.Y[:], vt.Y[1:])
		vt.Count--
	}
	i := vt.Count
	vt.Count++
	vt.T[i] = tMS
	vt.X[i] = x
	vt.Y[i] = y
}

// vtSlope is the C's slope(): the slope at the newest touch of the
// quadratic through the touches not older than the horizon.
func vtSlope(vt *velocityTracker, pos *[maxVTHistory]float32, first int) (float32, bool) {
	n := vt.Count - first
	if n < 2 {
		return 0, false
	}
	newest := vt.T[vt.Count-1]
	var sxi, sxi2, sxiyi, syi, sxi3, sxi2yi, sxi4 float32
	for i := first; i < vt.Count; i++ {
		xi := float32((vt.T[i] - newest) * 0.001) // <= 0
		yi := pos[i]
		xi2 := xi * xi
		sxi += xi
		sxi2 += xi2
		sxiyi += xi * yi
		syi += yi
		sxi3 += xi2 * xi
		sxi2yi += xi2 * yi
		sxi4 += xi2 * xi2
	}
	count := float32(n)
	sxx := sxi2 - sxi*sxi/count
	sxy := sxiyi - sxi*syi/count
	if n == 2 { // degree = size - 1
		if sxx == 0 {
			return 0, false
		}
		return sxy / sxx, true
	}
	sxx2 := sxi3 - sxi*sxi2/count
	sx2y := sxi2yi - sxi2*syi/count
	sx2x2 := sxi4 - sxi2*sxi2/count
	denominator := sxx*sx2x2 - sxx2*sxx2
	if denominator == 0 {
		return 0, false
	}
	return (sxy*sx2x2 - sx2y*sxx2) / denominator, true
}

// vtVelocity is bk_vt_velocity: the velocity at nowMS in px/s.
func vtVelocity(vt *velocityTracker, nowMS float64) (vx, vy float32, ok bool) {
	if vt.Count < 2 || nowMS-vt.T[vt.Count-1] > vtAssumePointerStopMS {
		return 0, 0, false
	}
	first := vt.Count - 1 // the oldest touch within the horizon
	for first > 0 && vt.T[vt.Count-1]-vt.T[first-1] <= vtHorizonMS {
		first--
	}
	var okX bool
	vx, okX = vtSlope(vt, &vt.X, first)
	if !okX {
		return 0, 0, false
	}
	vy, okY := vtSlope(vt, &vt.Y, first)
	return vx, vy, okY
}

// fling is BKFling: one axis of the spline scroller.
type fling struct {
	DistancePx float32 // signed: the whole distance, reached at DurationMS
	DurationMS float32
}

var (
	splinePosition [flingSamples + 1]float32
	splineOnce     sync.Once
)

// splineInit is the C's static initializer: SPLINE_POSITION by bisection.
func splineInit() {
	xMin := float32(0)
	for i := 0; i < flingSamples; i++ {
		alpha := float32(i) / flingSamples
		xMax := float32(1)
		var x, coef float32
		for {
			x = xMin + (xMax-xMin)/2
			coef = 3 * x * (1 - x)
			tx := coef*((1-x)*flingP1+x*flingP2) + x*x*x
			if absFloat(tx-alpha) < 1e-5 {
				break
			}
			if tx > alpha {
				xMax = x
			} else {
				xMin = x
			}
		}
		splinePosition[i] = coef*((1-x)*flingStartTension+x) + x*x*x
	}
	splinePosition[flingSamples] = 1
}

func absFloat(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// flingStart is bk_fling_start: false when the velocity is no fling.
func flingStart(f *fling, velocity, density float32) bool {
	minv, maxv := minimumFlingDP*density, maximumFlingDP*density
	v := absFloat(velocity)
	if v < minv {
		return false
	}
	v = fminf(v, maxv)
	// mPhysicalCoeff: g * inches per metre * ppi * 0.84
	ppi := float64(density) * 160.0
	coeff := 9.80665 * 39.37 * ppi * 0.84
	decelerationRate := math.Log(0.78) / math.Log(0.9)
	l := math.Log(float64(flingInflexion) * float64(v) / (float64(scrollFriction) * coeff))
	decelMinusOne := decelerationRate - 1.0
	f.DistancePx = float32(float64(scrollFriction) * coeff * math.Exp(decelerationRate/decelMinusOne*l))
	f.DurationMS = float32(1000.0 * math.Exp(l/decelMinusOne))
	if velocity < 0 {
		f.DistancePx = -f.DistancePx
	}
	return f.DurationMS > 0
}

// flingAt is bk_fling_at: the distance covered elapsedMS after the start.
func flingAt(f *fling, elapsedMS float64) (float32, bool) {
	splineOnce.Do(splineInit)
	t := float32(elapsedMS / float64(f.DurationMS))
	done := t >= 1
	if t <= 0 {
		return 0, done
	}
	if done {
		return f.DistancePx, true
	}
	index := int(flingSamples * t)
	tInf := float32(index) / flingSamples
	tSup := float32(index+1) / flingSamples
	dInf := splinePosition[index]
	dSup := splinePosition[index+1]
	velocityCoef := (dSup - dInf) / (tSup - tInf)
	return (dInf + (t-tInf)*velocityCoef) * f.DistancePx, false
}
