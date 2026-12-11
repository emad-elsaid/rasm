//go:build !linux && !(js && wasm)

// Non-Linux, non-browser builds have no window host: headless software.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package host

import "github.com/emad-elsaid/bui-go/kit/host/selection"

func hostCandidates() []selection.HostOption {
	return []selection.HostOption{{Name: selection.Headless, Available: true}}
}

func rendererCandidates(string) []selection.RendererOption {
	return []selection.RendererOption{{Name: selection.Software, Available: true}}
}
