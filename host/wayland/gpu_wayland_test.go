//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

package wayland

import (
	"encoding/binary"
	"errors"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

type fakeDriver struct {
	name   string
	rt     *gpu.Runtime
	source *fakeSource
	err    error
	opens  int
}

func (d *fakeDriver) Name() string {
	return d.name
}

func (d *fakeDriver) Probe() error {
	return nil
}

func (d *fakeDriver) OpenReadback(rt *gpu.Runtime, w, h int) (gpu.Readback, error) {
	d.rt = rt
	d.opens++

	if d.err != nil {
		return nil, d.err
	}

	d.source.fw, d.source.fh = w, h

	return d.source, nil
}

func (d *fakeDriver) option() selection.RendererOption {
	return selection.RendererOption{Name: d.Name(), Available: true, Driver: d}
}

type fakeSource struct {
	fw, fh  int
	px      []uint32
	err     error
	closed  bool
	onClose func()
	sink    gpu.Sink
	reads   int
}

func (f *fakeSource) Sink() gpu.Sink {
	return f.sink
}

func (f *fakeSource) FrameSize() (width, height int) {
	return f.fw, f.fh
}

func (f *fakeSource) Close() {
	f.closed = true
	if f.onClose != nil {
		f.onClose()
	}
}

func (f *fakeSource) ReadFrame(dst []uint32) error {
	f.reads++
	if f.err != nil {
		return f.err
	}

	copy(dst, f.px)

	return nil
}

func (f *fakeSource) ReadFrameRegions(dst []uint32, _ [][4]int) error {
	return f.ReadFrame(dst)
}

func TestRendererCandidates(t *testing.T) {
	cands := RendererCandidates()
	require.NotEmpty(t, cands)
	require.Equal(t, selection.RendererOption{Name: selection.Software, Available: true}, cands[len(cands)-1])

	names := make([]string, 0, len(cands)-1)
	for _, c := range cands[:len(cands)-1] {
		_, ok := c.Driver.(gpu.ReadbackDriver)
		require.True(t, ok)

		names = append(names, c.Name)
	}

	require.Contains(t, names, selection.Vulkan)
}

func TestWindow_PresentationSink(t *testing.T) {
	ctx := rasm.NewContext(nil)
	defer ctx.Free()

	s := &dmabufSet{w: 16, h: 8, ready: true, repair: rasm.Pixels(0, 0, 2, 2)}
	win := &Window{ctx: ctx, dma: s}
	r := gpu.NewRaster(s.w, s.h)
	target := gpu.NewRaster(s.w, s.h)
	sink, tracksDamage := win.presentationSink(gpu.NewSoftwareBackend(target).Sink())
	require.True(t, tracksDamage)
	r.AttachSink(sink)

	_, err := ctx.Render(r, s.w, s.h, true)
	require.NoError(t, err)
	require.Equal(t, rasm.Pixels(0, 0, s.w, s.h), s.changed)

	bg := target.Pixels()[0]

	target.Pixels()[0] = ^bg

	n, err := ctx.Render(r, s.w, s.h, false)
	require.NoError(t, err)
	require.Zero(t, n)
	require.Equal(t, ^bg, target.Pixels()[0])

	dirty := rasm.Pixels(12, 4, 2, 2)
	ctx.DirtyRect(dirty)

	n, err = ctx.Render(r, s.w, s.h, false)
	require.NoError(t, err)
	require.Equal(t, 2, n)
	require.Equal(t, dirty, s.changed)
	require.Equal(t, bg, target.Pixels()[0])
}

func TestWindow_SyncGPUPlan(t *testing.T) {
	ctx := rasm.NewContext(nil)
	defer ctx.Free()

	t.Run("CleanupRendersRecursively", func(t *testing.T) {
		w := &Window{
			host: &hostState{}, ctx: ctx, open: true, gpu: true, gpuForced: true,
			gpuAPI: selection.Vulkan, gpuDirty: true, raster: gpu.NewRaster(4, 4),
		}
		defer w.teardownGPU()

		driver := &fakeDriver{name: selection.Vulkan, source: &fakeSource{sink: &gpu.FuncSink{}}}
		plan := []selection.RendererOption{driver.option()}

		w.backend = &fakeSource{onClose: func() {
			_, err := w.syncGPUPlan(plan)
			require.NoError(t, err)
		}}

		_, err := w.syncGPUPlan(plan)
		require.NoError(t, err)
		require.Equal(t, 1, driver.opens)
		require.Equal(t, selection.Vulkan, w.RendererName())
	})

	t.Run("CleanupClosesWindow", func(t *testing.T) {
		testCtx := rasm.NewContext(nil)
		defer testCtx.Free()

		w := &Window{
			host: &hostState{openCount: 1}, ctx: testCtx, open: true, gpu: true,
			gpuForced: true, gpuAPI: selection.Vulkan, gpuDirty: true, raster: gpu.NewRaster(4, 4),
		}

		w.backend = &fakeSource{onClose: func() {
			require.True(t, w.renderMu.TryLock(), "device cleanup must be able to close the window")
			w.renderMu.Unlock()
			w.Close()
		}}

		driver := &fakeDriver{name: selection.Vulkan, source: &fakeSource{}}
		_, err := w.syncGPUPlan([]selection.RendererOption{driver.option()})
		require.NoError(t, err)
		require.Zero(t, driver.opens)
		require.False(t, w.IsOpen())
	})

	w := &Window{host: &hostState{}, ctx: ctx, open: true, gpu: true, gpuForced: true, gpuAPI: selection.Vulkan}

	w.raster = gpu.NewRaster(4, 4)

	src := &fakeSource{}
	driver := &fakeDriver{name: selection.Vulkan, source: src}
	cands := []selection.RendererOption{
		driver.option(),
		{Name: selection.Software, Available: true},
	}

	_, err := w.syncGPUPlan(cands)
	require.NoError(t, err)
	require.Same(t, src, w.presenter())

	w.raster.SetAlpha(true)

	_, err = w.syncGPUPlan(cands)
	require.NoError(t, err)
	require.Same(t, src, w.presenter(), "an alpha raster keeps the Vulkan presenter")
	require.False(t, src.closed)

	t.Run("AutoKeepsEffectiveRenderer", func(t *testing.T) {
		t.Setenv(selection.RendererEnv, selection.Auto)
		require.NoError(t, w.SetRenderer(selection.Auto))

		_, err := w.syncGPUPlan(cands)
		require.NoError(t, err)
		require.False(t, src.closed)
		require.Same(t, src, w.presenter())

		t.Setenv(selection.RendererEnv, selection.Software)
		require.NoError(t, w.SetRenderer(selection.Auto))

		_, err = w.syncGPUPlan(cands)
		require.NoError(t, err)
		require.True(t, src.closed)
		require.False(t, w.GPU())
	})

	for _, mode := range []string{selection.Auto, selection.Vulkan} {
		t.Run(mode, func(t *testing.T) {
			w := &Window{ctx: ctx, open: true, gpu: true, gpuForced: true, gpuAPI: mode, raster: gpu.NewRaster(4, 4)}
			boom := errors.New("attach failed")
			driver := &fakeDriver{name: selection.Vulkan, err: boom}
			retry, err := w.syncGPUPlan([]selection.RendererOption{driver.option()})
			require.ErrorIs(t, err, boom)
			require.ErrorIs(t, err, ErrNoPresenter)
			require.Equal(t, mode == selection.Auto, retry)
			require.False(t, w.gpu)
			require.True(t, w.full && w.renderPending)
		})
	}
}

func TestWindow_OpenPresenter(t *testing.T) {
	rt := gpu.NewRuntime()
	defer rt.Close()

	ctx := rasm.NewContextWithGPU(nil, rt)
	defer ctx.Free()

	w := &Window{ctx: ctx, open: true, gpu: true, raster: gpu.NewRaster(4, 3)}
	defer w.teardownGPU()

	first := &fakeDriver{name: "first", err: errors.New("initialization failed")}
	next := &fakeDriver{name: "second", source: &fakeSource{sink: &gpu.FuncSink{}}}

	var reported error

	ctx.OnRenderError = func(err error) {
		require.Equal(t, next.Name(), w.RendererName())

		reported = err
	}

	require.NoError(t, w.openPresenter([]selection.RendererOption{first.option(), next.option()}))
	require.ErrorIs(t, reported, first.err)
	require.Same(t, rt, next.rt)
	require.Same(t, next.source, w.presenter())
	require.Equal(t, 4, next.source.fw)
	require.Equal(t, 3, next.source.fh)
	require.True(t, w.raster.SinkAttached())
}

func TestHostState_DrawFrame(t *testing.T) {
	t.Run("CleanupDuringFallback", func(t *testing.T) {
		ctx := rasm.NewContext(rasm.Init(&column.Column{}))
		defer ctx.Free()

		h := &hostState{}
		win := &Window{host: h, ctx: ctx, open: true, gpu: true, gpuForced: true, raster: gpu.NewRaster(4, 4)}
		driver := &fakeDriver{name: selection.Vulkan, source: &fakeSource{sink: &gpu.FuncSink{}}}
		boom := errors.New("submission failed")
		src := &fakeSource{sink: &gpu.FuncSink{EndFrameFunc: func() error { return boom }}}

		src.onClose = func() {
			_, err := win.syncGPUPlan([]selection.RendererOption{driver.option()})
			require.NoError(t, err)
		}

		win.attachGPU(driver.Name(), src)

		retry, err := h.drawFrame(win, 4, 4, true, nil, nil, 0)
		require.ErrorIs(t, err, boom)
		require.True(t, retry)
		require.Zero(t, driver.opens)
		require.False(t, win.raster.SinkAttached())
		require.Equal(t, selection.Software, win.RendererName())
	})

	for _, mode := range []string{"readback", "dmabuf", "resize"} {
		t.Run(mode, func(t *testing.T) {
			boom := errors.New("submission failed")
			if mode == "resize" {
				boom = gpu.ErrDmabufSize
			}

			src := &dmaFake{}

			src.sink = &gpu.FuncSink{EndFrameFunc: func() error { return boom }}

			h := &hostState{}
			win := &Window{host: h, ctx: rasm.NewContext(rasm.Init(&column.Column{})), raster: gpu.NewRaster(4, 4)}

			win.gpu, win.backend = true, src
			win.raster.AttachSink(src.Sink())

			if mode != "readback" {
				win.dma, win.zeroCopy = &dmabufSet{ready: true}, true
			}

			retry, err := h.drawFrame(win, 4, 4, true, nil, win.dma, 0)
			require.ErrorIs(t, err, boom)
			require.True(t, retry)
			require.True(t, win.full && win.renderPending)
			require.Zero(t, win.Frames())
			require.Zero(t, src.reads)

			require.False(t, win.GPUZeroCopy())
			require.Equal(t, mode == "resize", win.GPU())
			require.Equal(t, mode != "resize", src.closed)
			require.Equal(t, mode == "resize", win.raster.SinkAttached())
		})
	}
}

func TestBuf_ReadFrame(t *testing.T) {
	t.Run("ReadFrameCopiesTheTarget", func(t *testing.T) {
		buf := &Buf{w: 3, h: 2, data: make([]byte, 24)}
		src := &fakeSource{fw: 3, fh: 2, px: []uint32{1, 2, 3, 4, 5, 6}}
		require.NoError(t, buf.readFrame(src, nil, true))
		require.Equal(t, src.px, pixels(buf.data))
		require.Equal(t, 1, src.reads)

		src.px[0] = 9

		require.Zero(t, testing.AllocsPerRun(10, func() { _ = buf.readFrame(src, nil, true) }))
		require.Equal(t, uint32(9), pixels(buf.data)[0])
	})

	t.Run("ReadFrameRejectsSizeMismatch", func(t *testing.T) {
		buf := &Buf{w: 3, h: 4, data: make([]byte, 48)}
		src := &fakeSource{fw: 4, fh: 4}
		require.ErrorIs(t, buf.readFrame(src, nil, true), ErrNoPresenter)

		buf.w = 4
		require.ErrorIs(t, buf.readFrame(src, nil, true), ErrNoPresenter)
		require.Zero(t, src.reads)
	})

	t.Run("ReadFramePropagatesDriverError", func(t *testing.T) {
		buf := &Buf{w: 2, h: 1, data: make([]byte, 8)}
		boom := errors.New("device lost")
		src := &fakeSource{fw: 2, fh: 1, err: boom}
		require.ErrorIs(t, buf.readFrame(src, nil, true), boom)
	})
}

func TestWindow_Presenter(t *testing.T) {
	t.Run("DetachVulkanRestoresSoftware", func(t *testing.T) {
		r := gpu.NewRaster(4, 3)
		src := &fakeSource{fw: 4, fh: 3, sink: &gpu.FuncSink{}}
		r.AttachSink(src.Sink())

		win := &Window{raster: r, backend: src, gpu: true}

		win.teardownGPU()
		require.True(t, win.full, "the software buffer must be repainted after detaching a readback presenter")
		require.False(t, r.SinkAttached())
		require.Nil(t, win.presenter())
		require.True(t, src.closed)

		require.NoError(t, r.EndFrame())
		require.Equal(t, [][4]int{{0, 0, 4, 3}}, r.Damage(), "the next software frame is full")
	})

	if coretest.Live {
		t.Run("WaylandVulkanLive", func(t *testing.T) {
			liveHost(t)
			t.Setenv(dmabufEnv, "0")
			t.Setenv(selection.RendererEnv, "vulkan")
			t.Setenv("RASM_UI_SCALE", "1")

			root := rasm.Init(&column.Column{}).BaseWidget()
			child := rasm.Init(&button.Button{Caption: text.Text{Text: "VK"}})
			root.Add(child)

			ctx := rasm.NewContext(root)

			win, err := NewWindow("vulkan readback", ctx, 48, 40)
			require.NoError(t, err)

			defer win.Free()

			win.Show()

			if err := win.RenderNow(); err != nil {
				t.Fatalf("no Vulkan presenter on this machine: %v", err)
			}

			require.True(t, win.GPU(), "the Vulkan sink is attached")
			require.Equal(t, 1, win.Frames())

			back := win.presenter()
			require.NotNil(t, back)

			fw, fh := back.FrameSize()
			require.Equal(t, 48, fw)
			require.Equal(t, 40, fh)

			require.True(t, win.bufs[0].busy)
			require.False(t, win.bufs[1].busy)

			frame := make([]uint32, fw*fh)
			require.NoError(t, back.ReadFrame(frame))

			got := pixels(win.bufs[0].data)
			require.Equal(t, frame, got, "the shm buffer holds the Vulkan readback")

			// a resize re-renders full and lands in the target's new size
			require.NoError(t, win.SetRenderer(selection.Vulkan))
			win.SetSize(56, 44)
			require.NoError(t, win.RenderNow())
			require.Same(t, back, win.presenter(), "reselecting the same renderer must preserve its device")

			fw, fh = back.FrameSize()
			require.Equal(t, 56, fw)
			require.Equal(t, 44, fh)

			win.Close()
			require.False(t, win.GPU(), "closing drops the presenter")
			time.Sleep(5 * time.Millisecond)
		})
	}

	t.Run("VulkanFrameMatchesSoftwareShape", func(t *testing.T) {
		// the readback is top-down 0xAARRGGBB: the same words blitDamage copies
		const w, h = 2, 2

		frame := []uint32{0x00112233, 0x00445566, 0x00778899, 0x00AABBCC}
		b := &Buf{data: make([]byte, w*h*4), w: w, h: h}
		require.True(t, blitDamage(b, frame, w, h, [][4]int{{0, 0, w, h}}, true))
		require.Equal(t, uint32(0x00112233), binary.LittleEndian.Uint32(b.data[0:]))
		require.Equal(t, uint32(0x00AABBCC), binary.LittleEndian.Uint32(b.data[12:]))
	})
}

func TestWindow_FailRenderer(t *testing.T) {
	win := &Window{host: &hostState{}, gpu: true, gpuAPI: "vulkan"}
	win.failRenderer(errors.New("present"))
	require.False(t, win.gpu)
	require.True(t, win.full)
	require.True(t, win.renderPending)
}
