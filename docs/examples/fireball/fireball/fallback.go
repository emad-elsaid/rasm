// SPDX-License-Identifier: GPL-3.0-or-later

package fireball

import (
	"math"
	"sync"
)

const fireNoiseSize = 256

// shared: all software frames sample the same noise texture.
var (
	fireNoiseOnce sync.Once
	fireNoise     [fireNoiseSize * fireNoiseSize]float32
)

func (f *Fireball) shade(dst []byte, width, height int) {
	seconds := f.elapsed.Seconds()

	if width <= 0 || height <= 0 || len(dst) < width*height*4 {
		return
	}

	fireNoiseOnce.Do(initFireNoise)

	minDim := float64(min(width, height))
	radius := minDim * 0.22
	cx, cy := float64(width)*0.5, float64(height)*0.66
	flowTime := seconds * 0.68
	fineTime := seconds * 1.35

	for y := range height {
		py := float64(y) + 0.5
		if py < cy {
			py = cy + (py-cy)/f.heightScale
		}

		for x := range width {
			px := float64(x) + 0.5
			dx := (px - cx) / radius
			dy := (py - cy) / radius

			if math.Abs(dx) > 1.55 || dy < -2.75 || dy > 1.45 {
				i := (y*width + x) * 4

				dst[i], dst[i+1], dst[i+2], dst[i+3] = 0, 0, 0, 255

				continue
			}

			red, green, blue := fireColor(px, py, dx, dy, radius, seconds, flowTime, fineTime)

			i := (y*width + x) * 4

			if f.hue != 30 {
				red, green, blue = shiftFireballColor(red, green, blue, (f.hue-30)/360)
			}

			dst[i] = byte(clamp255(red * f.brightness))
			dst[i+1] = byte(clamp255(green * f.brightness))
			dst[i+2] = byte(clamp255(blue * f.brightness))
			dst[i+3] = 255
		}
	}
}

func fireColor(px, py, dx, dy, radius, seconds, flowTime, fineTime float64) (float64, float64, float64) {
	// Warp advected noise into rising, curling sheets of flame.
	wx := dx + (noiseAt(px*0.022, py*0.018+flowTime)-0.5)*0.78
	wy := py + flowTime*radius
	billow := noiseAt(wx*radius*0.018, wy*0.018)
	ribbons := noiseAt(wx*radius*0.041+19.7, wy*0.041+7.3)
	filaments := noiseAt(wx*radius*0.10-31.2, (py+fineTime*radius)*0.10+12.4)
	micro := noiseAt(wx*radius*0.19+8.1, (py+fineTime*radius*1.2)*0.19-42.3)
	turbulence := 0.30*billow + 0.25*ribbons + 0.26*filaments + 0.19*micro

	r := math.Sqrt(dx*dx + dy*dy)
	sphereNoise := noiseAt(dx*12+seconds*0.17, dy*12+seconds*0.11)
	sphereEdge := 1 + (sphereNoise-0.5)*0.10
	sphere := clamp01((sphereEdge - r) * 9)

	v := (-dy - 1) / 1.55
	flame := flameEnvelope(v, dx, py, seconds, flowTime, turbulence)

	sphereDensity := 0.52 + 0.48*clamp01(turbulence*1.7)
	sphereHeat := sphere * sphereDensity
	heat := math.Max(sphereHeat, flame)

	hotNoise := 0.58*noiseAt(px*0.062+seconds*0.31, py*0.067+seconds*0.54) +
		0.42*clamp01(turbulence*1.5)
	hot := clamp01((hotNoise-0.77)*5.5) * heat
	surface := noiseAt(px*0.052+seconds*0.2, py*0.058+seconds*0.32)
	core := clamp01((1.02-r)*1.55) * sphereHeat
	outer := clamp01((heat - 0.035) * 1.6)
	bloom := clamp01((1.42-r)*1.8) * clamp01((r-0.94)*2) * 0.11
	front := clamp01((0.52-(0.6*micro+0.4*filaments))*7) * flame

	red := 204*outer + 32*hot + 15*surface*core + 100*bloom + 30*front
	green := 92*outer + 105*hot + 55*core + 14*surface*core + 38*bloom + 100*front
	blue := 12*outer + 26*hot + 12*core + 9*bloom + 45*front

	// Broken white-yellow patches sit inside the hotter turbulent folds.
	white := clamp01((hotNoise-0.82)*8) * clamp01((sphereHeat*0.8+flame*0.75)-0.3)

	red += 34 * white
	green += 68 * white
	blue += 33 * white

	// Sparse sparks rise above the flame envelope.
	emberNoise := noiseAt(px*0.12+seconds*0.7, py*0.13+seconds*1.1)
	ember := clamp01((emberNoise-0.985)*70) * clamp01((1.28-v)*3) * clamp01((1.5-math.Abs(dx))*2)

	red += 220 * ember
	green += 132 * ember
	blue += 38 * ember

	return red, green, blue
}

