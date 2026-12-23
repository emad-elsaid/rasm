//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Vulkan-on-Wayland renderer selection and readback tests.

package wayland

import (
	"encoding/binary"
	"errors"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/vulkan"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

// fakeSource stands in for the Vulkan readback target.
type fakeSource struct {
	fw, fh int
	px     []uint32
	err    error
	closed bool
	sink   *gpu.FuncSink
	reads  int
}

func (f *fakeSource) Sink() gpu.Sink {
	if f.sink == nil {
		return nil
	}

	return f.sink
}

func (f *fakeSource) FrameSize() (int, int) {
	return f.fw, f.fh
}

func (f *fakeSource) Close() {
	f.closed = true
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
	require.Len(t, cands, 2)
	require.Equal(t, selection.Vulkan, cands[0].Name)
	require.Equal(t, selection.Software, cands[1].Name)
	require.True(t, cands[1].Available)
}

func TestWindow_PresentationSink(t *testing.T) {
	ctx := rasm.NewContext(nil)
	defer ctx.Free()

	s := &dmabufSet{w: 16, h: 8, ready: true, repair: rasm.Pixels(0, 0, 2, 2)}
	win := &Window{ctx: ctx, dma: s}
	r := gpu.NewRaster(s.w, s.h)
	target := gpu.NewRaster(s.w, s.h)
	r.AttachSink(win.presentationSink(gpu.NewSoftwareBackend(target).Sink()))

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

func TestWindow_SyncVulkanPlan(t *testing.T) {
	w := &Window{host: &hostState{}, open: true, gpu: true, gpuForced: true, gpuAPI: selection.Vulkan}

	w.raster = gpu.NewRaster(4, 4)

	src := &fakeSource{fw: 4, fh: 4}
	newSource := func(int, int) (gpuFrameSource, error) { return src, nil }
	cands := []selection.RendererOption{{Name: selection.Vulkan, Available: true}}

	_, err := w.syncVulkanPlan(cands, newSource)
	require.NoError(t, err)
	require.Same(t, src, w.vulkan())

	w.raster.SetAlpha(true)

	_, err = w.syncVulkanPlan(cands, newSource)
	require.NoError(t, err)
	require.Same(t, src, w.vulkan(), "an alpha raster keeps the Vulkan presenter")
	require.False(t, src.closed)

	for _, mode := range []string{selection.Auto, selection.Vulkan} {
		t.Run(mode, func(t *testing.T) {
			w := &Window{open: true, gpu: true, gpuForced: true, gpuAPI: mode, raster: gpu.NewRaster(4, 4)}
			boom := errors.New("attach failed")
			retry, err := w.syncVulkanPlan(cands, func(int, int) (gpuFrameSource, error) {
				return nil, boom
			})
			require.ErrorIs(t, err, boom)
			require.ErrorIs(t, err, ErrNoVulkanPresenter)
			require.Equal(t, mode == selection.Auto, retry)
			require.False(t, w.gpu)
			require.True(t, w.full && w.renderPending)
		})
	}
}

func TestHostState_DrawFrame(t *testing.T) {
	for _, mode := range []string{"readback", "dmabuf", "resize"} {
		t.Run(mode, func(t *testing.T) {
			boom := errors.New("submission failed")
			if mode == "resize" {
				boom = vulkan.ErrDmabufSize
			}

			src := &dmaFake{}

			src.sink = &gpu.FuncSink{EndFrameFunc: func() error { return boom }}

			h := &hostState{}
			win := &Window{host: h, ctx: rasm.NewContext(column.New(column.Opt{})), raster: gpu.NewRaster(4, 4)}

			win.gpu, win.vkBack = true, src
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
		require.ErrorIs(t, buf.readFrame(src, nil, true), ErrNoVulkanPresenter)

		buf.w = 4
		require.ErrorIs(t, buf.readFrame(src, nil, true), ErrNoVulkanPresenter)
		require.Zero(t, src.reads)
	})

	t.Run("ReadFramePropagatesDriverError", func(t *testing.T) {
		buf := &Buf{w: 2, h: 1, data: make([]byte, 8)}
		boom := errors.New("device lost")
		src := &fakeSource{fw: 2, fh: 1, err: boom}
		require.ErrorIs(t, buf.readFrame(src, nil, true), boom)
	})
}

func TestWindow_Vulkan(t *testing.T) {
	t.Run("DetachVulkanRestoresSoftware", func(t *testing.T) {
		r := gpu.NewRaster(4, 3)
		src := &fakeSource{fw: 4, fh: 3}
		r.AttachSink(src.Sink())

		win := &Window{raster: r, vkBack: src, gpu: true}

		win.detachVulkanLocked()
		require.False(t, r.SinkAttached())
		require.Nil(t, win.vulkan())
		require.True(t, src.closed)

		require.NoError(t, r.EndFrame())
		require.Equal(t, [][4]int{{0, 0, 4, 3}}, r.Damage(), "the next software frame is full")
	})

	// TestWaylandVulkanLive presents one frame through the headless Vulkan
	// target and checks the shm buffer holds that readback.
	if coretest.Live {
		t.Run("WaylandVulkanLive", func(t *testing.T) {
			liveHost(t)
			t.Setenv(dmabufEnv, "0")
			t.Setenv(gpuEnv, "vulkan")
			t.Setenv("RASM_UI_SCALE", "1")

			root := column.New(column.Opt{}).BaseWidget()
			child := button.New("VK", button.Opt{})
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

			back := win.vulkan()
			require.NotNil(t, back)

			fw, fh := back.FrameSize()
			require.Equal(t, 48, fw)
			require.Equal(t, 40, fh)

			win.mu.Lock()

			idx := win.lastBuf
			win.mu.Unlock()

			frame := make([]uint32, fw*fh)
			require.NoError(t, back.ReadFrame(frame))

			got := pixels(win.bufs[idx].data)
			require.Equal(t, frame, got, "the shm buffer holds the Vulkan readback")

			// a resize re-renders full and lands in the target's new size
			win.SetSize(56, 44)
			require.NoError(t, win.RenderNow())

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

func TestWindow_GpuFailed(t *testing.T) {
	win := &Window{host: &hostState{}, gpu: true, gpuAPI: "vulkan"}
	win.gpuFailed(errors.New("present"))
	require.False(t, win.gpu)
	require.True(t, win.full)
	require.True(t, win.renderPending)
}
