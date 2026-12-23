// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"
)

func TestCommandBuffer_Replay(t *testing.T) {
	t.Run("standalone buffers replace previous fonts", func(t *testing.T) {
		target := NewRaster(80, 30)
		backend := NewSoftwareBackend(target)
		prior := NewCommandBuffer()
		fonts := NewTextResources()
		require.NoError(t, fonts.AddFont("", 0, goregular.TTF))
		prior.SetTextResources(fonts)
		prior.BeginFrame(80, 30)
		require.NoError(t, prior.Replay(backend))
		require.Same(t, fonts, target.TextResources())

		frame := NewCommandBuffer()
		frame.BeginFrame(80, 30)
		require.NoError(t, frame.Replay(backend))
		require.NotSame(t, fonts, target.TextResources())

		require.NoError(t, prior.Replay(backend))

		text := NewCommandBuffer()
		ink := [4]float32{1, 1, 1, 1}
		text.Text(2, 20, "Mixed", 16, ink)
		require.NoError(t, text.Replay(backend))

		want := NewRaster(80, 30)
		want.DrawText(2, 20, "Mixed", 16, ink)
		require.Equal(t, want.Pixels(), target.Pixels())
	})

	t.Run("text uses each recorded font registry", func(t *testing.T) {
		fonts := NewTextResources()
		require.NoError(t, fonts.AddFont("", 0, goregular.TTF))

		run, _ := fonts.PrepareText("", 0, 16, "Mixed")
		require.NotNil(t, run)

		draw := func(r *Raster) {
			r.BeginFrame(120, 30)
			r.DrawTextRun(0, 20, run, [4]float32{1, 1, 1, 1})
			r.DrawText(60, 20, "Mixed", 16, [4]float32{1, 1, 1, 1})
			require.NoError(t, r.EndFrame())
		}

		want := NewRaster(120, 30)
		draw(want)

		commands := NewCommandBuffer()
		src := NewRaster(120, 30)
		src.AttachSink(commands)
		draw(src)

		target := NewRaster(120, 30)
		require.NoError(t, commands.Replay(NewSoftwareBackend(target)))
		require.Equal(t, want.Pixels(), target.Pixels())
	})

	t.Run("mesh borrows its texture through replay", func(t *testing.T) {
		tex := NewTexture(1, 1, []byte{255, 0, 0, 255}, 4)
		commands := NewCommandBuffer()
		commands.BeginFrame(4, 4)
		commands.SetAlpha(true)
		commands.Mesh([]MeshVertex{
			{Col: 0xffffffff}, {X: 4, Col: 0xffffffff}, {Y: 4, Col: 0xffffffff},
		}, []uint32{0, 1, 2}, tex, 0, 0, 0)
		require.NoError(t, commands.EndFrame())

		target := NewRaster(4, 4)
		require.NoError(t, commands.Replay(NewSoftwareBackend(target)))
		require.Equal(t, uint32(0xffff0000), target.Pixels()[0])
	})

	t.Run("CommandBufferReplayParity", func(t *testing.T) {
		const width, height = 48, 36

		draw := func(r *Raster) {
			r.BeginFrame(width, height)
			r.FillRect(0, 0, width, height, [4]float32{0.1, 0.2, 0.3, 1})
			r.SetClip(5, 4, 30, 24)
			r.FillRect(1.25, 2.5, 20.5, 17.25, [4]float32{0.9, 0.1, 0.2, 0.75})
			r.Line(5, 5, 30, 28, 1, [4]float32{0.2, 0.8, 0.3, 1})
			r.SetClip(0, 0, 0, 0)
			require.NoError(t, r.EndFrame())
		}
		want := NewRaster(width, height)
		wantBackend := NewSoftwareBackend(want)
		wantSource := NewRaster(width, height)
		wantSource.AttachSink(wantBackend.Sink())
		draw(wantSource)
		wantSource.DetachSink()

		source := NewRaster(width, height)
		commands := NewCommandBuffer()
		source.AttachSink(commands)
		draw(source)
		source.DetachSink()

		require.Greater(t, len(commands.Commands()), 5)

		target := NewRaster(width, height)
		backend := NewSoftwareBackend(target)
		require.NoError(t, commands.Replay(backend))
		require.Equal(t, want.Pixels(), target.Pixels())
		require.NotEmpty(t, target.Damage())
	})

	t.Run("CommandBufferAlphaReplayAndClipParity", func(t *testing.T) {
		const width, height = 32, 24

		draw := func(r *Raster) {
			r.BeginFrame(width, height)
			r.Clear(0, 0, width, height)
			r.SetAlpha(false)
			r.FillRect(3, 3, 20, 15, [4]float32{0.9, 0.1, 0.2, 0.5})

			r.SetAlpha(true)
			r.SetClip(27, 5, 5, 9)
			r.FillRect(0, 0, width, height, [4]float32{0.2, 0.8, 0.4, 0.5})
			r.SetClip(0, 0, 0, 0)
			require.NoError(t, r.EndFrame())
		}

		want := NewRaster(width, height)
		want.SetAlpha(true)

		wantBackend := NewSoftwareBackend(want)
		wantSource := NewRaster(width, height)
		wantSource.SetAlpha(true)
		wantSource.AttachSink(wantBackend.Sink())
		draw(wantSource)
		wantSource.DetachSink()

		source := NewRaster(width, height)
		source.SetAlpha(true)

		commands := NewCommandBuffer()
		source.AttachSink(commands)
		draw(source)
		require.True(t, source.Alpha())

		for _, pixel := range source.Pixels() {
			require.Zero(t, pixel, "recording must not draw into the source raster")
		}

		source.DetachSink()

		target := NewRaster(width, height)
		require.NoError(t, commands.Replay(NewSoftwareBackend(target)))
		require.True(t, target.Alpha())
		require.Equal(t, want.Pixels(), target.Pixels())
		require.Zero(t, target.Pixels()[10*width+26],
			"clipped draw must not change pixels beyond the clip")
		require.NotZero(t, target.Pixels()[5*width+27], "clip's top-left pixel must be drawable")
	})
}

