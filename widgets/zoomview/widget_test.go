// SPDX-License-Identifier: GPL-3.0-or-later

package zoomview

import (
	"testing"
	"testing/fstest"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/imbuf/svg"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestZoomView_Wheel(t *testing.T) {
	clicks := 0
	child := rasm.Init(&button.Button{String: "Inspect", OnClick: func() { clicks++ }})
	v := rasm.Init(&ZoomView{Content: child, Rulers: true})
	ctx, r := mount(t, v)
	x, y := child.X+10, child.Y+10
	before := v.World(x, y)
	width := child.W

	ctx.Wheel(x, y, 1, 0)

	_, drawErr := ctx.Render(r, 400, 300, false)

	require.NoError(t, drawErr)
	require.InDelta(t, 1.2, v.Zoom(), 0.001)
	require.Equal(t, before, v.World(x, y))
	require.Greater(t, child.W, width)
	require.InDelta(t, 1.2, rasm.RendererOf(child).Scale(), 0.001)
	require.Zero(t, ctx.RD.ViewScale)

	ctx.Button(x, y, 2, false, 0)
	ctx.Motion(x+65, y+27, input.Button2)
	ctx.Button(x+65, y+27, 2, true, 0)

	_, drawErr = ctx.Render(r, 400, 300, false)
	require.NoError(t, drawErr)
	require.Equal(t, before, v.World(x+65, y+27))
	ctx.Press(x+65, y+27, 0)
	ctx.Release(x+65, y+27, 0)
	require.Equal(t, 1, clicks)
}

func TestZoomView_Gesture(t *testing.T) {
	for _, tc := range []struct {
		name     string
		spread   float32
		wantZoom float64
	}{
		{"Two finger translation", 0, 1},
		{"Moving pinch", 10, 1.5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := rasm.Init(&ZoomView{Rulers: true})
			ctx, r := mount(t, v)
			anchor := v.World(120, 100)

			ctx.Touch(1, input.TouchDown, 100, 100, time.Second, 0)
			ctx.Touch(2, input.TouchDown, 140, 100, time.Second, 0)
			ctx.Touch(1, input.TouchMove, 112-tc.spread, 124, 1010*time.Millisecond, 0)
			ctx.Touch(2, input.TouchMove, 152+tc.spread, 124, 1020*time.Millisecond, 0)
			ctx.Touch(1, input.TouchUp, 112-tc.spread, 124, 1030*time.Millisecond, 0)
			ctx.Touch(2, input.TouchUp, 152+tc.spread, 124, 1040*time.Millisecond, 0)

			_, drawErr := ctx.Render(r, 400, 300, false)
			require.NoError(t, drawErr)
			require.InDelta(t, tc.wantZoom, v.Zoom(), 1e-6)

			got := v.World(132, 124)
			require.InDelta(t, anchor.X, got.X, 1e-5)
			require.InDelta(t, anchor.Y, got.Y, 1e-5)
		})
	}
}

