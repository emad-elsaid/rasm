//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

package wayland

import (
	"github.com/emad-elsaid/rasm/host/selection"
)

const gpuEnv = selection.RendererEnv

type sentinel string

func (e sentinel) Error() string {
	return string(e)
}

// ErrNoPresenter means the requested presenter cannot supply a frame.
const ErrNoPresenter sentinel = "wayland: GPU presenter unavailable"

// RendererCandidates lists the Wayland renderers in priority order.
func RendererCandidates() []selection.RendererOption {
	return selection.Candidates(selection.Wayland, "")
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