func TestNewCommandBuffer(t *testing.T) {
	t.Run("CommandBufferOwnsInputsAndPreservesOrder", func(t *testing.T) {
		buffer := NewCommandBuffer()
		coords := [][2]float32{{1, 2}, {3, 4}, {5, 6}}
		colors := [][4]float32{{1, 0, 0, 1}, {0, 1, 0, 1}, {0, 0, 1, 1}}
		buffer.Triangles(coords, colors)
		buffer.Scissor(2, 3, 4, 5)

		coords[0][0] = 99
		colors[0][0] = 0

		snapshot := buffer.Commands()

		snapshot[0].Coords[0][0] = 88

		var kinds []CommandKind

		executor := commandFunc(func(command DrawingCommand) error {
			kinds = append(kinds, command.Kind)
			if command.Kind == CommandTriangles {
				require.InDelta(t, float32(1), command.Coords[0][0], 0)
				require.InDelta(t, float32(1), command.Colors[0][0], 0)
			}

			if command.Kind == CommandScissor {
				require.Equal(t, [4]int{2, 3, 4, 5}, command.Rect)
			}

			return nil
		})
		require.NoError(t, buffer.Replay(executor))
		require.Equal(t, []CommandKind{CommandTriangles, CommandScissor}, kinds)
	})

	t.Run("DrawingCommandOwnsMutablePixmapStorage", func(t *testing.T) {
		buffer := NewCommandBuffer()
		argb := &Pixmap{W: 1, H: 1, Format: PixmapARGB, PX: []uint32{0x80402010}}
		nv12 := &Pixmap{W: 2, H: 2, Format: PixmapNV12BT601, NV12: []byte{16, 32, 48, 64, 128, 128}}

		buffer.Image(1, 2, 3, 4, argb, nil, 0.5, 0)
		buffer.Image(5, 6, 7, 8, nv12, nil, 1, 0)

		argb.PX[0] = 0
		nv12.NV12[0] = 255

		commands := buffer.Commands()
		require.Equal(t, uint32(0x80402010), commands[0].Pixmap.PX[0])
		require.Equal(t, byte(16), commands[1].Pixmap.NV12[0])

		commands[0].Pixmap.PX[0] = 1
		commands[1].Pixmap.NV12[0] = 2
		require.Equal(t, uint32(0x80402010), buffer.Commands()[0].Pixmap.PX[0])
		require.Equal(t, byte(16), buffer.Commands()[1].Pixmap.NV12[0])
	})
}

type commandFunc func(DrawingCommand) error

func (f commandFunc) ExecuteCommand(command DrawingCommand) error {
	return f(command)
}
