// SPDX-License-Identifier: GPL-3.0-or-later

package material

import (
	"math"

	"github.com/emad-elsaid/rasm"

	"github.com/emad-elsaid/rasm/gpu"
)

// shared: marble samples reuse a precomputed noise field across pixels and frames.
var field = func() [4096]float64 {
	var values [4096]float64

	for i := range values {
		values[i] = .5 * math.Sin(float64(i)*78.233+float64(i*i))
	}

	return values
}()

func noise(x, y float64) float64 {
	i, j := math.Floor(x), math.Floor(y)
	u, v := x-i, y-j
	row := func(k int) float64 {
		a, b := field[k&4095], field[(k+1)&4095]

		return a + (b-a)*u*u*(3-2*u)
	}
	k := int(i) + int(j)*64
	a, b := row(k), row(k+64)

	return a + (b-a)*v*v*(3-2*v)
}

func (m *Material) update() {
	const size = 184

	if m.sphere.PX == nil {
		m.sphere = gpu.Pixmap{W: size, H: size, PX: make([]uint32, size*size)}
	}

	m.sphere.Key = gpu.NewPixmapKey()

	for i := range m.sphere.PX {
		x := (float64(i%size)+.5)*2/size - 1
		y := (float64(i/size)+.5)*2/size - 1

		if x*x+y*y >= 1 {
			continue
		}

		z := math.Sqrt(1 - x*x - y*y)
		t := .5

		if m.factor != nil {
			t = m.factor(x+.32*z, y+.45*x-.17*z)
		}

		gray := float32(t)
		color := rasm.Color{gray, gray, gray, 1}

		if m.colors != nil {
			color = m.colors[int(t*511)]
		}

		light := max(0, .74*z-.38*x-.55*y)
		glow := 88*math.Pow(light, 16) + 85*math.Pow(1-z, 4) + field[i&4095]*10
		pixel := uint32(255)

		for _, channel := range color[:3] {
			c := float64(channel)*255*(.24+.86*light) + glow

			pixel = pixel<<8 | uint32(max(0, min(255, c)))
		}

		m.sphere.PX[i] = pixel
	}

	m.Invalidate()
}

// Marble evaluates the texture at the given coordinates.
func (m Texture) Marble(u, v float64) float64 {
	vein, amplitude, frequency := v*.55, .7, 2.0
	for range 2 + int(math.Round(m.Detail)) {
		vein += amplitude * noise(frequency*u, frequency*(v+vein))

		amplitude *= .35 + .39*m.Roughness
		frequency *= 2
	}

	return .5 + .5*math.Sin(vein*m.Scale*3)
}
