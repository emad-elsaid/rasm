// SPDX-License-Identifier: GPL-3.0-or-later

// Package material renders a shaded material preview.
package material

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
)

// Material displays a textured sphere.
type Material struct {
	rasm.Base
	factor func(float64, float64) float64
	colors *Palette
	sphere gpu.Pixmap
}

// Texture controls the noise used for marble veins.
type Texture struct {
	Scale, Detail, Roughness float64
}

// Palette maps the texture factor to a color.
type Palette [512]rasm.Color

// New creates an empty preview for a material node.
func New() *Material {
	m := &Material{}
	rasm.InitBase(m)

	return m
}

// SetPalette changes the color ramp and refreshes the preview.
func (m *Material) SetPalette(colors *Palette) {
	m.colors = colors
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

// Measure reserves a square nine UI units across.
func (*Material) Measure(rd *rasm.Renderer) (int, int) {
	return 9 * rd.Unit(), 9 * rd.Unit()
}

// Draw centers the textured sphere on a rounded background.
func (m *Material) Draw(rd *rasm.Renderer) {
	x, y, w, h := float32(m.X), float32(m.Y), float32(m.W), float32(m.H)
	rd.RoundBox(x, y, w, h, 7*rd.Scale(), rasm.CnrAll, rasm.Color{.105, .11, .12, 1})

	d := min(w, h) * .93
	rd.R.DrawImage(x+(w-d)/2, y+(h-d)/2, d, d, &m.sphere, nil, 1, 0)
}
