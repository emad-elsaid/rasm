//go:build linux && !js

// Wayland presents Vulkan frames via DMA-BUF or direct readback into wl_shm.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package wayland

import (
	"errors"
	"fmt"
	"unsafe"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/gpu/backends/vulkan"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
)

// gpuEnv is the renderer switch: BUI_GPU=auto|vulkan|vk|software.
const gpuEnv = selection.RendererEnv

// ErrNoVulkanPresenter means this window cannot use the Vulkan path.
var ErrNoVulkanPresenter = errors.New("wayland: Vulkan presenter unavailable")

// RendererCandidates lists the Wayland renderers: Vulkan, then software.
func RendererCandidates() []selection.RendererOption {
	ok := vulkan.Available()
	detail := ""
	if !ok {
		detail = "libvulkan does not load"
	}

	return []selection.RendererOption{
		{Name: selection.Vulkan, Available: ok, Detail: detail},
		{Name: selection.Software, Available: true},
	}
}

// requestedRenderer reads the override or BUI_GPU; errors stay visible.
func requestedRenderer() (string, error) {
	mode, err := selection.RendererRequest()
	if err != nil {
		return selection.Software, err
	}

	return mode, nil
}

// gpuFrameSource is the readback surface of a presenter, so tests can stand
// in for a live driver.
type gpuFrameSource interface {
	Sink() gpu.Sink
	FrameSize() (int, int)
	ReadFrame(dst []uint32) error
	Close()
}

// vulkan returns the attached readback presenter.
func (w *Window) vulkan() gpuFrameSource {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.vkBack
}

// syncVulkan reconciles the requested presenter with the window. The caller
// is the render goroutine.
func (w *Window) syncVulkan() {
	w.syncVulkanPlan(nil, nil)
}

// syncVulkanPlan is syncVulkan with an explicit candidate list and presenter
// factory; nil means the real Vulkan backend.
func (w *Window) syncVulkanPlan(
	candidates []selection.RendererOption,
	makePresenter func(int, int) (gpuFrameSource, error),
) {
	w.mu.Lock()
	want := w.gpu && w.open
	api, forced := w.gpuAPI, w.gpuForced
	w.mu.Unlock()
	attached := w.vulkan()
	if !want {
		if attached != nil {
			w.teardownVulkan()
		}

		return
	}
	w.mu.Lock()
	r := w.raster
	w.mu.Unlock()
	if r == nil {
		return
	}
	plan, err := rendererPlan(api, forced, candidates)
	if err != nil {
		w.failRenderer(err)

		return
	}
	if len(plan) == 0 || plan[0].Name != selection.Vulkan {
		w.mu.Lock()
		w.gpu = false
		w.mu.Unlock()
		if attached != nil {
			w.teardownVulkan()
		}

		return
	}
	if attached != nil {
		return
	}
	ww, hh := max(1, r.Width()), max(1, r.Height())
	if err := w.setupVulkanWith(ww, hh, makePresenter); err != nil {
		w.failRenderer(err)
	}
}

func rendererPlan(api string, forced bool, candidates []selection.RendererOption) ([]selection.RendererOption, error) {
	if !forced {
		mode, err := requestedRenderer()
		if err != nil {
			return nil, err
		}
		api = mode
	}
	if api == "" {
		api = selection.Auto
	}
	if candidates == nil {
		candidates = RendererCandidates()
	}
	plan, _, err := selection.PlanRenderers(api, selection.Wayland, candidates)

	return plan, err
}

// setupVulkanWith creates the headless presenter and attaches its sink to
// the raster; a nil constructor uses the real Vulkan backend.
func (w *Window) setupVulkanWith(ww, hh int, makePresenter func(int, int) (gpuFrameSource, error)) error {
	if makePresenter == nil {
		makePresenter = func(ww, hh int) (gpuFrameSource, error) {
			return vulkan.NewWithConfig(vulkan.Config{Width: ww, Height: hh})
		}
	}
	back, err := makePresenter(ww, hh)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrNoVulkanPresenter, err)
	}
	if back == nil {
		return fmt.Errorf("%w: nil presenter", ErrNoVulkanPresenter)
	}
	w.renderMu.Lock()
	w.mu.Lock()
	w.vkBack = back
	w.gpuErr = nil
	w.dmaOff = false
	w.dmaInfo = ""
	w.mu.Unlock()

	w.raster.AttachSink(back.Sink())
	w.raster.Invalidate()
	w.renderMu.Unlock()
	if b, ok := back.(*vulkan.Backend); ok {
		w.mu.Lock()
		w.vkInfo = b.Info().String()
		w.mu.Unlock()
		debugLog("Vulkan presenter: %s", b.Info())
	}

	return nil
}

// failRenderer records an attach error and returns to software.
func (w *Window) failRenderer(err error) {
	w.mu.Lock()
	w.gpuErr = err
	w.gpu = false
	w.full = true
	w.renderPending = true
	w.mu.Unlock()
	w.teardownVulkan()
	debugLog("presenter off: %v", err)
}

// detachVulkanLocked drops the sink and closes the presenter. The caller
// holds renderMu.
func (w *Window) detachVulkanLocked() {
	w.mu.Lock()
	back := w.vkBack
	w.vkBack = nil
	r := w.raster
	w.mu.Unlock()
	if back == nil {
		return
	}
	if r != nil {
		r.DetachSink()
		r.Invalidate()
	}
	w.host.dmaFree(w, back)
	back.Close()
}

// teardownVulkan is detachVulkanLocked for callers outside the present path.
func (w *Window) teardownVulkan() {
	w.renderMu.Lock()
	defer w.renderMu.Unlock()
	w.detachVulkanLocked()
}

// readFrame fills the acquired wl_shm mapping while the caller holds renderMu.
func (b *Buf) readFrame(back gpuFrameSource) error {
	fw, fh := back.FrameSize()
	if fw != b.w || fh != b.h {
		return fmt.Errorf("%w: frame %dx%d, buffer %dx%d", ErrNoVulkanPresenter, fw, fh, b.w, b.h)
	}
	if fw <= 0 || fh <= 0 || fw > len(b.data)/4/fh {
		return fmt.Errorf("%w: invalid shared buffer size", ErrNoVulkanPresenter)
	}

	return back.ReadFrame(unsafe.Slice((*uint32)(unsafe.Pointer(&b.data[0])), fw*fh))
}

// gpuFailed records a presentation error and hands the next frame back to
// the software raster.
func (w *Window) gpuFailed(err error) {
	w.mu.Lock()
	w.gpuErr = err
	w.gpu = false
	w.full = true
	w.renderPending = true
	w.mu.Unlock()
	debugLog("Vulkan present failed: %v", err)
}

// GPUErr is the last presenter attach/present failure, if any.
func (w *Window) GPUErr() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.gpuErr
}
