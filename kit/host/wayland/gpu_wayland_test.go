//go:build linux && !js

// Vulkan-on-Wayland unit tests: environment selection and the readback path
// with a stand-in presenter. No driver, no display.
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	"encoding/binary"
	"errors"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
	"github.com/stretchr/testify/require"
)

// fakeSource stands in for the Vulkan readback target.
type fakeSource struct {
	fw, fh int
	px     []uint32
	err    error
	closed bool
	sink   gpu.Sink
	reads  int
}

func (f *fakeSource) Sink() *gpu.Sink       { return &f.sink }
func (f *fakeSource) FrameSize() (int, int) { return f.fw, f.fh }
func (f *fakeSource) Close()                { f.closed = true }
func (f *fakeSource) ReadFrame(dst []uint32) error {
	f.reads++
	if f.err != nil {
		return f.err
	}
	copy(dst, f.px)
	return nil
}

func TestRendererCandidatesOrder(t *testing.T) {
	cands := RendererCandidates()
	require.Len(t, cands, 2)
	require.Equal(t, selection.Vulkan, cands[0].Name)
	require.Equal(t, selection.Software, cands[1].Name)
	require.True(t, cands[1].Available)
}

func TestSetRendererExplicitFailure(t *testing.T) {
	w := &Window{host: &hostState{}}
	require.ErrorIs(t, w.SetRenderer("gl"), selection.ErrRendererUnsupported)
	require.ErrorIs(t, w.SetRenderer("webgl"), selection.ErrRendererUnsupported)
	require.NoError(t, w.SetRenderer("software"))
	require.False(t, w.gpu)
	require.True(t, w.gpuForced)
	require.Equal(t, selection.Software, w.RendererName())
}

func TestReadFrameCopiesTheTarget(t *testing.T) {
	win := &Window{}
	src := &fakeSource{fw: 3, fh: 2, px: []uint32{1, 2, 3, 4, 5, 6}}
	frame, err := win.readFrame(src, 3, 2)
	require.NoError(t, err)
	require.Equal(t, src.px, frame)
	require.Equal(t, 1, src.reads)

	// the scratch buffer is reused, not reallocated
	first := &win.vkFrame[0]
	src.px[0] = 9
	frame, err = win.readFrame(src, 3, 2)
	require.NoError(t, err)
	require.Equal(t, uint32(9), frame[0])
	require.Same(t, first, &win.vkFrame[0], "the readback buffer is reused")
}

func TestReadFrameRejectsSizeMismatch(t *testing.T) {
	win := &Window{}
	src := &fakeSource{fw: 4, fh: 4}
	_, err := win.readFrame(src, 3, 4)
	require.ErrorIs(t, err, ErrNoVulkanPresenter)
	require.Zero(t, src.reads)
}

func TestReadFramePropagatesDriverError(t *testing.T) {
	win := &Window{}
	boom := errors.New("device lost")
	src := &fakeSource{fw: 2, fh: 1, err: boom}
	_, err := win.readFrame(src, 2, 1)
	require.ErrorIs(t, err, boom)
}

func TestDetachVulkanRestoresSoftware(t *testing.T) {
	r := gpu.NewRaster(4, 3)
	src := &fakeSource{fw: 4, fh: 3}
	r.AttachSink(src.Sink())
	win := &Window{raster: r, vkBack: src, gpu: true}
	win.detachVulkanLocked()
	require.False(t, r.SinkAttached())
	require.Nil(t, win.vulkan())
	require.True(t, src.closed)
	r.EndFrame()
	require.Equal(t, [][4]int{{0, 0, 4, 3}}, r.Damage(), "the next software frame is full")
}

