// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/emad-elsaid/rasm/text"
)

func BenchmarkRaster_EmitRawBatch(b *testing.B) {
	r := NewRaster(480, 400)
	commands := NewCommandBuffer()
	r.AttachSink(commands)
	streamScene(r)
	b.ReportAllocs()

	for b.Loop() {
		commands.Reset()
		streamScene(r)
	}

	frame := commands.Commands()
	vertices := 0

	for _, cmd := range frame {
		if cmd.Kind == CommandTriangles {
			vertices += len(cmd.Coords)
		}
	}

	b.ReportMetric(float64(len(frame)), "commands/op")
	b.ReportMetric(float64(vertices), "triangle-vertices/op")
}

func BenchmarkRaster_DrawTextRun(b *testing.B) {
	fonts := text.NewResources()
	data, err := os.ReadFile("../text/testdata/Bitmap.ttf")
	require.NoError(b, err)
	require.NoError(b, fonts.AddFont("Bitmap", 0, data))

	for name, run := range map[string]*text.Run{
		"joined": fonts.LayoutFragment("", FontRTL, 28, "ببب", 2, 4),
		"emoji":  fonts.Layout("Bitmap", 0, 40, "👨‍👩‍👧‍👦"),
	} {
		b.Run(name, func(b *testing.B) {
			r := NewRaster(128, 64)

			var previous PixmapKey

			uploads := 0

			r.AttachSink(&FuncSink{ImageFunc: func(_, _, _, _ float32, img *Pixmap, _ *[4]float32, _ float32, _ int) {
				if img.Key == (PixmapKey{}) || img.Key != previous {
					uploads++

					previous = img.Key
				}
			}})

			paint := func() { r.DrawTextRun(4, 42, run, [4]float32{1, 1, 1, 1}) }
			paint()
			require.Equal(b, 1, uploads)

			for b.Loop() {
				paint()
			}

			b.ReportMetric(float64(uploads-1)/float64(b.N), "uploads/op")
		})
	}
}
