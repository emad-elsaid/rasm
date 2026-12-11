//go:build linux && !js

// Opt-in Vulkan presentation on Wayland: the frame renders into the existing
// headless Vulkan target and is read back into the wl_shm buffer the software
// path presents. A CPU readback, not zero-copy: the pinned pure-Go client has
// object ids only, so vkCreateWaylandSurfaceKHR cannot get wl_display*/
// wl_surface* and VK_KHR_wayland_surface stays unbound. Software is the
// default and the fallback.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	"errors"
	"fmt"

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
	Sink() *gpu.Sink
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
	if r == nil || r.Alpha() { // alpha frames need the software format
		return
	}
	if !forced {
		mode, err := requestedRenderer()
		if err != nil {
			w.failRenderer(err)
			return
		}
		api = mode
	}
	if api == "" {
		api = selection.Auto
	}
	plan, _, err := selection.PlanRenderers(api, selection.Wayland, RendererCandidates())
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
	if err := w.setupVulkan(ww, hh); err != nil {
		w.failRenderer(err)
	}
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

// setupVulkan creates the headless presenter and attaches its sink to the
// raster.
func (w *Window) setupVulkan(ww, hh int) error {
	back, err := vulkan.NewWithConfig(vulkan.Config{Width: ww, Height: hh})
	if err != nil {
		return fmt.Errorf("%w: %v", ErrNoVulkanPresenter, err)
	}
	w.renderMu.Lock()
	w.mu.Lock()
	w.vkBack = back
	w.gpuErr = nil
	w.mu.Unlock()
	w.raster.AttachSink(back.Sink())
	w.raster.Invalidate()
	w.renderMu.Unlock()
	debugLog("Vulkan presenter: %s", back.Info())
	return nil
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
	back.Close()
}

// teardownVulkan is detachVulkanLocked for callers outside the present path.
func (w *Window) teardownVulkan() {
	w.renderMu.Lock()
	defer w.renderMu.Unlock()
	w.detachVulkanLocked()
}

// readFrame copies the Vulkan target into the reusable readback buffer and
// returns it. The caller holds renderMu.
func (w *Window) readFrame(back gpuFrameSource, ww, hh int) ([]uint32, error) {
	fw, fh := back.FrameSize()
	if fw != ww || fh != hh {
		return nil, fmt.Errorf("%w: frame %dx%d, raster %dx%d", ErrNoVulkanPresenter, fw, fh, ww, hh)
	}
	if cap(w.vkFrame) < ww*hh {
		w.vkFrame = make([]uint32, ww*hh)
	}
	w.vkFrame = w.vkFrame[:ww*hh]
	if err := back.ReadFrame(w.vkFrame); err != nil {
		return nil, err
	}
	return w.vkFrame, nil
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
