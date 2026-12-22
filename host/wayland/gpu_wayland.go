//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Wayland presents Vulkan frames via DMA-BUF or direct readback into wl_shm.

package wayland

import (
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