func TestZoomView_Layout(t *testing.T) {
	t.Run("caption scale sizes rulers without scaling scene", func(t *testing.T) {
		child := rasm.Init(&button.Button{String: "Scene"})
		v := rasm.Init(&ZoomView{Content: child, Rulers: true})
		caption, ok := v.Child(v.ChildCount() - 1).(*text.Text)
		require.True(t, ok)

		caption.FontScale = 3

		ctx := coretest.Bind(v)
		t.Cleanup(ctx.Free)

		rd := ctx.RD
		scale := rd.TextScale
		width, height := rasm.Natural(child, rd)
		restore := caption.UseScale(rd)
		rulerWidth, rulerHeight := caption.Width(rd, "888")+float32(2*rd.Pad()), rd.RowHeight()

		restore()

		rasm.Arrange(v, 0, 0, 700, 500, rd)

		require.GreaterOrEqual(t, v.viewport.Xmin, rulerWidth)
		require.GreaterOrEqual(t, v.viewport.Ymin, rulerHeight)
		require.InDelta(t, width, child.LayoutRect.W(), 0)
		require.InDelta(t, height, child.LayoutRect.H(), 0)
		require.InDelta(t, scale, rd.TextScale, 0)
	})

	t.Run("font-sized rulers stay fixed while panning", func(t *testing.T) {
		v := rasm.Init(&ZoomView{Rulers: true})
		ctx := coretest.Bind(v)
		t.Cleanup(ctx.Free)

		ctx.SetFontSize(24)

		rd := ctx.RD

		rasm.Arrange(v, 0, 0, 500, 300, rd)

		require.GreaterOrEqual(t, v.viewport.Xmin, text.PlainWidth(rd, "128")+float32(2*rd.Pad()))
		require.InDelta(t, rd.RowHeight(), v.viewport.Ymin, 0)

		before := v.viewport

		v.SetView(-128, -128, 1)
		rasm.Arrange(v, 0, 0, 500, 300, rd)
		require.Equal(t, before, v.viewport)
	})

	t.Run("late content receives clicks", func(t *testing.T) {
		v := rasm.Init(&ZoomView{})
		s := coretest.New(v, 320, 160)

		defer s.Close()

		s.Frame()

		clicks := 0

		v.Add(rasm.Init(&button.Button{String: "Open", OnClick: func() { clicks++ }}))
		s.Frame()
		s.Click(8, 8, 0)
		require.Equal(t, 1, clicks)
	})

	t.Run("fractional pan and zoom survive placement", func(t *testing.T) {
		child := rasm.Init(&button.Button{String: "Zoom"})
		v := rasm.Init(&ZoomView{Content: child, Rulers: true})
		v.SetView(0.25, -0.125, 1.125)

		rd := rasm.NewRenderer()
		width, height := rasm.Natural(child, rd)

		rasm.Arrange(v, 0.125, 0.5, 200, 100, rd)

		want := rasm.R(0.375+2*rd.LayoutUnit(), 0.375+rd.LayoutUnit(), width*1.125, height*1.125)

		require.Equal(t, want, child.LayoutRect)
	})

	t.Run("SVG raster stays bounded while layout grows", func(t *testing.T) {
		const source = `<svg xmlns="http://www.w3.org/2000/svg" width="160" height="80" viewBox="0 0 160 80">` +
			`<path fill="#ff0000" d="M0 0H80V80H0Z"/><path fill="#0000ff" d="M80 0H160V80H80Z"/></svg>`

		files := fstest.MapFS{"scene.svg": {Data: []byte(source)}}
		scene := rasm.Init(&image.Image{Source: "scene.svg", FS: files})
		v := rasm.Init(&ZoomView{Content: scene, Scale: 14})
		ctx := coretest.Bind(v)
		t.Cleanup(ctx.Free)

		cache := rasm.NewImageCache(svg.Decoder())
		ctx.SetImageCache(cache)

		r := gpu.NewRaster(400, 300)

		_, drawErr := ctx.Render(r, 400, 300, true)
		require.NoError(t, drawErr)
		require.Less(t, cache.Stats().Bytes, int64(9<<20))
		v.SetView(-1080, -490, 16)

		_, drawErr = ctx.Render(r, 400, 300, true)

		require.NoError(t, drawErr)
		require.Equal(t, 2560, scene.W)
		require.Equal(t, 1280, scene.H)
		require.Equal(t, uint32(0xff0000), r.Pixels()[150*400+180])
		require.Equal(t, uint32(0x0000ff), r.Pixels()[150*400+220])
		require.Equal(t, 1, cache.Stats().Decoded)
	})

	child := rasm.Init(&image.Image{})
	pixels := make([]byte, 32*16*4)

	for i := range 32 * 16 {
		pixels[4*i+3] = 255
		if i%32 < 16 {
			pixels[4*i] = 255
		} else {
			pixels[4*i+2] = 255
		}
	}

	child.SetImage(pixels, 32, 16)

	v := rasm.Init(&ZoomView{Content: child, Scale: 8, Rulers: true})
	ctx, r := mount(t, v)
	v.SetView(-64, -32, 8)

	_, drawErr := ctx.Render(r, 400, 300, false)
	require.NoError(t, drawErr)

	x, y := v.Window(Point{16, 8})

	require.Equal(t, uint32(0xff0000), r.Pixels()[y*400+x-20])
	require.Equal(t, uint32(0x0000ff), r.Pixels()[y*400+x+20])
	require.NotEqual(t, uint32(0xff0000), r.Pixels()[y*400+x-65])
	require.NotEqual(t, uint32(0x0000ff), r.Pixels()[(y-33)*400+x+20])

	ctx.Press(x, y, 0)
	ctx.Motion(x+30, y+40, 0)

	_, drawErr = ctx.Render(r, 400, 300, false)
	require.NoError(t, drawErr)
	require.NotEqual(t, Point{16, 8}, v.World(x, y))
	ctx.Cancel(0)

	_, drawErr = ctx.Render(r, 400, 300, false)

	require.NoError(t, drawErr)
	require.Equal(t, Point{16, 8}, v.World(x, y))
	require.Equal(t, uint32(0x0000ff), r.Pixels()[y*400+x+20])
}

