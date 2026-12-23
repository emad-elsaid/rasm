//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

// The automatic GPU path: Vulkan, then GL, then software.

package x11

import (
	"fmt"
	"os"

	"github.com/ebitengine/purego"
	"github.com/jezek/xgb/xproto"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/gl"
	"github.com/emad-elsaid/rasm/gpu/backends/vulkan"
	"github.com/emad-elsaid/rasm/host/selection"
)

// gpuEnv is the renderer switch: RASM_GPU=auto|vulkan|vk|gl|software.
const gpuEnv = selection.RendererEnv

type presenterError string

func (e presenterError) Error() string {
	return string(e)
}

const (
	// ErrNoXDisplay means libX11 could not be loaded or XOpenDisplay failed.
	ErrNoXDisplay presenterError = "x11: cannot open the X display for EGL"
	// ErrNoGLPresenter means this window cannot use a GPU presenter.
	ErrNoGLPresenter presenterError = "x11: GPU presenter unavailable"
)

// RendererCandidates lists the X11 renderers in priority order.
func RendererCandidates() []selection.RendererOption {
	display := os.Getenv("DISPLAY") != ""
	vkOK, glOK := display && vulkan.Available(), display && gl.Available()
	vkDetail, glDetail := "", ""

	if !display {
		vkDetail, glDetail = "DISPLAY is not set", "DISPLAY is not set"
	} else {
		if !vkOK {
			vkDetail = "libvulkan does not load"
		}

		if !glOK {
			glDetail = "libEGL/libGLESv2 do not load"
		}
	}

	return []selection.RendererOption{
		{Name: selection.Vulkan, Available: vkOK, Detail: vkDetail},
		{Name: selection.GL, Available: glOK, Detail: glDetail},
		{Name: selection.Software, Available: true},
	}
}

// requestedRenderer reads the override or RASM_GPU; errors stay visible.
func requestedRenderer(name string) (string, error) {
	mode, err := selection.RendererRequest(name)
	if err != nil {
		return selection.Software, err
	}

	return mode, nil
}

type xDisplay struct {
	lib, handle, closeDisplay uintptr
}

func openXDisplay() (*xDisplay, error) {
	const rtldNodelete = 0x1000 // Keep Xlib mapped between presenter lifetimes.

	lib, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|rtldNodelete)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNoXDisplay, err)
	}

	open, openErr := purego.Dlsym(lib, "XOpenDisplay")
	release, closeErr := purego.Dlsym(lib, "XCloseDisplay")

	if openErr != nil || closeErr != nil || open == 0 || release == 0 {
		_ = purego.Dlclose(lib)

		return nil, fmt.Errorf("%w: missing XOpenDisplay or XCloseDisplay", ErrNoXDisplay)
	}

	handle, _, _ := purego.SyscallN(open, 0)
	if handle == 0 {
		_ = purego.Dlclose(lib)

		return nil, ErrNoXDisplay
	}

	return &xDisplay{lib: lib, handle: handle, closeDisplay: release}, nil
}

func (d *xDisplay) close() {
	if d == nil {
		return
	}

	_, _, _ = purego.SyscallN(d.closeDisplay, d.handle)

	_ = purego.Dlclose(d.lib)
}

func validateGPUTarget(xid xproto.Window, r *gpu.Raster) error {
	if xid == 0 {
		return fmt.Errorf("%w: no window", ErrNoGLPresenter)
	}

	if r == nil {
		return fmt.Errorf("%w: no raster", ErrNoGLPresenter)
	}

	return nil
}

func rendererPlan(api string, forced bool, depth int) ([]selection.RendererOption, bool, error) {
	if !forced {
		mode, err := requestedRenderer("")
		if err != nil {
			return nil, false, err
		}

		api = mode
	}

	if api == "" {
		api = selection.Auto
	}

	if depth == 32 {
		if api == selection.Auto || api == selection.Software {
			return nil, false, nil // software is the plan for transparent windows
		}

		return nil, false, fmt.Errorf("%w: transparent windows stay on software", ErrNoGLPresenter)
	}

	return selection.PlanRenderers(api, selection.X11, RendererCandidates())
}

// debugGPUf reports renderer setup under the host's debug switches.
func debugGPUf(format string, args ...any) {
	if os.Getenv("RASM_X11_DEBUG") == "" && os.Getenv("RASM_HOST_DEBUG") == "" {
		return
	}

	fmt.Fprintf(os.Stderr, "rasm x11: "+format+"\n", args...)
}
