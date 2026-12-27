// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"errors"
	"testing"

	"github.com/emad-elsaid/rasm/text"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"
)

func TestCommandBuffer_Replay(t *testing.T) {
	t.Run("geometry survives executor mutation and early exit", func(t *testing.T) {
		buffer := NewCommandBuffer()
		coords := [][2]float32{{1, 2}, {3, 4}, {5, 6}}
		colors := [][4]float32{{1, 0, 0, 1}, {0, 1, 0, 1}, {0, 0, 1, 1}}
		buffer.Triangles(coords, colors)
		buffer.Lines(coords[:2], colors[:2])
		buffer.Points(coords[:1], colors[:1], 3)

		snapshot := buffer.Commands()

		stop := errors.New("stop replay")
		calls := 0
		err := buffer.Replay(commandFunc(func(cmd DrawingCommand) error {
			calls++

			cmd.Coords[0][0] = 99
			cmd.Colors[0][0] = 0

			return stop
		}))
		require.ErrorIs(t, err, stop)
		require.Equal(t, 1, calls)

		var replayed []DrawingCommand

		require.NoError(t, buffer.Replay(commandFunc(func(cmd DrawingCommand) error {
			replayed = append(replayed, cmd)

			return nil
		})))
		require.Equal(t, snapshot, replayed)

		clear(coords)
		clear(colors)

		for range 2 {
			buffer.Reset()
			buffer.Triangles(coords, colors)
			buffer.Triangles(coords, colors)
		}

		require.Equal(t, [2]float32{1, 2}, snapshot[2].Coords[0])
		require.Equal(t, [4]float32{1, 0, 0, 1}, snapshot[2].Colors[0])
		require.Equal(t, snapshot, replayed)
	})

	t.Run("standalone buffers replace previous fonts", func(t *testing.T) {
		target := NewRaster(80, 30)
		backend := NewSoftwareBackend(target)
		prior := NewCommandBuffer()
		fonts := text.NewResources()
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
		fonts := text.NewResources()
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

		src := [4]float32{0, 0, 1, 1}
		buffer.Image(1, 2, 3, 4, argb, &src, 0.5, 0)
		buffer.Image(5, 6, 7, 8, nv12, nil, 1, 0)

		src[0] = 90
		argb.W = 9
		argb.PX[0] = 0
		nv12.NV12[0] = 255

		commands := buffer.Commands()
		require.Equal(t, [4]float32{0, 0, 1, 1}, *commands[0].Source)
		require.Equal(t, 1, commands[0].Pixmap.W)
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

func TestCommandBuffer_BeginFrame(t *testing.T) {
	const W, H = 64, 48

	col := [4]float32{1, 0.5, 0.25, 1}

	r := NewRaster(W, H)
	rec := NewCommandBuffer()
	r.AttachSink(rec)
	require.True(t, r.SinkAttached())

	r.BeginFrame(W, H)
	r.Clear(0, 0, W, H)
	r.SetClip(4, 5, 20, 20)
	r.FillRect(6, 7, 10, 20, col)
	r.Line(3, 3, 40, 40, 1, col)
	r.Points([][2]float32{{8, 8}, {10, 10}}, [][4]float32{col, col}, 3)
	r.DrawText(6, 20, "hi", 12, col)

	pm := &Pixmap{
		W: 2, H: 2, Format: PixmapARGB,
		PX: []uint32{0xFF000000, 0xFF00FF00, 0xFF0000FF, 0xFFFFFFFF},
	}
	src := [4]float32{0, 0, 2, 2}
	r.DrawImage(6, 7, 8, 8, pm, &src, 0.5, ImageNearest)

	r.SetFont("Test, Sans", FontBold)
	r.SetClip(0, 0, 0, 0)
	require.NoError(t, r.EndFrame())
	r.DetachSink()

	ops := rec.Commands()
	checkFrameOrder(t, ops)

	require.Equal(t, r.Alpha(), ops[0].AlphaOn)
	require.Equal(t, [2]int{W, H}, [2]int{ops[2].Width, ops[2].Height})
	require.Equal(t, [4]int{0, 0, W, H}, ops[3].Rect)
	require.Equal(t, [4]float32{}, ops[3].Color)
	require.Equal(t, [4]int{4, 5, 20, 20}, ops[4].Rect)

	checkPrimitives(t, ops, col)

	img := ops[9]
	require.Equal(t, [4]float32{6, 7, 8, 8}, [4]float32{img.X, img.Y, img.W, img.H})
	require.InDelta(t, 0.5, img.Alpha, 0)
	require.Equal(t, ImageNearest, img.Flags)
	require.NotNil(t, img.Source)
	require.Equal(t, src, *img.Source)
	require.Equal(t, 2, img.Pixmap.W)
	require.Equal(t, pm.PX, img.Pixmap.PX)

	require.Equal(t, "Test, Sans", ops[10].Family)
	require.Equal(t, FontBold, ops[10].FontFlags)

	require.Equal(t, [4]int{}, ops[11].Rect)
}

func TestCommandBuffer_Reset(t *testing.T) {
	t.Run("growth preserves batches and reuses storage after small frames", func(t *testing.T) {
		buffer := NewCommandBuffer()
		coords := make([][2]float32, 65536)
		colors := make([][4]float32, len(coords))
		large := func() {
			buffer.Reset()

			coords[0][0], colors[0][0] = 1, 1
			buffer.Lines(coords, colors)

			coords[0][0], colors[0][0] = 2, 0
			buffer.Points(coords, colors, 3)

			// Match the workspace's 5,541 commands.
			for i := range 5541 - 2 {
				buffer.Scissor(i, 0, 1, 1)
			}
		}
		large()
		require.Equal(t, [2]float32{1, 0}, buffer.commands[0].Coords[0])
		require.Equal(t, [4]float32{1}, buffer.commands[0].Colors[0])
		require.Equal(t, [2]float32{2, 0}, buffer.commands[1].Coords[0])
		require.Equal(t, [4]float32{}, buffer.commands[1].Colors[0])

		allocs := testing.AllocsPerRun(3, func() {
			buffer.Reset()
			buffer.Triangles(coords[:6], colors[:6])
			large()
		})
		require.Zero(t, allocs)
	})

	t.Run("nil and empty slices stay distinct", func(t *testing.T) {
		buffer := NewCommandBuffer()
		buffer.Points([][2]float32{{1, 2}}, [][4]float32{{1}}, 1)
		buffer.Reset()
		buffer.Lines(nil, [][4]float32{})
		buffer.Points([][2]float32{}, nil, 2)

		require.Equal(t, []DrawingCommand{
			{Kind: CommandLines, Colors: [][4]float32{}},
			{Kind: CommandPoints, Coords: [][2]float32{}, Size: 2},
		}, buffer.Commands())
	})

	t.Run("clears command references", func(t *testing.T) {
		buffer := NewCommandBuffer()
		buffer.Text(0, 0, "title", 12, [4]float32{})
		buffer.Mesh([]MeshVertex{{}}, []uint32{0}, &Texture{}, 0, 0, 0)
		buffer.Image(0, 0, 1, 1, &Pixmap{PX: []uint32{1}}, &[4]float32{}, 1, 0)
		buffer.Points([][2]float32{{1, 2}}, [][4]float32{{1}}, 1)
		buffer.Reset()

		for _, cmd := range buffer.commands[:cap(buffer.commands)] {
			require.Zero(t, cmd)
		}
	})

	t.Run("oversized frames record in full without unbounded retention", func(t *testing.T) {
		buffer := NewCommandBuffer()
		coords := make([][2]float32, maxRetainedVertices+1)
		colors := make([][4]float32, len(coords))

		coords[maxRetainedVertices] = [2]float32{1, 2}
		colors[maxRetainedVertices] = [4]float32{1}
		buffer.Points(coords, colors, 2)
		clear(coords)
		clear(colors)

		require.Equal(t, [2]float32{1, 2}, buffer.commands[0].Coords[maxRetainedVertices])
		require.Equal(t, [4]float32{1}, buffer.commands[0].Colors[maxRetainedVertices])
		buffer.Reset()
		require.LessOrEqual(t, cap(buffer.coords), maxRetainedVertices)
		require.LessOrEqual(t, cap(buffer.colors), maxRetainedVertices)
	})
}

func TestCommandBuffer_Commands(t *testing.T) {
	t.Run("ResetPreservesSnapshots", func(t *testing.T) {
		rec := NewCommandBuffer()
		rec.SetAlpha(true)

		ops := rec.Commands()

		rec.Reset()
		require.Empty(t, rec.Commands())
		require.NoError(t, rec.EndFrame())
		require.Equal(t, []DrawingCommand{{Kind: CommandEndFrame}}, rec.Commands())
		require.Equal(t, []DrawingCommand{{Kind: CommandSetAlpha, AlphaOn: true}}, ops)
	})

	t.Run("AttachDetach", func(t *testing.T) {
		const W, H = 32, 32

		red := [4]float32{1, 0, 0, 1}

		r := NewRaster(W, H)
		rec := NewCommandBuffer()
		r.AttachSink(rec)

		r.BeginFrame(W, H)
		r.FillRect(4, 4, 8, 8, red)
		require.NoError(t, r.EndFrame())
		require.Equal(t, uint32(0), r.Pixels()[6*W+6], "a sink frame must not touch pixels")

		attached := len(rec.Commands())
		require.NotZero(t, attached)

		r.DetachSink()
		require.False(t, r.SinkAttached())
		r.Clear(0, 0, W, H)
		r.FillRect(4, 4, 8, 8, red)
		require.NoError(t, r.EndFrame())
		require.Len(t, rec.Commands(), attached, "a detached raster must not reach the recorder")

		cpu := r.Pixels()
		require.Equal(t, uint32(0x00FF0000), cpu[6*W+6], "CPU rendering resumes")

		r.AttachSink(rec)
		require.True(t, r.SinkAttached())
		r.BeginFrame(W, H)
		r.FillRect(4, 4, 8, 8, [4]float32{0, 1, 0, 1})
		require.NoError(t, r.EndFrame())
		require.Greater(t, len(rec.Commands()), attached)
		require.Equal(t, uint32(0x00FF0000), cpu[6*W+6], "the old CPU frame was not modified")
		require.Zero(t, r.Pixels()[6*W+6], "the raster released the old CPU frame")
	})

	t.Run("MeshCapturesTextureIdentityAndUVs", func(t *testing.T) {
		rec := NewCommandBuffer()
		vtx := []MeshVertex{{X: 0, Y: 0, U: 0, V: 0}, {X: 4, Y: 0, U: 1, V: 0}, {X: 0, Y: 4, U: 0, V: 1}}
		a, b := NewTexture(1, 1, nil, 0), NewTexture(1, 1, nil, 0)
		rec.Mesh(vtx, []uint32{0, 1, 2}, a, MeshNearest, 2, 3)

		vtx[1].U = 0.5 // later mutation must not rewrite the trace
		rec.Mesh([]MeshVertex{{U: 0.25}, {U: 0.5}, {U: 0.75}}, []uint32{0, 1, 2}, b, 0, 0, 0)

		ops := rec.Commands()
		require.Len(t, ops, 2)

		require.Equal(t, CommandMesh, ops[0].Kind)
		require.Same(t, a, ops[0].Texture)
		require.Equal(t, MeshNearest, ops[0].Flags)
		require.Equal(t, [2]float32{2, 3}, [2]float32{ops[0].OffsetX, ops[0].OffsetY})
		require.InDelta(t, 1, ops[0].Vertices[1].U, 0)
		require.Equal(t, []uint32{0, 1, 2}, ops[0].Indices)

		require.NotEqual(t, ops[0].Vertices[1].U, ops[1].Vertices[1].U, "two UV mappings are distinguishable")
		require.Same(t, b, ops[1].Texture)

		ops[0].Vertices[0].U = 99
		require.InDelta(t, 0, rec.Commands()[0].Vertices[0].U, 0, "Commands returns a deep copy")
	})
}

func checkFrameOrder(tb testing.TB, ops []DrawingCommand) {
	tb.Helper()

	kinds := make([]CommandKind, len(ops))
	for i, op := range ops {
		kinds[i] = op.Kind
	}

	require.Equal(tb, []CommandKind{
		CommandSetAlpha,
		CommandFont, // AttachSink forwards the raster's current font
		CommandBeginFrame,
		CommandClearRect,
		CommandScissor,
		CommandTriangles,
		CommandLines,
		CommandPoints,
		CommandText,
		CommandImage,
		CommandFont,
		CommandScissor,
		CommandEndFrame,
	}, kinds)
}

func checkPrimitives(t *testing.T, ops []DrawingCommand, col [4]float32) {
	t.Helper()

	fill := [][2]float32{{6, 7}, {16, 7}, {16, 27}, {6, 7}, {16, 27}, {6, 27}}
	require.Equal(t, fill, ops[5].Coords)
	require.Equal(t, [][4]float32{col, col, col, col, col, col}, ops[5].Colors)

	require.Equal(t, [][2]float32{{3.5, 3.5}, {40.5, 40.5}}, ops[6].Coords)
	require.Equal(t, [][4]float32{col, col}, ops[6].Colors)

	require.Equal(t, [][2]float32{{8, 8}, {10, 10}}, ops[7].Coords)
	require.InDelta(t, 3, ops[7].Size, 0)

	require.Equal(t, [2]float32{6, 20}, [2]float32{ops[8].X, ops[8].Y})
	require.Equal(t, "hi", ops[8].Text)
	require.InDelta(t, 12, ops[8].Size, 0)
	require.Equal(t, col, ops[8].Color)
}