// TestSyncVulkanAlphaDropsPresenter checks a window that becomes transparent
// after Vulkan attached: the sink must detach, GPUErr must explain it, and a
// later opaque frame must re-arm the automatic plan.
func TestSyncVulkanAlphaDropsPresenter(t *testing.T) {
	t.Setenv(selection.RendererEnv, "")
	r := gpu.NewRaster(4, 3)
	first := &fakeSource{fw: 4, fh: 3}
	r.AttachSink(first.Sink())
	w := &Window{host: &hostState{}, raster: r, vkBack: first, gpu: true, gpuAPI: selection.Auto, open: true}

	r.SetAlpha(true)
	w.syncVulkan()
	require.True(t, first.closed, "the attached presenter is closed")
	require.False(t, r.SinkAttached(), "the raster returns to software")
	require.Nil(t, w.vulkan())
	require.False(t, w.GPU())
	require.ErrorIs(t, w.GPUErr(), ErrNoVulkanPresenter)
	require.ErrorContains(t, w.GPUErr(), "transparent")
	require.True(t, w.gpu, "the automatic request stays armed")

	r.SetAlpha(false)
	second := &fakeSource{fw: 4, fh: 3}
	made := 0
	w.syncVulkanPlan([]selection.RendererOption{
		{Name: selection.Vulkan, Available: true},
		{Name: selection.Software, Available: true},
	}, func(ww, hh int) (gpuFrameSource, error) {
		made++
		require.Equal(t, 4, ww)
		require.Equal(t, 3, hh)
		return second, nil
	})
	require.Equal(t, 1, made)
	require.True(t, w.GPU(), "an opaque frame re-arms auto")
	require.True(t, r.SinkAttached())
	require.Same(t, second, w.vulkan())
	require.NoError(t, w.GPUErr())
	require.Equal(t, selection.Vulkan, w.RendererName())
}

func TestGPUFailedFallsBackToSoftware(t *testing.T) {
	win := &Window{host: &hostState{}, gpu: true, gpuAPI: "vulkan"}
	win.gpuFailed(errors.New("present"))
	require.False(t, win.gpu)
	require.True(t, win.full)
	require.True(t, win.renderPending)
	require.Error(t, win.GPUErr())
}

func TestBlitDamageFullFrameRectIsOneCopy(t *testing.T) {
	const w, h = 4, 3
	px := make([]uint32, w*h)
	for i := range px {
		px[i] = uint32(i + 1)
	}
	b := &Buf{data: make([]byte, w*h*4), w: w, h: h}
	full := [][4]int{{0, 0, w, h}}
	require.True(t, blitDamage(b, px, w, h, full, false, false, nil, 0, false))
	require.Equal(t, px, pixels(b.data))
}

// TestWaylandVulkanLive presents one frame through the headless Vulkan
// target and checks the shm buffer holds that readback.
func TestWaylandVulkanLive(t *testing.T) {
	liveHost(t)
	t.Setenv(gpuEnv, "vulkan")
	t.Setenv("BUI_UI_SCALE", "1")

	root := kit.NewNode("column")
	child := kit.NewNode("button")
	child.Text = "VK"
	root.Add(child)
	ctx := kit.NewContext(root)
	win, err := NewWindow("vulkan readback", ctx, 48, 40)
	require.NoError(t, err)
	defer win.Free()
	win.Show()
	win.RenderNow()
	if err := win.GPUErr(); err != nil {
		t.Skipf("no Vulkan presenter on this machine: %v", err)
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
	frame := win.vkFrame
	require.Len(t, frame, fw*fh)
	got := pixels(win.bufs[idx].data)
	require.Equal(t, frame, got, "the shm buffer holds the Vulkan readback")

	// a resize re-renders full and lands in the target's new size
	win.SetSize(56, 44)
	win.RenderNow()
	require.NoError(t, win.GPUErr())
	fw, fh = back.FrameSize()
	require.Equal(t, 56, fw)
	require.Equal(t, 44, fh)
	win.Close()
	require.False(t, win.GPU(), "closing drops the presenter")
	time.Sleep(5 * time.Millisecond)
}

func TestVulkanFrameMatchesSoftwareShape(t *testing.T) {
	// the readback is top-down 0x00RRGGBB: the same words blitDamage copies
	const w, h = 2, 2
	frame := []uint32{0x00112233, 0x00445566, 0x00778899, 0x00AABBCC}
	b := &Buf{data: make([]byte, w*h*4), w: w, h: h}
	require.True(t, blitDamage(b, frame, w, h, [][4]int{{0, 0, w, h}}, false, false, nil, 0, false))
	require.Equal(t, uint32(0x00112233), binary.LittleEndian.Uint32(b.data[0:]))
	require.Equal(t, uint32(0x00AABBCC), binary.LittleEndian.Uint32(b.data[12:]))
}
