//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Wayland presents Vulkan frames via DMA-BUF or direct readback into wl_shm.

package wayland

import (
	"fmt"
	"unsafe"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/vulkan"
	"github.com/emad-elsaid/rasm/host/selection"
)

// gpuEnv is the renderer switch: RASM_GPU=auto|vulkan|vk|software.
const gpuEnv = selection.RendererEnv

type sentinel string

func (e sentinel) Error() string {
	return string(e)
}

// ErrNoVulkanPresenter means this window cannot use the Vulkan path.
const ErrNoVulkanPresenter sentinel = "wayland: Vulkan presenter unavailable"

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

// requestedRenderer reads the override or RASM_GPU; errors stay visible.
func requestedRenderer(name string) (string, error) {
	mode, err := selection.RendererRequest(name)
	if err != nil {
		return selection.Software, err
	}

	if mode != selection.Auto && mode != selection.Software {
		_, _, err = selection.PlanRenderers(mode, selection.Wayland, RendererCandidates())
	}

	return mode, err
}

// gpuFrameSource is the readback surface of a presenter, so tests can stand
// in for a live driver.
type gpuFrameSource interface {
	Sink() gpu.Sink
	FrameSize() (int, int)
	ReadFrame(dst []uint32) error
	ReadFrameRegions(dst []uint32, rects [][4]int) error
	Close()
}

// vulkan returns the attached readback presenter.
func (w *Window) vulkan() gpuFrameSource {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.vkBack
}

// syncVulkanPlan reports whether an attach failure allows automatic software fallback.
func (w *Window) syncVulkanPlan(
	candidates []selection.RendererOption,
	makePresenter func(int, int) (gpuFrameSource, error),
) (bool, error) {
	w.mu.Lock()

	want := w.gpu && w.open
	api, forced := w.gpuAPI, w.gpuForced
	w.mu.Unlock()

	attached := w.vulkan()
	if !want {
		if attached != nil {
			w.teardownVulkan()
		}

		return false, nil
	}

	w.mu.Lock()

	r := w.raster
	w.mu.Unlock()

	if r == nil {
		return false, nil
	}

	plan, explicit, err := rendererPlan(api, forced, candidates)
	if err != nil {
		w.failRenderer(err)

		return false, err
	}

	if len(plan) == 0 || plan[0].Name != selection.Vulkan {
		w.mu.Lock()

		w.gpu = false
		w.mu.Unlock()

		if attached != nil {
			w.teardownVulkan()
		}

		return false, nil
	}

	if attached != nil {
		return false, nil
	}

	ww, hh := max(1, r.Width()), max(1, r.Height())
	if err := w.setupVulkanWith(ww, hh, makePresenter); err != nil {
		w.failRenderer(err)

		return !explicit, err
	}

	return false, nil
}

func rendererPlan(
	api string,
	forced bool,
	candidates []selection.RendererOption,
) ([]selection.RendererOption, bool, error) {
	if !forced {
		mode, err := selection.RendererRequest("")
		if err != nil {
			return nil, false, err
		}

		api = mode
	}

	if api == "" {
		api = selection.Auto
	}

	if candidates == nil {
		candidates = RendererCandidates()
	}

	return selection.PlanRenderers(api, selection.Wayland, candidates)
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
		return fmt.Errorf("%w: %w", ErrNoVulkanPresenter, err)
	}

	if back == nil {
		return fmt.Errorf("%w: nil presenter", ErrNoVulkanPresenter)
	}

	w.renderMu.Lock()
	w.mu.Lock()

	w.vkBack = back
	w.full = true
	w.dmaOff = false
	w.dmaInfo = ""
	w.mu.Unlock()

	w.raster.AttachSink(w.presentationSink(back.Sink()))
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

func (w *Window) presentationSink(sink gpu.Sink) gpu.Sink {
	f, ok := sink.(*gpu.FuncSink)
	if !ok || f == nil {
		return sink
	}

	local := *f

	local.BeginFrameFunc = func(width, height int) {
		if s := w.dma; s != nil && s.ready {
			s.prepareDamage(w.ctx)
		}

		f.BeginFrame(width, height)
	}

	return &local
}

// failRenderer returns to software outside the presentation lock.
func (w *Window) failRenderer(err error) {
	w.teardownVulkan()
	w.gpuFailed(err)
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
func (b *Buf) readFrame(back gpuFrameSource, rects [][4]int, full bool) error {
	fw, fh := back.FrameSize()
	if fw != b.w || fh != b.h {
		return fmt.Errorf("%w: frame %dx%d, buffer %dx%d", ErrNoVulkanPresenter, fw, fh, b.w, b.h)
	}

	if fw <= 0 || fh <= 0 || fw > len(b.data)/4/fh {
		return fmt.Errorf("%w: invalid shared buffer size", ErrNoVulkanPresenter)
	}

	dst := unsafe.Slice((*uint32)(unsafe.Pointer(&b.data[0])), fw*fh)
	if full {
		return back.ReadFrame(dst)
	}

	b.addMiss(rects)

	return back.ReadFrameRegions(dst, b.miss)
}

// gpuFailed schedules a full software repaint.
func (w *Window) gpuFailed(err error) {
	w.mu.Lock()

	w.gpu = false
	w.full = true
	w.renderPending = true
	w.mu.Unlock()
	debugLog("Vulkan present failed: %v", err)
}
