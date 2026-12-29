// SPDX-License-Identifier: GPL-3.0-or-later

// Package material renders a shaded material preview.
package material

import (
	"math"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
)

// Material displays a textured sphere.
type Material struct {
	rasm.Base

	factor func(float64, float64) float64
	colors *Palette
	sphere gpu.Pixmap
}

// Palette maps the texture factor to a color.
type Palette [512]colors.Color

// Init prepares the material at its final address.
func (m *Material) Init() {
	if m.Widget() != nil {
		return
	}

	rasm.InitBase(m)
}

// SetPalette changes the color ramp and refreshes the preview.
func (m *Material) SetPalette(palette *Palette) {
	m.colors = palette
	m.update()
}

// SetFactor changes the texture and refreshes the preview.
func (m *Material) SetFactor(f func(float64, float64) float64) {
	m.factor = f
	m.update()
}

// WidgetInfo identifies the material preview.
func (*Material) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "material"}
}

// LayoutWidget reserves a square nine UI units across.
func (m *Material) LayoutWidget(rd *rasm.Renderer, phase rasm.Phase, _ float32) (width, height float32) {
	if phase == rasm.PhaseArrange {
		rasm.AllowScrollTranslation(m)

		return 0, 0
	}

	return 9 * rd.LayoutUnit(), 9 * rd.LayoutUnit()
}

// Draw centers the textured sphere on a rounded background.
func (m *Material) Draw(rd *rasm.Renderer) {
	x, y, w, h := float32(m.X), float32(m.Y), float32(m.W), float32(m.H)
	rd.RoundBox(x, y, w, h, 7*rd.Scale(), rasm.CnrAll, colors.Color{.105, .11, .12, 1})

	d := min(w, h) * .93
	rd.R.DrawImage(x+(w-d)/2, y+(h-d)/2, d, d, &m.sphere, nil, 1, 0)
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
		color := colors.Color{gray, gray, gray, 1}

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