func TestZoomView_DrawTree(t *testing.T) {
	t.Run("scaled caption labels do not overlap", func(t *testing.T) {
		v := rasm.Init(&ZoomView{Rulers: true})
		caption, ok := v.Child(v.ChildCount() - 1).(*text.Text)
		require.True(t, ok)

		caption.FontScale = 3

		ctx := coretest.Bind(v)
		t.Cleanup(ctx.Free)

		rd := ctx.RD

		rd.Shadow = 0

		v.SetView(-1024, -1024, 1)
		rasm.Arrange(v, 0, 0, 700, 500, rd)

		scale := rd.TextScale

		for _, across := range []bool{true, false} {
			end, count := float32(-1), 0
			r := gpu.NewRaster(700, 500)
			r.AttachSink(&gpu.FuncSink{TextFunc: func(x, y float32, s string, _ float32, _ [4]float32) {
				restore := caption.UseScale(rd)
				pos, size := y, rd.RowHeight()

				if across {
					pos, size = x, caption.Width(rd, s)
				} else {
					require.LessOrEqual(t, x+caption.Width(rd, s)+float32(rd.Pad()), float32(v.content().Min.X))
				}

				restore()

				require.GreaterOrEqual(t, pos, end)

				end = pos + size
				count++
			}})
			rd.BeginFrame(r, 700, 500)
			v.ruler(rd, v.content(), across)
			rd.EndFrame()
			require.Positive(t, count)
			require.InDelta(t, scale, rd.TextScale, 0)
		}
	})

	for _, tc := range []struct {
		name   string
		pan    float64
		x, y   float32
		across bool
		label  string
	}{
		{"positive pan", -1024, 0, 0, false, "1024"},
		{"negative pan", 128, 0, 0, false, "-128"},
		{"negative vertical origin", -128, 10, -40, false, "128"},
		{"negative horizontal origin", -128, -80, 10, true, "128"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := rasm.Init(&ZoomView{Rulers: true})
			ctx := coretest.Bind(v)
			t.Cleanup(ctx.Free)
			ctx.SetFontSize(24)

			rd := ctx.RD

			rd.Shadow = 0
			rasm.Arrange(v, tc.x, tc.y, 700, 500, rd)

			world := v.World(200, 150)
			window, _ := v.Window(Point{X: 20})
			v.SetView(0, tc.pan, 1)

			if tc.across {
				v.SetView(tc.pan, tc.pan, 1)
			}

			rasm.Arrange(v, tc.x, tc.y, 700, 500, rd)

			if !tc.across {
				require.InDelta(t, world.X, v.World(200, 150).X, 0)

				x, _ := v.Window(Point{X: 20})
				require.Equal(t, window, x)
			}

			var labels []string

			end := float32(-10000)
			r := gpu.NewRaster(700, 500)
			r.AttachSink(&gpu.FuncSink{TextFunc: func(x, y float32, s string, _ float32, _ [4]float32) {
				pos, size := y, rd.RowHeight()
				if tc.across {
					pos, size = x, text.PlainWidth(rd, s)
				} else {
					require.LessOrEqual(t, x+text.PlainWidth(rd, s)+float32(rd.Pad()), float32(v.content().Min.X))
				}

				require.GreaterOrEqual(t, pos, end)

				end = pos + size

				labels = append(labels, s)
			}})
			rd.BeginFrame(r, 700, 500)
			v.ruler(rd, v.content(), tc.across)
			rd.EndFrame()
			require.Contains(t, labels, tc.label)
		})
	}

	child := rasm.Init(&button.Button{String: "Overflow"})
	v := rasm.Init(&ZoomView{Content: child, Rulers: true})
	ctx, r := mount(t, v)
	v.SetView(-80, -40, 8)

	_, drawErr := ctx.Render(r, 400, 300, true)
	require.NoError(t, drawErr)

	rasm.Arrange(v, 30, 20, 200, 120, ctx.RD)
	clear(r.Pixels())
	ctx.RD.BeginFrame(r, 400, 300)
	rasm.DrawTree(v, ctx.RD)
	ctx.RD.EndFrame()

	rect := v.content()
	pixel := func(x, y int) uint32 { return r.Pixels()[y*400+x] }

	require.NotZero(t, pixel(rect.Min.X+1, rect.Min.Y+1))
	require.Zero(t, pixel(29, 90))
	require.Zero(t, pixel(230, 90))
	require.Zero(t, pixel(120, 19))
	require.Zero(t, pixel(120, 140))
	require.Same(t, &v.Base, rasm.Hit(v, rect.Min.X-1, 90))

	require.Same(t, &v.Base, rasm.Hit(v, 120, rect.Min.Y-1))
	require.Same(t, &child.Base, rasm.Hit(v, rect.Min.X, rect.Min.Y))
	require.Nil(t, rasm.Hit(v, 230, 90))
	require.Equal(t, pixel(31, 21), pixel(rect.Min.X-1, rect.Min.Y-1))
}

