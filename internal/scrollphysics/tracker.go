// SPDX-License-Identifier: GPL-3.0-or-later

package scrollphysics

import "time"

const (
	vtHorizon           = 100 * time.Millisecond
	vtAssumePointerStop = 40 * time.Millisecond
)

// Tracker retains recent touch samples for velocity estimation.
type Tracker struct {
	times []time.Duration
	x, y  []float32
}

// Clear discards recorded samples.
func (vt *Tracker) Clear() {
	vt.times = vt.times[:0]
	vt.x = vt.x[:0]
	vt.y = vt.y[:0]
}

// Add keeps distinct sample times within the velocity estimation horizon.
func (vt *Tracker) Add(at time.Duration, x, y float32) {
	if last := len(vt.times) - 1; last >= 0 {
		if at == vt.times[last] {
			vt.x[last], vt.y[last] = x, y

			return
		}

		if at < vt.times[last] {
			vt.Clear()
		}
	}

	first := 0
	for first < len(vt.times) && at-vt.times[first] > vtHorizon {
		first++
	}

	if first > 0 {
		vt.times = vt.times[:copy(vt.times, vt.times[first:])]
		vt.x = vt.x[:copy(vt.x, vt.x[first:])]
		vt.y = vt.y[:copy(vt.y, vt.y[first:])]
	}

	vt.times = append(vt.times, at)
	vt.x = append(vt.x, x)
	vt.y = append(vt.y, y)
}

// Velocity returns the velocity at now in pixels per second.
func (vt *Tracker) Velocity(now time.Duration) (vx, vy float32, ok bool) {
	if len(vt.times) < 2 || now-vt.times[len(vt.times)-1] > vtAssumePointerStop {
		return 0, 0, false
	}

	var okX bool

	vx, okX = vt.slope(vt.x)

	if !okX {
		return 0, 0, false
	}

	vy, okY := vt.slope(vt.y)

	return vx, vy, okY
}

// Estimate the newest slope by fitting a quadratic to recent samples or a line to two samples.
func (vt *Tracker) slope(pos []float32) (float32, bool) {
	n := len(vt.times)
	if n < 2 {
		return 0, false
	}

	newest := vt.times[n-1]

	var sxi, sxi2, sxiyi, syi, sxi3, sxi2yi, sxi4 float32

	for i := range vt.times {
		xi := float32((vt.times[i] - newest).Seconds()) // <= 0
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
