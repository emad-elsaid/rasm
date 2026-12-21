// Touch scrolling uses a least-squares fit over 100 ms followed by a spline fling.

// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"math"
	"sync"
	"time"
)

const (
	vtHorizon                   = 100 * time.Millisecond
	vtAssumePointerStop         = 40 * time.Millisecond
	minimumFlingDP      float32 = 50.0
	maximumFlingDP      float32 = 8000.0
	scrollFriction      float32 = 0.015
	flingInflexion      float32 = 0.35
	flingStartTension           = 0.5
	flingEndTension             = 1.0
	flingP1                     = flingStartTension * flingInflexion
	flingP2                     = 1.0 - flingEndTension*(1.0-flingInflexion)
	flingSamples                = 100
)

// velocityTracker retains recent touch samples for velocity estimation.
type velocityTracker struct {
	T    []time.Duration
	X, Y []float32
}

func vtClear(vt *velocityTracker) {
	vt.T = vt.T[:0]
	vt.X = vt.X[:0]
	vt.Y = vt.Y[:0]
}

// vtAdd keeps distinct sample times within the velocity estimation horizon.
func vtAdd(vt *velocityTracker, at time.Duration, x, y float32) {
	if last := len(vt.T) - 1; last >= 0 {
		if at == vt.T[last] {
			vt.X[last], vt.Y[last] = x, y

			return
		}

		if at < vt.T[last] {
			vtClear(vt)
		}
	}

	first := 0
	for first < len(vt.T) && at-vt.T[first] > vtHorizon {
		first++
	}

	if first > 0 {
		vt.T = vt.T[:copy(vt.T, vt.T[first:])]
		vt.X = vt.X[:copy(vt.X, vt.X[first:])]
		vt.Y = vt.Y[:copy(vt.Y, vt.Y[first:])]
	}

	vt.T = append(vt.T, at)
	vt.X = append(vt.X, x)
	vt.Y = append(vt.Y, y)
}

// Estimate the newest slope by fitting a quadratic to recent samples or a line to two samples.
func vtSlope(vt *velocityTracker, pos []float32) (float32, bool) {
	n := len(vt.T)
	if n < 2 {
		return 0, false
	}

	newest := vt.T[n-1]

	var sxi, sxi2, sxiyi, syi, sxi3, sxi2yi, sxi4 float32

	for i := range vt.T {
		xi := float32((vt.T[i] - newest).Seconds()) // <= 0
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

// vtVelocity returns the velocity at now in pixels per second.
func vtVelocity(vt *velocityTracker, now time.Duration) (vx, vy float32, ok bool) {
	if len(vt.T) < 2 || now-vt.T[len(vt.T)-1] > vtAssumePointerStop {
		return 0, 0, false
	}

	var okX bool

	vx, okX = vtSlope(vt, vt.X)

	if !okX {
		return 0, 0, false
	}

	vy, okY := vtSlope(vt, vt.Y)

	return vx, vy, okY
}

// fling tracks one axis of a spline scroll.
type fling struct {
	DistancePx float32 // signed: the whole distance, reached at Duration
	Duration   time.Duration
}

// shared: every fling samples the same normalized spline.
var (
	splinePosition [flingSamples + 1]float32
	splineOnce     sync.Once
)

// splineInit computes the spline position table by bisection.
func splineInit() {
	xMin := float32(0)

	for i := range flingSamples {
		alpha := float32(i) / flingSamples
		xMax := float32(1)

		var x, coef float32

		for {
			x = xMin + (xMax-xMin)/2
			coef = 3 * x * (1 - x)

			tx := coef*((1-x)*flingP1+x*flingP2) + x*x*x

			if FAbs(tx-alpha) < 1e-5 {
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

// flingStart reports whether the initial velocity is sufficient for a fling.
func flingStart(velocity, density float32) (fling, bool) {
	minv, maxv := minimumFlingDP*density, maximumFlingDP*density
	v := FAbs(velocity)

	if v < minv {
		return fling{}, false
	}

	v = min(v, maxv)

	// mPhysicalCoeff: g * inches per metre * ppi * 0.84
	ppi := float64(density) * 160.0
	coeff := 9.80665 * 39.37 * ppi * 0.84
	decelerationRate := math.Log(0.78) / math.Log(0.9)
	l := math.Log(float64(flingInflexion) * float64(v) / (float64(scrollFriction) * coeff))
	decelMinusOne := decelerationRate - 1.0

	var f fling

	f.DistancePx = float32(float64(scrollFriction) * coeff * math.Exp(decelerationRate/decelMinusOne*l))
	f.Duration = time.Duration(float64(time.Second) * math.Exp(l/decelMinusOne))

	if velocity < 0 {
		f.DistancePx = -f.DistancePx
	}

	return f, f.Duration > 0
}

// flingAt returns the distance traveled since the start.
func flingAt(f *fling, elapsed time.Duration) (float32, bool) {
	splineOnce.Do(splineInit)

	t := float32(float64(elapsed) / float64(f.Duration))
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