func TestZoomView_Press(t *testing.T) {
	t.Run("Ruler guides snap in screen pixels", func(t *testing.T) {
		var length float64

		v := rasm.Init(&ZoomView{Scale: 2, Rulers: true, OnMeasure: func(_, _ Point, d float64) { length = d }})
		ctx, r := mount(t, v)
		x, y := v.Window(Point{40, 50})
		ctx.Press(5, y, 0)
		ctx.Motion(x, y, 0)

		ctx.Release(x, y, 0)
		ctx.Press(x, 5, 0)
		ctx.Motion(x, y, 0)
		ctx.Release(x, y, 0)
		ctx.Press(x-60, y-80, input.Alt)
		ctx.Motion(x+5, y-4, input.Alt)

		_, drawErr := ctx.Render(r, 400, 300, false)
		require.NoError(t, drawErr)
		require.Zero(t, length)

		ctx.Release(x+5, y-4, input.Alt)
		require.InDelta(t, 50, length, 0.001)
		ctx.Press(x, y, input.Alt)
		ctx.Release(x+8, y, input.Alt)
		require.InDelta(t, 4, length, 0.001)
	})

	t.Run("Concave lasso and reversed box", func(t *testing.T) {
		var selections []Selection

		v := rasm.Init(&ZoomView{OnSelect: func(s Selection) { selections = append(selections, s) }})
		ctx, r := mount(t, v)
		v.SetView(10, 20, 2)
		ctx.Press(210, 220, input.Shift)
		ctx.Release(30, 40, input.Shift)

		ctx.Press(30, 40, input.Ctrl)
		ctx.Motion(210, 40, input.Ctrl)
		ctx.Motion(210, 100, input.Ctrl)
		ctx.Motion(90, 100, input.Ctrl)
		ctx.Motion(90, 220, input.Ctrl)

		_, drawErr := ctx.Render(r, 400, 300, false)
		require.NoError(t, drawErr)
		ctx.Release(30, 220, input.Ctrl)

		require.Len(t, selections, 2)
		require.True(t, selections[0].Contains(Point{70, 70}))
		require.False(t, selections[1].Contains(Point{70, 70}))
		require.True(t, selections[1].Contains(Point{20, 70}))
		clear(selections[1])
		require.True(t, v.Selection().Contains(Point{20, 70}))
		ctx.Press(150, 150, input.Shift)
		ctx.Motion(340, 280, input.Shift)
		ctx.Cancel(0)

		require.Len(t, selections, 2)
		require.True(t, v.Selection().Contains(Point{20, 70}))
	})
}

func mount(t *testing.T, v *ZoomView) (*rasm.Context, *gpu.Raster) {
	t.Helper()

	ctx := coretest.Bind(v)
	t.Cleanup(ctx.Free)

	r := gpu.NewRaster(400, 300)
	_, drawErr := ctx.Render(r, 400, 300, true)
	require.NoError(t, drawErr)

	return ctx, r
}
