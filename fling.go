// SPDX-License-Identifier: GPL-3.0-or-later

// Touch scrolling uses a least-squares fit over 100 ms followed by a spline fling.

package rasm

import (
	"encoding/binary"
	"math"
	"time"
)

const (
	vtHorizon                   = 100 * time.Millisecond
	vtAssumePointerStop         = 40 * time.Millisecond
	minimumFlingDP      float32 = 50.0
	maximumFlingDP      float32 = 8000.0
	scrollFriction      float32 = 0.015
	flingInflexion      float32 = 0.35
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

// Normalized spline positions at one-percent intervals, stored as little-endian float32.
const flingSpline = "\x00\x00\xc0\x37\xc2\xf8\xe9\x3c\x50\xaf\x69\x3d\x84\xe0\xae\x3d\x5b\x70\xe8\x3d\xa2\xb0\x10\x3e" +
	"\x75\xd2\x2c\x3e\xa7\x82\x48\x3e\xe9\xbb\x63\x3e\xa2\x66\x7e\x3e\x0d\x4a\x8c\x3e\x4a\x12\x99\x3e" +
	"\xce\x8b\xa5\x3e\x80\xb6\xb1\x3e\x1d\x8e\xbd\x3e\x39\x13\xc9\x3e\x7d\x42\xd4\x3e\xf5\x24\xdf\x3e" +
	"\xc7\xaf\xe9\x3e\x0b\xec\xf3\x3e\xbd\xd3\xfd\x3e\x81\xb9\x03\x3f\x5f\x60\x08\x3f\x74\xdf\x0c\x3f" +
	"\x5f\x3c\x11\x3f\xa1\x74\x15\x3f\x13\x89\x19\x3f\x5a\x7d\x1d\x3f\x51\x4f\x21\x3f\x1f\x01\x25\x3f" +
	"\xc0\x94\x28\x3f\xcc\x0a\x2c\x3f\xb3\x62\x2f\x3f\x4e\x9e\x32\x3f\x53\xbf\x35\x3f\x3e\xc6\x38\x3f" +
	"\x92\xb1\x3b\x3f\xe8\x85\x3e\x3f\xb1\x41\x41\x3f\x3b\xe7\x43\x3f\x26\x75\x46\x3f\xae\xed\x48\x3f" +
	"\x10\x51\x4b\x3f\x79\xa0\x4d\x3f\x7c\xdb\x4f\x3f\xda\x03\x52\x3f\xce\x19\x54\x3f\xf6\x1c\x56\x3f" +
	"\xdf\x0e\x58\x3f\x4c\xf0\x59\x3f\xd6\xc0\x5b\x3f\x42\x81\x5d\x3f\xbe\x31\x5f\x3f\xe8\xd3\x60\x3f" +
	"\x57\x67\x62\x3f\xba\xeb\x63\x3f\x50\x63\x65\x3f\x7c\xcc\x66\x3f\xe2\x28\x68\x3f\x87\x78\x69\x3f" +
	"\x14\xbc\x6a\x3f\xe3\xf2\x6b\x3f\x36\x1e\x6d\x3f\xfc\x3d\x6e\x3f\x30\x52\x6f\x3f\xce\x5b\x70\x3f" +
	"\xb8\x5a\x71\x3f\x46\x4f\x72\x3f\x64\x39\x73\x3f\xbd\x19\x74\x3f\x2f\xf0\x74\x3f\x99\xbd\x75\x3f" +
	"\x75\x81\x76\x3f\x32\x3c\x77\x3f\x6e\xee\x77\x3f\xe4\x97\x78\x3f\xd2\x38\x79\x3f\x66\xd1\x79\x3f" +
	"\x22\x62\x7a\x3f\x04\xeb\x7a\x3f\xe2\x6b\x7b\x3f\x4f\xe5\x7b\x3f\x64\x57\x7c\x3f\xf9\xc1\x7c\x3f" +
	"\x94\x25\x7d\x3f\x44\x82\x7d\x3f\xff\xd7\x7d\x3f\x18\x27\x7e\x3f\xaa\x6f\x7e\x3f\xb0\xb1\x7e\x3f" +
	"\x80\xed\x7e\x3f\xfa\x22\x7f\x3f\x78\x52\x7f\x3f\xef\x7b\x7f\x3f\x90\x9f\x7f\x3f\x71\xbd\x7f\x3f" +
	"\xa6\xd5\x7f\x3f\x53\xe8\x7f\x3f\x8a\xf5\x7f\x3f\x66\xfd\x7f\x3f\x00\x00\x80\x3f"

func splinePosition(i int) float32 {
	return math.Float32frombits(binary.LittleEndian.Uint32([]byte(flingSpline[i*4 : i*4+4])))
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
	dInf := splinePosition(index)
	dSup := splinePosition(index + 1)
	velocityCoef := (dSup - dInf) / (tSup - tInf)

	return (dInf + (t-tInf)*velocityCoef) * f.DistancePx, false
}
