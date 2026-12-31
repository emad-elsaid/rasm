// SPDX-License-Identifier: GPL-3.0-or-later

// The coretest package: holds helpers shared by the widget tests.

package coretest

import (
	"image"
	"image/color"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
)

// Bind creates a context for root and connects UI event handlers.
func Bind(root rasm.Widget) *rasm.Context {
	ctx := rasm.NewContext(root)
	rasm.Bind(ctx)

	return ctx
}

// SampleFrame returns a 64 × 32 color gradient for image analysis widgets.
func SampleFrame() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 64, 32))

	for y := range 32 {
		for x := range 64 {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x * 4), G: uint8(y * 8), B: 128, A: 255})
		}
	}

	return img
}

// MeasureWidget benchmarks building a fresh tree, full-frame software paint and forced layout.
func MeasureWidget(b *testing.B, build func() rasm.Widget) {
	b.Helper()

	b.Run("build", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			build()
		}
	})

	ctx := Bind(build())
	defer ctx.Free()
	defer ctx.Root().Free()

	const width, height = 256, 192

	frame := gpu.NewRaster(width, height)

	if _, err := ctx.Render(frame, width, height, true); err != nil {
		b.Fatal(err)
	}

	b.Run("paint", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			if _, err := ctx.Render(frame, width, height, true); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("layout", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			ctx.Root().Relayout()
			ctx.Layout()
		}
	})
}