func flameEnvelope(v, dx, py, seconds, flowTime, turbulence float64) float64 {
	flame := 0.0

	if v >= -0.7 && v <= 1.08 {
		taper := 1 - clamp01(v)
		widthAtY := 0.92*taper + 0.14
		tongueHeight := 0.62 + noiseAt(dx*7+seconds*0.15, 11.2)*0.88
		side := math.Abs(dx) / widthAtY
		edgeNoise := noiseAt(dx*8+seconds*0.09, py*0.015+flowTime)
		envelope := clamp01((1.08 - side + (edgeNoise-0.5)*0.42) * 4.2)

		envelope *= clamp01((tongueHeight-v)*5 + 0.45)

		threshold := 0.31 + v*0.17
		body := clamp01((turbulence - threshold) * 3.8)
		lowerFade := clamp01((v + 0.7) / 0.7)

		lowerFade *= lowerFade * (3 - 2*lowerFade)

		flame = envelope * body * clamp01((1.05-v)*3) * lowerFade
		// Keep the lower tongues rooted in the incandescent sphere.
		rooted := envelope * clamp01((0.16-v)*5) * lowerFade * 0.52

		flame = math.Max(flame, rooted)
	}

	return flame
}

func shiftFireballColor(r, g, b, shift float64) (float64, float64, float64) {
	maximum := math.Max(r, math.Max(g, b))
	minimum := math.Min(r, math.Min(g, b))
	delta := maximum - minimum
	hue, saturation := 0.0, 0.0

	if maximum != 0 {
		saturation = delta / maximum
	}

	if delta != 0 {
		switch maximum {
		case r:
			hue = math.Mod((g-b)/delta, 6)
		case g:
			hue = (b-r)/delta + 2
		default:
			hue = (r-g)/delta + 4
		}

		hue = math.Mod(hue/6+shift, 1)
		if hue < 0 {
			hue++
		}
	}

	chroma := maximum * saturation
	section := hue * 6
	x := chroma * (1 - math.Abs(math.Mod(section, 2)-1))
	m := maximum - chroma

	switch {
	case section < 1:
		return chroma + m, x + m, m
	case section < 2:
		return x + m, chroma + m, m
	case section < 3:
		return m, chroma + m, x + m
	case section < 4:
		return m, x + m, chroma + m
	case section < 5:
		return x + m, m, chroma + m
	default:
		return chroma + m, m, x + m
	}
}

func initFireNoise() {
	state := uint32(0x6d2b79f5)
	for i := range fireNoise {
		state ^= state << 13
		state ^= state >> 17
		state ^= state << 5

		fireNoise[i] = float32(state>>8) / float32(1<<24)
	}
}

func noiseAt(x, y float64) float64 {
	x0 := int(math.Floor(x))
	y0 := int(math.Floor(y))
	fx := x - float64(x0)
	fy := y - float64(y0)

	x0 &= fireNoiseSize - 1
	y0 &= fireNoiseSize - 1

	x1 := (x0 + 1) & (fireNoiseSize - 1)
	y1 := (y0 + 1) & (fireNoiseSize - 1)

	a := float64(fireNoise[y0*fireNoiseSize+x0])
	b := float64(fireNoise[y0*fireNoiseSize+x1])
	c := float64(fireNoise[y1*fireNoiseSize+x0])
	d := float64(fireNoise[y1*fireNoiseSize+x1])

	fx = fx * fx * (3 - 2*fx)
	fy = fy * fy * (3 - 2*fy)

	top := a + (b-a)*fx
	bottom := c + (d-c)*fx

	return top + (bottom-top)*fy
}

func clamp01(v float64) float64 {
	return math.Max(0, math.Min(1, v))
}

func clamp255(v float64) float64 {
	return math.Max(0, math.Min(255, v))
}
